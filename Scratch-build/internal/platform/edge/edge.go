package edge

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ctxKey is the private request-context key holding a Subject.
type ctxKey struct{}

// Subject identifies the caller of one request.
type Subject struct {
	IP       string
	TenantID string // "" when no session or no active tenant
	UserID   string // "" when no session
}

// SubjectFrom returns the Subject stored by the Identify middleware.
func SubjectFrom(ctx context.Context) Subject {
	if s, ok := ctx.Value(ctxKey{}).(Subject); ok {
		return s
	}
	return Subject{}
}

// Policy is implemented by the platform domain. See package doc contract.
type Policy interface {
	Resolve(ctx context.Context, sessionToken string) (tenantID, userID string)
	Blocked(ctx context.Context, s Subject) (blocked bool, reason string)
	ModuleEnabled(ctx context.Context, tenantID, module string) bool
	RateMultiplier(ctx context.Context, tenantID string) float64
}

// Usage is the per-tenant counter row since process start. TenantID "" aggregates anonymous traffic.
type Usage struct {
	TenantID    string `json:"tenant_id"`
	Requests    int64  `json:"requests"`
	RateLimited int64  `json:"rate_limited"`
	Blocked     int64  `json:"blocked"`
}

// Config configures an Edge instance. Zero values are usable.
type Config struct {
	Policy        Policy
	SessionCookie string
	TrustProxy    bool
	MaxBodyBytes  int64
	Log           *slog.Logger
	Now           func() time.Time
}

type usageCounter struct {
	requests    atomic.Int64
	rateLimited atomic.Int64
	blocked     atomic.Int64
}

// Edge is the platform HTTP edge: recovery, limits, identity, blocking,
// rate limiting, entitlements, compression and ETags.
type Edge struct {
	cfg     Config
	lim     *limiter
	started time.Time

	mu    sync.Mutex
	usage map[string]*usageCounter
}

// New builds an Edge, filling defaults for zero-valued config fields.
func New(cfg Config) *Edge {
	if cfg.MaxBodyBytes <= 0 {
		cfg.MaxBodyBytes = 1 << 20
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Edge{
		cfg:     cfg,
		lim:     newLimiter(cfg.Now, 100000),
		started: cfg.Now(),
		usage:   make(map[string]*usageCounter),
	}
}

// Wrap returns the full chain:
// Recover → BodyLimit → Identify → Block → RateLimit → Entitlement → Gzip → ETag → next.
func (e *Edge) Wrap(next http.Handler) http.Handler {
	return e.recoverMW(
		e.bodyLimit(
			e.identify(
				e.block(
					e.rateLimit(
						e.entitlement(
							gzipHandler(etagHandler(next))))))))
}

// counter returns the (lazily created) counter row for a tenant key.
func (e *Edge) counter(tenant string) *usageCounter {
	e.mu.Lock()
	c := e.usage[tenant]
	if c == nil {
		c = &usageCounter{}
		e.usage[tenant] = c
	}
	e.mu.Unlock()
	return c
}

// Usage returns counters since process start, sorted by Requests desc.
func (e *Edge) Usage() (time.Time, []Usage) {
	e.mu.Lock()
	rows := make([]Usage, 0, len(e.usage))
	for tenant, c := range e.usage {
		rows = append(rows, Usage{
			TenantID:    tenant,
			Requests:    c.requests.Load(),
			RateLimited: c.rateLimited.Load(),
			Blocked:     c.blocked.Load(),
		})
	}
	e.mu.Unlock()

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Requests != rows[j].Requests {
			return rows[i].Requests > rows[j].Requests
		}
		return rows[i].TenantID < rows[j].TenantID
	})
	return e.started, rows
}

// writeErr writes the platform error envelope.
func writeErr(w http.ResponseWriter, status int, code, msg string) {
	body := `{"error":{"code":` + strconv.Quote(code) +
		`,"module":"platform","message":` + strconv.Quote(msg) + `}}`
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

// isWebSocket reports whether the request is an upgrade handshake.
func isWebSocket(r *http.Request) bool {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return false
	}
	for _, v := range strings.Split(r.Header.Get("Connection"), ",") {
		if strings.EqualFold(strings.TrimSpace(v), "upgrade") {
			return true
		}
	}
	return false
}

// clientIP returns the caller IP, honouring X-Forwarded-For when TrustProxy is set.
func (e *Edge) clientIP(r *http.Request) string {
	if e.cfg.TrustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			if i := strings.IndexByte(xff, ','); i >= 0 {
				xff = xff[:i]
			}
			if ip := strings.TrimSpace(xff); ip != "" {
				return ip
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// moduleOf extracts the module segment from an /api/v1/<seg>[/...] path.
func moduleOf(path string) string {
	const prefix = "/api/v1/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	seg := path[len(prefix):]
	if i := strings.IndexByte(seg, '/'); i >= 0 {
		seg = seg[:i]
	}
	return seg
}

// alwaysOn lists modules that are never gated by tenant entitlements.
var alwaysOn = map[string]bool{
	"identity":      true,
	"institution":   true,
	"platform":      true,
	"notifications": true,
	"ws":            true,
	"modules":       true,
	"metrics":       true,
}

// recoverWriter tracks whether the header was already sent so a panic
// cannot produce a second response.
type recoverWriter struct {
	http.ResponseWriter
	wrote bool
}

func (w *recoverWriter) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.wrote = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *recoverWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

func (w *recoverWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *recoverWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *recoverWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("edge: response writer does not support hijacking")
	}
	w.wrote = true
	return h.Hijack()
}

// recoverMW converts panics into the platform.internal envelope.
func (e *Edge) recoverMW(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &recoverWriter{ResponseWriter: w}
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			e.cfg.Log.Error("edge.panic",
				"method", r.Method,
				"path", r.URL.Path,
				"panic", fmt.Sprint(rec),
				"stack", string(debug.Stack()),
			)
			if !rw.wrote {
				writeErr(rw, http.StatusInternalServerError, "platform.internal", "An internal error occurred.")
			}
		}()
		next.ServeHTTP(rw, r)
	})
}

// bodyLimit caps request bodies before any handler reads them.
func (e *Edge) bodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > e.cfg.MaxBodyBytes {
			writeErr(w, http.StatusRequestEntityTooLarge, "platform.payload_too_large",
				"Request body exceeds the allowed size.")
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, e.cfg.MaxBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

// identify resolves the session cookie into a Subject and counts the request.
func (e *Edge) identify(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := Subject{IP: e.clientIP(r)}
		if e.cfg.SessionCookie != "" {
			if c, err := r.Cookie(e.cfg.SessionCookie); err == nil && c.Value != "" {
				if e.cfg.Policy != nil {
					s.TenantID, s.UserID = e.cfg.Policy.Resolve(r.Context(), c.Value)
				}
			}
		}
		e.counter(s.TenantID).requests.Add(1)
		ctx := context.WithValue(r.Context(), ctxKey{}, s)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// block rejects blocked IPs, users and tenants.
func (e *Edge) block(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if e.cfg.Policy == nil {
			next.ServeHTTP(w, r)
			return
		}
		s := SubjectFrom(r.Context())
		blocked, reason := e.cfg.Policy.Blocked(r.Context(), s)
		if !blocked {
			next.ServeHTTP(w, r)
			return
		}
		e.counter(s.TenantID).blocked.Add(1)
		if reason == "" {
			reason = "policy"
		}
		writeErr(w, http.StatusForbidden, "platform.blocked", "Access blocked: "+reason)
	})
}

// entitlement rejects modules the tenant has not enabled.
func (e *Edge) entitlement(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		module := moduleOf(r.URL.Path)
		if module == "" || alwaysOn[module] || e.cfg.Policy == nil {
			next.ServeHTTP(w, r)
			return
		}
		s := SubjectFrom(r.Context())
		if s.TenantID == "" {
			next.ServeHTTP(w, r)
			return
		}
		if !e.cfg.Policy.ModuleEnabled(r.Context(), s.TenantID, module) {
			writeErr(w, http.StatusForbidden, "platform.feature_disabled",
				"This feature is not enabled for your institution.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
