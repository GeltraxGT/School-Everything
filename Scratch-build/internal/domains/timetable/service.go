// Service is the timetable domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant and permission resolve from
// the session's membership, never from a request parameter
// (ADR-011). Tenant-owned reads and writes filter on tenant_id at
// the query boundary.
package timetable

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// AuthProvider is the identity interface this module consumes. The
// concrete provider is *identity.Service; the interface keeps the
// module testable and keeps the dependency direction one way:
// timetable depends on identity, never the reverse.
type AuthProvider interface {
	LoadSession(ctx context.Context, rawToken string) (*identity.AuthContext, error)
	VerifyCSRF(auth *identity.AuthContext, rawToken string) bool
}

// Service owns timetable persistence and rules.
type Service struct {
	pool         *pgxpool.Pool
	studentScope StudentScope
}

// StudentScope is the students-domain interface that says which
// students a caller may see. *students.Service satisfies it.
type StudentScope interface {
	VisibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error)
}

// WithStudentScope wires the scope that keeps a parent to their own
// children. Without it the student timetable refuses every caller.
func (s *Service) WithStudentScope(sc StudentScope) *Service {
	s.studentScope = sc
	return s
}

// NewService returns a Service bound to pool. The pool is the
// single shared pool; this module never opens its own connection.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func errTimetable(code string, status int, message string) error {
	return apperrors.New("timetable", code, status, message)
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

func parseDate(s string) (time.Time, bool) {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return d, true
}

// dayOfWeek converts time.Weekday to the contract numbering:
// Monday is 1 and Sunday is 7.
func dayOfWeek(d time.Time) int {
	w := int(d.Weekday())
	if w == 0 {
		return 7
	}
	return w
}

// requireTenant returns the session tenant or a 403. A request
// with no active tenant may touch no tenant data.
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

// requireAnyPermission returns the session tenant when the
// membership holds any one of the listed permissions. Timetable
// reads accept either the manage permission or the structure
// read permission, so a teacher (who holds
// academics.structure.read but not academics.timetable.manage)
// can read slots; writes still require manage alone. A caller
// with none of the permissions is refused naming every listed
// permission.
func requireAnyPermission(auth *identity.AuthContext, permissions ...string) (string, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return "", err
	}
	for _, p := range permissions {
		if identity.HasPermission(*auth.ActiveMembership, p) {
			return tenant, nil
		}
	}
	return "", errForbidden(strings.Join(permissions, " or "))
}

func paginate(page, pageSize, total int) PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

// querier is the common Query shape of *pgxpool.Pool and pgx.Tx,
// so conflict checks run identically outside and inside a write
// transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func appendEventTx(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if tx == nil {
		return errors.New("timetable: transaction is nil")
	}
	if e.TenantID == "" || e.EventID == "" || e.EventType == "" {
		return errors.New("timetable: event is missing tenant, id, or type")
	}
	payload, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("timetable: marshal event data: %w", err)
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
		return fmt.Errorf("timetable: append outbox event: %w", err)
	}
	return nil
}

// slotRow is one row from timetable_slots.
type slotRow struct {
	slot TimetableSlot
}

func scanSlot(row pgx.Row) (TimetableSlot, error) {
	var s TimetableSlot
	var room string
	var termID *string
	err := row.Scan(&s.ID, &s.TenantID, &s.StructureID, &s.SubjectID,
		&s.StaffUserID, &s.DayOfWeek, &s.StartsAt, &s.EndsAt, &room,
		&s.Status, &termID, &s.AcademicYearID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return s, err
	}
	s.Room = room
	s.TermID = termID
	return s, nil
}

const slotColumns = `id::text, tenant_id::text, structure_id::text, subject_id::text,
	staff_user_id::text, day_of_week, starts_at, ends_at, room, status,
	term_id::text, academic_year_id::text, created_at, updated_at`

// findConflicts returns every live slot in the tenant that overlaps
// the proposed time on the same day of week for the same teacher,
// the same room, or the same structure. Cancelled slots never
// conflict. One existing slot can yield up to three conflicts, one
// per kind, each naming the existing slot.
func findConflicts(ctx context.Context, q querier, tenantID string, req TimetableConflictCheckRequest) ([]TimetableConflict, error) {
	rows, err := q.Query(ctx,
		`SELECT id::text, staff_user_id::text, room, structure_id::text
		 FROM timetable_slots
		 WHERE tenant_id = $1 AND day_of_week = $2 AND status <> 'cancelled'
		   AND starts_at < $3 AND ends_at > $4`,
		tenantID, req.DayOfWeek, req.EndsAt, req.StartsAt)
	if err != nil {
		return nil, fmt.Errorf("timetable: find conflicts: %w", err)
	}
	defer rows.Close()
	conflicts := []TimetableConflict{}
	for rows.Next() {
		var id, staff, room, structure string
		if err := rows.Scan(&id, &staff, &room, &structure); err != nil {
			return nil, fmt.Errorf("timetable: scan conflict: %w", err)
		}
		if req.ExcludeSlotID != nil && *req.ExcludeSlotID == id {
			continue
		}
		slotID := id
		if staff == req.StaffUserID {
			conflicts = append(conflicts, TimetableConflict{
				ConflictType: "teacher",
				Message:      "the teacher already has a slot at this time",
				SlotID:       &slotID,
			})
		}
		if req.Room != "" && room != "" && room == req.Room {
			conflicts = append(conflicts, TimetableConflict{
				ConflictType: "room",
				Message:      "the room is already booked at this time",
				SlotID:       &slotID,
			})
		}
		if structure == req.StructureID {
			conflicts = append(conflicts, TimetableConflict{
				ConflictType: "structure",
				Message:      "the structure already has a slot at this time",
				SlotID:       &slotID,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return conflicts, nil
}

func validateSlotTimes(day int, starts, ends string) error {
	if day < 1 || day > 7 {
		return errTimetable("timetable.validation_failed", 400, "day_of_week must be between 1 and 7")
	}
	if !validHHMM(starts) || !validHHMM(ends) {
		return errTimetable("timetable.validation_failed", 400, "starts_at and ends_at must be HH:MM")
	}
	if starts >= ends {
		return errTimetable("timetable.validation_failed", 400, "starts_at must be before ends_at")
	}
	return nil
}

func validateSlotIDs(req TimetableSlotCreateRequest) error {
	for _, id := range []string{req.StructureID, req.SubjectID, req.StaffUserID, req.AcademicYearID} {
		if !validUUID(id) {
			return errTimetable("timetable.validation_failed", 400, "structure_id, subject_id, staff_user_id, and academic_year_id must be UUIDs")
		}
	}
	if req.TermID != nil && *req.TermID != "" && !validUUID(*req.TermID) {
		return errTimetable("timetable.validation_failed", 400, "term_id must be a UUID")
	}
	if len(req.Room) > 64 {
		return errTimetable("timetable.validation_failed", 400, "room must be at most 64 characters")
	}
	return nil
}

// CheckConflicts checks a proposed slot without creating it.
func (s *Service) CheckConflicts(ctx context.Context, auth *identity.AuthContext, req TimetableConflictCheckRequest) (TimetableConflictListResponse, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return TimetableConflictListResponse{}, err
	}
	if !validUUID(req.StructureID) || !validUUID(req.StaffUserID) {
		return TimetableConflictListResponse{}, errTimetable("timetable.validation_failed", 400, "structure_id and staff_user_id must be UUIDs")
	}
	if req.ExcludeSlotID != nil && *req.ExcludeSlotID != "" && !validUUID(*req.ExcludeSlotID) {
		return TimetableConflictListResponse{}, errTimetable("timetable.validation_failed", 400, "exclude_slot_id must be a UUID")
	}
	if err := validateSlotTimes(req.DayOfWeek, req.StartsAt, req.EndsAt); err != nil {
		return TimetableConflictListResponse{}, err
	}
	conflicts, err := findConflicts(ctx, s.pool, tenant, req)
	if err != nil {
		return TimetableConflictListResponse{}, err
	}
	return TimetableConflictListResponse{Data: conflicts, HasConflict: len(conflicts) > 0}, nil
}

// CreateSlot creates a slot after the conflict check. A conflicting
// slot is refused with 409, never created.
func (s *Service) CreateSlot(ctx context.Context, auth *identity.AuthContext, req TimetableSlotCreateRequest, correlationID string) (*TimetableSlot, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return nil, err
	}
	if err := validateSlotIDs(req); err != nil {
		return nil, err
	}
	if err := validateSlotTimes(req.DayOfWeek, req.StartsAt, req.EndsAt); err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("timetable: begin create tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	conflicts, err := findConflicts(ctx, tx, tenant, TimetableConflictCheckRequest{
		StructureID: req.StructureID, StaffUserID: req.StaffUserID,
		DayOfWeek: req.DayOfWeek, StartsAt: req.StartsAt, EndsAt: req.EndsAt, Room: req.Room,
	})
	if err != nil {
		return nil, err
	}
	if len(conflicts) > 0 {
		return nil, errTimetable("timetable.conflict", 409, "The slot conflicts with an existing slot for the teacher, room, or structure.")
	}
	now := time.Now().UTC()
	id := uuidString()
	room := req.Room
	var termParam any
	if req.TermID != nil {
		termParam = *req.TermID
	}
	slot, err := scanSlot(tx.QueryRow(ctx,
		`INSERT INTO timetable_slots
			(id, tenant_id, structure_id, subject_id, staff_user_id, day_of_week,
			 starts_at, ends_at, room, status, term_id, academic_year_id,
			 created_at, updated_at, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'scheduled', $10, $11, $12, $12, $13, $13)
		 RETURNING `+slotColumns,
		id, tenant, req.StructureID, req.SubjectID, req.StaffUserID, req.DayOfWeek,
		req.StartsAt, req.EndsAt, room, termParam, req.AcademicYearID, now, auth.User.ID))
	if err != nil {
		return nil, fmt.Errorf("timetable: create slot: %w", err)
	}
	if err := appendEventTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "timetable.slot.created", EventVersion: 1,
		TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"slot_id": slot.ID, "structure_id": slot.StructureID,
			"subject_id": slot.SubjectID, "staff_user_id": slot.StaffUserID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("timetable: commit create tx: %w", err)
	}
	return &slot, nil
}

// slotByID loads one slot of the tenant, or 404. A slot in another
// tenant does not exist from this tenant's point of view.
func (s *Service) slotByID(ctx context.Context, q querier, tenantID, slotID string) (TimetableSlot, error) {
	slot, err := scanSlot(q.QueryRow(ctx,
		`SELECT `+slotColumns+`
		 FROM timetable_slots WHERE tenant_id = $1 AND id = $2`, tenantID, slotID))
	// QueryRow on a pool returns a row whose Scan reports ErrNoRows;
	// the same shape holds for a tx row.
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return slot, errTimetable("timetable.not_found", 404, "Timetable slot was not found.")
		}
		return slot, fmt.Errorf("timetable: find slot: %w", err)
	}
	return slot, nil
}

// GetSlot returns one slot of the session tenant.
func (s *Service) GetSlot(ctx context.Context, auth *identity.AuthContext, slotID string) (*TimetableSlot, error) {
	tenant, err := requireAnyPermission(auth, "academics.timetable.manage", "academics.structure.read")
	if err != nil {
		return nil, err
	}
	slot, err := s.slotByID(ctx, s.pool, tenant, slotID)
	if err != nil {
		return nil, err
	}
	return &slot, nil
}

// ListSlots lists slots of the session tenant, with the contract
// filters. An empty filter value means no filter on that field.
func (s *Service) ListSlots(ctx context.Context, auth *identity.AuthContext, structureID, staffUserID, room string, dayOfWeek int, page, pageSize int) (TimetableSlotListResponse, error) {
	tenant, err := requireAnyPermission(auth, "academics.timetable.manage", "academics.structure.read")
	if err != nil {
		return TimetableSlotListResponse{}, err
	}
	conds := []string{"tenant_id = $1"}
	args := []any{tenant}
	next := 2
	add := func(cond string, v any) {
		conds = append(conds, fmt.Sprintf(cond, next))
		args = append(args, v)
		next++
	}
	if structureID != "" {
		add("structure_id = $%d", structureID)
	}
	if staffUserID != "" {
		add("staff_user_id = $%d", staffUserID)
	}
	if room != "" {
		add("room = $%d", room)
	}
	if dayOfWeek >= 1 && dayOfWeek <= 7 {
		add("day_of_week = $%d", dayOfWeek)
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM timetable_slots WHERE `+where, args...).Scan(&total); err != nil {
		return TimetableSlotListResponse{}, fmt.Errorf("timetable: count slots: %w", err)
	}
	limitArg, offsetArg := next, next+1
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx,
		`SELECT `+slotColumns+` FROM timetable_slots WHERE `+where+
			` ORDER BY day_of_week ASC, starts_at ASC, created_at ASC LIMIT $`+fmt.Sprint(limitArg)+` OFFSET $`+fmt.Sprint(offsetArg),
		args...)
	if err != nil {
		return TimetableSlotListResponse{}, fmt.Errorf("timetable: list slots: %w", err)
	}
	defer rows.Close()
	data := []TimetableSlot{}
	for rows.Next() {
		slot, err := scanSlot(rows)
		if err != nil {
			return TimetableSlotListResponse{}, fmt.Errorf("timetable: scan slot: %w", err)
		}
		data = append(data, slot)
	}
	if err := rows.Err(); err != nil {
		return TimetableSlotListResponse{}, err
	}
	return TimetableSlotListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// StudentTimetable returns the weekly periods of one student's class,
// for the student, a linked parent, or staff who may read the record.
// A student the caller may not see is not found, like in the students
// domain, so the answer never confirms that the id exists.
func (s *Service) StudentTimetable(ctx context.Context, auth *identity.AuthContext, studentID string) (*StudentTimetableResponse, error) {
	tenant, err := requirePermission(auth, "students.record.read")
	if err != nil {
		return nil, err
	}
	if s.studentScope == nil {
		return nil, errTimetable("timetable.scope_unavailable", 503, "student scope is not configured")
	}
	notFound := errTimetable("timetable.not_found", 404, "Student was not found.")
	if !validUUID(studentID) {
		return nil, notFound
	}
	visible, limited, err := s.studentScope.VisibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return nil, err
	}
	if limited && !slices.Contains(visible, strings.ToLower(studentID)) {
		return nil, notFound
	}
	res := StudentTimetableResponse{StudentID: studentID, Data: []StudentTimetableSlot{}}
	err = s.pool.QueryRow(ctx,
		`SELECT COALESCE(a.name, '') FROM students st
		 LEFT JOIN academic_structures a ON a.id = st.structure_id AND a.tenant_id = st.tenant_id
		 WHERE st.tenant_id = $1 AND st.id = $2`, tenant, studentID).Scan(&res.ClassName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, notFound
	}
	if err != nil {
		return nil, fmt.Errorf("timetable: find student class: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`SELECT t.id::text, t.day_of_week, t.starts_at, t.ends_at,
			COALESCE(sub.name, ''), COALESCE(u.display_name, ''), t.room
		 FROM students st
		 JOIN timetable_slots t ON t.tenant_id = st.tenant_id
			AND t.structure_id = st.structure_id AND t.academic_year_id = st.academic_year_id
		 LEFT JOIN subjects sub ON sub.id = t.subject_id AND sub.tenant_id = t.tenant_id
		 LEFT JOIN users u ON u.id = t.staff_user_id
		 WHERE st.tenant_id = $1 AND st.id = $2 AND t.status <> 'cancelled'
		 ORDER BY t.day_of_week, t.starts_at`, tenant, studentID)
	if err != nil {
		return nil, fmt.Errorf("timetable: student slots: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var x StudentTimetableSlot
		if err := rows.Scan(&x.ID, &x.DayOfWeek, &x.StartsAt, &x.EndsAt, &x.SubjectName, &x.TeacherName, &x.Room); err != nil {
			return nil, fmt.Errorf("timetable: scan student slot: %w", err)
		}
		res.Data = append(res.Data, x)
	}
	return &res, rows.Err()
}

// UpdateSlot applies the allowlisted PATCH fields. The resulting
// slot is conflict-checked against every other live slot; a
// conflicting change is refused with 409 and nothing is written.
func (s *Service) UpdateSlot(ctx context.Context, auth *identity.AuthContext, slotID string, req TimetableSlotUpdateRequest, correlationID string) (*TimetableSlot, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("timetable: begin update tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	slot, err := s.slotByID(ctx, tx, tenant, slotID)
	if err != nil {
		return nil, err
	}
	if req.DayOfWeek != nil {
		slot.DayOfWeek = *req.DayOfWeek
	}
	if req.StartsAt != nil {
		slot.StartsAt = *req.StartsAt
	}
	if req.EndsAt != nil {
		slot.EndsAt = *req.EndsAt
	}
	if req.Room != nil {
		slot.Room = *req.Room
	}
	if req.StaffUserID != nil {
		if !validUUID(*req.StaffUserID) {
			return nil, errTimetable("timetable.validation_failed", 400, "staff_user_id must be a UUID")
		}
		slot.StaffUserID = *req.StaffUserID
	}
	if req.SubjectID != nil {
		if !validUUID(*req.SubjectID) {
			return nil, errTimetable("timetable.validation_failed", 400, "subject_id must be a UUID")
		}
		slot.SubjectID = *req.SubjectID
	}
	if req.Status != nil {
		switch *req.Status {
		case "scheduled", "cancelled", "substituted":
			slot.Status = *req.Status
		default:
			return nil, errTimetable("timetable.validation_failed", 400, "status must be scheduled, cancelled, or substituted")
		}
	}
	if err := validateSlotTimes(slot.DayOfWeek, slot.StartsAt, slot.EndsAt); err != nil {
		return nil, err
	}
	if len(slot.Room) > 64 {
		return nil, errTimetable("timetable.validation_failed", 400, "room must be at most 64 characters")
	}
	if slot.Status != "cancelled" {
		exclude := slot.ID
		conflicts, err := findConflicts(ctx, tx, tenant, TimetableConflictCheckRequest{
			StructureID: slot.StructureID, StaffUserID: slot.StaffUserID,
			DayOfWeek: slot.DayOfWeek, StartsAt: slot.StartsAt, EndsAt: slot.EndsAt,
			Room: slot.Room, ExcludeSlotID: &exclude,
		})
		if err != nil {
			return nil, err
		}
		if len(conflicts) > 0 {
			return nil, errTimetable("timetable.conflict", 409, "The change conflicts with an existing slot for the teacher, room, or structure.")
		}
	}
	now := time.Now().UTC()
	updated, err := scanSlot(tx.QueryRow(ctx,
		`UPDATE timetable_slots SET day_of_week = $1, starts_at = $2, ends_at = $3,
			room = $4, staff_user_id = $5, subject_id = $6, status = $7,
			updated_at = $8, updated_by_user_id = $9
		 WHERE tenant_id = $10 AND id = $11
		 RETURNING `+slotColumns,
		slot.DayOfWeek, slot.StartsAt, slot.EndsAt, slot.Room, slot.StaffUserID,
		slot.SubjectID, slot.Status, now, auth.User.ID, tenant, slot.ID))
	if err != nil {
		return nil, fmt.Errorf("timetable: update slot: %w", err)
	}
	if err := appendEventTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "timetable.slot.changed", EventVersion: 1,
		TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"slot_id": slot.ID, "structure_id": slot.StructureID,
			"change": "updated", "actor_user_id": auth.User.ID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("timetable: commit update tx: %w", err)
	}
	return &updated, nil
}

// DeleteSlot deletes one slot of the session tenant and returns the
// deleted slot. Substitutions covering it are removed with it.
func (s *Service) DeleteSlot(ctx context.Context, auth *identity.AuthContext, slotID, correlationID string) (*TimetableSlot, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return nil, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("timetable: begin delete tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	slot, err := s.slotByID(ctx, tx, tenant, slotID)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM timetable_slots WHERE tenant_id = $1 AND id = $2`, tenant, slotID); err != nil {
		return nil, fmt.Errorf("timetable: delete slot: %w", err)
	}
	now := time.Now().UTC()
	if err := appendEventTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "timetable.slot.changed", EventVersion: 1,
		TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"slot_id": slot.ID, "structure_id": slot.StructureID,
			"change": "deleted", "actor_user_id": auth.User.ID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("timetable: commit delete tx: %w", err)
	}
	return &slot, nil
}

func scanSubstitution(row pgx.Row) (Substitution, error) {
	var s Substitution
	var approvedBy *string
	err := row.Scan(&s.ID, &s.TenantID, &s.SlotID, &s.AbsentStaffUserID,
		&s.SubstituteStaffUserID, &s.Date, &s.Status, &approvedBy, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return s, err
	}
	s.ApprovedByUserID = approvedBy
	return s, nil
}

const substitutionColumns = `id::text, tenant_id::text, slot_id::text,
	absent_staff_user_id::text, substitute_staff_user_id::text,
	date::text, status, approved_by_user_id::text, created_at, updated_at`

// excludeParam turns an empty exclusion id into a NULL argument,
// so the UUID comparison in substituteBusy never sees an empty
// string (which PostgreSQL rejects as a UUID).
func excludeParam(id string) any {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	return id
}

// substituteBusy reports whether the substitute already teaches a
// live slot overlapping the covered slot's time on the given date,
// or already covers an approved substitution overlapping it.
func substituteBusy(ctx context.Context, q querier, tenantID, substituteID string, date time.Time, starts, ends string, excludeSubstitutionID string) (bool, error) {
	dow := dayOfWeek(date)
	rows, err := q.Query(ctx,
		`SELECT 1 FROM timetable_slots
		 WHERE tenant_id = $1 AND staff_user_id = $2 AND day_of_week = $3
		   AND status <> 'cancelled' AND starts_at < $4 AND ends_at > $5 LIMIT 1`,
		tenantID, substituteID, dow, ends, starts)
	if err != nil {
		return false, fmt.Errorf("timetable: check substitute slots: %w", err)
	}
	busy := rows.Next()
	rows.Close()
	if busy {
		return true, nil
	}
	rows, err = q.Query(ctx,
		`SELECT 1 FROM timetable_substitutions sub
		 JOIN timetable_slots sl ON sl.id = sub.slot_id
		 WHERE sub.tenant_id = $1 AND sub.substitute_staff_user_id = $2
		   AND sub.date = $3 AND sub.status = 'approved'
		   AND sl.starts_at < $4 AND sl.ends_at > $5
		   AND ($6::uuid IS NULL OR sub.id <> $6) LIMIT 1`,
		tenantID, substituteID, date.Format("2006-01-02"), ends, starts, excludeParam(excludeSubstitutionID))
	if err != nil {
		return false, fmt.Errorf("timetable: check substitute approvals: %w", err)
	}
	defer rows.Close()
	return rows.Next(), rows.Err()
}

// CreateSubstitution requests cover for one slot on one date. The
// substitute is checked for conflicts on that date at creation and
// again at approval, because the timetable can change in between.
func (s *Service) CreateSubstitution(ctx context.Context, auth *identity.AuthContext, req SubstitutionCreateRequest, correlationID string) (*Substitution, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.SlotID) || !validUUID(req.AbsentStaffUserID) || !validUUID(req.SubstituteStaffUserID) {
		return nil, errTimetable("timetable.validation_failed", 400, "slot_id, absent_staff_user_id, and substitute_staff_user_id must be UUIDs")
	}
	if req.AbsentStaffUserID == req.SubstituteStaffUserID {
		return nil, errTimetable("timetable.validation_failed", 400, "the substitute must differ from the absent staff member")
	}
	date, ok := parseDate(req.Date)
	if !ok {
		return nil, errTimetable("timetable.validation_failed", 400, "date must be YYYY-MM-DD")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("timetable: begin substitution tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	slot, err := s.slotByID(ctx, tx, tenant, req.SlotID)
	if err != nil {
		return nil, err
	}
	if slot.StaffUserID != req.AbsentStaffUserID {
		return nil, errTimetable("timetable.validation_failed", 400, "absent_staff_user_id is not the teacher of this slot")
	}
	busy, err := substituteBusy(ctx, tx, tenant, req.SubstituteStaffUserID, date, slot.StartsAt, slot.EndsAt, "")
	if err != nil {
		return nil, err
	}
	if busy {
		return nil, errTimetable("timetable.substitute_conflict", 409, "The substitute already has a conflicting slot on that date.")
	}
	now := time.Now().UTC()
	sub, err := scanSubstitution(tx.QueryRow(ctx,
		`INSERT INTO timetable_substitutions
			(id, tenant_id, slot_id, absent_staff_user_id, substitute_staff_user_id,
			 date, status, created_at, updated_at, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, 'requested', $7, $7, $8, $8)
		 RETURNING `+substitutionColumns,
		uuidString(), tenant, req.SlotID, req.AbsentStaffUserID, req.SubstituteStaffUserID,
		date.Format("2006-01-02"), now, auth.User.ID))
	if err != nil {
		return nil, fmt.Errorf("timetable: create substitution: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("timetable: commit substitution tx: %w", err)
	}
	return &sub, nil
}

// ListSubstitutions lists substitutions of the session tenant.
func (s *Service) ListSubstitutions(ctx context.Context, auth *identity.AuthContext, status, date string, page, pageSize int) (SubstitutionListResponse, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return SubstitutionListResponse{}, err
	}
	conds := []string{"tenant_id = $1"}
	args := []any{tenant}
	next := 2
	if status != "" {
		switch status {
		case "requested", "approved", "rejected":
		default:
			return SubstitutionListResponse{}, errTimetable("timetable.validation_failed", 400, "status must be requested, approved, or rejected")
		}
		conds = append(conds, fmt.Sprintf("status = $%d", next))
		args = append(args, status)
		next++
	}
	if date != "" {
		if _, ok := parseDate(date); !ok {
			return SubstitutionListResponse{}, errTimetable("timetable.validation_failed", 400, "date must be YYYY-MM-DD")
		}
		conds = append(conds, fmt.Sprintf("date = $%d", next))
		args = append(args, date)
		next++
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM timetable_substitutions WHERE `+where, args...).Scan(&total); err != nil {
		return SubstitutionListResponse{}, fmt.Errorf("timetable: count substitutions: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx,
		`SELECT `+substitutionColumns+` FROM timetable_substitutions WHERE `+where+
			` ORDER BY date ASC, created_at ASC LIMIT $`+fmt.Sprint(next)+` OFFSET $`+fmt.Sprint(next+1),
		args...)
	if err != nil {
		return SubstitutionListResponse{}, fmt.Errorf("timetable: list substitutions: %w", err)
	}
	defer rows.Close()
	data := []Substitution{}
	for rows.Next() {
		sub, err := scanSubstitution(rows)
		if err != nil {
			return SubstitutionListResponse{}, fmt.Errorf("timetable: scan substitution: %w", err)
		}
		data = append(data, sub)
	}
	if err := rows.Err(); err != nil {
		return SubstitutionListResponse{}, err
	}
	return SubstitutionListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// DecideSubstitution approves or rejects a requested substitution.
// Approving re-checks the substitute for conflicts, marks the slot
// substituted, and emits timetable.substitution.approved, all in
// one transaction.
func (s *Service) DecideSubstitution(ctx context.Context, auth *identity.AuthContext, substitutionID string, req SubstitutionApproveRequest, correlationID string) (*Substitution, error) {
	tenant, err := requirePermission(auth, "academics.timetable.manage")
	if err != nil {
		return nil, err
	}
	if req.Decision != "approved" && req.Decision != "rejected" {
		return nil, errTimetable("timetable.validation_failed", 400, "decision must be approved or rejected")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("timetable: begin decide tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	sub, err := scanSubstitution(tx.QueryRow(ctx,
		`SELECT `+substitutionColumns+`
		 FROM timetable_substitutions WHERE tenant_id = $1 AND id = $2`, tenant, substitutionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errTimetable("timetable.not_found", 404, "Substitution was not found.")
		}
		return nil, fmt.Errorf("timetable: find substitution: %w", err)
	}
	if sub.Status != "requested" {
		return nil, errTimetable("timetable.substitution_wrong_state", 409, "Only requested substitutions may be decided.")
	}
	now := time.Now().UTC()
	if req.Decision == "approved" {
		slot, err := s.slotByID(ctx, tx, tenant, sub.SlotID)
		if err != nil {
			return nil, err
		}
		date, _ := parseDate(sub.Date)
		busy, err := substituteBusy(ctx, tx, tenant, sub.SubstituteStaffUserID, date, slot.StartsAt, slot.EndsAt, sub.ID)
		if err != nil {
			return nil, err
		}
		if busy {
			return nil, errTimetable("timetable.substitute_conflict", 409, "The substitute already has a conflicting slot on that date.")
		}
		if _, err := tx.Exec(ctx,
			`UPDATE timetable_slots SET status = 'substituted', updated_at = $1, updated_by_user_id = $2
			 WHERE tenant_id = $3 AND id = $4`, now, auth.User.ID, tenant, slot.ID); err != nil {
			return nil, fmt.Errorf("timetable: mark slot substituted: %w", err)
		}
		if err := appendEventTx(ctx, tx, events.Event{
			EventID: uuidString(), EventType: "timetable.substitution.approved", EventVersion: 1,
			TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
			Data: map[string]any{
				"substitution_id": sub.ID, "slot_id": sub.SlotID,
				"substitute_staff_user_id": sub.SubstituteStaffUserID,
				"date":                     sub.Date, "decision": "approved",
				"decided_by_user_id": auth.User.ID,
			},
		}); err != nil {
			return nil, err
		}
	}
	decided, err := scanSubstitution(tx.QueryRow(ctx,
		`UPDATE timetable_substitutions
		 SET status = $1, approved_by_user_id = $2, updated_at = $3, updated_by_user_id = $2
		 WHERE tenant_id = $4 AND id = $5
		 RETURNING `+substitutionColumns,
		req.Decision, auth.User.ID, now, tenant, sub.ID))
	if err != nil {
		return nil, fmt.Errorf("timetable: decide substitution: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("timetable: commit decide tx: %w", err)
	}
	return &decided, nil
}
