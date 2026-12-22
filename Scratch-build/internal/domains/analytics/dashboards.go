// Dashboard summaries and report row queries. Every query is
// tenant-scoped and read-only. Dashboard numbers reconcile with
// the source tables: each count is a COUNT over the rows the
// summary names, and the tests assert the numbers against seeded
// rows. Amounts come from the finance ledger tables in minor
// units and are converted to major units here.
//
// Definitions the schema forces, documented so a reader does not
// mistake them for bugs:
//   - Transfers have no direction in student_status_changes: a
//     transfer is one change row. transfers_in counts those
//     change rows; transfers_out counts students currently in the
//     transferred status.
//   - Escalated absences have no table: the attendance service
//     emits attendance.absence.escalated to the outbox on the
//     third consecutive absence, so escalated_absences counts
//     those outbox events for the tenant.
//   - The pass mark lives on the grading scheme: a published
//     result passes when marks >= max_marks * pass_percentage /
//     100. Absent marks are counted and never averaged in as zero.
//   - Operational rows are facility bookings, the operational
//     booking surface; audit rows are audit_events.
package analytics

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

func minorToMajor(minor int64) float64 { return float64(minor) / 100.0 }

func moneyString(minor int64) string {
	return strconv.FormatFloat(minorToMajor(minor), 'f', 2, 64)
}

// countOne runs a tenant-scoped COUNT query and returns the count.
func (s *Service) countOne(ctx context.Context, sql string, args ...any) (int, error) {
	var n int
	if err := s.db.Pool().QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}

func yearArg(yearID string) (string, bool) {
	return yearID, yearID != ""
}

// EnrollmentDashboard counts currently enrolled students and the
// lifecycle changes in the period, optionally for one academic year.
func (s *Service) EnrollmentDashboard(ctx context.Context, auth *identity.AuthContext, academicYearID string) (*EnrollmentDashboard, error) {
	tenant, err := requirePermission(auth, permDashboardRead)
	if err != nil {
		return nil, err
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return nil, errValidation("academic_year_id is not a valid UUID")
	}
	year, hasYear := yearArg(academicYearID)
	total, err := s.countOne(ctx,
		`SELECT count(*) FROM students WHERE tenant_id = $1 AND enrollment_status = 'enrolled'
		 AND ($2::uuid IS NULL OR academic_year_id = $2::uuid)`, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: enrollment total: %w", err)
	}
	enrolled, err := s.countOne(ctx,
		`SELECT count(*) FROM admissions_applications WHERE tenant_id = $1 AND status = 'enrolled'
		 AND ($2::uuid IS NULL OR academic_year_id = $2::uuid)`, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: new enrolments: %w", err)
	}
	transfersIn, err := s.countOne(ctx,
		`SELECT count(*) FROM student_status_changes WHERE tenant_id = $1 AND change_type = 'transferred'
		 AND ($2::uuid IS NULL OR to_academic_year_id = $2::uuid)`, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: transfers in: %w", err)
	}
	transfersOut, err := s.countOne(ctx,
		`SELECT count(*) FROM students WHERE tenant_id = $1 AND enrollment_status = 'transferred'
		 AND ($2::uuid IS NULL OR academic_year_id = $2::uuid)`, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: transfers out: %w", err)
	}
	withdrawals, err := s.countOne(ctx,
		`SELECT count(*) FROM student_status_changes WHERE tenant_id = $1 AND change_type = 'withdrawn'
		 AND ($2::uuid IS NULL OR to_academic_year_id = $2::uuid)`, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: withdrawals: %w", err)
	}
	out := &EnrollmentDashboard{
		AsOf: time.Now().UTC(), NewEnrolments: enrolled, TenantID: tenant,
		TotalStudents: total, TransfersIn: transfersIn, TransfersOut: transfersOut, Withdrawals: withdrawals,
	}
	if hasYear {
		out.AcademicYearID = &year
	}
	return out, nil
}

func nullableYear(year string, has bool) any {
	if !has {
		return nil
	}
	return year
}

// AttendanceDashboard counts sessions and marked records for the
// tenant. The academic-year filter applies to records through
// the student's academic year; sessions have no year column.
func (s *Service) AttendanceDashboard(ctx context.Context, auth *identity.AuthContext, academicYearID string) (*AttendanceDashboard, error) {
	tenant, err := requirePermission(auth, permDashboardRead)
	if err != nil {
		return nil, err
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return nil, errValidation("academic_year_id is not a valid UUID")
	}
	year, hasYear := yearArg(academicYearID)
	sessions, err := s.countOne(ctx,
		`SELECT count(*) FROM attendance_sessions WHERE tenant_id = $1`, tenant)
	if err != nil {
		return nil, fmt.Errorf("analytics: attendance sessions: %w", err)
	}
	var present, absent, late, excused int
	err = s.db.Pool().QueryRow(ctx,
		`SELECT
		 count(*) FILTER (WHERE r.status = 'present'),
		 count(*) FILTER (WHERE r.status = 'absent'),
		 count(*) FILTER (WHERE r.status = 'late'),
		 count(*) FILTER (WHERE r.status = 'excused')
		 FROM attendance_records r
		 JOIN students st ON st.tenant_id = r.tenant_id AND st.id = r.student_id
		 WHERE r.tenant_id = $1
		   AND ($2::uuid IS NULL OR st.academic_year_id = $2::uuid)`,
		tenant, nullableYear(year, hasYear)).Scan(&present, &absent, &late, &excused)
	if err != nil {
		return nil, fmt.Errorf("analytics: attendance records: %w", err)
	}
	escalated, err := s.countOne(ctx,
		`SELECT count(*) FROM outbox_events
		 WHERE tenant_id = $1 AND event_type = 'attendance.absence.escalated'`, tenant)
	if err != nil {
		return nil, fmt.Errorf("analytics: escalated absences: %w", err)
	}
	daily, err := s.attendanceDaily(ctx, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: attendance daily: %w", err)
	}
	byClass, err := s.attendanceByClass(ctx, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: attendance by class: %w", err)
	}
	mostAbsent, err := s.mostAbsent(ctx, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: most absent: %w", err)
	}
	total := present + absent + late + excused
	rate := 0.0
	if total > 0 {
		rate = float64(present) / float64(total)
	}
	return &AttendanceDashboard{
		Absent: absent, AsOf: time.Now().UTC(), AttendanceRate: rate, Daily: daily, ByClass: byClass, MostAbsent: mostAbsent,
		EscalatedAbsences: escalated, Late: late, Present: present,
		Sessions: sessions, TenantID: tenant,
	}, nil
}

// attendanceDaily returns the last 30 marked days, oldest first.
// Days without records are absent from the list, never zeroed.
func (s *Service) attendanceDaily(ctx context.Context, tenant string, year any) ([]AttendanceDay, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT * FROM (
		 SELECT to_char(se.date, 'YYYY-MM-DD') AS day,
		 count(*) FILTER (WHERE r.status = 'present'),
		 count(*) FILTER (WHERE r.status = 'absent'),
		 count(*) FILTER (WHERE r.status = 'late'),
		 count(*)
		 FROM attendance_records r
		 JOIN attendance_sessions se ON se.tenant_id = r.tenant_id AND se.id = r.session_id
		 JOIN students st ON st.tenant_id = r.tenant_id AND st.id = r.student_id
		 WHERE r.tenant_id = $1
		   AND ($2::uuid IS NULL OR st.academic_year_id = $2::uuid)
		 GROUP BY day ORDER BY day DESC LIMIT 30) d ORDER BY day`, tenant, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AttendanceDay{}
	for rows.Next() {
		var d AttendanceDay
		if err := rows.Scan(&d.Date, &d.Present, &d.Absent, &d.Late, &d.Marked); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// attendanceByClass splits the same records by the session's class.
func (s *Service) attendanceByClass(ctx context.Context, tenant string, year any) ([]AttendanceClass, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT se.structure_id::text, coalesce(c.name, 'Unknown class'),
		 count(*) FILTER (WHERE r.status = 'present'),
		 count(*) FILTER (WHERE r.status = 'absent'),
		 count(*) FILTER (WHERE r.status = 'late'),
		 count(*)
		 FROM attendance_records r
		 JOIN attendance_sessions se ON se.tenant_id = r.tenant_id AND se.id = r.session_id
		 LEFT JOIN academic_structures c ON c.tenant_id = se.tenant_id AND c.id = se.structure_id
		 JOIN students st ON st.tenant_id = r.tenant_id AND st.id = r.student_id
		 WHERE r.tenant_id = $1
		   AND ($2::uuid IS NULL OR st.academic_year_id = $2::uuid)
		 GROUP BY se.structure_id, c.name ORDER BY c.name NULLS LAST, se.structure_id`, tenant, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AttendanceClass{}
	for rows.Next() {
		var c AttendanceClass
		if err := rows.Scan(&c.StructureID, &c.Name, &c.Present, &c.Absent, &c.Late, &c.Marked); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// mostAbsent returns up to five students with at least one absence,
// highest absent share first.
func (s *Service) mostAbsent(ctx context.Context, tenant string, year any) ([]AttendanceStudent, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id, present, absent, marked FROM (
		 SELECT st.id::text AS id,
		 count(*) FILTER (WHERE r.status = 'present') AS present,
		 count(*) FILTER (WHERE r.status = 'absent') AS absent,
		 count(*) AS marked
		 FROM attendance_records r
		 JOIN students st ON st.tenant_id = r.tenant_id AND st.id = r.student_id
		 WHERE r.tenant_id = $1
		   AND ($2::uuid IS NULL OR st.academic_year_id = $2::uuid)
		 GROUP BY st.id) t
		 WHERE absent > 0
		 ORDER BY absent::float8 / marked DESC, absent DESC, id LIMIT 5`, tenant, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AttendanceStudent{}
	for rows.Next() {
		var a AttendanceStudent
		if err := rows.Scan(&a.StudentID, &a.Present, &a.Absent, &a.Marked); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AcademicDashboard counts assessments and marks. The
// academic-year filter applies through the assessment term.
func (s *Service) AcademicDashboard(ctx context.Context, auth *identity.AuthContext, academicYearID string) (*AcademicDashboard, error) {
	tenant, err := requirePermission(auth, permDashboardRead)
	if err != nil {
		return nil, err
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return nil, errValidation("academic_year_id is not a valid UUID")
	}
	year, hasYear := yearArg(academicYearID)
	assessments, err := s.countOne(ctx,
		`SELECT count(*) FROM assessments a WHERE a.tenant_id = $1
		 AND ($2::uuid IS NULL OR EXISTS (
			SELECT 1 FROM terms t WHERE t.tenant_id = a.tenant_id AND t.id = a.term_id
			AND t.academic_year_id = $2::uuid))`,
		tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: assessments: %w", err)
	}
	var absentMarks, published int
	var avg *float64
	err = s.db.Pool().QueryRow(ctx,
		`SELECT
		 count(*) FILTER (WHERE m.status = 'absent'),
		 count(*) FILTER (WHERE a.status = 'published'),
		 avg(m.marks) FILTER (WHERE m.status = 'present' AND m.marks IS NOT NULL)
		 FROM marks m
		 JOIN assessments a ON a.tenant_id = m.tenant_id AND a.id = m.assessment_id
		 WHERE m.tenant_id = $1
		   AND ($2::uuid IS NULL OR EXISTS (
			SELECT 1 FROM terms t WHERE t.tenant_id = a.tenant_id AND t.id = a.term_id
			AND t.academic_year_id = $2::uuid))`,
		tenant, nullableYear(year, hasYear)).Scan(&absentMarks, &published, &avg)
	if err != nil {
		return nil, fmt.Errorf("analytics: academic marks: %w", err)
	}
	var passed, publishedMarks int
	err = s.db.Pool().QueryRow(ctx,
		`SELECT
		 count(*) FILTER (WHERE a.status = 'published'
		   AND m.status = 'present' AND m.marks IS NOT NULL
		   AND g.pass_percentage IS NOT NULL
		   AND m.marks >= a.max_marks * g.pass_percentage / 100),
		 count(*) FILTER (WHERE a.status = 'published'
		   AND m.status = 'present' AND m.marks IS NOT NULL)
		 FROM marks m
		 JOIN assessments a ON a.tenant_id = m.tenant_id AND a.id = m.assessment_id
		 LEFT JOIN grading_schemes g ON g.tenant_id = a.tenant_id AND g.id = a.grading_scheme_id
		 WHERE m.tenant_id = $1
		   AND ($2::uuid IS NULL OR EXISTS (
			SELECT 1 FROM terms t WHERE t.tenant_id = a.tenant_id AND t.id = a.term_id
			AND t.academic_year_id = $2::uuid))`,
		tenant, nullableYear(year, hasYear)).Scan(&passed, &publishedMarks)
	if err != nil {
		return nil, fmt.Errorf("analytics: academic pass rate: %w", err)
	}
	passRate := 0.0
	if publishedMarks > 0 {
		passRate = float64(passed) / float64(publishedMarks)
	}
	return &AcademicDashboard{
		AbsentMarks: absentMarks, AsOf: time.Now().UTC(), Assessments: assessments,
		AverageScore: avg, PassRate: passRate, PublishedResults: published, TenantID: tenant,
	}, nil
}

// FinanceDashboard sums the single fee ledger: invoiced from
// invoices, collected from recorded payments, outstanding from
// invoices, overdue from invoices past due with a balance.
func (s *Service) FinanceDashboard(ctx context.Context, auth *identity.AuthContext, academicYearID string) (*FinanceDashboard, error) {
	tenant, err := requirePermission(auth, permDashboardRead)
	if err != nil {
		return nil, err
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return nil, errValidation("academic_year_id is not a valid UUID")
	}
	year, hasYear := yearArg(academicYearID)
	var invoiced, outstanding, overdue int64
	var currency *string
	err = s.db.Pool().QueryRow(ctx,
		`SELECT
		 coalesce(sum(total_amount_minor) FILTER (WHERE status <> 'void'), 0),
		 coalesce(sum(outstanding_amount_minor) FILTER (WHERE status <> 'void'), 0),
		 coalesce(sum(outstanding_amount_minor) FILTER (WHERE status <> 'void' AND status <> 'paid'
		   AND outstanding_amount_minor > 0 AND due_date < CURRENT_DATE), 0),
		 (SELECT currency FROM finance_invoices WHERE tenant_id = $1
		   AND ($2::uuid IS NULL OR academic_year_id = $2::uuid)
		   ORDER BY created_at DESC LIMIT 1)
		 FROM finance_invoices
		 WHERE tenant_id = $1
		   AND ($2::uuid IS NULL OR academic_year_id = $2::uuid)`,
		tenant, nullableYear(year, hasYear)).Scan(&invoiced, &outstanding, &overdue, &currency)
	if err != nil {
		return nil, fmt.Errorf("analytics: finance invoices: %w", err)
	}
	var collected int64
	err = s.db.Pool().QueryRow(ctx,
		`SELECT coalesce(sum(p.amount_minor), 0)
		 FROM finance_payments p
		 JOIN finance_invoices i ON i.tenant_id = p.tenant_id AND i.id = p.invoice_id
		 WHERE p.tenant_id = $1 AND p.status IN ('recorded', 'reconciled')
		   AND ($2::uuid IS NULL OR i.academic_year_id = $2::uuid)`,
		tenant, nullableYear(year, hasYear)).Scan(&collected)
	if err != nil {
		return nil, fmt.Errorf("analytics: finance payments: %w", err)
	}
	byMethod, err := s.collectedByMethod(ctx, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: finance payments by method: %w", err)
	}
	rate := 0.0
	if invoiced > 0 {
		rate = float64(collected) / float64(invoiced)
		if rate > 1 {
			rate = 1
		}
	}
	cur := "INR"
	if currency != nil && *currency != "" {
		cur = *currency
	}
	return &FinanceDashboard{
		AsOf: time.Now().UTC(), CollectedByMethod: byMethod, CollectionRate: rate, Currency: cur, TenantID: tenant,
		TotalCollected: minorToMajor(collected), TotalInvoiced: minorToMajor(invoiced),
		TotalOutstanding: minorToMajor(outstanding), TotalOverdue: minorToMajor(overdue),
	}, nil
}

// collectedByMethod splits total_collected by payment method,
// largest first. Same rows as the total, so the parts sum to it.
func (s *Service) collectedByMethod(ctx context.Context, tenant string, year any) ([]MethodTotal, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT p.method, sum(p.amount_minor)::bigint AS total
		 FROM finance_payments p
		 JOIN finance_invoices i ON i.tenant_id = p.tenant_id AND i.id = p.invoice_id
		 WHERE p.tenant_id = $1 AND p.status IN ('recorded', 'reconciled')
		   AND ($2::uuid IS NULL OR i.academic_year_id = $2::uuid)
		 GROUP BY p.method ORDER BY total DESC, p.method`, tenant, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MethodTotal{}
	for rows.Next() {
		var m MethodTotal
		var minor int64
		if err := rows.Scan(&m.Method, &minor); err != nil {
			return nil, err
		}
		m.Amount = minorToMajor(minor)
		out = append(out, m)
	}
	return out, rows.Err()
}

// HostelDashboard counts beds, applications, out-passes, and tickets.
func (s *Service) HostelDashboard(ctx context.Context, auth *identity.AuthContext, academicYearID string) (*HostelDashboard, error) {
	tenant, err := requirePermission(auth, permDashboardRead)
	if err != nil {
		return nil, err
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return nil, errValidation("academic_year_id is not a valid UUID")
	}
	year, hasYear := yearArg(academicYearID)
	totalBeds, err := s.countOne(ctx,
		`SELECT count(*) FROM hostel_beds WHERE tenant_id = $1`, tenant)
	if err != nil {
		return nil, fmt.Errorf("analytics: hostel beds: %w", err)
	}
	occupied, err := s.countOne(ctx,
		`SELECT count(*) FROM hostel_beds WHERE tenant_id = $1 AND status = 'occupied'`, tenant)
	if err != nil {
		return nil, fmt.Errorf("analytics: hostel occupied beds: %w", err)
	}
	pending, err := s.countOne(ctx,
		`SELECT count(*) FROM hostel_applications WHERE tenant_id = $1 AND status IN ('submitted', 'under_review')
		 AND ($2::uuid IS NULL OR academic_year_id = $2::uuid)`, tenant, nullableYear(year, hasYear))
	if err != nil {
		return nil, fmt.Errorf("analytics: hostel pending applications: %w", err)
	}
	activeOutpasses, err := s.countOne(ctx,
		`SELECT count(*) FROM hostel_out_passes WHERE tenant_id = $1 AND status = 'approved'`, tenant)
	if err != nil {
		return nil, fmt.Errorf("analytics: hostel out-passes: %w", err)
	}
	openTickets, err := s.countOne(ctx,
		`SELECT count(*) FROM hostel_tickets WHERE tenant_id = $1 AND status IN ('open', 'triaged', 'in_progress', 'escalated')`, tenant)
	if err != nil {
		return nil, fmt.Errorf("analytics: hostel tickets: %w", err)
	}
	rate := 0.0
	if totalBeds > 0 {
		rate = float64(occupied) / float64(totalBeds)
	}
	return &HostelDashboard{
		ActiveOutpasses: activeOutpasses, AsOf: time.Now().UTC(), OccupancyRate: rate,
		OccupiedBeds: occupied, OpenTickets: openTickets, PendingApplications: pending,
		TenantID: tenant, TotalBeds: totalBeds,
	}, nil
}

// ---- report rows ----

// reportRows returns the CSV header and rows for one scope under
// the given filters. Every row is tenant-scoped. The audit scope
// is export-only: it reads audit_events, which the report
// definition scopes do not include.
func (s *Service) reportRows(ctx context.Context, tenant, scope string, f reportFilters) ([]string, [][]string, error) {
	switch scope {
	case "enrollment":
		return s.enrollmentRows(ctx, tenant, f)
	case "attendance":
		return s.attendanceRows(ctx, tenant, f)
	case "academic":
		return s.academicRows(ctx, tenant, f)
	case "finance":
		return s.financeRows(ctx, tenant, f)
	case "hostel":
		return s.hostelRows(ctx, tenant, f)
	case "operational":
		return s.operationalRows(ctx, tenant, f)
	case "audit":
		return s.auditRows(ctx, tenant, f)
	default:
		return nil, nil, errValidation("scope is invalid")
	}
}

func (s *Service) queryRows(ctx context.Context, sql string, args []any, scan func(pgx.Rows) ([]string, error)) ([][]string, error) {
	rows, err := s.db.Pool().Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := [][]string{}
	for rows.Next() {
		row, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func textOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

func timeOrEmpty(v *time.Time) string {
	if v == nil {
		return ""
	}
	return v.UTC().Format(time.RFC3339)
}

func enrollmentWhere(f reportFilters, args *[]any) string {
	conds := []string{}
	if f.AcademicYearID != "" {
		*args = append(*args, f.AcademicYearID)
		conds = append(conds, fmt.Sprintf(`academic_year_id = $%d::uuid`, len(*args)))
	}
	if f.Status != "" {
		*args = append(*args, f.Status)
		conds = append(conds, fmt.Sprintf(`enrollment_status = $%d`, len(*args)))
	}
	if f.FromDate != "" {
		*args = append(*args, f.FromDate)
		conds = append(conds, fmt.Sprintf(`created_at::date >= $%d::date`, len(*args)))
	}
	if f.ToDate != "" {
		*args = append(*args, f.ToDate)
		conds = append(conds, fmt.Sprintf(`created_at::date <= $%d::date`, len(*args)))
	}
	if len(conds) == 0 {
		return ""
	}
	return " AND " + strings.Join(conds, " AND ")
}

func (s *Service) enrollmentRows(ctx context.Context, tenant string, f reportFilters) ([]string, [][]string, error) {
	args := []any{tenant}
	where := enrollmentWhere(f, &args)
	rows, err := s.queryRows(ctx,
		`SELECT id::text, admission_number, first_name, last_name, enrollment_status,
		 academic_year_id::text, created_at
		 FROM students WHERE tenant_id = $1`+where+` ORDER BY created_at DESC, id DESC`,
		args, func(r pgx.Rows) ([]string, error) {
			var id, adm, first, last, status, year string
			var created time.Time
			if err := r.Scan(&id, &adm, &first, &last, &status, &year, &created); err != nil {
				return nil, err
			}
			return []string{id, adm, first, last, status, year, created.UTC().Format(time.RFC3339)}, nil
		})
	if err != nil {
		return nil, nil, fmt.Errorf("analytics: enrollment rows: %w", err)
	}
	return []string{"student_id", "admission_number", "first_name", "last_name", "enrollment_status", "academic_year_id", "created_at"}, rows, nil
}

func (s *Service) attendanceRows(ctx context.Context, tenant string, f reportFilters) ([]string, [][]string, error) {
	args := []any{tenant}
	conds := []string{}
	if f.AcademicYearID != "" {
		args = append(args, f.AcademicYearID)
		conds = append(conds, fmt.Sprintf(`st.academic_year_id = $%d::uuid`, len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf(`r.status = $%d`, len(args)))
	}
	if f.StudentID != "" {
		args = append(args, f.StudentID)
		conds = append(conds, fmt.Sprintf(`r.student_id = $%d::uuid`, len(args)))
	}
	if f.FromDate != "" {
		args = append(args, f.FromDate)
		conds = append(conds, fmt.Sprintf(`sess.date >= $%d::date`, len(args)))
	}
	if f.ToDate != "" {
		args = append(args, f.ToDate)
		conds = append(conds, fmt.Sprintf(`sess.date <= $%d::date`, len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " AND " + strings.Join(conds, " AND ")
	}
	rows, err := s.queryRows(ctx,
		`SELECT sess.id::text, sess.date::text, r.student_id::text, r.status, r.marked_at
		 FROM attendance_records r
		 JOIN attendance_sessions sess ON sess.tenant_id = r.tenant_id AND sess.id = r.session_id
		 JOIN students st ON st.tenant_id = r.tenant_id AND st.id = r.student_id
		 WHERE r.tenant_id = $1`+where+` ORDER BY sess.date DESC, r.marked_at DESC`,
		args, func(r pgx.Rows) ([]string, error) {
			var sessID, date, studentID, status string
			var marked time.Time
			if err := r.Scan(&sessID, &date, &studentID, &status, &marked); err != nil {
				return nil, err
			}
			return []string{sessID, date, studentID, status, marked.UTC().Format(time.RFC3339)}, nil
		})
	if err != nil {
		return nil, nil, fmt.Errorf("analytics: attendance rows: %w", err)
	}
	return []string{"session_id", "session_date", "student_id", "status", "marked_at"}, rows, nil
}

func (s *Service) academicRows(ctx context.Context, tenant string, f reportFilters) ([]string, [][]string, error) {
	args := []any{tenant}
	conds := []string{}
	if f.AcademicYearID != "" {
		args = append(args, f.AcademicYearID)
		conds = append(conds, fmt.Sprintf(`EXISTS (SELECT 1 FROM terms t WHERE t.tenant_id = a.tenant_id AND t.id = a.term_id AND t.academic_year_id = $%d::uuid)`, len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf(`m.status = $%d`, len(args)))
	}
	if f.StudentID != "" {
		args = append(args, f.StudentID)
		conds = append(conds, fmt.Sprintf(`m.student_id = $%d::uuid`, len(args)))
	}
	if f.FromDate != "" {
		args = append(args, f.FromDate)
		conds = append(conds, fmt.Sprintf(`a.held_on >= $%d::date`, len(args)))
	}
	if f.ToDate != "" {
		args = append(args, f.ToDate)
		conds = append(conds, fmt.Sprintf(`a.held_on <= $%d::date`, len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " AND " + strings.Join(conds, " AND ")
	}
	rows, err := s.queryRows(ctx,
		`SELECT a.id::text, a.title, m.student_id::text, m.marks, m.status, m.grade
		 FROM marks m
		 JOIN assessments a ON a.tenant_id = m.tenant_id AND a.id = m.assessment_id
		 WHERE m.tenant_id = $1`+where+` ORDER BY a.held_on DESC, m.created_at DESC`,
		args, func(r pgx.Rows) ([]string, error) {
			var assessmentID, title, studentID, status string
			var marks *float64
			var grade *string
			if err := r.Scan(&assessmentID, &title, &studentID, &marks, &status, &grade); err != nil {
				return nil, err
			}
			marksStr := ""
			if marks != nil {
				marksStr = strconv.FormatFloat(*marks, 'f', -1, 64)
			}
			return []string{assessmentID, title, studentID, marksStr, status, textOrEmpty(grade)}, nil
		})
	if err != nil {
		return nil, nil, fmt.Errorf("analytics: academic rows: %w", err)
	}
	return []string{"assessment_id", "assessment_title", "student_id", "marks", "status", "grade"}, rows, nil
}

func (s *Service) financeRows(ctx context.Context, tenant string, f reportFilters) ([]string, [][]string, error) {
	args := []any{tenant}
	conds := []string{}
	if f.AcademicYearID != "" {
		args = append(args, f.AcademicYearID)
		conds = append(conds, fmt.Sprintf(`academic_year_id = $%d::uuid`, len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf(`status = $%d`, len(args)))
	}
	if f.StudentID != "" {
		args = append(args, f.StudentID)
		conds = append(conds, fmt.Sprintf(`student_id = $%d::uuid`, len(args)))
	}
	if f.FromDate != "" {
		args = append(args, f.FromDate)
		conds = append(conds, fmt.Sprintf(`created_at::date >= $%d::date`, len(args)))
	}
	if f.ToDate != "" {
		args = append(args, f.ToDate)
		conds = append(conds, fmt.Sprintf(`created_at::date <= $%d::date`, len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " AND " + strings.Join(conds, " AND ")
	}
	rows, err := s.queryRows(ctx,
		`SELECT id::text, invoice_number, student_id::text, total_amount_minor,
		 paid_amount_minor, outstanding_amount_minor, currency, status, due_date::text
		 FROM finance_invoices WHERE tenant_id = $1`+where+` ORDER BY created_at DESC, id DESC`,
		args, func(r pgx.Rows) ([]string, error) {
			var id, number, studentID, currency, status, due string
			var total, paid, outstanding int64
			if err := r.Scan(&id, &number, &studentID, &total, &paid, &outstanding, &currency, &status, &due); err != nil {
				return nil, err
			}
			return []string{id, number, studentID, moneyString(total), moneyString(paid), moneyString(outstanding), currency, status, due}, nil
		})
	if err != nil {
		return nil, nil, fmt.Errorf("analytics: finance rows: %w", err)
	}
	return []string{"invoice_id", "invoice_number", "student_id", "total_amount", "paid_amount", "outstanding_amount", "currency", "status", "due_date"}, rows, nil
}

func (s *Service) hostelRows(ctx context.Context, tenant string, f reportFilters) ([]string, [][]string, error) {
	args := []any{tenant}
	conds := []string{}
	if f.AcademicYearID != "" {
		args = append(args, f.AcademicYearID)
		conds = append(conds, fmt.Sprintf(`academic_year_id = $%d::uuid`, len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf(`status = $%d`, len(args)))
	}
	if f.StudentID != "" {
		args = append(args, f.StudentID)
		conds = append(conds, fmt.Sprintf(`student_id = $%d::uuid`, len(args)))
	}
	if f.FromDate != "" {
		args = append(args, f.FromDate)
		conds = append(conds, fmt.Sprintf(`created_at::date >= $%d::date`, len(args)))
	}
	if f.ToDate != "" {
		args = append(args, f.ToDate)
		conds = append(conds, fmt.Sprintf(`created_at::date <= $%d::date`, len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " AND " + strings.Join(conds, " AND ")
	}
	rows, err := s.queryRows(ctx,
		`SELECT id::text, student_id::text, bed_id::text, building_id::text, status, check_in_at
		 FROM hostel_allocations WHERE tenant_id = $1`+where+` ORDER BY created_at DESC, id DESC`,
		args, func(r pgx.Rows) ([]string, error) {
			var id, studentID, bedID, buildingID, status string
			var checkIn *time.Time
			if err := r.Scan(&id, &studentID, &bedID, &buildingID, &status, &checkIn); err != nil {
				return nil, err
			}
			return []string{id, studentID, bedID, buildingID, status, timeOrEmpty(checkIn)}, nil
		})
	if err != nil {
		return nil, nil, fmt.Errorf("analytics: hostel rows: %w", err)
	}
	return []string{"allocation_id", "student_id", "bed_id", "building_id", "status", "check_in_at"}, rows, nil
}

func (s *Service) operationalRows(ctx context.Context, tenant string, f reportFilters) ([]string, [][]string, error) {
	args := []any{tenant}
	conds := []string{}
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf(`status = $%d`, len(args)))
	}
	if f.FromDate != "" {
		args = append(args, f.FromDate)
		conds = append(conds, fmt.Sprintf(`starts_at::date >= $%d::date`, len(args)))
	}
	if f.ToDate != "" {
		args = append(args, f.ToDate)
		conds = append(conds, fmt.Sprintf(`starts_at::date <= $%d::date`, len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " AND " + strings.Join(conds, " AND ")
	}
	rows, err := s.queryRows(ctx,
		`SELECT id::text, facility_id::text, status, starts_at, ends_at
		 FROM facility_bookings WHERE tenant_id = $1`+where+` ORDER BY starts_at DESC, id DESC`,
		args, func(r pgx.Rows) ([]string, error) {
			var id, facilityID, status string
			var starts, ends time.Time
			if err := r.Scan(&id, &facilityID, &status, &starts, &ends); err != nil {
				return nil, err
			}
			return []string{id, facilityID, status, starts.UTC().Format(time.RFC3339), ends.UTC().Format(time.RFC3339)}, nil
		})
	if err != nil {
		return nil, nil, fmt.Errorf("analytics: operational rows: %w", err)
	}
	return []string{"booking_id", "facility_id", "status", "starts_at", "ends_at"}, rows, nil
}

func (s *Service) auditRows(ctx context.Context, tenant string, f reportFilters) ([]string, [][]string, error) {
	args := []any{tenant}
	conds := []string{}
	if f.FromDate != "" {
		args = append(args, f.FromDate)
		conds = append(conds, fmt.Sprintf(`occurred_at::date >= $%d::date`, len(args)))
	}
	if f.ToDate != "" {
		args = append(args, f.ToDate)
		conds = append(conds, fmt.Sprintf(`occurred_at::date <= $%d::date`, len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " AND " + strings.Join(conds, " AND ")
	}
	rows, err := s.queryRows(ctx,
		`SELECT id::text, domain, action, actor_id::text, occurred_at
		 FROM audit_events WHERE tenant_id = $1`+where+` ORDER BY occurred_at DESC, id DESC`,
		args, func(r pgx.Rows) ([]string, error) {
			var id, domain, action string
			var actor *string
			var occurred time.Time
			if err := r.Scan(&id, &domain, &action, &actor, &occurred); err != nil {
				return nil, err
			}
			return []string{id, domain, action, textOrEmpty(actor), occurred.UTC().Format(time.RFC3339)}, nil
		})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []string{"event_id", "domain", "action", "actor_id", "occurred_at"}, [][]string{}, nil
		}
		return nil, nil, fmt.Errorf("analytics: audit rows: %w", err)
	}
	return []string{"event_id", "domain", "action", "actor_id", "occurred_at"}, rows, nil
}
