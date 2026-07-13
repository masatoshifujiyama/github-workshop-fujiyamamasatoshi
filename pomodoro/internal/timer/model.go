package timer

import "time"

// Status represents the lifecycle status of a timer session.
type Status string

const (
	StatusIdle     Status = "idle"
	StatusRunning  Status = "running"
	StatusPaused   Status = "paused"
	StatusFinished Status = "finished"
)

// SessionType identifies which kind of session is active.
type SessionType string

const (
	SessionWork       SessionType = "work"
	SessionShortBreak SessionType = "short_break"
	SessionLongBreak  SessionType = "long_break"
)

// State is a snapshot of the timer state returned to callers.
type State struct {
	Status           Status      `json:"status"`
	SessionType      SessionType `json:"sessionType"`
	DurationSec      int         `json:"durationSec"`
	RemainingSec     int         `json:"remainingSec"`
	StartedAt        *time.Time  `json:"startedAt,omitempty"`
	BaseRemainingSec int         `json:"baseRemainingSec"`
	CycleIndex       int         `json:"cycleIndex"`
}

// Config defines initial durations for each session type.
type Config struct {
	WorkDurationSec       int
	ShortBreakDurationSec int
	LongBreakDurationSec  int
	LongBreakInterval     int
}

// DefaultConfig returns MVP-aligned default durations.
func DefaultConfig() Config {
	return Config{
		WorkDurationSec:       25 * 60,
		ShortBreakDurationSec: 5 * 60,
		LongBreakDurationSec:  15 * 60,
		LongBreakInterval:     4,
	}
}
