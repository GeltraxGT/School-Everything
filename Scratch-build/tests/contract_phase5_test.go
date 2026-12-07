// Contract tests for Phase 5 (finance, analytics, audit/log analyzer).
// These tests validate the contracts themselves, not an implementation:
// openapi.json must be version 0.5.0-phase5, every Phase 5 path must exist
// with the specified methods and be fully specified (permission, session
// tenant, error responses, success schema, no tenant_id in request
// bodies, an idempotency story on every write), the three Phase 5 stubs
// must be resolved while hr and support stay planned, no finance
// operation may return 501, and every new Phase 5 event schema must
// parse and declare the full envelope with a matching event_type.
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

func phase5ContractDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to locate this test file")
	}
	return filepath.Join(filepath.Dir(file), "..", "api")
}

func phase5ReadJSON(t *testing.T, path string) map[string]any {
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

func phase5LoadOpenAPI(t *testing.T) map[string]any {
	t.Helper()
	return phase5ReadJSON(t, filepath.Join(phase5ContractDir(t), "openapi", "openapi.json"))
}

func phase5Paths(t *testing.T) map[string]any {
	t.Helper()
	doc := phase5LoadOpenAPI(t)
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		t.Fatal("openapi.paths is missing")
	}
	return paths
}

func phase5Op(t *testing.T, paths map[string]any, method, path string) map[string]any {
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

func TestPhase5OpenAPIVersionIsPhase5(t *testing.T) {
	doc := phase5LoadOpenAPI(t)
	info, ok := doc["info"].(map[string]any)
	if !ok {
		t.Fatal("openapi.info is missing")
	}
	if got := info["version"]; got != "0.5.0-phase5" {
		t.Errorf("openapi.info.version = %v, want 0.5.0-phase5", got)
	}
}

func TestPhase5Counts(t *testing.T) {
	doc := phase5LoadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	ops := 0
	phase5 := 0
	for _, rawItem := range paths {
		item := rawItem.(map[string]any)
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			ops++
			op := rawOp.(map[string]any)
			if op["x-phase"] == float64(5) && op["x-planned"] != true {
				phase5++
			}
		}
	}
	if len(paths) != 274 {
		t.Errorf("paths = %d, want 274", len(paths))
	}
	if ops != 400 {
		t.Errorf("operations = %d, want 400", ops)
	}
	if phase5 != 88 {
		t.Errorf("Phase 5 operations = %d, want 88", phase5)
	}
	if len(schemas) != 383 {
		t.Errorf("schemas = %d, want 383", len(schemas))
	}
	t.Logf("paths 274, operations 400, Phase 5 operations 88, schemas 383")
}

func TestRequiredPhase5PathsExist(t *testing.T) {
	paths := phase5Paths(t)
	// Phase 5 operation inventory, generated from the contract.
	required := map[string][]string{
		"/api/v1/analytics/dashboard/academic":                    {"get"},
		"/api/v1/analytics/dashboard/attendance":                  {"get"},
		"/api/v1/analytics/dashboard/enrollment":                  {"get"},
		"/api/v1/analytics/dashboard/finance":                     {"get"},
		"/api/v1/analytics/dashboard/hostel":                      {"get"},
		"/api/v1/analytics/exports":                               {"get", "post"},
		"/api/v1/analytics/exports/{exportId}":                    {"get"},
		"/api/v1/analytics/exports/{exportId}/download":           {"get"},
		"/api/v1/analytics/metrics":                               {"get"},
		"/api/v1/analytics/report-runs/{reportRunId}":             {"get"},
		"/api/v1/analytics/reports":                               {"get", "post"},
		"/api/v1/analytics/reports/{reportId}":                    {"get", "patch"},
		"/api/v1/analytics/reports/{reportId}/run":                {"post"},
		"/api/v1/analytics/reports/{reportId}/runs":               {"get"},
		"/api/v1/analytics/scheduled-reports":                     {"get", "post"},
		"/api/v1/analytics/scheduled-reports/{scheduledReportId}": {"delete", "get", "patch"},
		"/api/v1/audit/correlation/{correlationId}":               {"get"},
		"/api/v1/audit/error-groups":                              {"get"},
		"/api/v1/audit/error-groups/{errorGroupId}":               {"get"},
		"/api/v1/audit/events":                                    {"get"},
		"/api/v1/audit/events/{auditEventId}":                     {"get"},
		"/api/v1/audit/exports":                                   {"post"},
		"/api/v1/audit/exports/{exportId}":                        {"get"},
		"/api/v1/audit/exports/{exportId}/download":               {"get"},
		"/api/v1/audit/logs":                                      {"get"},
		"/api/v1/audit/logs/{logId}":                              {"get"},
		"/api/v1/audit/saved-searches":                            {"get", "post"},
		"/api/v1/audit/saved-searches/{savedSearchId}":            {"delete", "get", "patch"},
		"/api/v1/finance/balances":                                {"get"},
		"/api/v1/finance/balances/{studentId}":                    {"get"},
		"/api/v1/finance/concessions":                             {"get", "post"},
		"/api/v1/finance/concessions/{concessionId}":              {"get", "patch"},
		"/api/v1/finance/fee-heads":                               {"get", "post"},
		"/api/v1/finance/fee-heads/{feeHeadId}":                   {"get", "patch"},
		"/api/v1/finance/fee-plans":                               {"get", "post"},
		"/api/v1/finance/fee-plans/{feePlanId}":                   {"get", "patch"},
		"/api/v1/finance/fee-schedules":                           {"get", "post"},
		"/api/v1/finance/fee-schedules/{feeScheduleId}":           {"get", "patch"},
		"/api/v1/finance/instalments/{instalmentId}":              {"get"},
		"/api/v1/finance/invoices":                                {"get", "post"},
		"/api/v1/finance/invoices/{invoiceId}":                    {"get"},
		"/api/v1/finance/invoices/{invoiceId}/instalments":        {"get", "post"},
		"/api/v1/finance/invoices/{invoiceId}/remind":             {"post"},
		"/api/v1/finance/invoices/{invoiceId}/void":               {"post"},
		"/api/v1/finance/ledger-entries":                          {"get"},
		"/api/v1/finance/ledger-entries/{ledgerEntryId}":          {"get"},
		"/api/v1/finance/overdue":                                 {"get"},
		"/api/v1/finance/payments":                                {"get", "post"},
		"/api/v1/finance/payments/{paymentId}":                    {"get"},
		"/api/v1/finance/receipts":                                {"get"},
		"/api/v1/finance/receipts/{receiptId}":                    {"get"},
		"/api/v1/finance/reconciliation":                          {"get"},
		"/api/v1/finance/refunds":                                 {"get", "post"},
		"/api/v1/finance/refunds/{refundId}":                      {"get"},
		"/api/v1/finance/refunds/{refundId}/approve":              {"post"},
		"/api/v1/finance/refunds/{refundId}/reject":               {"post"},
		"/api/v1/finance/reminders":                               {"get"},
		"/api/v1/finance/reminders/{reminderId}":                  {"get"},
		"/api/v1/finance/scholarships":                            {"get", "post"},
		"/api/v1/finance/scholarships/{scholarshipId}":            {"get", "patch"},
		"/api/v1/finance/waivers":                                 {"get", "post"},
		"/api/v1/finance/waivers/{waiverId}":                      {"get"},
		"/api/v1/finance/waivers/{waiverId}/approve":              {"post"},
		"/api/v1/finance/waivers/{waiverId}/reject":               {"post"},
	}
	for path, methods := range required {
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Errorf("required Phase 5 path %s is missing", path)
			continue
		}
		for _, method := range methods {
			if _, ok := item[method].(map[string]any); !ok {
				t.Errorf("required Phase 5 operation %s %s is missing", method, path)
			}
		}
	}
	if len(required) != 64 {
		t.Errorf("Phase 5 paths in the inventory = %d, want 64", len(required))
	}
	t.Logf("Phase 5 paths in the inventory: %d", len(required))
}

func TestPhase5OperationsAreFullySpecified(t *testing.T) {
	doc := phase5LoadOpenAPI(t)
	paths := doc["paths"].(map[string]any)
	components := doc["components"].(map[string]any)
	schemas := components["schemas"].(map[string]any)
	phase5 := 0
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
			if op["x-phase"] != float64(5) {
				continue
			}
			if op["x-planned"] == true {
				continue
			}
			phase5++
			if op["x-required-permission"] == nil || op["x-required-permission"] == "" {
				t.Errorf("Phase 5 operation %s %s has no x-required-permission", method, path)
			}
			desc, _ := op["description"].(string)
			if !strings.Contains(desc, "session tenant") {
				t.Errorf("Phase 5 operation %s %s must document that the tenant is the session tenant", method, path)
			}
			responses, ok := op["responses"].(map[string]any)
			if !ok || len(responses) == 0 {
				t.Fatalf("Phase 5 operation %s %s has no responses", method, path)
			}
			if _, has501 := responses["501"]; has501 {
				t.Errorf("Phase 5 operation %s %s must not return 501", method, path)
			}
			if _, ok := responses["401"]; !ok {
				t.Errorf("Phase 5 operation %s %s has no 401 response", method, path)
			}
			if _, ok := responses["403"]; !ok {
				t.Errorf("Phase 5 operation %s %s has no 403 response", method, path)
			}
			if strings.Contains(path, "{") {
				if _, ok := responses["404"]; !ok {
					t.Errorf("Phase 5 operation %s %s names a path parameter but has no 404 response", method, path)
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
				t.Errorf("Phase 5 operation %s %s has no 2xx response with a schema", method, path)
			}
			if method == "post" || method == "patch" || method == "delete" {
				if !strings.Contains(desc, "Idempotency-Key") {
					t.Errorf("Phase 5 write %s %s must document its idempotency story", method, path)
				}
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
	if phase5 != 88 {
		t.Fatalf("Phase 5 operations found = %d, want 88", phase5)
	}
	t.Logf("Phase 5 operations fully specified: %d", phase5)
}

func TestPhase5IdempotencyKeysRequiredOnMoneyWrites(t *testing.T) {
	paths := phase5Paths(t)
	// A retry without a key cannot be told apart from a second charge,
	// so invoice create, payment record, and refund request require the
	// Idempotency-Key header and document the 409 on key reuse.
	for _, w := range []struct{ method, path string }{
		{"post", "/api/v1/finance/invoices"},
		{"post", "/api/v1/finance/payments"},
		{"post", "/api/v1/finance/refunds"},
	} {
		op := phase5Op(t, paths, w.method, w.path)
		desc, _ := op["description"].(string)
		if !strings.Contains(desc, "Idempotency-Key header is required") {
			t.Errorf("%s %s must require an Idempotency-Key header", w.method, w.path)
		}
		if !strings.Contains(desc, "finance.idempotency_key_conflict") {
			t.Errorf("%s %s must document the 409 on Idempotency-Key reuse", w.method, w.path)
		}
		params, _ := op["parameters"].([]any)
		found := false
		for _, raw := range params {
			param, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if ref, _ := param["$ref"].(string); ref == "#/components/parameters/IdempotencyKeyHeader" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s %s must carry the IdempotencyKeyHeader parameter", w.method, w.path)
		}
	}
}

func TestPhase5StubsResolved(t *testing.T) {
	paths := phase5Paths(t)
	// The three stubs Phase 5 resolves. Each keeps its path and method;
	// only the 501 stub is replaced by the real operation. The finance
	// stub also resolves the Phase 3 gate Finding 1 drift (the live
	// server answered 404 where the contract promised 501): the
	// operation is now real, so no 501 remains on any finance path.
	resolved := []string{
		"/api/v1/finance/invoices",
		"/api/v1/analytics/reports",
		"/api/v1/audit/events",
	}
	for _, path := range resolved {
		op := phase5Op(t, paths, "get", path)
		if op["x-planned"] == true {
			t.Errorf("Phase 5 stub path %s is still marked planned", path)
		}
		if op["x-phase"] != float64(5) {
			t.Errorf("Phase 5 stub path %s has x-phase %v, want 5", path, op["x-phase"])
		}
		if _, has501 := op["responses"].(map[string]any)["501"]; has501 {
			t.Errorf("Phase 5 stub path %s still returns 501", path)
		}
	}
	// HR and support stay stubs: out of Phase 5 scope.
	remaining := []string{
		"/api/v1/hr/staff",
		"/api/v1/support/tickets",
	}
	for _, path := range remaining {
		op := phase5Op(t, paths, "get", path)
		if op["x-planned"] != true {
			t.Errorf("out-of-scope stub %s is no longer marked planned", path)
		}
		if _, has501 := op["responses"].(map[string]any)["501"]; !has501 {
			t.Errorf("out-of-scope stub %s has no 501 response", path)
		}
	}
}

func TestPhase5NoFinance501(t *testing.T) {
	paths := phase5Paths(t)
	for path, rawItem := range paths {
		item := rawItem.(map[string]any)
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			op := rawOp.(map[string]any)
			if op["x-domain"] != "finance" {
				continue
			}
			if _, has501 := op["responses"].(map[string]any)["501"]; has501 {
				t.Errorf("finance operation %s %s still returns 501", method, path)
			}
		}
	}
}

func TestPhase5ConflictsDocumented(t *testing.T) {
	paths := phase5Paths(t)
	// Each 409 the Phase 5 contract promises, with its stable error code.
	want := []struct {
		method, path, code string
	}{
		{"post", "/api/v1/finance/invoices/{invoiceId}/void", "finance.invoice_not_voidable"},
		{"post", "/api/v1/finance/payments", "finance.invoice_already_paid"},
		{"post", "/api/v1/finance/refunds/{refundId}/approve", "finance.refund_already_decided"},
		{"post", "/api/v1/finance/refunds/{refundId}/reject", "finance.refund_already_decided"},
		{"post", "/api/v1/finance/waivers/{waiverId}/approve", "finance.waiver_already_decided"},
		{"post", "/api/v1/finance/waivers/{waiverId}/reject", "finance.waiver_already_decided"},
	}
	for _, w := range want {
		op := phase5Op(t, paths, w.method, w.path)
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

func TestPhase5InvoiceLineage(t *testing.T) {
	// Library fines and hostel charges link to invoices: a fine line
	// names the fine, a hostel charge line names the allocation, and
	// the originating fine record carries finance_invoice_id.
	doc := phase5LoadOpenAPI(t)
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	line, ok := schemas["InvoiceLine"].(map[string]any)
	if !ok {
		t.Fatal("schema InvoiceLine is missing")
	}
	props, ok := line["properties"].(map[string]any)
	if !ok {
		t.Fatal("schema InvoiceLine has no properties")
	}
	sourceType, ok := props["source_type"].(map[string]any)
	if !ok {
		t.Fatal("schema InvoiceLine has no source_type property")
	}
	enumVals, _ := sourceType["enum"].([]any)
	have := map[string]bool{}
	for _, v := range enumVals {
		if s, ok := v.(string); ok {
			have[s] = true
		}
	}
	for _, want := range []string{"library_fine", "hostel_charge"} {
		if !have[want] {
			t.Errorf("InvoiceLine.source_type is missing %q", want)
		}
	}
	fine, ok := schemas["LibraryFine"].(map[string]any)
	if !ok {
		t.Fatal("schema LibraryFine is missing")
	}
	fineProps, ok := fine["properties"].(map[string]any)
	if !ok {
		t.Fatal("schema LibraryFine has no properties")
	}
	if _, ok := fineProps["finance_invoice_id"]; !ok {
		t.Error("LibraryFine must carry finance_invoice_id, the finance invoice link")
	}
}

func TestPhase5EventSchemasExist(t *testing.T) {
	// The 10 Phase 5 event schemas: 7 finance (3 named by DOMAIN_MAP
	// 3.10, 4 naming spec section 3 F facts), 2 analytics, 1 audit.
	want := []string{
		"analytics.export.completed.json",
		"analytics.report.generated.json",
		"audit.event.recorded.json",
		"finance.concession.applied.json",
		"finance.invoice.issued.json",
		"finance.invoice.overdue.json",
		"finance.payment.recorded.json",
		"finance.receipt.issued.json",
		"finance.refund.approved.json",
		"finance.waiver.approved.json",
	}
	dir := filepath.Join(phase5ContractDir(t), "events")
	for _, name := range want {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("Phase 5 event schema %s is missing: %v", name, err)
		}
	}
	t.Logf("Phase 5 event schemas present: %d", len(want))
}

func TestPhase5EventSchemasDeclareEnvelope(t *testing.T) {
	// Every new Phase 5 event file parses, declares the full
	// envelope, requires every envelope field, and carries the
	// event_type const matching its filename.
	envelopeFields := []string{
		"event_id", "event_type", "event_version", "tenant_id",
		"occurred_at", "correlation_id", "trace_id", "idempotency_key", "data",
	}
	dir := filepath.Join(phase5ContractDir(t), "events")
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
		if !strings.HasPrefix(name, "finance.") && !strings.HasPrefix(name, "analytics.") &&
			!strings.HasPrefix(name, "audit.") {
			continue
		}
		doc := phase5ReadJSON(t, filepath.Join(dir, name))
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
	if checked != 10 {
		t.Errorf("Phase 5 event schemas checked = %d, want 10", checked)
	}
	t.Logf("Phase 5 event schemas declaring the full envelope: %d", checked)
}
