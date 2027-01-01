// Package siren switches a siren or buzzer that is connected to a GPIO pin.
package siren

// None is used when no siren is connected.
type None struct{}

func (None) Set(bool) {}
