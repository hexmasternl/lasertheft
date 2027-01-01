// Package broker runs the MQTT broker and translates between MQTT and the game.
package broker

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"

	"github.com/hexmasternl/lasertheft/hub/internal/game"
)

const (
	registerTopic = "lasertheft/register"
	turretPrefix  = "lasertheft/turret/"
	stateTopic    = "lasertheft/all/state"
)

// Broker is an MQTT broker that also acts as the game's Messenger.
type Broker struct {
	server *mqtt.Server
}

// New creates a broker that will listen on addr, such as ":1883".
func New(addr string) (*Broker, error) {
	s := mqtt.New(&mqtt.Options{
		InlineClient: true,
		Logger:       slog.New(slog.DiscardHandler), // The game logs what matters.
	})
	// Access is controlled by the password of the hub's own Wi-Fi network.
	if err := s.AddHook(new(auth.AllowHook), nil); err != nil {
		return nil, err
	}
	if err := s.AddListener(listeners.NewTCP(listeners.Config{ID: "tcp", Address: addr})); err != nil {
		return nil, fmt.Errorf("listen for MQTT on %s: %w", addr, err)
	}
	return &Broker{server: s}, nil
}

// Start passes turret messages to the hub and begins accepting connections.
func (b *Broker) Start(hub *game.Hub) error {
	filters := []string{
		registerTopic,
		turretPrefix + "+/status",
		turretPrefix + "+/trip",
		turretPrefix + "+/battery",
	}
	for i, filter := range filters {
		err := b.server.Subscribe(filter, i+1, func(_ *mqtt.Client, _ packets.Subscription, pk packets.Packet) {
			if err := dispatch(hub, pk.TopicName, pk.Payload); err != nil {
				slog.Warn("ignored MQTT message", "topic", pk.TopicName, "error", err)
			}
		})
		if err != nil {
			return err
		}
	}
	return b.server.Serve()
}

// Close disconnects all turrets.
func (b *Broker) Close() error { return b.server.Close() }

func dispatch(hub *game.Hub, topic string, payload []byte) error {
	var m struct {
		MAC        string `json:"mac"`
		State      string `json:"state"`
		Angle      int    `json:"angle"`
		Millivolts int    `json:"millivolts"`
	}
	if err := json.Unmarshal(payload, &m); err != nil {
		return err
	}
	if topic == registerTopic {
		return hub.Register(m.MAC)
	}
	id, kind, _ := strings.Cut(strings.TrimPrefix(topic, turretPrefix), "/")
	switch kind {
	case "status":
		return hub.Status(id, m.State)
	case "trip":
		return hub.Trip(id, m.Angle)
	case "battery":
		return hub.Battery(id, m.Millivolts)
	}
	return fmt.Errorf("unexpected topic")
}

func (b *Broker) AssignID(mac, id string) {
	b.publish(registerTopic+"/"+mac, map[string]string{"id": id}, false)
}

func (b *Broker) SendProfile(id string, p game.Profile) {
	b.publish(turretPrefix+id+"/config", p, true)
}

func (b *Broker) ClearProfile(id string) {
	b.send(turretPrefix+id+"/config", nil, true) // An empty message removes the retained one.
}

func (b *Broker) Calibrate(id string) {
	b.publish(turretPrefix+id+"/command", map[string]string{"command": "calibrate"}, false)
}

func (b *Broker) SendGameState(armed, alarm bool) {
	b.publish(stateTopic, map[string]bool{"armed": armed, "alarm": alarm}, true)
}

func (b *Broker) publish(topic string, message any, retain bool) {
	payload, err := json.Marshal(message)
	if err != nil {
		slog.Error("could not encode MQTT message", "topic", topic, "error", err)
		return
	}
	b.send(topic, payload, retain)
}

func (b *Broker) send(topic string, payload []byte, retain bool) {
	if err := b.server.Publish(topic, payload, retain, 1); err != nil {
		slog.Error("could not publish MQTT message", "topic", topic, "error", err)
	}
}
