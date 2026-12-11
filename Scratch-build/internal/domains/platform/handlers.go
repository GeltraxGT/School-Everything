package platform

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

const maxBodyBytes = 64 << 10

type handler struct{ svc *Service }

func (h *handler) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/platform/me", h.me)
	mux.HandleFunc("GET /api/v1/platform/entitlements/me", h.myEntitlements)
	mux.HandleFunc("GET /api/v1/platform/tenants", h.listTenants)
	mux.HandleFunc("GET /api/v1/platform/tenants/{tenantId}/entitlements", h.getEntitlements)
	mux.HandleFunc("PUT /api/v1/platform/tenants/{tenantId}/entitlements", h.updateEntitlements)
	mux.HandleFunc("GET /api/v1/platform/tenants/{tenantId}/plan", h.getPlan)
	mux.HandleFunc("PUT /api/v1/platform/tenants/{tenantId}/plan", h.updatePlan)
	mux.HandleFunc("GET /api/v1/platform/blocks", h.listBlocks)
	mux.HandleFunc("POST /api/v1/platform/blocks", h.createBlock)
	mux.HandleFunc("DELETE /api/v1/platform/blocks/{blockId}", h.revokeBlock)
	mux.HandleFunc("GET /api/v1/platform/usage", h.usage)
	mux.HandleFunc("GET /api/v1/platform/audit", h.listAudit)
}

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
		"code": "platform.internal", "module": "platform", "message": "internal error",
	}})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, errPlatform("platform.validation_failed", 400, "request body is invalid"))
		return false
	}
	return true
}

// requireAuth loads the session; unsafe methods also need the CSRF token.
func (h *handler) requireAuth(w http.ResponseWriter, r *http.Request) *identity.AuthContext {
	if h.svc == nil || h.svc.db == nil {
		writeError(w, errPlatform("platform.database_unavailable", 503, "The platform service is not available."))
		return nil
	}
	cookie, err := r.Cookie(identity.CookieName)
	if err != nil {
		writeError(w, errIdentity("identity.unauthenticated", 401, "No valid session was presented."))
		return nil
	}
	auth, err := h.svc.Auth().LoadSession(r.Context(), cookie.Value)
	if err != nil {
		writeError(w, err)
		return nil
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead &&
		!h.svc.Auth().VerifyCSRF(auth, r.Header.Get(identity.CSRFHeader)) {
		writeError(w, errIdentity("identity.csrf_invalid", 403, "CSRF token is missing or invalid"))
		return nil
	}
	return auth
}

// respond writes v (or the error) with the given success status.
func respond(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, status, v)
}

func (h *handler) me(w http.ResponseWriter, r *http.Request) {
	if auth := h.requireAuth(w, r); auth != nil {
		writeJSON(w, http.StatusOK, h.svc.Me(auth))
	}
}

func (h *handler) myEntitlements(w http.ResponseWriter, r *http.Request) {
	if auth := h.requireAuth(w, r); auth != nil {
		v, err := h.svc.MyEntitlements(r.Context(), auth)
		respond(w, http.StatusOK, v, err)
	}
}

func (h *handler) listTenants(w http.ResponseWriter, r *http.Request) {
	if auth := h.requireAuth(w, r); auth != nil {
		v, err := h.svc.ListTenants(r.Context(), auth)
		respond(w, http.StatusOK, v, err)
	}
}

func (h *handler) getEntitlements(w http.ResponseWriter, r *http.Request) {
	if auth := h.requireAuth(w, r); auth != nil {
		v, err := h.svc.GetEntitlements(r.Context(), auth, r.PathValue("tenantId"))
		respond(w, http.StatusOK, v, err)
	}
}

func (h *handler) updateEntitlements(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	var req EntitlementsUpdateRequest
	if auth == nil || !decodeBody(w, r, &req) {
		return
	}
	v, err := h.svc.UpdateEntitlements(r.Context(), auth, r.PathValue("tenantId"), req)
	respond(w, http.StatusOK, v, err)
}

func (h *handler) getPlan(w http.ResponseWriter, r *http.Request) {
	if auth := h.requireAuth(w, r); auth != nil {
		v, err := h.svc.GetPlan(r.Context(), auth, r.PathValue("tenantId"))
		respond(w, http.StatusOK, v, err)
	}
}

func (h *handler) updatePlan(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	var req PlanUpdateRequest
	if auth == nil || !decodeBody(w, r, &req) {
		return
	}
	v, err := h.svc.UpdatePlan(r.Context(), auth, r.PathValue("tenantId"), req)
	respond(w, http.StatusOK, v, err)
}

func (h *handler) listBlocks(w http.ResponseWriter, r *http.Request) {
	if auth := h.requireAuth(w, r); auth != nil {
		v, err := h.svc.ListBlocks(r.Context(), auth, r.URL.Query().Get("active") == "true")
		respond(w, http.StatusOK, v, err)
	}
}

func (h *handler) createBlock(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	var req BlockCreateRequest
	if auth == nil || !decodeBody(w, r, &req) {
		return
	}
	v, err := h.svc.CreateBlock(r.Context(), auth, req)
	respond(w, http.StatusCreated, v, err)
}

func (h *handler) revokeBlock(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if err := h.svc.RevokeBlock(r.Context(), auth, r.PathValue("blockId")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) usage(w http.ResponseWriter, r *http.Request) {
	if auth := h.requireAuth(w, r); auth != nil {
		v, err := h.svc.Usage(r.Context(), auth)
		respond(w, http.StatusOK, v, err)
	}
}

func (h *handler) listAudit(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	v, err := h.svc.ListAudit(r.Context(), auth, page, size)
	respond(w, http.StatusOK, v, err)
}
