package stats

import (
	"sync"
	"time"
)

// MemoryRepository stores per-day stats in memory.
type MemoryRepository struct {
	mu   sync.Mutex
	data map[string]TodayStats
}

// NewMemoryRepository creates an in-memory stats repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{data: make(map[string]TodayStats)}
}

func (r *MemoryRepository) Today(now time.Time) (TodayStats, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.data[dayKey(now)], nil
}

func (r *MemoryRepository) AddCompletedWork(now time.Time, focusedSec int) (TodayStats, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := dayKey(now)
	current := r.data[key]
	current.CompletedPomodoros++
	current.FocusedSec += focusedSec
	r.data[key] = current

	return current, nil
}

func dayKey(now time.Time) string {
	return now.Local().Format("2006-01-02")
}
