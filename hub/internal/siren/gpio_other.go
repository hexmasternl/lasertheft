//go:build !linux

package siren

import "errors"

// Open is only supported on the Raspberry Pi.
func Open(int) (None, error) {
	return None{}, errors.New("GPIO is only available on Linux")
}
