// Applications, allocations, and the waitlist. Allocation is the
// step after approval: it needs an approved application for the
// student and academic year, an available bed, and room capacity
// headroom. The bed, room, and building on an allocation are
// resolved from the bed chain, never trusted from the request,
// so the chain holds by construction.
package hostel

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
)

// ---- applications ----

const applicationColumns = `id::text, tenant_id::text, student_id::text,
	academic_year_id::text, building_id::text, preferred_room_type,
	decision_note, status, created_at, updated_at`

func scanApplication(row pgx.Row) (HostelApplication, error) {
	var a HostelApplication
	err := row.Scan(&a.ID, &a.TenantID, &a.StudentID, &a.AcademicYearID,
		&a.BuildingID, &a.PreferredRoomType, &a.DecisionNote, &a.Status,
		&a.CreatedAt, &a.UpdatedAt)
	return a, err
}

// CreateApplication submits a hostel application. One live
// application per student and academic year: a second live one is
// a 409. Rejected and withdrawn applications are terminal, so a
// student may apply again after either.
func (s *Service) CreateApplication(ctx context.Context, auth *identity.AuthContext, req HostelApplicationCreateRequest, correlationID string) (*HostelApplication, error) {
	tenant, err := requirePermission(auth, permApplicationCreate)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if !validUUID(req.AcademicYearID) {
		return nil, errValidation("academic_year_id is not a valid UUID")
	}
	if err := s.ownStudent(ctx, auth, tenant, req.StudentID); err != nil {
		return nil, err
	}
	if req.PreferredRoomType != "" && !validRoomType(req.PreferredRoomType) {
		return nil, errValidation("preferred_room_type is invalid")
	}
	var building any
	if strings.TrimSpace(req.BuildingID) != "" {
		if !validUUID(req.BuildingID) {
			return nil, errValidation("building_id is not a valid UUID")
		}
		ok, err := buildingExists(ctx, s.db.Pool(), tenant, req.BuildingID)
		if err != nil {
			return nil, fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return nil, errNotFound("Building")
		}
		building = req.BuildingID
	}
	var preferred any
	if req.PreferredRoomType != "" {
		preferred = req.PreferredRoomType
	}
	var created HostelApplication
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return fmt.Errorf("hostel: check student: %w", err)
		}
		if !ok {
			return errNotFound("Student")
		}
		ok, err = academicYearExists(ctx, tx, tenant, req.AcademicYearID)
		if err != nil {
			return fmt.Errorf("hostel: check academic year: %w", err)
		}
		if !ok {
			return errNotFound("Academic year")
		}
		live, err := existsRow(ctx, tx,
			`SELECT count(*) FROM hostel_applications
			 WHERE tenant_id = $1 AND student_id = $2 AND academic_year_id = $3
			   AND status IN ('submitted', 'under_review', 'approved', 'waitlisted')`,
			tenant, req.StudentID, req.AcademicYearID)
		if err != nil {
			return fmt.Errorf("hostel: check live application: %w", err)
		}
		if live {
			return errConflict("hostel.application_exists", "A live hostel application already exists for this student and academic year.")
		}
		row, err := scanApplication(tx.QueryRow(ctx,
			`INSERT INTO hostel_applications
				(tenant_id, student_id, academic_year_id, building_id, preferred_room_type)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+applicationColumns,
			tenant, req.StudentID, req.AcademicYearID, building, preferred))
		if err != nil {
			return fmt.Errorf("hostel: create application: %w", err)
		}
		created = row
		return appendEvent(ctx, s.outbox, tx, eventApplicationSubmitted, tenant, correlationID, map[string]any{
			"application_id":   created.ID,
			"student_id":       created.StudentID,
			"academic_year_id": created.AcademicYearID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListApplications lists applications of the session tenant.
func (s *Service) ListApplications(ctx context.Context, auth *identity.AuthContext, statusFilter string, page, pageSize int) (HostelApplicationListResponse, error) {
	tenant, err := requirePermission(auth, permApplicationRead)
	if err != nil {
		return HostelApplicationListResponse{}, err
	}
	switch statusFilter {
	case "", applicationSubmitted, applicationUnderReview, applicationApproved,
		applicationRejected, applicationWithdrawn, applicationWaitlisted:
	default:
		return HostelApplicationListResponse{}, errValidation("status is invalid")
	}
	where := `WHERE tenant_id = $1` + scopeSQL(auth, byBuildingID)
	args := []any{tenant}
	if statusFilter != "" {
		args = append(args, statusFilter)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_applications `+where, args...).Scan(&total); err != nil {
		return HostelApplicationListResponse{}, fmt.Errorf("hostel: count applications: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+applicationColumns+`
		 FROM hostel_applications `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return HostelApplicationListResponse{}, fmt.Errorf("hostel: list applications: %w", err)
	}
	defer rows.Close()
	out := HostelApplicationListResponse{Data: []HostelApplication{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		a, err := scanApplication(rows)
		if err != nil {
			return HostelApplicationListResponse{}, fmt.Errorf("hostel: scan application: %w", err)
		}
		out.Data = append(out.Data, a)
	}
	return out, rows.Err()
}

// GetApplication reads one application of the session tenant.
func (s *Service) GetApplication(ctx context.Context, auth *identity.AuthContext, id string) (*HostelApplication, error) {
	tenant, err := requirePermission(auth, permApplicationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("application id is not a valid UUID")
	}
	a, err := scanApplication(s.db.Pool().QueryRow(ctx,
		`SELECT `+applicationColumns+`
		 FROM hostel_applications WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Application")
		}
		return nil, fmt.Errorf("hostel: find application: %w", err)
	}
	return &a, nil
}

// ApproveApplication advances an application one approval step.
// With parent approval configured for the tenant, the first
// approve (warden) moves submitted to under_review and the second
// approve (parent) moves under_review to approved. Without it, one
// approve moves submitted straight to approved. Only the final
// approval emits hostel.application.decided: under_review is a
// pending step, not a decision. Approval never allocates a bed;
// allocation is a separate step.
func (s *Service) ApproveApplication(ctx context.Context, auth *identity.AuthContext, id string, req HostelApplicationDecideRequest, correlationID string) (*HostelApplication, error) {
	tenant, err := requirePermission(auth, permAllocationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("application id is not a valid UUID")
	}
	var updated HostelApplication
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanApplication(tx.QueryRow(ctx,
			`SELECT `+applicationColumns+`
			 FROM hostel_applications WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Application")
			}
			return fmt.Errorf("hostel: find application: %w", err)
		}
		var next string
		decided := false
		switch a.Status {
		case applicationSubmitted:
			twoStep, err := parentApprovalRequired(ctx, tx, tenant)
			if err != nil {
				return fmt.Errorf("hostel: read parent approval config: %w", err)
			}
			if twoStep {
				next = applicationUnderReview
			} else {
				next = applicationApproved
				decided = true
			}
		case applicationUnderReview, applicationWaitlisted:
			next = applicationApproved
			decided = true
		default:
			return errConflict("hostel.application_not_decidable", "Only a request that is waiting for a decision can be approved.")
		}
		note := a.DecisionNote
		if strings.TrimSpace(req.DecisionNote) != "" {
			n := strings.TrimSpace(req.DecisionNote)
			note = &n
		}
		row, err := scanApplication(tx.QueryRow(ctx,
			`UPDATE hostel_applications
			 SET status = $3, decision_note = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+applicationColumns,
			tenant, id, next, note))
		if err != nil {
			return fmt.Errorf("hostel: approve application: %w", err)
		}
		updated = row
		if decided {
			return appendEvent(ctx, s.outbox, tx, eventApplicationDecided, tenant, correlationID, map[string]any{
				"application_id":     updated.ID,
				"decided_by_user_id": auth.User.ID,
				"decision":           "approved",
				"student_id":         updated.StudentID,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// RejectApplication rejects a submitted or under-review
// application and emits hostel.application.decided.
func (s *Service) RejectApplication(ctx context.Context, auth *identity.AuthContext, id string, req HostelApplicationDecideRequest, correlationID string) (*HostelApplication, error) {
	tenant, err := requirePermission(auth, permAllocationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("application id is not a valid UUID")
	}
	var updated HostelApplication
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanApplication(tx.QueryRow(ctx,
			`SELECT `+applicationColumns+`
			 FROM hostel_applications WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Application")
			}
			return fmt.Errorf("hostel: find application: %w", err)
		}
		switch a.Status {
		case applicationSubmitted, applicationUnderReview, applicationWaitlisted:
		default:
			return errConflict("hostel.application_not_decidable", "Only a request that is waiting for a decision can be rejected.")
		}
		note := a.DecisionNote
		if strings.TrimSpace(req.DecisionNote) != "" {
			n := strings.TrimSpace(req.DecisionNote)
			note = &n
		}
		row, err := scanApplication(tx.QueryRow(ctx,
			`UPDATE hostel_applications
			 SET status = $3, decision_note = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+applicationColumns,
			tenant, id, applicationRejected, note))
		if err != nil {
			return fmt.Errorf("hostel: reject application: %w", err)
		}
		updated = row
		return appendEvent(ctx, s.outbox, tx, eventApplicationDecided, tenant, correlationID, map[string]any{
			"application_id":     updated.ID,
			"decided_by_user_id": auth.User.ID,
			"decision":           "rejected",
			"student_id":         updated.StudentID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// WithdrawApplication withdraws a submitted or under-review
// application. No decided event fires: withdrawal is the
// applicant's own act, not a decision.
func (s *Service) WithdrawApplication(ctx context.Context, auth *identity.AuthContext, id string) (*HostelApplication, error) {
	tenant, err := requirePermission(auth, permApplicationCreate)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("application id is not a valid UUID")
	}
	var updated HostelApplication
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanApplication(tx.QueryRow(ctx,
			`SELECT `+applicationColumns+`
			 FROM hostel_applications WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Application")
			}
			return fmt.Errorf("hostel: find application: %w", err)
		}
		if err := s.ownStudent(ctx, auth, tenant, a.StudentID); err != nil {
			return errNotFound("Application")
		}
		switch a.Status {
		case applicationSubmitted, applicationUnderReview, applicationWaitlisted:
		default:
			return errConflict("hostel.application_not_withdrawable", "Only a submitted or under-review application can be withdrawn.")
		}
		row, err := scanApplication(tx.QueryRow(ctx,
			`UPDATE hostel_applications
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+applicationColumns,
			tenant, id, applicationWithdrawn))
		if err != nil {
			return fmt.Errorf("hostel: withdraw application: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- allocations ----

const allocationColumns = `id::text, tenant_id::text, student_id::text,
	bed_id::text, building_id::text, room_id::text, academic_year_id::text,
	check_in_at, check_out_at, status, created_at, updated_at`

func scanAllocation(row pgx.Row) (HostelAllocation, error) {
	var a HostelAllocation
	err := row.Scan(&a.ID, &a.TenantID, &a.StudentID, &a.BedID,
		&a.BuildingID, &a.RoomID, &a.AcademicYearID, &a.CheckInAt,
		&a.CheckOutAt, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

// allocateBedTx inserts one active allocation for bedID and marks
// the bed occupied. It runs inside the caller's transaction, after
// the caller verified the approved application, bed availability,
// and room capacity. It emits hostel.allocation.created and
// hostel.bed.allocated in the same transaction.
func allocateBedTx(ctx context.Context, outbox *database.PostgresOutbox, tx pgx.Tx, tenant, studentID, bedID, roomID, buildingID, yearID, correlationID string) (HostelAllocation, error) {
	var created HostelAllocation
	row, err := scanAllocation(tx.QueryRow(ctx,
		`INSERT INTO hostel_allocations
			(tenant_id, student_id, bed_id, building_id, room_id, academic_year_id)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING `+allocationColumns,
		tenant, studentID, bedID, buildingID, roomID, yearID))
	if err != nil {
		if isUniqueViolation(err) {
			return created, errConflict("hostel.bed_occupied", "The bed already has an active allocation.")
		}
		return created, fmt.Errorf("hostel: create allocation: %w", err)
	}
	created = row
	if _, err := tx.Exec(ctx,
		`UPDATE hostel_beds SET status = $3, updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`, tenant, bedID, bedOccupied); err != nil {
		return created, fmt.Errorf("hostel: occupy bed: %w", err)
	}
	if err := appendEvent(ctx, outbox, tx, eventAllocationCreated, tenant, correlationID, map[string]any{
		"allocation_id":    created.ID,
		"bed_id":           bedID,
		"student_id":       studentID,
		"academic_year_id": yearID,
	}); err != nil {
		return created, err
	}
	if err := appendEvent(ctx, outbox, tx, eventBedAllocated, tenant, correlationID, map[string]any{
		"allocation_id": created.ID,
		"bed_id":        bedID,
		"room_id":       roomID,
		"student_id":    studentID,
	}); err != nil {
		return created, err
	}
	return created, nil
}

// checkAllocationPrereqs verifies, inside the transaction, that
// the student has an approved application for the year, the bed is
// available, and the room has capacity headroom. It returns the
// bed chain.
func checkAllocationPrereqs(ctx context.Context, tx pgx.Tx, tenant, studentID, bedID, yearID string) (roomID, buildingID string, err error) {
	approved, err := existsRow(ctx, tx,
		`SELECT count(*) FROM hostel_applications
		 WHERE tenant_id = $1 AND student_id = $2 AND academic_year_id = $3 AND status = 'approved'`,
		tenant, studentID, yearID)
	if err != nil {
		return "", "", fmt.Errorf("hostel: check approved application: %w", err)
	}
	if !approved {
		return "", "", errConflict("hostel.application_not_approved", "Allocating a bed requires an approved application for the student and academic year.")
	}
	// The write locks the student row, so two requests at once cannot
	// both pass the one-bed check below.
	if err := setResidencyTx(ctx, tx, tenant, studentID, "hosteller"); err != nil {
		return "", "", err
	}
	housed, err := existsRow(ctx, tx,
		`SELECT count(*) FROM hostel_allocations
		 WHERE tenant_id = $1 AND student_id = $2 AND status = 'active'`, tenant, studentID)
	if err != nil {
		return "", "", fmt.Errorf("hostel: check current bed: %w", err)
	}
	if housed {
		return "", "", errConflict("hostel.student_has_bed", "This student already has a bed. Move them instead.")
	}
	var bedStatus string
	var capacity int
	err = tx.QueryRow(ctx,
		`SELECT b.status, r.capacity
		 FROM hostel_beds b
		 JOIN hostel_rooms r ON r.tenant_id = b.tenant_id AND r.id = b.room_id
		 WHERE b.tenant_id = $1 AND b.id = $2 FOR UPDATE OF b`,
		tenant, bedID).Scan(&bedStatus, &capacity)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", errNotFound("Bed")
		}
		return "", "", fmt.Errorf("hostel: find bed: %w", err)
	}
	if bedStatus != bedAvailable {
		return "", "", errConflict("hostel.bed_unavailable", "The bed is not available for allocation.")
	}
	roomID, buildingID, ok, err := bedChain(ctx, tx, tenant, bedID)
	if err != nil {
		return "", "", fmt.Errorf("hostel: resolve bed chain: %w", err)
	}
	if !ok {
		return "", "", errNotFound("Bed")
	}
	if err := checkBuildingOpenTx(ctx, tx, tenant, buildingID); err != nil {
		return "", "", err
	}
	var active int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM hostel_allocations
		 WHERE tenant_id = $1 AND room_id = $2 AND status = 'active'`,
		tenant, roomID).Scan(&active); err != nil {
		return "", "", fmt.Errorf("hostel: count room allocations: %w", err)
	}
	if active >= capacity {
		return "", "", errConflict("hostel.room_full", "The room already holds its full capacity of residents.")
	}
	return roomID, buildingID, nil
}

// CreateAllocation allocates a bed to a student. It requires an
// approved application, an available bed, and room capacity. The
// bed becomes occupied.
func (s *Service) CreateAllocation(ctx context.Context, auth *identity.AuthContext, req HostelAllocationCreateRequest, correlationID string) (*HostelAllocation, error) {
	tenant, err := requirePermission(auth, permAllocationManage)
	if err != nil {
		return nil, err
	}
	if req.Direct {
		if _, err := requirePermission(auth, permApplicationCreate); err != nil {
			return nil, err
		}
		if _, limited := hostelScope(auth); limited {
			return nil, errForbidden(permApplicationCreate)
		}
	}
	if !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if !validUUID(req.BedID) {
		return nil, errValidation("bed_id is not a valid UUID")
	}
	if !validUUID(req.AcademicYearID) {
		return nil, errValidation("academic_year_id is not a valid UUID")
	}
	if err := inScope(ctx, s.db.Pool(), auth, tenant, "hostel_beds", byRoom, req.BedID, "Bed"); err != nil {
		return nil, err
	}
	var created HostelAllocation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return fmt.Errorf("hostel: check student: %w", err)
		}
		if !ok {
			return errNotFound("Student")
		}
		ok, err = academicYearExists(ctx, tx, tenant, req.AcademicYearID)
		if err != nil {
			return fmt.Errorf("hostel: check academic year: %w", err)
		}
		if !ok {
			return errNotFound("Academic year")
		}
		if req.Direct {
			if err := s.approveForBedTx(ctx, tx, auth, tenant, correlationID, req); err != nil {
				return err
			}
		}
		roomID, buildingID, err := checkAllocationPrereqs(ctx, tx, tenant, req.StudentID, req.BedID, req.AcademicYearID)
		if err != nil {
			return err
		}
		created, err = allocateBedTx(ctx, s.outbox, tx, tenant, req.StudentID, req.BedID, roomID, buildingID, req.AcademicYearID, correlationID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListAllocations lists allocations of the session tenant.
func (s *Service) ListAllocations(ctx context.Context, auth *identity.AuthContext, statusFilter string, page, pageSize int) (HostelAllocationListResponse, error) {
	tenant, err := requirePermission(auth, permAllocationRead)
	if err != nil {
		return HostelAllocationListResponse{}, err
	}
	switch statusFilter {
	case "", allocationActive, allocationTransferred, allocationCheckedOut, allocationVacated:
	default:
		return HostelAllocationListResponse{}, errValidation("status is invalid")
	}
	where := `WHERE tenant_id = $1` + scopeSQL(auth, byBuildingID)
	args := []any{tenant}
	if statusFilter != "" {
		args = append(args, statusFilter)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_allocations `+where, args...).Scan(&total); err != nil {
		return HostelAllocationListResponse{}, fmt.Errorf("hostel: count allocations: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+allocationColumns+`
		 FROM hostel_allocations `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return HostelAllocationListResponse{}, fmt.Errorf("hostel: list allocations: %w", err)
	}
	defer rows.Close()
	out := HostelAllocationListResponse{Data: []HostelAllocation{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		a, err := scanAllocation(rows)
		if err != nil {
			return HostelAllocationListResponse{}, fmt.Errorf("hostel: scan allocation: %w", err)
		}
		out.Data = append(out.Data, a)
	}
	return out, rows.Err()
}

// GetAllocation reads one allocation of the session tenant.
func (s *Service) GetAllocation(ctx context.Context, auth *identity.AuthContext, id string) (*HostelAllocation, error) {
	tenant, err := requirePermission(auth, permAllocationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("allocation id is not a valid UUID")
	}
	a, err := scanAllocation(s.db.Pool().QueryRow(ctx,
		`SELECT `+allocationColumns+`
		 FROM hostel_allocations WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Allocation")
		}
		return nil, fmt.Errorf("hostel: find allocation: %w", err)
	}
	return &a, nil
}

// freeBedTx marks a bed available again. It runs inside the
// caller's transaction.
func freeBedTx(ctx context.Context, tx pgx.Tx, tenant, bedID string) error {
	_, err := tx.Exec(ctx,
		`UPDATE hostel_beds SET status = $3, updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`, tenant, bedID, bedAvailable)
	return err
}

// CheckInAllocation records a resident check-in: it stamps
// check_in_at on an active allocation that has not checked in.
func (s *Service) CheckInAllocation(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*HostelAllocation, error) {
	tenant, err := requirePermission(auth, permAllocationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("allocation id is not a valid UUID")
	}
	var updated HostelAllocation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanAllocation(tx.QueryRow(ctx,
			`SELECT `+allocationColumns+`
			 FROM hostel_allocations WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Allocation")
			}
			return fmt.Errorf("hostel: find allocation: %w", err)
		}
		if a.Status != allocationActive {
			return errConflict("hostel.allocation_not_active", "Only an active allocation can check in.")
		}
		if a.CheckInAt != nil {
			return errConflict("hostel.already_checked_in", "The resident has already checked in.")
		}
		now := time.Now().UTC()
		row, err := scanAllocation(tx.QueryRow(ctx,
			`UPDATE hostel_allocations
			 SET check_in_at = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+allocationColumns,
			tenant, id, now))
		if err != nil {
			return fmt.Errorf("hostel: check in allocation: %w", err)
		}
		updated = row
		return appendEvent(ctx, s.outbox, tx, eventResidentCheckedIn, tenant, correlationID, map[string]any{
			"allocation_id": updated.ID,
			"bed_id":        updated.BedID,
			"student_id":    updated.StudentID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// CheckOutAllocation records a resident check-out: it stamps
// check_out_at, closes the allocation, and frees the bed.
func (s *Service) CheckOutAllocation(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*HostelAllocation, error) {
	tenant, err := requirePermission(auth, permAllocationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("allocation id is not a valid UUID")
	}
	var updated HostelAllocation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanAllocation(tx.QueryRow(ctx,
			`SELECT `+allocationColumns+`
			 FROM hostel_allocations WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Allocation")
			}
			return fmt.Errorf("hostel: find allocation: %w", err)
		}
		if a.Status != allocationActive {
			return errConflict("hostel.allocation_not_active", "Only an active allocation can check out.")
		}
		now := time.Now().UTC()
		row, err := scanAllocation(tx.QueryRow(ctx,
			`UPDATE hostel_allocations
			 SET check_out_at = $3, status = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+allocationColumns,
			tenant, id, now, allocationCheckedOut))
		if err != nil {
			return fmt.Errorf("hostel: check out allocation: %w", err)
		}
		updated = row
		if err := freeBedTx(ctx, tx, tenant, updated.BedID); err != nil {
			return fmt.Errorf("hostel: free bed: %w", err)
		}
		if err := endStayTx(ctx, tx, tenant, updated); err != nil {
			return err
		}
		return appendEvent(ctx, s.outbox, tx, eventResidentCheckedOut, tenant, correlationID, map[string]any{
			"allocation_id": updated.ID,
			"bed_id":        updated.BedID,
			"student_id":    updated.StudentID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// TransferAllocation moves an allocation to another bed. The old
// allocation row closes as transferred and stays as occupancy
// history; a new active allocation opens on the new bed, and the
// old bed becomes available.
func (s *Service) TransferAllocation(ctx context.Context, auth *identity.AuthContext, id string, req HostelAllocationTransferRequest, correlationID string) (*HostelAllocation, error) {
	tenant, err := requirePermission(auth, permAllocationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("allocation id is not a valid UUID")
	}
	if !validUUID(req.ToBedID) {
		return nil, errValidation("to_bed_id is not a valid UUID")
	}
	if err := inScope(ctx, s.db.Pool(), auth, tenant, "hostel_beds", byRoom, req.ToBedID, "Bed"); err != nil {
		return nil, err
	}
	var created HostelAllocation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		old, err := scanAllocation(tx.QueryRow(ctx,
			`SELECT `+allocationColumns+`
			 FROM hostel_allocations WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Allocation")
			}
			return fmt.Errorf("hostel: find allocation: %w", err)
		}
		if old.Status != allocationActive {
			return errConflict("hostel.allocation_not_active", "Only an active allocation can transfer.")
		}
		if req.ToBedID == old.BedID {
			return errConflict("hostel.transfer_same_bed", "The destination bed is the current bed.")
		}
		// The new bed needs the same checks as a fresh allocation,
		// except the approved-application check: the resident is
		// already allocated for the year.
		var bedStatus string
		var capacity int
		err = tx.QueryRow(ctx,
			`SELECT b.status, r.capacity
			 FROM hostel_beds b
			 JOIN hostel_rooms r ON r.tenant_id = b.tenant_id AND r.id = b.room_id
			 WHERE b.tenant_id = $1 AND b.id = $2 FOR UPDATE OF b`,
			tenant, req.ToBedID).Scan(&bedStatus, &capacity)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Bed")
			}
			return fmt.Errorf("hostel: find destination bed: %w", err)
		}
		if bedStatus != bedAvailable {
			return errConflict("hostel.bed_unavailable", "The destination bed is not available for allocation.")
		}
		roomID, buildingID, ok, err := bedChain(ctx, tx, tenant, req.ToBedID)
		if err != nil {
			return fmt.Errorf("hostel: resolve bed chain: %w", err)
		}
		if !ok {
			return errNotFound("Bed")
		}
		if err := checkBuildingOpenTx(ctx, tx, tenant, buildingID); err != nil {
			return err
		}
		var active int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM hostel_allocations
			 WHERE tenant_id = $1 AND room_id = $2 AND status = 'active'`,
			tenant, roomID).Scan(&active); err != nil {
			return fmt.Errorf("hostel: count room allocations: %w", err)
		}
		if active >= capacity {
			return errConflict("hostel.room_full", "The destination room already holds its full capacity of residents.")
		}
		if _, err := tx.Exec(ctx,
			`UPDATE hostel_allocations
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`,
			tenant, id, allocationTransferred); err != nil {
			return fmt.Errorf("hostel: close old allocation: %w", err)
		}
		if err := freeBedTx(ctx, tx, tenant, old.BedID); err != nil {
			return fmt.Errorf("hostel: free old bed: %w", err)
		}
		created, err = allocateBedTx(ctx, s.outbox, tx, tenant, old.StudentID, req.ToBedID, roomID, buildingID, old.AcademicYearID, correlationID)
		if err != nil {
			return err
		}
		// allocateBedTx emits allocation.created and bed.allocated;
		// a transfer also emits its own transfer event.
		return appendEvent(ctx, s.outbox, tx, eventAllocationTransferred, tenant, correlationID, map[string]any{
			"allocation_id": created.ID,
			"from_bed_id":   old.BedID,
			"student_id":    old.StudentID,
			"to_bed_id":     req.ToBedID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// VacateAllocation vacates an allocation at the end of residence.
// The bed becomes available and the occupancy history is kept.
func (s *Service) VacateAllocation(ctx context.Context, auth *identity.AuthContext, id string) (*HostelAllocation, error) {
	tenant, err := requirePermission(auth, permAllocationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("allocation id is not a valid UUID")
	}
	var updated HostelAllocation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		a, err := scanAllocation(tx.QueryRow(ctx,
			`SELECT `+allocationColumns+`
			 FROM hostel_allocations WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Allocation")
			}
			return fmt.Errorf("hostel: find allocation: %w", err)
		}
		if a.Status != allocationActive {
			return errConflict("hostel.allocation_not_active", "Only an active allocation can be vacated.")
		}
		row, err := scanAllocation(tx.QueryRow(ctx,
			`UPDATE hostel_allocations
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+allocationColumns,
			tenant, id, allocationVacated))
		if err != nil {
			return fmt.Errorf("hostel: vacate allocation: %w", err)
		}
		updated = row
		if err := freeBedTx(ctx, tx, tenant, updated.BedID); err != nil {
			return fmt.Errorf("hostel: free bed: %w", err)
		}
		if err := endStayTx(ctx, tx, tenant, updated); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- waitlist ----

const waitlistColumns = `id::text, tenant_id::text, student_id::text,
	building_id::text, preferred_room_type, position, status,
	created_at, updated_at`

func scanWaitlistEntry(row pgx.Row) (HostelWaitlistEntry, error) {
	var w HostelWaitlistEntry
	err := row.Scan(&w.ID, &w.TenantID, &w.StudentID, &w.BuildingID,
		&w.PreferredRoomType, &w.Position, &w.Status, &w.CreatedAt, &w.UpdatedAt)
	return w, err
}

// CreateWaitlistEntry joins the waitlist. The position is the next
// queue position among waiting entries in the tenant: positions
// are service-managed queue order, and entries keep their position
// once assigned.
func (s *Service) CreateWaitlistEntry(ctx context.Context, auth *identity.AuthContext, req HostelWaitlistEntryCreateRequest) (*HostelWaitlistEntry, error) {
	tenant, err := requirePermission(auth, permApplicationCreate)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.StudentID) {
		return nil, errValidation("student_id is not a valid UUID")
	}
	if err := s.ownStudent(ctx, auth, tenant, req.StudentID); err != nil {
		return nil, err
	}
	if req.PreferredRoomType != "" && !validRoomType(req.PreferredRoomType) {
		return nil, errValidation("preferred_room_type is invalid")
	}
	var building any
	if strings.TrimSpace(req.BuildingID) != "" {
		if !validUUID(req.BuildingID) {
			return nil, errValidation("building_id is not a valid UUID")
		}
		ok, err := buildingExists(ctx, s.db.Pool(), tenant, req.BuildingID)
		if err != nil {
			return nil, fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return nil, errNotFound("Building")
		}
		building = req.BuildingID
	}
	var preferred any
	if req.PreferredRoomType != "" {
		preferred = req.PreferredRoomType
	}
	var created HostelWaitlistEntry
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return fmt.Errorf("hostel: check student: %w", err)
		}
		if !ok {
			return errNotFound("Student")
		}
		var maxPos *int
		if err := tx.QueryRow(ctx,
			`SELECT max(position) FROM hostel_waitlist_entries
			 WHERE tenant_id = $1 AND status = 'waiting'`, tenant).Scan(&maxPos); err != nil {
			return fmt.Errorf("hostel: read waitlist tail: %w", err)
		}
		position := 1
		if maxPos != nil {
			position = *maxPos + 1
		}
		row, err := scanWaitlistEntry(tx.QueryRow(ctx,
			`INSERT INTO hostel_waitlist_entries
				(tenant_id, student_id, building_id, preferred_room_type, position)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+waitlistColumns,
			tenant, req.StudentID, building, preferred, position))
		if err != nil {
			return fmt.Errorf("hostel: create waitlist entry: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListWaitlistEntries lists waitlist entries of the session tenant,
// in queue order.
func (s *Service) ListWaitlistEntries(ctx context.Context, auth *identity.AuthContext, statusFilter string, page, pageSize int) (HostelWaitlistEntryListResponse, error) {
	tenant, err := requirePermission(auth, permAllocationRead)
	if err != nil {
		return HostelWaitlistEntryListResponse{}, err
	}
	switch statusFilter {
	case "", waitlistWaiting, waitlistOffered, waitlistAllocated, waitlistExpired, waitlistCancelled:
	default:
		return HostelWaitlistEntryListResponse{}, errValidation("status is invalid")
	}
	where := `WHERE tenant_id = $1` + scopeSQL(auth, byBuildingID)
	args := []any{tenant}
	if statusFilter != "" {
		args = append(args, statusFilter)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_waitlist_entries `+where, args...).Scan(&total); err != nil {
		return HostelWaitlistEntryListResponse{}, fmt.Errorf("hostel: count waitlist: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+waitlistColumns+`
		 FROM hostel_waitlist_entries `+where+`
		 ORDER BY position ASC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return HostelWaitlistEntryListResponse{}, fmt.Errorf("hostel: list waitlist: %w", err)
	}
	defer rows.Close()
	out := HostelWaitlistEntryListResponse{Data: []HostelWaitlistEntry{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		w, err := scanWaitlistEntry(rows)
		if err != nil {
			return HostelWaitlistEntryListResponse{}, fmt.Errorf("hostel: scan waitlist entry: %w", err)
		}
		out.Data = append(out.Data, w)
	}
	return out, rows.Err()
}

// GetWaitlistEntry reads one waitlist entry of the session tenant.
func (s *Service) GetWaitlistEntry(ctx context.Context, auth *identity.AuthContext, id string) (*HostelWaitlistEntry, error) {
	tenant, err := requirePermission(auth, permAllocationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("waitlist id is not a valid UUID")
	}
	w, err := scanWaitlistEntry(s.db.Pool().QueryRow(ctx,
		`SELECT `+waitlistColumns+`
		 FROM hostel_waitlist_entries WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Waitlist entry")
		}
		return nil, fmt.Errorf("hostel: find waitlist entry: %w", err)
	}
	return &w, nil
}

// CancelWaitlistEntry cancels a waiting or offered entry. The
// position stays on the cancelled row: queue order is history,
// and later entries keep their positions.
func (s *Service) CancelWaitlistEntry(ctx context.Context, auth *identity.AuthContext, id string) (*HostelWaitlistEntry, error) {
	tenant, err := requirePermission(auth, permApplicationCreate)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("waitlist id is not a valid UUID")
	}
	var updated HostelWaitlistEntry
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		w, err := scanWaitlistEntry(tx.QueryRow(ctx,
			`SELECT `+waitlistColumns+`
			 FROM hostel_waitlist_entries WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Waitlist entry")
			}
			return fmt.Errorf("hostel: find waitlist entry: %w", err)
		}
		if err := s.ownStudent(ctx, auth, tenant, w.StudentID); err != nil {
			return errNotFound("Waitlist entry")
		}
		switch w.Status {
		case waitlistWaiting, waitlistOffered:
		default:
			return errConflict("hostel.waitlist_not_cancellable", "Only a waiting or offered waitlist entry can be cancelled.")
		}
		row, err := scanWaitlistEntry(tx.QueryRow(ctx,
			`UPDATE hostel_waitlist_entries
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+waitlistColumns,
			tenant, id, waitlistCancelled))
		if err != nil {
			return fmt.Errorf("hostel: cancel waitlist entry: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}
