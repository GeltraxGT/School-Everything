package hostel

import (
	"net/http"
	"slices"
	"testing"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
)

// From a parent's request to a bed, a move and leaving; and each
// person sees only their own part of it.
func TestAllotmentFlow(t *testing.T) {
	env := newTestEnv(t)
	stu := students.NewService(env.db)
	env.svc.WithStudentScope(stu)
	admin := env.login(t, "admin-a@example.test")
	house := func(name, kind string) string {
		res := env.do(t, http.MethodPost, "/api/v1/hostel/buildings", map[string]any{"name": name, "building_type": kind, "floors": 1, "rooms_per_floor": 2, "beds_per_room": 1}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create hostel")
		var b HostelBuilding
		mustDecode(t, res, &b)
		return b.ID
	}
	girls, boys := house("Girls", "girls"), house("Boys", "boys")
	person := func(email string, roles ...identity.RoleAssignment) (*client, *identity.AuthContext) {
		u, err := env.identity.CreateUser(t.Context(), email, "test-only-password", "Person")
		if err != nil {
			t.Fatal(err)
		}
		m, err := env.identity.CreateMembership(t.Context(), u.ID, env.tenantA, roles, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		env.users[email] = u.ID
		return env.login(t, email), &identity.AuthContext{User: *u, ActiveMembership: m}
	}
	of := func(role, scope, id string) identity.RoleAssignment {
		return identity.RoleAssignment{Role: role, ScopeType: scope, ScopeID: id}
	}
	parent, _ := person("mum@example.test", of("parent", "tenant", env.tenantA))
	// The girls' warden is also a parent, which must not widen the job.
	warden, wardenAuth := person("girls@example.test", of("hostel_warden", "hostel_building", girls), of("parent", "tenant", env.tenantA))
	other, _ := person("boys@example.test", of("hostel_warden", "hostel_building", boys))
	child, stranger := env.students["s1"], env.students["s2"]
	if _, err := env.db.Pool().Exec(t.Context(), `WITH g AS (INSERT INTO guardians (tenant_id, user_id, first_name, last_name) VALUES ($1, $2, 'Mum', 'One') RETURNING id)
		INSERT INTO guardian_relationships (tenant_id, student_id, guardian_id, relationship_type) SELECT $1, $3, id, 'mother' FROM g`, env.tenantA, env.users["mum@example.test"], child); err != nil {
		t.Fatal(err)
	}

	bedMap := func(c *client) HostelBedMapResponse {
		res := env.do(t, http.MethodGet, "/api/v1/hostel/beds", nil, c, false)
		mustStatus(t, res, http.StatusOK, "bed map")
		var out HostelBedMapResponse
		mustDecode(t, res, &out)
		return out
	}
	residency := func(id string) (v string) {
		if err := env.db.Pool().QueryRow(t.Context(), `SELECT residency FROM students WHERE id = $1`, id).Scan(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	sees := func(id string) bool {
		ids, limited, err := stu.VisibleStudentIDs(t.Context(), env.tenantA, wardenAuth)
		if err != nil || !limited {
			t.Fatalf("a warden of one hostel must be limited: %v %v", limited, err)
		}
		return slices.Contains(ids, id)
	}

	apply := func(c *client, student string) (int, HostelApplication) {
		res := env.do(t, http.MethodPost, "/api/v1/hostel/applications", map[string]any{"student_id": student, "academic_year_id": env.yearA, "building_id": girls}, c, true)
		var a HostelApplication
		if res.Code == http.StatusCreated {
			mustDecode(t, res, &a)
		}
		return res.Code, a
	}
	for who, c := range map[string]*client{"parent": parent, "warden": warden} {
		if code, _ := apply(c, stranger); code != http.StatusNotFound {
			t.Fatalf("%s applying for someone else's child = %d, want 404", who, code)
		}
	}
	if sees(child) {
		t.Fatal("the warden must not see a student who never asked for the hostel")
	}
	code, app := apply(parent, child)
	if code != http.StatusCreated || !sees(child) {
		t.Fatalf("apply = %d, warden sees applicant = %v", code, sees(child))
	}
	_, strangerApp := apply(admin, stranger)
	mustStatus(t, env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+strangerApp.ID+"/withdraw", nil, parent, true), http.StatusNotFound, "withdraw another family's request")
	mustStatus(t, env.do(t, http.MethodGet, "/api/v1/hostel/beds", nil, parent, false), http.StatusForbidden, "parent reads the bed map")

	mustStatus(t, env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+app.ID+"/approve", map[string]any{}, warden, true), http.StatusOK, "accept")
	m := bedMap(warden)
	if len(m.Beds) != 2 || len(m.Waiting) != 1 || m.Waiting[0].StudentID != child || len(bedMap(other).Waiting) != 0 {
		t.Fatalf("after accepting: %+v", m)
	}
	allot := func(c *client, student, bed string, direct bool) (int, HostelAllocation) {
		res := env.do(t, http.MethodPost, "/api/v1/hostel/allocations", map[string]any{"student_id": student, "bed_id": bed, "academic_year_id": env.yearA, "direct": direct}, c, true)
		var a HostelAllocation
		if res.Code == http.StatusCreated {
			mustDecode(t, res, &a)
		}
		return res.Code, a
	}
	code, stay := allot(warden, child, m.Beds[0].BedID, false)
	if code != http.StatusCreated || residency(child) != "hosteller" {
		t.Fatalf("allot = %d, residency %s", code, residency(child))
	}
	if code, _ := allot(warden, child, m.Beds[1].BedID, false); code != http.StatusConflict {
		t.Fatalf("a second bed for the same student = %d, want 409", code)
	}
	m = bedMap(warden)
	if len(m.Waiting) != 0 || m.Beds[0].StudentID == nil || *m.Beds[0].StudentID != child {
		t.Fatalf("after allotting: %+v", m)
	}
	res := env.do(t, http.MethodGet, "/api/v1/hostel/family", nil, parent, false)
	mustStatus(t, res, http.StatusOK, "family")
	var fam HostelFamilyResponse
	mustDecode(t, res, &fam)
	if len(fam.Children) != 1 || fam.Children[0].RoomNumber == nil || *fam.Children[0].RoomNumber != "101" || len(fam.Hostels) != 2 {
		t.Fatalf("family = %+v", fam)
	}

	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+stay.ID+"/transfer", map[string]any{"to_bed_id": m.Beds[1].BedID}, warden, true)
	mustStatus(t, res, http.StatusOK, "move")
	mustDecode(t, res, &stay)
	mustStatus(t, env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+stay.ID+"/vacate", nil, warden, true), http.StatusOK, "leave")
	m = bedMap(warden)
	if len(m.Waiting) != 0 || m.Beds[0].Status != "available" || m.Beds[1].Status != "available" || residency(child) != "day_scholar" {
		t.Fatalf("after leaving: %+v, residency %s", m, residency(child))
	}

	if code, _ := apply(parent, child); code != http.StatusCreated {
		t.Fatalf("asking again after leaving = %d, want 201", code)
	}

	// The office can give a bed without a request; a warden cannot.
	s3 := env.students["s3"]
	if code, _ := allot(warden, s3, m.Beds[0].BedID, true); code != http.StatusForbidden {
		t.Fatalf("warden direct allot = %d, want 403", code)
	}
	if code, _ := allot(admin, s3, m.Beds[0].BedID, true); code != http.StatusCreated {
		t.Fatalf("admin direct allot = %d, want 201", code)
	}
	if code, _ := allot(admin, stranger, bedMap(warden).Beds[1].BedID, true); code != http.StatusCreated {
		t.Fatalf("admin allots an open request = %d, want 201", code)
	}
	mustStatus(t, env.do(t, http.MethodPatch, "/api/v1/hostel/buildings/"+boys, map[string]any{"status": "inactive"}, admin, true), http.StatusOK, "close")
	if len(bedMap(other).Beds) != 0 {
		t.Fatal("a closed hostel must offer no beds")
	}
}
