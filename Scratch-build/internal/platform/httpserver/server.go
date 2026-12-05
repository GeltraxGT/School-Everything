// Package httpserver builds the HTTP server: health endpoints,
// module routes, correlation IDs, and the stable error envelope.
package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/observability"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Health reports liveness/readiness. Ready is false until a database
// is configured; the server still serves liveness and module routes.
type Health struct {
	Status  string   `json:"status"`
	DB      string   `json:"db"`
	Modules []string `json:"modules"`
}

// New builds the handler for the given registry and database state.
func New(log *slog.Logger, reg *registry.Registry, dbReady bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health/live", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	mux.HandleFunc("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		status := http.StatusOK
		db := "ready"
		if !dbReady {
			status = http.StatusServiceUnavailable
			db = "not-configured"
		}
		writeJSON(w, status, Health{Status: map[bool]string{true: "ok", false: "degraded"}[dbReady], DB: db, Modules: reg.Names()})
	})
	mux.HandleFunc("/health/startup", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	mux.HandleFunc("/api/v1/modules", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"modules": reg.Names()})
	})
	mux.HandleFunc("/api/v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"requests": observability.Default.Requests.Load(),
			"errors":   observability.Default.Errors.Load(),
		})
	})
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	return observability.Middleware(log, mux)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
