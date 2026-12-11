package hostel

import (
	"net/http"
	"time"
)

func (h *handler) registerGateRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/hostel/gate-movements", h.recordGateMovement)
	mux.HandleFunc("POST /api/v1/hostel/gate-movements/batch", h.recordGateBatch)
	mux.HandleFunc("GET /api/v1/hostel/gate-movements", h.listGateMovements)
	mux.HandleFunc("GET /api/v1/hostel/presence", h.presence)
}

// recordGateMovement: 201 when recorded, 200 when it was an offline replay.
func (h *handler) recordGateMovement(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil || !h.requireCSRF(w, r, auth) {
		return
	}
	var req GateMovementCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	g, created, err := h.svc.RecordGateMovement(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, g)
}

func (h *handler) recordGateBatch(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil || !h.requireCSRF(w, r, auth) {
		return
	}
	var req GateMovementBatchRequest
	if !decodeBody(w, r, &req) {
		return
	}
	resp, err := h.svc.RecordGateMovementsBatch(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func parseTimeParam(r *http.Request, name string) (*time.Time, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, errValidation(name + " must be an RFC 3339 timestamp")
	}
	return &t, nil
}

func (h *handler) listGateMovements(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	from, err := parseTimeParam(r, "from")
	if err != nil {
		writeError(w, err)
		return
	}
	to, err := parseTimeParam(r, "to")
	if err != nil {
		writeError(w, err)
		return
	}
	page, pageSize := parsePagination(r)
	resp, err := h.svc.ListGateMovements(r.Context(), auth, r.URL.Query().Get("student_id"), from, to, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *handler) presence(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	resp, err := h.svc.Presence(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
