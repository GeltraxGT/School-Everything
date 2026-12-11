// Package platform is the owner and developer console domain. It owns
// the platform-level tables: tenant entitlements, tenant plans, the IP,
// user, and tenant blocklist, and the operator audit trail. Those tables
// span tenants and therefore carry no tenant row-level security; the
// service restricts them to operators. It is also the edge policy
// provider: the edge asks platform whether a request is blocked and
// whether a tenant has a module enabled. Other modules must not read its
// tables directly.
//
// Tenant resolution comes from the authenticated session, never from a
// header (ADR-011). Unknown or malformed tenant ids are 404. Every
// operator write persists its row and its platform_audit row in one
// transaction.
//
// Wiring: this module never opens a database connection. The server
// injects the shared pool through NewService and ModuleWithService. Module() registers with no service, so every endpoint
// reports 503 platform.database_unavailable instead of placeholder
// success (ADR-013).
package platform

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the platform domain with no service. Use it only when
// no pool exists; handlers return 503.
func Module() registry.Module {
	return ModuleWithService(nil)
}

// ModuleWithService registers the platform domain over an explicit
// service. A nil service is the same as Module: every route reports 503
// platform.database_unavailable. Tests use this to inject a test
// database.
func ModuleWithService(svc *Service) registry.Module {
	h := &handler{svc: svc}
	return registry.Module{
		Name:   "platform",
		Prefix: "/api/v1/platform",
		Routes: func(mux *http.ServeMux) {
			h.routes(mux)
		},
	}
}
