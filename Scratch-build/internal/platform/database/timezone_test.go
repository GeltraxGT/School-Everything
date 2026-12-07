// Regression tests for the Phase 5 timezone defect: under a
// non-UTC process timezone the API returned timestamps with a
// local offset (e.g. 14:30+05:30 for an instant stored as
// 09:00Z), because pgx decoded timestamptz into time.Local.
// The pool must return every timestamptz in UTC and run every
// session in UTC, whatever TZ the process or the cluster has.
package database

import (
	"context"
	"testing"
	"time"
)

func TestTimestamptzScansAsUTC(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	var got time.Time
	err := db.Pool().QueryRow(ctx, `SELECT TIMESTAMPTZ '2027-01-15 09:00:00+00'`).Scan(&got)
	if err != nil {
		t.Fatalf("select timestamptz: %v", err)
	}
	if got.Location() != time.UTC {
		t.Fatalf("scanned timestamptz location = %v, want UTC (got %v)", got.Location(), got)
	}
	if got.Format(time.RFC3339) != "2027-01-15T09:00:00Z" {
		t.Fatalf("scanned timestamptz = %v, want 2027-01-15T09:00:00Z", got)
	}
}

func TestSessionTimezoneIsUTC(t *testing.T) {
	db := testDB(t)
	var tz string
	err := db.Pool().QueryRow(context.Background(), `SHOW timezone`).Scan(&tz)
	if err != nil {
		t.Fatalf("show timezone: %v", err)
	}
	if tz != "UTC" {
		t.Fatalf("session timezone = %q, want UTC", tz)
	}
}
