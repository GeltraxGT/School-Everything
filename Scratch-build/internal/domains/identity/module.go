// Package identity is the identity + tenancy domain module. It owns
// user accounts, credentials (Argon2id hashes only), sessions and
// refresh tokens, tenant memberships, scoped role assignments, and
// invitations. Other modules must not read its tables directly;
// they use its published interface (DOMAIN_MAP section 3.2).
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). The foundation header-tenant probe
// endpoint is gone: it contradicted ADR-011 and the contract does
// not include it.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 identity.database_unavailable
// instead of placeholder success (ADR-013). When DATABASE_URL is
// unset the server registers Module().
package identity

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the identity domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the identity domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db))
}

// ModuleWithService registers the identity domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "identity",
		Prefix: "/api/v1/identity",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("POST /api/v1/identity/auth/login", func(w http.ResponseWriter, r *http.Request) {
				h.login(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/logout", func(w http.ResponseWriter, r *http.Request) {
				h.logout(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
				h.refresh(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/auth/me", func(w http.ResponseWriter, r *http.Request) {
				h.me(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/auth/memberships", func(w http.ResponseWriter, r *http.Request) {
				h.memberships(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/tenant/select", func(w http.ResponseWriter, r *http.Request) {
				h.tenantSelect(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/auth/sessions", func(w http.ResponseWriter, r *http.Request) {
				h.sessions(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/sessions/{sessionId}/revoke", func(w http.ResponseWriter, r *http.Request) {
				h.sessionRevoke(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/users", func(w http.ResponseWriter, r *http.Request) {
				h.staffList(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/identity/users/{userId}", func(w http.ResponseWriter, r *http.Request) {
				h.staffUpdate(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/invitations", func(w http.ResponseWriter, r *http.Request) {
				h.invitationCreate(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/invitations", func(w http.ResponseWriter, r *http.Request) {
				h.invitationList(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/invitations/{invitationId}/cancel", func(w http.ResponseWriter, r *http.Request) {
				h.invitationCancel(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/invitations/{token}/accept", func(w http.ResponseWriter, r *http.Request) {
				h.invitationAccept(w, r)
			})
		},
	}
}
