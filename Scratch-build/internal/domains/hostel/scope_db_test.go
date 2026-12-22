package hostel

import (
	"net/http"
	"testing"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// A warden of the girls' hostel must not see or change the boys' one.
func TestWardenSeesOnlyOwnHostel(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	boys := env.seedStructure(t, admin, 2)
	stay := env.seedAllocation(t, admin, "s1", boys.bed1)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/buildings", map[string]any{"name": "Girls Hostel", "building_type": "girls", "floors": 2, "rooms_per_floor": 3, "beds_per_room": 2}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create hostel with rooms")
	var girls HostelBuilding
	mustDecode(t, res, &girls)

	warden := func(email string, buildings ...string) *client {
		u, err := env.identity.CreateUser(t.Context(), email, "test-only-password", "Warden")
		if err != nil {
			t.Fatal(err)
		}
		roles := []identity.RoleAssignment{}
		for _, b := range buildings {
			roles = append(roles, identity.RoleAssignment{Role: "hostel_warden", ScopeType: "hostel_building", ScopeID: b})
		}
		if _, err := env.identity.CreateMembership(t.Context(), u.ID, env.tenantA, roles, u.ID); err != nil {
			t.Fatal(err)
		}
		return env.login(t, email)
	}
	summary := func(c *client) []HostelSummary {
		res := env.do(t, http.MethodGet, "/api/v1/hostel/summary", nil, c, false)
		mustStatus(t, res, http.StatusOK, "summary")
		var out HostelSummaryResponse
		mustDecode(t, res, &out)
		return out.Data
	}
	hers, his, both := warden("girls@example.test", girls.ID), warden("boys@example.test", boys.building), warden("both@example.test", boys.building, girls.ID)
	if got := summary(hers); len(got) != 1 || got[0].BuildingID != girls.ID || got[0].TotalBeds != 12 {
		t.Fatalf("girls' warden summary = %+v, want the girls' hostel with 12 beds", got)
	}
	if got := summary(his); len(got) != 1 || got[0].OccupiedBeds != 1 {
		t.Fatalf("boys' warden summary = %+v, want one resident", got)
	}
	if len(summary(both)) != 2 || len(summary(admin)) != 2 {
		t.Fatal("a warden of both hostels and the admin must see both")
	}

	pass := map[string]any{"student_id": env.students["s1"], "allocation_id": stay.ID, "reason": "home", "leave_at": "2030-01-01T10:00:00Z", "expected_return_at": "2030-01-02T10:00:00Z"}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes", pass, admin, true)
	mustStatus(t, res, http.StatusCreated, "out-pass")
	var o HostelOutPass
	mustDecode(t, res, &o)

	total := func(c *client, path string) int {
		res := env.do(t, http.MethodGet, "/api/v1/hostel/"+path, nil, c, false)
		mustStatus(t, res, http.StatusOK, path)
		var out struct {
			Data       []any                   `json:"data"`
			Pagination identity.PaginationMeta `json:"pagination"`
		}
		mustDecode(t, res, &out)
		if len(out.Data) != out.Pagination.TotalItems {
			t.Fatalf("%s: %d rows but total %d", path, len(out.Data), out.Pagination.TotalItems)
		}
		return out.Pagination.TotalItems
	}
	for _, path := range []string{"out-passes", "allocations"} {
		if h, b := total(hers, path), total(his, path); h != 0 || b != 1 {
			t.Fatalf("%s: girls' warden sees %d, boys' warden %d, want 0 and 1", path, h, b)
		}
	}
	for _, path := range []string{"applications", "visitors", "roll-calls", "tickets", "wardens", "duty-rosters", "waitlist", "gate-movements"} {
		total(hers, path)
	}
	for c, want := range map[*client]int{hers: 0, his: 1, admin: 1} {
		res := env.do(t, http.MethodGet, "/api/v1/hostel/residents", nil, c, false)
		mustStatus(t, res, http.StatusOK, "residents")
		var out HostelResidentListResponse
		mustDecode(t, res, &out)
		if len(out.Data) != want {
			t.Fatalf("residents = %d, want %d", len(out.Data), want)
		}
	}
	mustStatus(t, env.do(t, http.MethodGet, "/api/v1/hostel/presence", nil, hers, false), http.StatusOK, "presence")

	for _, c := range []struct {
		name, method, path string
		body               any
	}{
		{"read building", "GET", "buildings/" + boys.building, nil},
		{"read beds", "GET", "rooms/" + boys.room + "/beds", nil},
		{"read bed", "GET", "beds/" + boys.bed1, nil},
		{"read floor", "GET", "floors/" + boys.floor, nil},
		{"approve out-pass", "POST", "out-passes/" + o.ID + "/approve", map[string]any{}},
		{"create out-pass", "POST", "out-passes", pass},
		{"check in", "POST", "allocations/" + stay.ID + "/check-in", map[string]any{}},
		{"gate", "POST", "gate-movements", map[string]any{"student_id": env.students["s1"], "direction": "out", "client_movement_id": "x1"}},
		{"visitor", "POST", "visitors", map[string]any{"student_id": env.students["s1"], "visitor_name": "A", "visit_date": "2030-01-01", "purpose": "visit"}},
		{"roll-call", "POST", "roll-calls", map[string]any{"building_id": boys.building, "roll_call_date": "2030-01-01", "session": "night"}},
	} {
		mustStatus(t, env.do(t, c.method, "/api/v1/hostel/"+c.path, c.body, hers, c.method != "GET"), http.StatusNotFound, "girls' warden: "+c.name)
	}
	mustStatus(t, env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/approve", map[string]any{}, his, true), http.StatusOK, "boys' warden approves")

	closed := map[string]any{"status": "inactive"}
	mustStatus(t, env.do(t, http.MethodPatch, "/api/v1/hostel/buildings/"+boys.building, closed, admin, true), http.StatusConflict, "close an occupied hostel")
	mustStatus(t, env.do(t, http.MethodPatch, "/api/v1/hostel/buildings/"+girls.ID, closed, admin, true), http.StatusOK, "close an empty hostel")
}
