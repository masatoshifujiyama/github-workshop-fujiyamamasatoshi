package timer

import (
	"errors"
	"testing"
	"time"
)

type fakeClock struct {
	now time.Time
}

func (f *fakeClock) Now() time.Time {
	return f.now
}

func (f *fakeClock) Advance(d time.Duration) {
	f.now = f.now.Add(d)
}

func TestEngine_StartFromIdle(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{WorkDurationSec: 1500})

	state, err := engine.Start()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if state.Status != StatusRunning {
		t.Fatalf("status = %s, want %s", state.Status, StatusRunning)
	}
	if state.RemainingSec != 1500 {
		t.Fatalf("remaining = %d, want 1500", state.RemainingSec)
	}
}

func TestEngine_PauseFromRunning(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{WorkDurationSec: 1500})

	if _, err := engine.Start(); err != nil {
		t.Fatalf("start error: %v", err)
	}
	clock.Advance(5 * time.Minute)

	state, err := engine.Pause()
	if err != nil {
		t.Fatalf("pause error: %v", err)
	}
	if state.Status != StatusPaused {
		t.Fatalf("status = %s, want %s", state.Status, StatusPaused)
	}
	if state.RemainingSec != 1200 {
		t.Fatalf("remaining = %d, want 1200", state.RemainingSec)
	}
}

func TestEngine_ResumeFromPaused(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{WorkDurationSec: 1500})

	if _, err := engine.Start(); err != nil {
		t.Fatalf("start error: %v", err)
	}
	clock.Advance(2 * time.Minute)
	if _, err := engine.Pause(); err != nil {
		t.Fatalf("pause error: %v", err)
	}
	clock.Advance(30 * time.Second)

	if _, err := engine.Start(); err != nil {
		t.Fatalf("resume error: %v", err)
	}
	clock.Advance(90 * time.Second)

	state := engine.CurrentState()
	if state.Status != StatusRunning {
		t.Fatalf("status = %s, want %s", state.Status, StatusRunning)
	}
	if state.RemainingSec != 1290 {
		t.Fatalf("remaining = %d, want 1290", state.RemainingSec)
	}
}

func TestEngine_Reset(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{WorkDurationSec: 1500})

	if _, err := engine.Start(); err != nil {
		t.Fatalf("start error: %v", err)
	}
	clock.Advance(3 * time.Minute)
	if _, err := engine.Pause(); err != nil {
		t.Fatalf("pause error: %v", err)
	}

	state := engine.Reset()
	if state.Status != StatusIdle {
		t.Fatalf("status = %s, want %s", state.Status, StatusIdle)
	}
	if state.RemainingSec != 1500 {
		t.Fatalf("remaining = %d, want 1500", state.RemainingSec)
	}
	if state.StartedAt != nil {
		t.Fatal("startedAt must be nil after reset")
	}
}

func TestEngine_InvalidTransition(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{WorkDurationSec: 1500})

	if _, err := engine.Pause(); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("pause error = %v, want %v", err, ErrInvalidTransition)
	}
}

func TestEngine_StartWhileRunningReturnsAlreadyRunning(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{WorkDurationSec: 1500})

	if _, err := engine.Start(); err != nil {
		t.Fatalf("start error: %v", err)
	}

	if _, err := engine.Start(); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second start error = %v, want %v", err, ErrAlreadyRunning)
	}
}

func TestEngine_WorkCompletionMovesToBreakAndAddsStats(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{
		WorkDurationSec:       10,
		ShortBreakDurationSec: 3,
		LongBreakDurationSec:  8,
		LongBreakInterval:     2,
	})

	if _, err := engine.Start(); err != nil {
		t.Fatalf("start error: %v", err)
	}
	clock.Advance(11 * time.Second)

	state := engine.CurrentState()
	if state.Status != StatusIdle {
		t.Fatalf("status = %s, want %s", state.Status, StatusIdle)
	}
	if state.SessionType != SessionShortBreak {
		t.Fatalf("session = %s, want %s", state.SessionType, SessionShortBreak)
	}
	if state.RemainingSec != 3 {
		t.Fatalf("remaining = %d, want 3", state.RemainingSec)
	}
	if state.CycleIndex != 1 {
		t.Fatalf("cycleIndex = %d, want 1", state.CycleIndex)
	}

	snap, err := engine.Snapshot()
	if err != nil {
		t.Fatalf("snapshot error: %v", err)
	}
	if snap.TodayStats.CompletedPomodoros != 1 {
		t.Fatalf("completedPomodoros = %d, want 1", snap.TodayStats.CompletedPomodoros)
	}
	if snap.TodayStats.FocusedSec != 10 {
		t.Fatalf("focusedSec = %d, want 10", snap.TodayStats.FocusedSec)
	}
}

func TestEngine_LongBreakRule(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{
		WorkDurationSec:       5,
		ShortBreakDurationSec: 2,
		LongBreakDurationSec:  7,
		LongBreakInterval:     2,
	})

	if _, err := engine.Start(); err != nil {
		t.Fatalf("start #1 error: %v", err)
	}
	clock.Advance(6 * time.Second)
	if s := engine.CurrentState(); s.SessionType != SessionShortBreak {
		t.Fatalf("after work #1 session = %s, want %s", s.SessionType, SessionShortBreak)
	}
	if _, err := engine.Start(); err != nil {
		t.Fatalf("start short break error: %v", err)
	}
	clock.Advance(3 * time.Second)
	if s := engine.CurrentState(); s.SessionType != SessionWork {
		t.Fatalf("after short break session = %s, want %s", s.SessionType, SessionWork)
	}

	if _, err := engine.Start(); err != nil {
		t.Fatalf("start #2 error: %v", err)
	}
	clock.Advance(6 * time.Second)

	state := engine.CurrentState()
	if state.SessionType != SessionLongBreak {
		t.Fatalf("session = %s, want %s", state.SessionType, SessionLongBreak)
	}
	if state.RemainingSec != 7 {
		t.Fatalf("remaining = %d, want 7", state.RemainingSec)
	}
	if state.CycleIndex != 2 {
		t.Fatalf("cycleIndex = %d, want 2", state.CycleIndex)
	}
}

func TestEngine_SkipMovesToNextSessionWithoutStats(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{
		WorkDurationSec:       10,
		ShortBreakDurationSec: 3,
		LongBreakDurationSec:  8,
		LongBreakInterval:     4,
	})

	state, err := engine.Skip()
	if err != nil {
		t.Fatalf("skip error: %v", err)
	}
	if state.SessionType != SessionShortBreak {
		t.Fatalf("session = %s, want %s", state.SessionType, SessionShortBreak)
	}
	if state.CycleIndex != 0 {
		t.Fatalf("cycleIndex = %d, want 0", state.CycleIndex)
	}

	snap, err := engine.Snapshot()
	if err != nil {
		t.Fatalf("snapshot error: %v", err)
	}
	if snap.TodayStats.CompletedPomodoros != 0 {
		t.Fatalf("completedPomodoros = %d, want 0", snap.TodayStats.CompletedPomodoros)
	}
}

func TestEngine_NormalizeConfig_DefaultsWhenInvalid(t *testing.T) {
	clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := NewEngine(clock, Config{})

	state := engine.CurrentState()
	if state.DurationSec != 25*60 {
		t.Fatalf("duration = %d, want 1500", state.DurationSec)
	}
}

func TestEngine_TransitionErrors_TableDriven(t *testing.T) {
	tests := []struct {
		name   string
		action func(e *Engine) error
		want   error
	}{
		{
			name: "pause from idle",
			action: func(e *Engine) error {
				_, err := e.Pause()
				return err
			},
			want: ErrInvalidTransition,
		},
		{
			name: "double start",
			action: func(e *Engine) error {
				if _, err := e.Start(); err != nil {
					return err
				}
				_, err := e.Start()
				return err
			},
			want: ErrAlreadyRunning,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := &fakeClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
			engine := NewEngine(clock, Config{WorkDurationSec: 1500})
			if err := tt.action(engine); !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}
