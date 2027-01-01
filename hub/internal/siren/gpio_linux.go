package siren

import (
	"log/slog"

	"github.com/warthog618/go-gpiocdev"
)

// GPIO drives the gate of the siren's MOSFET.
type GPIO struct {
	line *gpiocdev.Line
}

// Open claims a GPIO pin (BCM numbering) as an output that starts off.
func Open(pin int) (*GPIO, error) {
	line, err := gpiocdev.RequestLine("gpiochip0", pin, gpiocdev.AsOutput(0), gpiocdev.WithConsumer("lasertheft-siren"))
	if err != nil {
		return nil, err
	}
	return &GPIO{line: line}, nil
}

func (g *GPIO) Set(on bool) {
	value := 0
	if on {
		value = 1
	}
	if err := g.line.SetValue(value); err != nil {
		slog.Error("could not switch siren", "on", on, "error", err)
	}
}
