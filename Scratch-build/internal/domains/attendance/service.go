// Service is the attendance domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant and permission resolve from
// the session's membership, never from a request parameter
// (ADR-011). Tenant-owned reads and writes filter on tenant_id at
// the query boundary.
package attendance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// AuthProvider is the identity interface this module consumes.
type AuthProvider interface {
	LoadSession(ctx context.Context, rawToken string) (*identity.AuthContext, error)
	VerifyCSRF(auth *identity.AuthContext, rawToken string) bool
}

// SlotReader is the timetable interface this module consumes to
// validate a session's slot reference. It is optional: with no
// reader wired, a slot reference is stored as given. The
// *timetable.Service satisfies it.
type SlotReader interface {
	GetSlot(ctx context.Context, auth *identity.AuthContext, slotID string) (*timetable.TimetableSlot, error)
}

// StudentScope is the students-domain interface this module
// consumes to narrow own-scope (parent/student) callers to their
// linked children. It is optional: with no scope wired,
// own-scope callers see nothing (fail closed) and staff readers
// are unaffected. The *students.Service satisfies it.
type StudentScope interface {
	VisibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error)
}

// Service owns attendance persistence and rules.
type Service struct {
	pool         *pgxpool.Pool
	slotReader   SlotReader
	studentScope StudentScope
}

// NewService returns a Service bound to pool. The pool is the
// single shared pool; this module never opens its own connection.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// WithSlotReader wires the timetable reader used to validate slot
// references on session creation.
func (s *Service) WithSlotReader(r SlotReader) *Service {
	s.slotReader = r
	return s
}

// WithStudentScope wires the students-domain scope used to narrow
// parent and student callers to their linked children.
func (s *Service) WithStudentScope(sc StudentScope) *Service {
	s.studentScope = sc
	return s
}

// visibleStudentIDs returns the student ids the caller may see,
// and whether the caller is narrowed at all. Unrestricted
// callers see everything; narrowed callers see only the ids
// returned, and an empty set means they see nothing.
func (s *Service) visibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error) {
	if s.studentScope != nil {
		return s.studentScope.VisibleStudentIDs(ctx, tenant, auth)
	}
	if auth != nil && auth.ActiveMembership != nil && identity.MembershipIsOwnScoped(*auth.ActiveMembership) {
		return []string{}, true, nil
	}
	return nil, false, nil
}

// studentVisible reports whether a narrowed caller may see this
// student id. Unrestricted callers see everything.
func (s *Service) studentVisible(ctx context.Context, tenant string, auth *identity.AuthContext, studentID string) (bool, error) {
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return false, err
	}
	if !narrowed {
		return true, nil
	}
	for _, id := range ids {
		if id == studentID {
			return true, nil
		}
	}
	return false, nil
}

func errAttendance(code string, status int, message string) error {
	return apperrors.New("attendance", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

func validHHMM(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	h, m := s[0:2], s[3:5]
	if h < "00" || h > "23" || m < "00" || m > "59" {
		return false
	}
	for _, c := range s {
		if c != ':' && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// isoWeekday maps Go's Sunday=0 to the schema's ISO 1..7 (Monday=1).
func isoWeekday(d time.Time) int {
	if wd := int(d.Weekday()); wd != 0 {
		return wd
	}
	return 7
}

func parseDate(s string) (time.Time, bool) {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return d, true
}

func validAttendanceStatus(s string) bool {
	switch s {
	case "present", "absent", "late", "excused":
		return true
	}
	return false
}

func requireTenant(auth *identity.AuthContext) (string, error) {
	if auth == nil || auth.ActiveMembership == nil {
		return "", apperrors.New("identity", "identity.forbidden", 403, "no active tenant for this session")
	}
	return auth.ActiveTenantID(), nil
}

func requirePermission(auth *identity.AuthContext, permission string) (string, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return "", err
	}
	if !identity.HasPermission(*auth.ActiveMembership, permission) {
		return "", errForbidden(permission)
	}
	return tenant, nil
}

func paginate(page, pageSize, total int) PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func appendEventTx(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if tx == nil {
		return errors.New("attendance: transaction is nil")
	}
	if e.TenantID == "" || e.EventID == "" || e.EventType == "" {
		return errors.New("attendance: event is missing tenant, id, or type")
	}
	payload, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("attendance: marshal event data: %w", err)
	}
	occurredAt := e.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO outbox_events
			(event_id, event_type, event_version, tenant_id, occurred_at,
			 correlation_id, payload, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending')`,
		e.EventID, e.EventType, e.EventVersion, e.TenantID,
		occurredAt, e.CorrelationID, payload)
	if err != nil {
		return fmt.Errorf("attendance: append outbox event: %w", err)
	}
	return nil
}

func scanSession(row pgx.Row) (AttendanceSession, error) {
	var s AttendanceSession
	var slotID, markedBy *string
	err := row.Scan(&s.ID, &s.TenantID, &s.StructureID, &slotID,
		&s.Date, &s.StartsAt, &s.Status, &markedBy, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return s, err
	}
	s.TimetableSlotID = slotID
	s.MarkedByUserID = markedBy
	return s, nil
}

const sessionColumns = `id::text, tenant_id::text, structure_id::text,
	timetable_slot_id::text, date::text, starts_at, status,
	marked_by_user_id::text, created_at, updated_at`

func scanRecord(row pgx.Row) (AttendanceRecord, error) {
	var r AttendanceRecord
	var markedBy *string
	err := row.Scan(&r.ID, &r.TenantID, &r.SessionID, &r.StudentID,
		&r.Status, &r.Note, &markedBy, &r.MarkedAt, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return r, err
	}
	r.MarkedByUserID = markedBy
	return r, nil
}

const recordColumns = `id::text, tenant_id::text, session_id::text,
	student_id::text, status, note, marked_by_user_id::text,
	marked_at, created_at, updated_at`

func scanCorrection(row pgx.Row) (AttendanceCorrection, error) {
	var c AttendanceCorrection
	var decidedBy *string
	err := row.Scan(&c.ID, &c.TenantID, &c.SessionID, &c.StudentID,
		&c.RequestedStatus, &c.Reason, &c.Status, &c.RequestedByUserID,
		&decidedBy, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return c, err
	}
	c.DecidedByUserID = decidedBy
	return c, nil
}

const correctionColumns = `id::text, tenant_id::text, session_id::text,
	student_id::text, requested_status, reason, status,
	requested_by_user_id::text, decided_by_user_id::text,
	created_at, updated_at`

// sessionByID loads one session of the tenant, or 404. A session
// in another tenant does not exist from this tenant's point of
// view.
func (s *Service) sessionByID(ctx context.Context, q querier, tenantID, sessionID string) (AttendanceSession, error) {
	sess, err := scanSession(q.QueryRow(ctx,
		`SELECT `+sessionColumns+`
		 FROM attendance_sessions WHERE tenant_id = $1 AND id = $2`, tenantID, sessionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sess, errAttendance("attendance.not_found", 404, "Attendance session was not found.")
		}
		return sess, fmt.Errorf("attendance: find session: %w", err)
	}
	return sess, nil
}

// CreateSession creates an attendance session. When a timetable
// slot is named, the slot must exist in the tenant and belong to
// the same structure; a duplicate session for the same slot and
// date is refused.
func (s *Service) CreateSession(ctx context.Context, auth *identity.AuthContext, req AttendanceSessionCreateRequest, correlationID string) (*AttendanceSession, error) {
	// Admins (timetable.manage) open any session. A teacher with
	// attendance.mark may open one only for their own timetable slot,
	// on that slot's weekday and start time — checked after the slot loads.
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	ownSlotOnly := false
	if err != nil {
		if _, markErr := requirePermission(auth, "attendance.mark"); markErr != nil {
			return nil, err
		}
		if req.TimetableSlotID == nil || *req.TimetableSlotID == "" || s.slotReader == nil {
			return nil, err
		}
		tenant = auth.ActiveTenantID()
		ownSlotOnly = true
	}
	_ = correlationID
	if !validUUID(req.StructureID) {
		return nil, errAttendance("attendance.validation_failed", 400, "structure_id must be a UUID")
	}
	if _, ok := parseDate(req.Date); !ok {
		return nil, errAttendance("attendance.validation_failed", 400, "date must be YYYY-MM-DD")
	}
	if !validHHMM(req.StartsAt) {
		return nil, errAttendance("attendance.validation_failed", 400, "starts_at must be HH:MM")
	}
	var slotParam any
	if req.TimetableSlotID != nil && *req.TimetableSlotID != "" {
		if !validUUID(*req.TimetableSlotID) {
			return nil, errAttendance("attendance.validation_failed", 400, "timetable_slot_id must be a UUID")
		}
		if s.slotReader != nil {
			slot, err := s.slotReader.GetSlot(ctx, auth, *req.TimetableSlotID)
			if err != nil {
				return nil, errAttendance("attendance.validation_failed", 400, "timetable slot was not found in the session tenant")
			}
			if slot.StructureID != req.StructureID {
				return nil, errAttendance("attendance.validation_failed", 400, "timetable slot belongs to a different structure")
			}
			if ownSlotOnly {
				d, _ := parseDate(req.Date)
				if slot.StaffUserID != auth.User.ID || isoWeekday(d) != slot.DayOfWeek || slot.StartsAt != req.StartsAt {
					return nil, errForbidden("academics.timetable.manage")
				}
			}
		}
		slotParam = *req.TimetableSlotID
	}
	var existing int
	if slotParam != nil {
		if err := s.pool.QueryRow(ctx,
			`SELECT count(*) FROM attendance_sessions
			 WHERE tenant_id = $1 AND timetable_slot_id = $2 AND date = $3`,
			tenant, slotParam, req.Date).Scan(&existing); err != nil {
			return nil, fmt.Errorf("attendance: check duplicate session: %w", err)
		}
		if existing > 0 {
			return nil, errAttendance("attendance.validation_failed", 400, "a session already exists for this slot on this date")
		}
	} else {
		if err := s.pool.QueryRow(ctx,
			`SELECT count(*) FROM attendance_sessions
			 WHERE tenant_id = $1 AND structure_id = $2 AND date = $3 AND starts_at = $4`,
			tenant, req.StructureID, req.Date, req.StartsAt).Scan(&existing); err != nil {
			return nil, fmt.Errorf("attendance: check duplicate session: %w", err)
		}
		if existing > 0 {
			return nil, errAttendance("attendance.validation_failed", 400, "a session already exists for this structure on this date at this time")
		}
	}
	now := time.Now().UTC()
	sess, err := scanSession(s.pool.QueryRow(ctx,
		`INSERT INTO attendance_sessions
			(id, tenant_id, structure_id, timetable_slot_id, date, starts_at,
			 status, created_at, updated_at, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, 'scheduled', $7, $7, $8, $8)
		 RETURNING `+sessionColumns,
		uuidString(), tenant, req.StructureID, slotParam, req.Date, req.StartsAt, now, auth.User.ID))
	if err != nil {
		return nil, fmt.Errorf("attendance: create session: %w", err)
	}
	return &sess, nil
}

// ListSessions lists sessions of the session tenant.
func (s *Service) ListSessions(ctx context.Context, auth *identity.AuthContext, structureID, date, status string, page, pageSize int) (AttendanceSessionListResponse, error) {
	tenant, err := requirePermission(auth, "attendance.mark")
	if err != nil {
		return AttendanceSessionListResponse{}, err
	}
	conds := []string{"tenant_id = $1"}
	args := []any{tenant}
	next := 2
	if structureID != "" {
		conds = append(conds, fmt.Sprintf("structure_id = $%d", next))
		args = append(args, structureID)
		next++
	}
	if date != "" {
		if _, ok := parseDate(date); !ok {
			return AttendanceSessionListResponse{}, errAttendance("attendance.validation_failed", 400, "date must be YYYY-MM-DD")
		}
		conds = append(conds, fmt.Sprintf("date = $%d", next))
		args = append(args, date)
		next++
	}
	if status != "" {
		switch status {
		case "scheduled", "open", "closed":
		default:
			return AttendanceSessionListResponse{}, errAttendance("attendance.validation_failed", 400, "status must be scheduled, open, or closed")
		}
		conds = append(conds, fmt.Sprintf("status = $%d", next))
		args = append(args, status)
		next++
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM attendance_sessions WHERE `+where, args...).Scan(&total); err != nil {
		return AttendanceSessionListResponse{}, fmt.Errorf("attendance: count sessions: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx,
		`SELECT `+sessionColumns+` FROM attendance_sessions WHERE `+where+
			` ORDER BY date ASC, starts_at ASC, created_at ASC LIMIT $`+fmt.Sprint(next)+` OFFSET $`+fmt.Sprint(next+1),
		args...)
	if err != nil {
		return AttendanceSessionListResponse{}, fmt.Errorf("attendance: list sessions: %w", err)
	}
	defer rows.Close()
	data := []AttendanceSession{}
	for rows.Next() {
		sess, err := scanSession(rows)
		if err != nil {
			return AttendanceSessionListResponse{}, fmt.Errorf("attendance: scan session: %w", err)
		}
		data = append(data, sess)
	}
	if err := rows.Err(); err != nil {
		return AttendanceSessionListResponse{}, err
	}
	return AttendanceSessionListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// GetSession returns one session of the session tenant.
func (s *Service) GetSession(ctx context.Context, auth *identity.AuthContext, sessionID string) (*AttendanceSession, error) {
	tenant, err := requirePermission(auth, "attendance.mark")
	if err != nil {
		return nil, err
	}
	sess, err := s.sessionByID(ctx, s.pool, tenant, sessionID)
	if err != nil {
		return nil, err
	}
	return &sess, nil
}

// listRecordsTx lists every record of a session inside tx, ordered
// by student.
func listRecordsTx(ctx context.Context, tx pgx.Tx, sessionID string) ([]AttendanceRecord, error) {
	rows, err := tx.Query(ctx,
		`SELECT `+recordColumns+` FROM attendance_records
		 WHERE session_id = $1 ORDER BY student_id ASC, created_at ASC`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("attendance: list records: %w", err)
	}
	defer rows.Close()
	data := []AttendanceRecord{}
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return nil, fmt.Errorf("attendance: scan record: %w", err)
		}
		data = append(data, rec)
	}
	return data, rows.Err()
}

// escalateIfThirdConsecutiveAbsence emits
// attendance.absence.escalated when the student's absence just
// marked (or just applied by a correction) is the third consecutive
// absent session for that structure: the last three marked sessions
// are absent and the fourth, when one exists, is not absent. The
// check runs inside the caller's transaction, so the event lands
// atomically with the change.
func escalateIfThirdConsecutiveAbsence(ctx context.Context, tx pgx.Tx, tenantID, sessionID, studentID, structureID, correlationID string) error {
	rows, err := tx.Query(ctx,
		`SELECT r.status FROM attendance_records r
		 JOIN attendance_sessions s ON s.id = r.session_id
		 WHERE r.tenant_id = $1 AND r.student_id = $2 AND s.structure_id = $3
		 ORDER BY s.date DESC, s.starts_at DESC, r.marked_at DESC LIMIT 4`,
		tenantID, studentID, structureID)
	if err != nil {
		return fmt.Errorf("attendance: check consecutive absences: %w", err)
	}
	defer rows.Close()
	statuses := []string{}
	for rows.Next() {
		var st string
		if err := rows.Scan(&st); err != nil {
			return fmt.Errorf("attendance: scan absence status: %w", err)
		}
		statuses = append(statuses, st)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(statuses) < 3 {
		return nil
	}
	for _, st := range statuses[:3] {
		if st != "absent" {
			return nil
		}
	}
	if len(statuses) == 4 && statuses[3] == "absent" {
		return nil
	}
	now := time.Now().UTC()
	return appendEventTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "attendance.absence.escalated", EventVersion: 1,
		TenantID: tenantID, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"session_id": sessionID, "student_id": studentID,
			"structure_id": structureID, "reason": "consecutive_absences",
		},
	})
}

// upsertRecordTx inserts or replaces one record for a student in a
// session inside tx. It is the shared write path for marking and
// for correction approval, so both land the same record shape.
func upsertRecordTx(ctx context.Context, tx pgx.Tx, tenantID, sessionID, studentID, status, note, markedBy string, markedAt time.Time) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO attendance_records
			(id, tenant_id, session_id, student_id, status, note,
			 marked_by_user_id, marked_at, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $8)
		 ON CONFLICT (session_id, student_id) DO UPDATE SET
			status = EXCLUDED.status, note = EXCLUDED.note,
			marked_by_user_id = EXCLUDED.marked_by_user_id,
			marked_at = EXCLUDED.marked_at, updated_at = EXCLUDED.updated_at`,
		uuidString(), tenantID, sessionID, studentID, status, note, markedBy, markedAt)
	if err != nil {
		return fmt.Errorf("attendance: upsert record: %w", err)
	}
	return nil
}

// Mark marks attendance for a session. Resubmitting replaces the
// session marks. A closed session cannot be marked directly; a
// correction is the path for closed sessions. Marking a scheduled
// session opens it.
func (s *Service) Mark(ctx context.Context, auth *identity.AuthContext, sessionID string, req AttendanceMarkRequest, correlationID string) (AttendanceRecordListResponse, error) {
	tenant, err := requirePermission(auth, "attendance.mark")
	if err != nil {
		return AttendanceRecordListResponse{}, err
	}
	if len(req.Records) == 0 {
		return AttendanceRecordListResponse{}, errAttendance("attendance.validation_failed", 400, "records must not be empty")
	}
	seen := map[string]bool{}
	for _, rec := range req.Records {
		if !validUUID(rec.StudentID) {
			return AttendanceRecordListResponse{}, errAttendance("attendance.validation_failed", 400, "student_id must be a UUID")
		}
		if !validAttendanceStatus(rec.Status) {
			return AttendanceRecordListResponse{}, errAttendance("attendance.validation_failed", 400, "status must be present, absent, late, or excused")
		}
		if len(rec.Note) > 500 {
			return AttendanceRecordListResponse{}, errAttendance("attendance.validation_failed", 400, "note must be at most 500 characters")
		}
		if seen[rec.StudentID] {
			return AttendanceRecordListResponse{}, errAttendance("attendance.validation_failed", 400, "one record per student")
		}
		seen[rec.StudentID] = true
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AttendanceRecordListResponse{}, fmt.Errorf("attendance: begin mark tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	sess, err := s.sessionByID(ctx, tx, tenant, sessionID)
	if err != nil {
		return AttendanceRecordListResponse{}, err
	}
	if sess.Status == "closed" {
		return AttendanceRecordListResponse{}, errAttendance("attendance.session_closed", 409, "A closed session cannot be marked directly; request a correction instead.")
	}
	now := time.Now().UTC()
	if _, err := tx.Exec(ctx,
		`DELETE FROM attendance_records WHERE session_id = $1`, sessionID); err != nil {
		return AttendanceRecordListResponse{}, fmt.Errorf("attendance: replace records: %w", err)
	}
	for _, rec := range req.Records {
		if err := upsertRecordTx(ctx, tx, tenant, sessionID, rec.StudentID, rec.Status, rec.Note, auth.User.ID, now); err != nil {
			return AttendanceRecordListResponse{}, err
		}
	}
	newStatus := sess.Status
	if newStatus == "scheduled" {
		newStatus = "open"
	}
	if _, err := tx.Exec(ctx,
		`UPDATE attendance_sessions SET status = $1, marked_by_user_id = $2,
		 updated_at = $3, updated_by_user_id = $2 WHERE id = $4`,
		newStatus, auth.User.ID, now, sessionID); err != nil {
		return AttendanceRecordListResponse{}, fmt.Errorf("attendance: open session: %w", err)
	}
	if err := appendEventTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "attendance.marked", EventVersion: 1,
		TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"session_id": sessionID, "structure_id": sess.StructureID,
			"date": sess.Date, "marked_by_user_id": auth.User.ID,
		},
	}); err != nil {
		return AttendanceRecordListResponse{}, err
	}
	for _, rec := range req.Records {
		if rec.Status != "absent" {
			continue
		}
		if err := escalateIfThirdConsecutiveAbsence(ctx, tx, tenant, sessionID, rec.StudentID, sess.StructureID, correlationID); err != nil {
			return AttendanceRecordListResponse{}, err
		}
	}
	data, err := listRecordsTx(ctx, tx, sessionID)
	if err != nil {
		return AttendanceRecordListResponse{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AttendanceRecordListResponse{}, fmt.Errorf("attendance: commit mark tx: %w", err)
	}
	pageSize := len(data)
	if pageSize == 0 {
		pageSize = 20
	}
	return AttendanceRecordListResponse{Data: data, Pagination: paginate(1, pageSize, len(data))}, nil
}

// Close closes an attendance session. A scheduled session and an
// open session may both close; closing finalises the session, so
// a closed session cannot be closed again and cannot be marked
// directly (a correction is the path for closed sessions).
// Closing touches no record and no marked_by: a session closed
// without marking stays unmarked.
func (s *Service) Close(ctx context.Context, auth *identity.AuthContext, sessionID string, correlationID string) (*AttendanceSession, error) {
	tenant, err := requirePermission(auth, "attendance.mark")
	if err != nil {
		return nil, err
	}
	_ = correlationID
	sess, err := s.sessionByID(ctx, s.pool, tenant, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.Status == "closed" {
		return nil, errAttendance("attendance.session_closed", 409, "Attendance session is already closed.")
	}
	now := time.Now().UTC()
	closed, err := scanSession(s.pool.QueryRow(ctx,
		`UPDATE attendance_sessions SET status = 'closed',
		 updated_at = $1, updated_by_user_id = $2 WHERE id = $3
		 RETURNING `+sessionColumns,
		now, auth.User.ID, sessionID))
	if err != nil {
		return nil, fmt.Errorf("attendance: close session: %w", err)
	}
	return &closed, nil
}

// ListRecords lists the records of one session of the tenant.
func (s *Service) ListRecords(ctx context.Context, auth *identity.AuthContext, sessionID string, page, pageSize int) (AttendanceRecordListResponse, error) {
	tenant, err := requirePermission(auth, "attendance.mark")
	if err != nil {
		return AttendanceRecordListResponse{}, err
	}
	if _, err := s.sessionByID(ctx, s.pool, tenant, sessionID); err != nil {
		return AttendanceRecordListResponse{}, err
	}
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM attendance_records WHERE tenant_id = $1 AND session_id = $2`,
		tenant, sessionID).Scan(&total); err != nil {
		return AttendanceRecordListResponse{}, fmt.Errorf("attendance: count records: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+recordColumns+` FROM attendance_records
		 WHERE tenant_id = $1 AND session_id = $2
		 ORDER BY student_id ASC, created_at ASC LIMIT $3 OFFSET $4`,
		tenant, sessionID, pageSize, (page-1)*pageSize)
	if err != nil {
		return AttendanceRecordListResponse{}, fmt.Errorf("attendance: list records: %w", err)
	}
	defer rows.Close()
	data := []AttendanceRecord{}
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return AttendanceRecordListResponse{}, fmt.Errorf("attendance: scan record: %w", err)
		}
		data = append(data, rec)
	}
	if err := rows.Err(); err != nil {
		return AttendanceRecordListResponse{}, err
	}
	return AttendanceRecordListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// Summary returns the derived per-student summary over a date
// range. total_sessions counts distinct sessions in the range
// where the student has a record; a session with no record is
// neither present nor absent. from defaults to the earliest
// session date in the tenant and to defaults to today. An
// own-scope caller (parent/student) asking for another family's
// child gets 404, never the summary.
func (s *Service) Summary(ctx context.Context, auth *identity.AuthContext, studentID, from, to string) (*AttendanceSummary, error) {
	tenant, err := requirePermission(auth, "students.record.read")
	if err != nil {
		return nil, err
	}
	if !validUUID(studentID) {
		return nil, errAttendance("attendance.validation_failed", 400, "student_id must be a UUID")
	}
	visible, err := s.studentVisible(ctx, tenant, auth, studentID)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, errAttendance("attendance.not_found", 404, "Student was not found.")
	}
	if from != "" {
		if _, ok := parseDate(from); !ok {
			return nil, errAttendance("attendance.validation_failed", 400, "from must be YYYY-MM-DD")
		}
	}
	if to != "" {
		if _, ok := parseDate(to); !ok {
			return nil, errAttendance("attendance.validation_failed", 400, "to must be YYYY-MM-DD")
		}
	}
	if from == "" || to == "" {
		var earliest, latest *string
		if err := s.pool.QueryRow(ctx,
			`SELECT min(date)::text, max(date)::text FROM attendance_sessions WHERE tenant_id = $1`,
			tenant).Scan(&earliest, &latest); err != nil {
			return nil, fmt.Errorf("attendance: summary range: %w", err)
		}
		today := time.Now().UTC().Format("2006-01-02")
		if from == "" {
			if earliest != nil {
				from = *earliest
			} else {
				from = today
			}
		}
		if to == "" {
			to = today
		}
	}
	if from > to {
		return nil, errAttendance("attendance.validation_failed", 400, "from must not be after to")
	}
	rows, err := s.pool.Query(ctx,
		`SELECT r.status, count(*) FROM attendance_records r
		 JOIN attendance_sessions s ON s.id = r.session_id
		 WHERE r.tenant_id = $1 AND r.student_id = $2
		   AND s.date >= $3 AND s.date <= $4
		 GROUP BY r.status`,
		tenant, studentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("attendance: summary counts: %w", err)
	}
	defer rows.Close()
	summary := &AttendanceSummary{StudentID: studentID, From: from, To: to}
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, fmt.Errorf("attendance: scan summary: %w", err)
		}
		summary.TotalSessions += n
		switch status {
		case "present":
			summary.Present = n
		case "absent":
			summary.Absent = n
		case "late":
			summary.Late = n
		case "excused":
			summary.Excused = n
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if summary.TotalSessions > 0 {
		pct := float64(summary.Present+summary.Late) * 100 / float64(summary.TotalSessions)
		pct = math.Round(pct*100) / 100
		summary.AttendancePercentage = &pct
	}
	return summary, nil
}

// CreateCorrection requests a correction. It never edits a record:
// the record changes only when the correction is approved. The
// student must already have a record in the session, and at most
// one requested correction may be open per student per session.
func (s *Service) CreateCorrection(ctx context.Context, auth *identity.AuthContext, req AttendanceCorrectionCreateRequest) (*AttendanceCorrection, error) {
	tenant, err := requirePermission(auth, "attendance.correct")
	if err != nil {
		return nil, err
	}
	if !validUUID(req.SessionID) || !validUUID(req.StudentID) {
		return nil, errAttendance("attendance.validation_failed", 400, "session_id and student_id must be UUIDs")
	}
	if !validAttendanceStatus(req.RequestedStatus) {
		return nil, errAttendance("attendance.validation_failed", 400, "requested_status must be present, absent, late, or excused")
	}
	if strings.TrimSpace(req.Reason) == "" || len(req.Reason) > 1000 {
		return nil, errAttendance("attendance.validation_failed", 400, "reason is required and must be at most 1000 characters")
	}
	if _, err := s.sessionByID(ctx, s.pool, tenant, req.SessionID); err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok && appErr.Code == "attendance.not_found" {
			return nil, errAttendance("attendance.validation_failed", 400, "attendance session was not found in the session tenant")
		}
		return nil, err
	}
	var recordCount int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM attendance_records WHERE tenant_id = $1 AND session_id = $2 AND student_id = $3`,
		tenant, req.SessionID, req.StudentID).Scan(&recordCount); err != nil {
		return nil, fmt.Errorf("attendance: find record for correction: %w", err)
	}
	if recordCount == 0 {
		return nil, errAttendance("attendance.validation_failed", 400, "the student has no attendance record in this session")
	}
	var pending int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM attendance_corrections
		 WHERE session_id = $1 AND student_id = $2 AND status = 'requested'`,
		req.SessionID, req.StudentID).Scan(&pending); err != nil {
		return nil, fmt.Errorf("attendance: check pending correction: %w", err)
	}
	if pending > 0 {
		return nil, errAttendance("attendance.validation_failed", 400, "a requested correction already exists for this student in this session")
	}
	now := time.Now().UTC()
	corr, err := scanCorrection(s.pool.QueryRow(ctx,
		`INSERT INTO attendance_corrections
			(id, tenant_id, session_id, student_id, requested_status, reason,
			 status, requested_by_user_id, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, 'requested', $7, $8, $8)
		 RETURNING `+correctionColumns,
		uuidString(), tenant, req.SessionID, req.StudentID, req.RequestedStatus,
		req.Reason, auth.User.ID, now))
	if err != nil {
		return nil, fmt.Errorf("attendance: create correction: %w", err)
	}
	return &corr, nil
}

// ListCorrections lists correction requests of the session tenant.
func (s *Service) ListCorrections(ctx context.Context, auth *identity.AuthContext, status string, page, pageSize int) (AttendanceCorrectionListResponse, error) {
	tenant, err := requirePermission(auth, "attendance.correct")
	if err != nil {
		return AttendanceCorrectionListResponse{}, err
	}
	conds := []string{"tenant_id = $1"}
	args := []any{tenant}
	next := 2
	if status != "" {
		switch status {
		case "requested", "approved", "rejected":
		default:
			return AttendanceCorrectionListResponse{}, errAttendance("attendance.validation_failed", 400, "status must be requested, approved, or rejected")
		}
		conds = append(conds, fmt.Sprintf("status = $%d", next))
		args = append(args, status)
		next++
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM attendance_corrections WHERE `+where, args...).Scan(&total); err != nil {
		return AttendanceCorrectionListResponse{}, fmt.Errorf("attendance: count corrections: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx,
		`SELECT `+correctionColumns+` FROM attendance_corrections WHERE `+where+
			` ORDER BY created_at DESC LIMIT $`+fmt.Sprint(next)+` OFFSET $`+fmt.Sprint(next+1),
		args...)
	if err != nil {
		return AttendanceCorrectionListResponse{}, fmt.Errorf("attendance: list corrections: %w", err)
	}
	defer rows.Close()
	data := []AttendanceCorrection{}
	for rows.Next() {
		corr, err := scanCorrection(rows)
		if err != nil {
			return AttendanceCorrectionListResponse{}, fmt.Errorf("attendance: scan correction: %w", err)
		}
		data = append(data, corr)
	}
	if err := rows.Err(); err != nil {
		return AttendanceCorrectionListResponse{}, err
	}
	return AttendanceCorrectionListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// DecideCorrection approves or rejects a requested correction.
// Approving applies the requested status to the record and emits
// attendance.corrected, in the same transaction as the decision.
// Rejecting changes no record. The approval trail (decided_by and
// decided_at) is stored on the correction either way.
func (s *Service) DecideCorrection(ctx context.Context, auth *identity.AuthContext, correctionID string, req AttendanceCorrectionApproveRequest, correlationID string) (*AttendanceCorrection, error) {
	tenant, err := requirePermission(auth, "attendance.correct")
	if err != nil {
		return nil, err
	}
	if req.Decision != "approved" && req.Decision != "rejected" {
		return nil, errAttendance("attendance.validation_failed", 400, "decision must be approved or rejected")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("attendance: begin decide tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	corr, err := scanCorrection(tx.QueryRow(ctx,
		`SELECT `+correctionColumns+`
		 FROM attendance_corrections WHERE tenant_id = $1 AND id = $2`, tenant, correctionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errAttendance("attendance.not_found", 404, "Attendance correction was not found.")
		}
		return nil, fmt.Errorf("attendance: find correction: %w", err)
	}
	if corr.Status != "requested" {
		return nil, errAttendance("attendance.correction_wrong_state", 409, "Only requested corrections may be decided.")
	}
	now := time.Now().UTC()
	if req.Decision == "approved" {
		var note string
		if err := tx.QueryRow(ctx,
			`SELECT note FROM attendance_records WHERE session_id = $1 AND student_id = $2`,
			corr.SessionID, corr.StudentID).Scan(&note); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("attendance: read record note: %w", err)
		}
		if err := upsertRecordTx(ctx, tx, tenant, corr.SessionID, corr.StudentID, corr.RequestedStatus, note, auth.User.ID, now); err != nil {
			return nil, err
		}
		sess, err := s.sessionByID(ctx, tx, tenant, corr.SessionID)
		if err != nil {
			return nil, err
		}
		if corr.RequestedStatus == "absent" {
			if err := escalateIfThirdConsecutiveAbsence(ctx, tx, tenant, corr.SessionID, corr.StudentID, sess.StructureID, correlationID); err != nil {
				return nil, err
			}
		}
		if err := appendEventTx(ctx, tx, events.Event{
			EventID: uuidString(), EventType: "attendance.corrected", EventVersion: 1,
			TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
			Data: map[string]any{
				"correction_id": corr.ID, "session_id": corr.SessionID,
				"student_id": corr.StudentID, "decided_by_user_id": auth.User.ID,
			},
		}); err != nil {
			return nil, err
		}
	}
	decided, err := scanCorrection(tx.QueryRow(ctx,
		`UPDATE attendance_corrections
		 SET status = $1, decided_by_user_id = $2, decided_at = $3, updated_at = $3
		 WHERE tenant_id = $4 AND id = $5
		 RETURNING `+correctionColumns,
		req.Decision, auth.User.ID, now, tenant, corr.ID))
	if err != nil {
		return nil, fmt.Errorf("attendance: decide correction: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("attendance: commit decide tx: %w", err)
	}
	return &decided, nil
}
