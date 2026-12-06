// Package facilities is the facilities domain module. It owns
// facilities, rooms, bookings, inventory assets, maintenance
// requests, stock checks, and the audit trail (migration 0015).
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
// so every endpoint reports 503 facilities.database_unavailable
// instead of placeholder success (ADR-013).
package facilities

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the facilities domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the facilities domain over the shared
// pool db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the facilities domain over an
// explicit service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "facilities",
		Prefix: "/api/v1/facilities",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/facilities", func(w http.ResponseWriter, r *http.Request) {
				h.listFacilities(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities", func(w http.ResponseWriter, r *http.Request) {
				h.createFacility(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/{facilityId}", func(w http.ResponseWriter, r *http.Request) {
				h.getFacility(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/facilities/{facilityId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateFacility(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/audit-trail", func(w http.ResponseWriter, r *http.Request) {
				h.listAuditTrail(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/bookings", func(w http.ResponseWriter, r *http.Request) {
				h.listBookings(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/bookings", func(w http.ResponseWriter, r *http.Request) {
				h.createBooking(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/bookings/{bookingId}", func(w http.ResponseWriter, r *http.Request) {
				h.getBooking(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/facilities/bookings/{bookingId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateBooking(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/bookings/{bookingId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approveBooking(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/bookings/{bookingId}/cancel", func(w http.ResponseWriter, r *http.Request) {
				h.cancelBooking(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/inventory", func(w http.ResponseWriter, r *http.Request) {
				h.listAssets(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/inventory", func(w http.ResponseWriter, r *http.Request) {
				h.createAsset(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/inventory/{assetId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAsset(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/facilities/inventory/{assetId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateAsset(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/maintenance", func(w http.ResponseWriter, r *http.Request) {
				h.listMaintenance(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/maintenance", func(w http.ResponseWriter, r *http.Request) {
				h.createMaintenance(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/maintenance/{maintenanceId}", func(w http.ResponseWriter, r *http.Request) {
				h.getMaintenance(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/facilities/maintenance/{maintenanceId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateMaintenance(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/maintenance/{maintenanceId}/resolve", func(w http.ResponseWriter, r *http.Request) {
				h.resolveMaintenance(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/rooms", func(w http.ResponseWriter, r *http.Request) {
				h.listRooms(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/rooms", func(w http.ResponseWriter, r *http.Request) {
				h.createRoom(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/rooms/{roomId}", func(w http.ResponseWriter, r *http.Request) {
				h.getRoom(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/facilities/rooms/{roomId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateRoom(w, r)
			})
			mux.HandleFunc("GET /api/v1/facilities/stock-checks", func(w http.ResponseWriter, r *http.Request) {
				h.listStockChecks(w, r)
			})
			mux.HandleFunc("POST /api/v1/facilities/stock-checks", func(w http.ResponseWriter, r *http.Request) {
				h.createStockCheck(w, r)
			})
		},
	}
}
