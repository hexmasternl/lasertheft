package game

import (
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	// OfflineAfter is how long a turret may be silent. Turrets send their status every 5 seconds.
	OfflineAfter = 15 * time.Second

	maxEvents       = 50
	tripLogInterval = 2 * time.Second
)

var macPattern = regexp.MustCompile(`^[0-9a-f]{12}$`)

// Messenger sends messages to the turrets. Implementations must not call back into the Hub.
type Messenger interface {
	AssignID(mac, id string)
	SendProfile(id string, p Profile)
	ClearProfile(id string)
	Calibrate(id string)
	SendGameState(armed, alarm bool)
}

// Siren makes the alarm audible.
type Siren interface {
	Set(on bool)
}

type turret struct {
	savedTurret
	state      string
	online     bool
	millivolts int
	lastSeen   time.Time
	lastTrip   time.Time
}

// Hub is the central game state. It is safe for concurrent use.
type Hub struct {
	mu        sync.Mutex
	path      string
	messenger Messenger
	siren     Siren
	now       func() time.Time

	nextID      int
	turrets     []*turret // in order of registration
	armed       bool
	alarm       *Alarm
	events      []Event // newest first
	eventSeq    int
	subscribers map[chan struct{}]struct{}
}

// New loads the known turrets and announces the initial, disarmed state.
func New(path string, messenger Messenger, siren Siren) (*Hub, error) {
	data, err := load(path)
	if err != nil {
		return nil, err
	}
	h := &Hub{
		path:        path,
		messenger:   messenger,
		siren:       siren,
		now:         time.Now,
		nextID:      data.NextID,
		subscribers: map[chan struct{}]struct{}{},
	}
	for _, s := range data.Turrets {
		h.turrets = append(h.turrets, &turret{savedTurret: s, state: StateRegistered})
		messenger.SendProfile(s.ID, s.Profile)
	}
	messenger.SendGameState(false, false)
	return h, nil
}

// Register handles a turret that announces itself after starting up.
func (h *Hub) Register(mac string) error {
	mac = strings.ToLower(strings.NewReplacer(":", "", "-", "").Replace(mac))
	if !macPattern.MatchString(mac) {
		return fmt.Errorf("invalid MAC address %q", mac)
	}
	h.mu.Lock()
	defer h.mu.Unlock()

	i := slices.IndexFunc(h.turrets, func(t *turret) bool { return t.MAC == mac })
	var t *turret
	if i >= 0 {
		t = h.turrets[i]
	} else {
		id := fmt.Sprintf("T%d", h.nextID)
		h.nextID++
		t = &turret{savedTurret: savedTurret{
			ID: id, MAC: mac, Settings: Settings{Name: "Turret " + id[1:], Profile: defaultProfile()},
		}}
		h.turrets = append(h.turrets, t)
		if err := h.save(); err != nil {
			// The turret still works now, but may get another ID after a hub restart.
			slog.Error("could not save new turret", "id", id, "error", err)
		}
	}
	t.state, t.online, t.lastSeen = StateRegistered, true, h.now()
	h.messenger.SendProfile(t.ID, t.Profile)
	h.messenger.AssignID(mac, t.ID)
	h.log("%s connected", t.Name)
	h.changed()
	return nil
}

// Status handles a status report, which is also the turret's heartbeat.
func (h *Hub) Status(id, state string) error {
	switch state {
	case StateCalibrating, StateCalibrationFailed, StateReady:
	default:
		return fmt.Errorf("unknown state %q", state)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.find(id)
	if t == nil {
		return ErrNotFound
	}
	t.lastSeen = h.now()
	if t.online && t.state == state {
		return nil
	}
	if !t.online {
		h.log("%s is back online", t.Name)
	}
	if t.state != state {
		switch state {
		case StateReady:
			h.log("%s is ready", t.Name)
		case StateCalibrationFailed:
			h.log("%s failed to calibrate", t.Name)
		}
	}
	t.online, t.state = true, state
	h.changed()
	return nil
}

// Battery handles a battery report.
func (h *Hub) Battery(id string, millivolts int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.find(id)
	if t == nil {
		return ErrNotFound
	}
	if t.millivolts != millivolts {
		t.millivolts = millivolts
		h.changed()
	}
	return nil
}

// Trip handles an interrupted beam. It only sounds the alarm when the system is armed.
func (h *Hub) Trip(id string, angle int) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.find(id)
	if t == nil {
		return ErrNotFound
	}
	if !h.armed || !t.Enabled {
		return nil
	}
	now := h.now()
	if h.alarm != nil && now.Sub(t.lastTrip) < tripLogInterval {
		return nil
	}
	t.lastTrip = now
	h.log("%s was tripped at %d°", t.Name, angle)
	if h.alarm == nil {
		h.setAlarm(&Alarm{TurretID: id, Angle: angle, Time: now})
	}
	h.changed()
	return nil
}

// CheckOnline marks turrets that stopped reporting as offline.
func (h *Hub) CheckOnline() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, t := range h.turrets {
		if t.online && h.now().Sub(t.lastSeen) > OfflineAfter {
			t.online = false
			h.log("%s went offline", t.Name)
			h.changed()
		}
	}
}

// Arm starts guarding. At least one turret must be able to detect something.
func (h *Hub) Arm() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.armed {
		return nil
	}
	if !slices.ContainsFunc(h.turrets, func(t *turret) bool {
		return t.Enabled && t.online && t.state == StateReady
	}) {
		return ErrNotReady
	}
	h.armed = true
	h.log("System armed")
	h.sendGameState()
	h.changed()
	return nil
}

// Disarm stops guarding and silences the alarm.
func (h *Hub) Disarm() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.armed && h.alarm == nil {
		return
	}
	h.armed = false
	h.log("System disarmed")
	h.setAlarm(nil)
	h.changed()
}

// SoundAlarm starts the alarm manually, as a panic or test button.
func (h *Hub) SoundAlarm() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.alarm != nil {
		return
	}
	h.log("Alarm started manually")
	h.setAlarm(&Alarm{Time: h.now()})
	h.changed()
}

// ResetAlarm silences the alarm and leaves the system armed if it was.
func (h *Hub) ResetAlarm() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.alarm == nil {
		return
	}
	h.log("Alarm reset")
	h.setAlarm(nil)
	h.changed()
}

// Update changes the settings of a turret.
func (h *Hub) Update(id string, s Settings) error {
	if err := s.normalize(); err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.find(id)
	if t == nil {
		return ErrNotFound
	}
	previous := t.Settings
	t.Settings = s
	if err := h.save(); err != nil {
		t.Settings = previous
		return fmt.Errorf("save turret: %w", err)
	}
	h.messenger.SendProfile(id, s.Profile)
	h.changed()
	return nil
}

// Calibrate asks a turret to measure the room again.
func (h *Hub) Calibrate(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.find(id)
	if t == nil {
		return ErrNotFound
	}
	h.messenger.Calibrate(id)
	h.log("%s was asked to calibrate", t.Name)
	h.changed()
	return nil
}

// Remove forgets a turret. It gets a new ID if it registers again.
func (h *Hub) Remove(id string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	t := h.find(id)
	if t == nil {
		return ErrNotFound
	}
	previous := h.turrets
	h.turrets = slices.DeleteFunc(slices.Clone(h.turrets), func(o *turret) bool { return o == t })
	if err := h.save(); err != nil {
		h.turrets = previous
		return fmt.Errorf("remove turret: %w", err)
	}
	h.messenger.ClearProfile(id)
	h.log("%s was removed", t.Name)
	h.changed()
	return nil
}

// Snapshot returns a copy of the current state.
func (h *Hub) Snapshot() Snapshot {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := Snapshot{
		Now:     h.now(),
		Armed:   h.armed,
		Turrets: make([]Turret, 0, len(h.turrets)),
		Events:  append([]Event{}, h.events...),
	}
	if h.alarm != nil {
		alarm := *h.alarm
		s.Alarm = &alarm
	}
	for _, t := range h.turrets {
		s.Turrets = append(s.Turrets, Turret{
			ID: t.ID, Settings: t.Settings, State: t.state, Online: t.online, Millivolts: t.millivolts,
		})
	}
	return s
}

// Subscribe returns a channel that signals changes. Rapid changes may share one signal.
func (h *Hub) Subscribe() (changes <-chan struct{}, unsubscribe func()) {
	c := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.subscribers[c] = struct{}{}
	return c, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subscribers, c)
	}
}

// The methods below require h.mu to be held.

func (h *Hub) find(id string) *turret {
	for _, t := range h.turrets {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (h *Hub) setAlarm(a *Alarm) {
	h.alarm = a
	h.siren.Set(a != nil)
	h.sendGameState()
}

func (h *Hub) sendGameState() {
	h.messenger.SendGameState(h.armed, h.alarm != nil)
}

func (h *Hub) log(format string, args ...any) {
	h.eventSeq++
	e := Event{Seq: h.eventSeq, Time: h.now(), Text: fmt.Sprintf(format, args...)}
	slog.Info(e.Text)
	h.events = slices.Insert(h.events, 0, e)
	h.events = h.events[:min(len(h.events), maxEvents)]
}

func (h *Hub) changed() {
	for c := range h.subscribers {
		select {
		case c <- struct{}{}:
		default: // A signal is already waiting.
		}
	}
}

func (h *Hub) save() error {
	data := savedData{NextID: h.nextID, Turrets: []savedTurret{}}
	for _, t := range h.turrets {
		data.Turrets = append(data.Turrets, t.savedTurret)
	}
	return save(h.path, data)
}
