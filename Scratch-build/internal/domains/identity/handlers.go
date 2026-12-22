// HTTP handlers for the identity contract. Handlers do plumbing
// only: decode, authenticate, check CSRF, call the service, encode.
// Authorization decisions live in the service, resolved from
// server-side memberships. No handler reads a tenant, role, or
// permission from a request parameter, header, or body field.
package identity

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/observability"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

const maxBodyBytes = 1 << 20

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		if appErr.Code == "identity.rate_limited" {
			w.Header().Set("Retry-After", "300")
		}
		writeJSON(w, appErr.Status, map[string]any{"error": map[string]any{
			"code": appErr.Code, "module": appErr.Module, "message": appErr.Message,
		}})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]any{
		"code": "identity.internal", "module": "identity", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errIdentity("identity.validation_failed", 400, "request body is invalid"))
		return false
	}
	return true
}

// parsePagination reads page and page_size per the contract:
// page defaults to 1, page_size defaults to 20 and clamps to 100.
func parsePagination(r *http.Request) (page, pageSize int) {
	page = 1
	pageSize = 20
	if v := r.URL.Query().Get("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 {
			page = n
		}
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			switch {
			case n < 1:
				pageSize = 1
			case n > 100:
				pageSize = 100
			default:
				pageSize = n
			}
		}
	}
	return page, pageSize
}

func correlationID(r *http.Request) string {
	if id := observability.CorrelationID(r.Context()); id != "" {
		return id
	}
	return r.Header.Get("X-Correlation-ID")
}

// setSessionCookie sets the HttpOnly session cookie. Secure is set
// only on TLS requests so local http development and smoke tests
// work; production serves HTTPS, so the cookie is Secure there.
func setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	c := &http.Cookie{
		Name: CookieName, Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: int(SessionLifetime / time.Second),
		Expires: time.Now().UTC().Add(SessionLifetime),
	}
	if r.TLS != nil {
		c.Secure = true
	}
	http.SetCookie(w, c)
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	c := &http.Cookie{
		Name: CookieName, Value: "", Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(0, 0),
	}
	if r.TLS != nil {
		c.Secure = true
	}
	http.SetCookie(w, c)
}

// setRefreshCookie stores the refresh token in an HttpOnly cookie
// scoped to the refresh path. Contract gap: LoginResponse carries
// no refresh_token field, so without this cookie a client that
// logged in would have no refresh token to present to
// POST /auth/refresh, which only accepts the refresh bearer. The
// refresh endpoint still accepts the Authorization Bearer token
// first; the cookie is a fallback, and the rotated token is also
// returned in the RefreshResponse body per the contract.
func setRefreshCookie(w http.ResponseWriter, r *http.Request, token string) {
	c := &http.Cookie{
		Name: "refresh_token", Value: token, Path: "/api/v1/identity/auth/refresh",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		MaxAge:  int(RefreshLifetime / time.Second),
		Expires: time.Now().UTC().Add(RefreshLifetime),
	}
	if r.TLS != nil {
		c.Secure = true
	}
	http.SetCookie(w, c)
}

func clearRefreshCookie(w http.ResponseWriter, r *http.Request) {
	c := &http.Cookie{
		Name: "refresh_token", Value: "", Path: "/api/v1/identity/auth/refresh",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(0, 0),
	}
	if r.TLS != nil {
		c.Secure = true
	}
	http.SetCookie(w, c)
}

// handler is the HTTP surface over a Service. A nil Service means
// no database is configured, so every identity endpoint reports
// 503 instead of a placeholder success (ADR-013).
type handler struct {
	svc *Service
}

func (h *handler) requireService(w http.ResponseWriter) bool {
	if h.svc == nil {
		writeError(w, errIdentity("identity.database_unavailable", 503, "identity database is not configured"))
		return false
	}
	return true
}

func (h *handler) requireAuth(w http.ResponseWriter, r *http.Request) *AuthContext {
	if !h.requireService(w) {
		return nil
	}
	cookie, err := r.Cookie(CookieName)
	if err != nil {
		writeError(w, errIdentity("identity.unauthenticated", 401, "no valid session was presented"))
		return nil
	}
	auth, err := h.svc.LoadSession(r.Context(), cookie.Value)
	if err != nil {
		writeError(w, err)
		return nil
	}
	return auth
}

// requireCSRF enforces the CSRF token on unsafe requests
// authenticated by the session cookie.
func (h *handler) requireCSRF(w http.ResponseWriter, r *http.Request, auth *AuthContext) bool {
	if !h.svc.VerifyCSRF(auth, r.Header.Get(CSRFHeader)) {
		writeError(w, errIdentity("identity.csrf_invalid", 403, "CSRF token is missing or invalid"))
		return false
	}
	return true
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	if !h.requireService(w) {
		return
	}
	var req LoginRequest
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := h.svc.Login(r.Context(), req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	setSessionCookie(w, r, res.SessionToken)
	setRefreshCookie(w, r, res.RefreshToken)
	writeJSON(w, http.StatusOK, res.Response)
}

func (h *handler) logout(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	if err := h.svc.Logout(r.Context(), auth, correlationID(r)); err != nil {
		writeError(w, err)
		return
	}
	clearSessionCookie(w, r)
	clearRefreshCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"revoked": true})
}

func (h *handler) refresh(w http.ResponseWriter, r *http.Request) {
	if !h.requireService(w) {
		return
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	token = strings.TrimSpace(token)
	if token == "" {
		if c, err := r.Cookie("refresh_token"); err == nil {
			token = c.Value
		}
	}
	res, err := h.svc.Refresh(r.Context(), token, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	setSessionCookie(w, r, res.SessionToken)
	setRefreshCookie(w, r, res.Response.RefreshToken)
	writeJSON(w, http.StatusOK, res.Response)
}

func (h *handler) me(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	writeJSON(w, http.StatusOK, h.svc.Me(auth))
}

func (h *handler) memberships(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListMemberships(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) tenantSelect(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req TenantSelectRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.MembershipID) == "" {
		writeError(w, errIdentity("identity.validation_failed", 400, "membership_id is required"))
		return
	}
	res, err := h.svc.SelectTenant(r.Context(), auth, req.MembershipID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) sessions(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListSessions(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) sessionRevoke(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req SessionRevokeRequest
	if r.ContentLength != 0 {
		if !decodeBody(w, r, &req) {
			return
		}
	}
	sessionID := r.PathValue("sessionId")
	if strings.TrimSpace(sessionID) == "" {
		writeError(w, errIdentity("identity.validation_failed", 400, "session id is required"))
		return
	}
	if err := h.svc.RevokeSession(r.Context(), auth, sessionID, req.Reason, correlationID(r)); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": true, "session_id": sessionID})
}

func (h *handler) invitationCreate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req InvitationCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	inv, token, err := h.svc.CreateInvitation(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, invitationCreated{Invitation: *inv, AcceptToken: token})
}

func (h *handler) invitationList(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListInvitations(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) invitationCancel(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	invitationID := r.PathValue("invitationId")
	if strings.TrimSpace(invitationID) == "" {
		writeError(w, errIdentity("identity.validation_failed", 400, "invitation id is required"))
		return
	}
	inv, err := h.svc.CancelInvitation(r.Context(), auth, invitationID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, inv)
}

func (h *handler) invitationAccept(w http.ResponseWriter, r *http.Request) {
	if !h.requireService(w) {
		return
	}
	var req InvitationAcceptRequest
	if !decodeBody(w, r, &req) {
		return
	}
	token := r.PathValue("token")
	res, err := h.svc.AcceptInvitation(r.Context(), token, req, "", correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	setSessionCookie(w, r, res.SessionToken)
	setRefreshCookie(w, r, res.RefreshToken)
	writeJSON(w, http.StatusOK, res.Response)
}
