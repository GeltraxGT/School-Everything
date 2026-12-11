package edge

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/http"
	"strconv"
	"strings"
)

// rateLimit applies the token-bucket classes (auth, write, read) described
// in the package doc. Health and OPTIONS requests are never limited.
func (e *Edge) rateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if r.Method == http.MethodOptions || strings.HasPrefix(path, "/health/") {
			next.ServeHTTP(w, r)
			return
		}

		s := SubjectFrom(r.Context())

		// Auth class: POST to the login, refresh and invitation-accept endpoints.
		authPost := false
		if r.Method == http.MethodPost {
			switch path {
			case "/api/v1/identity/auth/login", "/api/v1/identity/auth/refresh":
				authPost = true
			default:
				if rest, ok := strings.CutPrefix(path, "/api/v1/identity/invitations/"); ok {
					if id, cut := strings.CutSuffix(rest, "/accept"); cut && id != "" && !strings.Contains(id, "/") {
						authPost = true
					}
				}
			}
		}

		var class string
		var perMinute, burst float64
		switch {
		case authPost:
			class, perMinute, burst = "auth", 10, 5
		case r.Method != http.MethodGet && r.Method != http.MethodHead:
			class, perMinute, burst = "write", 120, 30
		default:
			class, perMinute, burst = "read", 600, 120
		}

		// Key: auth is always IP-bound; write/read use the session token only
		// when it resolved to a user — a forged or random cookie must not buy
		// a fresh bucket, so unresolved sessions fall back to the IP.
		key := ""
		if class == "auth" {
			key = "auth|" + s.IP
		} else if e.cfg.SessionCookie != "" && s.UserID != "" {
			if c, err := r.Cookie(e.cfg.SessionCookie); err == nil && c.Value != "" {
				sum := sha256.Sum256([]byte(c.Value))
				key = class + "|s|" + hex.EncodeToString(sum[:])[:16]
			}
		}
		if key == "" {
			key = class + "|ip|" + s.IP
		}

		mult := 1.0
		if e.cfg.Policy != nil {
			if m := e.cfg.Policy.RateMultiplier(r.Context(), s.TenantID); m > 0 {
				mult = m
			}
		}
		if mult < 0.1 {
			mult = 0.1
		}
		rate := perMinute / 60 * mult
		burst *= mult
		if burst < 1 {
			burst = 1
		}

		ok, remaining, retryAfter := e.lim.allow(key, rate, burst)
		if remaining < 0 {
			remaining = 0
		}
		h := w.Header()
		h.Set("X-RateLimit-Limit", strconv.Itoa(int(math.Ceil(burst))))
		h.Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if !ok {
			secs := int(math.Ceil(retryAfter.Seconds()))
			if secs < 1 {
				secs = 1
			}
			h.Set("Retry-After", strconv.Itoa(secs))
			e.counter(s.TenantID).rateLimited.Add(1)
			writeErr(w, http.StatusTooManyRequests, "platform.rate_limited",
				"Too many requests. Please try again later.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
