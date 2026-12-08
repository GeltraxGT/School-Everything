// Wiring for the attendance module. The module never opens a
// database connection: the server opens the single shared pool and
// injects it. Module() registers with no database, so every
// endpoint reports 503 instead of placeholder success (ADR-013).
//
// ModuleWithDB takes the shared *pgxpool.Pool, as the Phase 2
// brief specifies, and registers the data service. It carries no
// identity service and no timetable slot reader, so its handlers
// report 503 attendance.auth_unavailable until an AuthProvider is
// wired; the coordinator wires auth (and the slot reader) with
// ModuleWithDatabase (shared *database.DB, which builds the
// identity service and the timetable service) or with
// ModuleWithService (explicit service and auth provider, used by
// tests).
package attendance

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the attendance domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{})
}

// ModuleWithDB registers the attendance domain over the shared
// pool. A nil pool is the same as Module.
func ModuleWithDB(pool *pgxpool.Pool) registry.Module {
	if pool == nil {
		return Module()
	}
	return ModuleWithService(NewService(pool), nil)
}

// ModuleWithDatabase registers the attendance domain over the
// shared *database.DB, builds the identity auth provider from it,
// and wires the timetable service as the slot reader. This is the
// production wiring: one DB handle, one identity service, one
// timetable service, no second pool.
func ModuleWithDatabase(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	svc := NewService(db.Pool()).WithSlotReader(timetable.NewService(db.Pool()))
	return ModuleWithService(svc, identity.NewService(db))
}

// ModuleWithService registers the attendance domain over an
// explicit service and auth provider. Tests use this to inject a
// test database and the identity service built on it.
func ModuleWithService(svc *Service, auth AuthProvider) registry.Module {
	return moduleWithHandler(&handler{svc: svc, auth: auth})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "attendance",
		Prefix: "/api/v1/attendance",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/attendance/sessions", func(w http.ResponseWriter, r *http.Request) {
				h.listSessions(w, r)
			})
			mux.HandleFunc("POST /api/v1/attendance/sessions", func(w http.ResponseWriter, r *http.Request) {
				h.createSession(w, r)
			})
			mux.HandleFunc("GET /api/v1/attendance/sessions/{sessionId}", func(w http.ResponseWriter, r *http.Request) {
				h.getSession(w, r)
			})
			mux.HandleFunc("POST /api/v1/attendance/sessions/{sessionId}/close", func(w http.ResponseWriter, r *http.Request) {
				h.closeSession(w, r)
			})
			mux.HandleFunc("POST /api/v1/attendance/sessions/{sessionId}/mark", func(w http.ResponseWriter, r *http.Request) {
				h.markSession(w, r)
			})
			mux.HandleFunc("GET /api/v1/attendance/sessions/{sessionId}/records", func(w http.ResponseWriter, r *http.Request) {
				h.listRecords(w, r)
			})
			mux.HandleFunc("GET /api/v1/attendance/summary", func(w http.ResponseWriter, r *http.Request) {
				h.summary(w, r)
			})
			mux.HandleFunc("GET /api/v1/attendance/corrections", func(w http.ResponseWriter, r *http.Request) {
				h.listCorrections(w, r)
			})
			mux.HandleFunc("POST /api/v1/attendance/corrections", func(w http.ResponseWriter, r *http.Request) {
				h.createCorrection(w, r)
			})
			mux.HandleFunc("POST /api/v1/attendance/corrections/{correctionId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approveCorrection(w, r)
			})
		},
	}
}
