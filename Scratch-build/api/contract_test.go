// Package api holds contract tests for the published API surface.
//
// These tests validate the contracts themselves, not an implementation:
// openapi.json must parse, every Phase 1, Phase 2, and Phase 3 path must
// have a response schema, every reference must resolve, and every event
// schema must declare the full envelope. The identity domain owner builds
// against these contracts in Phase 1, the academic-core owners in Phase 2,
// and the communication and notifications owners in Phase 3; a failing test
// here means the contract is ambiguous or broken, not that an
// implementation is wrong.
package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// envelopeFields are the fields every event schema must declare.
var envelopeFields = []string{
	"event_id", "event_type", "event_version", "tenant_id",
	"occurred_at", "correlation_id", "trace_id", "idempotency_key", "data",
}

// apiDir returns the directory holding this test file, which is the
// api/ directory the contracts live under.
func apiDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to locate this test file")
	}
	return filepath.Dir(file)
}

func readJSON(t *testing.T, path string) map[string]any {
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

func loadOpenAPI(t *testing.T) map[string]any {
	t.Helper()
	return readJSON(t, filepath.Join(apiDir(t), "openapi", "openapi.json"))
}

// collectRefs walks a decoded JSON value and returns every $ref string.
func collectRefs(t *testing.T, v any, refs *[]string) {
	t.Helper()
	switch val := v.(type) {
	case map[string]any:
		if ref, ok := val["$ref"].(string); ok {
			*refs = append(*refs, ref)
		}
		for _, child := range val {
			collectRefs(t, child, refs)
		}
	case []any:
		for _, child := range val {
			collectRefs(t, child, refs)
		}
	}
}

func TestOpenAPIParsesAndDeclaresVersion(t *testing.T) {
	doc := loadOpenAPI(t)
	if got := doc["openapi"]; got != "3.1.0" {
		t.Fatalf("openapi version = %v, want 3.1.0", got)
	}
	info, ok := doc["info"].(map[string]any)
	if !ok || info["title"] == nil || info["version"] == nil {
		t.Fatal("openapi.info must carry a title and a version")
	}
	if _, ok := doc["paths"].(map[string]any); !ok {
		t.Fatal("openapi.paths is missing")
	}
	if _, ok := doc["components"].(map[string]any); !ok {
		t.Fatal("openapi.components is missing")
	}
}

func TestRequiredPhase1PathsExist(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	// The Phase 1 path inventory from the contract brief. A path
	// missing here is a contract gap the other checks cannot see.
	required := map[string][]string{
		"/health/live":                                       {"get"},
		"/health/ready":                                      {"get"},
		"/health/startup":                                    {"get"},
		"/api/v1/modules":                                    {"get"},
		"/api/v1/identity/auth/login":                        {"post"},
		"/api/v1/identity/auth/logout":                       {"post"},
		"/api/v1/identity/auth/refresh":                      {"post"},
		"/api/v1/identity/auth/me":                           {"get"},
		"/api/v1/identity/auth/memberships":                  {"get"},
		"/api/v1/identity/auth/tenant/select":                {"post"},
		"/api/v1/identity/auth/sessions":                     {"get"},
		"/api/v1/identity/auth/sessions/{sessionId}/revoke":  {"post"},
		"/api/v1/identity/invitations":                       {"post", "get"},
		"/api/v1/identity/invitations/{invitationId}/cancel": {"post"},
		"/api/v1/identity/invitations/{token}/accept":        {"post"},
		"/api/v1/institution/tenants":                        {"post"},
		"/api/v1/institution/tenants/{tenantId}":             {"get"},
		"/api/v1/institution/tenants/{tenantId}/activate":    {"post"},
		"/api/v1/institution/tenants/{tenantId}/suspend":     {"post"},
		"/api/v1/institution/tenant":                         {"get", "patch"},
		"/api/v1/institution/campuses":                       {"post", "get"},
		"/api/v1/institution/campuses/{campusId}":            {"get", "patch"},
		"/api/v1/institution/config":                         {"get", "patch"},
		"/api/v1/institution/config/history":                 {"get"},
	}
	for path, methods := range required {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("required Phase 1 path %s is missing", path)
			continue
		}
		for _, method := range methods {
			if _, ok := item[method].(map[string]any); !ok {
				t.Errorf("required Phase 1 operation %s %s is missing", method, path)
			}
		}
	}
}

func TestPhase1PathsHaveResponseSchemas(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	if len(paths) == 0 {
		t.Fatal("no paths declared")
	}
	phase1 := 0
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
			if op["x-planned"] == true {
				continue
			}
			phase1++
			responses, ok := op["responses"].(map[string]any)
			if !ok || len(responses) == 0 {
				t.Fatalf("Phase 1 operation %s %s has no responses", method, path)
			}
			withSchema := false
			for code, rawResp := range responses {
				resp, ok := rawResp.(map[string]any)
				if !ok {
					t.Fatalf("response %s %s %s is not an object", method, path, code)
				}
				if resp["description"] == nil || resp["description"] == "" {
					t.Fatalf("response %s %s %s has no description", method, path, code)
				}
				content, ok := resp["content"].(map[string]any)
				if !ok {
					continue
				}
				for _, rawMedia := range content {
					media, ok := rawMedia.(map[string]any)
					if !ok {
						continue
					}
					if media["schema"] != nil {
						withSchema = true
					}
				}
			}
			if !withSchema {
				t.Fatalf("Phase 1 operation %s %s has no response with a schema", method, path)
			}
		}
	}
	if phase1 == 0 {
		t.Fatal("no Phase 1 operations found; every operation was marked planned")
	}
	t.Logf("Phase 1 operations with a response schema: %d", phase1)
}

func TestNoUndefinedSchemaReferences(t *testing.T) {
	doc := loadOpenAPI(t)
	components := doc["components"].(map[string]any)
	defined := map[string]bool{}
	for _, kind := range []string{"schemas", "parameters", "securitySchemes"} {
		pool, ok := components[kind].(map[string]any)
		if !ok {
			t.Fatalf("components.%s is missing", kind)
		}
		for name := range pool {
			defined["#/components/"+kind+"/"+name] = true
		}
	}
	var refs []string
	collectRefs(t, doc, &refs)
	if len(refs) == 0 {
		t.Fatal("no $ref found at all; the document is unexpectedly reference-free")
	}
	for _, ref := range refs {
		if !defined[ref] {
			t.Errorf("undefined reference %q", ref)
		}
	}
}

func TestPlannedStubsReturn501(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	planned := 0
	for path, rawItem := range paths {
		item := rawItem.(map[string]any)
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			op := rawOp.(map[string]any)
			if op["x-planned"] != true {
				continue
			}
			planned++
			responses, ok := op["responses"].(map[string]any)
			if !ok {
				t.Fatalf("planned stub %s %s has no responses", method, path)
			}
			resp, ok := responses["501"].(map[string]any)
			if !ok {
				t.Fatalf("planned stub %s %s has no 501 response", method, path)
			}
			content, ok := resp["content"].(map[string]any)
			if !ok {
				t.Fatalf("planned stub %s %s 501 response has no content", method, path)
			}
			media, ok := content["application/json"].(map[string]any)
			if !ok {
				t.Fatalf("planned stub %s %s 501 response has no JSON content", method, path)
			}
			schema, ok := media["schema"].(map[string]any)
			if !ok || schema["$ref"] != "#/components/schemas/ErrorEnvelope" {
				t.Fatalf("planned stub %s %s 501 response must use the ErrorEnvelope schema", method, path)
			}
			if !strings.Contains(strings.ToLower(op["description"].(string)), "not implemented") {
				t.Fatalf("planned stub %s %s must say it is not implemented", method, path)
			}
		}
	}
	if planned == 0 {
		t.Fatal("no planned stubs found; Phase 2-5 domains must be marked planned, not omitted")
	}
	t.Logf("planned stubs returning 501: %d", planned)
}

func TestTenantScopedPathsUseSessionTenant(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	checked := 0
	for path, rawItem := range paths {
		// Platform-operator administration paths name the tenant being
		// administered in the path. Login, refresh, logout, me, and
		// memberships are pre-tenant or session-level, not tenant data.
		// The tenant-scoped set is the institution surface plus the
		// tenant-bound identity paths (invitations, sessions).
		if strings.HasPrefix(path, "/api/v1/institution/tenants") {
			continue
		}
		if !strings.HasPrefix(path, "/api/v1/institution/") &&
			!strings.HasPrefix(path, "/api/v1/identity/invitations") &&
			!strings.HasPrefix(path, "/api/v1/identity/auth/sessions") {
			continue
		}
		item := rawItem.(map[string]any)
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			// Invitation acceptance is pre-authentication: the tenant
			// comes from the invitation itself, not from a session.
			if strings.HasSuffix(path, "/accept") {
				continue
			}
			op := rawOp.(map[string]any)
			if op["x-planned"] == true {
				continue
			}
			desc, _ := op["description"].(string)
			if !strings.Contains(desc, "session tenant") {
				t.Errorf("tenant-scoped operation %s %s must document that the tenant is the session tenant", method, path)
			}
			checked++
			// A tenant-scoped write must not accept a tenant_id field:
			// the tenant comes from the session, never the request body.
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
	if checked == 0 {
		t.Fatal("no tenant-scoped operations checked")
	}
	t.Logf("tenant-scoped operations checked for session tenancy: %d", checked)
}

func TestEventSchemasDeclareEnvelope(t *testing.T) {
	dir := filepath.Join(apiDir(t), "events")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read events dir: %v", err)
	}
	events := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		doc := readJSON(t, filepath.Join(dir, entry.Name()))
		props, ok := doc["properties"].(map[string]any)
		if !ok {
			t.Fatalf("event schema %s has no properties", entry.Name())
		}
		for _, field := range envelopeFields {
			if _, ok := props[field]; !ok {
				t.Errorf("event schema %s does not declare envelope field %q", entry.Name(), field)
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
				t.Errorf("event schema %s does not require envelope field %q", entry.Name(), field)
			}
		}
		if entry.Name() == "envelope.json" {
			continue
		}
		events++
		eventType, ok := props["event_type"].(map[string]any)
		if !ok {
			t.Fatalf("event schema %s has no event_type property", entry.Name())
		}
		want := strings.TrimSuffix(entry.Name(), ".json")
		if got := eventType["const"]; got != want {
			t.Errorf("event schema %s declares event_type const %v, want %q", entry.Name(), got, want)
		}
		data, ok := props["data"].(map[string]any)
		if !ok || data["type"] != "object" {
			t.Errorf("event schema %s must declare data as an object schema", entry.Name())
		}
	}
	if events == 0 {
		t.Fatal("no event schemas found besides envelope.json")
	}
	t.Logf("event schemas declaring the full envelope: %d", events)
}

func TestFacultyAssignmentCreateDocumentsDuplicate409(t *testing.T) {
	// The implementation returns 409 academics.assignment_exists when
	// an active assignment already covers the same staff member,
	// structure, subject, and academic year (service CreateAssignment,
	// asserted end to end by the QA gate). The contract must list
	// that response with the same code and message, so a client can
	// rely on it instead of discovering it at runtime.
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	item, ok := paths["/api/v1/academics/assignments"].(map[string]any)
	if !ok {
		t.Fatal("path /api/v1/academics/assignments is missing")
	}
	op, ok := item["post"].(map[string]any)
	if !ok {
		t.Fatal("POST /api/v1/academics/assignments is missing")
	}
	responses, ok := op["responses"].(map[string]any)
	if !ok {
		t.Fatal("POST /api/v1/academics/assignments has no responses")
	}
	resp, ok := responses["409"].(map[string]any)
	if !ok {
		t.Fatal("POST /api/v1/academics/assignments must document a 409 response for a duplicate active assignment")
	}
	wantMessage := "An active assignment for this staff member, structure, subject, and academic year already exists."
	if resp["description"] != wantMessage {
		t.Errorf("409 description = %v, want %q", resp["description"], wantMessage)
	}
	content, ok := resp["content"].(map[string]any)
	if !ok {
		t.Fatal("409 response has no content")
	}
	media, ok := content["application/json"].(map[string]any)
	if !ok {
		t.Fatal("409 response has no JSON content")
	}
	schema, ok := media["schema"].(map[string]any)
	if !ok || schema["$ref"] != "#/components/schemas/ErrorEnvelope" {
		t.Fatal("409 response must use the ErrorEnvelope schema")
	}
	example, ok := media["example"].(map[string]any)
	if !ok {
		t.Fatal("409 response must carry an example error")
	}
	errBody, ok := example["error"].(map[string]any)
	if !ok {
		t.Fatal("409 example must carry an error object")
	}
	if errBody["code"] != "academics.assignment_exists" {
		t.Errorf("409 example code = %v, want academics.assignment_exists", errBody["code"])
	}
	if errBody["message"] != wantMessage {
		t.Errorf("409 example message = %v, want %q", errBody["message"], wantMessage)
	}
	if errBody["module"] != "academics" {
		t.Errorf("409 example module = %v, want academics", errBody["module"])
	}
}

func TestRequiredPhase2PathsExist(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	// Phase 2 operation inventory, generated from the contract.
	required := map[string][]string{
		"/api/v1/academics/assignments":                             {"get", "post"},
		"/api/v1/academics/structures":                              {"get", "post"},
		"/api/v1/academics/structures/{structureId}":                {"get", "patch"},
		"/api/v1/academics/structures/{structureId}/roster":         {"get", "post"},
		"/api/v1/academics/subjects":                                {"get", "post"},
		"/api/v1/academics/subjects/{subjectId}":                    {"get"},
		"/api/v1/admissions/applications":                           {"get", "post"},
		"/api/v1/admissions/applications/{applicationId}":           {"get"},
		"/api/v1/admissions/applications/{applicationId}/decide":    {"post"},
		"/api/v1/admissions/applications/{applicationId}/enroll":    {"post"},
		"/api/v1/admissions/applications/{applicationId}/review":    {"post"},
		"/api/v1/admissions/enquiries":                              {"get", "post"},
		"/api/v1/admissions/enquiries/{enquiryId}":                  {"get"},
		"/api/v1/assessment/assessments":                            {"get", "post"},
		"/api/v1/assessment/assessments/{assessmentId}":             {"get", "patch"},
		"/api/v1/assessment/assessments/{assessmentId}/approve":     {"post"},
		"/api/v1/assessment/assessments/{assessmentId}/marks":       {"get", "post"},
		"/api/v1/assessment/assessments/{assessmentId}/moderate":    {"post"},
		"/api/v1/assessment/assessments/{assessmentId}/publish":     {"post"},
		"/api/v1/assessment/grading-schemes":                        {"get", "post"},
		"/api/v1/assessment/grading-schemes/{schemeId}":             {"get"},
		"/api/v1/assessment/marks/{markId}/correct":                 {"post"},
		"/api/v1/assessment/report-cards":                           {"get"},
		"/api/v1/assessment/transcripts/{studentId}":                {"get"},
		"/api/v1/attendance/corrections":                            {"get", "post"},
		"/api/v1/attendance/corrections/{correctionId}/approve":     {"post"},
		"/api/v1/attendance/sessions":                               {"get", "post"},
		"/api/v1/attendance/sessions/{sessionId}":                   {"get"},
		"/api/v1/attendance/sessions/{sessionId}/mark":              {"post"},
		"/api/v1/attendance/sessions/{sessionId}/records":           {"get"},
		"/api/v1/attendance/summary":                                {"get"},
		"/api/v1/guardians":                                         {"get", "post"},
		"/api/v1/guardians/relationships/{relationshipId}/verify":   {"post"},
		"/api/v1/guardians/{guardianId}":                            {"get", "patch"},
		"/api/v1/guardians/{guardianId}/relationships":              {"post"},
		"/api/v1/institution/academic-years":                        {"get", "post"},
		"/api/v1/institution/academic-years/{academicYearId}":       {"get", "patch"},
		"/api/v1/institution/academic-years/{academicYearId}/terms": {"get", "post"},
		"/api/v1/institution/holidays":                              {"get", "post"},
		"/api/v1/institution/holidays/{holidayId}":                  {"delete", "get"},
		"/api/v1/institution/terms/{termId}":                        {"get", "patch"},
		"/api/v1/students":                                          {"get", "post"},
		"/api/v1/students/{studentId}":                              {"get", "patch"},
		"/api/v1/students/{studentId}/consent":                      {"get", "patch"},
		"/api/v1/students/{studentId}/guardians":                    {"get"},
		"/api/v1/students/{studentId}/promote":                      {"post"},
		"/api/v1/students/{studentId}/transfer":                     {"post"},
		"/api/v1/students/{studentId}/withdraw":                     {"post"},
		"/api/v1/timetable":                                         {"get"},
		"/api/v1/timetable/conflicts":                               {"post"},
		"/api/v1/timetable/slots":                                   {"post"},
		"/api/v1/timetable/slots/{slotId}":                          {"delete", "get", "patch"},
		"/api/v1/timetable/substitutions":                           {"get", "post"},
		"/api/v1/timetable/substitutions/{substitutionId}/approve":  {"post"},
	}
	for path, methods := range required {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("required Phase 2 path %s is missing", path)
			continue
		}
		for _, method := range methods {
			if _, ok := item[method].(map[string]any); !ok {
				t.Errorf("required Phase 2 operation %s %s is missing", method, path)
			}
		}
	}
	if len(required) == 0 {
		t.Fatal("no Phase 2 paths in the inventory")
	}
	t.Logf("Phase 2 paths in the inventory: %d", len(required))
}

func TestPhase2OperationsAreFullySpecified(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	phase2 := 0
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
			if op["x-phase"] != float64(2) {
				continue
			}
			if op["x-planned"] == true {
				t.Errorf("Phase 2 operation %s %s is still marked planned", method, path)
			}
			phase2++
			if op["x-required-permission"] == nil || op["x-required-permission"] == "" {
				t.Errorf("Phase 2 operation %s %s has no x-required-permission", method, path)
			}
			desc, _ := op["description"].(string)
			if !strings.Contains(desc, "session tenant") {
				t.Errorf("Phase 2 operation %s %s must document that the tenant is the session tenant", method, path)
			}
			responses, ok := op["responses"].(map[string]any)
			if !ok || len(responses) == 0 {
				t.Fatalf("Phase 2 operation %s %s has no responses", method, path)
			}
			if _, has501 := responses["501"]; has501 {
				t.Errorf("Phase 2 operation %s %s must not return 501", method, path)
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
				t.Errorf("Phase 2 operation %s %s has no 2xx response with a schema", method, path)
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
	if phase2 == 0 {
		t.Fatal("no Phase 2 operations found")
	}
	t.Logf("Phase 2 operations fully specified: %d", phase2)
}

func TestPhase2StubsImplemented(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	// The seven Phase 1 stubs Phase 2 implements. Each keeps its path
	// and method; only the 501 stub is replaced by the real operation.
	implemented := []string{
		"/api/v1/academics/structures",
		"/api/v1/admissions/applications",
		"/api/v1/assessment/assessments",
		"/api/v1/attendance/sessions",
		"/api/v1/guardians",
		"/api/v1/students",
		"/api/v1/timetable",
	}
	for _, path := range implemented {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("implemented Phase 2 stub path %s is missing", path)
			continue
		}
		op, ok := item["get"].(map[string]any)
		if !ok {
			t.Errorf("implemented Phase 2 stub path %s has no GET operation", path)
			continue
		}
		if op["x-planned"] == true {
			t.Errorf("Phase 2 stub path %s is still marked planned", path)
		}
		if _, has501 := op["responses"].(map[string]any)["501"]; has501 {
			t.Errorf("Phase 2 stub path %s still returns 501", path)
		}
	}
}

func TestPhase5PlusStubsStillPlanned(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	// The two stubs Phase 5 does not touch. Each stays planned,
	// stays listed, and keeps returning 501 (checked by
	// TestPlannedStubsReturn501). The three Phase 3 stubs Phase 3
	// implements (/api/v1/communication/conversations,
	// /api/v1/notifications/inbox, /api/v1/ws) are covered by
	// TestPhase3StubsImplemented instead, the four Phase 4
	// stubs Phase 4 implements (/api/v1/hostel/buildings,
	// /api/v1/library/catalogue, /api/v1/transport/routes,
	// /api/v1/facilities) are covered by
	// TestPhase4StubsImplemented instead, and the three Phase 5
	// stubs Phase 5 implements (/api/v1/analytics/reports,
	// /api/v1/audit/events, /api/v1/finance/invoices) are covered
	// by TestPhase5StubsResolved instead.
	remaining := []string{
		"/api/v1/hr/staff",
		"/api/v1/support/tickets",
	}
	for _, path := range remaining {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("planned stub path %s is missing", path)
			continue
		}
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			op := rawOp.(map[string]any)
			if op["x-planned"] != true {
				t.Errorf("Phase 5+ stub %s %s is no longer marked planned", method, path)
			}
			if phase, ok := op["x-phase"].(float64); !ok || phase < 3 {
				t.Errorf("Phase 5+ stub %s %s has x-phase %v, want 3 or later", method, path, op["x-phase"])
			}
		}
	}
}

func TestPhase2EventSchemasExist(t *testing.T) {
	// The 22 Phase 2 event schemas from DOMAIN_MAP sections 3.3-3.9.
	// Envelope shape and event_type const are checked for every file
	// by TestEventSchemasDeclareEnvelope; this test guards against a
	// Phase 2 event file being deleted or renamed.
	want := []string{
		"academics.assignment.created.json",
		"academics.roster.changed.json",
		"academics.structure.changed.json",
		"admissions.application.decided.json",
		"admissions.application.submitted.json",
		"admissions.student.enrolled.json",
		"assessment.marks.approved.json",
		"assessment.marks.corrected.json",
		"assessment.marks.entered.json",
		"assessment.results.published.json",
		"attendance.absence.escalated.json",
		"attendance.corrected.json",
		"attendance.marked.json",
		"guardians.relationship.created.json",
		"guardians.relationship.verified.json",
		"students.consent.changed.json",
		"students.student.created.json",
		"students.student.transferred.json",
		"students.student.withdrawn.json",
		"timetable.slot.changed.json",
		"timetable.slot.created.json",
		"timetable.substitution.approved.json",
	}
	dir := filepath.Join(apiDir(t), "events")
	for _, name := range want {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("Phase 2 event schema %s is missing: %v", name, err)
		}
	}
	t.Logf("Phase 2 event schemas present: %d", len(want))
}

func TestOpenAPIVersionIsPhase5(t *testing.T) {
	doc := loadOpenAPI(t)
	info, ok := doc["info"].(map[string]any)
	if !ok {
		t.Fatal("openapi.info is missing")
	}
	if got := info["version"]; got != "0.5.0-phase5" {
		t.Errorf("openapi.info.version = %v, want 0.5.0-phase5", got)
	}
}

func TestRequiredPhase3PathsExist(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	// Phase 3 operation inventory, generated from the contract.
	required := map[string][]string{
		"/api/v1/communication/attachments/{attachmentId}":                                      {"get"},
		"/api/v1/communication/blocks":                                                          {"get", "post"},
		"/api/v1/communication/blocks/{blockedUserId}":                                          {"delete"},
		"/api/v1/communication/conversations":                                                   {"get", "post"},
		"/api/v1/communication/conversations/{conversationId}":                                  {"get", "patch"},
		"/api/v1/communication/conversations/{conversationId}/members":                          {"get", "post"},
		"/api/v1/communication/conversations/{conversationId}/members/{userId}":                 {"delete"},
		"/api/v1/communication/conversations/{conversationId}/members/{userId}/restrict":        {"post", "delete"},
		"/api/v1/communication/conversations/{conversationId}/messages":                         {"get", "post"},
		"/api/v1/communication/conversations/{conversationId}/messages/{messageId}":             {"get", "patch", "delete"},
		"/api/v1/communication/conversations/{conversationId}/messages/{messageId}/attachments": {"get", "post"},
		"/api/v1/communication/conversations/{conversationId}/messages/{messageId}/pin":         {"post"},
		"/api/v1/communication/conversations/{conversationId}/messages/{messageId}/reactions":   {"post", "delete"},
		"/api/v1/communication/conversations/{conversationId}/messages/{messageId}/replies":     {"get"},
		"/api/v1/communication/conversations/{conversationId}/messages/{messageId}/report":      {"post"},
		"/api/v1/communication/conversations/{conversationId}/messages/{messageId}/unpin":       {"post"},
		"/api/v1/communication/conversations/{conversationId}/read":                             {"post"},
		"/api/v1/communication/search":                                                          {"get"},
		"/api/v1/communication/unread":                                                          {"get"},
		"/api/v1/notifications/devices":                                                         {"get", "post"},
		"/api/v1/notifications/devices/{deviceId}/revoke":                                       {"post"},
		"/api/v1/notifications/inbox":                                                           {"get"},
		"/api/v1/notifications/inbox/mark-all-read":                                             {"post"},
		"/api/v1/notifications/inbox/{notificationId}":                                          {"get"},
		"/api/v1/notifications/inbox/{notificationId}/read":                                     {"post"},
		"/api/v1/notifications/preferences":                                                     {"get", "patch"},
		"/api/v1/notifications/templates":                                                       {"get"},
		"/api/v1/notifications/templates/{templateId}":                                          {"get"},
		"/api/v1/ws": {"get"},
	}
	for path, methods := range required {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("required Phase 3 path %s is missing", path)
			continue
		}
		for _, method := range methods {
			if _, ok := item[method].(map[string]any); !ok {
				t.Errorf("required Phase 3 operation %s %s is missing", method, path)
			}
		}
	}
	if len(required) == 0 {
		t.Fatal("no Phase 3 paths in the inventory")
	}
	t.Logf("Phase 3 paths in the inventory: %d", len(required))
}

func TestPhase3OperationsAreFullySpecified(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	phase3 := 0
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
			if op["x-phase"] != float64(3) {
				continue
			}
			if op["x-planned"] == true {
				continue
			}
			phase3++
			if op["x-required-permission"] == nil || op["x-required-permission"] == "" {
				t.Errorf("Phase 3 operation %s %s has no x-required-permission", method, path)
			}
			desc, _ := op["description"].(string)
			if !strings.Contains(desc, "session tenant") {
				t.Errorf("Phase 3 operation %s %s must document that the tenant is the session tenant", method, path)
			}
			responses, ok := op["responses"].(map[string]any)
			if !ok || len(responses) == 0 {
				t.Fatalf("Phase 3 operation %s %s has no responses", method, path)
			}
			if _, has501 := responses["501"]; has501 {
				t.Errorf("Phase 3 operation %s %s must not return 501", method, path)
			}
			// The WebSocket gateway answers 101, every other Phase 3
			// operation answers 2xx. Either way the success response
			// must carry a schema.
			success := false
			for code, rawResp := range responses {
				if !strings.HasPrefix(code, "2") && code != "101" {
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
				t.Errorf("Phase 3 operation %s %s has no success response with a schema", method, path)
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
	if phase3 == 0 {
		t.Fatal("no Phase 3 operations found")
	}
	t.Logf("Phase 3 operations fully specified: %d", phase3)
}

func TestPhase3StubsImplemented(t *testing.T) {
	doc := loadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	// The three Phase 1 stubs Phase 3 implements. Each keeps its path
	// and method; only the 501 stub is replaced by the real operation.
	implemented := []string{
		"/api/v1/communication/conversations",
		"/api/v1/notifications/inbox",
		"/api/v1/ws",
	}
	for _, path := range implemented {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("implemented Phase 3 stub path %s is missing", path)
			continue
		}
		op, ok := item["get"].(map[string]any)
		if !ok {
			t.Errorf("implemented Phase 3 stub path %s has no GET operation", path)
			continue
		}
		if op["x-planned"] == true {
			t.Errorf("Phase 3 stub path %s is still marked planned", path)
		}
		if _, has501 := op["responses"].(map[string]any)["501"]; has501 {
			t.Errorf("Phase 3 stub path %s still returns 501", path)
		}
	}
}

func TestPhase3EventSchemasExist(t *testing.T) {
	// The 9 Phase 3 event schemas from the contract brief, plus the
	// 3 reconciliation additions (DOMAIN_MAP sections 3.11-3.12
	// name a partly different set: communication.message.moderated
	// from U4, notifications.delivery.failed and
	// notifications.device.invalidated from U6; see the events
	// README for the reconciliation note). Envelope shape and
	// event_type const are checked for every file by
	// TestEventSchemasDeclareEnvelope; this test guards against a
	// Phase 3 event file being deleted or renamed.
	want := []string{
		"communication.conversation.created.json",
		"communication.message.created.json",
		"communication.message.deleted.json",
		"communication.message.edited.json",
		"communication.message.moderated.json",
		"communication.message.read.json",
		"notifications.delivery.failed.json",
		"notifications.device.invalidated.json",
		"notifications.device.registered.json",
		"notifications.device.revoked.json",
		"notifications.notification.created.json",
		"notifications.notification.delivered.json",
	}
	dir := filepath.Join(apiDir(t), "events")
	for _, name := range want {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("Phase 3 event schema %s is missing: %v", name, err)
		}
	}
	t.Logf("Phase 3 event schemas present: %d", len(want))
}
