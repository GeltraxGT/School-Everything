// HTTP handlers for the hostel contract. Handlers do plumbing
// only: decode, authenticate, check CSRF, call the service,
// encode. Authorization decisions live in the service, resolved
// from server-side memberships. No handler reads a tenant, role,
// or permission from a request parameter, header, or body field.
package hostel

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
		"code": "hostel.internal", "module": "hostel", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errHostel("hostel.validation_failed", 400, "request body is invalid"))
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
// no database is configured, so every hostel endpoint reports 503
// instead of a placeholder success (ADR-013).
type handler struct {
	svc *Service
}

func (h *handler) requireService(w http.ResponseWriter) bool {
	if h.svc == nil {
		writeError(w, errHostel("hostel.database_unavailable", 503, "hostel database is not configured"))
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
	if err := h.svc.checkPathScope(r, auth); err != nil {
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

// ---- buildings ----

func (h *handler) createBuilding(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelBuildingCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	b, err := h.svc.CreateBuilding(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *handler) listBuildings(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListBuildings(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getBuilding(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	b, err := h.svc.GetBuilding(r.Context(), auth, r.PathValue("buildingId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *handler) updateBuilding(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelBuildingUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	b, err := h.svc.UpdateBuilding(r.Context(), auth, r.PathValue("buildingId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// ---- blocks ----

func (h *handler) createBlock(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelBlockCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	b, err := h.svc.CreateBlock(r.Context(), auth, r.PathValue("buildingId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *handler) listBlocks(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListBlocks(r.Context(), auth, r.PathValue("buildingId"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getBlock(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	b, err := h.svc.GetBlock(r.Context(), auth, r.PathValue("blockId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *handler) updateBlock(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelBlockUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	b, err := h.svc.UpdateBlock(r.Context(), auth, r.PathValue("blockId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// ---- floors ----

func (h *handler) createFloor(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelFloorCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	f, err := h.svc.CreateFloor(r.Context(), auth, r.PathValue("blockId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (h *handler) listFloors(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListFloors(r.Context(), auth, r.PathValue("blockId"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getFloor(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	f, err := h.svc.GetFloor(r.Context(), auth, r.PathValue("floorId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (h *handler) updateFloor(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelFloorUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	f, err := h.svc.UpdateFloor(r.Context(), auth, r.PathValue("floorId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// ---- rooms ----

func (h *handler) createRoom(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelRoomCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	rm, err := h.svc.CreateRoom(r.Context(), auth, r.PathValue("floorId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rm)
}

func (h *handler) listRooms(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListRooms(r.Context(), auth, r.PathValue("floorId"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getRoom(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	rm, err := h.svc.GetRoom(r.Context(), auth, r.PathValue("roomId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rm)
}

func (h *handler) updateRoom(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelRoomUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	rm, err := h.svc.UpdateRoom(r.Context(), auth, r.PathValue("roomId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rm)
}

// ---- beds ----

func (h *handler) createBed(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelBedCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	b, err := h.svc.CreateBed(r.Context(), auth, r.PathValue("roomId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *handler) listBeds(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListBeds(r.Context(), auth, r.PathValue("roomId"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getBed(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	b, err := h.svc.GetBed(r.Context(), auth, r.PathValue("bedId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (h *handler) updateBed(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelBedUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	b, err := h.svc.UpdateBed(r.Context(), auth, r.PathValue("bedId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// ---- wardens ----

func (h *handler) createWarden(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelWardenCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	wd, err := h.svc.CreateWarden(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, wd)
}

func (h *handler) listWardens(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListWardens(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getWarden(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	wd, err := h.svc.GetWarden(r.Context(), auth, r.PathValue("wardenId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, wd)
}

func (h *handler) updateWarden(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelWardenUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	wd, err := h.svc.UpdateWarden(r.Context(), auth, r.PathValue("wardenId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, wd)
}

// ---- duty rosters ----

func (h *handler) createDutyRoster(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelDutyRosterCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	ro, err := h.svc.CreateDutyRoster(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ro)
}

func (h *handler) listDutyRosters(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListDutyRosters(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getDutyRoster(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	ro, err := h.svc.GetDutyRoster(r.Context(), auth, r.PathValue("rosterId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ro)
}
