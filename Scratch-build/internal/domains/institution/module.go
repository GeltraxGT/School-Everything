// Package institution is the institution + tenancy domain module.
// It owns the tenant registry, tenant configuration and its audit
// history, campuses, academic years, terms, and holidays. Other
// modules must not read its tables directly; they use its published
// interface (DOMAIN_MAP section 3.1): tenant by ID, tenant by
// domain, enabled modules, campus list, configuration read.
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). The platform-operator tenant
// administration paths are the contract's one exception: their
// tenantId names the tenant being administered, not the caller's
// session tenant.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 institution.database_unavailable
// instead of placeholder success (ADR-013). When DATABASE_URL is
// unset the server registers Module().
//
// Note on the ModuleWithDB signature: it takes *database.DB, the
// shared pool handle, exactly as identity.ModuleWithDB does. The
// brief's "*pgxpool.Pool" spelling does not match the identity
// module the brief points at as the pattern; the coordinator wires
// this module the same way it wires identity.
package institution

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the institution domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the institution domain over the shared
// pool db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool. Authentication
// goes through the identity service bound to the same pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the institution domain over an
// explicit service. Tests use this to inject a test database and
// a test identity service.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "institution",
		Prefix: "/api/v1/institution",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("POST /api/v1/institution/tenants", func(w http.ResponseWriter, r *http.Request) {
				h.tenantCreate(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/tenants/{tenantId}", func(w http.ResponseWriter, r *http.Request) {
				h.tenantGet(w, r)
			})
			mux.HandleFunc("POST /api/v1/institution/tenants/{tenantId}/activate", func(w http.ResponseWriter, r *http.Request) {
				h.tenantActivate(w, r)
			})
			mux.HandleFunc("POST /api/v1/institution/tenants/{tenantId}/suspend", func(w http.ResponseWriter, r *http.Request) {
				h.tenantSuspend(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/tenant", func(w http.ResponseWriter, r *http.Request) {
				h.sessionTenantGet(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/institution/tenant", func(w http.ResponseWriter, r *http.Request) {
				h.sessionTenantPatch(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/config", func(w http.ResponseWriter, r *http.Request) {
				h.configGet(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/institution/config", func(w http.ResponseWriter, r *http.Request) {
				h.configPatch(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/config/history", func(w http.ResponseWriter, r *http.Request) {
				h.configHistory(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/campuses", func(w http.ResponseWriter, r *http.Request) {
				h.campusList(w, r)
			})
			mux.HandleFunc("POST /api/v1/institution/campuses", func(w http.ResponseWriter, r *http.Request) {
				h.campusCreate(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/campuses/{campusId}", func(w http.ResponseWriter, r *http.Request) {
				h.campusGet(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/institution/campuses/{campusId}", func(w http.ResponseWriter, r *http.Request) {
				h.campusPatch(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/academic-years", func(w http.ResponseWriter, r *http.Request) {
				h.yearList(w, r)
			})
			mux.HandleFunc("POST /api/v1/institution/academic-years", func(w http.ResponseWriter, r *http.Request) {
				h.yearCreate(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/academic-years/{academicYearId}", func(w http.ResponseWriter, r *http.Request) {
				h.yearGet(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/institution/academic-years/{academicYearId}", func(w http.ResponseWriter, r *http.Request) {
				h.yearPatch(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/academic-years/{academicYearId}/terms", func(w http.ResponseWriter, r *http.Request) {
				h.termList(w, r)
			})
			mux.HandleFunc("POST /api/v1/institution/academic-years/{academicYearId}/terms", func(w http.ResponseWriter, r *http.Request) {
				h.termCreate(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/terms/{termId}", func(w http.ResponseWriter, r *http.Request) {
				h.termGet(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/institution/terms/{termId}", func(w http.ResponseWriter, r *http.Request) {
				h.termPatch(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/holidays", func(w http.ResponseWriter, r *http.Request) {
				h.holidayList(w, r)
			})
			mux.HandleFunc("POST /api/v1/institution/holidays", func(w http.ResponseWriter, r *http.Request) {
				h.holidayCreate(w, r)
			})
			mux.HandleFunc("GET /api/v1/institution/holidays/{holidayId}", func(w http.ResponseWriter, r *http.Request) {
				h.holidayGet(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/institution/holidays/{holidayId}", func(w http.ResponseWriter, r *http.Request) {
				h.holidayDelete(w, r)
			})
		},
	}
}
