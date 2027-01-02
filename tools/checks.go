package tools

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

type Health struct {
	ready   atomic.Bool
	started time.Time
	data    ReadyObject
}

type ReadyObject interface {
	Check() bool
}

// Liveness: cheap, no dependencies. Just "am I running?"
func (h *Health) liveHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"status": "alive",
		"uptime": time.Since(h.started).String(),
	})
}

// Readiness: check dependencies. Fail = stop routing traffic.
func (h *Health) readyHandler(w http.ResponseWriter, r *http.Request) {

	if !h.ready.Load() {
		http.Error(w, `{"status":"starting"}`, http.StatusServiceUnavailable)
		return
	}

	// Todo test acces ldap
	//if other check fail {
	//	w.WriteHeader(http.StatusServiceUnavailable)
	//	json.NewEncoder(w).Encode(map[string]string{"status": "db_unavailable"})
	//	return
	//}

	// Test acces ui

	// Test Cfg

	// Test Smtp

	// Dump storage memory to output
	if !h.data.Check() {
		h.ready.Store(false)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
}

func InitChecks(s ReadyObject) {
	h := &Health{started: time.Now(), data: s}
	http.HandleFunc("/healthz/live", h.liveHandler)
	http.HandleFunc("/healthz/ready", h.readyHandler)

	// Mark ready AFTER warmup
	go func() {
		time.Sleep(2 * time.Second) // wait startup work
		h.ready.Store(true)
	}()
}
