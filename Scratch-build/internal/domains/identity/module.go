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
// Wiring note: cmd/server registers Module() with no arguments, so
// the module opens its own pool from DATABASE_URL on first use. The
// server already opens a pool and runs migrations at startup; this
// module only reads. When DATABASE_URL is unset the handlers return
// 503 identity.database_unavailable instead of placeholder success
// (ADR-013). Tests use ModuleWithService to inject a database.
package identity

import (
	"context"
	"net/http"
	"os"
	"sync"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

var (
	lazyOnce sync.Once
	lazySvc  *Service
)

// lazyService opens the identity pool from DATABASE_URL once, on
// first use. A nil return means no database is configured.
func lazyService() *Service {
	lazyOnce.Do(func() {
		dsn := os.Getenv("DATABASE_URL")
		if dsn == "" {
			return
		}
		db, err := database.NewFromDSN(context.Background(), dsn)
		if err != nil {
			return
		}
		lazySvc = NewService(db)
	})
	return lazySvc
}

// Module registers the identity domain with a lazily opened
// database handle (see the package doc).
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil}, true)
}

// ModuleWithService registers the identity domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc}, false)
}

func moduleWithHandler(h *handler, lazy bool) registry.Module {
	resolve := func() *handler {
		if lazy && h.svc == nil {
			return &handler{svc: lazyService()}
		}
		return h
	}
	return registry.Module{
		Name:   "identity",
		Prefix: "/api/v1/identity",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("POST /api/v1/identity/auth/login", func(w http.ResponseWriter, r *http.Request) {
				resolve().login(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/logout", func(w http.ResponseWriter, r *http.Request) {
				resolve().logout(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
				resolve().refresh(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/auth/me", func(w http.ResponseWriter, r *http.Request) {
				resolve().me(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/auth/memberships", func(w http.ResponseWriter, r *http.Request) {
				resolve().memberships(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/tenant/select", func(w http.ResponseWriter, r *http.Request) {
				resolve().tenantSelect(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/auth/sessions", func(w http.ResponseWriter, r *http.Request) {
				resolve().sessions(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/auth/sessions/{sessionId}/revoke", func(w http.ResponseWriter, r *http.Request) {
				resolve().sessionRevoke(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/invitations", func(w http.ResponseWriter, r *http.Request) {
				resolve().invitationCreate(w, r)
			})
			mux.HandleFunc("GET /api/v1/identity/invitations", func(w http.ResponseWriter, r *http.Request) {
				resolve().invitationList(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/invitations/{invitationId}/cancel", func(w http.ResponseWriter, r *http.Request) {
				resolve().invitationCancel(w, r)
			})
			mux.HandleFunc("POST /api/v1/identity/invitations/{token}/accept", func(w http.ResponseWriter, r *http.Request) {
				resolve().invitationAccept(w, r)
			})
		},
	}
}
