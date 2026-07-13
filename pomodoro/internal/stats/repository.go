package stats

import "time"

// TodayStats stores today's aggregated progress.
type TodayStats struct {
	CompletedPomodoros int `json:"completedPomodoros"`
	FocusedSec         int `json:"focusedSec"`
}

// Repository provides persistence port for stats.
type Repository interface {
	Today(now time.Time) (TodayStats, error)
	AddCompletedWork(now time.Time, focusedSec int) (TodayStats, error)
}
