package game

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeMessenger struct {
	assigned     map[string]string
	profiles     map[string]Profile
	calibrated   []string
	armed, alarm bool
}

func (f *fakeMessenger) AssignID(mac, id string)          { f.assigned[mac] = id }
func (f *fakeMessenger) SendProfile(id string, p Profile) { f.profiles[id] = p }
func (f *fakeMessenger) ClearProfile(id string)           { delete(f.profiles, id) }
func (f *fakeMessenger) Calibrate(id string)              { f.calibrated = append(f.calibrated, id) }
func (f *fakeMessenger) SendGameState(armed, alarm bool)  { f.armed, f.alarm = armed, alarm }

type fakeSiren struct{ on bool }

func (f *fakeSiren) Set(on bool) { f.on = on }

type fixture struct {
	*Hub
	messenger *fakeMessenger
	siren     *fakeSiren
	clock     time.Time
}

func newFixture(t *testing.T, path string) *fixture {
	t.Helper()
	f := &fixture{
		messenger: &fakeMessenger{assigned: map[string]string{}, profiles: map[string]Profile{}},
		siren:     &fakeSiren{},
		clock:     time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC),
	}
	hub, err := New(path, f.messenger, f.siren)
	must(t, err)
	hub.now = func() time.Time { return f.clock }
	f.Hub = hub
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func armedFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t, filepath.Join(t.TempDir(), "turrets.json"))
	must(t, f.Register("AA:BB:CC:DD:EE:01"))
	must(t, f.Status("T1", StateReady))
	must(t, f.Arm())
	return f
}

func TestTurretKeepsIDAndSettingsAfterRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "turrets.json")
	f := newFixture(t, path)
	must(t, f.Register("AA:BB:CC:DD:EE:01"))
	must(t, f.Register("AA:BB:CC:DD:EE:02"))
	want := Settings{Name: "Vault", Profile: Profile{Enabled: true, SweepSpeed: 80, PauseMs: 0, StartAngle: 10}}
	must(t, f.Update("T2", want))
	must(t, f.Remove("T1"))

	f = newFixture(t, path)
	if f.messenger.profiles["T2"] != want.Profile {
		t.Errorf("profile not sent after restart: %+v", f.messenger.profiles)
	}
	must(t, f.Register("aabbccddee02"))
	if got := f.messenger.assigned["aabbccddee02"]; got != "T2" {
		t.Errorf("known turret got ID %q", got)
	}
	if got := f.Snapshot().Turrets[0].Settings; got != want {
		t.Errorf("settings = %+v", got)
	}
	must(t, f.Register("aabbccddee01"))
	if got := f.messenger.assigned["aabbccddee01"]; got != "T3" {
		t.Errorf("removed turret got ID %q, want a new one", got)
	}
}

func TestTripOnlySoundsAlarmWhenArmedAndEnabled(t *testing.T) {
	f := armedFixture(t)
	f.Disarm()
	must(t, f.Trip("T1", 42))
	if f.siren.on {
		t.Fatal("alarm while disarmed")
	}

	must(t, f.Arm())
	s := f.Snapshot().Turrets[0].Settings
	s.Enabled = false
	must(t, f.Update("T1", s))
	must(t, f.Trip("T1", 42))
	if f.siren.on {
		t.Fatal("alarm from disabled turret")
	}

	s.Enabled = true
	must(t, f.Update("T1", s))
	must(t, f.Trip("T1", 42))
	a := f.Snapshot().Alarm
	if a == nil || a.TurretID != "T1" || a.Angle != 42 || !f.siren.on || !f.messenger.alarm {
		t.Fatalf("alarm = %+v, siren = %v, sent = %v", a, f.siren.on, f.messenger.alarm)
	}
}

func TestResetKeepsSystemArmedAndDisarmSilences(t *testing.T) {
	f := armedFixture(t)
	must(t, f.Trip("T1", 42))
	f.ResetAlarm()
	if s := f.Snapshot(); s.Alarm != nil || !s.Armed || f.siren.on || f.messenger.alarm {
		t.Fatalf("after reset: %+v", s)
	}
	must(t, f.Trip("T1", 43)) // Must count, even directly after a reset.
	if !f.siren.on {
		t.Fatal("no alarm after reset")
	}
	f.Disarm()
	if s := f.Snapshot(); s.Alarm != nil || s.Armed || f.siren.on || f.messenger.armed {
		t.Fatalf("after disarm: %+v", s)
	}
}

func TestRepeatedTripsDoNotFloodTheLog(t *testing.T) {
	f := armedFixture(t)
	must(t, f.Trip("T1", 42))
	count := len(f.Snapshot().Events)
	for range 100 {
		must(t, f.Trip("T1", 42))
	}
	if got := len(f.Snapshot().Events); got != count {
		t.Errorf("events = %d, want %d", got, count)
	}
}

func TestArmNeedsReadyTurretAndSilentTurretGoesOffline(t *testing.T) {
	f := newFixture(t, filepath.Join(t.TempDir(), "turrets.json"))
	must(t, f.Register("AA:BB:CC:DD:EE:01"))
	must(t, f.Status("T1", StateCalibrating))
	if err := f.Arm(); !errors.Is(err, ErrNotReady) {
		t.Fatalf("arm while calibrating: %v", err)
	}
	must(t, f.Status("T1", StateReady))
	f.clock = f.clock.Add(OfflineAfter + time.Second)
	f.CheckOnline()
	if f.Snapshot().Turrets[0].Online {
		t.Fatal("silent turret is still online")
	}
	if err := f.Arm(); !errors.Is(err, ErrNotReady) {
		t.Fatalf("arm while offline: %v", err)
	}
	must(t, f.Status("T1", StateReady))
	must(t, f.Arm())
}

func TestInvalidInputIsRejected(t *testing.T) {
	f := armedFixture(t)
	valid := f.Snapshot().Turrets[0].Settings
	for name, change := range map[string]func(*Settings){
		"blank name":  func(s *Settings) { s.Name = "  " },
		"speed":       func(s *Settings) { s.SweepSpeed = 121 },
		"pause":       func(s *Settings) { s.PauseMs = -1 },
		"start angle": func(s *Settings) { s.StartAngle = 81 },
	} {
		s := valid
		change(&s)
		var invalid ValidationError
		if err := f.Update("T1", s); !errors.As(err, &invalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if f.Register("../evil") == nil || f.Status("T1", "dancing") == nil || !errors.Is(f.Status("T9", StateReady), ErrNotFound) {
		t.Error("invalid turret message accepted")
	}
}

func TestCorruptDataFileIsReported(t *testing.T) {
	path := filepath.Join(t.TempDir(), "turrets.json")
	must(t, os.WriteFile(path, []byte("{"), 0o600))
	if _, err := New(path, &fakeMessenger{}, &fakeSiren{}); err == nil {
		t.Fatal("no error")
	}
}
