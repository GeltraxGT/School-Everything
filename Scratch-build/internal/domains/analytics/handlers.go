// HTTP handlers for the analytics contract. Handlers do plumbing
// only: decode, authenticate, check CSRF, call the service,
// encode. Authorization decisions live in the service, resolved
// from server-side memberships. No handler reads a tenant, role,
// or permission from a request parameter, header, or body field.
package analytics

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
		"code": "analytics.internal", "module": "analytics", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errAnalytics("analytics.validation_failed", 400, "request body is invalid"))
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

// handler is the HTTP surface over a Service. A nil Service means
// no database is configured, so every analytics endpoint reports
// 503 instead of a placeholder success (ADR-013).
type handler struct {
	svc *Service
}

func (h *handler) requireService(w http.ResponseWriter) bool {
	if h.svc == nil {
		writeError(w, errAnalytics("analytics.database_unavailable", 503, "analytics database is not configured"))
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

func (h *handler) requireCSRF(w http.ResponseWriter, r *http.Request, auth *identity.AuthContext) bool {
	if !h.svc.Auth().VerifyCSRF(auth, r.Header.Get(identity.CSRFHeader)) {
		writeError(w, apperrors.New("identity", "identity.csrf_invalid", 403, "CSRF token is missing or invalid"))
		return false
	}
	return true
}

func (h *handler) dashboard(w http.ResponseWriter, r *http.Request, kind string) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	year := r.URL.Query().Get("academic_year_id")
	switch kind {
	case "enrollment":
		res, err := h.svc.EnrollmentDashboard(r.Context(), auth, year)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	case "attendance":
		res, err := h.svc.AttendanceDashboard(r.Context(), auth, year)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	case "academic":
		res, err := h.svc.AcademicDashboard(r.Context(), auth, year)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	case "finance":
		res, err := h.svc.FinanceDashboard(r.Context(), auth, year)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	case "hostel":
		res, err := h.svc.HostelDashboard(r.Context(), auth, year)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

func (h *handler) getMetrics(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.InfraMetrics(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) listReports(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListReports(r.Context(), auth, r.URL.Query().Get("scope"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req ReportDefinitionCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := h.svc.CreateReport(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *handler) getReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.GetReport(r.Context(), auth, r.PathValue("reportId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) updateReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req ReportDefinitionUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateReport(r.Context(), auth, r.PathValue("reportId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) runReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	res, err := h.svc.RunReport(r.Context(), auth, r.PathValue("reportId"), correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *handler) listReportRuns(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListReportRuns(r.Context(), auth, r.PathValue("reportId"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getReportRun(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.GetReportRun(r.Context(), auth, r.PathValue("reportRunId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) listScheduledReports(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListScheduledReports(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createScheduledReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req ScheduledReportCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := h.svc.CreateScheduledReport(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *handler) getScheduledReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.GetScheduledReport(r.Context(), auth, r.PathValue("scheduledReportId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) updateScheduledReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req ScheduledReportUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateScheduledReport(r.Context(), auth, r.PathValue("scheduledReportId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) deleteScheduledReport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	if err := h.svc.DeleteScheduledReport(r.Context(), auth, r.PathValue("scheduledReportId")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) listExports(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListExports(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createExport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req ExportJobCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := h.svc.CreateExport(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *handler) getExport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.GetExport(r.Context(), auth, r.PathValue("exportId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) downloadExport(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	csvBytes, err := h.svc.DownloadExport(r.Context(), auth, r.PathValue("exportId"))
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="export.csv"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(csvBytes)
}
