package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	reg := &registry.Registry{}
	reg.Register(identity.Module())
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, nil)
}

func testHandlerWithCheck(t *testing.T, check HealthCheck) http.Handler {
	t.Helper()
	reg := &registry.Registry{}
	reg.Register(identity.Module())
	return New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, check)
}

// testDB connects to the database named by TEST_DATABASE_URL and
// applies migrations. It skips the test when no URL is set, the
// same convention as the database package tests.
func testDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BLOCKED: TEST_DATABASE_URL is not set; no test PostgreSQL is provisioned (see docs/database/POSTGRES_SETUP.md)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.NewFromDSN(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := database.NewMigrator(db, os.DirFS("../../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	// The database package migrates the same public schema
	// concurrently, and the migrator takes no lock, so a
	// concurrent Migrate can collide on the schema_migrations
	// primary key. Retry briefly; a retry after the winner
	// finishes sees the migrations as applied. (U9 flake fix.)
	var migrateErr error
	for attempt := 0; attempt < 5; attempt++ {
		_, migrateErr = mig.Migrate(ctx)
		if migrateErr == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if migrateErr != nil {
		t.Fatalf("Migrate: %v", migrateErr)
	}
	return db
}

func readHealth(t *testing.T, h http.Handler) (int, map[string]any) {
	t.Helper()
	res := httptest.NewRecorder()
	h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return res.Code, body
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
	code, body := readHealth(t, testHandler(t))
	if code != http.StatusServiceUnavailable {
		t.Fatalf("ready status = %d, want 503 without a database", code)
	}
	if body["db"] != "not-configured" {
		t.Fatalf("ready db = %v, want not-configured", body["db"])
	}
	if body["status"] != "degraded" {
		t.Fatalf("ready status = %v, want degraded", body["status"])
	}
}

func TestHealthReadyOKWithRealDB(t *testing.T) {
	db := testDB(t)
	code, body := readHealth(t, testHandlerWithCheck(t, db.Health))
	if code != http.StatusOK {
		t.Fatalf("ready status = %d, want 200 with a healthy database", code)
	}
	if body["db"] != "ready" {
		t.Fatalf("ready db = %v, want ready", body["db"])
	}
	if body["status"] != "ok" {
		t.Fatalf("ready status = %v, want ok", body["status"])
	}
}

func TestHealthReadyDegradedWhenDBCheckFails(t *testing.T) {
	check := func(ctx context.Context) error {
		return errors.New("connection refused")
	}
	code, body := readHealth(t, testHandlerWithCheck(t, check))
	if code != http.StatusServiceUnavailable {
		t.Fatalf("ready status = %d, want 503 when the database check fails", code)
	}
	if body["db"] != "unhealthy" {
		t.Fatalf("ready db = %v, want unhealthy, never a fake ok", body["db"])
	}
	if body["status"] != "degraded" {
		t.Fatalf("ready status = %v, want degraded", body["status"])
	}
}

func TestHealthReadyDegradedWhenDBClosed(t *testing.T) {
	db := testDB(t)
	db.Close()
	code, body := readHealth(t, testHandlerWithCheck(t, db.Health))
	if code != http.StatusServiceUnavailable {
		t.Fatalf("ready status = %d, want 503 after the database pool closes", code)
	}
	if body["db"] != "unhealthy" {
		t.Fatalf("ready db = %v, want unhealthy", body["db"])
	}
	if body["status"] != "degraded" {
		t.Fatalf("ready status = %v, want degraded", body["status"])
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

// The header-tenant probe endpoint GET /api/v1/identity/tenant was
// removed with the identity slice: ADR-011 resolves the tenant from
// the authenticated session, never from a client header. These tests
// assert the probe is gone. Tenant isolation itself is covered by the
// identity package's real-DB tests
// (TestSessionsListRevokeAndCrossTenantIsolation).
func TestHeaderTenantProbeRemoved(t *testing.T) {
	h := testHandler(t)
	for _, tenant := range []string{"tenant-a", "tenant-b"} {
		res := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/identity/tenant", nil)
		req.Header.Set("X-Tenant-ID", tenant)
		h.ServeHTTP(res, req)
		if res.Code != http.StatusNotFound {
			t.Fatalf("tenant %s status = %d, want 404 for the removed probe", tenant, res.Code)
		}
	}
	res := httptest.NewRecorder()
	testHandler(t).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/identity/tenant", nil))
	if res.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 for the removed probe", res.Code)
	}
}
