// HTTP handlers for the students and guardians contracts.
// Handlers do plumbing only: decode, authenticate, check CSRF,
// call the service, encode. Authorization decisions live in the
// service, resolved from server-side memberships. No handler reads
// a tenant, role, or permission from a request parameter, header,
// or body field.
package students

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
		"code": "students.internal", "module": "students", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any, module, code string) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, apperrors.New(module, code, 400, "request body is invalid"))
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

func (h *handler) requireService(w http.ResponseWriter, module, code string) bool {
	if h.svc == nil || h.auth == nil {
		writeError(w, apperrors.New(module, code, 503, "database is not configured"))
		return false
	}
	return true
}

func (h *handler) requireAuth(w http.ResponseWriter, r *http.Request, module, code string) *identity.AuthContext {
	if !h.requireService(w, module, code) {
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

func (h *handler) studentID(w http.ResponseWriter, r *http.Request) string {
	id := r.PathValue("studentId")
	if strings.TrimSpace(id) == "" {
		writeError(w, errStudents("students.validation_failed", 400, "student id is required"))
		return ""
	}
	return id
}

func (h *handler) guardianID(w http.ResponseWriter, r *http.Request) string {
	id := r.PathValue("guardianId")
	if strings.TrimSpace(id) == "" {
		writeError(w, errGuardians("guardians.validation_failed", 400, "guardian id is required"))
		return ""
	}
	return id
}

func (h *handler) listStudents(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	q := r.URL.Query()
	res, err := h.svc.ListStudentsFiltered(r.Context(), auth, StudentFilter{
		StructureID: q.Get("structure_id"), AcademicYearID: q.Get("academic_year_id"),
		EnrollmentStatus: q.Get("enrollment_status"), Residency: q.Get("residency"),
	}, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createStudent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req StudentCreateRequest
	if !decodeBody(w, r, &req, "students", "students.validation_failed") {
		return
	}
	st, err := h.svc.CreateStudent(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (h *handler) getStudent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	st, err := h.svc.GetStudent(r.Context(), auth, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) updateStudent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	var req StudentUpdateRequest
	if !decodeBody(w, r, &req, "students", "students.validation_failed") {
		return
	}
	st, err := h.svc.UpdateStudent(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) listStudentGuardians(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "guardians", "guardians.database_unavailable")
	if auth == nil {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListStudentGuardians(r.Context(), auth, id, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) listConsent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListConsent(r.Context(), auth, id, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) updateConsent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	var req StudentConsentUpdateRequest
	if !decodeBody(w, r, &req, "students", "students.validation_failed") {
		return
	}
	c, err := h.svc.UpdateConsent(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *handler) promoteStudent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	var req StudentPromoteRequest
	if !decodeBody(w, r, &req, "students", "students.validation_failed") {
		return
	}
	st, err := h.svc.Promote(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) transferStudent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	var req StudentTransferRequest
	if !decodeBody(w, r, &req, "students", "students.validation_failed") {
		return
	}
	st, err := h.svc.Transfer(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) withdrawStudent(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "students", "students.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.studentID(w, r)
	if id == "" {
		return
	}
	var req StudentWithdrawRequest
	if !decodeBody(w, r, &req, "students", "students.validation_failed") {
		return
	}
	st, err := h.svc.Withdraw(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) listGuardians(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "guardians", "guardians.database_unavailable")
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListGuardians(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) createGuardian(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "guardians", "guardians.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req GuardianCreateRequest
	if !decodeBody(w, r, &req, "guardians", "guardians.validation_failed") {
		return
	}
	g, err := h.svc.CreateGuardian(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (h *handler) getGuardian(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "guardians", "guardians.database_unavailable")
	if auth == nil {
		return
	}
	id := h.guardianID(w, r)
	if id == "" {
		return
	}
	g, err := h.svc.GetGuardian(r.Context(), auth, id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *handler) updateGuardian(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "guardians", "guardians.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.guardianID(w, r)
	if id == "" {
		return
	}
	var req GuardianUpdateRequest
	if !decodeBody(w, r, &req, "guardians", "guardians.validation_failed") {
		return
	}
	g, err := h.svc.UpdateGuardian(r.Context(), auth, id, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *handler) createRelationship(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "guardians", "guardians.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := h.guardianID(w, r)
	if id == "" {
		return
	}
	var req GuardianRelationshipCreateRequest
	if !decodeBody(w, r, &req, "guardians", "guardians.validation_failed") {
		return
	}
	rel, err := h.svc.CreateRelationship(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rel)
}

func (h *handler) verifyRelationship(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r, "guardians", "guardians.database_unavailable")
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	id := r.PathValue("relationshipId")
	if strings.TrimSpace(id) == "" {
		writeError(w, errGuardians("guardians.validation_failed", 400, "relationship id is required"))
		return
	}
	var req GuardianRelationshipVerifyRequest
	if !decodeBody(w, r, &req, "guardians", "guardians.validation_failed") {
		return
	}
	rel, err := h.svc.VerifyRelationship(r.Context(), auth, id, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rel)
}
