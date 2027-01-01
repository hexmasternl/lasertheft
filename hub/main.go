// The hub controls the laser turrets and hosts the web interface.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hexmasternl/lasertheft/hub/internal/broker"
	"github.com/hexmasternl/lasertheft/hub/internal/game"
	"github.com/hexmasternl/lasertheft/hub/internal/server"
	"github.com/hexmasternl/lasertheft/hub/internal/siren"
	"github.com/hexmasternl/lasertheft/hub/web"
)

func main() {
	httpAddr := flag.String("http", ":8080", "address of the web interface")
	mqttAddr := flag.String("mqtt", ":1883", "address of the MQTT broker")
	dataFile := flag.String("data", "data/turrets.json", "file that stores the known turrets")
	sirenPin := flag.Int("siren-pin", -1, "GPIO pin (BCM) that switches the siren, or -1 for none")
	flag.Parse()

	if err := run(*httpAddr, *mqttAddr, *dataFile, *sirenPin); err != nil {
		slog.Error("hub stopped", "error", err)
		os.Exit(1)
	}
}

func run(httpAddr, mqttAddr, dataFile string, sirenPin int) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var alarm game.Siren = siren.None{}
	if sirenPin >= 0 {
		gpio, err := siren.Open(sirenPin)
		if err != nil {
			return fmt.Errorf("open siren pin %d: %w", sirenPin, err)
		}
		defer gpio.Set(false)
		alarm = gpio
	}

	mqtt, err := broker.New(mqttAddr)
	if err != nil {
		return err
	}
	defer mqtt.Close()
	hub, err := game.New(dataFile, mqtt, alarm)
	if err != nil {
		return err
	}
	if err := mqtt.Start(hub); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              httpAddr,
		Handler:           server.New(hub, web.Files()),
		ReadHeaderTimeout: 5 * time.Second,
		// Ends the open event streams on shutdown.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("hub started", "http", httpAddr, "mqtt", mqttAddr)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			hub.CheckOnline()
		case err := <-failed:
			return err
		case <-ctx.Done():
			slog.Info("hub stopping")
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
				return err
			}
			return nil
		}
	}
}
