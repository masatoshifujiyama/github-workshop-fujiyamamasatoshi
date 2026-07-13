package apphttp

import (
	"encoding/json"
	"errors"
	"net/http"

	"pomodoro/internal/timer"
)

// APIHandler exposes timer APIs over HTTP.
type APIHandler struct {
	engine *timer.Engine
}

// NewAPIHandler creates a handler for API routes.
func NewAPIHandler(engine *timer.Engine) *APIHandler {
	return &APIHandler{engine: engine}
}

// Register wires API routes to mux.
func (h *APIHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/state", h.handleState)
	mux.HandleFunc("POST /api/start", h.handleStart)
	mux.HandleFunc("POST /api/pause", h.handlePause)
	mux.HandleFunc("POST /api/reset", h.handleReset)
	mux.HandleFunc("POST /api/skip", h.handleSkip)
	mux.HandleFunc("GET /api/stats/today", h.handleStatsToday)
}

func (h *APIHandler) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	h.writeSnapshot(w)
}

func (h *APIHandler) handleStart(w http.ResponseWriter, r *http.Request) {
	if _, err := h.engine.Start(); err != nil {
		writeDomainError(w, err)
		return
	}
	h.writeSnapshot(w)
}

func (h *APIHandler) handlePause(w http.ResponseWriter, r *http.Request) {
	if _, err := h.engine.Pause(); err != nil {
		writeDomainError(w, err)
		return
	}
	h.writeSnapshot(w)
}

func (h *APIHandler) handleReset(w http.ResponseWriter, r *http.Request) {
	h.engine.Reset()
	h.writeSnapshot(w)
}

func (h *APIHandler) handleSkip(w http.ResponseWriter, r *http.Request) {
	if _, err := h.engine.Skip(); err != nil {
		writeDomainError(w, err)
		return
	}
	h.writeSnapshot(w)
}

func (h *APIHandler) handleStatsToday(w http.ResponseWriter, r *http.Request) {
	snapshot, err := h.engine.Snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get stats")
		return
	}
	writeJSON(w, http.StatusOK, snapshot.TodayStats)
}

func (h *APIHandler) writeSnapshot(w http.ResponseWriter) {
	snapshot, err := h.engine.Snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get state")
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}

func writeDomainError(w http.ResponseWriter, err error) {
	if errors.Is(err, timer.ErrInvalidTransition) || errors.Is(err, timer.ErrAlreadyRunning) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
