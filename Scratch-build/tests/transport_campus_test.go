// End-to-end tests for the transport domain (Phase 4, U7) against
// a real PostgreSQL database and the full HTTP surface. The shared
// campus test environment lives in library_campus_test.go.
package tests_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/transport"
)

func (env *campusEnv) mustRoute(t *testing.T, c *client, code string) transport.Route {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/transport/routes",
		map[string]any{"name": "Route " + code, "code": code, "start_point": "Gate", "end_point": "Town"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create route")
	return decodeInto[transport.Route](t, res, "route")
}

func (env *campusEnv) mustStop(t *testing.T, c *client, routeID, name string, sequence int) transport.Stop {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/transport/routes/"+routeID+"/stops",
		map[string]any{"route_id": routeID, "name": name, "sequence": sequence}, c, true)
	mustStatus(t, res, http.StatusCreated, "create stop")
	return decodeInto[transport.Stop](t, res, "stop")
}

func (env *campusEnv) mustVehicle(t *testing.T, c *client, reg string) transport.Vehicle {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/transport/vehicles",
		map[string]any{"registration_number": reg, "vehicle_type": "bus", "capacity": 40}, c, true)
	mustStatus(t, res, http.StatusCreated, "create vehicle")
	return decodeInto[transport.Vehicle](t, res, "vehicle")
}

func (env *campusEnv) mustAssignment(t *testing.T, c *client, studentID, routeID, stopID, yearID string) transport.Assignment {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/transport/assignments",
		map[string]any{"student_id": studentID, "route_id": routeID, "stop_id": stopID, "academic_year_id": yearID}, c, true)
	mustStatus(t, res, http.StatusCreated, "create assignment")
	return decodeInto[transport.Assignment](t, res, "assignment")
}

func TestTransportRoutesAndStops(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA

	route := env.mustRoute(t, admin, "R-01")
	if route.Status != "active" {
		t.Fatalf("route = %+v, want active", route)
	}
	if env.outboxCount(t, env.tenantA, "transport.route.changed") != 1 {
		t.Fatalf("route.changed events = %d, want 1", env.outboxCount(t, env.tenantA, "transport.route.changed"))
	}

	// Duplicate route code is 409.
	res := env.do(t, http.MethodPost, "/api/v1/transport/routes",
		map[string]any{"name": "Dup", "code": "R-01", "start_point": "A", "end_point": "B"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "transport.route_exists" {
		t.Fatalf("duplicate route = %d %s, want 409 transport.route_exists", res.Code, res.Body.String())
	}

	first := env.mustStop(t, admin, route.ID, "Stop One", 1)
	second := env.mustStop(t, admin, route.ID, "Stop Two", 2)
	if env.outboxCount(t, env.tenantA, "transport.route.changed") != 3 {
		t.Fatalf("route.changed events after stops = %d, want 3", env.outboxCount(t, env.tenantA, "transport.route.changed"))
	}

	// Stops list in sequence order; duplicate sequence is 409.
	stops := decodeInto[transport.StopListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/transport/routes/"+route.ID+"/stops", nil, admin, false), "stop list")
	if len(stops.Data) != 2 || stops.Data[0].ID != first.ID || stops.Data[1].ID != second.ID {
		t.Fatalf("stops = %+v, want two in sequence order", stops.Data)
	}
	res = env.do(t, http.MethodPost, "/api/v1/transport/routes/"+route.ID+"/stops",
		map[string]any{"route_id": route.ID, "name": "Dup Stop", "sequence": 1}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("duplicate sequence = %d, want 409", res.Code)
	}

	// Update the route and a stop.
	updated := decodeInto[transport.Route](t,
		env.do(t, http.MethodPatch, "/api/v1/transport/routes/"+route.ID,
			map[string]any{"name": "Route R-01 Renamed"}, admin, true), "route")
	if updated.Name != "Route R-01 Renamed" {
		t.Fatalf("updated name = %s, want renamed", updated.Name)
	}
	updatedStop := decodeInto[transport.Stop](t,
		env.do(t, http.MethodPatch, "/api/v1/transport/stops/"+first.ID,
			map[string]any{"pickup_time": "07:30"}, admin, true), "stop")
	if updatedStop.PickupTime == nil || *updatedStop.PickupTime != "07:30" {
		t.Fatalf("updated pickup_time = %v, want 07:30", updatedStop.PickupTime)
	}

	// Cross-tenant read is 404; unauthenticated is 401; a reader
	// without manage permission is 403 on create.
	res = env.do(t, http.MethodGet, "/api/v1/transport/routes/"+route.ID, nil, env.adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/transport/routes", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list = %d, want 401", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/transport/routes",
		map[string]any{"name": "Nope", "code": "R-99", "start_point": "A", "end_point": "B"}, env.readerA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("reader create = %d, want 403", res.Code)
	}
}

func TestTransportVehiclesDocumentsReminders(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA

	vehicle := env.mustVehicle(t, admin, "KA-01-1234")
	if vehicle.Status != "active" || vehicle.Capacity != 40 {
		t.Fatalf("vehicle = %+v, want active with capacity 40", vehicle)
	}

	// Duplicate registration is 409.
	res := env.do(t, http.MethodPost, "/api/v1/transport/vehicles",
		map[string]any{"registration_number": "KA-01-1234", "vehicle_type": "van", "capacity": 12}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("duplicate vehicle = %d, want 409", res.Code)
	}

	// A document expiring in 10 days emits the expiring event and
	// shows in reminders; one expiring in a year does neither.
	soon := time.Now().UTC().AddDate(0, 0, 10).Format("2006-01-02")
	far := time.Now().UTC().AddDate(1, 0, 0).Format("2006-01-02")
	mustDocument := func(docType, number, expires string) transport.VehicleDocument {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/transport/vehicles/"+vehicle.ID+"/documents",
			map[string]any{"vehicle_id": vehicle.ID, "document_type": docType, "document_number": number, "expires_at": expires}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create document")
		return decodeInto[transport.VehicleDocument](t, res, "document")
	}
	soonDoc := mustDocument("insurance", "INS-1", soon)
	if soonDoc.Status != "valid" || soonDoc.ExpiresAt != soon {
		t.Fatalf("soon document = %+v, want valid expiring %s", soonDoc, soon)
	}
	mustDocument("permit", "PER-1", far)
	if env.outboxCount(t, env.tenantA, "transport.vehicle.document.expiring") != 1 {
		t.Fatalf("expiring events = %d, want 1", env.outboxCount(t, env.tenantA, "transport.vehicle.document.expiring"))
	}
	reminders := decodeInto[transport.VehicleDocumentListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/transport/maintenance-reminders", nil, admin, false), "reminders")
	if len(reminders.Data) != 1 || reminders.Data[0].ID != soonDoc.ID {
		t.Fatalf("reminders = %d items, want only the soon document", len(reminders.Data))
	}
	reminders = decodeInto[transport.VehicleDocumentListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/transport/maintenance-reminders?expiring_within_days=400", nil, admin, false), "reminders")
	if len(reminders.Data) != 2 {
		t.Fatalf("reminders within 400 days = %d, want 2", len(reminders.Data))
	}

	// A document whose expiry precedes its issue date is 400.
	res = env.do(t, http.MethodPost, "/api/v1/transport/vehicles/"+vehicle.ID+"/documents",
		map[string]any{"vehicle_id": vehicle.ID, "document_type": "fitness", "document_number": "FIT-1",
			"issued_at": "2030-01-01", "expires_at": "2029-01-01"}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("inverted document dates = %d, want 400", res.Code)
	}
}

func TestTransportDriversAttendants(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	driverUser := env.users["campus-driver-a@example.test"]

	driver := decodeInto[transport.Driver](t,
		env.do(t, http.MethodPost, "/api/v1/transport/drivers",
			map[string]any{"user_id": driverUser, "licence_number": "LIC-1", "licence_expires_at": "2030-01-01"}, admin, true), "driver")
	if driver.Status != "active" || driver.LicenceExpiresAt != "2030-01-01" {
		t.Fatalf("driver = %+v, want active with 2030 licence", driver)
	}

	// A second driver for the same user is 409; an unknown user is 400.
	res := env.do(t, http.MethodPost, "/api/v1/transport/drivers",
		map[string]any{"user_id": driverUser, "licence_number": "LIC-2", "licence_expires_at": "2030-01-01"}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("duplicate driver = %d, want 409", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/transport/drivers",
		map[string]any{"user_id": testUUID(), "licence_number": "LIC-3", "licence_expires_at": "2030-01-01"}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("unknown driver user = %d, want 400", res.Code)
	}

	// Driver reads need driver.manage per the contract, so the
	// read-only user is 403 even on GET.
	res = env.do(t, http.MethodGet, "/api/v1/transport/drivers", nil, env.readerA, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("reader list drivers = %d, want 403", res.Code)
	}

	attendant := decodeInto[transport.Attendant](t,
		env.do(t, http.MethodPost, "/api/v1/transport/attendants",
			map[string]any{"user_id": env.users["campus-reader-a@example.test"], "phone": "9999999999"}, admin, true), "attendant")
	if attendant.Status != "active" {
		t.Fatalf("attendant = %+v, want active", attendant)
	}
	updated := decodeInto[transport.Attendant](t,
		env.do(t, http.MethodPatch, "/api/v1/transport/attendants/"+attendant.ID,
			map[string]any{"status": "inactive"}, admin, true), "attendant")
	if updated.Status != "inactive" {
		t.Fatalf("updated attendant = %s, want inactive", updated.Status)
	}
}

func TestTransportAssignmentsAndTrips(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	route := env.mustRoute(t, admin, "R-02")
	stop1 := env.mustStop(t, admin, route.ID, "Stop A", 1)
	stop2 := env.mustStop(t, admin, route.ID, "Stop B", 2)
	otherRoute := env.mustRoute(t, admin, "R-03")
	otherStop := env.mustStop(t, admin, otherRoute.ID, "Stop X", 1)

	assignment := env.mustAssignment(t, admin, env.studentA, route.ID, stop1.ID, env.yearA)
	if assignment.Status != "active" || assignment.PickupStatus != "pending" || assignment.DropStatus != "pending" {
		t.Fatalf("assignment = %+v, want active with pending legs", assignment)
	}
	if env.outboxCount(t, env.tenantA, "transport.student.mapped") != 1 {
		t.Fatalf("mapped events = %d, want 1", env.outboxCount(t, env.tenantA, "transport.student.mapped"))
	}

	// A stop from another route is the service-rule 409.
	res := env.do(t, http.MethodPost, "/api/v1/transport/assignments",
		map[string]any{"student_id": env.studentA, "route_id": route.ID, "stop_id": otherStop.ID, "academic_year_id": env.yearA}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "transport.stop_not_on_route" {
		t.Fatalf("stop not on route = %d %s, want 409 transport.stop_not_on_route", res.Code, res.Body.String())
	}

	// A second active assignment for the same student and year is 409.
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments",
		map[string]any{"student_id": env.studentA, "route_id": route.ID, "stop_id": stop2.ID, "academic_year_id": env.yearA}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "transport.assignment_exists" {
		t.Fatalf("duplicate assignment = %d %s, want 409 transport.assignment_exists", res.Code, res.Body.String())
	}

	// Pickup then drop record the legs and emit trip events.
	picked := decodeInto[transport.Assignment](t,
		env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/pickup",
			map[string]any{"status": "picked_up"}, admin, true), "assignment")
	if picked.PickupStatus != "picked_up" {
		t.Fatalf("pickup status = %s, want picked_up", picked.PickupStatus)
	}
	dropped := decodeInto[transport.Assignment](t,
		env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/drop",
			map[string]any{"status": "dropped"}, admin, true), "assignment")
	if dropped.DropStatus != "dropped" {
		t.Fatalf("drop status = %s, want dropped", dropped.DropStatus)
	}
	if env.outboxCount(t, env.tenantA, "transport.trip.status.changed") != 2 {
		t.Fatalf("trip events = %d, want 2", env.outboxCount(t, env.tenantA, "transport.trip.status.changed"))
	}

	// Setting a vehicle emits route.assigned.
	vehicle := env.mustVehicle(t, admin, "KA-02-2222")
	withVehicle := decodeInto[transport.Assignment](t,
		env.do(t, http.MethodPatch, "/api/v1/transport/assignments/"+assignment.ID,
			map[string]any{"vehicle_id": vehicle.ID}, admin, true), "assignment")
	if withVehicle.VehicleID == nil || *withVehicle.VehicleID != vehicle.ID {
		t.Fatalf("assignment vehicle = %v, want %s", withVehicle.VehicleID, vehicle.ID)
	}
	if env.outboxCount(t, env.tenantA, "transport.route.assigned") != 1 {
		t.Fatalf("route.assigned events = %d, want 1", env.outboxCount(t, env.tenantA, "transport.route.assigned"))
	}

	// An invalid pickup status is 400; a trip on a cancelled
	// assignment is 409.
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/pickup",
		map[string]any{"status": "dropped"}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bad pickup status = %d, want 400", res.Code)
	}
	cancelled := decodeInto[transport.Assignment](t,
		env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/cancel", nil, admin, true), "assignment")
	if cancelled.Status != "cancelled" {
		t.Fatalf("cancelled status = %s, want cancelled", cancelled.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/pickup",
		map[string]any{"status": "picked_up"}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("pickup after cancel = %d, want 409", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/cancel", nil, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("second cancel = %d, want 409", res.Code)
	}
}

func TestTransportTenantIsolation(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	route := env.mustRoute(t, admin, "R-04")
	stop := env.mustStop(t, admin, route.ID, "Stop A", 1)
	vehicle := env.mustVehicle(t, admin, "KA-04-4444")
	assignment := env.mustAssignment(t, admin, env.studentA, route.ID, stop.ID, env.yearA)

	for _, path := range []string{
		"/api/v1/transport/routes/" + route.ID,
		"/api/v1/transport/stops/" + stop.ID,
		"/api/v1/transport/vehicles/" + vehicle.ID,
		"/api/v1/transport/assignments/" + assignment.ID,
	} {
		res := env.do(t, http.MethodGet, path, nil, env.adminB, false)
		if res.Code != http.StatusNotFound {
			t.Fatalf("cross-tenant GET %s = %d, want 404", path, res.Code)
		}
	}
	// Cross-tenant assignment creation is 404 on the student.
	res := env.do(t, http.MethodPost, "/api/v1/transport/assignments",
		map[string]any{"student_id": env.studentA, "route_id": route.ID, "stop_id": stop.ID, "academic_year_id": env.yearA}, env.adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant assignment = %d, want 404: %s", res.Code, res.Body.String())
	}
}
