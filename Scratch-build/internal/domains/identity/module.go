// Package identity is the identity + tenancy domain module. It owns
// tenant context, user identity, roles, and sessions. Other modules
// must not read its tables directly; they use its published interface.
//
// Foundation slice: tenant-context validation only. Authentication,
// RBAC/ABAC, session lifecycle, and password hashing are owned by
// agent 2 (identity, access & tenant security) in Phase 1.
package identity

import (
	"encoding/json"
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/tenancy"
)

// Module registers the identity domain.
func Module() registry.Module {
	return registry.Module{
		Name:   "identity",
		Prefix: "/api/v1/identity",
		Routes: func(mux *http.ServeMux) {
			mux.Handle("/api/v1/identity/tenant", tenancy.Require(http.HandlerFunc(tenantHandler)))
		},
	}
}

// tenantHandler echoes the resolved tenant for the caller. It proves
// tenant context flows end to end and that two tenants never share
// a context. It returns no user data.
func tenantHandler(w http.ResponseWriter, r *http.Request) {
	t, ok := tenancy.FromContext(r.Context())
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"identity.tenant_missing","module":"identity","message":"tenant is required"}}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"tenant_id": t.ID,
		"module":    "identity",
	})
}
