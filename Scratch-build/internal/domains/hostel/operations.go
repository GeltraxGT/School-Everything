// Wardens, duty rosters, out-passes, visitors, roll-calls, and
// incidents. Out-pass approval needs hostel.leave.approve, and
// return confirmation needs the same permission; a return after
// the expected return time lands the out-pass in overdue, which
// is the recorded escalation: the row keeps the actual return
// time, and hostel.outpass.returned still fires.
package hostel

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// ---- wardens ----

const wardenColumns = `id::text, tenant_id::text, user_id::text,
	building_id::text, role, duty_phone, status, created_at, updated_at`

func scanWarden(row pgx.Row) (HostelWarden, error) {
	var w HostelWarden
	err := row.Scan(&w.ID, &w.TenantID, &w.UserID, &w.BuildingID,
		&w.Role, &w.DutyPhone, &w.Status, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

// CreateWarden assigns a user as warden or caretaker of a building.
func (s *Service) CreateWarden(ctx context.Context, auth *identity.AuthContext, req HostelWardenCreateRequest) (*HostelWarden, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.UserID) {
		return nil, errValidation("user_id is not a valid UUID")
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	switch req.Role {
	case "warden", "caretaker", "assistant_warden":
	default:
		return nil, errValidation("role is invalid")
	}
	var created HostelWarden
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := userExists(ctx, tx, req.UserID)
		if err != nil {
			return fmt.Errorf("hostel: check user: %w", err)
		}
		if !ok {
			return errNotFound("User")
		}
		ok, err = buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		row, err := scanWarden(tx.QueryRow(ctx,
			`INSERT INTO hostel_wardens (tenant_id, user_id, building_id, role)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+wardenColumns,
			tenant, req.UserID, req.BuildingID, req.Role))
		if err != nil {
			return fmt.Errorf("hostel: create warden: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListWardens lists warden assignments of the session tenant.
func (s *Service) ListWardens(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelWardenListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return HostelWardenListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_wardens WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID), tenant).Scan(&total); err != nil {
		return HostelWardenListResponse{}, fmt.Errorf("hostel: count wardens: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+wardenColumns+`
		 FROM hostel_wardens WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID)+`
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelWardenListResponse{}, fmt.Errorf("hostel: list wardens: %w", err)
	}
	defer rows.Close()
	out := HostelWardenListResponse{Data: []HostelWarden{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		w, err := scanWarden(rows)
		if err != nil {
			return HostelWardenListResponse{}, fmt.Errorf("hostel: scan warden: %w", err)
		}
		out.Data = append(out.Data, w)
	}
	return out, rows.Err()
}

// GetWarden reads one warden assignment of the session tenant.
func (s *Service) GetWarden(ctx context.Context, auth *identity.AuthContext, id string) (*HostelWarden, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("warden id is not a valid UUID")
	}
	w, err := scanWarden(s.db.Pool().QueryRow(ctx,
		`SELECT `+wardenColumns+`
		 FROM hostel_wardens WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Warden")
		}
		return nil, fmt.Errorf("hostel: find warden: %w", err)
	}
	return &w, nil
}

// UpdateWarden updates a warden assignment. Only allowlisted
// fields change.
func (s *Service) UpdateWarden(ctx context.Context, auth *identity.AuthContext, id string, req HostelWardenUpdateRequest) (*HostelWarden, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("warden id is not a valid UUID")
	}
	if req.Role != nil {
		switch *req.Role {
		case "warden", "caretaker", "assistant_warden":
		default:
			return nil, errValidation("role is invalid")
		}
	}
	if req.Status != nil {
		switch *req.Status {
		case "active", "inactive":
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelWarden
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		w, err := scanWarden(tx.QueryRow(ctx,
			`SELECT `+wardenColumns+`
			 FROM hostel_wardens WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Warden")
			}
			return fmt.Errorf("hostel: find warden: %w", err)
		}
		phone := w.DutyPhone
		if req.DutyPhone != nil {
			if strings.TrimSpace(*req.DutyPhone) == "" {
				phone = nil
			} else {
				p := strings.TrimSpace(*req.DutyPhone)
				phone = &p
			}
		}
		role := w.Role
		if req.Role != nil {
			role = *req.Role
		}
		status := w.Status
		if req.Status != nil {
			status = *req.Status
		}
		row, err := scanWarden(tx.QueryRow(ctx,
			`UPDATE hostel_wardens
			 SET duty_phone = $3, role = $4, status = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+wardenColumns,
			tenant, id, phone, role, status))
		if err != nil {
			return fmt.Errorf("hostel: update warden: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- duty rosters ----

const rosterColumns = `id::text, tenant_id::text, building_id::text,
	warden_user_id::text, duty_date::text, shift, notes, created_at, updated_at`

func scanRoster(row pgx.Row) (HostelDutyRoster, error) {
	var r HostelDutyRoster
	err := row.Scan(&r.ID, &r.TenantID, &r.BuildingID, &r.WardenUserID,
		&r.DutyDate, &r.Shift, &r.Notes, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

// CreateDutyRoster creates a duty roster row for a building.
func (s *Service) CreateDutyRoster(ctx context.Context, auth *identity.AuthContext, req HostelDutyRosterCreateRequest) (*HostelDutyRoster, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	if !validUUID(req.WardenUserID) {
		return nil, errValidation("warden_user_id is not a valid UUID")
	}
	if !validDate(req.DutyDate) {
		return nil, errValidation("duty_date must be a YYYY-MM-DD date")
	}
	switch req.Shift {
	case "day", "night", "weekend":
	default:
		return nil, errValidation("shift is invalid")
	}
	var created HostelDutyRoster
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		ok, err = userExists(ctx, tx, req.WardenUserID)
		if err != nil {
			return fmt.Errorf("hostel: check warden user: %w", err)
		}
		if !ok {
			return errNotFound("User")
		}
		row, err := scanRoster(tx.QueryRow(ctx,
			`INSERT INTO hostel_duty_rosters
				(tenant_id, building_id, warden_user_id, duty_date, shift)
			 VALUES ($1, $2, $3, $4::date, $5)
			 RETURNING `+rosterColumns,
			tenant, req.BuildingID, req.WardenUserID, req.DutyDate, req.Shift))
		if err != nil {
			return fmt.Errorf("hostel: create duty roster: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListDutyRosters lists duty rosters of the session tenant.
func (s *Service) ListDutyRosters(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelDutyRosterListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return HostelDutyRosterListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_duty_rosters WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID), tenant).Scan(&total); err != nil {
		return HostelDutyRosterListResponse{}, fmt.Errorf("hostel: count duty rosters: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+rosterColumns+`
		 FROM hostel_duty_rosters WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID)+`
		 ORDER BY duty_date DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelDutyRosterListResponse{}, fmt.Errorf("hostel: list duty rosters: %w", err)
	}
	defer rows.Close()
	out := HostelDutyRosterListResponse{Data: []HostelDutyRoster{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanRoster(rows)
		if err != nil {
			return HostelDutyRosterListResponse{}, fmt.Errorf("hostel: scan duty roster: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetDutyRoster reads one duty roster row of the session tenant.
func (s *Service) GetDutyRoster(ctx context.Context, auth *identity.AuthContext, id string) (*HostelDutyRoster, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("duty roster id is not a valid UUID")
	}
	r, err := scanRoster(s.db.Pool().QueryRow(ctx,
		`SELECT `+rosterColumns+`
		 FROM hostel_duty_rosters WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Duty roster")
		}
		return nil, fmt.Errorf("hostel: find duty roster: %w", err)
	}
	return &r, nil
}

// ---- out-passes ----

const outPassColumns = `id::text, tenant_id::text, student_id::text,
	allocation_id::text, reason, leave_at, expected_return_at,
	actual_return_at, approved_by_user_id::text, guardian_approved,
	status, created_at, updated_at`

func scanOutPass(row pgx.Row) (HostelOutPass, error) {
	var o HostelOutPass
	err := row.Scan(&o.ID, &o.TenantID, &o.StudentID, &o.AllocationID,
		&o.Reason, &o.LeaveAt, &o.ExpectedReturnAt, &o.ActualReturnAt,
		&o.ApprovedByUserID, &o.GuardianApproved, &o.Status,
		&o.CreatedAt, &o.UpdatedAt)
	return o, err
}

// CreateOutPass requests an out-pass. The allocation must be
// active and belong to the student, and no other live out-pass
// may exist for the same allocation.
func (s *Service) CreateOutPass(ctx context.Context, auth *identity.AuthContext, req HostelOutPassCreateRequest) (*HostelOutPass, error) {
	tenant, err := requirePermission(auth, permOutPassCreate)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if !validUUID(req.AllocationID) {
		return nil, errValidation("allocation_id is not a valid UUID")
	}
	if err := inScope(ctx, s.db.Pool(), auth, tenant, "hostel_allocations", byBuildingID, req.AllocationID, "Allocation"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Reason) == "" {
		return nil, errValidation("reason is required")
	}
	if req.LeaveAt.IsZero() || req.ExpectedReturnAt.IsZero() {
		return nil, errValidation("leave_at and expected_return_at are required")
	}
	if !req.ExpectedReturnAt.After(req.LeaveAt) {
		return nil, errValidation("expected_return_at must be after leave_at")
	}
	var created HostelOutPass
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return fmt.Errorf("hostel: check student: %w", err)
		}
		if !ok {
			return errNotFound("Student")
		}
		var allocStudent string
		var allocStatus string
		err = tx.QueryRow(ctx,
			`SELECT student_id::text, status FROM hostel_allocations
			 WHERE tenant_id = $1 AND id = $2`,
			tenant, req.AllocationID).Scan(&allocStudent, &allocStatus)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Allocation")
			}
			return fmt.Errorf("hostel: find allocation: %w", err)
		}
		if allocStudent != req.StudentID {
			return errValidation("allocation_id does not belong to the student")
		}
		if allocStatus != allocationActive {
			return errConflict("hostel.allocation_not_active", "An out-pass needs an active allocation.")
		}
		live, err := existsRow(ctx, tx,
			`SELECT count(*) FROM hostel_out_passes
			 WHERE tenant_id = $1 AND allocation_id = $2
			   AND status IN ('requested', 'approved')`,
			tenant, req.AllocationID)
		if err != nil {
			return fmt.Errorf("hostel: check live out-pass: %w", err)
		}
		if live {
			return errConflict("hostel.outpass_exists", "A live out-pass already exists for this allocation.")
		}
		row, err := scanOutPass(tx.QueryRow(ctx,
			`INSERT INTO hostel_out_passes
				(tenant_id, student_id, allocation_id, reason, leave_at, expected_return_at)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+outPassColumns,
			tenant, req.StudentID, req.AllocationID, strings.TrimSpace(req.Reason),
			req.LeaveAt, req.ExpectedReturnAt))
		if err != nil {
			return fmt.Errorf("hostel: create out-pass: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListOutPasses lists out-passes of the session tenant.
func (s *Service) ListOutPasses(ctx context.Context, auth *identity.AuthContext, statusFilter string, page, pageSize int) (HostelOutPassListResponse, error) {
	tenant, err := requirePermission(auth, permOutPassRead)
	if err != nil {
		return HostelOutPassListResponse{}, err
	}
	switch statusFilter {
	case "", outPassRequested, outPassApproved, outPassRejected, outPassReturned, outPassOverdue, outPassCancelled:
	default:
		return HostelOutPassListResponse{}, errValidation("status is invalid")
	}
	where := `WHERE tenant_id = $1` + scopeSQL(auth, byAllocation)
	args := []any{tenant}
	if statusFilter != "" {
		args = append(args, statusFilter)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_out_passes `+where, args...).Scan(&total); err != nil {
		return HostelOutPassListResponse{}, fmt.Errorf("hostel: count out-passes: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+outPassColumns+`
		 FROM hostel_out_passes `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return HostelOutPassListResponse{}, fmt.Errorf("hostel: list out-passes: %w", err)
	}
	defer rows.Close()
	out := HostelOutPassListResponse{Data: []HostelOutPass{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		o, err := scanOutPass(rows)
		if err != nil {
			return HostelOutPassListResponse{}, fmt.Errorf("hostel: scan out-pass: %w", err)
		}
		out.Data = append(out.Data, o)
	}
	return out, rows.Err()
}

// GetOutPass reads one out-pass of the session tenant.
func (s *Service) GetOutPass(ctx context.Context, auth *identity.AuthContext, id string) (*HostelOutPass, error) {
	tenant, err := requirePermission(auth, permOutPassRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("out-pass id is not a valid UUID")
	}
	o, err := scanOutPass(s.db.Pool().QueryRow(ctx,
		`SELECT `+outPassColumns+`
		 FROM hostel_out_passes WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Out-pass")
		}
		return nil, fmt.Errorf("hostel: find out-pass: %w", err)
	}
	return &o, nil
}

// ApproveOutPass approves a requested out-pass. Guardian approval
// is recorded from the request where the tenant requires it, and
// is carried on the hostel.outpass.approved event.
func (s *Service) ApproveOutPass(ctx context.Context, auth *identity.AuthContext, id string, req HostelOutPassDecideRequest, correlationID string) (*HostelOutPass, error) {
	tenant, err := requirePermission(auth, permLeaveApprove)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("out-pass id is not a valid UUID")
	}
	var updated HostelOutPass
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		o, err := scanOutPass(tx.QueryRow(ctx,
			`SELECT `+outPassColumns+`
			 FROM hostel_out_passes WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Out-pass")
			}
			return fmt.Errorf("hostel: find out-pass: %w", err)
		}
		if o.Status != outPassRequested {
			return errConflict("hostel.outpass_not_decidable", "Only a requested out-pass can be approved.")
		}
		approver := auth.User.ID
		row, err := scanOutPass(tx.QueryRow(ctx,
			`UPDATE hostel_out_passes
			 SET status = $3, approved_by_user_id = $4, guardian_approved = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+outPassColumns,
			tenant, id, outPassApproved, approver, req.GuardianApproved))
		if err != nil {
			return fmt.Errorf("hostel: approve out-pass: %w", err)
		}
		updated = row
		data := map[string]any{
			"out_pass_id":         updated.ID,
			"student_id":          updated.StudentID,
			"allocation_id":       updated.AllocationID,
			"approved_by_user_id": auth.User.ID,
		}
		if updated.GuardianApproved != nil {
			data["guardian_approved"] = *updated.GuardianApproved
		}
		return appendEvent(ctx, s.outbox, tx, eventOutPassApproved, tenant, correlationID, data)
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// RejectOutPass rejects a requested out-pass.
func (s *Service) RejectOutPass(ctx context.Context, auth *identity.AuthContext, id string, req HostelOutPassDecideRequest) (*HostelOutPass, error) {
	tenant, err := requirePermission(auth, permLeaveApprove)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("out-pass id is not a valid UUID")
	}
	var updated HostelOutPass
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		o, err := scanOutPass(tx.QueryRow(ctx,
			`SELECT `+outPassColumns+`
			 FROM hostel_out_passes WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Out-pass")
			}
			return fmt.Errorf("hostel: find out-pass: %w", err)
		}
		if o.Status != outPassRequested {
			return errConflict("hostel.outpass_not_decidable", "Only a requested out-pass can be rejected.")
		}
		row, err := scanOutPass(tx.QueryRow(ctx,
			`UPDATE hostel_out_passes
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+outPassColumns,
			tenant, id, outPassRejected))
		if err != nil {
			return fmt.Errorf("hostel: reject out-pass: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ConfirmOutPassReturn confirms a resident returned from an
// approved out-pass. A return after the expected return time is
// a late return: the status lands in overdue instead of returned,
// which is the recorded escalation, and the actual return time is
// kept on the row. hostel.outpass.returned fires either way.
func (s *Service) ConfirmOutPassReturn(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*HostelOutPass, error) {
	tenant, err := requirePermission(auth, permLeaveApprove)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("out-pass id is not a valid UUID")
	}
	var updated HostelOutPass
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		o, err := scanOutPass(tx.QueryRow(ctx,
			`SELECT `+outPassColumns+`
			 FROM hostel_out_passes WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Out-pass")
			}
			return fmt.Errorf("hostel: find out-pass: %w", err)
		}
		if o.Status != outPassApproved {
			return errConflict("hostel.outpass_not_returnable", "Only an approved out-pass can record a return.")
		}
		now := time.Now().UTC()
		if now.Before(o.LeaveAt) {
			return errConflict("hostel.outpass_not_yet_left", "A return cannot be recorded before the leave time.")
		}
		status := outPassReturned
		if now.After(o.ExpectedReturnAt) {
			status = outPassOverdue
		}
		row, err := scanOutPass(tx.QueryRow(ctx,
			`UPDATE hostel_out_passes
			 SET actual_return_at = $3, status = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+outPassColumns,
			tenant, id, now, status))
		if err != nil {
			return fmt.Errorf("hostel: confirm out-pass return: %w", err)
		}
		updated = row
		return appendEvent(ctx, s.outbox, tx, eventOutPassReturned, tenant, correlationID, map[string]any{
			"out_pass_id":   updated.ID,
			"student_id":    updated.StudentID,
			"allocation_id": updated.AllocationID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- visitors ----

const visitorColumns = `id::text, tenant_id::text, student_id::text,
	visitor_name, visitor_phone, relation, visit_date::text, purpose,
	checked_in_at, checked_out_at, status, created_at, updated_at`

func scanVisitor(row pgx.Row) (HostelVisitor, error) {
	var v HostelVisitor
	err := row.Scan(&v.ID, &v.TenantID, &v.StudentID, &v.VisitorName,
		&v.VisitorPhone, &v.Relation, &v.VisitDate, &v.Purpose,
		&v.CheckedInAt, &v.CheckedOutAt, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	return v, err
}

// RegisterVisitor registers a visitor. The contract has no
// visitor approve endpoint, so a registered visitor checks in
// directly; check-in also accepts an approved visitor.
func (s *Service) RegisterVisitor(ctx context.Context, auth *identity.AuthContext, req HostelVisitorCreateRequest) (*HostelVisitor, error) {
	tenant, err := requirePermission(auth, permVisitorManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if err := residentInScope(ctx, s.db.Pool(), auth, tenant, req.StudentID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.VisitorName) == "" {
		return nil, errValidation("visitor_name is required")
	}
	if !validDate(req.VisitDate) {
		return nil, errValidation("visit_date must be a YYYY-MM-DD date")
	}
	if strings.TrimSpace(req.Purpose) == "" {
		return nil, errValidation("purpose is required")
	}
	var created HostelVisitor
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return fmt.Errorf("hostel: check student: %w", err)
		}
		if !ok {
			return errNotFound("Student")
		}
		var phone, relation any
		if strings.TrimSpace(req.VisitorPhone) != "" {
			phone = strings.TrimSpace(req.VisitorPhone)
		}
		if strings.TrimSpace(req.Relation) != "" {
			relation = strings.TrimSpace(req.Relation)
		}
		row, err := scanVisitor(tx.QueryRow(ctx,
			`INSERT INTO hostel_visitors
				(tenant_id, student_id, visitor_name, visitor_phone, relation, visit_date, purpose)
			 VALUES ($1, $2, $3, $4, $5, $6::date, $7)
			 RETURNING `+visitorColumns,
			tenant, req.StudentID, strings.TrimSpace(req.VisitorName), phone, relation,
			req.VisitDate, strings.TrimSpace(req.Purpose)))
		if err != nil {
			return fmt.Errorf("hostel: register visitor: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListVisitors lists visitors of the session tenant.
func (s *Service) ListVisitors(ctx context.Context, auth *identity.AuthContext, statusFilter string, page, pageSize int) (HostelVisitorListResponse, error) {
	tenant, err := requirePermission(auth, permVisitorRead)
	if err != nil {
		return HostelVisitorListResponse{}, err
	}
	switch statusFilter {
	case "", visitorRegistered, visitorApproved, visitorCheckedIn, visitorCheckedOut, visitorRejected:
	default:
		return HostelVisitorListResponse{}, errValidation("status is invalid")
	}
	where := `WHERE tenant_id = $1` + scopeSQL(auth, byResident)
	args := []any{tenant}
	if statusFilter != "" {
		args = append(args, statusFilter)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_visitors `+where, args...).Scan(&total); err != nil {
		return HostelVisitorListResponse{}, fmt.Errorf("hostel: count visitors: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+visitorColumns+`
		 FROM hostel_visitors `+where+`
		 ORDER BY visit_date DESC, created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return HostelVisitorListResponse{}, fmt.Errorf("hostel: list visitors: %w", err)
	}
	defer rows.Close()
	out := HostelVisitorListResponse{Data: []HostelVisitor{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		v, err := scanVisitor(rows)
		if err != nil {
			return HostelVisitorListResponse{}, fmt.Errorf("hostel: scan visitor: %w", err)
		}
		out.Data = append(out.Data, v)
	}
	return out, rows.Err()
}

// GetVisitor reads one visitor of the session tenant.
func (s *Service) GetVisitor(ctx context.Context, auth *identity.AuthContext, id string) (*HostelVisitor, error) {
	tenant, err := requirePermission(auth, permVisitorRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("visitor id is not a valid UUID")
	}
	v, err := scanVisitor(s.db.Pool().QueryRow(ctx,
		`SELECT `+visitorColumns+`
		 FROM hostel_visitors WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Visitor")
		}
		return nil, fmt.Errorf("hostel: find visitor: %w", err)
	}
	return &v, nil
}

// CheckInVisitor records a visitor gate check-in.
func (s *Service) CheckInVisitor(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*HostelVisitor, error) {
	tenant, err := requirePermission(auth, permVisitorManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("visitor id is not a valid UUID")
	}
	var updated HostelVisitor
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		v, err := scanVisitor(tx.QueryRow(ctx,
			`SELECT `+visitorColumns+`
			 FROM hostel_visitors WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Visitor")
			}
			return fmt.Errorf("hostel: find visitor: %w", err)
		}
		switch v.Status {
		case visitorRegistered, visitorApproved:
		default:
			return errConflict("hostel.visitor_not_checkinable", "Only a registered or approved visitor can check in.")
		}
		now := time.Now().UTC()
		row, err := scanVisitor(tx.QueryRow(ctx,
			`UPDATE hostel_visitors
			 SET checked_in_at = $3, status = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+visitorColumns,
			tenant, id, now, visitorCheckedIn))
		if err != nil {
			return fmt.Errorf("hostel: check in visitor: %w", err)
		}
		updated = row
		return appendEvent(ctx, s.outbox, tx, eventVisitorCheckedIn, tenant, correlationID, map[string]any{
			"visitor_id": updated.ID,
			"student_id": updated.StudentID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// CheckOutVisitor records a visitor gate check-out.
func (s *Service) CheckOutVisitor(ctx context.Context, auth *identity.AuthContext, id string) (*HostelVisitor, error) {
	tenant, err := requirePermission(auth, permVisitorManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("visitor id is not a valid UUID")
	}
	var updated HostelVisitor
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		v, err := scanVisitor(tx.QueryRow(ctx,
			`SELECT `+visitorColumns+`
			 FROM hostel_visitors WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Visitor")
			}
			return fmt.Errorf("hostel: find visitor: %w", err)
		}
		if v.Status != visitorCheckedIn {
			return errConflict("hostel.visitor_not_checkoutable", "Only a checked-in visitor can check out.")
		}
		now := time.Now().UTC()
		row, err := scanVisitor(tx.QueryRow(ctx,
			`UPDATE hostel_visitors
			 SET checked_out_at = $3, status = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+visitorColumns,
			tenant, id, now, visitorCheckedOut))
		if err != nil {
			return fmt.Errorf("hostel: check out visitor: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- roll-calls ----

const rollCallColumns = `id::text, tenant_id::text, building_id::text,
	roll_call_date::text, session, present_count, absent_count,
	marked_by_user_id::text, status, created_at, updated_at`

func scanRollCall(row pgx.Row) (HostelRollCall, error) {
	var r HostelRollCall
	err := row.Scan(&r.ID, &r.TenantID, &r.BuildingID, &r.RollCallDate,
		&r.Session, &r.PresentCount, &r.AbsentCount, &r.MarkedByUserID,
		&r.Status, &r.CreatedAt, &r.UpdatedAt)
	r.Records = []HostelRollCallRecord{}
	return r, err
}

// rollCallWithRecords loads the per-resident records for a roll-call.
func rollCallWithRecords(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, tenant string, r HostelRollCall) (HostelRollCall, error) {
	rows, err := q.Query(ctx,
		`SELECT student_id::text, status FROM hostel_roll_call_records
		 WHERE tenant_id = $1 AND roll_call_id = $2
		 ORDER BY student_id ASC`, tenant, r.ID)
	if err != nil {
		return r, err
	}
	defer rows.Close()
	for rows.Next() {
		var rec HostelRollCallRecord
		if err := rows.Scan(&rec.StudentID, &rec.Status); err != nil {
			return r, err
		}
		r.Records = append(r.Records, rec)
	}
	return r, rows.Err()
}

// CreateRollCall marks a roll-call for a building, date, and
// session. Present and absent counts are computed from the
// records: on_leave counts as neither. One roll-call per building,
// date, and session.
func (s *Service) CreateRollCall(ctx context.Context, auth *identity.AuthContext, req HostelRollCallCreateRequest, correlationID string) (*HostelRollCall, error) {
	tenant, err := requirePermission(auth, permAttendanceMark)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	if err := inScope(ctx, s.db.Pool(), auth, tenant, "hostel_buildings", byOwnID, req.BuildingID, "Building"); err != nil {
		return nil, err
	}
	if !validDate(req.RollCallDate) {
		return nil, errValidation("roll_call_date must be a YYYY-MM-DD date")
	}
	switch req.Session {
	case "morning", "evening", "night":
	default:
		return nil, errValidation("session is invalid")
	}
	seen := map[string]bool{}
	present := 0
	absent := 0
	for _, rec := range req.Records {
		if !validUUID(rec.StudentID) {
			return nil, errValidation("record student_id is not a valid UUID")
		}
		switch rec.Status {
		case "present":
			present++
		case "absent":
			absent++
		case "on_leave":
		default:
			return nil, errValidation("record status is invalid")
		}
		if seen[rec.StudentID] {
			return nil, errValidation("one record per student")
		}
		seen[rec.StudentID] = true
	}
	var created HostelRollCall
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		for _, rec := range req.Records {
			ok, err := studentExists(ctx, tx, tenant, rec.StudentID)
			if err != nil {
				return fmt.Errorf("hostel: check student: %w", err)
			}
			if !ok {
				return errNotFound("Student")
			}
		}
		row, err := scanRollCall(tx.QueryRow(ctx,
			`INSERT INTO hostel_roll_calls
				(tenant_id, building_id, roll_call_date, session, present_count, absent_count, marked_by_user_id)
			 VALUES ($1, $2, $3::date, $4, $5, $6, $7)
			 RETURNING `+rollCallColumns,
			tenant, req.BuildingID, req.RollCallDate, req.Session, present, absent, auth.User.ID))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("hostel.rollcall_exists", "A roll-call already exists for this building, date, and session.")
			}
			return fmt.Errorf("hostel: create roll-call: %w", err)
		}
		created = row
		for _, rec := range req.Records {
			if _, err := tx.Exec(ctx,
				`INSERT INTO hostel_roll_call_records
					(tenant_id, roll_call_id, student_id, status)
				 VALUES ($1, $2, $3, $4)`,
				tenant, created.ID, rec.StudentID, rec.Status); err != nil {
				return fmt.Errorf("hostel: create roll-call record: %w", err)
			}
		}
		created.Records = req.Records
		if created.Records == nil {
			created.Records = []HostelRollCallRecord{}
		}
		markedBy := auth.User.ID
		return appendEvent(ctx, s.outbox, tx, eventRollCallMarked, tenant, correlationID, map[string]any{
			"roll_call_id":      created.ID,
			"building_id":       created.BuildingID,
			"marked_by_user_id": markedBy,
			"present_count":     present,
			"absent_count":      absent,
		})
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListRollCalls lists roll-calls of the session tenant.
func (s *Service) ListRollCalls(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelRollCallListResponse, error) {
	tenant, err := requirePermission(auth, permRollCallRead)
	if err != nil {
		return HostelRollCallListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_roll_calls WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID), tenant).Scan(&total); err != nil {
		return HostelRollCallListResponse{}, fmt.Errorf("hostel: count roll-calls: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+rollCallColumns+`
		 FROM hostel_roll_calls WHERE tenant_id = $1`+scopeSQL(auth, byBuildingID)+`
		 ORDER BY roll_call_date DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelRollCallListResponse{}, fmt.Errorf("hostel: list roll-calls: %w", err)
	}
	defer rows.Close()
	out := HostelRollCallListResponse{Data: []HostelRollCall{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanRollCall(rows)
		if err != nil {
			return HostelRollCallListResponse{}, fmt.Errorf("hostel: scan roll-call: %w", err)
		}
		r, err = rollCallWithRecords(ctx, s.db.Pool(), tenant, r)
		if err != nil {
			return HostelRollCallListResponse{}, fmt.Errorf("hostel: load roll-call records: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetRollCall reads one roll-call of the session tenant, with its records.
func (s *Service) GetRollCall(ctx context.Context, auth *identity.AuthContext, id string) (*HostelRollCall, error) {
	tenant, err := requirePermission(auth, permRollCallRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("roll-call id is not a valid UUID")
	}
	r, err := scanRollCall(s.db.Pool().QueryRow(ctx,
		`SELECT `+rollCallColumns+`
		 FROM hostel_roll_calls WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Roll-call")
		}
		return nil, fmt.Errorf("hostel: find roll-call: %w", err)
	}
	r, err = rollCallWithRecords(ctx, s.db.Pool(), tenant, r)
	if err != nil {
		return nil, fmt.Errorf("hostel: load roll-call records: %w", err)
	}
	return &r, nil
}

// ---- incidents ----

const incidentColumns = `id::text, tenant_id::text, building_id::text,
	room_id::text, student_id::text, title, description, severity,
	status, restricted, reported_by_user_id::text, created_at, updated_at`

func scanIncident(row pgx.Row) (HostelIncident, error) {
	var in HostelIncident
	err := row.Scan(&in.ID, &in.TenantID, &in.BuildingID, &in.RoomID,
		&in.StudentID, &in.Title, &in.Description, &in.Severity,
		&in.Status, &in.Restricted, &in.ReportedByUserID,
		&in.CreatedAt, &in.UpdatedAt)
	return in, err
}

// CreateIncident reports an incident. Restricted incidents are
// still listed and read only through hostel.incident.manage, which
// is the controlled access: reporters without the manage
// permission cannot read them back.
func (s *Service) CreateIncident(ctx context.Context, auth *identity.AuthContext, req HostelIncidentCreateRequest, correlationID string) (*HostelIncident, error) {
	tenant, err := requirePermission(auth, permIncidentReport)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.BuildingID) {
		return nil, errValidation("building_id is not a valid UUID")
	}
	if req.RoomID != "" && !validUUID(req.RoomID) {
		return nil, errValidation("room_id is not a valid UUID")
	}
	if req.StudentID != "" && !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if strings.TrimSpace(req.Title) == "" {
		return nil, errValidation("title is required")
	}
	if strings.TrimSpace(req.Description) == "" {
		return nil, errValidation("description is required")
	}
	switch req.Severity {
	case "low", "medium", "high", "critical":
	default:
		return nil, errValidation("severity is invalid")
	}
	restricted := false
	if req.Restricted != nil {
		restricted = *req.Restricted
	}
	var created HostelIncident
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := buildingExists(ctx, tx, tenant, req.BuildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		var room, student any
		if req.RoomID != "" {
			ok, err := existsRow(ctx, tx,
				`SELECT count(*) FROM hostel_rooms WHERE tenant_id = $1 AND id = $2`, tenant, req.RoomID)
			if err != nil {
				return fmt.Errorf("hostel: check room: %w", err)
			}
			if !ok {
				return errNotFound("Room")
			}
			room = req.RoomID
		}
		if req.StudentID != "" {
			ok, err := studentExists(ctx, tx, tenant, req.StudentID)
			if err != nil {
				return fmt.Errorf("hostel: check student: %w", err)
			}
			if !ok {
				return errNotFound("Student")
			}
			student = req.StudentID
		}
		row, err := scanIncident(tx.QueryRow(ctx,
			`INSERT INTO hostel_incidents
				(tenant_id, building_id, room_id, student_id, title, description, severity, restricted, reported_by_user_id)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			 RETURNING `+incidentColumns,
			tenant, req.BuildingID, room, student, strings.TrimSpace(req.Title),
			strings.TrimSpace(req.Description), req.Severity, restricted, auth.User.ID))
		if err != nil {
			return fmt.Errorf("hostel: create incident: %w", err)
		}
		created = row
		return appendEvent(ctx, s.outbox, tx, eventIncidentReported, tenant, correlationID, map[string]any{
			"incident_id":         created.ID,
			"building_id":         created.BuildingID,
			"reported_by_user_id": auth.User.ID,
			"restricted":          restricted,
			"severity":            req.Severity,
		})
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListIncidents lists incidents of the session tenant. The
// contract gates list and read on hostel.incident.manage. The
// restricted query flag filters to restricted (or unrestricted)
// incidents only.
func (s *Service) ListIncidents(ctx context.Context, auth *identity.AuthContext, restrictedFilter string, page, pageSize int) (HostelIncidentListResponse, error) {
	tenant, err := requirePermission(auth, permIncidentManage)
	if err != nil {
		return HostelIncidentListResponse{}, err
	}
	var restricted *bool
	switch restrictedFilter {
	case "":
	case "true":
		t := true
		restricted = &t
	case "false":
		f := false
		restricted = &f
	default:
		return HostelIncidentListResponse{}, errValidation("restricted must be a boolean")
	}
	where := `WHERE tenant_id = $1` + scopeSQL(auth, byBuildingID)
	args := []any{tenant}
	if restricted != nil {
		args = append(args, *restricted)
		where += fmt.Sprintf(" AND restricted = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_incidents `+where, args...).Scan(&total); err != nil {
		return HostelIncidentListResponse{}, fmt.Errorf("hostel: count incidents: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+incidentColumns+`
		 FROM hostel_incidents `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return HostelIncidentListResponse{}, fmt.Errorf("hostel: list incidents: %w", err)
	}
	defer rows.Close()
	out := HostelIncidentListResponse{Data: []HostelIncident{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		in, err := scanIncident(rows)
		if err != nil {
			return HostelIncidentListResponse{}, fmt.Errorf("hostel: scan incident: %w", err)
		}
		out.Data = append(out.Data, in)
	}
	return out, rows.Err()
}

// GetIncident reads one incident of the session tenant.
func (s *Service) GetIncident(ctx context.Context, auth *identity.AuthContext, id string) (*HostelIncident, error) {
	tenant, err := requirePermission(auth, permIncidentManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("incident id is not a valid UUID")
	}
	in, err := scanIncident(s.db.Pool().QueryRow(ctx,
		`SELECT `+incidentColumns+`
		 FROM hostel_incidents WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Incident")
		}
		return nil, fmt.Errorf("hostel: find incident: %w", err)
	}
	return &in, nil
}

// UpdateIncident updates an incident. Only allowlisted fields change.
func (s *Service) UpdateIncident(ctx context.Context, auth *identity.AuthContext, id string, req HostelIncidentUpdateRequest) (*HostelIncident, error) {
	tenant, err := requirePermission(auth, permIncidentManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("incident id is not a valid UUID")
	}
	if req.Severity != nil {
		switch *req.Severity {
		case "low", "medium", "high", "critical":
		default:
			return nil, errValidation("severity is invalid")
		}
	}
	if req.Status != nil {
		switch *req.Status {
		case incidentReported, incidentUnderReview, incidentResolved, incidentClosed:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelIncident
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		in, err := scanIncident(tx.QueryRow(ctx,
			`SELECT `+incidentColumns+`
			 FROM hostel_incidents WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Incident")
			}
			return fmt.Errorf("hostel: find incident: %w", err)
		}
		severity := in.Severity
		if req.Severity != nil {
			severity = *req.Severity
		}
		status := in.Status
		if req.Status != nil {
			status = *req.Status
		}
		row, err := scanIncident(tx.QueryRow(ctx,
			`UPDATE hostel_incidents
			 SET severity = $3, status = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+incidentColumns,
			tenant, id, severity, status))
		if err != nil {
			return fmt.Errorf("hostel: update incident: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}
