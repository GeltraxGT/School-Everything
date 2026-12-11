// Contract tests for Phase 4 (hostel and campus operations).
// These tests validate the contracts themselves, not an implementation:
// openapi.json must be version 0.5.0-phase5, every Phase 4 path must exist
// with the specified methods and be fully specified (permission, session
// tenant, error responses, success schema, no tenant_id in request
// bodies), the four Phase 4 stubs must be implemented, the two
// remaining stubs must stay planned, and every new Phase 4 event schema
// must parse and declare the full envelope with a matching event_type.
// Stdlib only. No database is needed.
package tests_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func phase4ContractDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to locate this test file")
	}
	return filepath.Join(filepath.Dir(file), "..", "api")
}

func phase4ReadJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s as JSON: %v", path, err)
	}
	return doc
}

func phase4LoadOpenAPI(t *testing.T) map[string]any {
	t.Helper()
	return phase4ReadJSON(t, filepath.Join(phase4ContractDir(t), "openapi", "openapi.json"))
}

func phase4Paths(t *testing.T) map[string]any {
	t.Helper()
	doc := phase4LoadOpenAPI(t)
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		t.Fatal("openapi.paths is missing")
	}
	return paths
}

func phase4Op(t *testing.T, paths map[string]any, method, path string) map[string]any {
	t.Helper()
	item, ok := paths[path].(map[string]any)
	if !ok {
		t.Fatalf("path %s is missing", path)
	}
	op, ok := item[method].(map[string]any)
	if !ok {
		t.Fatalf("operation %s %s is missing", method, path)
	}
	return op
}

func TestPhase4OpenAPIVersionIsPhase4(t *testing.T) {
	doc := phase4LoadOpenAPI(t)
	info, ok := doc["info"].(map[string]any)
	if !ok {
		t.Fatal("openapi.info is missing")
	}
	if got := info["version"]; got != "0.5.0-phase5" {
		t.Errorf("openapi.info.version = %v, want 0.5.0-phase5", got)
	}
}

func TestPhase4Counts(t *testing.T) {
	doc := phase4LoadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	ops := 0
	phase4 := 0
	for _, rawItem := range paths {
		item := rawItem.(map[string]any)
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			ops++
			op := rawOp.(map[string]any)
			if op["x-phase"] == float64(4) && op["x-planned"] != true {
				phase4++
			}
		}
	}
	if len(paths) != 275 {
		t.Errorf("paths = %d, want 275", len(paths))
	}
	if ops != 401 {
		t.Errorf("operations = %d, want 401", ops)
	}
	if phase4 != 159 {
		t.Errorf("Phase 4 operations = %d, want 159", phase4)
	}
	if len(schemas) != 383 {
		t.Errorf("schemas = %d, want 383", len(schemas))
	}
	t.Logf("paths 275, operations 401, Phase 4 operations 159, schemas 383")
}

func TestRequiredPhase4PathsExist(t *testing.T) {
	paths := phase4Paths(t)
	// Phase 4 operation inventory, generated from the contract.
	required := map[string][]string{
		"/api/v1/facilities":                                     {"get", "post"},
		"/api/v1/facilities/audit-trail":                         {"get"},
		"/api/v1/facilities/bookings":                            {"get", "post"},
		"/api/v1/facilities/bookings/{bookingId}":                {"get", "patch"},
		"/api/v1/facilities/bookings/{bookingId}/approve":        {"post"},
		"/api/v1/facilities/bookings/{bookingId}/cancel":         {"post"},
		"/api/v1/facilities/inventory":                           {"get", "post"},
		"/api/v1/facilities/inventory/{assetId}":                 {"get", "patch"},
		"/api/v1/facilities/maintenance":                         {"get", "post"},
		"/api/v1/facilities/maintenance/{maintenanceId}":         {"get", "patch"},
		"/api/v1/facilities/maintenance/{maintenanceId}/resolve": {"post"},
		"/api/v1/facilities/rooms":                               {"get", "post"},
		"/api/v1/facilities/rooms/{roomId}":                      {"get", "patch"},
		"/api/v1/facilities/stock-checks":                        {"get", "post"},
		"/api/v1/facilities/{facilityId}":                        {"get", "patch"},
		"/api/v1/hostel/allocations":                             {"get", "post"},
		"/api/v1/hostel/allocations/{allocationId}":              {"get"},
		"/api/v1/hostel/allocations/{allocationId}/check-in":     {"post"},
		"/api/v1/hostel/allocations/{allocationId}/check-out":    {"post"},
		"/api/v1/hostel/allocations/{allocationId}/transfer":     {"post"},
		"/api/v1/hostel/allocations/{allocationId}/vacate":       {"post"},
		"/api/v1/hostel/applications":                            {"get", "post"},
		"/api/v1/hostel/applications/{applicationId}":            {"get"},
		"/api/v1/hostel/applications/{applicationId}/approve":    {"post"},
		"/api/v1/hostel/applications/{applicationId}/reject":     {"post"},
		"/api/v1/hostel/applications/{applicationId}/withdraw":   {"post"},
		"/api/v1/hostel/beds/{bedId}":                            {"get", "patch"},
		"/api/v1/hostel/blocks/{blockId}":                        {"get", "patch"},
		"/api/v1/hostel/blocks/{blockId}/floors":                 {"get", "post"},
		"/api/v1/hostel/buildings":                               {"get", "post"},
		"/api/v1/hostel/buildings/{buildingId}":                  {"get", "patch"},
		"/api/v1/hostel/buildings/{buildingId}/blocks":           {"get", "post"},
		"/api/v1/hostel/duty-rosters":                            {"get", "post"},
		"/api/v1/hostel/duty-rosters/{rosterId}":                 {"get"},
		"/api/v1/hostel/floors/{floorId}":                        {"get", "patch"},
		"/api/v1/hostel/floors/{floorId}/rooms":                  {"get", "post"},
		"/api/v1/hostel/incidents":                               {"get", "post"},
		"/api/v1/hostel/incidents/{incidentId}":                  {"get", "patch"},
		"/api/v1/hostel/inventory":                               {"get", "post"},
		"/api/v1/hostel/inventory/{assetId}":                     {"get", "patch"},
		"/api/v1/hostel/inventory/{assetId}/issue":               {"post"},
		"/api/v1/hostel/inventory/{assetId}/return":              {"post"},
		"/api/v1/hostel/mess/meal-attendance":                    {"get", "post"},
		"/api/v1/hostel/mess/menus":                              {"get", "post"},
		"/api/v1/hostel/mess/menus/{menuId}":                     {"get"},
		"/api/v1/hostel/out-passes":                              {"get", "post"},
		"/api/v1/hostel/out-passes/{outPassId}":                  {"get"},
		"/api/v1/hostel/out-passes/{outPassId}/approve":          {"post"},
		"/api/v1/hostel/out-passes/{outPassId}/reject":           {"post"},
		"/api/v1/hostel/out-passes/{outPassId}/return":           {"post"},
		"/api/v1/hostel/roll-calls":                              {"get", "post"},
		"/api/v1/hostel/roll-calls/{rollCallId}":                 {"get"},
		"/api/v1/hostel/rooms/{roomId}":                          {"get", "patch"},
		"/api/v1/hostel/rooms/{roomId}/beds":                     {"get", "post"},
		"/api/v1/hostel/stock-checks":                            {"get", "post"},
		"/api/v1/hostel/tickets":                                 {"get", "post"},
		"/api/v1/hostel/tickets/{ticketId}":                      {"get", "patch"},
		"/api/v1/hostel/tickets/{ticketId}/resolve":              {"post"},
		"/api/v1/hostel/tickets/{ticketId}/triage":               {"post"},
		"/api/v1/hostel/visitors":                                {"get", "post"},
		"/api/v1/hostel/visitors/{visitorId}":                    {"get"},
		"/api/v1/hostel/visitors/{visitorId}/check-in":           {"post"},
		"/api/v1/hostel/visitors/{visitorId}/check-out":          {"post"},
		"/api/v1/hostel/waitlist":                                {"get", "post"},
		"/api/v1/hostel/waitlist/{waitlistId}":                   {"get"},
		"/api/v1/hostel/waitlist/{waitlistId}/cancel":            {"post"},
		"/api/v1/hostel/wardens":                                 {"get", "post"},
		"/api/v1/hostel/wardens/{wardenId}":                      {"get", "patch"},
		"/api/v1/library/catalogue":                              {"get", "post"},
		"/api/v1/library/catalogue/{itemId}":                     {"get", "patch"},
		"/api/v1/library/copies":                                 {"get", "post"},
		"/api/v1/library/copies/{copyId}":                        {"get", "patch"},
		"/api/v1/library/fines":                                  {"get"},
		"/api/v1/library/fines/{fineId}":                         {"get"},
		"/api/v1/library/loans":                                  {"get", "post"},
		"/api/v1/library/loans/{loanId}":                         {"get"},
		"/api/v1/library/loans/{loanId}/renew":                   {"post"},
		"/api/v1/library/loans/{loanId}/return":                  {"post"},
		"/api/v1/library/overdue":                                {"get"},
		"/api/v1/library/reservations":                           {"get", "post"},
		"/api/v1/library/reservations/{reservationId}":           {"get"},
		"/api/v1/library/reservations/{reservationId}/cancel":    {"post"},
		"/api/v1/library/reservations/{reservationId}/fulfil":    {"post"},
		"/api/v1/transport/assignments":                          {"get", "post"},
		"/api/v1/transport/assignments/{assignmentId}":           {"get", "patch"},
		"/api/v1/transport/assignments/{assignmentId}/cancel":    {"post"},
		"/api/v1/transport/assignments/{assignmentId}/drop":      {"post"},
		"/api/v1/transport/assignments/{assignmentId}/pickup":    {"post"},
		"/api/v1/transport/attendants":                           {"get", "post"},
		"/api/v1/transport/attendants/{attendantId}":             {"get", "patch"},
		"/api/v1/transport/documents/{documentId}":               {"get"},
		"/api/v1/transport/drivers":                              {"get", "post"},
		"/api/v1/transport/drivers/{driverId}":                   {"get", "patch"},
		"/api/v1/transport/maintenance-reminders":                {"get"},
		"/api/v1/transport/routes":                               {"get", "post"},
		"/api/v1/transport/routes/{routeId}":                     {"get", "patch"},
		"/api/v1/transport/routes/{routeId}/stops":               {"get", "post"},
		"/api/v1/transport/stops/{stopId}":                       {"get", "patch"},
		"/api/v1/transport/vehicles":                             {"get", "post"},
		"/api/v1/transport/vehicles/{vehicleId}":                 {"get", "patch"},
		"/api/v1/transport/vehicles/{vehicleId}/documents":       {"get", "post"},
	}
	for path, methods := range required {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("required Phase 4 path %s is missing", path)
			continue
		}
		for _, method := range methods {
			if _, ok := item[method].(map[string]any); !ok {
				t.Errorf("required Phase 4 operation %s %s is missing", method, path)
			}
		}
	}
	if len(required) != 101 {
		t.Errorf("Phase 4 paths in the inventory = %d, want 101", len(required))
	}
	t.Logf("Phase 4 paths in the inventory: %d", len(required))
}

func TestPhase4OperationsAreFullySpecified(t *testing.T) {
	doc := phase4LoadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	phase4 := 0
	for path, rawItem := range paths {
		item, ok := rawItem.(map[string]any)
		if !ok {
			t.Fatalf("path %s is not an object", path)
		}
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			op, ok := rawOp.(map[string]any)
			if !ok {
				t.Fatalf("operation %s %s is not an object", method, path)
			}
			if op["x-phase"] != float64(4) {
				continue
			}
			if op["x-planned"] == true {
				continue
			}
			phase4++
			if op["x-required-permission"] == nil || op["x-required-permission"] == "" {
				t.Errorf("Phase 4 operation %s %s has no x-required-permission", method, path)
			}
			desc, _ := op["description"].(string)
			if !strings.Contains(desc, "session tenant") {
				t.Errorf("Phase 4 operation %s %s must document that the tenant is the session tenant", method, path)
			}
			responses, ok := op["responses"].(map[string]any)
			if !ok || len(responses) == 0 {
				t.Fatalf("Phase 4 operation %s %s has no responses", method, path)
			}
			if _, has501 := responses["501"]; has501 {
				t.Errorf("Phase 4 operation %s %s must not return 501", method, path)
			}
			if _, ok := responses["401"]; !ok {
				t.Errorf("Phase 4 operation %s %s has no 401 response", method, path)
			}
			if _, ok := responses["403"]; !ok {
				t.Errorf("Phase 4 operation %s %s has no 403 response", method, path)
			}
			if strings.Contains(path, "{") {
				if _, ok := responses["404"]; !ok {
					t.Errorf("Phase 4 operation %s %s names a path parameter but has no 404 response", method, path)
				}
			}
			success := false
			for code, rawResp := range responses {
				if !strings.HasPrefix(code, "2") {
					continue
				}
				resp, ok := rawResp.(map[string]any)
				if !ok {
					continue
				}
				content, ok := resp["content"].(map[string]any)
				if !ok {
					continue
				}
				for _, rawMedia := range content {
					media, ok := rawMedia.(map[string]any)
					if !ok || media["schema"] == nil {
						continue
					}
					success = true
				}
			}
			if !success {
				t.Errorf("Phase 4 operation %s %s has no 2xx response with a schema", method, path)
			}
			body, ok := op["requestBody"].(map[string]any)
			if !ok {
				continue
			}
			content, ok := body["content"].(map[string]any)
			if !ok {
				continue
			}
			media, ok := content["application/json"].(map[string]any)
			if !ok {
				continue
			}
			schema, ok := media["schema"].(map[string]any)
			if !ok {
				continue
			}
			ref, _ := schema["$ref"].(string)
			name := strings.TrimPrefix(ref, "#/components/schemas/")
			target, ok := schemas[name].(map[string]any)
			if !ok {
				t.Fatalf("request body of %s %s references undefined schema %q", method, path, ref)
			}
			props, _ := target["properties"].(map[string]any)
			if _, hasTenant := props["tenant_id"]; hasTenant {
				t.Errorf("request body schema %s for %s %s must not accept tenant_id; the tenant comes from the session", name, method, path)
			}
		}
	}
	if phase4 != 159 {
		t.Fatalf("Phase 4 operations found = %d, want 159", phase4)
	}
	t.Logf("Phase 4 operations fully specified: %d", phase4)
}

func TestPhase4StubsImplemented(t *testing.T) {
	paths := phase4Paths(t)
	// The four Phase 1 stubs Phase 4 implements. Each keeps its path
	// and method; only the 501 stub is replaced by the real operation.
	implemented := []string{
		"/api/v1/facilities",
		"/api/v1/hostel/buildings",
		"/api/v1/library/catalogue",
		"/api/v1/transport/routes",
	}
	for _, path := range implemented {
		op := phase4Op(t, paths, "get", path)
		if op["x-planned"] == true {
			t.Errorf("Phase 4 stub path %s is still marked planned", path)
		}
		if _, has501 := op["responses"].(map[string]any)["501"]; has501 {
			t.Errorf("Phase 4 stub path %s still returns 501", path)
		}
	}
}

func TestPhase4PlusStubsStillPlanned(t *testing.T) {
	paths := phase4Paths(t)
	// The two stubs Phase 5 does not touch. Each stays planned,
	// stays listed, and keeps returning 501. HR stays a stub in
	// this phase per the brief and DOMAIN_MAP 3.17; the finance,
	// analytics, and audit stubs Phase 5 implements are covered
	// by TestPhase5StubsResolved instead.
	remaining := []string{
		"/api/v1/hr/staff",
		"/api/v1/support/tickets",
	}
	for _, path := range remaining {
		op := phase4Op(t, paths, "get", path)
		if op["x-planned"] != true {
			t.Errorf("Phase 4+ stub %s is no longer marked planned", path)
		}
		if _, has501 := op["responses"].(map[string]any)["501"]; !has501 {
			t.Errorf("Phase 4+ stub %s has no 501 response", path)
		}
	}
}

func TestPhase4ConflictsDocumented(t *testing.T) {
	paths := phase4Paths(t)
	// Each 409 the contract promises, with its stable error code.
	want := []struct {
		method, path, code string
	}{
		{"post", "/api/v1/hostel/applications", "hostel.application_exists"},
		{"post", "/api/v1/hostel/allocations", "hostel.bed_unavailable"},
		{"post", "/api/v1/hostel/allocations/{allocationId}/transfer", "hostel.bed_unavailable"},
		{"post", "/api/v1/hostel/allocations/{allocationId}/check-in", "hostel.already_checked_in"},
		{"post", "/api/v1/hostel/out-passes", "hostel.outpass_overlaps"},
		{"post", "/api/v1/library/loans", "library.copy_not_available"},
		{"post", "/api/v1/library/reservations", "library.reservation_exists"},
		{"post", "/api/v1/transport/assignments", "transport.assignment_exists"},
		{"post", "/api/v1/facilities/bookings", "facilities.booking_conflicts"},
	}
	for _, w := range want {
		op := phase4Op(t, paths, w.method, w.path)
		resp, ok := op["responses"].(map[string]any)["409"].(map[string]any)
		if !ok {
			t.Errorf("%s %s has no 409 response", w.method, w.path)
			continue
		}
		media, ok := resp["content"].(map[string]any)["application/json"].(map[string]any)
		if !ok {
			t.Errorf("%s %s 409 response has no JSON content", w.method, w.path)
			continue
		}
		example, ok := media["example"].(map[string]any)
		if !ok {
			t.Errorf("%s %s 409 response must carry an example error", w.method, w.path)
			continue
		}
		errBody, ok := example["error"].(map[string]any)
		if !ok || errBody["code"] != w.code {
			t.Errorf("%s %s 409 example code = %v, want %q", w.method, w.path, errBody["code"], w.code)
		}
	}
}

func TestPhase4NoFinanceImplementation(t *testing.T) {
	// Library fines are a finance stub reference only (Phase 5).
	// No Phase 4 operation may belong to the finance domain, and
	// no new finance path may appear.
	paths := phase4Paths(t)
	for path, rawItem := range paths {
		item := rawItem.(map[string]any)
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			op := rawOp.(map[string]any)
			if op["x-phase"] == float64(4) && op["x-domain"] == "finance" {
				t.Errorf("Phase 4 operation %s %s must not belong to the finance domain", method, path)
			}
		}
	}
	doc := phase4LoadOpenAPI(t)
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	fine, ok := schemas["LibraryFine"].(map[string]any)
	if !ok {
		t.Fatal("schema LibraryFine is missing")
	}
	props, ok := fine["properties"].(map[string]any)
	if !ok {
		t.Fatal("schema LibraryFine has no properties")
	}
	if _, ok := props["finance_invoice_id"]; !ok {
		t.Error("LibraryFine must carry finance_invoice_id, the finance stub reference")
	}
	if _, ok := props["finance_category"]; !ok {
		t.Error("LibraryFine must carry finance_category")
	}
}

func TestPhase4EventSchemasExist(t *testing.T) {
	// The 27 Phase 4 event schemas from DOMAIN_MAP 3.13-3.16
	// plus the brief reconciliation additions.
	want := []string{
		"facilities.booking.cancelled.json",
		"facilities.booking.created.json",
		"facilities.maintenance.requested.json",
		"facilities.maintenance.resolved.json",
		"hostel.allocation.created.json",
		"hostel.allocation.transferred.json",
		"hostel.application.decided.json",
		"hostel.application.submitted.json",
		"hostel.bed.allocated.json",
		"hostel.incident.reported.json",
		"hostel.outpass.approved.json",
		"hostel.outpass.returned.json",
		"hostel.resident.checked_in.json",
		"hostel.resident.checked_out.json",
		"hostel.rollcall.marked.json",
		"hostel.ticket.resolved.json",
		"hostel.visitor.checked_in.json",
		"library.fine.recorded.json",
		"library.item.issued.json",
		"library.item.overdue.json",
		"library.item.returned.json",
		"library.reservation.created.json",
		"transport.route.assigned.json",
		"transport.route.changed.json",
		"transport.student.mapped.json",
		"transport.trip.status.changed.json",
		"transport.vehicle.document.expiring.json",
	}
	dir := filepath.Join(phase4ContractDir(t), "events")
	for _, name := range want {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("Phase 4 event schema %s is missing: %v", name, err)
		}
	}
	t.Logf("Phase 4 event schemas present: %d", len(want))
}

func TestPhase4EventSchemasDeclareEnvelope(t *testing.T) {
	// Every new Phase 4 event file parses, declares the full
	// envelope, requires every envelope field, and carries the
	// event_type const matching its filename.
	envelopeFields := []string{
		"event_id", "event_type", "event_version", "tenant_id",
		"occurred_at", "correlation_id", "trace_id", "idempotency_key", "data",
	}
	dir := filepath.Join(phase4ContractDir(t), "events")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read events dir: %v", err)
	}
	checked := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "hostel.") && !strings.HasPrefix(name, "library.") &&
			!strings.HasPrefix(name, "transport.") && !strings.HasPrefix(name, "facilities.") {
			continue
		}
		doc := phase4ReadJSON(t, filepath.Join(dir, name))
		props, ok := doc["properties"].(map[string]any)
		if !ok {
			t.Fatalf("event schema %s has no properties", name)
		}
		for _, field := range envelopeFields {
			if _, ok := props[field]; !ok {
				t.Errorf("event schema %s does not declare envelope field %q", name, field)
			}
		}
		required, _ := doc["required"].([]any)
		need := map[string]bool{}
		for _, r := range required {
			if s, ok := r.(string); ok {
				need[s] = true
			}
		}
		for _, field := range envelopeFields {
			if !need[field] {
				t.Errorf("event schema %s does not require envelope field %q", name, field)
			}
		}
		eventType, ok := props["event_type"].(map[string]any)
		if !ok {
			t.Fatalf("event schema %s has no event_type property", name)
		}
		want := strings.TrimSuffix(name, ".json")
		if got := eventType["const"]; got != want {
			t.Errorf("event schema %s declares event_type const %v, want %q", name, got, want)
		}
		data, ok := props["data"].(map[string]any)
		if !ok || data["type"] != "object" {
			t.Errorf("event schema %s must declare data as an object schema", name)
		}
		checked++
	}
	if checked != 28 { // 27 + hostel.student.gate_moved (migration 0022)
		t.Errorf("Phase 4 event schemas checked = %d, want 28", checked)
	}
	t.Logf("Phase 4 event schemas declaring the full envelope: %d", checked)
}
