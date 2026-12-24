package timetable

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// fixedScope stands in for the students domain, whose own tests
// cover which children a parent is linked to.
type fixedScope struct{ ids []string }

func (f fixedScope) VisibleStudentIDs(_ context.Context, _ string, auth *identity.AuthContext) ([]string, bool, error) {
	return f.ids, identity.MembershipIsOwnScoped(*auth.ActiveMembership), nil
}

func TestStudentTimetable(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := env.svc.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	year, class, other, subject := newUUID(), newUUID(), newUUID(), newUUID()
	mine, notMine := newUUID(), newUUID()
	exec(`INSERT INTO academic_years (id, tenant_id, name, starts_on, ends_on) VALUES ($1, $2, '2026-27', '2026-06-01', '2027-04-30')`, year, env.tenantA)
	for id, name := range map[string]string{class: "Grade 7-A", other: "Grade 8-A"} {
		exec(`INSERT INTO academic_structures (id, tenant_id, kind, name, code, academic_year_id) VALUES ($1, $2, 'section', $3, $3, $4)`, id, env.tenantA, name, year)
	}
	exec(`INSERT INTO subjects (id, tenant_id, name, code) VALUES ($1, $2, 'Science', 'SCI')`, subject, env.tenantA)
	for id, s := range map[string]string{mine: class, notMine: other} {
		exec(`INSERT INTO students (id, tenant_id, admission_number, first_name, last_name, date_of_birth, structure_id, academic_year_id)
			VALUES ($1, $2, $3, 'A', 'B', '2014-01-01', $4, $5)`, id, env.tenantA, id[:8], s, year)
	}
	admin := env.login(t, env.adminAEmail)
	slot := func(structure string, day int, starts, ends, room string) TimetableSlot {
		body := slotBody(structure, subject, env.teacherA.ID, day, starts, ends, room)
		body["academic_year_id"] = year
		return env.createSlot(t, admin, body)
	}
	slot(class, 2, "09:00", "09:45", "Lab 1")
	slot(class, 1, "10:00", "10:45", "Room 7")
	gone := slot(class, 1, "09:00", "09:45", "Room 7")
	slot(other, 3, "09:00", "09:45", "Room 8")
	if res := env.do(t, http.MethodDelete, "/api/v1/timetable/slots/"+gone.ID, nil, admin, true); res.Code >= 300 {
		t.Fatalf("cancel slot = %d: %s", res.Code, res.Body.String())
	}

	email := "parent-tt-" + ids.New()[:8] + "@example.test"
	seedUser(t, env.identitySvc, email, env.tenantA, []identity.RoleAssignment{{Role: "parent", ScopeType: "tenant", ScopeID: env.tenantA}})
	parent := env.login(t, email)
	path := "/api/v1/timetable/students/"

	if res := env.do(t, http.MethodGet, path+mine, nil, parent, false); res.Code != http.StatusServiceUnavailable {
		t.Fatalf("without a scope = %d, want 503", res.Code)
	}
	env.svc.WithStudentScope(fixedScope{ids: []string{mine}})

	res := env.do(t, http.MethodGet, path+mine, nil, parent, false)
	if res.Code != http.StatusOK {
		t.Fatalf("own child = %d: %s", res.Code, res.Body.String())
	}
	var got StudentTimetableResponse
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ClassName != "Grade 7-A" || len(got.Data) != 2 || got.Data[0].DayOfWeek != 1 ||
		got.Data[0].StartsAt != "10:00" || got.Data[1].SubjectName != "Science" ||
		got.Data[1].TeacherName != "Test User" || got.Data[1].Room != "Lab 1" {
		t.Fatalf("timetable = %+v", got)
	}

	for name, id := range map[string]string{"another child": notMine, "unknown": newUUID(), "bad id": "x"} {
		if res := env.do(t, http.MethodGet, path+id, nil, parent, false); res.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", name, res.Code)
		}
	}
	if res := env.do(t, http.MethodGet, path+mine, nil, nil, false); res.Code != http.StatusUnauthorized {
		t.Errorf("signed out = %d, want 401", res.Code)
	}
	// Staff of another school never reach this one's students.
	if res := env.do(t, http.MethodGet, path+mine, nil, env.login(t, env.teacherBEmail), false); res.Code != http.StatusNotFound {
		t.Errorf("other school = %d, want 404", res.Code)
	}
	// The whole-school list stays closed to parents.
	if res := env.do(t, http.MethodGet, "/api/v1/timetable", nil, parent, false); res.Code != http.StatusForbidden {
		t.Errorf("school timetable = %d, want 403", res.Code)
	}
}
