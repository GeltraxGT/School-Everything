// Unit tests for the hostel domain rules that need no database:
// UUID and date validation, pagination, and the 503 behavior of
// the module with no database configured (ADR-013).
package hostel

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidUUID(t *testing.T) {
	good := "123e4567-e89b-12d3-a456-426614174000"
	if !validUUID(good) {
		t.Fatalf("validUUID(%q) = false, want true", good)
	}
	for _, bad := range []string{
		"", "not-a-uuid", "123e4567-e89b-12d3-a456-42661417400",
		"123e4567e89b12d3a456426614174000",
		"123e4567-e89b-12d3-a456-42661417400g",
		"g23e4567-e89b-12d3-a456-426614174000",
	} {
		if validUUID(bad) {
			t.Fatalf("validUUID(%q) = true, want false", bad)
		}
	}
}

func TestValidDate(t *testing.T) {
	for _, good := range []string{"2026-12-06", "2027-01-31", "2026-02-28"} {
		if !validDate(good) {
			t.Fatalf("validDate(%q) = false, want true", good)
		}
	}
	for _, bad := range []string{"", "2026-13-01", "2026-02-30", "06-12-2026", "2026/12/06", "2026-12-06T00:00:00Z"} {
		if validDate(bad) {
			t.Fatalf("validDate(%q) = true, want false", bad)
		}
	}
}

func TestValidMeal(t *testing.T) {
	for _, good := range []string{"breakfast", "lunch", "snacks", "dinner"} {
		if !validMeal(good) {
			t.Fatalf("validMeal(%q) = false, want true", good)
		}
	}
	if validMeal("brunch") || validMeal("") {
		t.Fatal("validMeal accepted a non-menu meal")
	}
}

func TestValidRoomType(t *testing.T) {
	for _, good := range []string{"single", "double", "triple", "dormitory", "suite"} {
		if !validRoomType(good) {
			t.Fatalf("validRoomType(%q) = false, want true", good)
		}
	}
	if validRoomType("penthouse") || validRoomType("") {
		t.Fatal("validRoomType accepted a non-room type")
	}
}

func TestPaginate(t *testing.T) {
	p := paginate(1, 20, 0)
	if p.TotalPages != 0 || p.TotalItems != 0 {
		t.Fatalf("paginate(0 items) = %+v, want 0 pages", p)
	}
	p = paginate(2, 20, 41)
	if p.TotalPages != 3 || p.TotalItems != 41 || p.Page != 2 {
		t.Fatalf("paginate(41 items) = %+v, want 3 pages", p)
	}
}

func TestModuleWithoutDBReports503(t *testing.T) {
	mux := http.NewServeMux()
	Module().Routes(mux)
	for _, path := range []string{
		"/api/v1/hostel/buildings",
		"/api/v1/hostel/applications",
		"/api/v1/hostel/allocations",
		"/api/v1/hostel/out-passes",
		"/api/v1/hostel/visitors",
		"/api/v1/hostel/mess/menus",
		"/api/v1/hostel/tickets",
		"/api/v1/hostel/roll-calls",
		"/api/v1/hostel/incidents",
		"/api/v1/hostel/inventory",
		"/api/v1/hostel/stock-checks",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable {
			t.Fatalf("GET %s with no database: status %d, want 503", path, res.Code)
		}
	}
}
