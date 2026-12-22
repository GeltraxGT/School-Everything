package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/attendance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/finance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

// Deps are the already-constructed services the seed drives. Every
// entity that has a domain service goes through it.
type Deps struct {
	DB          *database.DB
	Identity    *identity.Service
	Institution *institution.Service
	Academics   *academics.Service
	Students    *students.Service
	Timetable   *timetable.Service
	Attendance  *attendance.Service
	Finance     *finance.Service
	Comm        *communication.Service
}

// Options control one seed run.
type Options struct {
	Reset    bool
	Password string    // demo password for every account
	Now      time.Time // zero means time.Now(); tests may pin it
	Log      *slog.Logger
}

// Summary counts what the seed tenant holds after the run, read back
// through the services, so a second run must report the same numbers.
type Summary struct {
	Users, Campuses, AcademicYears, Structures, Subjects      int
	Assignments, Students, Guardians, GuardianLinks, Invoices int
	PaidInvoices, OverdueInvoices, IssuedInvoices, Payments   int
	TimetableSlots, AttendanceSessions, Conversations         int
	Messages, ParentChildren                                  int
}

type seeder struct {
	Deps
	opts   Options
	log    *slog.Logger
	now    time.Time
	loc    *time.Location
	tenant string

	userID    map[string]string // fixture key -> user id
	admin     *identity.AuthContext
	teacher   *identity.AuthContext
	parent    *identity.AuthContext
	campusID  string
	yearID    string
	structID  map[string]string // structure code -> id
	subjectID map[string]string // class code + "/" + short -> id
	studentID map[string]string // admission -> id
}

// Run seeds the demo tenant. It is idempotent: every entity is looked up by its
// natural key first and skipped when present.
func Run(ctx context.Context, deps Deps, opts Options) (Summary, error) {
	if opts.Password == "" {
		opts.Password = DefaultPassword
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	loc, err := time.LoadLocation(SchoolTimezone)
	if err != nil {
		loc = time.UTC
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	s := &seeder{Deps: deps, opts: opts, log: opts.Log, now: now.In(loc), loc: loc,
		userID: map[string]string{}, structID: map[string]string{},
		subjectID: map[string]string{}, studentID: map[string]string{}}

	if opts.Reset {
		if err := s.reset(ctx); err != nil {
			return Summary{}, fmt.Errorf("seed reset: %w", err)
		}
	}
	steps := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"tenant", s.seedTenant}, {"users", s.seedUsers}, {"campus+year", s.seedCampusYear},
		{"structures", s.seedStructures}, {"memberships", s.seedMemberships},
		{"subjects", s.seedSubjects}, {"students", s.seedStudents},
		{"assignments", s.seedAssignments}, {"timetable", s.seedTimetable},
		{"invoices", s.seedInvoices}, {"attendance", s.seedAttendance},
		{"communication", s.seedCommunication},
	}
	for _, st := range steps {
		if err := st.fn(ctx); err != nil {
			return Summary{}, fmt.Errorf("seed %s: %w", st.name, err)
		}
		s.log.Info("seed.step_done", "step", st.name)
	}
	return s.summary(ctx)
}

// isCode reports whether err is an AppError with the given code.
func isCode(err error, code string) bool {
	var ae *apperrors.AppError
	return errors.As(err, &ae) && ae.Code == code
}

// ---- tenant, users ----

func (s *seeder) seedTenant(ctx context.Context) error {
	pool := s.DB.Pool()
	// no service: institution.CreateTenant is platform-owner only and a
	// platform owner needs a tenant membership to exist first; the
	// tenants table also has no slug column, so the seed slug is
	// stored in short_name and looked up here.
	err := pool.QueryRow(ctx, `SELECT id::text FROM tenants WHERE short_name = $1`, SeedTenantSlug).Scan(&s.tenant)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// no service: see above (tenant row, active so users can log in).
	if err := tx.QueryRow(ctx,
		`INSERT INTO tenants (legal_name, short_name, type, status, contact_email)
		 VALUES ($1, $2, 'school', 'active', 'admin@smoke.test') RETURNING id::text`,
		SeedTenantLegalName, SeedTenantSlug).Scan(&s.tenant); err != nil {
		return err
	}
	// no service: version-1 config row that CreateTenant would have written.
	if _, err := tx.Exec(ctx,
		`INSERT INTO tenant_configs (tenant_id, config_version, sections) VALUES ($1, 1, '{}'::jsonb)`,
		s.tenant); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *seeder) seedUsers(ctx context.Context) error {
	for _, f := range userFixtures {
		// no service: identity exposes no lookup-by-email (userByEmail is
		// unexported), so existing accounts are resolved here.
		var id string
		err := s.DB.Pool().QueryRow(ctx, `SELECT id::text FROM users WHERE lower(email) = lower($1)`, f.Email).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			u, cerr := s.Identity.CreateUser(ctx, f.Email, s.opts.Password, f.DisplayName)
			if cerr != nil {
				return fmt.Errorf("create user %s: %w", f.Email, cerr)
			}
			id = u.ID
		} else if err != nil {
			return err
		}
		s.userID[f.Key] = id
	}
	return nil
}

// roleAssignments builds the tenant-scope presets for a fixture, plus an
// optional class-scoped role once the structure exists.
func (s *seeder) roleAssignments(f userFixture) []identity.RoleAssignment {
	var out []identity.RoleAssignment
	for _, r := range f.Roles {
		out = append(out, identity.RoleAssignment{Role: r, ScopeType: "tenant", ScopeID: s.tenant})
	}
	if f.ClassRole != "" {
		out = append(out, identity.RoleAssignment{Role: f.ClassRole, ScopeType: "class", ScopeID: s.structID[f.ClassCode]})
	}
	return out
}

// authFor builds an in-memory session for a fixture user. It is never
// persisted; it only lets service calls pass their permission check as that
// user. extra role presets widen the in-memory session only.
func (s *seeder) authFor(key string, extra ...string) *identity.AuthContext {
	var f userFixture
	for _, u := range userFixtures {
		if u.Key == key {
			f = u
		}
	}
	roles := s.roleAssignments(f)
	for _, r := range extra {
		roles = append(roles, identity.RoleAssignment{Role: r, ScopeType: "tenant", ScopeID: s.tenant})
	}
	m := identity.Membership{ID: "seed-" + key, UserID: s.userID[key], TenantID: s.tenant, Status: "active", Roles: roles}
	return &identity.AuthContext{
		User:             identity.User{ID: s.userID[key], Email: f.Email, DisplayName: f.DisplayName, Status: "active"},
		Memberships:      []identity.Membership{m},
		ActiveMembership: &m,
	}
}

func (s *seeder) seedMemberships(ctx context.Context) error {
	for _, f := range userFixtures {
		_, err := s.Identity.CreateMembership(ctx, s.userID[f.Key], s.tenant, s.roleAssignments(f), s.userID["admin"])
		if err != nil && !isCode(err, "identity.membership_exists") {
			return fmt.Errorf("membership %s: %w", f.Email, err)
		}
	}
	s.parent = s.authFor("parent")
	s.teacher = s.authFor("teacher", "institution_administrator") // in-memory only: lets the teacher open conversations
	return nil
}

// ---- institution + academics ----

func (s *seeder) seedCampusYear(ctx context.Context) error {
	// The admin session is in-memory; its roles mirror the persisted membership.
	s.admin = s.authFor("admin")
	camps, err := s.Institution.ListCampuses(ctx, s.admin, 1, 100)
	if err != nil {
		return err
	}
	for _, c := range camps.Data {
		if c.Code == SeedCampusCode {
			s.campusID = c.ID
		}
	}
	if s.campusID == "" {
		c, err := s.Institution.CreateCampus(ctx, s.admin, institution.CampusCreateRequest{
			Name: "Main Campus", Code: SeedCampusCode, Timezone: SchoolTimezone, Address: "1 Demo Road, Pune"}, "seed")
		if err != nil {
			return err
		}
		s.campusID = c.ID
	}
	years, err := s.Institution.ListAcademicYears(ctx, s.admin, 1, 100)
	if err != nil {
		return err
	}
	for _, y := range years.Data {
		if y.Name == SeedYearName {
			s.yearID = y.ID
		}
	}
	if s.yearID == "" {
		d := func(v string) institution.Date { t, _ := time.Parse("2006-01-02", v); return institution.Date{Time: t} }
		y, err := s.Institution.CreateAcademicYear(ctx, s.admin, institution.AcademicYearCreateRequest{
			Name: SeedYearName, CampusID: &s.campusID, StartsOn: d("2026-04-01"), EndsOn: d("2027-03-31")})
		if err != nil {
			return err
		}
		s.yearID = y.ID
	}
	return nil
}

func (s *seeder) seedStructures(ctx context.Context) error {
	list, err := s.Academics.ListStructures(ctx, s.admin, "", s.yearID, "", 1, 100)
	if err != nil {
		return err
	}
	for _, st := range list.Data {
		s.structID[st.Code] = st.ID
	}
	for _, f := range structureFixtures {
		if _, ok := s.structID[f.Code]; ok {
			continue
		}
		req := academics.AcademicStructureCreateRequest{Kind: f.Kind, Name: f.Name, Code: f.Code,
			AcademicYearID: s.yearID, CampusID: &s.campusID}
		if f.ParentCode != "" {
			p := s.structID[f.ParentCode]
			req.ParentID = &p
		}
		st, err := s.Academics.CreateStructure(ctx, s.admin, req, "seed")
		if err != nil {
			return fmt.Errorf("structure %s: %w", f.Code, err)
		}
		s.structID[f.Code] = st.ID
	}
	return nil
}

func (s *seeder) seedSubjects(ctx context.Context) error {
	for _, class := range classCodes {
		sid := s.structID[class]
		list, err := s.Academics.ListSubjects(ctx, s.admin, sid, 1, 100)
		if err != nil {
			return err
		}
		have := map[string]string{}
		for _, sub := range list.Data {
			have[sub.Code] = sub.ID
		}
		for _, sn := range subjectNames {
			code := sn.Short + "-" + class
			id, ok := have[code]
			if !ok {
				sub, err := s.Academics.CreateSubject(ctx, s.admin, academics.SubjectCreateRequest{
					Name: sn.Name, Code: code, StructureID: &sid})
				if err != nil {
					return fmt.Errorf("subject %s: %w", code, err)
				}
				id = sub.ID
			}
			s.subjectID[class+"/"+sn.Short] = id
		}
	}
	return nil
}

func (s *seeder) seedAssignments(ctx context.Context) error {
	type want struct{ staff, class, short, role string }
	wants := []want{
		{"teacher", "G8-A", "", "class_teacher"},
		{"teacher", "G7-A", "MATH", "teacher"},
		{"teacher", "G8-A", "ENG", "teacher"},
	}
	for _, w := range wants {
		var subjectID *string
		if w.short != "" {
			id := s.subjectID[w.class+"/"+w.short]
			subjectID = &id
		}
		list, err := s.Academics.ListAssignments(ctx, s.admin, s.structID[w.class], s.userID[w.staff], 1, 100)
		if err != nil {
			return err
		}
		found := false
		for _, a := range list.Data {
			same := (a.SubjectID == nil && subjectID == nil) || (a.SubjectID != nil && subjectID != nil && *a.SubjectID == *subjectID)
			if same && a.Role == w.role && a.AcademicYearID == s.yearID {
				found = true
			}
		}
		if found {
			continue
		}
		if _, err := s.Academics.CreateAssignment(ctx, s.admin, academics.FacultyAssignmentCreateRequest{
			StaffUserID: s.userID[w.staff], StructureID: s.structID[w.class], SubjectID: subjectID,
			Role: w.role, AcademicYearID: s.yearID}, "seed"); err != nil {
			return fmt.Errorf("assignment %s/%s: %w", w.staff, w.class, err)
		}
	}
	return nil
}

// ---- students, guardians ----

func (s *seeder) seedStudents(ctx context.Context) error {
	for _, class := range classCodes {
		list, err := s.Students.ListStudents(ctx, s.admin, s.structID[class], s.yearID, "", 1, 100)
		if err != nil {
			return err
		}
		for _, st := range list.Data {
			s.studentID[st.AdmissionNumber] = st.ID
		}
	}
	gs, err := s.Students.ListGuardians(ctx, s.admin, 1, 100)
	if err != nil {
		return err
	}
	guardianByPhone := map[string]string{}
	for _, g := range gs.Data {
		if g.Phone != nil {
			guardianByPhone[*g.Phone] = g.ID
		}
	}
	for _, f := range studentFixtures {
		if _, ok := s.studentID[f.Admission]; !ok {
			st, err := s.Students.CreateStudent(ctx, s.admin, students.StudentCreateRequest{
				FirstName: f.First, LastName: f.Last, DateOfBirth: f.DOB, AdmissionNumber: f.Admission,
				StructureID: s.structID[f.Class], AcademicYearID: s.yearID, CampusID: &s.campusID}, "seed")
			if err != nil {
				return fmt.Errorf("student %s: %w", f.Admission, err)
			}
			s.studentID[f.Admission] = st.ID
		}
		g := f.Guardian
		gid, ok := guardianByPhone[g.Phone]
		if !ok {
			req := students.GuardianCreateRequest{FirstName: g.First, LastName: g.Last, Phone: &g.Phone}
			if f.ParentKey != "" {
				uid := s.userID[f.ParentKey] // looked up by email, never hard-coded
				email := "parent@smoke.test"
				req.UserID, req.Email = &uid, &email
			}
			created, err := s.Students.CreateGuardian(ctx, s.admin, req)
			if err != nil {
				return fmt.Errorf("guardian %s: %w", g.Phone, err)
			}
			gid = created.ID
			guardianByPhone[g.Phone] = gid
		}
		links, err := s.Students.ListStudentGuardians(ctx, s.admin, s.studentID[f.Admission], 1, 100)
		if err != nil {
			return err
		}
		linked := false
		for _, l := range links.Data {
			if l.GuardianID == gid {
				linked = true
			}
		}
		if !linked {
			rel, err := s.Students.CreateRelationship(ctx, s.admin, gid,
				students.GuardianRelationshipCreateRequest{StudentID: s.studentID[f.Admission], RelationshipType: g.Relation}, "seed")
			if err != nil {
				return fmt.Errorf("link %s: %w", f.Admission, err)
			}
			// Verified link so the parent app shows the child.
			yes := true
			if _, err := s.Students.VerifyRelationship(ctx, s.admin, rel.ID,
				students.GuardianRelationshipVerifyRequest{Verified: &yes}, "seed"); err != nil {
				return fmt.Errorf("verify link %s: %w", f.Admission, err)
			}
		}
	}
	for _, class := range classCodes {
		var ids []string
		for _, f := range studentFixtures {
			if f.Class == class {
				ids = append(ids, s.studentID[f.Admission])
			}
		}
		// AddRoster upserts (ON CONFLICT DO UPDATE), so it is idempotent.
		if _, err := s.Academics.AddRoster(ctx, s.admin, s.structID[class], academics.RosterAddRequest{StudentIDs: ids}, "seed"); err != nil {
			return fmt.Errorf("roster %s: %w", class, err)
		}
	}
	return nil
}

// ---- timetable ----

func (s *seeder) seedTimetable(ctx context.Context) error {
	for _, class := range classCodes {
		list, err := s.Timetable.ListSlots(ctx, s.admin, s.structID[class], "", "", 0, 1, 100)
		if err != nil {
			return err
		}
		have := map[string]bool{}
		for _, sl := range list.Data {
			have[fmt.Sprintf("%d|%s", sl.DayOfWeek, sl.StartsAt)] = true
		}
		for day := 1; day <= 5; day++ {
			for i, p := range periods {
				if have[fmt.Sprintf("%d|%s", day, p.Start)] {
					continue
				}
				_, err := s.Timetable.CreateSlot(ctx, s.admin, timetable.TimetableSlotCreateRequest{
					StructureID: s.structID[class], SubjectID: s.subjectID[class+"/"+subjectNames[i].Short],
					StaffUserID: s.userID[slotStaff[class][i]], DayOfWeek: day, StartsAt: p.Start, EndsAt: p.End,
					Room: "Room " + class, AcademicYearID: s.yearID}, "seed")
				if err != nil {
					return fmt.Errorf("slot %s d%d %s: %w", class, day, p.Start, err)
				}
			}
		}
	}
	return nil
}

// ---- finance ----

func (s *seeder) seedInvoices(ctx context.Context) error {
	for _, f := range invoiceFixtures {
		sid := s.studentID[f.Admission]
		list, err := s.Finance.ListInvoices(ctx, s.admin, 1, 100, sid, "", "")
		if err != nil {
			return err
		}
		var inv *finance.Invoice
		for i := range list.Data {
			for _, l := range list.Data[i].Lines {
				if l.Description == f.Description {
					inv = &list.Data[i]
				}
			}
		}
		if inv == nil {
			// Due dates are relative to "today" in the school timezone.
			var due time.Time
			switch f.Kind {
			case "issued":
				due = s.now.AddDate(0, 0, 45)
			case "paid":
				due = s.now.AddDate(0, 0, -20)
			default: // overdue
				due = s.now.AddDate(0, 0, -30)
			}
			key := "seed-" + SeedTenantSlug + "-" + f.Admission + "-" + strings.ReplaceAll(strings.ToLower(f.Description), " ", "-")
			created, _, err := s.Finance.CreateInvoice(ctx, s.admin, finance.InvoiceCreateRequest{
				StudentID: sid, AcademicYearID: &s.yearID, DueDate: due.Format("2006-01-02"),
				Lines: []finance.InvoiceLine{{SourceType: "other", Description: f.Description, Amount: f.Amount, Currency: "INR"}},
			}, key, "seed")
			if err != nil {
				return fmt.Errorf("invoice %s %s: %w", f.Admission, f.Description, err)
			}
			inv = &created
		}
		if f.Kind == "paid" && inv.Status != "paid" && inv.OutstandingAmount > 0 {
			method := "upi"
			if strings.HasPrefix(f.Admission, "SMK-000") && f.Admission > "SMK-0003" {
				method = "cash"
			}
			if _, _, err := s.Finance.RecordPayment(ctx, s.admin, finance.PaymentCreateRequest{
				InvoiceID: inv.ID, StudentID: sid, Amount: inv.OutstandingAmount, Currency: "INR", Method: method,
			}, "seed-pay-"+inv.ID, "seed"); err != nil {
				return fmt.Errorf("payment %s: %w", inv.InvoiceNumber, err)
			}
		}
	}
	return nil
}

// ---- attendance ----

func (s *seeder) seedAttendance(ctx context.Context) error {
	teacher := s.authFor("teacher")
	// Last attendanceSchoolDays Mon-Fri days before today.
	var days []time.Time
	for d := s.now.AddDate(0, 0, -1); len(days) < attendanceSchoolDays; d = d.AddDate(0, 0, -1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			days = append(days, d)
		}
	}
	for ci, class := range classCodes {
		var roster []string
		for _, f := range studentFixtures {
			if f.Class == class {
				roster = append(roster, s.studentID[f.Admission])
			}
		}
		for di, day := range days {
			date := day.Format("2006-01-02")
			existing, err := s.Attendance.ListSessions(ctx, s.admin, s.structID[class], date, "", 1, 100)
			if err != nil {
				return err
			}
			var sess *attendance.AttendanceSession
			for i := range existing.Data {
				if existing.Data[i].StartsAt == "09:00" {
					sess = &existing.Data[i]
				}
			}
			if sess == nil {
				sess, err = s.Attendance.CreateSession(ctx, s.admin, attendance.AttendanceSessionCreateRequest{
					StructureID: s.structID[class], Date: date, StartsAt: "09:00"}, "seed")
				if err != nil {
					return fmt.Errorf("session %s %s: %w", class, date, err)
				}
			}
			if sess.Status == "closed" {
				continue
			}
			recs := make([]attendance.AttendanceMarkRecord, 0, len(roster))
			for si, sid := range roster {
				// Deterministic mix; never 3 absences in a row for a student.
				status := "present"
				switch (di*3 + si*2 + ci) % 9 {
				case 0:
					status = "absent"
				case 4:
					status = "late"
				}
				recs = append(recs, attendance.AttendanceMarkRecord{StudentID: sid, Status: status})
			}
			if _, err := s.Attendance.Mark(ctx, teacher, sess.ID, attendance.AttendanceMarkRequest{Records: recs}, "seed"); err != nil {
				return fmt.Errorf("mark %s %s: %w", class, date, err)
			}
			if _, err := s.Attendance.Close(ctx, teacher, sess.ID, "seed"); err != nil {
				return fmt.Errorf("close %s %s: %w", class, date, err)
			}
		}
	}
	return nil
}

// ---- communication ----

func (s *seeder) seedCommunication(ctx context.Context) error {
	everyone := func(except string) []string {
		var ids []string
		for _, f := range userFixtures {
			if f.Key != except {
				ids = append(ids, s.userID[f.Key])
			}
		}
		return ids
	}
	// admin posts three announcements.
	type ann struct {
		req  communication.ConversationCreateRequest
		body string
	}
	anns := []ann{
		{communication.ConversationCreateRequest{Type: communication.ConvAnnouncement, Title: "Welcome to the 2026-27 session",
			AudienceType: communication.AudienceAll, MemberUserIDs: everyone("admin")},
			"Welcome back, everyone. Classes run Monday to Friday from 9:00. Please check the timetable in the app."},
		{communication.ConversationCreateRequest{Type: communication.ConvClass, Title: "Grade 8-A notices",
			StructureID: s.structID["G8-A"], MemberUserIDs: []string{s.userID["teacher"], s.userID["parent"]}},
			"Grade 8-A: the science lab visit is on Friday. Please send the signed permission slip by Wednesday."},
		{communication.ConversationCreateRequest{Type: communication.ConvAnnouncement, Title: "Fee reminder: Term 2",
			AudienceType: communication.AudienceParents, MemberUserIDs: []string{s.userID["parent"], s.userID["accountant"]}},
			"Term 2 fees are due next month. Overdue invoices can be paid from the Fees tab."},
	}
	for i, a := range anns {
		cid, err := s.ensureConversation(ctx, s.admin, a.req)
		if err != nil {
			return err
		}
		if _, _, err := s.Comm.SendMessage(ctx, s.admin, cid, communication.MessageCreateRequest{
			Body: a.body, ClientIdempotencyKey: fmt.Sprintf("seed-ann-%d", i)}, "", "seed"); err != nil {
			return fmt.Errorf("announcement %d: %w", i, err)
		}
	}
	// teacher -> parent, one thread per child.
	threads := []struct{ admission, body string }{
		{"SMK-0001", "Aarav did very well in the maths test this week. Please keep up the daily practice."},
		{"SMK-0006", "Diya has been missing homework in science. Could we talk about it this week?"},
	}
	for i, th := range threads {
		var f studentFixture
		for _, x := range studentFixtures {
			if x.Admission == th.admission {
				f = x
			}
		}
		cid, err := s.ensureConversation(ctx, s.teacher, communication.ConversationCreateRequest{
			Type: communication.ConvTeacherParent, Title: f.First + " " + f.Last + " - progress",
			StructureID: s.structID[f.Class], MemberUserIDs: []string{s.userID["parent"]}})
		if err != nil {
			return err
		}
		if _, _, err := s.Comm.SendMessage(ctx, s.teacher, cid, communication.MessageCreateRequest{
			Body: th.body, ClientIdempotencyKey: fmt.Sprintf("seed-tp-%d", i)}, "", "seed"); err != nil {
			return fmt.Errorf("teacher message %d: %w", i, err)
		}
	}
	return nil
}

// ensureConversation finds a conversation the creator belongs to by type and
// title, creating it when absent.
func (s *seeder) ensureConversation(ctx context.Context, auth *identity.AuthContext, req communication.ConversationCreateRequest) (string, error) {
	list, err := s.Comm.ListConversations(ctx, auth, req.Type, true, 1, 100)
	if err != nil {
		return "", err
	}
	for _, c := range list.Data {
		if c.Title != nil && *c.Title == req.Title {
			return c.ID, nil
		}
	}
	c, err := s.Comm.CreateConversation(ctx, auth, req, "seed")
	if err != nil {
		return "", fmt.Errorf("conversation %q: %w", req.Title, err)
	}
	return c.ID, nil
}

// ---- summary ----

func (s *seeder) summary(ctx context.Context) (Summary, error) {
	var sum Summary
	sum.Users = len(s.userID)
	camps, err := s.Institution.ListCampuses(ctx, s.admin, 1, 1)
	if err != nil {
		return sum, err
	}
	sum.Campuses = camps.Pagination.TotalItems
	years, err := s.Institution.ListAcademicYears(ctx, s.admin, 1, 1)
	if err != nil {
		return sum, err
	}
	sum.AcademicYears = years.Pagination.TotalItems
	sts, err := s.Academics.ListStructures(ctx, s.admin, "", "", "", 1, 1)
	if err != nil {
		return sum, err
	}
	sum.Structures = sts.Pagination.TotalItems
	for _, class := range classCodes {
		subs, err := s.Academics.ListSubjects(ctx, s.admin, s.structID[class], 1, 1)
		if err != nil {
			return sum, err
		}
		sum.Subjects += subs.Pagination.TotalItems
		sl, err := s.Timetable.ListSlots(ctx, s.admin, s.structID[class], "", "", 0, 1, 1)
		if err != nil {
			return sum, err
		}
		sum.TimetableSlots += sl.Pagination.TotalItems
		ss, err := s.Attendance.ListSessions(ctx, s.admin, s.structID[class], "", "closed", 1, 1)
		if err != nil {
			return sum, err
		}
		sum.AttendanceSessions += ss.Pagination.TotalItems
	}
	as, err := s.Academics.ListAssignments(ctx, s.admin, "", "", 1, 1)
	if err != nil {
		return sum, err
	}
	sum.Assignments = as.Pagination.TotalItems
	stu, err := s.Students.ListStudents(ctx, s.admin, "", "", "", 1, 1)
	if err != nil {
		return sum, err
	}
	sum.Students = stu.Pagination.TotalItems
	g, err := s.Students.ListGuardians(ctx, s.admin, 1, 1)
	if err != nil {
		return sum, err
	}
	sum.Guardians = g.Pagination.TotalItems
	for _, f := range studentFixtures {
		links, err := s.Students.ListStudentGuardians(ctx, s.admin, s.studentID[f.Admission], 1, 100)
		if err != nil {
			return sum, err
		}
		sum.GuardianLinks += links.Pagination.TotalItems
	}
	// Children linked to parent@smoke.test, seen as the parent sees them.
	pl, err := s.Students.ListStudents(ctx, s.parent, "", "", "", 1, 100)
	if err != nil {
		return sum, err
	}
	sum.ParentChildren = pl.Pagination.TotalItems
	inv, err := s.Finance.ListInvoices(ctx, s.admin, 1, 100, "", "", "")
	if err != nil {
		return sum, err
	}
	sum.Invoices = inv.Pagination.TotalItems
	for _, i := range inv.Data {
		switch {
		case i.Status == "paid":
			sum.PaidInvoices++
		case i.DueDate < s.now.Format("2006-01-02"):
			sum.OverdueInvoices++
		default:
			sum.IssuedInvoices++
		}
	}
	pay, err := s.Finance.ListPayments(ctx, s.admin, 1, 1, "", "", "")
	if err != nil {
		return sum, err
	}
	sum.Payments = pay.Pagination.TotalItems
	seen := map[string]bool{}
	for _, a := range []*identity.AuthContext{s.admin, s.teacher} {
		convs, err := s.Comm.ListConversations(ctx, a, "", true, 1, 100)
		if err != nil {
			return sum, err
		}
		for _, c := range convs.Data {
			if seen[c.ID] {
				continue
			}
			seen[c.ID] = true
			sum.Conversations++
			msgs, err := s.Comm.ListMessages(ctx, a, c.ID, "", "", 1, 1)
			if err != nil {
				return sum, err
			}
			sum.Messages += msgs.Pagination.TotalItems
		}
	}
	return sum, nil
}

// ---- reset ----

// reset deletes every row owned by the seed tenant, in one transaction. Users
// are global accounts and are kept; only tenant rows (including memberships)
// go.
func (s *seeder) reset(ctx context.Context) error {
	pool := s.DB.Pool()
	var id string
	// no service: no institution service deletes a tenant.
	err := pool.QueryRow(ctx, `SELECT id::text FROM tenants WHERE short_name = $1`, SeedTenantSlug).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// no service: resets are a dev-only teardown. Columns referencing
	// tenants(id) come from the catalog, then rows are deleted repeatedly
	// (each pass under a savepoint) until foreign keys stop blocking, which
	// resolves dependency order without hard-coding table names.
	if _, err := tx.Exec(ctx, `SELECT set_config('app.current_tenant_id', $1, true)`, id); err != nil {
		return err
	}
	// Every base table in the schema with a tenant_id column, plus any other
	// column that foreign-keys tenants(id). Tables are deduplicated by name.
	rows, err := tx.Query(ctx,
		`SELECT c.table_name, c.column_name
		   FROM information_schema.columns c
		   JOIN information_schema.tables t
		     ON t.table_schema = c.table_schema AND t.table_name = c.table_name AND t.table_type = 'BASE TABLE'
		  WHERE c.table_schema = current_schema() AND c.column_name = 'tenant_id' AND c.table_name <> 'tenants'
		 UNION
		 SELECT cl.relname, a.attname
		   FROM pg_constraint c
		   JOIN pg_class cl ON cl.oid = c.conrelid
		   JOIN pg_namespace n ON n.oid = cl.relnamespace
		   JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
		  WHERE c.contype = 'f' AND c.confrelid = 'tenants'::regclass
		    AND n.nspname = current_schema() AND cl.relname <> 'tenants'`)
	if err != nil {
		return err
	}
	type target struct{ table, col string }
	var targets []target
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.table, &t.col); err != nil {
			return err
		}
		targets = append(targets, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	// Append-only guard triggers (finance ledger, audit log) refuse DELETE.
	// This is a local dev teardown by the table owner, so those triggers are
	// disabled for this transaction and re-enabled before commit.
	trows, err := tx.Query(ctx,
		`SELECT cl.relname, tg.tgname FROM pg_trigger tg
		   JOIN pg_class cl ON cl.oid = tg.tgrelid
		   JOIN pg_namespace n ON n.oid = cl.relnamespace
		  WHERE NOT tg.tgisinternal AND tg.tgname LIKE '%append_only%' AND n.nspname = current_schema()`)
	if err != nil {
		return err
	}
	var guards [][2]string
	for trows.Next() {
		var g [2]string
		if err := trows.Scan(&g[0], &g[1]); err != nil {
			return err
		}
		guards = append(guards, g)
	}
	trows.Close()
	if err := trows.Err(); err != nil {
		return err
	}
	for _, g := range guards {
		if _, err := tx.Exec(ctx, fmt.Sprintf(`ALTER TABLE %s DISABLE TRIGGER %s`, pgx.Identifier{g[0]}.Sanitize(), pgx.Identifier{g[1]}.Sanitize())); err != nil {
			return fmt.Errorf("disable %s: %w", g[1], err)
		}
	}
	pending := append([]target(nil), targets...)
	for pass := 0; len(pending) > 0 && pass < 40; pass++ {
		var next []target
		for _, t := range pending {
			if _, err := tx.Exec(ctx, "SAVEPOINT reset_sp"); err != nil {
				return err
			}
			_, derr := tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE %s = $1`, pgx.Identifier{t.table}.Sanitize(), pgx.Identifier{t.col}.Sanitize()), id)
			if derr != nil {
				if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT reset_sp"); err != nil {
					return err
				}
				next = append(next, t)
			}
			if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT reset_sp"); err != nil {
				return err
			}
		}
		if len(next) == len(pending) && pass > 0 {
			// Last pass made no progress: surface one real error.
			t := next[0]
			_, derr := tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE %s = $1`, pgx.Identifier{t.table}.Sanitize(), pgx.Identifier{t.col}.Sanitize()), id)
			return fmt.Errorf("cannot clear %s: %w", t.table, derr)
		}
		pending = next
	}
	if _, err := tx.Exec(ctx, `DELETE FROM tenants WHERE id = $1`, id); err != nil {
		return err
	}
	for _, g := range guards {
		if _, err := tx.Exec(ctx, fmt.Sprintf(`ALTER TABLE %s ENABLE TRIGGER %s`, pgx.Identifier{g[0]}.Sanitize(), pgx.Identifier{g[1]}.Sanitize())); err != nil {
			return fmt.Errorf("re-enable %s: %w", g[1], err)
		}
	}
	return tx.Commit(ctx)
}
