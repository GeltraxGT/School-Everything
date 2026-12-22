package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
)

// testDSN returns the database for seed tests. It deliberately does not
// read DATABASE_URL, so the test can never run against a live database by
// accident; set SEED_TEST_DATABASE_URL (or the repo-wide TEST_DATABASE_URL).
func testDSN(t *testing.T) string {
	t.Helper()
	for _, k := range []string{"SEED_TEST_DATABASE_URL", "TEST_DATABASE_URL"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	t.Skip("SEED_TEST_DATABASE_URL / TEST_DATABASE_URL not set; skipping seed database test")
	return ""
}

// seedTestDB gives the test its own freshly migrated schema, so it never
// touches the public schema or another package's tables.
func seedTestDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := testDSN(t)
	ctx := context.Background()
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	for _, q := range []string{"DROP SCHEMA IF EXISTS seed_test CASCADE", "CREATE SCHEMA seed_test"} {
		if _, err := raw.Exec(ctx, q); err != nil {
			raw.Close()
			t.Fatalf("%s: %v", q, err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	db, err := database.NewFromDSN(ctx, dsn+sep+"search_path=seed_test")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := database.NewMigrator(db, os.DirFS("../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	if _, err := mig.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return db
}

func TestSeedIdempotentAndReset(t *testing.T) {
	db := seedTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	deps := newDeps(db)
	run := func(reset bool) Summary {
		t.Helper()
		sum, err := Run(ctx, deps, Options{Reset: reset})
		if err != nil {
			t.Fatalf("Run(reset=%v): %v", reset, err)
		}
		return sum
	}

	first := run(false)
	if first.ParentChildren != 2 {
		t.Fatalf("parent@smoke.test sees %d children, want 2", first.ParentChildren)
	}
	if first.Students != 10 || first.Invoices != 12 || first.TimetableSlots != 60 || first.AttendanceSessions != 20 {
		t.Fatalf("unexpected counts after first run: %+v", first)
	}
	if first.PaidInvoices == 0 || first.OverdueInvoices == 0 || first.IssuedInvoices == 0 {
		t.Fatalf("need paid, overdue and issued invoices: %+v", first)
	}
	if second := run(false); second != first {
		t.Fatalf("second run changed data:\n first: %+v\nsecond: %+v", first, second)
	}
	if third := run(true); third != first {
		t.Fatalf("--reset run differs:\n first: %+v\n reset: %+v", first, third)
	}
}

func TestCheckLocalDSN(t *testing.T) {
	for dsn, ok := range map[string]bool{
		"postgres://u:p@localhost:5432/db":      true,
		"postgres://u:p@127.0.0.1:5432/db":      true,
		"postgres://u:p@postgres:5432/db":       true,
		"postgres://u:p@db.example.com:5432/db": false,
		"postgres://u:p@10.0.0.5:5432/db":       false,
	} {
		if err := checkLocalDSN(dsn); (err == nil) != ok {
			t.Errorf("checkLocalDSN(%q) err=%v, want ok=%v", dsn, err, ok)
		}
	}
}
