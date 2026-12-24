// Wiring for the timetable module. The module never opens a
// database connection: the server opens the single shared pool and
// injects it. Module() registers with no database, so every
// endpoint reports 503 instead of placeholder success (ADR-013).
//
// ModuleWithDB takes the shared *pgxpool.Pool, as the Phase 2
// brief specifies, and registers the data service. It carries no
// identity service, so its handlers report 503
// timetable.auth_unavailable until an AuthProvider is wired; the
// coordinator wires auth with ModuleWithDatabase (shared
// *database.DB, which builds the identity service) or with
// ModuleWithService (explicit service and auth provider, used by
// tests).
package timetable

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the timetable domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{})
}

// ModuleWithDB registers the timetable domain over the shared pool.
// A nil pool is the same as Module.
func ModuleWithDB(pool *pgxpool.Pool) registry.Module {
	if pool == nil {
		return Module()
	}
	return ModuleWithService(NewService(pool), nil)
}

// ModuleWithDatabase registers the timetable domain over the
// shared *database.DB and builds the identity auth provider from
// it. This is the production wiring: one DB handle, one identity
// service, no second pool.
func ModuleWithDatabase(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db.Pool()), identity.NewService(db))
}

// ModuleWithService registers the timetable domain over an explicit
// service and auth provider. Tests use this to inject a test
// database and the identity service built on it.
func ModuleWithService(svc *Service, auth AuthProvider) registry.Module {
	return moduleWithHandler(&handler{svc: svc, auth: auth})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "timetable",
		Prefix: "/api/v1/timetable",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/timetable", func(w http.ResponseWriter, r *http.Request) {
				h.listSlots(w, r)
			})
			mux.HandleFunc("GET /api/v1/timetable/students/{studentId}", func(w http.ResponseWriter, r *http.Request) {
				h.studentTimetable(w, r)
			})
			mux.HandleFunc("POST /api/v1/timetable/slots", func(w http.ResponseWriter, r *http.Request) {
				h.createSlot(w, r)
			})
			mux.HandleFunc("GET /api/v1/timetable/slots/{slotId}", func(w http.ResponseWriter, r *http.Request) {
				h.getSlot(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/timetable/slots/{slotId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateSlot(w, r)
			})
			mux.HandleFunc("DELETE /api/v1/timetable/slots/{slotId}", func(w http.ResponseWriter, r *http.Request) {
				h.deleteSlot(w, r)
			})
			mux.HandleFunc("POST /api/v1/timetable/conflicts", func(w http.ResponseWriter, r *http.Request) {
				h.checkConflicts(w, r)
			})
			mux.HandleFunc("GET /api/v1/timetable/setup", func(w http.ResponseWriter, r *http.Request) {
				h.setup(w, r)
			})
			mux.HandleFunc("POST /api/v1/timetable/generate", func(w http.ResponseWriter, r *http.Request) {
				h.generate(w, r)
			})
			mux.HandleFunc("GET /api/v1/timetable/substitutions", func(w http.ResponseWriter, r *http.Request) {
				h.listSubstitutions(w, r)
			})
			mux.HandleFunc("POST /api/v1/timetable/substitutions", func(w http.ResponseWriter, r *http.Request) {
				h.createSubstitution(w, r)
			})
			mux.HandleFunc("POST /api/v1/timetable/substitutions/{substitutionId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approveSubstitution(w, r)
			})
		},
	}
}
