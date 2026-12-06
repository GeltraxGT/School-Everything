// End-to-end tests for the facilities domain (Phase 4, U7) against
// a real PostgreSQL database and the full HTTP surface. The shared
// campus test environment lives in library_campus_test.go.
package tests_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/facilities"
)

func (env *campusEnv) mustFacility(t *testing.T, c *client, name, facilityType string) facilities.Facility {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/facilities",
		map[string]any{"campus_id": env.campusA, "name": name, "facility_type": facilityType}, c, true)
	mustStatus(t, res, http.StatusCreated, "create facility")
	return decodeInto[facilities.Facility](t, res, "facility")
}

func (env *campusEnv) mustRoom(t *testing.T, c *client, facilityID, name string) facilities.FacilityRoom {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/facilities/rooms",
		map[string]any{"facility_id": facilityID, "name": name, "capacity": 30}, c, true)
	mustStatus(t, res, http.StatusCreated, "create room")
	return decodeInto[facilities.FacilityRoom](t, res, "room")
}

func (env *campusEnv) mustBooking(t *testing.T, c *client, facilityID string, roomID *string, starts, ends time.Time) facilities.FacilityBooking {
	t.Helper()
	body := map[string]any{"facility_id": facilityID, "purpose": "Class",
		"starts_at": starts.Format(time.RFC3339), "ends_at": ends.Format(time.RFC3339)}
	if roomID != nil {
		body["room_id"] = *roomID
	}
	res := env.do(t, http.MethodPost, "/api/v1/facilities/bookings", body, c, true)
	mustStatus(t, res, http.StatusCreated, "create booking")
	return decodeInto[facilities.FacilityBooking](t, res, "booking")
}

func TestFacilitiesRooms(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA

	facility := env.mustFacility(t, admin, "Science Lab Block", "lab")
	if facility.Status != "available" {
		t.Fatalf("facility = %+v, want available", facility)
	}
	room := env.mustRoom(t, admin, facility.ID, "Lab 1")
	if room.Status != "available" || room.Capacity == nil || *room.Capacity != 30 {
		t.Fatalf("room = %+v, want available with capacity 30", room)
	}

	// A facility on an unknown campus is 404; a room in an
	// unknown facility is 404.
	res := env.do(t, http.MethodPost, "/api/v1/facilities",
		map[string]any{"campus_id": testUUID(), "name": "Nope", "facility_type": "room"}, admin, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unknown campus = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/facilities/rooms",
		map[string]any{"facility_id": testUUID(), "name": "Nope", "capacity": 10}, admin, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unknown facility room = %d, want 404", res.Code)
	}

	// Update the facility and the room.
	updated := decodeInto[facilities.Facility](t,
		env.do(t, http.MethodPatch, "/api/v1/facilities/"+facility.ID,
			map[string]any{"status": "maintenance"}, admin, true), "facility")
	if updated.Status != "maintenance" {
		t.Fatalf("updated facility = %s, want maintenance", updated.Status)
	}
	updatedRoom := decodeInto[facilities.FacilityRoom](t,
		env.do(t, http.MethodPatch, "/api/v1/facilities/rooms/"+room.ID,
			map[string]any{"capacity": 40}, admin, true), "room")
	if updatedRoom.Capacity == nil || *updatedRoom.Capacity != 40 {
		t.Fatalf("updated room capacity = %v, want 40", updatedRoom.Capacity)
	}

	// Cross-tenant read is 404; unauthenticated is 401; a reader
	// without booking.manage is 403 on create.
	res = env.do(t, http.MethodGet, "/api/v1/facilities/"+facility.ID, nil, env.adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/facilities", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list = %d, want 401", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/facilities",
		map[string]any{"campus_id": env.campusA, "name": "Nope", "facility_type": "room"}, env.readerA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("reader create = %d, want 403", res.Code)
	}
}

func TestFacilityBookingsOverlap(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	facility := env.mustFacility(t, admin, "Auditorium", "auditorium")
	room1 := env.mustRoom(t, admin, facility.ID, "Hall A")
	room2 := env.mustRoom(t, admin, facility.ID, "Hall B")
	day := time.Date(2030, 6, 3, 10, 0, 0, 0, time.UTC)

	first := env.mustBooking(t, admin, facility.ID, &room1.ID, day, day.Add(2*time.Hour))
	if first.Status != "requested" || first.BookedByUserID == "" {
		t.Fatalf("booking = %+v, want requested with a booker", first)
	}
	if env.outboxCount(t, env.tenantA, "facilities.booking.created") != 1 {
		t.Fatalf("booking.created events = %d, want 1", env.outboxCount(t, env.tenantA, "facilities.booking.created"))
	}

	// An overlapping booking for the same room is the contract's 409.
	overlap := func(roomID *string, starts, ends time.Time) *httptest.ResponseRecorder {
		t.Helper()
		body := map[string]any{"facility_id": facility.ID, "purpose": "Clash",
			"starts_at": starts.Format(time.RFC3339), "ends_at": ends.Format(time.RFC3339)}
		if roomID != nil {
			body["room_id"] = *roomID
		}
		return env.do(t, http.MethodPost, "/api/v1/facilities/bookings", body, admin, true)
	}
	res := overlap(&room1.ID, day.Add(time.Hour), day.Add(3*time.Hour))
	if res.Code != http.StatusConflict || decodeError(t, res) != "facilities.booking_conflict" {
		t.Fatalf("same-room overlap = %d %s, want 409 facilities.booking_conflict", res.Code, res.Body.String())
	}
	// A facility-wide booking (no room) blocks every room.
	res = overlap(nil, day.Add(time.Hour), day.Add(3*time.Hour))
	if res.Code != http.StatusConflict {
		t.Fatalf("facility-wide overlap = %d, want 409", res.Code)
	}
	// A different room at the same time is fine, and so is the
	// same room after the first booking ends.
	env.mustBooking(t, admin, facility.ID, &room2.ID, day, day.Add(2*time.Hour))
	after := env.mustBooking(t, admin, facility.ID, &room1.ID, day.Add(2*time.Hour), day.Add(4*time.Hour))
	_ = after

	// A booking with ends before starts is 400.
	res = overlap(&room1.ID, day.Add(5*time.Hour), day.Add(4*time.Hour))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("inverted window = %d, want 400", res.Code)
	}

	// Approve, then cancel. Cancelling again is 409.
	approved := decodeInto[facilities.FacilityBooking](t,
		env.do(t, http.MethodPost, "/api/v1/facilities/bookings/"+first.ID+"/approve",
			map[string]any{}, admin, true), "booking")
	if approved.Status != "approved" {
		t.Fatalf("approved status = %s, want approved", approved.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/facilities/bookings/"+first.ID+"/approve",
		map[string]any{}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("second approve = %d, want 409", res.Code)
	}
	cancelled := decodeInto[facilities.FacilityBooking](t,
		env.do(t, http.MethodPost, "/api/v1/facilities/bookings/"+first.ID+"/cancel", nil, admin, true), "booking")
	if cancelled.Status != "cancelled" {
		t.Fatalf("cancelled status = %s, want cancelled", cancelled.Status)
	}
	if env.outboxCount(t, env.tenantA, "facilities.booking.cancelled") != 1 {
		t.Fatalf("booking.cancelled events = %d, want 1", env.outboxCount(t, env.tenantA, "facilities.booking.cancelled"))
	}
	res = env.do(t, http.MethodPost, "/api/v1/facilities/bookings/"+first.ID+"/cancel", nil, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("second cancel = %d, want 409", res.Code)
	}

	// A cancelled booking frees its window: the same room and
	// window books again. Updating a live booking into an
	// overlapping window is 409.
	env.mustBooking(t, admin, facility.ID, &room1.ID, day, day.Add(2*time.Hour))
	res = env.do(t, http.MethodPatch, "/api/v1/facilities/bookings/"+after.ID,
		map[string]any{"starts_at": day.Add(time.Hour).Format(time.RFC3339)}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("update into overlap = %d, want 409", res.Code)
	}
}

func TestFacilityInventoryAndStockChecks(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	facility := env.mustFacility(t, admin, "Sports Ground", "sports_ground")

	asset := decodeInto[facilities.FacilityAsset](t,
		env.do(t, http.MethodPost, "/api/v1/facilities/inventory",
			map[string]any{"facility_id": facility.ID, "name": "Football", "category": "sports", "quantity": 5}, admin, true), "asset")
	if asset.Status != "available" || asset.Condition != "good" || asset.Quantity != 5 {
		t.Fatalf("asset = %+v, want available good quantity 5", asset)
	}

	// Issue then return through PATCH, each audited.
	issued := decodeInto[facilities.FacilityAsset](t,
		env.do(t, http.MethodPatch, "/api/v1/facilities/inventory/"+asset.ID,
			map[string]any{"status": "issued"}, admin, true), "asset")
	if issued.Status != "issued" {
		t.Fatalf("issued status = %s, want issued", issued.Status)
	}
	returned := decodeInto[facilities.FacilityAsset](t,
		env.do(t, http.MethodPatch, "/api/v1/facilities/inventory/"+asset.ID,
			map[string]any{"status": "available"}, admin, true), "asset")
	if returned.Status != "available" {
		t.Fatalf("returned status = %s, want available", returned.Status)
	}

	// A stock check records with zero discrepancies and is audited.
	check := decodeInto[facilities.FacilityStockCheck](t,
		env.do(t, http.MethodPost, "/api/v1/facilities/stock-checks",
			map[string]any{"facility_id": facility.ID, "check_date": "2030-06-01", "notes": "All present"}, admin, true), "stock check")
	if check.DiscrepancyCount != 0 || check.CheckDate != "2030-06-01" {
		t.Fatalf("stock check = %+v, want zero discrepancies on 2030-06-01", check)
	}

	// The audit trail holds the asset create, issue, return, and
	// stock-check rows for this facility.
	audit := decodeInto[facilities.FacilityAuditEntryListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/facilities/audit-trail?facility_id="+facility.ID, nil, admin, false), "audit trail")
	if len(audit.Data) != 4 {
		t.Fatalf("audit entries = %d, want 4", len(audit.Data))
	}
	actions := map[string]bool{}
	for _, e := range audit.Data {
		actions[e.Action] = true
	}
	for _, want := range []string{"asset.created", "asset.issued", "asset.returned", "stock_check.created"} {
		if !actions[want] {
			t.Fatalf("audit trail misses action %s (has %v)", want, actions)
		}
	}

	// Inventory reads need inventory.manage per the contract, so
	// the read-only user is 403 even on GET.
	res := env.do(t, http.MethodGet, "/api/v1/facilities/inventory", nil, env.readerA, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("reader list inventory = %d, want 403", res.Code)
	}
}

func TestFacilityMaintenance(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	facility := env.mustFacility(t, admin, "Chemistry Lab", "lab")
	room := env.mustRoom(t, admin, facility.ID, "Lab 2")

	req := decodeInto[facilities.FacilityMaintenanceRequest](t,
		env.do(t, http.MethodPost, "/api/v1/facilities/maintenance",
			map[string]any{"facility_id": facility.ID, "room_id": room.ID, "title": "Leaking tap",
				"description": "Tap leaks in Lab 2", "priority": "high"}, admin, true), "maintenance request")
	if req.Status != "open" || req.Priority != "high" {
		t.Fatalf("maintenance = %+v, want open high", req)
	}
	if env.outboxCount(t, env.tenantA, "facilities.maintenance.requested") != 1 {
		t.Fatalf("requested events = %d, want 1", env.outboxCount(t, env.tenantA, "facilities.maintenance.requested"))
	}

	// Triage through PATCH, then resolve. Resolving again is 409.
	triaged := decodeInto[facilities.FacilityMaintenanceRequest](t,
		env.do(t, http.MethodPatch, "/api/v1/facilities/maintenance/"+req.ID,
			map[string]any{"status": "triaged"}, admin, true), "maintenance request")
	if triaged.Status != "triaged" {
		t.Fatalf("triaged status = %s, want triaged", triaged.Status)
	}
	resolved := decodeInto[facilities.FacilityMaintenanceRequest](t,
		env.do(t, http.MethodPost, "/api/v1/facilities/maintenance/"+req.ID+"/resolve", nil, admin, true), "maintenance request")
	if resolved.Status != "resolved" {
		t.Fatalf("resolved status = %s, want resolved", resolved.Status)
	}
	if env.outboxCount(t, env.tenantA, "facilities.maintenance.resolved") != 1 {
		t.Fatalf("resolved events = %d, want 1", env.outboxCount(t, env.tenantA, "facilities.maintenance.resolved"))
	}
	res := env.do(t, http.MethodPost, "/api/v1/facilities/maintenance/"+req.ID+"/resolve", nil, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("second resolve = %d, want 409", res.Code)
	}

	// A PATCH that moves a request to resolved emits the event too.
	second := decodeInto[facilities.FacilityMaintenanceRequest](t,
		env.do(t, http.MethodPost, "/api/v1/facilities/maintenance",
			map[string]any{"facility_id": facility.ID, "title": "Broken stool",
				"description": "Stool leg broken", "priority": "low"}, admin, true), "maintenance request")
	patched := decodeInto[facilities.FacilityMaintenanceRequest](t,
		env.do(t, http.MethodPatch, "/api/v1/facilities/maintenance/"+second.ID,
			map[string]any{"status": "resolved"}, admin, true), "maintenance request")
	if patched.Status != "resolved" {
		t.Fatalf("patched status = %s, want resolved", patched.Status)
	}
	if env.outboxCount(t, env.tenantA, "facilities.maintenance.resolved") != 2 {
		t.Fatalf("resolved events = %d, want 2", env.outboxCount(t, env.tenantA, "facilities.maintenance.resolved"))
	}

	// A room from another facility is 400.
	otherFacility := env.mustFacility(t, admin, "Physics Lab", "lab")
	res = env.do(t, http.MethodPost, "/api/v1/facilities/maintenance",
		map[string]any{"facility_id": otherFacility.ID, "room_id": room.ID, "title": "Wrong room",
			"description": "Room belongs elsewhere", "priority": "low"}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("room from another facility = %d, want 400", res.Code)
	}
}

func TestFacilityAuditTrailFilters(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	facility := env.mustFacility(t, admin, "Library Hall", "library_hall")
	day := time.Date(2030, 7, 1, 9, 0, 0, 0, time.UTC)
	booking := env.mustBooking(t, admin, facility.ID, nil, day, day.Add(time.Hour))
	other := env.mustFacility(t, admin, "Gym", "sports_ground")
	otherBooking := env.mustBooking(t, admin, other.ID, nil, day, day.Add(time.Hour))
	_ = otherBooking

	// Booking create audited; filter by booking narrows to it.
	all := decodeInto[facilities.FacilityAuditEntryListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/facilities/audit-trail", nil, admin, false), "audit trail")
	if len(all.Data) != 2 {
		t.Fatalf("audit entries = %d, want 2", len(all.Data))
	}
	one := decodeInto[facilities.FacilityAuditEntryListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/facilities/audit-trail?booking_id="+booking.ID, nil, admin, false), "audit trail")
	if len(one.Data) != 1 || one.Data[0].BookingID == nil || *one.Data[0].BookingID != booking.ID {
		t.Fatalf("audit by booking = %d entries, want the 1 for this booking", len(one.Data))
	}
	byFacility := decodeInto[facilities.FacilityAuditEntryListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/facilities/audit-trail?facility_id="+other.ID, nil, admin, false), "audit trail")
	if len(byFacility.Data) != 1 {
		t.Fatalf("audit by facility = %d entries, want 1", len(byFacility.Data))
	}

	// The audit trail needs audit.read: the read-only user has it.
	res := env.do(t, http.MethodGet, "/api/v1/facilities/audit-trail", nil, env.readerA, false)
	if res.Code != http.StatusOK {
		t.Fatalf("reader audit trail = %d, want 200", res.Code)
	}
	// Cross-tenant audit is empty, never a leak.
	res = env.do(t, http.MethodGet, "/api/v1/facilities/audit-trail", nil, env.adminB, false)
	if res.Code != http.StatusOK {
		t.Fatalf("cross-tenant audit = %d, want 200", res.Code)
	}
	empty := decodeInto[facilities.FacilityAuditEntryListResponse](t, res, "audit trail")
	if len(empty.Data) != 0 {
		t.Fatalf("cross-tenant audit = %d entries, want 0", len(empty.Data))
	}
}
