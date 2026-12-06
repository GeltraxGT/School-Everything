// HTTP handlers for the institution contract. Handlers do plumbing
// only: decode, authenticate, check CSRF, call the service, encode.
// Authorization decisions live in the service, resolved from
// server-side memberships. No handler reads a tenant, role, or
// permission from a request parameter, header, or body field. The
// platform-operator tenant paths are the one exception the contract
// names: their tenantId names the tenant being administered, not
// the caller's session tenant.
package institution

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
		"code": "institution.internal", "module": "institution", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errInst("institution.validation_failed", 400, "request body is invalid"))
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
// no database is configured, so every institution endpoint reports
// 503 instead of a placeholder success (ADR-013).
type handler struct {
	svc *Service
}

func (h *handler) requireService(w http.ResponseWriter) bool {
	if h.svc == nil {
		writeError(w, errInst("institution.database_unavailable", 503, "institution database is not configured"))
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
		writeError(w, errIdent("identity.unauthenticated", 401, "no valid session was presented"))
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
		writeError(w, errIdent("identity.csrf_invalid", 403, "CSRF token is missing or invalid"))
		return false
	}
	return true
}

func (h *handler) tenantCreate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req TenantCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := h.svc.CreateTenant(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (h *handler) tenantGet(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	tenantID := r.PathValue("tenantId")
	if strings.TrimSpace(tenantID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "tenant id is required"))
		return
	}
	t, err := h.svc.GetTenant(r.Context(), auth, tenantID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) tenantActivate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	tenantID := r.PathValue("tenantId")
	if strings.TrimSpace(tenantID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "tenant id is required"))
		return
	}
	t, err := h.svc.ActivateTenant(r.Context(), auth, tenantID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) tenantSuspend(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	tenantID := r.PathValue("tenantId")
	if strings.TrimSpace(tenantID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "tenant id is required"))
		return
	}
	t, err := h.svc.SuspendTenant(r.Context(), auth, tenantID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) sessionTenantGet(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	t, err := h.svc.GetSessionTenant(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) sessionTenantPatch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req TenantUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := h.svc.UpdateSessionTenant(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) configGet(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	cfg, err := h.svc.GetConfig(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (h *handler) configPatch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req ConfigUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	cfg, err := h.svc.UpdateConfig(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (h *handler) configHistory(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListConfigHistory(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) campusList(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListCampuses(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) campusCreate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req CampusCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	c, err := h.svc.CreateCampus(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *handler) campusGet(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	campusID := r.PathValue("campusId")
	if strings.TrimSpace(campusID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "campus id is required"))
		return
	}
	c, err := h.svc.GetCampus(r.Context(), auth, campusID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *handler) campusPatch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	campusID := r.PathValue("campusId")
	if strings.TrimSpace(campusID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "campus id is required"))
		return
	}
	var req CampusUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	c, err := h.svc.UpdateCampus(r.Context(), auth, campusID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *handler) yearList(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListAcademicYears(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) yearCreate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req AcademicYearCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	y, err := h.svc.CreateAcademicYear(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, y)
}

func (h *handler) yearGet(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	yearID := r.PathValue("academicYearId")
	if strings.TrimSpace(yearID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "academic year id is required"))
		return
	}
	y, err := h.svc.GetAcademicYear(r.Context(), auth, yearID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, y)
}

func (h *handler) yearPatch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	yearID := r.PathValue("academicYearId")
	if strings.TrimSpace(yearID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "academic year id is required"))
		return
	}
	var req AcademicYearUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	y, err := h.svc.UpdateAcademicYear(r.Context(), auth, yearID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, y)
}

func (h *handler) termList(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	yearID := r.PathValue("academicYearId")
	if strings.TrimSpace(yearID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "academic year id is required"))
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListTerms(r.Context(), auth, yearID, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) termCreate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	yearID := r.PathValue("academicYearId")
	if strings.TrimSpace(yearID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "academic year id is required"))
		return
	}
	var req TermCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := h.svc.CreateTerm(r.Context(), auth, yearID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (h *handler) termGet(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	termID := r.PathValue("termId")
	if strings.TrimSpace(termID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "term id is required"))
		return
	}
	t, err := h.svc.GetTerm(r.Context(), auth, termID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) termPatch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	termID := r.PathValue("termId")
	if strings.TrimSpace(termID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "term id is required"))
		return
	}
	var req TermUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := h.svc.UpdateTerm(r.Context(), auth, termID, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) holidayList(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListHolidays(r.Context(), auth, r.URL.Query().Get("academic_year_id"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) holidayCreate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HolidayCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	hol, err := h.svc.CreateHoliday(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, hol)
}

func (h *handler) holidayGet(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	holidayID := r.PathValue("holidayId")
	if strings.TrimSpace(holidayID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "holiday id is required"))
		return
	}
	hol, err := h.svc.GetHoliday(r.Context(), auth, holidayID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hol)
}

func (h *handler) holidayDelete(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	holidayID := r.PathValue("holidayId")
	if strings.TrimSpace(holidayID) == "" {
		writeError(w, errInst("institution.validation_failed", 400, "holiday id is required"))
		return
	}
	hol, err := h.svc.DeleteHoliday(r.Context(), auth, holidayID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hol)
}
