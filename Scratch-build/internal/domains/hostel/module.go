// Package hostel is the hostel domain module. It owns buildings,
// blocks, floors, rooms, beds and capacity, applications with
// warden and parent approvals, allocations, transfers,
// check-in and check-out, the waitlist, warden and caretaker
// assignments, duty rosters, out-passes with approvals and return
// confirmation, visitors, mess menus and meal attendance, hostel
// tickets, roll-calls, incidents, and hostel inventory with issue,
// return, and stock checks. Other modules must not read its tables
// directly; they use its published interface (DOMAIN_MAP section
// 3.13).
//
// Tenant resolution comes from the authenticated session, never
// from a header (ADR-011). Cross-tenant ids are 404, never 403.
// Every write that has a defined event schema persists its row
// and its outbox event in the same transaction through
// TenantTxWithSetting (ADR-006); writes with no matching schema
// in api/events persist the row with no outbox row.
//
// Wiring: this module never opens a database connection. The server
// opens the single shared pool (internal/platform/database) and
// injects it with ModuleWithDB; ModuleWithService injects an
// explicit service for tests. Module() registers with no database,
// so every endpoint reports 503 hostel.database_unavailable
// instead of placeholder success (ADR-013).
package hostel

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the hostel domain with no database. Use it only
// when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the hostel domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the hostel domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "hostel",
		Prefix: "/api/v1/hostel",
		Routes: func(mux *http.ServeMux) {
			h.registerGateRoutes(mux)
			mux.HandleFunc("GET /api/v1/hostel/summary", func(w http.ResponseWriter, r *http.Request) {
				h.summary(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/beds", func(w http.ResponseWriter, r *http.Request) {
				h.bedMap(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/family", func(w http.ResponseWriter, r *http.Request) {
				h.family(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/residents", func(w http.ResponseWriter, r *http.Request) {
				h.residents(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/buildings", func(w http.ResponseWriter, r *http.Request) {
				h.listBuildings(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/buildings", func(w http.ResponseWriter, r *http.Request) {
				h.createBuilding(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/buildings/{buildingId}", func(w http.ResponseWriter, r *http.Request) {
				h.getBuilding(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/buildings/{buildingId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateBuilding(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/buildings/{buildingId}/blocks", func(w http.ResponseWriter, r *http.Request) {
				h.listBlocks(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/buildings/{buildingId}/blocks", func(w http.ResponseWriter, r *http.Request) {
				h.createBlock(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/blocks/{blockId}", func(w http.ResponseWriter, r *http.Request) {
				h.getBlock(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/blocks/{blockId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateBlock(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/blocks/{blockId}/floors", func(w http.ResponseWriter, r *http.Request) {
				h.listFloors(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/blocks/{blockId}/floors", func(w http.ResponseWriter, r *http.Request) {
				h.createFloor(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/floors/{floorId}", func(w http.ResponseWriter, r *http.Request) {
				h.getFloor(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/floors/{floorId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateFloor(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/floors/{floorId}/rooms", func(w http.ResponseWriter, r *http.Request) {
				h.listRooms(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/floors/{floorId}/rooms", func(w http.ResponseWriter, r *http.Request) {
				h.createRoom(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/rooms/{roomId}", func(w http.ResponseWriter, r *http.Request) {
				h.getRoom(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/rooms/{roomId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateRoom(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/rooms/{roomId}/beds", func(w http.ResponseWriter, r *http.Request) {
				h.listBeds(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/rooms/{roomId}/beds", func(w http.ResponseWriter, r *http.Request) {
				h.createBed(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/beds/{bedId}", func(w http.ResponseWriter, r *http.Request) {
				h.getBed(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/beds/{bedId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateBed(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/applications", func(w http.ResponseWriter, r *http.Request) {
				h.listApplications(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/applications", func(w http.ResponseWriter, r *http.Request) {
				h.createApplication(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/applications/{applicationId}", func(w http.ResponseWriter, r *http.Request) {
				h.getApplication(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/applications/{applicationId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approveApplication(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/applications/{applicationId}/reject", func(w http.ResponseWriter, r *http.Request) {
				h.rejectApplication(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/applications/{applicationId}/withdraw", func(w http.ResponseWriter, r *http.Request) {
				h.withdrawApplication(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/allocations", func(w http.ResponseWriter, r *http.Request) {
				h.listAllocations(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/allocations", func(w http.ResponseWriter, r *http.Request) {
				h.createAllocation(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/allocations/{allocationId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAllocation(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/allocations/{allocationId}/check-in", func(w http.ResponseWriter, r *http.Request) {
				h.checkInAllocation(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/allocations/{allocationId}/check-out", func(w http.ResponseWriter, r *http.Request) {
				h.checkOutAllocation(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/allocations/{allocationId}/transfer", func(w http.ResponseWriter, r *http.Request) {
				h.transferAllocation(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/allocations/{allocationId}/vacate", func(w http.ResponseWriter, r *http.Request) {
				h.vacateAllocation(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/waitlist", func(w http.ResponseWriter, r *http.Request) {
				h.listWaitlistEntries(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/waitlist", func(w http.ResponseWriter, r *http.Request) {
				h.createWaitlistEntry(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/waitlist/{waitlistId}", func(w http.ResponseWriter, r *http.Request) {
				h.getWaitlistEntry(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/waitlist/{waitlistId}/cancel", func(w http.ResponseWriter, r *http.Request) {
				h.cancelWaitlistEntry(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/wardens", func(w http.ResponseWriter, r *http.Request) {
				h.listWardens(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/wardens", func(w http.ResponseWriter, r *http.Request) {
				h.createWarden(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/wardens/{wardenId}", func(w http.ResponseWriter, r *http.Request) {
				h.getWarden(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/wardens/{wardenId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateWarden(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/duty-rosters", func(w http.ResponseWriter, r *http.Request) {
				h.listDutyRosters(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/duty-rosters", func(w http.ResponseWriter, r *http.Request) {
				h.createDutyRoster(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/duty-rosters/{rosterId}", func(w http.ResponseWriter, r *http.Request) {
				h.getDutyRoster(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/out-passes", func(w http.ResponseWriter, r *http.Request) {
				h.listOutPasses(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/out-passes", func(w http.ResponseWriter, r *http.Request) {
				h.createOutPass(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/out-passes/{outPassId}", func(w http.ResponseWriter, r *http.Request) {
				h.getOutPass(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/out-passes/{outPassId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approveOutPass(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/out-passes/{outPassId}/reject", func(w http.ResponseWriter, r *http.Request) {
				h.rejectOutPass(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/out-passes/{outPassId}/return", func(w http.ResponseWriter, r *http.Request) {
				h.returnOutPass(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/visitors", func(w http.ResponseWriter, r *http.Request) {
				h.listVisitors(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/visitors", func(w http.ResponseWriter, r *http.Request) {
				h.createVisitor(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/visitors/{visitorId}", func(w http.ResponseWriter, r *http.Request) {
				h.getVisitor(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/visitors/{visitorId}/check-in", func(w http.ResponseWriter, r *http.Request) {
				h.checkInVisitor(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/visitors/{visitorId}/check-out", func(w http.ResponseWriter, r *http.Request) {
				h.checkOutVisitor(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/mess/menus", func(w http.ResponseWriter, r *http.Request) {
				h.listMessMenus(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/mess/menus", func(w http.ResponseWriter, r *http.Request) {
				h.createMessMenu(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/mess/menus/{menuId}", func(w http.ResponseWriter, r *http.Request) {
				h.getMessMenu(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/mess/meal-attendance", func(w http.ResponseWriter, r *http.Request) {
				h.listMealAttendance(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/mess/meal-attendance", func(w http.ResponseWriter, r *http.Request) {
				h.createMealAttendance(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/tickets", func(w http.ResponseWriter, r *http.Request) {
				h.listTickets(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/tickets", func(w http.ResponseWriter, r *http.Request) {
				h.createTicket(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/tickets/{ticketId}", func(w http.ResponseWriter, r *http.Request) {
				h.getTicket(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/tickets/{ticketId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateTicket(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/tickets/{ticketId}/triage", func(w http.ResponseWriter, r *http.Request) {
				h.triageTicket(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/tickets/{ticketId}/resolve", func(w http.ResponseWriter, r *http.Request) {
				h.resolveTicket(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/roll-calls", func(w http.ResponseWriter, r *http.Request) {
				h.listRollCalls(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/roll-calls", func(w http.ResponseWriter, r *http.Request) {
				h.createRollCall(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/roll-calls/{rollCallId}", func(w http.ResponseWriter, r *http.Request) {
				h.getRollCall(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/incidents", func(w http.ResponseWriter, r *http.Request) {
				h.listIncidents(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/incidents", func(w http.ResponseWriter, r *http.Request) {
				h.createIncident(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/incidents/{incidentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getIncident(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/incidents/{incidentId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateIncident(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/inventory", func(w http.ResponseWriter, r *http.Request) {
				h.listAssets(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/inventory", func(w http.ResponseWriter, r *http.Request) {
				h.createAsset(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/inventory/{assetId}", func(w http.ResponseWriter, r *http.Request) {
				h.getAsset(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/hostel/inventory/{assetId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateAsset(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/inventory/{assetId}/issue", func(w http.ResponseWriter, r *http.Request) {
				h.issueAsset(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/inventory/{assetId}/return", func(w http.ResponseWriter, r *http.Request) {
				h.returnAsset(w, r)
			})
			mux.HandleFunc("GET /api/v1/hostel/stock-checks", func(w http.ResponseWriter, r *http.Request) {
				h.listStockChecks(w, r)
			})
			mux.HandleFunc("POST /api/v1/hostel/stock-checks", func(w http.ResponseWriter, r *http.Request) {
				h.createStockCheck(w, r)
			})
		},
	}
}
