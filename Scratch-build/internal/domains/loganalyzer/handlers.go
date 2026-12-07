// HTTP handlers for the audit and log-analyzer contract. Handlers
// do plumbing only: decode, authenticate, check CSRF, call the
// service, encode. Authorization decisions live in the service,
// resolved from server-side memberships. No handler reads a
// tenant, role, or permission from a request parameter, header,
// or body field. There is deliberately no log-ingestion write
// handler: logs are written by the platform, never by clients.
package loganalyzer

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
		"code": "audit.internal", "module": "audit", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errAudit("audit.validation_failed", 400, "request body is invalid"))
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
// no database is configured, so every audit endpoint reports 503
// instead of a placeholder success (ADR-013).
type handler struct {
	svc *Service
}

func (h *handler) requireService(w http.ResponseWriter) bool {
	if h.svc == nil {
		writeError(w, errAudit("audit.database_unavailable", 503, "audit database is not configured"))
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

// ---- audit events ----

func (h *handler) listAuditEvents(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	q := r.URL.Query()
	from, err := parseFilterTime(q.Get("from"))
	if err != nil {
		writeError(w, err)
		return
	}
	to, err := parseFilterTime(q.Get("to"))
	if err != nil {
		writeError(w, err)
		return
	}
	f := AuditEventFilter{
		ActorID: q.Get("actor_id"), Domain: q.Get("domain"),
		Action: q.Get("action"), ResourceID: q.Get("resource_id"),
		From: from, To: to,
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListAuditEvents(r.Context(), auth, f, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getAuditEvent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	e, err := h.svc.GetAuditEvent(r.Context(), auth, r.PathValue("auditEventId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// ---- application logs ----

func (h *handler) searchLogs(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	q := r.URL.Query()
	from, err := parseFilterTime(q.Get("from"))
	if err != nil {
		writeError(w, err)
		return
	}
	to, err := parseFilterTime(q.Get("to"))
	if err != nil {
		writeError(w, err)
		return
	}
	f := LogFilter{
		From: from, To: to, Severity: q.Get("severity"),
		Module: q.Get("module"), CorrelationID: q.Get("correlation_id"),
		Query: q.Get("q"),
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.SearchLogs(r.Context(), auth, f, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getLogEntry(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	e, err := h.svc.GetLogEntry(r.Context(), auth, r.PathValue("logId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// ---- error groups ----

func (h *handler) listErrorGroups(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListErrorGroups(r.Context(), auth, r.URL.Query().Get("module"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getErrorGroup(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	g, err := h.svc.GetErrorGroup(r.Context(), auth, r.PathValue("errorGroupId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// ---- correlation trace ----

func (h *handler) getCorrelationTrace(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	t, err := h.svc.GetCorrelationTrace(r.Context(), auth, r.PathValue("correlationId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// ---- saved searches ----

func (h *handler) listSavedSearches(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListSavedSearches(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createSavedSearch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req SavedSearchCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	sv, err := h.svc.CreateSavedSearch(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sv)
}

func (h *handler) getSavedSearch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	sv, err := h.svc.GetSavedSearch(r.Context(), auth, r.PathValue("savedSearchId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sv)
}

func (h *handler) updateSavedSearch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req SavedSearchUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	sv, err := h.svc.UpdateSavedSearch(r.Context(), auth, r.PathValue("savedSearchId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sv)
}

func (h *handler) deleteSavedSearch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	sv, err := h.svc.DeleteSavedSearch(r.Context(), auth, r.PathValue("savedSearchId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sv)
}

// ---- exports ----

func (h *handler) createExport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req AuditExportJobCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	j, err := h.svc.CreateExport(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, j)
}

func (h *handler) getExport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	j, err := h.svc.GetExport(r.Context(), auth, r.PathValue("exportId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

func (h *handler) downloadExport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	data, err := h.svc.DownloadExport(r.Context(), auth, r.PathValue("exportId"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="audit-export-`+r.PathValue("exportId")+`.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
