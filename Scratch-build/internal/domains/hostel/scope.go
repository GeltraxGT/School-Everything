// Hostel scope: a warden assigned to one or more hostels
// (scope_type hostel_building) sees and acts on those hostels only.
// A role that grants hostel permissions at tenant scope sees all.
package hostel

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// hostelScope returns the hostels the caller is limited to.
// limited is false when any role grants hostel access more widely.
func hostelScope(auth *identity.AuthContext) (ids []string, limited bool) {
	if auth == nil || auth.ActiveMembership == nil {
		return nil, false
	}
	for _, role := range auth.ActiveMembership.Roles {
		// A warden who is also a parent is still a warden of their own
		// hostels only: a parent role reaches their children, no hostel.
		if identity.MembershipIsOwnScoped(identity.Membership{Roles: []identity.RoleAssignment{role}}) {
			continue
		}
		grants := false
		for _, p := range identity.PermissionsFor(role) {
			grants = grants || strings.HasPrefix(p, "hostel.")
		}
		if role.ScopeType == "hostel_building" {
			limited = true
			if validUUID(role.ScopeID) {
				ids = append(ids, role.ScopeID)
			}
		} else if grants {
			return nil, false
		}
	}
	return ids, limited
}

const (
	byBuildingID   = "building_id IN (%s)"
	byOwnID        = "id IN (%s)"
	byAllocation   = "allocation_id IN (SELECT id FROM hostel_allocations WHERE building_id IN (%s))"
	byResident     = "student_id IN (SELECT student_id FROM hostel_allocations WHERE status = 'active' AND building_id IN (%s))"
	byBlock        = "block_id IN (SELECT id FROM hostel_blocks WHERE building_id IN (%s))"
	byFloor        = "floor_id IN (SELECT f.id FROM hostel_floors f JOIN hostel_blocks k ON k.id = f.block_id WHERE k.building_id IN (%s))"
	byRoom         = "room_id IN (SELECT r.id FROM hostel_rooms r JOIN hostel_floors f ON f.id = r.floor_id JOIN hostel_blocks k ON k.id = f.block_id WHERE k.building_id IN (%s))"
	byMenu         = "menu_id IN (SELECT id FROM hostel_mess_menus WHERE building_id IN (%s))"
	noHostelsMatch = " AND false"
)

// scopeSQL is the extra WHERE condition for a limited caller, or "".
// The ids are inlined, which is safe only because hostelScope keeps
// nothing but valid UUIDs.
func scopeSQL(auth *identity.AuthContext, by string) string {
	ids, limited := hostelScope(auth)
	if !limited {
		return ""
	}
	if len(ids) == 0 {
		return noHostelsMatch
	}
	return " AND " + fmt.Sprintf(by, "'"+strings.Join(ids, "','")+"'")
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// inScope reports a record outside the caller's hostels as not found.
func inScope(ctx context.Context, q rowQuerier, auth *identity.AuthContext, tenant, table, by, id, noun string) error {
	extra := scopeSQL(auth, by)
	if extra == "" {
		return nil
	}
	if !validUUID(id) {
		return errValidation("id is not a valid UUID")
	}
	var ok bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+table+` WHERE tenant_id = $1 AND id = $2`+extra+`)`, tenant, id).Scan(&ok); err != nil {
		return fmt.Errorf("hostel: check scope: %w", err)
	}
	if !ok {
		return errNotFound(noun)
	}
	return nil
}

func residentInScope(ctx context.Context, q rowQuerier, auth *identity.AuthContext, tenant, studentID string) error {
	return inScope(ctx, q, auth, tenant, "students", strings.Replace(byResident, "student_id IN", "id IN", 1), studentID, "Student")
}

// pathScopes maps every {id} in the hostel routes to its hostel.
// requireAuth checks it, so a new handler on one of these ids is
// covered without its own code.
var pathScopes = []struct{ param, table, by, noun string }{
	{"buildingId", "hostel_buildings", byOwnID, "Building"},
	{"blockId", "hostel_blocks", byBuildingID, "Block"},
	{"floorId", "hostel_floors", byBlock, "Floor"},
	{"roomId", "hostel_rooms", byFloor, "Room"},
	{"bedId", "hostel_beds", byRoom, "Bed"},
	{"wardenId", "hostel_wardens", byBuildingID, "Warden"},
	{"rosterId", "hostel_duty_rosters", byBuildingID, "Duty roster"},
	{"applicationId", "hostel_applications", byBuildingID, "Application"},
	{"allocationId", "hostel_allocations", byBuildingID, "Allocation"},
	{"waitlistId", "hostel_waitlist_entries", byBuildingID, "Waitlist entry"},
	{"outPassId", "hostel_out_passes", byAllocation, "Out-pass"},
	{"visitorId", "hostel_visitors", byResident, "Visitor"},
	{"ticketId", "hostel_tickets", byBuildingID, "Ticket"},
	{"rollCallId", "hostel_roll_calls", byBuildingID, "Roll-call"},
	{"incidentId", "hostel_incidents", byBuildingID, "Incident"},
	{"assetId", "hostel_assets", byBuildingID, "Asset"},
	{"menuId", "hostel_mess_menus", byBuildingID, "Menu"},
}

func (s *Service) checkPathScope(r *http.Request, auth *identity.AuthContext) error {
	if _, limited := hostelScope(auth); !limited {
		return nil
	}
	for _, p := range pathScopes {
		if id := r.PathValue(p.param); id != "" {
			if err := inScope(r.Context(), s.db.Pool(), auth, auth.ActiveTenantID(), p.table, p.by, id, p.noun); err != nil {
				return err
			}
		}
	}
	return nil
}

// HostelSummary is one hostel at a glance.
type HostelSummary struct {
	BuildingID          string `json:"building_id"`
	Name                string `json:"name"`
	BuildingType        string `json:"building_type"`
	Status              string `json:"status"`
	TotalBeds           int    `json:"total_beds"`
	OccupiedBeds        int    `json:"occupied_beds"`
	OutNow              int    `json:"out_now"`
	PendingOutPasses    int    `json:"pending_out_passes"`
	PendingApplications int    `json:"pending_applications"`
	OpenTickets         int    `json:"open_tickets"`
}

type HostelSummaryResponse struct {
	Data []HostelSummary `json:"data"`
}

// Summary returns the figures of every hostel the caller may see.
func (s *Service) Summary(ctx context.Context, auth *identity.AuthContext) (HostelSummaryResponse, error) {
	out := HostelSummaryResponse{Data: []HostelSummary{}}
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return out, err
	}
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT b.id::text, b.name, b.building_type, b.status,
			  (SELECT count(*) FROM hostel_beds d JOIN hostel_rooms r ON r.id = d.room_id JOIN hostel_floors f ON f.id = r.floor_id
			     JOIN hostel_blocks k ON k.id = f.block_id WHERE k.building_id = b.id),
			  (SELECT count(*) FROM hostel_allocations a WHERE a.building_id = b.id AND a.status = 'active'),
			  (SELECT count(*) FROM hostel_allocations a WHERE a.building_id = b.id AND a.status = 'active' AND 'out' =
			     (SELECT m.direction FROM hostel_gate_movements m WHERE m.tenant_id = $1 AND m.student_id = a.student_id ORDER BY m.recorded_at DESC, m.id DESC LIMIT 1)),
			  (SELECT count(*) FROM hostel_out_passes o JOIN hostel_allocations a ON a.id = o.allocation_id WHERE a.building_id = b.id AND o.status = 'requested'),
			  (SELECT count(*) FROM hostel_applications p WHERE p.building_id = b.id AND p.status IN ('submitted', 'under_review')),
			  (SELECT count(*) FROM hostel_tickets t WHERE t.building_id = b.id AND t.status NOT IN ('resolved', 'closed'))
			FROM hostel_buildings b WHERE b.tenant_id = $1`+scopeSQL(auth, "b.id IN (%s)")+`
			ORDER BY b.status = 'inactive', b.name`, tenant)
		if err != nil {
			return fmt.Errorf("hostel: summary: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var h HostelSummary
			if err := rows.Scan(&h.BuildingID, &h.Name, &h.BuildingType, &h.Status, &h.TotalBeds, &h.OccupiedBeds,
				&h.OutNow, &h.PendingOutPasses, &h.PendingApplications, &h.OpenTickets); err != nil {
				return fmt.Errorf("hostel: scan summary: %w", err)
			}
			out.Data = append(out.Data, h)
		}
		return rows.Err()
	})
	return out, err
}

func (h *handler) summary(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.Summary(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// HostelResident is one student living in a hostel now: enough to
// pick them at the gate, and nothing else from their record.
type HostelResident struct {
	StudentID    string `json:"student_id"`
	Name         string `json:"name"`
	RoomNumber   string `json:"room_number"`
	BuildingID   string `json:"building_id"`
	BuildingName string `json:"building_name"`
}

type HostelResidentListResponse struct {
	Data []HostelResident `json:"data"`
}

// Residents lists who lives in the caller's hostels. A gate guard may
// read it without access to student records.
func (s *Service) Residents(ctx context.Context, auth *identity.AuthContext) (HostelResidentListResponse, error) {
	out := HostelResidentListResponse{Data: []HostelResident{}}
	tenant, err := requireTenant(auth)
	if err != nil {
		return out, err
	}
	if !canReadAllGate(auth) {
		return out, errForbidden(permGateRead)
	}
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT st.id::text, trim(st.first_name || ' ' || st.last_name), r.room_number, b.id::text, b.name
			FROM hostel_allocations a
			JOIN students st ON st.id = a.student_id AND st.tenant_id = a.tenant_id
			JOIN hostel_buildings b ON b.id = a.building_id
			JOIN hostel_beds d ON d.id = a.bed_id
			JOIN hostel_rooms r ON r.id = d.room_id
			WHERE a.tenant_id = $1 AND a.status = 'active'`+scopeSQL(auth, "a.building_id IN (%s)")+`
			ORDER BY 2, 1`, tenant)
		if err != nil {
			return fmt.Errorf("hostel: residents: %w", err)
		}
		out.Data, err = pgx.CollectRows(rows, pgx.RowToStructByPos[HostelResident])
		return err
	})
	return out, err
}

func (h *handler) residents(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	res, err := h.svc.Residents(r.Context(), auth)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// addRooms gives a new hostel one block with numbered rooms and beds
// (101, 102, 201 ...), so a hostel is ready to use in one step.
func addRooms(ctx context.Context, tx pgx.Tx, tenant, buildingID string, floors, rooms, beds int) error {
	kind := map[int]string{1: "single", 2: "double", 3: "triple"}[beds]
	if kind == "" {
		kind = "dormitory"
	}
	_, err := tx.Exec(ctx, `
		WITH k AS (INSERT INTO hostel_blocks (tenant_id, building_id, name) VALUES ($1, $2, 'Main block') RETURNING id),
		f AS (INSERT INTO hostel_floors (tenant_id, block_id, floor_number, name)
		      SELECT $1, k.id, n, 'Floor ' || n FROM k, generate_series(1, $3::int) n RETURNING id, floor_number),
		r AS (INSERT INTO hostel_rooms (tenant_id, floor_id, room_number, room_type, capacity)
		      SELECT $1, f.id, (f.floor_number * 100 + n)::text, $6, $5::int FROM f, generate_series(1, $4::int) n RETURNING id)
		INSERT INTO hostel_beds (tenant_id, room_id, bed_number) SELECT $1, r.id, 'B' || n FROM r, generate_series(1, $5::int) n`,
		tenant, buildingID, floors, rooms, beds, kind)
	if err != nil {
		return fmt.Errorf("hostel: add rooms: %w", err)
	}
	return nil
}
