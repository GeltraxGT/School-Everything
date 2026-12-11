// Package httpserver builds the HTTP server: health endpoints,
// module routes, correlation IDs, and the stable error envelope.
package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/observability"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Health reports liveness/readiness. Ready is true only when a
// database is configured and its health check passes; the server
// still serves liveness and module routes otherwise.
type Health struct {
	Status  string   `json:"status"`
	DB      string   `json:"db"`
	Modules []string `json:"modules"`
}

// HealthCheck reports whether the database is reachable. It is the
// database.DB.Health method in production. A nil check means no
// database is configured, so readiness stays degraded.
type HealthCheck func(ctx context.Context) error

// New builds the handler for the given registry and database health
// check. Optional wraps (the edge policy chain) run inside the
// observability middleware, first wrap outermost, so every blocked or
// rate-limited request is still logged with its correlation ID.
func New(log *slog.Logger, reg *registry.Registry, dbHealth HealthCheck, wraps ...func(http.Handler) http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health/live", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	mux.HandleFunc("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		status, db := readyStatus(r.Context(), dbHealth, log)
		ready := status == http.StatusOK
		writeJSON(w, status, Health{Status: map[bool]string{true: "ok", false: "degraded"}[ready], DB: db, Modules: reg.Names()})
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
	var h http.Handler = mux
	for i := len(wraps) - 1; i >= 0; i-- {
		h = wraps[i](h)
	}
	return observability.Middleware(log, h)
}

// readyStatus runs the database health check and maps the result to
// the readiness status and db field. A failed check reports
// degraded with db "unhealthy", never a fake ok. The check error is
// logged, not returned to the caller, so connection details never
// leak into a response body.
func readyStatus(ctx context.Context, dbHealth HealthCheck, log *slog.Logger) (int, string) {
	if dbHealth == nil {
		return http.StatusServiceUnavailable, "not-configured"
	}
	checkCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := dbHealth(checkCtx); err != nil {
		log.Warn("health.ready.db_unhealthy", "error", err)
		return http.StatusServiceUnavailable, "unhealthy"
	}
	return http.StatusOK, "ready"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
