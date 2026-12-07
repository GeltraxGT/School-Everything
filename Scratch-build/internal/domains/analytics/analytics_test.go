// Unit tests for analytics: filter validation, cadence math, CSV
// rendering, and money formatting. No database is needed here.
package analytics

import (
	"strings"
	"testing"
	"time"
)

func TestParseFiltersAcceptsKnownKeys(t *testing.T) {
	f, err := parseFilters(map[string]any{
		"academic_year_id": "11111111-1111-1111-1111-111111111111",
		"status":           "enrolled",
		"from_date":        "2026-04-01",
		"to_date":          "2027-03-31",
	})
	if err != nil {
		t.Fatalf("parseFilters: %v", err)
	}
	if f.Status != "enrolled" || f.FromDate != "2026-04-01" {
		t.Fatalf("filters = %+v, want status enrolled and from 2026-04-01", f)
	}
}

func TestParseFiltersRejectsUnknownKeyAndBadValues(t *testing.T) {
	for _, raw := range []map[string]any{
		{"tenant_id": "x"},
		{"academic_year_id": "not-a-uuid"},
		{"from_date": "01/04/2026"},
		{"from_date": "2027-01-01", "to_date": "2026-01-01"},
		{"status": 42},
	} {
		if _, err := parseFilters(raw); err == nil {
			t.Fatalf("parseFilters(%v): got nil error, want 400", raw)
		}
	}
}

func TestNextRunAtAdvancesByCadence(t *testing.T) {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	if got := nextRunAt("daily", now); !got.Equal(now.Add(24 * time.Hour)) {
		t.Fatalf("daily next run = %v, want +24h", got)
	}
	if got := nextRunAt("weekly", now); !got.Equal(now.Add(7 * 24 * time.Hour)) {
		t.Fatalf("weekly next run = %v, want +7d", got)
	}
	if got := nextRunAt("monthly", now); !got.Equal(now.AddDate(0, 1, 0)) {
		t.Fatalf("monthly next run = %v, want +1 month", got)
	}
}

func TestBuildCSVHeaderAndRows(t *testing.T) {
	out, err := buildCSV([]string{"student_id", "status"}, [][]string{
		{"s1", "enrolled"},
		{"s2", "withdrawn"},
	})
	if err != nil {
		t.Fatalf("buildCSV: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 3 {
		t.Fatalf("csv lines = %d, want 3: %q", len(lines), string(out))
	}
	if lines[0] != "student_id,status" || lines[1] != "s1,enrolled" {
		t.Fatalf("csv = %q, want header student_id,status and row s1,enrolled", string(out))
	}
}

func TestMoneyStringConvertsMinorToMajor(t *testing.T) {
	if got := moneyString(100050); got != "1000.50" {
		t.Fatalf("moneyString(100050) = %q, want 1000.50", got)
	}
	if got := moneyString(0); got != "0.00" {
		t.Fatalf("moneyString(0) = %q, want 0.00", got)
	}
}

func TestProcessCPUPercentIsNotNegative(t *testing.T) {
	if got := processCPUPercent(); got < 0 {
		t.Fatalf("cpu percent = %v, want >= 0", got)
	}
}

func TestValidUUID(t *testing.T) {
	if !validUUID("11111111-1111-1111-1111-111111111111") {
		t.Fatal("valid UUID rejected")
	}
	if validUUID("not-a-uuid") || validUUID("") {
		t.Fatal("invalid UUID accepted")
	}
}
