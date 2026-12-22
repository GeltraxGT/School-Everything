// Service is the hostel domain's business logic. Handlers do HTTP
// plumbing only; every rule lives here and is tested through the
// service and through HTTP. Tenant resolution comes from the
// authenticated session, never from a request field (ADR-011):
// every method takes the identity AuthContext and derives the
// tenant from its active membership. Permissions resolve from the
// membership stored server-side.
//
// Persist-then-deliver (ADR-006): every domain row that has a
// defined event schema and its outbox record land in the same
// transaction, through TenantTxWithSetting, before any live
// delivery. The 13 hostel event schemas in api/events are the
// complete set: writes with no matching schema (structure CRUD,
// wardens, duty rosters, mess menus, meal attendance, visitor
// registration, ticket creation and triage, asset issue and
// return, stock checks, application withdrawal, out-pass
// rejection) persist the row in a transaction with no outbox
// row, because no event type exists for them. The coordinator
// owns that gap if a wider event set is wanted.
//
// Cross-tenant ids are 404, never 403, so tenant membership
// cannot be probed. Unauthenticated callers get 401; callers
// without the contract permission get 403.
package hostel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions enforced here, per the OpenAPI contract and
// PRODUCT_SCOPE section 4.3.
const (
	permStructureRead     = "hostel.structure.read"
	permStructureManage   = "hostel.structure.manage"
	permApplicationCreate = "hostel.application.create"
	permApplicationRead   = "hostel.application.read"
	permAllocationRead    = "hostel.allocation.read"
	permAllocationManage  = "hostel.allocation.manage"
	permLeaveApprove      = "hostel.leave.approve"
	permOutPassCreate     = "hostel.outpass.create"
	permOutPassRead       = "hostel.outpass.read"
	permVisitorRead       = "hostel.visitor.read"
	permVisitorManage     = "hostel.visitor.manage"
	permMessRead          = "hostel.mess.read"
	permMessManage        = "hostel.mess.manage"
	permTicketRead        = "hostel.ticket.read"
	permTicketManage      = "hostel.ticket.manage"
	permRollCallRead      = "hostel.rollcall.read"
	permAttendanceMark    = "attendance.mark"
	permIncidentReport    = "hostel.incident.report"
	permIncidentManage    = "hostel.incident.manage"
	permInventoryRead     = "hostel.inventory.read"
	permInventoryManage   = "hostel.inventory.manage"
)

// Event types, per api/events (ADR-014 dotted form).
const (
	eventApplicationSubmitted  = "hostel.application.submitted"
	eventApplicationDecided    = "hostel.application.decided"
	eventAllocationCreated     = "hostel.allocation.created"
	eventBedAllocated          = "hostel.bed.allocated"
	eventAllocationTransferred = "hostel.allocation.transferred"
	eventResidentCheckedIn     = "hostel.resident.checked_in"
	eventResidentCheckedOut    = "hostel.resident.checked_out"
	eventOutPassApproved       = "hostel.outpass.approved"
	eventOutPassReturned       = "hostel.outpass.returned"
	eventVisitorCheckedIn      = "hostel.visitor.checked_in"
	eventRollCallMarked        = "hostel.rollcall.marked"
	eventTicketResolved        = "hostel.ticket.resolved"
	eventIncidentReported      = "hostel.incident.reported"
)

// Status values, per migration 0012.
const (
	buildingActive      = "active"
	buildingInactive    = "inactive"
	buildingMaintenance = "maintenance"

	roomAvailable   = "available"
	roomOccupied    = "occupied"
	roomMaintenance = "maintenance"
	roomClosed      = "closed"

	bedAvailable    = "available"
	bedOccupied     = "occupied"
	bedReserved     = "reserved"
	bedMaintenance  = "maintenance"
	bedOutOfService = "out_of_service"

	applicationSubmitted   = "submitted"
	applicationUnderReview = "under_review"
	applicationApproved    = "approved"
	applicationRejected    = "rejected"
	applicationWithdrawn   = "withdrawn"
	applicationWaitlisted  = "waitlisted"

	allocationActive      = "active"
	allocationTransferred = "transferred"
	allocationCheckedOut  = "checked_out"
	allocationVacated     = "vacated"

	waitlistWaiting   = "waiting"
	waitlistOffered   = "offered"
	waitlistAllocated = "allocated"
	waitlistExpired   = "expired"
	waitlistCancelled = "cancelled"

	outPassRequested = "requested"
	outPassApproved  = "approved"
	outPassRejected  = "rejected"
	outPassReturned  = "returned"
	outPassOverdue   = "overdue"
	outPassCancelled = "cancelled"

	visitorRegistered = "registered"
	visitorApproved   = "approved"
	visitorCheckedIn  = "checked_in"
	visitorCheckedOut = "checked_out"
	visitorRejected   = "rejected"

	ticketOpen       = "open"
	ticketTriaged    = "triaged"
	ticketInProgress = "in_progress"
	ticketResolved   = "resolved"
	ticketClosed     = "closed"
	ticketEscalated  = "escalated"

	rollCallDraft     = "draft"
	rollCallSubmitted = "submitted"

	incidentReported    = "reported"
	incidentUnderReview = "under_review"
	incidentResolved    = "resolved"
	incidentClosed      = "closed"

	assetAvailable   = "available"
	assetIssued      = "issued"
	assetMaintenance = "maintenance"
	assetRetired     = "retired"
)

// Service owns hostel persistence and rules.
type Service struct {
	db     *database.DB
	outbox *database.PostgresOutbox
	auth   *identity.Service
	scope  StudentScope // optional: narrows parents/students to their own children (gate log)
}

// StudentScope is the students-domain read that narrows parent and
// student callers to their linked children (same port as attendance
// and finance). narrowed=false means the caller sees every student.
type StudentScope interface {
	VisibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error)
}

// WithStudentScope wires the students-domain scope.
func (s *Service) WithStudentScope(sc StudentScope) *Service {
	s.scope = sc
	return s
}

// NewService returns a Service bound to db. auth resolves sessions
// and verifies CSRF tokens for the handlers; db must already have
// migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), auth: auth}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

func errHostel(code string, status int, message string) error {
	return apperrors.New("hostel", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errHostel("hostel.not_found", 404, what+" was not found.")
}

func errConflict(code, message string) error {
	return errHostel(code, 409, message)
}

func errValidation(message string) error {
	return errHostel("hostel.validation_failed", 400, message)
}

// uuidString formats a 128-bit hex id as a UUID string, for event
// ids, which the event schemas type as uuid.
func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// validUUID reports whether s is a 36-character hyphenated UUID
// of hex digits. The database would reject a malformed value with
// a 500; validation turns it into a 400 at the boundary.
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

func nullableUUID(s *string) any {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return *s
}

func nullableString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

// requireTenant returns the session tenant. A request without an
// active tenant cannot touch tenant-owned data.
func requireTenant(auth *identity.AuthContext) (string, error) {
	if auth == nil {
		return "", apperrors.New("identity", "identity.unauthenticated", 401, "No valid session was presented.")
	}
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return "", apperrors.New("identity", "identity.forbidden", 403, "no active tenant for this session")
	}
	return tenant, nil
}

// requirePermission checks the permission against the active
// membership. A missing membership or a missing permission is a
// 403, never a silent pass.
func requirePermission(auth *identity.AuthContext, permission string) (string, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return "", err
	}
	if auth.ActiveMembership == nil || !identity.HasPermission(*auth.ActiveMembership, permission) {
		return "", errForbidden(permission)
	}
	return tenant, nil
}

// paginate builds PaginationMeta: page and page_size as requested
// (page_size already clamped to 1..100 by the handler), total_pages
// rounding up.
func paginate(page, pageSize, total int) identity.PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return identity.PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

// appendEvent writes one event inside the caller's transaction,
// in the same transaction as the business change (ADR-006).
func appendEvent(ctx context.Context, outbox *database.PostgresOutbox, tx pgx.Tx, eventType, tenant, correlationID string, data map[string]any) error {
	return outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

// isUniqueViolation reports whether err is a PostgreSQL unique
// violation (23505). Callers map it to 409; the service also
// checks first inside the transaction, so this is a backstop
// against races, not the primary guard.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// validDate reports whether s is a YYYY-MM-DD calendar date.
func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// ---- shared existence checks (tenant-scoped, 404 on miss) ----

type querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func existsRow(ctx context.Context, q querier, sql string, args ...any) (bool, error) {
	var found int
	if err := q.QueryRow(ctx, sql, args...).Scan(&found); err != nil {
		return false, err
	}
	return found > 0, nil
}

func studentExists(ctx context.Context, q querier, tenant, studentID string) (bool, error) {
	return existsRow(ctx, q,
		`SELECT count(*) FROM students WHERE tenant_id = $1 AND id = $2`, tenant, studentID)
}

func academicYearExists(ctx context.Context, q querier, tenant, yearID string) (bool, error) {
	return existsRow(ctx, q,
		`SELECT count(*) FROM academic_years WHERE tenant_id = $1 AND id = $2`, tenant, yearID)
}

func buildingExists(ctx context.Context, q querier, tenant, buildingID string) (bool, error) {
	return existsRow(ctx, q,
		`SELECT count(*) FROM hostel_buildings WHERE tenant_id = $1 AND id = $2`, tenant, buildingID)
}

func campusExists(ctx context.Context, q querier, tenant, campusID string) (bool, error) {
	return existsRow(ctx, q,
		`SELECT count(*) FROM campuses WHERE tenant_id = $1 AND id = $2`, tenant, campusID)
}

func userExists(ctx context.Context, q querier, userID string) (bool, error) {
	return existsRow(ctx, q,
		`SELECT count(*) FROM users WHERE id = $1`, userID)
}

// bedChain resolves a bed to its room and building inside the
// tenant, following bed -> room -> floor -> block -> building.
// It returns ("", "", false, nil) when the bed is not in the
// tenant, so the caller answers 404.
func bedChain(ctx context.Context, q querier, tenant, bedID string) (roomID, buildingID string, ok bool, err error) {
	err = q.QueryRow(ctx,
		`SELECT b.room_id::text, bl.building_id::text
		 FROM hostel_beds b
		 JOIN hostel_rooms r ON r.tenant_id = b.tenant_id AND r.id = b.room_id
		 JOIN hostel_floors f ON f.tenant_id = r.tenant_id AND f.id = r.floor_id
		 JOIN hostel_blocks bl ON bl.tenant_id = f.tenant_id AND bl.id = f.block_id
		 WHERE b.tenant_id = $1 AND b.id = $2`,
		tenant, bedID).Scan(&roomID, &buildingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", false, nil
		}
		return "", "", false, err
	}
	return roomID, buildingID, true, nil
}

// roomBuildingID resolves a room to its building inside the tenant.
func roomBuildingID(ctx context.Context, q querier, tenant, roomID string) (buildingID string, ok bool, err error) {
	err = q.QueryRow(ctx,
		`SELECT bl.building_id::text
		 FROM hostel_rooms r
		 JOIN hostel_floors f ON f.tenant_id = r.tenant_id AND f.id = r.floor_id
		 JOIN hostel_blocks bl ON bl.tenant_id = f.tenant_id AND bl.id = f.block_id
		 WHERE r.tenant_id = $1 AND r.id = $2`,
		tenant, roomID).Scan(&buildingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return buildingID, true, nil
}

// floorBuildingID resolves a floor to its building inside the tenant.
func floorBuildingID(ctx context.Context, q querier, tenant, floorID string) (buildingID string, ok bool, err error) {
	err = q.QueryRow(ctx,
		`SELECT bl.building_id::text
		 FROM hostel_floors f
		 JOIN hostel_blocks bl ON bl.tenant_id = f.tenant_id AND bl.id = f.block_id
		 WHERE f.tenant_id = $1 AND f.id = $2`,
		tenant, floorID).Scan(&buildingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return buildingID, true, nil
}

// parentApprovalRequired reads the tenant's hostel configuration
// section for the parent-approval flag. The flag lives in the
// tenant_configs sections object owned by the institution domain;
// this is a read-only, tenant-scoped read of shared configuration,
// never a write and never a cross-tenant read. Absent config, or
// an absent or false flag, means one warden approval decides.
func parentApprovalRequired(ctx context.Context, q querier, tenant string) (bool, error) {
	var raw []byte
	err := q.QueryRow(ctx,
		`SELECT sections FROM tenant_configs WHERE tenant_id = $1`, tenant).Scan(&raw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sections); err != nil {
		return false, err
	}
	hostelRaw, ok := sections["hostel"]
	if !ok || len(hostelRaw) == 0 {
		return false, nil
	}
	var hostelCfg struct {
		ParentApprovalRequired bool `json:"parent_approval_required"`
	}
	if err := json.Unmarshal(hostelRaw, &hostelCfg); err != nil {
		return false, err
	}
	return hostelCfg.ParentApprovalRequired, nil
}

// ---- buildings ----

const buildingColumns = `id::text, tenant_id::text, campus_id::text, name,
	building_type, address, status, created_at, updated_at`

func scanBuilding(row pgx.Row) (HostelBuilding, error) {
	var b HostelBuilding
	err := row.Scan(&b.ID, &b.TenantID, &b.CampusID, &b.Name,
		&b.BuildingType, &b.Address, &b.Status, &b.CreatedAt, &b.UpdatedAt)
	return b, err
}

// CreateBuilding creates a hostel building.
func (s *Service) CreateBuilding(ctx context.Context, auth *identity.AuthContext, req HostelBuildingCreateRequest) (*HostelBuilding, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errValidation("name is required")
	}
	switch req.BuildingType {
	case "boys", "girls", "mixed", "staff":
	default:
		return nil, errValidation("building_type is invalid")
	}
	withRooms := req.Floors != 0 || req.RoomsPerFloor != 0 || req.BedsPerRoom != 0
	if withRooms && (req.Floors < 1 || req.Floors > 20 || req.RoomsPerFloor < 1 || req.RoomsPerFloor > 99 || req.BedsPerRoom < 1 || req.BedsPerRoom > 20) {
		return nil, errValidation("floors must be 1-20, rooms_per_floor 1-99 and beds_per_room 1-20")
	}
	var campus any
	if strings.TrimSpace(req.CampusID) != "" {
		if !validUUID(req.CampusID) {
			return nil, errValidation("campus_id is not a valid UUID")
		}
		ok, err := campusExists(ctx, s.db.Pool(), tenant, req.CampusID)
		if err != nil {
			return nil, fmt.Errorf("hostel: check campus: %w", err)
		}
		if !ok {
			return nil, errNotFound("Campus")
		}
		campus = req.CampusID
	}
	var address any
	if strings.TrimSpace(req.Address) != "" {
		address = strings.TrimSpace(req.Address)
	}
	var created HostelBuilding
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanBuilding(tx.QueryRow(ctx,
			`INSERT INTO hostel_buildings (tenant_id, campus_id, name, building_type, address)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+buildingColumns,
			tenant, campus, name, req.BuildingType, address))
		if err != nil {
			return fmt.Errorf("hostel: create building: %w", err)
		}
		created = row
		if withRooms {
			return addRooms(ctx, tx, tenant, created.ID, req.Floors, req.RoomsPerFloor, req.BedsPerRoom)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListBuildings lists buildings of the session tenant, newest first.
func (s *Service) ListBuildings(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (HostelBuildingListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return HostelBuildingListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_buildings WHERE tenant_id = $1`+scopeSQL(auth, byOwnID), tenant).Scan(&total); err != nil {
		return HostelBuildingListResponse{}, fmt.Errorf("hostel: count buildings: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+buildingColumns+`
		 FROM hostel_buildings WHERE tenant_id = $1`+scopeSQL(auth, byOwnID)+`
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelBuildingListResponse{}, fmt.Errorf("hostel: list buildings: %w", err)
	}
	defer rows.Close()
	out := HostelBuildingListResponse{Data: []HostelBuilding{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		b, err := scanBuilding(rows)
		if err != nil {
			return HostelBuildingListResponse{}, fmt.Errorf("hostel: scan building: %w", err)
		}
		out.Data = append(out.Data, b)
	}
	return out, rows.Err()
}

// GetBuilding reads one building of the session tenant.
func (s *Service) GetBuilding(ctx context.Context, auth *identity.AuthContext, id string) (*HostelBuilding, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("building id is not a valid UUID")
	}
	b, err := scanBuilding(s.db.Pool().QueryRow(ctx,
		`SELECT `+buildingColumns+`
		 FROM hostel_buildings WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Building")
		}
		return nil, fmt.Errorf("hostel: find building: %w", err)
	}
	return &b, nil
}

// UpdateBuilding updates a building. Only allowlisted fields change.
func (s *Service) UpdateBuilding(ctx context.Context, auth *identity.AuthContext, id string, req HostelBuildingUpdateRequest) (*HostelBuilding, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("building id is not a valid UUID")
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return nil, errValidation("name must not be empty")
	}
	if req.BuildingType != nil {
		switch *req.BuildingType {
		case "boys", "girls", "mixed", "staff":
		default:
			return nil, errValidation("building_type is invalid")
		}
	}
	if req.Status != nil {
		switch *req.Status {
		case buildingActive, buildingInactive, buildingMaintenance:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelBuilding
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		b, err := scanBuilding(tx.QueryRow(ctx,
			`SELECT `+buildingColumns+`
			 FROM hostel_buildings WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Building")
			}
			return fmt.Errorf("hostel: find building: %w", err)
		}
		name := b.Name
		if req.Name != nil {
			name = strings.TrimSpace(*req.Name)
		}
		buildingType := b.BuildingType
		if req.BuildingType != nil {
			buildingType = *req.BuildingType
		}
		address := b.Address
		if req.Address != nil {
			if strings.TrimSpace(*req.Address) == "" {
				address = nil
			} else {
				a := strings.TrimSpace(*req.Address)
				address = &a
			}
		}
		status := b.Status
		if req.Status != nil {
			status = *req.Status
		}
		if status == buildingInactive && b.Status != buildingInactive {
			var living int
			if err := tx.QueryRow(ctx,
				`SELECT count(*) FROM hostel_allocations WHERE tenant_id = $1 AND building_id = $2 AND status = 'active'`,
				tenant, id).Scan(&living); err != nil {
				return fmt.Errorf("hostel: count residents: %w", err)
			}
			if living > 0 {
				return errConflict("hostel.building_occupied", fmt.Sprintf("%d students still live here. Move them out before closing this hostel.", living))
			}
		}
		row, err := scanBuilding(tx.QueryRow(ctx,
			`UPDATE hostel_buildings
			 SET name = $3, building_type = $4, address = $5, status = $6, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+buildingColumns,
			tenant, id, name, buildingType, address, status))
		if err != nil {
			return fmt.Errorf("hostel: update building: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- blocks ----

const blockColumns = `id::text, tenant_id::text, building_id::text, name,
	status, created_at, updated_at`

func scanBlock(row pgx.Row) (HostelBlock, error) {
	var b HostelBlock
	err := row.Scan(&b.ID, &b.TenantID, &b.BuildingID, &b.Name,
		&b.Status, &b.CreatedAt, &b.UpdatedAt)
	return b, err
}

// CreateBlock creates a block inside a building. The path building
// id wins over the body building_id when both are present; a body
// building_id naming a different building is a 400.
func (s *Service) CreateBlock(ctx context.Context, auth *identity.AuthContext, buildingID string, req HostelBlockCreateRequest) (*HostelBlock, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(buildingID) {
		return nil, errValidation("building id is not a valid UUID")
	}
	if req.BuildingID != "" && req.BuildingID != buildingID {
		return nil, errValidation("building_id does not match the path building")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	var created HostelBlock
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := buildingExists(ctx, tx, tenant, buildingID)
		if err != nil {
			return fmt.Errorf("hostel: check building: %w", err)
		}
		if !ok {
			return errNotFound("Building")
		}
		row, err := scanBlock(tx.QueryRow(ctx,
			`INSERT INTO hostel_blocks (tenant_id, building_id, name)
			 VALUES ($1, $2, $3)
			 RETURNING `+blockColumns,
			tenant, buildingID, strings.TrimSpace(req.Name)))
		if err != nil {
			return fmt.Errorf("hostel: create block: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListBlocks lists blocks of one building.
func (s *Service) ListBlocks(ctx context.Context, auth *identity.AuthContext, buildingID string, page, pageSize int) (HostelBlockListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return HostelBlockListResponse{}, err
	}
	if !validUUID(buildingID) {
		return HostelBlockListResponse{}, errValidation("building id is not a valid UUID")
	}
	ok, err := buildingExists(ctx, s.db.Pool(), tenant, buildingID)
	if err != nil {
		return HostelBlockListResponse{}, fmt.Errorf("hostel: check building: %w", err)
	}
	if !ok {
		return HostelBlockListResponse{}, errNotFound("Building")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_blocks WHERE tenant_id = $1 AND building_id = $2`,
		tenant, buildingID).Scan(&total); err != nil {
		return HostelBlockListResponse{}, fmt.Errorf("hostel: count blocks: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+blockColumns+`
		 FROM hostel_blocks WHERE tenant_id = $1 AND building_id = $2
		 ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4`,
		tenant, buildingID, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelBlockListResponse{}, fmt.Errorf("hostel: list blocks: %w", err)
	}
	defer rows.Close()
	out := HostelBlockListResponse{Data: []HostelBlock{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		b, err := scanBlock(rows)
		if err != nil {
			return HostelBlockListResponse{}, fmt.Errorf("hostel: scan block: %w", err)
		}
		out.Data = append(out.Data, b)
	}
	return out, rows.Err()
}

// GetBlock reads one block of the session tenant.
func (s *Service) GetBlock(ctx context.Context, auth *identity.AuthContext, id string) (*HostelBlock, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("block id is not a valid UUID")
	}
	b, err := scanBlock(s.db.Pool().QueryRow(ctx,
		`SELECT `+blockColumns+`
		 FROM hostel_blocks WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Block")
		}
		return nil, fmt.Errorf("hostel: find block: %w", err)
	}
	return &b, nil
}

// UpdateBlock updates a block. Only allowlisted fields change.
func (s *Service) UpdateBlock(ctx context.Context, auth *identity.AuthContext, id string, req HostelBlockUpdateRequest) (*HostelBlock, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("block id is not a valid UUID")
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return nil, errValidation("name must not be empty")
	}
	if req.Status != nil {
		switch *req.Status {
		case buildingActive, buildingInactive, buildingMaintenance:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelBlock
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		b, err := scanBlock(tx.QueryRow(ctx,
			`SELECT `+blockColumns+`
			 FROM hostel_blocks WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Block")
			}
			return fmt.Errorf("hostel: find block: %w", err)
		}
		name := b.Name
		if req.Name != nil {
			name = strings.TrimSpace(*req.Name)
		}
		status := b.Status
		if req.Status != nil {
			status = *req.Status
		}
		row, err := scanBlock(tx.QueryRow(ctx,
			`UPDATE hostel_blocks
			 SET name = $3, status = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+blockColumns,
			tenant, id, name, status))
		if err != nil {
			return fmt.Errorf("hostel: update block: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- floors ----

const floorColumns = `id::text, tenant_id::text, block_id::text, floor_number,
	name, status, created_at, updated_at`

func scanFloor(row pgx.Row) (HostelFloor, error) {
	var f HostelFloor
	err := row.Scan(&f.ID, &f.TenantID, &f.BlockID, &f.FloorNumber,
		&f.Name, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	return f, err
}

// CreateFloor creates a floor inside a block. The floor number is
// unique within the block (database unique index, mapped to 409).
func (s *Service) CreateFloor(ctx context.Context, auth *identity.AuthContext, blockID string, req HostelFloorCreateRequest) (*HostelFloor, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(blockID) {
		return nil, errValidation("block id is not a valid UUID")
	}
	if req.BlockID != "" && req.BlockID != blockID {
		return nil, errValidation("block_id does not match the path block")
	}
	if req.FloorNumber < 0 {
		return nil, errValidation("floor_number must not be negative")
	}
	var created HostelFloor
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := existsRow(ctx, tx,
			`SELECT count(*) FROM hostel_blocks WHERE tenant_id = $1 AND id = $2`, tenant, blockID)
		if err != nil {
			return fmt.Errorf("hostel: check block: %w", err)
		}
		if !ok {
			return errNotFound("Block")
		}
		row, err := scanFloor(tx.QueryRow(ctx,
			`INSERT INTO hostel_floors (tenant_id, block_id, floor_number)
			 VALUES ($1, $2, $3)
			 RETURNING `+floorColumns,
			tenant, blockID, req.FloorNumber))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("hostel.floor_exists", "A floor with this floor number already exists in the block.")
			}
			return fmt.Errorf("hostel: create floor: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListFloors lists floors of one block.
func (s *Service) ListFloors(ctx context.Context, auth *identity.AuthContext, blockID string, page, pageSize int) (HostelFloorListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return HostelFloorListResponse{}, err
	}
	if !validUUID(blockID) {
		return HostelFloorListResponse{}, errValidation("block id is not a valid UUID")
	}
	ok, err := existsRow(ctx, s.db.Pool(),
		`SELECT count(*) FROM hostel_blocks WHERE tenant_id = $1 AND id = $2`, tenant, blockID)
	if err != nil {
		return HostelFloorListResponse{}, fmt.Errorf("hostel: check block: %w", err)
	}
	if !ok {
		return HostelFloorListResponse{}, errNotFound("Block")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_floors WHERE tenant_id = $1 AND block_id = $2`,
		tenant, blockID).Scan(&total); err != nil {
		return HostelFloorListResponse{}, fmt.Errorf("hostel: count floors: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+floorColumns+`
		 FROM hostel_floors WHERE tenant_id = $1 AND block_id = $2
		 ORDER BY floor_number ASC, id DESC LIMIT $3 OFFSET $4`,
		tenant, blockID, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelFloorListResponse{}, fmt.Errorf("hostel: list floors: %w", err)
	}
	defer rows.Close()
	out := HostelFloorListResponse{Data: []HostelFloor{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		f, err := scanFloor(rows)
		if err != nil {
			return HostelFloorListResponse{}, fmt.Errorf("hostel: scan floor: %w", err)
		}
		out.Data = append(out.Data, f)
	}
	return out, rows.Err()
}

// GetFloor reads one floor of the session tenant.
func (s *Service) GetFloor(ctx context.Context, auth *identity.AuthContext, id string) (*HostelFloor, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("floor id is not a valid UUID")
	}
	f, err := scanFloor(s.db.Pool().QueryRow(ctx,
		`SELECT `+floorColumns+`
		 FROM hostel_floors WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Floor")
		}
		return nil, fmt.Errorf("hostel: find floor: %w", err)
	}
	return &f, nil
}

// UpdateFloor updates a floor. Only allowlisted fields change.
func (s *Service) UpdateFloor(ctx context.Context, auth *identity.AuthContext, id string, req HostelFloorUpdateRequest) (*HostelFloor, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("floor id is not a valid UUID")
	}
	if req.Status != nil {
		switch *req.Status {
		case buildingActive, buildingInactive, buildingMaintenance:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelFloor
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		f, err := scanFloor(tx.QueryRow(ctx,
			`SELECT `+floorColumns+`
			 FROM hostel_floors WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Floor")
			}
			return fmt.Errorf("hostel: find floor: %w", err)
		}
		name := f.Name
		if req.Name != nil {
			if strings.TrimSpace(*req.Name) == "" {
				name = nil
			} else {
				n := strings.TrimSpace(*req.Name)
				name = &n
			}
		}
		status := f.Status
		if req.Status != nil {
			status = *req.Status
		}
		row, err := scanFloor(tx.QueryRow(ctx,
			`UPDATE hostel_floors
			 SET name = $3, status = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+floorColumns,
			tenant, id, name, status))
		if err != nil {
			return fmt.Errorf("hostel: update floor: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- rooms ----

const roomColumns = `id::text, tenant_id::text, floor_id::text, room_number,
	room_type, capacity, status, created_at, updated_at`

func scanRoom(row pgx.Row) (HostelRoom, error) {
	var r HostelRoom
	err := row.Scan(&r.ID, &r.TenantID, &r.FloorID, &r.RoomNumber,
		&r.RoomType, &r.Capacity, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

func validRoomType(t string) bool {
	switch t {
	case "single", "double", "triple", "dormitory", "suite":
		return true
	}
	return false
}

// roomNumberTaken reports whether another room in the same
// building already uses roomNumber. The schema leaves room-number
// uniqueness within a building to the service: a room names only
// its floor, so the database cannot express building scope.
func roomNumberTaken(ctx context.Context, q querier, tenant, buildingID, roomNumber, excludeRoomID string) (bool, error) {
	var exclude any
	if excludeRoomID != "" {
		exclude = excludeRoomID
	}
	return existsRow(ctx, q,
		`SELECT count(*) FROM hostel_rooms r
		 JOIN hostel_floors f ON f.tenant_id = r.tenant_id AND f.id = r.floor_id
		 JOIN hostel_blocks bl ON bl.tenant_id = f.tenant_id AND bl.id = f.block_id
		 WHERE r.tenant_id = $1 AND bl.building_id = $2 AND r.room_number = $3
		   AND ($4::uuid IS NULL OR r.id <> $4::uuid)`,
		tenant, buildingID, roomNumber, exclude)
}

// CreateRoom creates a room on a floor. The room number must be
// unique within the building, and the room capacity must be
// positive.
func (s *Service) CreateRoom(ctx context.Context, auth *identity.AuthContext, floorID string, req HostelRoomCreateRequest) (*HostelRoom, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(floorID) {
		return nil, errValidation("floor id is not a valid UUID")
	}
	if req.FloorID != "" && req.FloorID != floorID {
		return nil, errValidation("floor_id does not match the path floor")
	}
	if strings.TrimSpace(req.RoomNumber) == "" {
		return nil, errValidation("room_number is required")
	}
	if !validRoomType(req.RoomType) {
		return nil, errValidation("room_type is invalid")
	}
	if req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	var created HostelRoom
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		buildingID, ok, err := floorBuildingID(ctx, tx, tenant, floorID)
		if err != nil {
			return fmt.Errorf("hostel: resolve floor building: %w", err)
		}
		if !ok {
			return errNotFound("Floor")
		}
		taken, err := roomNumberTaken(ctx, tx, tenant, buildingID, strings.TrimSpace(req.RoomNumber), "")
		if err != nil {
			return fmt.Errorf("hostel: check room number: %w", err)
		}
		if taken {
			return errConflict("hostel.room_number_exists", "A room with this room number already exists in the building.")
		}
		row, err := scanRoom(tx.QueryRow(ctx,
			`INSERT INTO hostel_rooms (tenant_id, floor_id, room_number, room_type, capacity)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+roomColumns,
			tenant, floorID, strings.TrimSpace(req.RoomNumber), req.RoomType, req.Capacity))
		if err != nil {
			return fmt.Errorf("hostel: create room: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListRooms lists rooms of one floor.
func (s *Service) ListRooms(ctx context.Context, auth *identity.AuthContext, floorID string, page, pageSize int) (HostelRoomListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return HostelRoomListResponse{}, err
	}
	if !validUUID(floorID) {
		return HostelRoomListResponse{}, errValidation("floor id is not a valid UUID")
	}
	ok, err := existsRow(ctx, s.db.Pool(),
		`SELECT count(*) FROM hostel_floors WHERE tenant_id = $1 AND id = $2`, tenant, floorID)
	if err != nil {
		return HostelRoomListResponse{}, fmt.Errorf("hostel: check floor: %w", err)
	}
	if !ok {
		return HostelRoomListResponse{}, errNotFound("Floor")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_rooms WHERE tenant_id = $1 AND floor_id = $2`,
		tenant, floorID).Scan(&total); err != nil {
		return HostelRoomListResponse{}, fmt.Errorf("hostel: count rooms: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+roomColumns+`
		 FROM hostel_rooms WHERE tenant_id = $1 AND floor_id = $2
		 ORDER BY room_number ASC, id DESC LIMIT $3 OFFSET $4`,
		tenant, floorID, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelRoomListResponse{}, fmt.Errorf("hostel: list rooms: %w", err)
	}
	defer rows.Close()
	out := HostelRoomListResponse{Data: []HostelRoom{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanRoom(rows)
		if err != nil {
			return HostelRoomListResponse{}, fmt.Errorf("hostel: scan room: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetRoom reads one room of the session tenant.
func (s *Service) GetRoom(ctx context.Context, auth *identity.AuthContext, id string) (*HostelRoom, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("room id is not a valid UUID")
	}
	r, err := scanRoom(s.db.Pool().QueryRow(ctx,
		`SELECT `+roomColumns+`
		 FROM hostel_rooms WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Room")
		}
		return nil, fmt.Errorf("hostel: find room: %w", err)
	}
	return &r, nil
}

// UpdateRoom updates a room. Only allowlisted fields change. A
// capacity shrink below the current bed count is a 409.
func (s *Service) UpdateRoom(ctx context.Context, auth *identity.AuthContext, id string, req HostelRoomUpdateRequest) (*HostelRoom, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("room id is not a valid UUID")
	}
	if req.RoomType != nil && !validRoomType(*req.RoomType) {
		return nil, errValidation("room_type is invalid")
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	if req.Status != nil {
		switch *req.Status {
		case roomAvailable, roomOccupied, roomMaintenance, roomClosed:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelRoom
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		r, err := scanRoom(tx.QueryRow(ctx,
			`SELECT `+roomColumns+`
			 FROM hostel_rooms WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Room")
			}
			return fmt.Errorf("hostel: find room: %w", err)
		}
		roomType := r.RoomType
		if req.RoomType != nil {
			roomType = *req.RoomType
		}
		capacity := r.Capacity
		if req.Capacity != nil {
			capacity = *req.Capacity
		}
		status := r.Status
		if req.Status != nil {
			status = *req.Status
		}
		if req.Capacity != nil && capacity < r.Capacity {
			var beds int
			if err := tx.QueryRow(ctx,
				`SELECT count(*) FROM hostel_beds WHERE tenant_id = $1 AND room_id = $2`,
				tenant, id).Scan(&beds); err != nil {
				return fmt.Errorf("hostel: count beds: %w", err)
			}
			if capacity < beds {
				return errConflict("hostel.capacity_below_beds", "Capacity cannot drop below the current bed count.")
			}
		}
		row, err := scanRoom(tx.QueryRow(ctx,
			`UPDATE hostel_rooms
			 SET room_type = $3, capacity = $4, status = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+roomColumns,
			tenant, id, roomType, capacity, status))
		if err != nil {
			return fmt.Errorf("hostel: update room: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- beds ----

const bedColumns = `id::text, tenant_id::text, room_id::text, bed_number,
	status, created_at, updated_at`

func scanBed(row pgx.Row) (HostelBed, error) {
	var b HostelBed
	err := row.Scan(&b.ID, &b.TenantID, &b.RoomID, &b.BedNumber,
		&b.Status, &b.CreatedAt, &b.UpdatedAt)
	return b, err
}

// CreateBed creates a bed in a room. The bed number is unique
// within the room, and the room capacity caps the bed count.
func (s *Service) CreateBed(ctx context.Context, auth *identity.AuthContext, roomID string, req HostelBedCreateRequest) (*HostelBed, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(roomID) {
		return nil, errValidation("room id is not a valid UUID")
	}
	if req.RoomID != "" && req.RoomID != roomID {
		return nil, errValidation("room_id does not match the path room")
	}
	if strings.TrimSpace(req.BedNumber) == "" {
		return nil, errValidation("bed_number is required")
	}
	var created HostelBed
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var capacity int
		err := tx.QueryRow(ctx,
			`SELECT capacity FROM hostel_rooms WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, roomID).Scan(&capacity)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Room")
			}
			return fmt.Errorf("hostel: find room: %w", err)
		}
		var beds int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM hostel_beds WHERE tenant_id = $1 AND room_id = $2`,
			tenant, roomID).Scan(&beds); err != nil {
			return fmt.Errorf("hostel: count beds: %w", err)
		}
		if beds >= capacity {
			return errConflict("hostel.room_full", "The room already holds its full capacity of beds.")
		}
		row, err := scanBed(tx.QueryRow(ctx,
			`INSERT INTO hostel_beds (tenant_id, room_id, bed_number)
			 VALUES ($1, $2, $3)
			 RETURNING `+bedColumns,
			tenant, roomID, strings.TrimSpace(req.BedNumber)))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("hostel.bed_exists", "A bed with this bed number already exists in the room.")
			}
			return fmt.Errorf("hostel: create bed: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListBeds lists beds of one room.
func (s *Service) ListBeds(ctx context.Context, auth *identity.AuthContext, roomID string, page, pageSize int) (HostelBedListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return HostelBedListResponse{}, err
	}
	if !validUUID(roomID) {
		return HostelBedListResponse{}, errValidation("room id is not a valid UUID")
	}
	ok, err := existsRow(ctx, s.db.Pool(),
		`SELECT count(*) FROM hostel_rooms WHERE tenant_id = $1 AND id = $2`, tenant, roomID)
	if err != nil {
		return HostelBedListResponse{}, fmt.Errorf("hostel: check room: %w", err)
	}
	if !ok {
		return HostelBedListResponse{}, errNotFound("Room")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM hostel_beds WHERE tenant_id = $1 AND room_id = $2`,
		tenant, roomID).Scan(&total); err != nil {
		return HostelBedListResponse{}, fmt.Errorf("hostel: count beds: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+bedColumns+`
		 FROM hostel_beds WHERE tenant_id = $1 AND room_id = $2
		 ORDER BY bed_number ASC, id DESC LIMIT $3 OFFSET $4`,
		tenant, roomID, pageSize, (page-1)*pageSize)
	if err != nil {
		return HostelBedListResponse{}, fmt.Errorf("hostel: list beds: %w", err)
	}
	defer rows.Close()
	out := HostelBedListResponse{Data: []HostelBed{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		b, err := scanBed(rows)
		if err != nil {
			return HostelBedListResponse{}, fmt.Errorf("hostel: scan bed: %w", err)
		}
		out.Data = append(out.Data, b)
	}
	return out, rows.Err()
}

// GetBed reads one bed of the session tenant.
func (s *Service) GetBed(ctx context.Context, auth *identity.AuthContext, id string) (*HostelBed, error) {
	tenant, err := requirePermission(auth, permStructureRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("bed id is not a valid UUID")
	}
	b, err := scanBed(s.db.Pool().QueryRow(ctx,
		`SELECT `+bedColumns+`
		 FROM hostel_beds WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Bed")
		}
		return nil, fmt.Errorf("hostel: find bed: %w", err)
	}
	return &b, nil
}

// UpdateBed updates a bed. Only allowlisted fields change.
func (s *Service) UpdateBed(ctx context.Context, auth *identity.AuthContext, id string, req HostelBedUpdateRequest) (*HostelBed, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("bed id is not a valid UUID")
	}
	if req.Status != nil {
		switch *req.Status {
		case bedAvailable, bedOccupied, bedReserved, bedMaintenance, bedOutOfService:
		default:
			return nil, errValidation("status is invalid")
		}
	}
	var updated HostelBed
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		b, err := scanBed(tx.QueryRow(ctx,
			`SELECT `+bedColumns+`
			 FROM hostel_beds WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Bed")
			}
			return fmt.Errorf("hostel: find bed: %w", err)
		}
		status := b.Status
		if req.Status != nil {
			status = *req.Status
		}
		row, err := scanBed(tx.QueryRow(ctx,
			`UPDATE hostel_beds
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+bedColumns,
			tenant, id, status))
		if err != nil {
			return fmt.Errorf("hostel: update bed: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}
