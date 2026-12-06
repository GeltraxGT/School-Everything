// Package transport is the transport domain module. It owns
// routes, stops, vehicles, vehicle documents, drivers,
// attendants, and student-route assignments (migration 0014).
// Other modules must not read its tables directly; they use its
// published interface.
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Cross-tenant ids are 404, never 403.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 transport.database_unavailable
// instead of placeholder success (ADR-013).
package transport

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the transport domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the transport domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the transport domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "transport",
		Prefix: "/api/v1/transport",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/transport/routes", func(w http.ResponseWriter, r *http.Request) {
				h.listRoutes(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/routes", func(w http.ResponseWriter, r *http.Request) {
				h.createRoute(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/routes/{routeId}", func(w http.ResponseWriter, r *http.Request) {
				h.getRoute(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/transport/routes/{routeId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateRoute(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/routes/{routeId}/stops", func(w http.ResponseWriter, r *http.Request) {
				h.listStops(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/routes/{routeId}/stops", func(w http.ResponseWriter, r *http.Request) {
				h.createStop(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/stops/{stopId}", func(w http.ResponseWriter, r *http.Request) {
				h.getStop(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/transport/stops/{stopId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateStop(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/vehicles", func(w http.ResponseWriter, r *http.Request) {
				h.listVehicles(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/vehicles", func(w http.ResponseWriter, r *http.Request) {
				h.createVehicle(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/vehicles/{vehicleId}", func(w http.ResponseWriter, r *http.Request) {
				h.getVehicle(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/transport/vehicles/{vehicleId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateVehicle(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/vehicles/{vehicleId}/documents", func(w http.ResponseWriter, r *http.Request) {
				h.listDocuments(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/vehicles/{vehicleId}/documents", func(w http.ResponseWriter, r *http.Request) {
				h.createDocument(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/documents/{documentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getDocument(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/maintenance-reminders", func(w http.ResponseWriter, r *http.Request) {
				h.listMaintenanceReminders(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/drivers", func(w http.ResponseWriter, r *http.Request) {
				h.listDrivers(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/drivers", func(w http.ResponseWriter, r *http.Request) {
				h.createDriver(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/drivers/{driverId}", func(w http.ResponseWriter, r *http.Request) {
				h.getDriver(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/transport/drivers/{driverId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateDriver(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/attendants", func(w http.ResponseWriter, r *http.Request) {
				h.listAttendants(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/attendants", func(w http.ResponseWriter, r *http.Request) {
				h.createAttendant(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/attendants/{attendantId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAttendant(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/transport/attendants/{attendantId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateAttendant(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/assignments", func(w http.ResponseWriter, r *http.Request) {
				h.listAssignments(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/assignments", func(w http.ResponseWriter, r *http.Request) {
				h.createAssignment(w, r)
			})
			mux.HandleFunc("GET /api/v1/transport/assignments/{assignmentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAssignment(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/transport/assignments/{assignmentId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateAssignment(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/assignments/{assignmentId}/cancel", func(w http.ResponseWriter, r *http.Request) {
				h.cancelAssignment(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/assignments/{assignmentId}/drop", func(w http.ResponseWriter, r *http.Request) {
				h.dropAssignment(w, r)
			})
			mux.HandleFunc("POST /api/v1/transport/assignments/{assignmentId}/pickup", func(w http.ResponseWriter, r *http.Request) {
				h.pickupAssignment(w, r)
			})
		},
	}
}
