// Turretsim simulates turrets, to develop and test the hub without hardware.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	hub := flag.String("hub", "tcp://localhost:1883", "MQTT address of the hub")
	count := flag.Int("count", 3, "number of turrets")
	tripEvery := flag.Duration("trip-every", 0, "interval between trips per turret while armed, or 0 for none")
	flag.Parse()

	var wg sync.WaitGroup
	for i := range *count {
		wg.Go(func() { simulate(*hub, fmt.Sprintf("0200000000%02x", i+1), *tripEvery) })
	}
	wg.Wait()
}

func simulate(hub, mac string, tripEvery time.Duration) {
	ids := make(chan string, 1)
	calibrate := make(chan struct{}, 1)
	armed := make(chan bool, 10)

	client := mqtt.NewClient(mqtt.NewClientOptions().AddBroker(hub).SetClientID("turret-" + mac))
	check(client.Connect())
	check(client.Subscribe("lasertheft/register/"+mac, 1, func(_ mqtt.Client, m mqtt.Message) {
		var reply struct{ ID string }
		if json.Unmarshal(m.Payload(), &reply) == nil {
			ids <- reply.ID
		}
	}))
	publish := func(topic string, message any) {
		payload, _ := json.Marshal(message)
		client.Publish(topic, 1, false, payload)
	}
	publish("lasertheft/register", map[string]string{"mac": mac})
	id := <-ids
	prefix := "lasertheft/turret/" + id + "/"
	log.Printf("%s registered as %s", mac, id)

	check(client.Subscribe(prefix+"config", 1, func(_ mqtt.Client, m mqtt.Message) {
		log.Printf("%s config %s", id, m.Payload())
	}))
	check(client.Subscribe(prefix+"command", 1, func(mqtt.Client, mqtt.Message) {
		select {
		case calibrate <- struct{}{}:
		default:
		}
	}))
	check(client.Subscribe("lasertheft/all/state", 1, func(_ mqtt.Client, m mqtt.Message) {
		var state struct{ Armed, Alarm bool }
		if json.Unmarshal(m.Payload(), &state) == nil {
			armed <- state.Armed && !state.Alarm
		}
	}))

	state := "calibrating"
	report := func() { publish(prefix+"status", map[string]string{"state": state}) }
	report()
	publish(prefix+"battery", map[string]int{"millivolts": 7000 + rand.IntN(1300)})
	ready := time.After(3 * time.Second)
	heartbeat := time.Tick(5 * time.Second)
	var trips <-chan time.Time
	if tripEvery > 0 {
		trips = time.Tick(tripEvery)
	}
	guarding := false
	for {
		select {
		case <-calibrate:
			state = "calibrating"
			ready = time.After(3 * time.Second)
			report()
		case <-ready:
			state = "ready"
			report()
		case <-heartbeat:
			report()
		case guarding = <-armed:
		case <-trips:
			if guarding && state == "ready" {
				publish(prefix+"trip", map[string]int{"angle": 40 + rand.IntN(100)})
			}
		}
	}
}

func check(t mqtt.Token) {
	if t.Wait(); t.Error() != nil {
		log.Fatal(t.Error())
	}
}
