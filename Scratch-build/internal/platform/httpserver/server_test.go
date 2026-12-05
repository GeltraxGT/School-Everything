package httpserver

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	reg := &registry.Registry{}
	reg.Register(identity.Module())
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, false)
}

func TestHealthLive(t *testing.T) {
	res := httptest.NewRecorder()
	testHandler(t).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("live status = %d, want 200", res.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["status"] != "ok" {
		t.Fatalf("live body = %v, want status ok", body)
	}
}

func TestHealthReadyDegradedWithoutDB(t *testing.T) {
	res := httptest.NewRecorder()
	testHandler(t).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("ready status = %d, want 503 without a database", res.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["db"] != "not-configured" {
		t.Fatalf("ready db = %v, want not-configured", body["db"])
	}
}

func TestCorrelationIDAssignedAndEchoed(t *testing.T) {
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	req.Header.Set("X-Correlation-ID", "corr-test-123")
	testHandler(t).ServeHTTP(res, req)
	if got := res.Header().Get("X-Correlation-ID"); got != "corr-test-123" {
		t.Fatalf("correlation id = %q, want corr-test-123", got)
	}
	res2 := httptest.NewRecorder()
	testHandler(t).ServeHTTP(res2, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if res2.Header().Get("X-Correlation-ID") == "" {
		t.Fatal("correlation id was not assigned when the client sent none")
	}
}

func TestModulesListsIdentity(t *testing.T) {
	res := httptest.NewRecorder()
	testHandler(t).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/modules", nil))
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	modules, ok := body["modules"].([]any)
	if !ok || len(modules) != 1 || modules[0] != "identity" {
		t.Fatalf("modules = %v, want [identity]", body["modules"])
	}
}

func TestTenantIsolationTwoTenantsDoNotShareContext(t *testing.T) {
	h := testHandler(t)
	for _, tenant := range []string{"tenant-a", "tenant-b"} {
		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/identity/tenant", nil)
		req.Header.Set("X-Tenant-ID", tenant)
		h.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("tenant %s status = %d, want 200", tenant, res.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body["tenant_id"] != tenant {
			t.Fatalf("tenant_id = %v, want %s", body["tenant_id"], tenant)
		}
	}
}

func TestTenantMissingRejected(t *testing.T) {
	res := httptest.NewRecorder()
	testHandler(t).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/identity/tenant", nil))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 without a tenant", res.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	errObj, ok := body["error"].(map[string]any)
	if !ok || errObj["code"] != "identity.tenant_missing" {
		t.Fatalf("error = %v, want identity.tenant_missing", body["error"])
	}
}
