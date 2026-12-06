// HTTP handlers for the admissions contract. Handlers do plumbing
// only: decode, authenticate, check CSRF, call the service, encode.
// Authorization decisions live in the service, resolved from
// server-side memberships. No handler reads a tenant, role, or
// permission from a request parameter, header, or body field.
package admissions

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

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
		"code": "admissions.internal", "module": "admissions", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errAdmissions("admissions.validation_failed", 400, "request body is invalid"))
		return false
	}
	return true
}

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

// handler is the HTTP surface over a Service and the identity
// service that authenticates sessions. A nil Service means no
// database is configured, so every endpoint reports 503 instead of
// a placeholder success (ADR-013).
type handler struct {
	svc  *Service
	auth *identity.Service
}

func (h *handler) requireService(w http.ResponseWriter) bool {
	if h.svc == nil || h.auth == nil {
		writeError(w, errAdmissions("admissions.database_unavailable", 503, "admissions database is not configured"))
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
		writeError(w, apperrors.New("identity", "identity.unauthenticated", 401, "no valid session was presented"))
		return nil
	}
	auth, err := h.auth.LoadSession(r.Context(), cookie.Value)
	if err != nil {
		writeError(w, err)
		return nil
	}
	return auth
}

func (h *handler) requireCSRF(w http.ResponseWriter, r *http.Request, auth *identity.AuthContext) bool {
	if !h.auth.VerifyCSRF(auth, r.Header.Get(identity.CSRFHeader)) {
		writeError(w, apperrors.New("identity", "identity.csrf_invalid", 403, "CSRF token is missing or invalid"))
		return false
	}
	return true
}

func (h *handler) applicationID(w http.ResponseWriter, r *http.Request) string {
	id := r.PathValue("applicationId")
	if strings.TrimSpace(id) == "" {
		writeError(w, errAdmissions("admissions.validation_failed", 400, "application id is required"))
		return ""
	}
	return id
}

func (h *handler) listApplications(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListApplications(r.Context(), auth,
		r.URL.Query().Get("status"), r.URL.Query().Get("academic_year_id"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req ApplicationCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.CreateApplication(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *handler) getApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	id := h.applicationID(w, r)
	if id == "" {
		return
	}
	a, err := h.svc.GetApplication(r.Context(), auth, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) reviewApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.applicationID(w, r)
	if id == "" {
		return
	}
	var req ApplicationReviewRequest
	if r.ContentLength != 0 {
		if !decodeBody(w, r, &req) {
			return
		}
	}
	a, err := h.svc.ReviewApplication(r.Context(), auth, id, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) decideApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.applicationID(w, r)
	if id == "" {
		return
	}
	var req ApplicationDecideRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.DecideApplication(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) enrollApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.applicationID(w, r)
	if id == "" {
		return
	}
	var req ApplicationEnrollRequest
	if r.ContentLength != 0 {
		if !decodeBody(w, r, &req) {
			return
		}
	}
	st, err := h.svc.EnrollApplication(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (h *handler) listEnquiries(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListEnquiries(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createEnquiry(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req EnquiryCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	e, err := h.svc.CreateEnquiry(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (h *handler) getEnquiry(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	id := r.PathValue("enquiryId")
	if strings.TrimSpace(id) == "" {
		writeError(w, errAdmissions("admissions.validation_failed", 400, "enquiry id is required"))
		return
	}
	e, err := h.svc.GetEnquiry(r.Context(), auth, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}
