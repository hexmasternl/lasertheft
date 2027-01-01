package server_test

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/hexmasternl/lasertheft/hub/internal/broker"
	"github.com/hexmasternl/lasertheft/hub/internal/game"
	"github.com/hexmasternl/lasertheft/hub/internal/server"
	"github.com/hexmasternl/lasertheft/hub/internal/siren"
)

const timeout = 5 * time.Second

// TestGame plays a round with a real MQTT client and the web API.
func TestGame(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	mqttAddr := l.Addr().String()
	l.Close()

	b, err := broker.New(mqttAddr)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	hub, err := game.New(filepath.Join(t.TempDir(), "turrets.json"), b, siren.None{})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Start(hub); err != nil {
		t.Fatal(err)
	}
	web := httptest.NewServer(server.New(hub, fstest.MapFS{"index.html": {Data: []byte("the app")}}))
	defer web.Close()

	// The turret connects and registers.
	received := make(chan string, 20)
	client := mqtt.NewClient(mqtt.NewClientOptions().AddBroker("tcp://" + mqttAddr).SetClientID("test"))
	wait(t, client.Connect())
	defer client.Disconnect(0)
	onMessage := func(_ mqtt.Client, m mqtt.Message) { received <- m.Topic() + " " + string(m.Payload()) }
	wait(t, client.Subscribe("lasertheft/register/aabbccddee01", 1, onMessage))
	wait(t, client.Publish("lasertheft/register", 1, false, `{"mac":"AA:BB:CC:DD:EE:01"}`))
	expect(t, received, `lasertheft/register/aabbccddee01 {"id":"T1"}`)

	// Retained messages arrive even though the turret subscribes late.
	wait(t, client.Subscribe("lasertheft/turret/T1/config", 1, onMessage))
	expect(t, received, `lasertheft/turret/T1/config {"enabled":true,"sweepSpeed":50,"pauseMs":500,"startAngle":40}`)
	wait(t, client.Subscribe("lasertheft/all/state", 1, onMessage))
	expect(t, received, `lasertheft/all/state {"alarm":false,"armed":false}`)
	wait(t, client.Subscribe("lasertheft/turret/T1/command", 1, onMessage))

	// A browser follows the state.
	resp, err := http.Get(web.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	snapshots := make(chan game.Snapshot, 50)
	go func() {
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(nil, 1<<20)
		for scanner.Scan() {
			if data, ok := strings.CutPrefix(scanner.Text(), "data: "); ok {
				var s game.Snapshot
				if json.Unmarshal([]byte(data), &s) == nil {
					snapshots <- s
				}
			}
		}
	}()
	until := func(what string, ok func(game.Snapshot) bool) {
		t.Helper()
		deadline := time.After(timeout)
		for {
			select {
			case s := <-snapshots:
				if ok(s) {
					return
				}
			case <-deadline:
				t.Fatalf("browser did not see: %s", what)
			}
		}
	}
	request := func(method, path, body string, want int) {
		t.Helper()
		r, _ := http.NewRequest(method, web.URL+path, strings.NewReader(body))
		resp, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s %s = %d, want %d", method, path, resp.StatusCode, want)
		}
	}

	request("POST", "/api/arm", "", http.StatusConflict)
	wait(t, client.Publish("lasertheft/turret/T1/battery", 1, false, `{"millivolts":7600}`))
	wait(t, client.Publish("lasertheft/turret/T1/status", 1, false, `{"state":"ready"}`))
	until("ready turret with battery", func(s game.Snapshot) bool {
		return len(s.Turrets) == 1 && s.Turrets[0].State == "ready" && s.Turrets[0].Millivolts == 7600
	})

	request("PUT", "/api/turrets/T1", `{"name":"Vault","enabled":true,"sweepSpeed":90,"pauseMs":0,"startAngle":0}`, http.StatusNoContent)
	expect(t, received, `lasertheft/turret/T1/config {"enabled":true,"sweepSpeed":90,"pauseMs":0,"startAngle":0}`)
	request("PUT", "/api/turrets/T1", `{"name":"Vault","sweepSpeed":900}`, http.StatusBadRequest)
	request("PUT", "/api/turrets/T1", `nonsense`, http.StatusBadRequest)
	request("POST", "/api/turrets/T1/calibrate", "", http.StatusNoContent)
	expect(t, received, `lasertheft/turret/T1/command {"command":"calibrate"}`)
	request("POST", "/api/turrets/T9/calibrate", "", http.StatusNotFound)

	request("POST", "/api/arm", "", http.StatusNoContent)
	expect(t, received, `lasertheft/all/state {"alarm":false,"armed":true}`)
	wait(t, client.Publish("lasertheft/turret/T1/trip", 1, false, `{"angle":42}`))
	expect(t, received, `lasertheft/all/state {"alarm":true,"armed":true}`)
	until("alarm", func(s game.Snapshot) bool { return s.Alarm != nil && s.Alarm.TurretID == "T1" && s.Alarm.Angle == 42 })
	request("DELETE", "/api/alarm", "", http.StatusNoContent)
	expect(t, received, `lasertheft/all/state {"alarm":false,"armed":true}`)
	request("POST", "/api/disarm", "", http.StatusNoContent)
	expect(t, received, `lasertheft/all/state {"alarm":false,"armed":false}`)

	request("GET", "/", "", http.StatusOK)
	request("GET", "/api/unknown", "", http.StatusNotFound)
	r, _ := http.NewRequest("POST", web.URL+"/api/alarm", nil)
	r.Header.Set("Origin", "http://evil.example")
	resp2, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin request = %d", resp2.StatusCode)
	}
}

func wait(t *testing.T, token mqtt.Token) {
	t.Helper()
	if !token.WaitTimeout(timeout) {
		t.Fatal("MQTT timeout")
	}
	if token.Error() != nil {
		t.Fatal(token.Error())
	}
}

func expect(t *testing.T, received <-chan string, want string) {
	t.Helper()
	select {
	case got := <-received:
		if got != want {
			t.Fatalf("turret received %s, want %s", got, want)
		}
	case <-time.After(timeout):
		t.Fatalf("turret did not receive %s", want)
	}
}
