// Allotment: who sleeps in which bed, who still needs one, and what a
// family sees of its own children's hostel places.
package hostel

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// familyAuth returns the caller seen only as a parent or student. ok is
// false when a staff role is what lets them ask for hostel places.
func familyAuth(auth *identity.AuthContext) (family *identity.AuthContext, ok bool) {
	if auth == nil || auth.ActiveMembership == nil {
		return nil, false
	}
	own := *auth.ActiveMembership
	own.Roles = nil
	for _, role := range auth.ActiveMembership.Roles {
		if identity.MembershipIsOwnScoped(identity.Membership{Roles: []identity.RoleAssignment{role}}) {
			own.Roles = append(own.Roles, role)
			continue
		}
		for _, p := range identity.PermissionsFor(role) {
			if p == permApplicationCreate {
				return nil, false
			}
		}
	}
	copied := *auth
	copied.ActiveMembership = &own
	return &copied, true
}

// ownStudent refuses a parent or student acting for a student who is
// not theirs, including a warden who is also a parent.
func (s *Service) ownStudent(ctx context.Context, auth *identity.AuthContext, tenant, studentID string) error {
	if _, family := familyAuth(auth); !family {
		return nil
	}
	ids, err := s.ownStudentIDs(ctx, auth, tenant)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if id == studentID {
			return nil
		}
	}
	return errNotFound("Student")
}

// ownStudentIDs is empty for staff.
func (s *Service) ownStudentIDs(ctx context.Context, auth *identity.AuthContext, tenant string) ([]string, error) {
	family, ok := familyAuth(auth)
	if !ok || s.scope == nil {
		return []string{}, nil
	}
	ids, narrowed, err := s.scope.VisibleStudentIDs(ctx, tenant, family)
	if err != nil {
		return nil, fmt.Errorf("hostel: own students: %w", err)
	}
	if !narrowed || ids == nil {
		return []string{}, nil
	}
	return ids, nil
}

// checkBuildingOpenTx refuses a bed in a closed hostel.
func checkBuildingOpenTx(ctx context.Context, tx pgx.Tx, tenant, buildingID string) error {
	open, err := existsRow(ctx, tx, `SELECT count(*) FROM hostel_buildings WHERE tenant_id = $1 AND id = $2 AND status <> 'inactive'`, tenant, buildingID)
	if err != nil {
		return fmt.Errorf("hostel: check building status: %w", err)
	}
	if !open {
		return errConflict("hostel.building_closed", "This hostel is closed. Choose a bed in another one.")
	}
	return nil
}

// setResidencyTx keeps the student record in step with the beds, in
// the same transaction. It writes one column the students domain owns;
// an event would leave the two disagreeing until it was handled.
func setResidencyTx(ctx context.Context, tx pgx.Tx, tenant, studentID, residency string) error {
	if _, err := tx.Exec(ctx, `UPDATE students SET residency = $3, updated_at = now() WHERE tenant_id = $1 AND id = $2`, tenant, studentID, residency); err != nil {
		return fmt.Errorf("hostel: set residency: %w", err)
	}
	return nil
}

// endStayTx runs when a student leaves the hostel: a day scholar again,
// and free to ask for a place later.
func endStayTx(ctx context.Context, tx pgx.Tx, tenant string, a HostelAllocation) error {
	if _, err := tx.Exec(ctx, `UPDATE hostel_applications SET status = 'withdrawn', updated_at = now()
		WHERE tenant_id = $1 AND student_id = $2 AND academic_year_id = $3 AND status = 'approved'`, tenant, a.StudentID, a.AcademicYearID); err != nil {
		return fmt.Errorf("hostel: close application: %w", err)
	}
	return setResidencyTx(ctx, tx, tenant, a.StudentID, "day_scholar")
}

// approveForBedTx is the "direct" allotment: the school gives a bed
// without a request, so the approved application is recorded here.
func (s *Service) approveForBedTx(ctx context.Context, tx pgx.Tx, auth *identity.AuthContext, tenant, correlationID string, req HostelAllocationCreateRequest) error {
	approved, err := existsRow(ctx, tx, `SELECT count(*) FROM hostel_applications WHERE tenant_id = $1 AND student_id = $2 AND academic_year_id = $3 AND status = 'approved'`, tenant, req.StudentID, req.AcademicYearID)
	if err != nil {
		return fmt.Errorf("hostel: check approved application: %w", err)
	}
	if approved {
		return nil
	}
	var id string
	err = tx.QueryRow(ctx, `
		WITH open AS (
			UPDATE hostel_applications SET status = 'approved', updated_at = now()
			WHERE tenant_id = $1 AND student_id = $2 AND academic_year_id = $3 AND status IN ('submitted', 'under_review', 'waitlisted')
			RETURNING id),
		added AS (
			INSERT INTO hostel_applications (tenant_id, student_id, academic_year_id, building_id, status)
			SELECT $1, $2, $3, k.building_id, 'approved'
			FROM hostel_beds d JOIN hostel_rooms r ON r.id = d.room_id JOIN hostel_floors f ON f.id = r.floor_id JOIN hostel_blocks k ON k.id = f.block_id
			WHERE d.tenant_id = $1 AND d.id = $4 AND NOT EXISTS (SELECT 1 FROM open)
			RETURNING id)
		SELECT id::text FROM open UNION ALL SELECT id::text FROM added LIMIT 1`,
		tenant, req.StudentID, req.AcademicYearID, req.BedID).Scan(&id)
	if err == pgx.ErrNoRows {
		return errNotFound("Bed")
	}
	if err != nil {
		return fmt.Errorf("hostel: approve for bed: %w", err)
	}
	return appendEvent(ctx, s.outbox, tx, eventApplicationDecided, tenant, correlationID, map[string]any{
		"application_id": id, "decided_by_user_id": auth.User.ID, "decision": "approved", "student_id": req.StudentID,
	})
}

// HostelBedPlace is one bed and who has it now.
type HostelBedPlace struct {
	BedID        string     `json:"bed_id"`
	BedNumber    string     `json:"bed_number"`
	Status       string     `json:"status"`
	RoomID       string     `json:"room_id"`
	RoomNumber   string     `json:"room_number"`
	RoomType     string     `json:"room_type"`
	FloorNumber  int        `json:"floor_number"`
	BlockName    string     `json:"block_name"`
	BuildingID   string     `json:"building_id"`
	AllocationID *string    `json:"allocation_id"`
	StudentID    *string    `json:"student_id"`
	StudentName  *string    `json:"student_name"`
	ClassName    *string    `json:"class_name"`
	Since        *time.Time `json:"since"`
}

// HostelBedRequest is an accepted student who has no bed yet.
type HostelBedRequest struct {
	StudentID         string    `json:"student_id"`
	StudentName       string    `json:"student_name"`
	ClassName         *string   `json:"class_name"`
	AcademicYearID    string    `json:"academic_year_id"`
	BuildingID        *string   `json:"building_id"`
	PreferredRoomType *string   `json:"preferred_room_type"`
	AcceptedAt        time.Time `json:"accepted_at"`
}

type HostelBedMapResponse struct {
	Beds    []HostelBedPlace   `json:"beds"`
	Waiting []HostelBedRequest `json:"waiting"`
}

// BedMap returns every bed of the caller's open hostels, and the
// accepted students still without one.
func (s *Service) BedMap(ctx context.Context, auth *identity.AuthContext) (HostelBedMapResponse, error) {
	out := HostelBedMapResponse{Beds: []HostelBedPlace{}, Waiting: []HostelBedRequest{}}
	tenant, err := requirePermission(auth, permAllocationRead)
	if err != nil {
		return out, err
	}
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		// ponytail: every bed in one reply; page by hostel past a few thousand beds.
		rows, err := tx.Query(ctx, `
			SELECT d.id::text, d.bed_number, d.status, r.id::text, r.room_number, r.room_type, f.floor_number, k.name, k.building_id::text,
			  a.id::text, a.student_id::text, trim(st.first_name || ' ' || st.last_name), c.name, a.created_at
			FROM hostel_beds d
			JOIN hostel_rooms r ON r.id = d.room_id
			JOIN hostel_floors f ON f.id = r.floor_id
			JOIN hostel_blocks k ON k.id = f.block_id
			JOIN hostel_buildings b ON b.id = k.building_id AND b.status <> 'inactive'
			LEFT JOIN hostel_allocations a ON a.bed_id = d.id AND a.tenant_id = d.tenant_id AND a.status = 'active'
			LEFT JOIN students st ON st.id = a.student_id
			LEFT JOIN academic_structures c ON c.id = st.structure_id
			WHERE d.tenant_id = $1`+scopeSQL(auth, "k.building_id IN (%s)")+`
			ORDER BY b.name, k.name, f.floor_number, length(r.room_number), r.room_number, length(d.bed_number), d.bed_number`, tenant)
		if err != nil {
			return fmt.Errorf("hostel: bed map: %w", err)
		}
		if out.Beds, err = pgx.CollectRows(rows, pgx.RowToStructByPos[HostelBedPlace]); err != nil {
			return fmt.Errorf("hostel: bed map rows: %w", err)
		}
		rows, err = tx.Query(ctx, `
			SELECT p.student_id::text, trim(st.first_name || ' ' || st.last_name), c.name, p.academic_year_id::text, p.building_id::text, p.preferred_room_type, p.updated_at
			FROM hostel_applications p
			JOIN students st ON st.id = p.student_id
			LEFT JOIN academic_structures c ON c.id = st.structure_id
			WHERE p.tenant_id = $1 AND p.status = 'approved'`+scopeSQL(auth, "p.building_id IN (%s)")+`
			  AND NOT EXISTS (SELECT 1 FROM hostel_allocations a WHERE a.tenant_id = $1 AND a.student_id = p.student_id AND a.status = 'active')
			ORDER BY p.updated_at, p.id`, tenant)
		if err != nil {
			return fmt.Errorf("hostel: waiting for a bed: %w", err)
		}
		out.Waiting, err = pgx.CollectRows(rows, pgx.RowToStructByPos[HostelBedRequest])
		return err
	})
	return out, err
}

func (h *handler) bedMap(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.BedMap(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// HostelFamilyChild is one of the caller's children: their newest
// request this year and, once given, their bed.
type HostelFamilyChild struct {
	StudentID         string  `json:"student_id"`
	Name              string  `json:"name"`
	AcademicYearID    string  `json:"academic_year_id"`
	ApplicationID     *string `json:"application_id"`
	ApplicationStatus *string `json:"application_status"`
	HostelName        *string `json:"hostel_name"`
	RoomNumber        *string `json:"room_number"`
	BedNumber         *string `json:"bed_number"`
}

// HostelOpenPlace is a hostel a family can ask for.
type HostelOpenPlace struct {
	BuildingID   string `json:"building_id"`
	Name         string `json:"name"`
	BuildingType string `json:"building_type"`
	FreeBeds     int    `json:"free_beds"`
}

type HostelFamilyResponse struct {
	Children []HostelFamilyChild `json:"children"`
	Hostels  []HostelOpenPlace   `json:"hostels"`
}

// Family returns the hostel places of the caller's own children and
// the hostels they can ask for. It shows no other family.
func (s *Service) Family(ctx context.Context, auth *identity.AuthContext) (HostelFamilyResponse, error) {
	out := HostelFamilyResponse{Children: []HostelFamilyChild{}, Hostels: []HostelOpenPlace{}}
	tenant, err := requirePermission(auth, permApplicationCreate)
	if err != nil {
		return out, err
	}
	ids, err := s.ownStudentIDs(ctx, auth, tenant)
	if err != nil {
		return out, err
	}
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT st.id::text, trim(st.first_name || ' ' || st.last_name), st.academic_year_id::text, p.id::text, p.status,
			  COALESCE(ab.name, pb.name), r.room_number, d.bed_number
			FROM students st
			LEFT JOIN LATERAL (SELECT * FROM hostel_applications x WHERE x.tenant_id = st.tenant_id AND x.student_id = st.id
			  AND x.academic_year_id = st.academic_year_id ORDER BY x.created_at DESC, x.id DESC LIMIT 1) p ON true
			LEFT JOIN hostel_buildings pb ON pb.id = p.building_id
			LEFT JOIN hostel_allocations a ON a.tenant_id = st.tenant_id AND a.student_id = st.id AND a.status = 'active'
			LEFT JOIN hostel_buildings ab ON ab.id = a.building_id
			LEFT JOIN hostel_rooms r ON r.id = a.room_id
			LEFT JOIN hostel_beds d ON d.id = a.bed_id
			WHERE st.tenant_id = $1 AND st.id::text = ANY($2) ORDER BY 2, 1`, tenant, ids)
		if err != nil {
			return fmt.Errorf("hostel: family: %w", err)
		}
		if out.Children, err = pgx.CollectRows(rows, pgx.RowToStructByPos[HostelFamilyChild]); err != nil {
			return fmt.Errorf("hostel: family rows: %w", err)
		}
		rows, err = tx.Query(ctx, `
			SELECT b.id::text, b.name, b.building_type, count(d.id)::int
			FROM hostel_buildings b
			LEFT JOIN hostel_blocks k ON k.building_id = b.id
			LEFT JOIN hostel_floors f ON f.block_id = k.id
			LEFT JOIN hostel_rooms r ON r.floor_id = f.id
			LEFT JOIN hostel_beds d ON d.room_id = r.id AND d.status = 'available'
			WHERE b.tenant_id = $1 AND b.status = 'active' AND b.building_type <> 'staff' GROUP BY b.id ORDER BY b.name`, tenant)
		if err != nil {
			return fmt.Errorf("hostel: open hostels: %w", err)
		}
		out.Hostels, err = pgx.CollectRows(rows, pgx.RowToStructByPos[HostelOpenPlace])
		return err
	})
	return out, err
}

func (h *handler) family(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.Family(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
