package hostel

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

// Hostel gate IN/OUT (APP.md §5.2). Every movement carries a
// client_movement_id so a guard's phone can queue scans offline and
// replay them after a Wi-Fi → mobile-data switch without duplicates.

const (
	permGateRecord = "hostel.gate.record"
	permGateRead   = "hostel.gate.read"
	eventGateMoved = "hostel.student.gate_moved"
	maxGateBatch   = 200
)

type GateMovement struct {
	ID               string     `json:"id"`
	TenantID         string     `json:"tenant_id"`
	StudentID        string     `json:"student_id"`
	Direction        string     `json:"direction"` // in | out
	OutPassID        *string    `json:"out_pass_id,omitempty"`
	ClientMovementID string     `json:"client_movement_id"`
	ClientRecordedAt *time.Time `json:"client_recorded_at,omitempty"`
	RecordedAt       time.Time  `json:"recorded_at"`
	RecordedByUserID string     `json:"recorded_by_user_id"`
	Late             bool       `json:"late"`
	OverrideReason   *string    `json:"override_reason,omitempty"`
	Note             *string    `json:"note,omitempty"`
}

type GateMovementCreateRequest struct {
	StudentID        string     `json:"student_id"`
	Direction        string     `json:"direction"`
	OutPassID        *string    `json:"out_pass_id,omitempty"`
	ClientMovementID string     `json:"client_movement_id"`
	ClientRecordedAt *time.Time `json:"client_recorded_at,omitempty"`
	OverrideReason   *string    `json:"override_reason,omitempty"`
	Note             *string    `json:"note,omitempty"`
}

type GateMovementBatchRequest struct {
	Movements []GateMovementCreateRequest `json:"movements"`
}

type GateError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type GateMovementBatchResult struct {
	ClientMovementID string        `json:"client_movement_id"`
	Status           string        `json:"status"` // created | duplicate | error
	Movement         *GateMovement `json:"movement,omitempty"`
	Error            *GateError    `json:"error,omitempty"`
}

type GateMovementBatchResponse struct {
	Results []GateMovementBatchResult `json:"results"`
}

type GateMovementListResponse struct {
	Data       []GateMovement          `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

type PresenceEntry struct {
	StudentID        string     `json:"student_id"`
	Since            time.Time  `json:"since"`
	OutPassID        *string    `json:"out_pass_id,omitempty"`
	ExpectedReturnAt *time.Time `json:"expected_return_at,omitempty"`
	Overdue          bool       `json:"overdue"`
}

type PresenceResponse struct {
	Out []PresenceEntry `json:"out"`
}

const gateColumns = `id::text, tenant_id::text, student_id::text, direction, out_pass_id::text,
	client_movement_id, client_recorded_at, recorded_at, recorded_by_user_id::text, late, override_reason, note`

func scanGate(row pgx.Row) (GateMovement, error) {
	var g GateMovement
	err := row.Scan(&g.ID, &g.TenantID, &g.StudentID, &g.Direction, &g.OutPassID,
		&g.ClientMovementID, &g.ClientRecordedAt, &g.RecordedAt, &g.RecordedByUserID, &g.Late, &g.OverrideReason, &g.Note)
	return g, err
}

func hasActivePerm(auth *identity.AuthContext, perms ...string) bool {
	if auth == nil || auth.ActiveMembership == nil {
		return false
	}
	for _, p := range perms {
		if identity.HasPermission(*auth.ActiveMembership, p) {
			return true
		}
	}
	return false
}

func canRecordGate(auth *identity.AuthContext) bool {
	return hasActivePerm(auth, permGateRecord, permLeaveApprove)
}

func canReadAllGate(auth *identity.AuthContext) bool {
	return hasActivePerm(auth, permGateRead, permGateRecord, permLeaveApprove)
}

func trimmedPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := strings.TrimSpace(*p)
	if v == "" {
		return nil
	}
	return &v
}

func validateGate(req *GateMovementCreateRequest, now time.Time) error {
	req.ClientMovementID = strings.TrimSpace(req.ClientMovementID)
	req.Direction = strings.ToLower(strings.TrimSpace(req.Direction))
	req.OverrideReason = trimmedPtr(req.OverrideReason)
	req.Note = trimmedPtr(req.Note)
	req.OutPassID = trimmedPtr(req.OutPassID)
	switch {
	case !validUUID(req.StudentID):
		return errValidation("student_id must be a UUID")
	case req.Direction != "in" && req.Direction != "out":
		return errValidation("direction must be in or out")
	case req.ClientMovementID == "" || utf8.RuneCountInString(req.ClientMovementID) > 64:
		return errValidation("client_movement_id must be 1-64 characters")
	case req.OutPassID != nil && !validUUID(*req.OutPassID):
		return errValidation("out_pass_id must be a UUID")
	case req.Note != nil && utf8.RuneCountInString(*req.Note) > 500:
		return errValidation("note must be at most 500 characters")
	case req.OverrideReason != nil && utf8.RuneCountInString(*req.OverrideReason) > 500:
		return errValidation("override_reason must be at most 500 characters")
	case req.ClientRecordedAt != nil && req.ClientRecordedAt.After(now.Add(5*time.Minute)):
		return errValidation("client_recorded_at is in the future")
	}
	return nil
}

// errReplay unwinds the transaction when the movement already exists.
var errReplay = errors.New("hostel: gate replay")

// RecordGateMovement records one scan. created is false when the same
// client_movement_id was already recorded (an offline replay).
func (s *Service) RecordGateMovement(ctx context.Context, auth *identity.AuthContext, req GateMovementCreateRequest, correlationID string) (*GateMovement, bool, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return nil, false, err
	}
	if !canRecordGate(auth) {
		return nil, false, errForbidden(permGateRecord)
	}
	now := time.Now().UTC()
	if err := validateGate(&req, now); err != nil {
		return nil, false, err
	}
	if err := residentInScope(ctx, s.db.Pool(), auth, tenant, req.StudentID); err != nil {
		return nil, false, err
	}
	var out GateMovement
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		// Serialise scans of one student: two guards scanning the same
		// student at once must not both pass the state check.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1 || ':' || $2))`, tenant, req.StudentID); err != nil {
			return fmt.Errorf("hostel: gate lock: %w", err)
		}
		if found, err := s.findReplay(ctx, tx, tenant, req); err != nil || found != nil {
			if found != nil {
				out = *found
				return errReplay
			}
			return err
		}
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Student")
		}
		override := req.OverrideReason != nil

		var last struct {
			direction string
			outPassID *string
		}
		err = tx.QueryRow(ctx,
			`SELECT direction, out_pass_id::text FROM hostel_gate_movements
			 WHERE tenant_id = $1 AND student_id = $2 ORDER BY recorded_at DESC, id DESC LIMIT 1`,
			tenant, req.StudentID).Scan(&last.direction, &last.outPassID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("hostel: last gate movement: %w", err)
		}
		if last.direction == req.Direction && !override {
			return errConflict("hostel.gate_state_conflict", "Student is already marked "+req.Direction+".")
		}

		outPassID := req.OutPassID
		late := false
		var returnPass *string
		if req.Direction == "out" {
			var hosteller bool
			if err := tx.QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM hostel_allocations WHERE tenant_id = $1 AND student_id = $2 AND status = $3)`,
				tenant, req.StudentID, allocationActive).Scan(&hosteller); err != nil {
				return fmt.Errorf("hostel: allocation check: %w", err)
			}
			if hosteller {
				outPassID, err = approvedOutPass(ctx, tx, tenant, req.StudentID, req.OutPassID)
				if err != nil {
					return err
				}
				if outPassID == nil && !override {
					return errConflict("hostel.out_pass_required", "An approved out-pass is required to leave the hostel.")
				}
			}
		} else {
			if outPassID == nil {
				outPassID = last.outPassID
			}
			if outPassID != nil {
				var expected time.Time
				err := tx.QueryRow(ctx,
					`SELECT expected_return_at FROM hostel_out_passes
					 WHERE tenant_id = $1 AND id = $2 AND student_id = $3 AND status = $4 FOR UPDATE`,
					tenant, *outPassID, req.StudentID, outPassApproved).Scan(&expected)
				switch {
				case errors.Is(err, pgx.ErrNoRows):
					// Already closed or not this student's: the movement still records.
				case err != nil:
					return fmt.Errorf("hostel: gate out-pass: %w", err)
				default:
					late = now.After(expected)
					returnPass = outPassID
				}
			}
		}

		out, err = scanGate(tx.QueryRow(ctx,
			`INSERT INTO hostel_gate_movements
			   (tenant_id, student_id, direction, out_pass_id, client_movement_id, client_recorded_at,
			    recorded_at, recorded_by_user_id, late, override_reason, note)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			 ON CONFLICT (tenant_id, client_movement_id) DO NOTHING
			 RETURNING `+gateColumns,
			tenant, req.StudentID, req.Direction, outPassID, req.ClientMovementID, req.ClientRecordedAt,
			now, auth.User.ID, late, req.OverrideReason, req.Note))
		if errors.Is(err, pgx.ErrNoRows) {
			// A concurrent replay of the same id committed first.
			found, ferr := s.findReplay(ctx, tx, tenant, req)
			if ferr != nil {
				return ferr
			}
			if found != nil {
				out = *found
			}
			return errReplay
		}
		if err != nil {
			return fmt.Errorf("hostel: insert gate movement: %w", err)
		}

		if returnPass != nil {
			status := outPassReturned
			if late {
				status = outPassOverdue
			}
			if _, err := tx.Exec(ctx,
				`UPDATE hostel_out_passes SET actual_return_at = $3, status = $4, updated_at = now()
				 WHERE tenant_id = $1 AND id = $2`, tenant, *returnPass, now, status); err != nil {
				return fmt.Errorf("hostel: close out-pass: %w", err)
			}
			if err := appendEvent(ctx, s.outbox, tx, eventOutPassReturned, tenant, correlationID, map[string]any{
				"out_pass_id": *returnPass, "student_id": req.StudentID,
			}); err != nil {
				return err
			}
		}
		var opID any
		if out.OutPassID != nil {
			opID = *out.OutPassID
		}
		return appendEvent(ctx, s.outbox, tx, eventGateMoved, tenant, correlationID, map[string]any{
			"movement_id": out.ID, "student_id": out.StudentID, "direction": out.Direction,
			"out_pass_id": opID, "late": out.Late,
		})
	})
	if errors.Is(err, errReplay) {
		return &out, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &out, true, nil
}

// findReplay returns the movement already stored under the request's
// client_movement_id, or a conflict when that id belongs to another student.
func (s *Service) findReplay(ctx context.Context, tx pgx.Tx, tenant string, req GateMovementCreateRequest) (*GateMovement, error) {
	g, err := scanGate(tx.QueryRow(ctx,
		`SELECT `+gateColumns+` FROM hostel_gate_movements WHERE tenant_id = $1 AND client_movement_id = $2`,
		tenant, req.ClientMovementID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("hostel: gate replay lookup: %w", err)
	}
	if g.StudentID != req.StudentID {
		return nil, errConflict("hostel.client_movement_conflict", "client_movement_id was already used for another student.")
	}
	return &g, nil
}

// approvedOutPass resolves the out-pass a hosteller leaves on: the one
// named (it must be approved and theirs) or the current approved one.
func approvedOutPass(ctx context.Context, tx pgx.Tx, tenant, studentID string, named *string) (*string, error) {
	var id string
	var err error
	if named != nil {
		err = tx.QueryRow(ctx,
			`SELECT id::text FROM hostel_out_passes WHERE tenant_id = $1 AND id = $2 AND student_id = $3 AND status = $4`,
			tenant, *named, studentID, outPassApproved).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errConflict("hostel.out_pass_invalid", "The out-pass is not an approved out-pass for this student.")
		}
	} else {
		// A stale approval (its return time already past) cannot be reused.
		err = tx.QueryRow(ctx,
			`SELECT id::text FROM hostel_out_passes
			 WHERE tenant_id = $1 AND student_id = $2 AND status = $3
			   AND leave_at <= now() + interval '2 hours' AND expected_return_at > now()
			 ORDER BY leave_at DESC LIMIT 1`,
			tenant, studentID, outPassApproved).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
	}
	if err != nil {
		return nil, fmt.Errorf("hostel: find out-pass: %w", err)
	}
	return &id, nil
}

// RecordGateMovementsBatch replays a queue of offline scans. Items are
// applied in the order they were scanned; results keep request order.
func (s *Service) RecordGateMovementsBatch(ctx context.Context, auth *identity.AuthContext, req GateMovementBatchRequest, correlationID string) (GateMovementBatchResponse, error) {
	n := len(req.Movements)
	if n == 0 || n > maxGateBatch {
		return GateMovementBatchResponse{}, errValidation(fmt.Sprintf("movements must hold 1-%d items", maxGateBatch))
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		ta, tb := req.Movements[order[a]].ClientRecordedAt, req.Movements[order[b]].ClientRecordedAt
		return ta != nil && tb != nil && ta.Before(*tb)
	})
	results := make([]GateMovementBatchResult, n)
	for _, i := range order {
		item := req.Movements[i]
		res := GateMovementBatchResult{ClientMovementID: strings.TrimSpace(item.ClientMovementID)}
		g, created, err := s.RecordGateMovement(ctx, auth, item, correlationID)
		var appErr *apperrors.AppError
		switch {
		case errors.As(err, &appErr):
			res.Status, res.Error = "error", &GateError{Code: appErr.Code, Message: appErr.Message}
		case err != nil:
			return GateMovementBatchResponse{}, err
		case created:
			res.Status, res.Movement = "created", g
		default:
			res.Status, res.Movement = "duplicate", g
		}
		results[i] = res
	}
	return GateMovementBatchResponse{Results: results}, nil
}

// ListGateMovements lists movements newest first. Staff see everyone;
// parents and students see only their own linked students.
func (s *Service) ListGateMovements(ctx context.Context, auth *identity.AuthContext, studentID string, from, to *time.Time, page, pageSize int) (GateMovementListResponse, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return GateMovementListResponse{}, err
	}
	if studentID != "" && !validUUID(studentID) {
		return GateMovementListResponse{}, errValidation("student_id must be a UUID")
	}
	if !canReadAllGate(auth) {
		if s.scope == nil {
			return GateMovementListResponse{}, errForbidden(permGateRead)
		}
		ids, narrowed, err := s.scope.VisibleStudentIDs(ctx, tenant, auth)
		if err != nil {
			return GateMovementListResponse{}, err
		}
		if !narrowed {
			return GateMovementListResponse{}, errForbidden(permGateRead)
		}
		visible := false
		for _, id := range ids {
			visible = visible || id == studentID
		}
		if !visible {
			return GateMovementListResponse{}, errNotFound("Student")
		}
	}
	where := `tenant_id = $1 AND ($2 = '' OR student_id::text = $2)
	          AND ($3::timestamptz IS NULL OR recorded_at >= $3) AND ($4::timestamptz IS NULL OR recorded_at < $4)` + scopeSQL(auth, byResident)
	args := []any{tenant, studentID, from, to}
	resp := GateMovementListResponse{Data: []GateMovement{}}
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var total int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM hostel_gate_movements WHERE `+where, args...).Scan(&total); err != nil {
			return fmt.Errorf("hostel: count gate movements: %w", err)
		}
		resp.Pagination = paginate(page, pageSize, total)
		rows, err := tx.Query(ctx, `SELECT `+gateColumns+` FROM hostel_gate_movements WHERE `+where+`
			ORDER BY recorded_at DESC, id DESC LIMIT $5 OFFSET $6`, append(args, pageSize, (page-1)*pageSize)...)
		if err != nil {
			return fmt.Errorf("hostel: list gate movements: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			g, err := scanGate(rows)
			if err != nil {
				return fmt.Errorf("hostel: scan gate movement: %w", err)
			}
			resp.Data = append(resp.Data, g)
		}
		return rows.Err()
	})
	return resp, err
}

// Presence lists students whose latest gate movement is OUT.
func (s *Service) Presence(ctx context.Context, auth *identity.AuthContext) (PresenceResponse, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return PresenceResponse{}, err
	}
	if !canReadAllGate(auth) {
		return PresenceResponse{}, errForbidden(permGateRead)
	}
	resp := PresenceResponse{Out: []PresenceEntry{}}
	now := time.Now().UTC()
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT m.student_id::text, m.recorded_at, m.out_pass_id::text, o.expected_return_at
			FROM (SELECT DISTINCT ON (student_id) student_id, direction, recorded_at, out_pass_id
			      FROM hostel_gate_movements WHERE tenant_id = $1`+scopeSQL(auth, byResident)+`
			      ORDER BY student_id, recorded_at DESC, id DESC) m
			LEFT JOIN hostel_out_passes o ON o.tenant_id = $1 AND o.id = m.out_pass_id
			WHERE m.direction = 'out'
			ORDER BY m.recorded_at ASC`, tenant)
		if err != nil {
			return fmt.Errorf("hostel: presence: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var e PresenceEntry
			if err := rows.Scan(&e.StudentID, &e.Since, &e.OutPassID, &e.ExpectedReturnAt); err != nil {
				return fmt.Errorf("hostel: scan presence: %w", err)
			}
			e.Overdue = e.ExpectedReturnAt != nil && now.After(*e.ExpectedReturnAt)
			resp.Out = append(resp.Out, e)
		}
		return rows.Err()
	})
	return resp, err
}
