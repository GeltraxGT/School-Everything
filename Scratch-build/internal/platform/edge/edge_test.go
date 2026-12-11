package edge

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakePolicy resolves "tok-<tenant>" cookies to that tenant.
type fakePolicy struct {
	mu       sync.Mutex
	blocked  map[string]bool // ip, user or tenant value
	disabled map[string]bool // "tenant|module"
	mult     map[string]float64
}

func (p *fakePolicy) Resolve(_ context.Context, tok string) (string, string) {
	if t, ok := strings.CutPrefix(tok, "tok-"); ok {
		return t, "user-" + t
	}
	return "", ""
}
func (p *fakePolicy) Blocked(_ context.Context, s Subject) (bool, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.blocked[s.IP] || p.blocked[s.UserID] || p.blocked[s.TenantID] {
		return true, "test"
	}
	return false, ""
}
func (p *fakePolicy) ModuleEnabled(_ context.Context, t, m string) bool { return !p.disabled[t+"|"+m] }
func (p *fakePolicy) RateMultiplier(_ context.Context, t string) float64 {
	if m, ok := p.mult[t]; ok {
		return m
	}
	return 1
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func newEdge(p Policy) (*Edge, *clock) {
	c := &clock{t: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)}
	return New(Config{Policy: p, SessionCookie: "session_id", Now: c.now, MaxBodyBytes: 1024}), c
}

func okHandler(body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	})
}

func do(h http.Handler, method, path string, mod func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.RemoteAddr = "203.0.113.7:5000"
	if mod != nil {
		mod(r)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func errCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var env struct {
		Error struct{ Code, Module string } `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("body is not an error envelope: %q", w.Body.String())
	}
	if env.Error.Module != "platform" {
		t.Fatalf("module = %q, want platform", env.Error.Module)
	}
	return env.Error.Code
}

func TestAuthClassLimitedByIPEvenWithDifferentCookies(t *testing.T) {
	e, _ := newEdge(&fakePolicy{})
	h := e.Wrap(okHandler(`{}`))
	for i := 0; i < 5; i++ {
		w := do(h, "POST", "/api/v1/identity/auth/login", func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: "session_id", Value: "tok-t" + string(rune('a'+i))})
		})
		if w.Code != 200 {
			t.Fatalf("login %d: status %d", i, w.Code)
		}
	}
	w := do(h, "POST", "/api/v1/identity/auth/login", nil)
	if w.Code != 429 || errCode(t, w) != "platform.rate_limited" {
		t.Fatalf("6th login: status %d body %s", w.Code, w.Body)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After")
	}
}

func TestForgedCookiesDoNotBuyFreshBuckets(t *testing.T) {
	e, _ := newEdge(&fakePolicy{})
	h := e.Wrap(okHandler(`{}`))
	limited := false
	for i := 0; i < 40; i++ { // write burst is 30
		w := do(h, "POST", "/api/v1/students", func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: "session_id", Value: "garbage-" + string(rune('a'+i%26)) + string(rune('a'+i/26))})
		})
		if w.Code == 429 {
			limited = true
		}
	}
	if !limited {
		t.Fatal("random unresolved cookies bypassed the write limit")
	}
}

func TestMultiplierAndRefill(t *testing.T) {
	p := &fakePolicy{mult: map[string]float64{"big": 2}}
	e, c := newEdge(p)
	h := e.Wrap(okHandler(`{}`))
	cookie := func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "session_id", Value: "tok-big"}) }
	w := do(h, "GET", "/api/v1/students", cookie)
	if got := w.Header().Get("X-RateLimit-Limit"); got != "240" {
		t.Fatalf("X-RateLimit-Limit = %q, want 240 (burst 120 x2)", got)
	}
	for i := 0; i < 239; i++ {
		do(h, "GET", "/api/v1/students", cookie)
	}
	if w := do(h, "GET", "/api/v1/students", cookie); w.Code != 429 {
		t.Fatalf("after burst: %d, want 429", w.Code)
	}
	c.advance(time.Second) // 600/min x2 = 20 tokens/s
	if w := do(h, "GET", "/api/v1/students", cookie); w.Code != 200 {
		t.Fatalf("after refill: %d, want 200", w.Code)
	}
}

func TestBlockedAndEntitlements(t *testing.T) {
	p := &fakePolicy{blocked: map[string]bool{"blocked-tenant": true}, disabled: map[string]bool{"t1|hostel": true}}
	e, _ := newEdge(p)
	h := e.Wrap(okHandler(`{}`))
	w := do(h, "GET", "/api/v1/students", func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: "session_id", Value: "tok-blocked-tenant"})
	})
	if w.Code != 403 || errCode(t, w) != "platform.blocked" {
		t.Fatalf("blocked tenant: %d %s", w.Code, w.Body)
	}
	t1 := func(r *http.Request) { r.AddCookie(&http.Cookie{Name: "session_id", Value: "tok-t1"}) }
	w = do(h, "GET", "/api/v1/hostel/out-passes", t1)
	if w.Code != 403 || errCode(t, w) != "platform.feature_disabled" {
		t.Fatalf("disabled module: %d %s", w.Code, w.Body)
	}
	if w = do(h, "GET", "/api/v1/identity/auth/me", t1); w.Code != 200 {
		t.Fatalf("always-on identity: %d", w.Code)
	}
	if w = do(h, "GET", "/api/v1/students", t1); w.Code != 200 {
		t.Fatalf("enabled module: %d", w.Code)
	}
	since, rows := e.Usage()
	if since.IsZero() || len(rows) == 0 {
		t.Fatal("usage not recorded")
	}
}

func TestGzipLargeNotSmall(t *testing.T) {
	e, _ := newEdge(nil)
	big := `{"data":"` + strings.Repeat("x", 4096) + `"}`
	gz := func(r *http.Request) { r.Header.Set("Accept-Encoding", "gzip") }
	w := do(e.Wrap(okHandler(big)), "GET", "/api/v1/students", gz)
	if w.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("big JSON not gzipped: %v", w.Header())
	}
	zr, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := io.ReadAll(zr)
	if string(plain) != big {
		t.Fatal("gzip round-trip mismatch")
	}
	w = do(e.Wrap(okHandler(`{"ok":true}`)), "GET", "/api/v1/students", gz)
	if w.Header().Get("Content-Encoding") != "" || w.Body.String() != `{"ok":true}` {
		t.Fatalf("small body compressed or altered: %v %q", w.Header(), w.Body)
	}
}

func TestETagConditionalGet(t *testing.T) {
	e, _ := newEdge(nil)
	h := e.Wrap(okHandler(`{"data":[1,2,3]}`))
	w := do(h, "GET", "/api/v1/students", nil)
	tag := w.Header().Get("ETag")
	if w.Code != 200 || !strings.HasPrefix(tag, `W/"`) {
		t.Fatalf("first GET: %d etag %q", w.Code, tag)
	}
	w = do(h, "GET", "/api/v1/students", func(r *http.Request) { r.Header.Set("If-None-Match", tag) })
	if w.Code != 304 || w.Body.Len() != 0 {
		t.Fatalf("conditional GET: %d body %q", w.Code, w.Body)
	}
	if w = do(h, "POST", "/api/v1/students", nil); w.Header().Get("ETag") != "" {
		t.Fatal("ETag on POST")
	}
}

// hijackRecorder is a ResponseRecorder that can be hijacked, like a real conn.
type hijackRecorder struct {
	*httptest.ResponseRecorder
	hijacked bool
}

func (h *hijackRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h.hijacked = true
	c1, _ := net.Pipe()
	return c1, bufio.NewReadWriter(bufio.NewReader(c1), bufio.NewWriter(c1)), nil
}

func TestWebSocketKeepsHijacker(t *testing.T) {
	e, _ := newEdge(nil)
	h := e.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Error("writer lost http.Hijacker on a WebSocket upgrade")
			return
		}
		if _, _, err := hj.Hijack(); err != nil {
			t.Error(err)
		}
	}))
	r := httptest.NewRequest("GET", "/api/v1/ws", nil)
	r.RemoteAddr = "203.0.113.7:5000"
	r.Header.Set("Upgrade", "websocket")
	r.Header.Set("Connection", "Upgrade")
	r.Header.Set("Accept-Encoding", "gzip")
	rec := &hijackRecorder{ResponseRecorder: httptest.NewRecorder()}
	h.ServeHTTP(rec, r)
	if !rec.hijacked {
		t.Fatal("handler did not hijack")
	}
}

func TestPanicAndBodyLimit(t *testing.T) {
	e, _ := newEdge(nil)
	w := do(e.Wrap(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })), "GET", "/api/v1/students", nil)
	if w.Code != 500 || errCode(t, w) != "platform.internal" {
		t.Fatalf("panic: %d %s", w.Code, w.Body)
	}
	r := httptest.NewRequest("POST", "/api/v1/students", strings.NewReader(strings.Repeat("a", 2048)))
	r.RemoteAddr = "203.0.113.7:5000"
	rec := httptest.NewRecorder()
	e.Wrap(okHandler(`{}`)).ServeHTTP(rec, r)
	if rec.Code != 413 || errCode(t, rec) != "platform.payload_too_large" {
		t.Fatalf("body limit: %d %s", rec.Code, rec.Body)
	}
}

func TestLimiterStaysBounded(t *testing.T) {
	c := &clock{t: time.Now()}
	l := newLimiter(c.now, 10)
	for i := 0; i < 50; i++ {
		l.allow(string(rune('A'+i)), 1, 1)
		c.advance(time.Millisecond)
	}
	if n := l.size(); n > 10 {
		t.Fatalf("limiter size %d > max 10", n)
	}
}
