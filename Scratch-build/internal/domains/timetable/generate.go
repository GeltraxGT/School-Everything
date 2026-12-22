// Automatic timetable creation. Setup returns what the planner needs
// (teachers, and each class's lessons as they stand); Generate places
// a week of lessons with no class, teacher or room clash, and saves
// it only when asked and only when every lesson fits.
package timetable

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
)

// maxGeneratedLessons bounds one request (about 25 full classes).
const maxGeneratedLessons = 1000

// TimetableTeacher is one person who can be given lessons.
type TimetableTeacher struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// TimetableLesson is one subject of one class: who teaches it, where,
// and how many times a week.
type TimetableLesson struct {
	StructureID string `json:"structure_id"`
	SubjectID   string `json:"subject_id"`
	StaffUserID string `json:"staff_user_id"`
	Room        string `json:"room,omitempty"`
	PerWeek     int    `json:"per_week"`
}

// TimetableSetupResponse is the GET /timetable/setup shape. In it a
// lesson with per_week 0 has no slots yet, and staff_user_id is empty
// when nobody is known to teach it.
type TimetableSetupResponse struct {
	AcademicYearID string             `json:"academic_year_id"`
	Teachers       []TimetableTeacher `json:"teachers"`
	Lessons        []TimetableLesson  `json:"lessons"`
}

// TimetablePeriod is one lesson time in the school day.
type TimetablePeriod struct {
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
}

// TimetableGenerateRequest is the POST /timetable/generate body.
// Every class named in lessons is planned as a whole: with save true
// its current slots in the academic year are replaced.
type TimetableGenerateRequest struct {
	AcademicYearID string            `json:"academic_year_id"`
	Days           []int             `json:"days"`
	Periods        []TimetablePeriod `json:"periods"`
	Lessons        []TimetableLesson `json:"lessons"`
	Arrangement    int               `json:"arrangement,omitempty"`
	Save           bool              `json:"save,omitempty"`
}

// TimetablePlannedSlot is one placed lesson.
type TimetablePlannedSlot struct {
	StructureID string `json:"structure_id"`
	SubjectID   string `json:"subject_id"`
	StaffUserID string `json:"staff_user_id"`
	Room        string `json:"room"`
	DayOfWeek   int    `json:"day_of_week"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
}

// TimetableGenerateResponse carries the plan. Unplaced lists lessons
// that found no free time, with per_week as the number left over.
type TimetableGenerateResponse struct {
	Data     []TimetablePlannedSlot `json:"data"`
	Unplaced []TimetableLesson      `json:"unplaced"`
	Saved    bool                   `json:"saved"`
}

// Setup returns the planner's starting point for the session tenant.
// ponytail: reads academics and identity tables directly, as analytics
// does; move behind their services if those modules ever split out.
func (s *Service) Setup(ctx context.Context, auth *identity.AuthContext) (*TimetableSetupResponse, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return nil, err
	}
	out := &TimetableSetupResponse{Teachers: []TimetableTeacher{}, Lessons: []TimetableLesson{}}
	err = s.pool.QueryRow(ctx,
		`SELECT id::text FROM academic_years WHERE tenant_id = $1
		 ORDER BY (current_date BETWEEN starts_on AND ends_on) DESC, starts_on DESC LIMIT 1`, tenant).Scan(&out.AcademicYearID)
	if err != nil && err != pgx.ErrNoRows {
		return nil, fmt.Errorf("timetable: setup year: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`SELECT u.id::text, u.display_name FROM users u
		 JOIN user_tenant_memberships m ON m.user_id = u.id AND m.tenant_id = $1 AND m.status = 'active'
		 WHERE m.roles @> '[{"role": "teacher"}]' OR m.roles @> '[{"role": "class_teacher"}]'
			OR EXISTS (SELECT 1 FROM faculty_assignments f WHERE f.tenant_id = $1 AND f.staff_user_id = u.id AND f.status = 'active')
			OR EXISTS (SELECT 1 FROM timetable_slots t WHERE t.tenant_id = $1 AND t.staff_user_id = u.id)
		 ORDER BY u.display_name, u.id`, tenant)
	if err != nil {
		return nil, fmt.Errorf("timetable: setup teachers: %w", err)
	}
	out.Teachers, err = pgx.AppendRows(out.Teachers, rows, func(row pgx.CollectableRow) (TimetableTeacher, error) {
		var t TimetableTeacher
		return t, row.Scan(&t.ID, &t.Name)
	})
	if err != nil {
		return nil, fmt.Errorf("timetable: setup teachers: %w", err)
	}
	// Teacher and room come from the subject's own slots (the most used
	// pair), then from its faculty assignment; a new subject takes the
	// room its class already uses.
	rows, err = s.pool.Query(ctx,
		`SELECT sub.structure_id::text, sub.id::text,
			COALESCE(cur.staff, fa.staff, ''), COALESCE(cur.room, home.room, ''), COALESCE(cnt.n, 0)
		 FROM subjects sub
		 JOIN academic_structures st ON st.id = sub.structure_id AND st.tenant_id = sub.tenant_id AND st.status = 'active'
		 LEFT JOIN LATERAL (
			SELECT staff_user_id::text AS staff, room FROM timetable_slots
			 WHERE tenant_id = sub.tenant_id AND structure_id = sub.structure_id AND subject_id = sub.id AND status <> 'cancelled'
			 GROUP BY 1, 2 ORDER BY count(*) DESC, 1, 2 LIMIT 1) cur ON true
		 LEFT JOIN LATERAL (
			SELECT count(*)::int AS n FROM timetable_slots
			 WHERE tenant_id = sub.tenant_id AND structure_id = sub.structure_id AND subject_id = sub.id AND status <> 'cancelled') cnt ON true
		 LEFT JOIN LATERAL (
			SELECT staff_user_id::text AS staff FROM faculty_assignments
			 WHERE tenant_id = sub.tenant_id AND structure_id = sub.structure_id AND subject_id = sub.id AND status = 'active'
			 ORDER BY (role = 'teacher') DESC, created_at LIMIT 1) fa ON true
		 LEFT JOIN LATERAL (
			SELECT room FROM timetable_slots
			 WHERE tenant_id = sub.tenant_id AND structure_id = sub.structure_id AND room <> ''
			 GROUP BY 1 ORDER BY count(*) DESC, 1 LIMIT 1) home ON true
		 WHERE sub.tenant_id = $1 AND sub.status = 'active'
		 ORDER BY st.name, sub.name, sub.id`, tenant)
	if err != nil {
		return nil, fmt.Errorf("timetable: setup lessons: %w", err)
	}
	out.Lessons, err = pgx.AppendRows(out.Lessons, rows, func(row pgx.CollectableRow) (TimetableLesson, error) {
		var l TimetableLesson
		return l, row.Scan(&l.StructureID, &l.SubjectID, &l.StaffUserID, &l.Room, &l.PerWeek)
	})
	if err != nil {
		return nil, fmt.Errorf("timetable: setup lessons: %w", err)
	}
	return out, nil
}

func validateGenerate(req *TimetableGenerateRequest) error {
	bad := func(msg string) error { return errTimetable("timetable.validation_failed", 400, msg) }
	if !validUUID(req.AcademicYearID) {
		return bad("academic_year_id must be a UUID")
	}
	if len(req.Days) == 0 || len(req.Periods) == 0 || len(req.Periods) > 16 || len(req.Lessons) == 0 {
		return bad("Choose at least one day, one lesson time and one subject.")
	}
	sort.Ints(req.Days)
	for i, d := range req.Days {
		if d < 1 || d > 7 || (i > 0 && req.Days[i-1] == d) {
			return bad("days must be different numbers from 1 to 7")
		}
	}
	sort.Slice(req.Periods, func(i, j int) bool { return req.Periods[i].StartsAt < req.Periods[j].StartsAt })
	for i, p := range req.Periods {
		if err := validateSlotTimes(1, p.StartsAt, p.EndsAt); err != nil {
			return bad("Each lesson time must start before it ends.")
		}
		if i > 0 && p.StartsAt < req.Periods[i-1].EndsAt {
			return bad("Lesson times overlap: " + req.Periods[i-1].EndsAt + " and " + p.StartsAt + ".")
		}
	}
	total := 0
	for _, l := range req.Lessons {
		if !validUUID(l.StructureID) || !validUUID(l.SubjectID) || !validUUID(l.StaffUserID) {
			return bad("Every subject needs a class and a teacher.")
		}
		if l.PerWeek < 1 || l.PerWeek > len(req.Days)*len(req.Periods) {
			return bad("Lessons a week must be between 1 and the number of lesson times in the week.")
		}
		if len(l.Room) > 64 {
			return bad("room must be at most 64 characters")
		}
		total += l.PerWeek
	}
	if total > maxGeneratedLessons {
		return bad(fmt.Sprintf("Plan at most %d lessons at once.", maxGeneratedLessons))
	}
	return nil
}

// checkOwned refuses ids that are not this tenant's.
func checkOwned(ctx context.Context, q querier, tenant string, req TimetableGenerateRequest) error {
	pick := func(f func(TimetableLesson) string) []string {
		seen, out := map[string]bool{}, []string{}
		for _, l := range req.Lessons {
			if id := f(l); !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
		return out
	}
	for _, c := range []struct {
		what, sql string
		ids       []string
	}{
		{"academic year", `SELECT count(*) FROM academic_years WHERE tenant_id = $1 AND id = ANY($2::uuid[])`, []string{req.AcademicYearID}},
		{"class", `SELECT count(*) FROM academic_structures WHERE tenant_id = $1 AND id = ANY($2::uuid[])`, pick(func(l TimetableLesson) string { return l.StructureID })},
		{"subject", `SELECT count(*) FROM subjects WHERE tenant_id = $1 AND id = ANY($2::uuid[])`, pick(func(l TimetableLesson) string { return l.SubjectID })},
		{"teacher", `SELECT count(DISTINCT user_id) FROM user_tenant_memberships WHERE tenant_id = $1 AND status = 'active' AND user_id = ANY($2::uuid[])`, pick(func(l TimetableLesson) string { return l.StaffUserID })},
	} {
		var n int
		if err := q.QueryRow(ctx, c.sql, tenant, c.ids).Scan(&n); err != nil {
			return fmt.Errorf("timetable: check %s: %w", c.what, err)
		}
		if n != len(c.ids) {
			return errTimetable("timetable.validation_failed", 400, "A "+c.what+" in this plan does not belong to this school.")
		}
	}
	return nil
}

// Generate plans the week and, with Save, writes it in one
// transaction. Slots that come out unchanged keep their row, so their
// attendance links and substitutions survive.
func (s *Service) Generate(ctx context.Context, auth *identity.AuthContext, req TimetableGenerateRequest, correlationID string) (*TimetableGenerateResponse, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return nil, err
	}
	if err := validateGenerate(&req); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("timetable: begin generate tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if req.Save {
		// Two plans saved at once could each miss the other's slots.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('timetable:' || $1))`, tenant); err != nil {
			return nil, fmt.Errorf("timetable: lock generate: %w", err)
		}
	}
	if err := checkOwned(ctx, tx, tenant, req); err != nil {
		return nil, err
	}
	planned := map[string]bool{}
	for _, l := range req.Lessons {
		planned[l.StructureID] = true
	}
	rows, err := tx.Query(ctx, `SELECT `+slotColumns+` FROM timetable_slots WHERE tenant_id = $1`, tenant)
	if err != nil {
		return nil, fmt.Errorf("timetable: load slots: %w", err)
	}
	all, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (TimetableSlot, error) { return scanSlot(row) })
	if err != nil {
		return nil, fmt.Errorf("timetable: load slots: %w", err)
	}
	var replaced, fixed []TimetableSlot
	for _, slot := range all {
		if planned[slot.StructureID] && slot.AcademicYearID == req.AcademicYearID {
			replaced = append(replaced, slot)
		} else if slot.Status != "cancelled" {
			fixed = append(fixed, slot)
		}
	}
	slots, unplaced := plan(req, fixed)
	out := &TimetableGenerateResponse{Data: slots, Unplaced: unplaced}
	if !req.Save {
		return out, nil
	}
	if len(unplaced) > 0 {
		return nil, errTimetable("timetable.conflict", 409, "Some lessons do not fit, so nothing was saved. Lower the lessons a week, add lesson times or choose another teacher.")
	}
	if err := savePlan(ctx, tx, tenant, auth.User.ID, correlationID, req.AcademicYearID, slots, replaced); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("timetable: commit generate tx: %w", err)
	}
	out.Saved = true
	return out, nil
}

func savePlan(ctx context.Context, tx pgx.Tx, tenant, actor, correlationID, yearID string, slots []TimetablePlannedSlot, replaced []TimetableSlot) error {
	now := time.Now().UTC()
	event := func(kind string, data map[string]any) error {
		return appendEventTx(ctx, tx, events.Event{
			EventID: uuidString(), EventType: kind, EventVersion: 1,
			TenantID: tenant, OccurredAt: now, CorrelationID: correlationID, Data: data,
		})
	}
	wanted := map[TimetablePlannedSlot]bool{}
	for _, p := range slots {
		wanted[p] = true
	}
	for _, old := range replaced {
		key := TimetablePlannedSlot{old.StructureID, old.SubjectID, old.StaffUserID, old.Room, old.DayOfWeek, old.StartsAt, old.EndsAt}
		if old.Status == "scheduled" && wanted[key] {
			delete(wanted, key)
			continue
		}
		if _, err := tx.Exec(ctx, `DELETE FROM timetable_slots WHERE tenant_id = $1 AND id = $2`, tenant, old.ID); err != nil {
			return fmt.Errorf("timetable: replace slot: %w", err)
		}
		if err := event("timetable.slot.changed", map[string]any{
			"slot_id": old.ID, "structure_id": old.StructureID, "change": "deleted", "actor_user_id": actor,
		}); err != nil {
			return err
		}
	}
	for _, p := range slots {
		if !wanted[p] {
			continue
		}
		id := uuidString()
		if _, err := tx.Exec(ctx,
			`INSERT INTO timetable_slots
				(id, tenant_id, structure_id, subject_id, staff_user_id, day_of_week, starts_at, ends_at, room, status,
				 academic_year_id, created_at, updated_at, created_by_user_id, updated_by_user_id)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'scheduled', $10, $11, $11, $12, $12)`,
			id, tenant, p.StructureID, p.SubjectID, p.StaffUserID, p.DayOfWeek, p.StartsAt, p.EndsAt, p.Room, yearID, now, actor); err != nil {
			return fmt.Errorf("timetable: insert planned slot: %w", err)
		}
		if err := event("timetable.slot.created", map[string]any{
			"slot_id": id, "structure_id": p.StructureID, "subject_id": p.SubjectID, "staff_user_id": p.StaffUserID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// plan places every lesson on the day and period grid around the
// fixed slots. It is a repair search: put the next lesson in its
// cheapest place, push out whatever clashes, and place that again. A
// lesson pushed out often costs more to push, so the search moves on
// instead of going round. The same request gives the same week;
// Arrangement picks another.
// ponytail: a bounded heuristic, not a proof. A plan that only just
// fits can come back with lessons left over; a constraint solver is
// the upgrade if schools hit that.
func plan(req TimetableGenerateRequest, fixed []TimetableSlot) ([]TimetablePlannedSlot, []TimetableLesson) {
	nP := len(req.Periods)
	nSlots := len(req.Days) * nP
	load := map[string]int{}
	var units []int // one entry per weekly lesson: index into req.Lessons
	for i, l := range req.Lessons {
		load[l.StaffUserID] += l.PerWeek
		load[l.StructureID] += l.PerWeek
		for n := 0; n < l.PerWeek; n++ {
			units = append(units, i)
		}
	}
	clash := func(a TimetableLesson, structure, staff, room string) bool {
		return a.StructureID == structure || a.StaffUserID == staff || (a.Room != "" && a.Room == room)
	}
	blocked := make([][]bool, len(req.Lessons))
	for i, l := range req.Lessons {
		blocked[i] = make([]bool, nSlots)
		for at := range blocked[i] {
			day, p := req.Days[at/nP], req.Periods[at%nP]
			for _, f := range fixed {
				if f.DayOfWeek == day && f.StartsAt < p.EndsAt && f.EndsAt > p.StartsAt && clash(l, f.StructureID, f.StaffUserID, f.Room) {
					blocked[i][at] = true
					break
				}
			}
		}
	}

	rng := rand.New(rand.NewSource(int64(req.Arrangement) + 1))
	queue := rng.Perm(len(units))
	sort.SliceStable(queue, func(i, j int) bool {
		a, b := req.Lessons[units[queue[i]]], req.Lessons[units[queue[j]]]
		return load[a.StaffUserID]+load[a.StructureID] > load[b.StaffUserID]+load[b.StructureID]
	})
	where := make([]int, len(units))
	for i := range where {
		where[i] = -1
	}
	at := make([][]int, nSlots)
	pushed := make([]int, len(units))
	type subjectDay struct{ lesson, day int }
	sameDay := map[subjectDay]int{}
	best, bestLeft := append([]int(nil), where...), len(units)+1

	for step := 0; len(queue) > 0 && step < 5000+60*len(units); step++ {
		u := queue[0]
		queue = queue[1:]
		li := units[u]
		l := req.Lessons[li]
		perDay := (l.PerWeek + len(req.Days) - 1) / len(req.Days)
		choice, choiceCost := -1, 0
		for slot := 0; slot < nSlots; slot++ {
			if blocked[li][slot] {
				continue
			}
			// Earlier periods first, so days have no holes; the same
			// subject twice in a day only when the count demands it.
			cost := (slot%nP)*4 + rng.Intn(4)
			if n := sameDay[subjectDay{li, slot / nP}]; n >= perDay {
				cost += 150
			} else {
				cost += n * 20
			}
			for _, o := range at[slot] {
				if ol := req.Lessons[units[o]]; clash(l, ol.StructureID, ol.StaffUserID, ol.Room) {
					cost += 60 + 15*pushed[o]
				}
			}
			if choice < 0 || cost < choiceCost {
				choice, choiceCost = slot, cost
			}
		}
		if choice < 0 {
			continue // no free time at all; stays unplaced
		}
		keep := at[choice][:0]
		for _, o := range at[choice] {
			ol := req.Lessons[units[o]]
			if clash(l, ol.StructureID, ol.StaffUserID, ol.Room) {
				where[o] = -1
				pushed[o]++
				sameDay[subjectDay{units[o], choice / nP}]--
				queue = append(queue, o)
			} else {
				keep = append(keep, o)
			}
		}
		at[choice] = append(keep, u)
		where[u] = choice
		sameDay[subjectDay{li, choice / nP}]++
		if left := len(queue); left < bestLeft {
			bestLeft = left
			copy(best, where)
		}
	}

	slots := []TimetablePlannedSlot{}
	left := make([]int, len(req.Lessons))
	for u, li := range units {
		if best[u] < 0 {
			left[li]++
			continue
		}
		l, p := req.Lessons[li], req.Periods[best[u]%nP]
		slots = append(slots, TimetablePlannedSlot{l.StructureID, l.SubjectID, l.StaffUserID, l.Room, req.Days[best[u]/nP], p.StartsAt, p.EndsAt})
	}
	sort.Slice(slots, func(i, j int) bool {
		a, b := slots[i], slots[j]
		if a.StructureID != b.StructureID {
			return a.StructureID < b.StructureID
		}
		if a.DayOfWeek != b.DayOfWeek {
			return a.DayOfWeek < b.DayOfWeek
		}
		return a.StartsAt < b.StartsAt
	})
	unplaced := []TimetableLesson{}
	for i, n := range left {
		if n > 0 {
			l := req.Lessons[i]
			l.PerWeek = n
			unplaced = append(unplaced, l)
		}
	}
	return slots, unplaced
}
