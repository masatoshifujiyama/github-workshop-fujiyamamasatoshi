package timer

import "time"

// Clock abstracts the current time for deterministic tests.
type Clock interface {
	Now() time.Time
}

// RealClock provides wall-clock time.
type RealClock struct{}

// Now returns the current local time.
func (RealClock) Now() time.Time {
	return time.Now()
}
