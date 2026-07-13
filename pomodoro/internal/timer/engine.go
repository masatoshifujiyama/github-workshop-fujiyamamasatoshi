package timer

import (
	"errors"
	"sync"
	"time"

	"pomodoro/internal/stats"
)

var (
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrAlreadyRunning    = errors.New("timer is already running")
)

// Engine owns timer state and applies domain transitions safely.
type Engine struct {
	mu        sync.Mutex
	clock     Clock
	cfg       Config
	state     State
	statsRepo stats.Repository
}

// Snapshot is the API-oriented response payload.
type Snapshot struct {
	CurrentState State            `json:"currentState"`
	TodayStats   stats.TodayStats `json:"todayStats"`
}

// NewEngine constructs an engine with idle work-session state.
func NewEngine(clock Clock, cfg Config) *Engine {
	return NewEngineWithStats(clock, cfg, stats.NewMemoryRepository())
}

// NewEngineWithStats constructs an engine with explicit stats repository.
func NewEngineWithStats(clock Clock, cfg Config, repo stats.Repository) *Engine {
	if clock == nil {
		clock = RealClock{}
	}
	cfg = normalizeConfig(cfg)
	if repo == nil {
		repo = stats.NewMemoryRepository()
	}

	initial := State{
		Status:           StatusIdle,
		SessionType:      SessionWork,
		DurationSec:      cfg.WorkDurationSec,
		RemainingSec:     cfg.WorkDurationSec,
		BaseRemainingSec: cfg.WorkDurationSec,
		CycleIndex:       0,
	}

	return &Engine{
		clock:     clock,
		cfg:       cfg,
		state:     initial,
		statsRepo: repo,
	}
}

// CurrentState returns a calculated snapshot based on current time.
func (e *Engine) CurrentState() State {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.currentStateLocked()
}

// Snapshot returns state and today's stats as one payload.
func (e *Engine) Snapshot() (Snapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	state := e.currentStateLocked()
	today, err := e.statsRepo.Today(e.clock.Now())
	if err != nil {
		return Snapshot{}, err
	}

	return Snapshot{CurrentState: state, TodayStats: today}, nil
}

// Start begins idle timer or resumes a paused timer.
func (e *Engine) Start() (State, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	now := e.clock.Now()
	e.refreshLocked(now)

	switch e.state.Status {
	case StatusIdle:
		e.state.Status = StatusRunning
		e.state.BaseRemainingSec = e.state.RemainingSec
		e.state.StartedAt = &now
		return e.currentStateLocked(), nil
	case StatusPaused:
		e.state.Status = StatusRunning
		e.state.BaseRemainingSec = e.state.RemainingSec
		e.state.StartedAt = &now
		return e.currentStateLocked(), nil
	case StatusRunning:
		return e.currentStateLocked(), ErrAlreadyRunning
	default:
		return e.currentStateLocked(), ErrInvalidTransition
	}
}

// Pause stops a running timer while preserving remaining seconds.
func (e *Engine) Pause() (State, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	now := e.clock.Now()
	e.refreshLocked(now)

	if e.state.Status != StatusRunning {
		return e.currentStateLocked(), ErrInvalidTransition
	}

	e.state.Status = StatusPaused
	e.state.BaseRemainingSec = e.state.RemainingSec
	e.state.StartedAt = nil

	return e.currentStateLocked(), nil
}

// Reset returns to idle and restores the default work duration.
func (e *Engine) Reset() State {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.state = e.newStateForSession(StatusIdle, SessionWork)
	e.state.CycleIndex = 0

	return e.state
}

// Skip ends current session and advances to the next one.
func (e *Engine) Skip() (State, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	now := e.clock.Now()
	e.refreshLocked(now)

	if e.state.Status == StatusFinished {
		return e.currentStateLocked(), ErrInvalidTransition
	}

	if err := e.advanceSessionLocked(now, false); err != nil {
		return e.currentStateLocked(), err
	}

	return e.currentStateLocked(), nil
}

func (e *Engine) currentStateLocked() State {
	e.refreshLocked(e.clock.Now())
	return e.state
}

func (e *Engine) refreshLocked(now time.Time) {
	if e.state.Status != StatusRunning || e.state.StartedAt == nil {
		return
	}

	elapsed := int(now.Sub(*e.state.StartedAt).Seconds())
	if elapsed < 0 {
		elapsed = 0
	}

	remaining := e.state.BaseRemainingSec - elapsed
	if remaining <= 0 {
		_ = e.advanceSessionLocked(now, true)
		return
	}

	e.state.RemainingSec = remaining
}

func (e *Engine) advanceSessionLocked(now time.Time, completed bool) error {
	current := e.state.SessionType
	cycleIndex := e.state.CycleIndex

	if current == SessionWork {
		if completed {
			if _, err := e.statsRepo.AddCompletedWork(now, e.state.DurationSec); err != nil {
				return err
			}
			cycleIndex++
		}

		next := SessionShortBreak
		if completed && cycleIndex > 0 && cycleIndex%e.cfg.LongBreakInterval == 0 {
			next = SessionLongBreak
		}

		e.state = e.newStateForSession(StatusIdle, next)
		e.state.CycleIndex = cycleIndex
		return nil
	}

	e.state = e.newStateForSession(StatusIdle, SessionWork)
	e.state.CycleIndex = cycleIndex
	return nil
}

func (e *Engine) newStateForSession(status Status, session SessionType) State {
	duration := e.durationBySession(session)
	return State{
		Status:           status,
		SessionType:      session,
		DurationSec:      duration,
		RemainingSec:     duration,
		BaseRemainingSec: duration,
	}
}

func (e *Engine) durationBySession(session SessionType) int {
	switch session {
	case SessionShortBreak:
		return e.cfg.ShortBreakDurationSec
	case SessionLongBreak:
		return e.cfg.LongBreakDurationSec
	default:
		return e.cfg.WorkDurationSec
	}
}

func normalizeConfig(cfg Config) Config {
	defaults := DefaultConfig()
	if cfg.WorkDurationSec <= 0 {
		cfg.WorkDurationSec = defaults.WorkDurationSec
	}
	if cfg.ShortBreakDurationSec <= 0 {
		cfg.ShortBreakDurationSec = defaults.ShortBreakDurationSec
	}
	if cfg.LongBreakDurationSec <= 0 {
		cfg.LongBreakDurationSec = defaults.LongBreakDurationSec
	}
	if cfg.LongBreakInterval <= 0 {
		cfg.LongBreakInterval = defaults.LongBreakInterval
	}
	return cfg
}
