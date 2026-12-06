// HTTP handlers for the notifications contract. Handlers do
// plumbing only: decode, authenticate, check CSRF, call the
// service, encode. Authorization decisions live in the service,
// resolved from server-side memberships. No handler reads a
// tenant, role, or permission from a request parameter, header, or
// body field. Device tokens are write-only: a handler never logs
// a request body that may carry one.
package notifications

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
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
		writeJSON(w, appErr.Status, map[string]any{"error": map[string]any{
			"code": appErr.Code, "module": appErr.Module, "message": appErr.Message,
		}})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]any{
		"code": "notifications.internal", "module": "notifications", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errNotifications("notifications.validation_failed", 400, "request body is invalid"))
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

// handler is the HTTP surface over a Service. A nil Service means
// no database is configured, so every notifications endpoint
// reports 503 instead of a placeholder success (ADR-013).
type handler struct {
	svc *Service
}

func (h *handler) requireService(w http.ResponseWriter) bool {
	if h.svc == nil {
		writeError(w, errNotifications("notifications.database_unavailable", 503, "notifications database is not configured"))
		return false
	}
	return true
}

func (h *handler) requireAuth(w http.ResponseWriter, r *http.Request) *identity.AuthContext {
	if !h.requireService(w) {
		return nil
	}
	cookie, err := r.Cookie(identity.CookieName)
	if err != nil {
		writeError(w, apperrors.New("identity", "identity.unauthenticated", 401, "No valid session was presented."))
		return nil
	}
	auth, err := h.svc.Auth().LoadSession(r.Context(), cookie.Value)
	if err != nil {
		writeError(w, err)
		return nil
	}
	return auth
}

// requireCSRF enforces the CSRF token on unsafe requests
// authenticated by the session cookie.
func (h *handler) requireCSRF(w http.ResponseWriter, r *http.Request, auth *identity.AuthContext) bool {
	if !h.svc.Auth().VerifyCSRF(auth, r.Header.Get(identity.CSRFHeader)) {
		writeError(w, apperrors.New("identity", "identity.csrf_invalid", 403, "CSRF token is missing or invalid"))
		return false
	}
	return true
}

func (h *handler) listInbox(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	q := r.URL.Query()
	unreadOnly := false
	if v := q.Get("unread_only"); v == "true" {
		unreadOnly = true
	}
	res, err := h.svc.ListInbox(r.Context(), auth, q.Get("category"), unreadOnly, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getNotification(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	n, err := h.svc.GetNotification(r.Context(), auth, r.PathValue("notificationId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (h *handler) markRead(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	n, err := h.svc.MarkRead(r.Context(), auth, r.PathValue("notificationId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, n)
}

func (h *handler) markAllRead(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	res, err := h.svc.MarkAllRead(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getPreferences(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	p, err := h.svc.GetPreferences(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handler) updatePreferences(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req NotificationPreferencesUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	p, err := h.svc.UpdatePreferences(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *handler) listTemplates(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListTemplates(r.Context(), auth, r.URL.Query().Get("category"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getTemplate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	t, err := h.svc.GetTemplate(r.Context(), auth, r.PathValue("templateId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) listDevices(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListDevices(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) registerDevice(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req DeviceRegistrationCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	d, err := h.svc.RegisterDevice(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (h *handler) revokeDevice(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	d, err := h.svc.RevokeDevice(r.Context(), auth, r.PathValue("deviceId"), correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}
