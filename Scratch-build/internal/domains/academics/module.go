// Package academics is the academics domain module. It owns
// academic structures (one model for schools and higher education:
// grade, section, faculty, department, programme, course,
// semester, batch), the subject and course catalogue, faculty
// assignments, and class rosters. Other modules must not read its
// tables directly; they use its published interface (DOMAIN_MAP
// section 3.6).
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Session resolution is the identity
// domain's published interface, injected as an Authenticator;
// this module never reads identity tables itself.
//
// Wiring: this module never opens a database connection. The
// server opens the single shared pool (internal/platform/database)
// and injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests and for integration with the identity
// service. Module() registers with no database, so every endpoint
// reports 503 academics.database_unavailable instead of
// placeholder success (ADR-013). ModuleWithDB wires the pool but
// no session authenticator: a *pgxpool.Pool alone cannot build
// the identity service (it needs a *database.DB), so those
// endpoints report 503 academics.auth_unavailable until the
// coordinator wires ModuleWithService(NewService(pool,
// identityService)). That is the honest state, not a silent gap.
package academics

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the academics domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the academics domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool. The returned
// module has no session authenticator, so its endpoints report
// 503 academics.auth_unavailable; wire the identity service with
// ModuleWithService for live traffic.
func ModuleWithDB(db *pgxpool.Pool) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, nil))
}

// ModuleWithService registers the academics domain over an
// explicit service. Tests and the server integration use this to
// inject the identity service as the session authenticator.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "academics",
		Prefix: "/api/v1/academics",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/academics/structures", func(w http.ResponseWriter, r *http.Request) {
				h.listStructures(w, r)
			})
			mux.HandleFunc("POST /api/v1/academics/structures", func(w http.ResponseWriter, r *http.Request) {
				h.createStructure(w, r)
			})
			mux.HandleFunc("GET /api/v1/academics/structures/{structureId}", func(w http.ResponseWriter, r *http.Request) {
				h.getStructure(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/academics/structures/{structureId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateStructure(w, r)
			})
			mux.HandleFunc("GET /api/v1/academics/structures/{structureId}/roster", func(w http.ResponseWriter, r *http.Request) {
				h.listRoster(w, r)
			})
			mux.HandleFunc("POST /api/v1/academics/structures/{structureId}/roster", func(w http.ResponseWriter, r *http.Request) {
				h.addRoster(w, r)
			})
			mux.HandleFunc("GET /api/v1/academics/subjects", func(w http.ResponseWriter, r *http.Request) {
				h.listSubjects(w, r)
			})
			mux.HandleFunc("POST /api/v1/academics/subjects", func(w http.ResponseWriter, r *http.Request) {
				h.createSubject(w, r)
			})
			mux.HandleFunc("GET /api/v1/academics/subjects/{subjectId}", func(w http.ResponseWriter, r *http.Request) {
				h.getSubject(w, r)
			})
			mux.HandleFunc("GET /api/v1/academics/assignments", func(w http.ResponseWriter, r *http.Request) {
				h.listAssignments(w, r)
			})
			mux.HandleFunc("POST /api/v1/academics/assignments", func(w http.ResponseWriter, r *http.Request) {
				h.createAssignment(w, r)
			})
		},
	}
}
