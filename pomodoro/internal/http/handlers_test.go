package apphttp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"pomodoro/internal/timer"
)

type testClock struct {
	now time.Time
}

func (c *testClock) Now() time.Time {
	return c.now
}

func (c *testClock) Advance(d time.Duration) {
	c.now = c.now.Add(d)
}

func setupServer() (*httptest.Server, *testClock) {
	clock := &testClock{now: time.Date(2026, 7, 13, 10, 0, 0, 0, time.UTC)}
	engine := timer.NewEngineWithStats(clock, timer.Config{
		WorkDurationSec:       5,
		ShortBreakDurationSec: 2,
		LongBreakDurationSec:  7,
		LongBreakInterval:     2,
	}, nil)

	mux := http.NewServeMux()
	NewAPIHandler(engine).Register(mux)
	return httptest.NewServer(mux), clock
}

func TestAPI_State(t *testing.T) {
	ts, _ := setupServer()
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatalf("GET /api/state error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var payload struct {
		CurrentState timer.State `json:"currentState"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if payload.CurrentState.Status != timer.StatusIdle {
		t.Fatalf("status = %s, want %s", payload.CurrentState.Status, timer.StatusIdle)
	}
}

func TestAPI_InvalidTransition(t *testing.T) {
	ts, _ := setupServer()
	defer ts.Close()

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/pause", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/pause error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want 409", resp.StatusCode)
	}
}

func TestAPI_StartPauseResetAndSkip(t *testing.T) {
	ts, _ := setupServer()
	defer ts.Close()

	post := func(path string) timer.State {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST %s error: %v", path, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("POST %s status = %d, want 200", path, resp.StatusCode)
		}
		var payload struct {
			CurrentState timer.State `json:"currentState"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatalf("decode %s error: %v", path, err)
		}
		return payload.CurrentState
	}

	if s := post("/api/start"); s.Status != timer.StatusRunning {
		t.Fatalf("start status = %s, want %s", s.Status, timer.StatusRunning)
	}
	if s := post("/api/pause"); s.Status != timer.StatusPaused {
		t.Fatalf("pause status = %s, want %s", s.Status, timer.StatusPaused)
	}
	if s := post("/api/reset"); s.Status != timer.StatusIdle || s.SessionType != timer.SessionWork {
		t.Fatalf("reset state = %+v, want idle work", s)
	}
	if s := post("/api/skip"); s.SessionType != timer.SessionShortBreak {
		t.Fatalf("skip session = %s, want %s", s.SessionType, timer.SessionShortBreak)
	}
}

func TestAPI_StatsToday(t *testing.T) {
	ts, clock := setupServer()
	defer ts.Close()

	startReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/start", nil)
	startResp, err := http.DefaultClient.Do(startReq)
	if err != nil {
		t.Fatalf("POST /api/start error: %v", err)
	}
	startResp.Body.Close()
	clock.Advance(6 * time.Second)

	stateResp, err := http.Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatalf("GET /api/state error: %v", err)
	}
	stateResp.Body.Close()

	resp, err := http.Get(ts.URL + "/api/stats/today")
	if err != nil {
		t.Fatalf("GET /api/stats/today error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var payload struct {
		CompletedPomodoros int `json:"completedPomodoros"`
		FocusedSec         int `json:"focusedSec"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if payload.CompletedPomodoros != 1 {
		t.Fatalf("completed = %d, want 1", payload.CompletedPomodoros)
	}
	if payload.FocusedSec != 5 {
		t.Fatalf("focusedSec = %d, want 5", payload.FocusedSec)
	}
}
