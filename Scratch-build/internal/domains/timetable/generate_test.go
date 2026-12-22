package timetable

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func weekRequest(lessons []TimetableLesson) TimetableGenerateRequest {
	return TimetableGenerateRequest{
		Days: []int{1, 2, 3, 4, 5},
		Periods: []TimetablePeriod{
			{"09:00", "09:45"}, {"09:45", "10:30"}, {"10:45", "11:30"},
			{"11:30", "12:15"}, {"13:00", "13:45"}, {"13:45", "14:30"},
		},
		Lessons: lessons,
	}
}

// assertNoClash checks the promise the planner makes.
func assertNoClash(t *testing.T, slots []TimetablePlannedSlot, fixed []TimetableSlot) {
	t.Helper()
	used := map[string]bool{}
	take := func(day int, at, kind, id string) {
		if id == "" {
			return
		}
		key := fmt.Sprint(day, at, kind, id)
		if used[key] {
			t.Errorf("%s %s is used twice on day %d at %s", kind, id, day, at)
		}
		used[key] = true
	}
	for _, f := range fixed {
		take(f.DayOfWeek, f.StartsAt, "teacher", f.StaffUserID)
		take(f.DayOfWeek, f.StartsAt, "room", f.Room)
	}
	for _, p := range slots {
		take(p.DayOfWeek, p.StartsAt, "teacher", p.StaffUserID)
		take(p.DayOfWeek, p.StartsAt, "class", p.StructureID)
		take(p.DayOfWeek, p.StartsAt, "room", p.Room)
	}
}

// Ten full classes of thirty lessons share teachers who each teach
// one subject to five classes: every class has no spare period.
func TestPlanFillsAFullSchoolWithoutClashes(t *testing.T) {
	var lessons []TimetableLesson
	for c := 0; c < 10; c++ {
		for s := 0; s < 6; s++ {
			lessons = append(lessons, TimetableLesson{
				StructureID: fmt.Sprint("class", c), SubjectID: fmt.Sprint("subject", s),
				StaffUserID: fmt.Sprint("teacher", s, c/5), Room: fmt.Sprint("room", c), PerWeek: 5,
			})
		}
	}
	for arrangement := 0; arrangement < 5; arrangement++ {
		req := weekRequest(lessons)
		req.Arrangement = arrangement
		slots, unplaced := plan(req, nil)
		if len(slots) != 300 || len(unplaced) != 0 {
			t.Fatalf("arrangement %d placed %d of 300, left %v", arrangement, len(slots), unplaced)
		}
		assertNoClash(t, slots, nil)
		perDay := map[string]int{}
		for _, p := range slots {
			key := fmt.Sprint(p.StructureID, p.SubjectID, p.DayOfWeek)
			if perDay[key]++; perDay[key] > 2 {
				t.Errorf("%s has a subject %d times in one day", key, perDay[key])
			}
		}
	}
}

func TestPlanKeepsClearOfFixedSlotsAndReportsWhatDoesNotFit(t *testing.T) {
	fixed := []TimetableSlot{}
	for d := 1; d <= 5; d++ {
		// Overlaps the first two periods without matching either.
		fixed = append(fixed, TimetableSlot{StructureID: "other", StaffUserID: "t1", DayOfWeek: d, StartsAt: "09:30", EndsAt: "10:00"})
	}
	req := weekRequest([]TimetableLesson{{StructureID: "c1", SubjectID: "s1", StaffUserID: "t1", PerWeek: 25}})
	slots, unplaced := plan(req, fixed)
	if len(slots) != 20 || len(unplaced) != 1 || unplaced[0].PerWeek != 5 {
		t.Fatalf("placed %d, unplaced %v; want 20 placed and 5 left over", len(slots), unplaced)
	}
	for _, p := range slots {
		if p.StartsAt < "10:00" {
			t.Errorf("lesson at %s overlaps the teacher's fixed slot", p.StartsAt)
		}
	}
	assertNoClash(t, slots, fixed)
}

func TestGeneratePreviewsThenSaves(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	admin := env.login(t, env.adminAEmail)
	year, class, maths, art := newUUID(), newUUID(), newUUID(), newUUID()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := env.svc.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO academic_years (id, tenant_id, name, starts_on, ends_on) VALUES ($1, $2, 'Y', current_date - 10, current_date + 10)`, year, env.tenantA)
	exec(`INSERT INTO academic_structures (id, tenant_id, kind, name, code, academic_year_id) VALUES ($1, $2, 'section', 'C', $3, $4)`, class, env.tenantA, class, year)
	for _, s := range []string{maths, art} {
		exec(`INSERT INTO subjects (id, tenant_id, name, code, structure_id) VALUES ($1, $2, 'S', $3, $4)`, s, env.tenantA, s, class)
	}
	body := map[string]any{
		"academic_year_id": year, "days": []int{1, 2},
		"periods": []map[string]string{{"starts_at": "09:00", "ends_at": "09:45"}, {"starts_at": "10:00", "ends_at": "10:45"}},
		"lessons": []map[string]any{
			{"structure_id": class, "subject_id": maths, "staff_user_id": env.teacherA.ID, "per_week": 2},
			{"structure_id": class, "subject_id": art, "staff_user_id": env.teacherA.ID, "per_week": 1},
		},
	}
	count := func() (n int) {
		_ = env.svc.pool.QueryRow(ctx, `SELECT count(*) FROM timetable_slots WHERE structure_id = $1`, class).Scan(&n)
		return n
	}
	post := func(c *client, want int) TimetableGenerateResponse {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/timetable/generate", body, c, true)
		if res.Code != want {
			t.Fatalf("generate = %d %s, want %d", res.Code, res.Body.String(), want)
		}
		var out TimetableGenerateResponse
		_ = json.Unmarshal(res.Body.Bytes(), &out)
		return out
	}

	if out := post(admin, 200); len(out.Data) != 3 || out.Saved || count() != 0 {
		t.Fatalf("preview = %+v with %d rows saved, want 3 planned and none saved", out, count())
	}
	body["save"] = true
	if out := post(admin, 200); !out.Saved || count() != 3 {
		t.Fatalf("save left %d rows, want 3", count())
	}
	var before, after string
	ids := `SELECT string_agg(id::text, ',' ORDER BY id) FROM timetable_slots WHERE structure_id = $1`
	_ = env.svc.pool.QueryRow(ctx, ids, class).Scan(&before)
	post(admin, 200)
	_ = env.svc.pool.QueryRow(ctx, ids, class).Scan(&after)
	if before != after {
		t.Error("saving the same plan again replaced its slots, want them kept")
	}

	res := env.do(t, http.MethodGet, "/api/v1/timetable/setup", nil, admin, false)
	var setup TimetableSetupResponse
	_ = json.Unmarshal(res.Body.Bytes(), &setup)
	found := false
	for _, l := range setup.Lessons {
		found = found || (l.SubjectID == maths && l.PerWeek == 2 && l.StaffUserID == env.teacherA.ID)
	}
	if res.Code != 200 || setup.AcademicYearID != year || !found {
		t.Fatalf("setup = %d %s, want the saved lessons back", res.Code, res.Body.String())
	}

	// Five lessons cannot fit four periods: refused, and nothing lost.
	body["lessons"].([]map[string]any)[0]["per_week"] = 4
	post(admin, 409)
	if count() != 3 {
		t.Errorf("a refused save left %d rows, want the 3 there before", count())
	}
	// Another school's class, and a teacher's own session, are refused.
	body["lessons"].([]map[string]any)[0]["structure_id"] = newUUID()
	post(admin, 400)
	post(env.login(t, env.teacherAEmail), 403)
}
