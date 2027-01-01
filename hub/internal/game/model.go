// Package game holds the state and rules of the laser game.
package game

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Turret states, as reported by the turrets.
const (
	StateRegistered        = "registered"
	StateCalibrating       = "calibrating"
	StateCalibrationFailed = "calibration_failed"
	StateReady             = "ready"
)

const (
	sweepRange    = 100 // degrees covered by one sweep
	servoRange    = 180 // degrees the servo can reach
	maxNameLength = 40
)

var (
	ErrNotFound = errors.New("turret not found")
	ErrNotReady = errors.New("no enabled turret is online and ready")
)

// ValidationError describes input that the user can correct.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

// Profile holds the settings that the hub sends to a turret.
type Profile struct {
	Enabled    bool `json:"enabled"`
	SweepSpeed int  `json:"sweepSpeed"` // degrees per second
	PauseMs    int  `json:"pauseMs"`    // pause at each end of a sweep
	StartAngle int  `json:"startAngle"` // degrees
}

func defaultProfile() Profile {
	return Profile{Enabled: true, SweepSpeed: 50, PauseMs: 500, StartAngle: 40}
}

func (p Profile) validate() error {
	switch {
	case p.SweepSpeed < 10 || p.SweepSpeed > 120:
		return ValidationError("sweep speed must be 10 to 120 degrees per second")
	case p.PauseMs < 0 || p.PauseMs > 10000:
		return ValidationError("pause must be 0 to 10000 ms")
	case p.StartAngle < 0 || p.StartAngle > servoRange-sweepRange:
		return ValidationError(fmt.Sprintf("start angle must be 0 to %d degrees", servoRange-sweepRange))
	}
	return nil
}

// Settings are the turret properties a user can change.
type Settings struct {
	Name string `json:"name"`
	Profile
}

func (s *Settings) normalize() error {
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" || len([]rune(s.Name)) > maxNameLength {
		return ValidationError(fmt.Sprintf("name must be 1 to %d characters", maxNameLength))
	}
	return s.validate()
}

// Turret is the view of a turret that is sent to the web interface.
type Turret struct {
	ID string `json:"id"`
	Settings
	State      string `json:"state"`
	Online     bool   `json:"online"`
	Millivolts int    `json:"millivolts"` // 0 when unknown
}

// Alarm describes what set off the alarm. TurretID is empty for a manual alarm.
type Alarm struct {
	TurretID string    `json:"turretId"`
	Angle    int       `json:"angle"`
	Time     time.Time `json:"time"`
}

// Event is an entry in the activity log.
type Event struct {
	Seq  int       `json:"seq"`
	Time time.Time `json:"time"`
	Text string    `json:"text"`
}

// Snapshot is the complete state shown by the web interface.
type Snapshot struct {
	// Now lets browsers correct for the Pi, which has no battery-backed clock.
	Now     time.Time `json:"now"`
	Armed   bool      `json:"armed"`
	Alarm   *Alarm    `json:"alarm"`
	Turrets []Turret  `json:"turrets"`
	Events  []Event   `json:"events"` // newest first
}
