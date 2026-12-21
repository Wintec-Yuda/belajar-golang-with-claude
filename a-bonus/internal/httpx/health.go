package httpx

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"
)

type Pinger interface{ Ping(context.Context) error }

// Health: /healthz = proses hidup, /readyz = siap menerima request.
func Health(mux *http.ServeMux, db Pinger, ready *atomic.Bool) {
	status := func(w http.ResponseWriter, code int, s string) {
		JSON(w, code, map[string]string{"status": s})
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		status(w, http.StatusOK, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			status(w, http.StatusServiceUnavailable, "shutting_down")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			status(w, http.StatusServiceUnavailable, "database_unavailable")
			return
		}
		status(w, http.StatusOK, "ready")
	})
}
