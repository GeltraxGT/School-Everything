// Package api holds contract tests for the published API surface.
//
// These tests validate the contracts themselves, not an implementation:
// openapi.json must parse, every Phase 1 path must have a response
// schema, every reference must resolve, and every event schema must
// declare the full envelope. The identity domain owner builds against
// these contracts; a failing test here means the contract is ambiguous
// or broken, not that an implementation is wrong.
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
