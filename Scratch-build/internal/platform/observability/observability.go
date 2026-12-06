// Package observability provides correlation IDs, structured logging
// and a small in-process metrics registry. Every request carries a
// correlation ID (and a trace ID, same value in the foundation;
// OpenTelemetry replaces this when the SRE agent wires it).
package observability

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

type ctxKey struct{}

// CorrelationID returns the correlation ID for this request.
func CorrelationID(ctx context.Context) string {
	if v, ok := ctx.Value(ctxKey{}).(string); ok {
		return v
	}
	return ""
}

// WithCorrelationID stores a correlation ID in the context.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// Metrics is a bounded in-process counter set. It is not a replacement
// for a metrics exporter; it exists so module behaviour is observable
// before one is wired.
type Metrics struct {
	Requests      atomic.Int64
	Errors        atomic.Int64
	OutboxPending atomic.Int64
	WSConnections atomic.Int64
}

var Default = &Metrics{}

// Middleware assigns a correlation ID, logs the request with slog,
// and counts requests/errors. It never logs request bodies, tokens,
// or personal data.
func Middleware(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Correlation-ID")
		if id == "" {
			id = ids.CorrelationID()
		}
		ctx := WithCorrelationID(r.Context(), id)
		w.Header().Set("X-Correlation-ID", id)
		start := time.Now()
		Default.Requests.Add(1)
		rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r.WithContext(ctx))
		if rw.status >= 400 {
			Default.Errors.Add(1)
		}
		log.Info("http.request",
			"correlation_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Hijack delegates to the underlying writer so handlers that
// upgrade the connection (the WebSocket gateway) keep working
// through this middleware. Without it, gorilla's Upgrade fails
// because the wrapped writer does not implement http.Hijacker.
func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("observability: underlying writer does not implement http.Hijacker")
	}
	return hj.Hijack()
}
