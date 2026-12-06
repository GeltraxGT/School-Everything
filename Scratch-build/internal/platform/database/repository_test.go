// Repository tests against a real PostgreSQL. These tests are
// skipped, never faked, when no test database is available: set
// TEST_DATABASE_URL to a disposable database (see
// docs/database/POSTGRES_SETUP.md). A skip here means BLOCKED, not
// passing.
package database

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
)

// testDB connects to the database named by TEST_DATABASE_URL and
// applies migrations. It skips the test when no URL is set.
func testDB(t *testing.T) *DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BLOCKED: TEST_DATABASE_URL is not set; no test PostgreSQL is provisioned (see docs/database/POSTGRES_SETUP.md)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := NewFromDSN(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := NewMigrator(db, os.DirFS("../../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	// The httpserver package migrates the same public schema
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

// TestTenantIsolationOutbox proves the core tenant guarantee against
// a real database: rows written for tenant-b are invisible to a
// tenant-a query, and vice versa. It uses only the platform-owned
// outbox table; no domain tables exist yet.
func TestTenantIsolationOutbox(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	outbox := NewPostgresOutbox(db)

	if _, err := db.Pool().Exec(ctx, `TRUNCATE outbox_events`); err != nil {
		t.Fatalf("truncate outbox_events: %v", err)
	}
	now := time.Now().UTC()
	for _, tc := range []struct {
		tenant string
		typ    string
	}{
		{"tenant-a", "test.isolation.a"},
		{"tenant-a", "test.isolation.a2"},
		{"tenant-b", "test.isolation.b"},
	} {
		err := outbox.Append(ctx, events.Event{
			EventID:       "evt-" + tc.tenant + "-" + tc.typ,
			EventType:     tc.typ,
			EventVersion:  1,
			TenantID:      tc.tenant,
			OccurredAt:    now,
			CorrelationID: "test-correlation",
			Data:          map[string]string{"probe": tc.tenant},
		})
		if err != nil {
			t.Fatalf("Append for %s: %v", tc.tenant, err)
		}
	}

	aRows, err := outbox.ListPending(ctx, "tenant-a", 100)
	if err != nil {
		t.Fatalf("ListPending tenant-a: %v", err)
	}
	if len(aRows) != 2 {
		t.Fatalf("tenant-a pending = %d, want 2", len(aRows))
	}
	for _, r := range aRows {
		if r.TenantID != "tenant-a" {
			t.Errorf("tenant-a query returned a row for tenant %q (event %q)", r.TenantID, r.EventID)
		}
	}

	bRows, err := outbox.ListPending(ctx, "tenant-b", 100)
	if err != nil {
		t.Fatalf("ListPending tenant-b: %v", err)
	}
	if len(bRows) != 1 {
		t.Fatalf("tenant-b pending = %d, want 1", len(bRows))
	}
	if bRows[0].TenantID != "tenant-b" {
		t.Errorf("tenant-b query returned a row for tenant %q", bRows[0].TenantID)
	}

	if n, err := outbox.Pending(ctx); err != nil || n != 3 {
		t.Fatalf("Pending() = %d, %v; want 3, nil", n, err)
	}
}

// TestOutboxAppendRefusesEmptyTenant proves the guard holds on the
// write path too, against a real database.
func TestOutboxAppendRefusesEmptyTenant(t *testing.T) {
	db := testDB(t)
	err := NewPostgresOutbox(db).Append(context.Background(), events.Event{
		EventID:   "evt-no-tenant",
		EventType: "test.empty",
		TenantID:  "",
		Data:      map[string]string{},
	})
	if err == nil {
		t.Fatal("Append with empty tenant: got nil error, want an error")
	}
}

// TestMigrateIsIdempotent applies the migrations twice and proves
// the second run applies nothing and the version is recorded once.
func TestMigrateIsIdempotent(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	mig, err := NewMigrator(db, os.DirFS("../../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	applied, err := mig.Applied(ctx)
	if err != nil {
		t.Fatalf("Applied: %v", err)
	}
	found := false
	for _, v := range applied {
		if v == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("Applied() = %v, want it to contain migration 1", applied)
	}
	again, err := mig.Migrate(ctx)
	if err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("second Migrate applied %v, want no migrations", again)
	}
}
