// Service is the facilities domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant resolution comes from the
// authenticated session, never from a request field (ADR-011):
// every method takes the identity AuthContext and derives the
// tenant from its active membership. Permissions resolve from the
// membership stored server-side.
//
// Persist-then-deliver (ADR-006): every booking creation and
// cancellation, and every maintenance request and resolution,
// writes its outbox record in the same transaction as the
// business change, through TenantTxWithSetting. Facility, room,
// asset, and stock-check writes have no event schema in
// api/events, so they write no outbox event.
//
// One active booking per facility window is enforced by the
// trigger in migration 0015: a requested or approved booking
// overlaps another requested or approved booking for the same
// facility when their time ranges overlap and they name the same
// room, or when either names no room. The trigger raises, and
// the service turns that into the contract's 409.
//
// The audit trail is append-only in intent: the service writes
// one facility_audit_entries row for every booking change
// (create, approve, cancel, update) and every inventory change
// (asset create and update, stock-check create), in the same
// transaction as the change. It never updates or deletes audit
// rows.
package facilities

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions enforced here, per the OpenAPI contract.
const (
	permFacilitiesRead    = "facilities.read"
	permBookingRead       = "facilities.booking.read"
	permBookingManage     = "facilities.booking.manage"
	permInventoryManage   = "facilities.inventory.manage"
	permMaintenanceRead   = "facilities.maintenance.read"
	permMaintenanceManage = "facilities.maintenance.manage"
	permAuditRead         = "audit.read"
)

// Service owns facilities persistence and rules.
type Service struct {
	db     *database.DB
	outbox *database.PostgresOutbox
	auth   *identity.Service
}

// NewService returns a Service bound to db. db must already have
// migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), auth: auth}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

func errFac(code string, status int, message string) error {
	return apperrors.New("facilities", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errFac("facilities.not_found", 404, what+" was not found.")
}

func errValidation(message string) error {
	return errFac("facilities.validation_failed", 400, message)
}

func errConflict(code, message string) error {
	return errFac(code, 409, message)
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

func nullableString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func nullableInt(n *int) any {
	if n == nil {
		return nil
	}
	return *n
}

// validDate reports whether s is a YYYY-MM-DD calendar date.
func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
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

// isBookingOverlap reports whether err is the overlap exception
// raised by the facility_booking_no_overlap trigger.
func isBookingOverlap(err error) bool {
	return err != nil && strings.Contains(err.Error(), "facility booking overlaps an existing booking")
}

// ---- shared query helpers ----

func existsInTenant(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, table, tenant, id string) (bool, error) {
	var found int
	err := q.QueryRow(ctx,
		`SELECT count(*) FROM `+table+` WHERE tenant_id = $1 AND id = $2`,
		tenant, id).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("facilities: check %s: %w", table, err)
	}
	return found > 0, nil
}

func countTotal(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, sql string, args ...any) (int, error) {
	var total int
	if err := q.QueryRow(ctx, sql, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func listOffset(page, pageSize int) (limit, offset int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return pageSize, (page - 1) * pageSize
}

// appendAudit writes one audit trail row inside the caller's
// transaction, in the same transaction as the change it records.
func appendAudit(ctx context.Context, tx pgx.Tx, tenant, actorID, action string, facilityID, bookingID *string, detail string) error {
	var fac, book, det any
	if facilityID != nil {
		fac = *facilityID
	}
	if bookingID != nil {
		book = *bookingID
	}
	if strings.TrimSpace(detail) != "" {
		det = strings.TrimSpace(detail)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO facility_audit_entries
			(tenant_id, actor_user_id, action, facility_id, booking_id, detail)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		tenant, actorID, action, fac, book, det); err != nil {
		return fmt.Errorf("facilities: append audit entry: %w", err)
	}
	return nil
}

// roomBelongsToFacility reports whether roomID names a room of
// facilityID in this tenant. A missing room is a 404; a room of
// another facility is a 400.
func roomBelongsToFacility(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, tenant, facilityID, roomID string) error {
	var foundFacility string
	err := q.QueryRow(ctx,
		`SELECT facility_id::text FROM facility_rooms WHERE tenant_id = $1 AND id = $2`,
		tenant, roomID).Scan(&foundFacility)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotFound("room")
		}
		return fmt.Errorf("facilities: read room: %w", err)
	}
	if foundFacility != facilityID {
		return errValidation("room_id does not belong to the facility")
	}
	return nil
}

const facilityColumns = `id::text, tenant_id::text, campus_id::text, name,
	facility_type, capacity, status, created_at, updated_at`

func scanFacility(row pgx.Row) (Facility, error) {
	var f Facility
	err := row.Scan(&f.ID, &f.TenantID, &f.CampusID, &f.Name, &f.FacilityType,
		&f.Capacity, &f.Status, &f.CreatedAt, &f.UpdatedAt)
	return f, err
}

const roomColumns = `id::text, tenant_id::text, facility_id::text, name,
	capacity, status, created_at, updated_at`

func scanRoom(row pgx.Row) (FacilityRoom, error) {
	var r FacilityRoom
	err := row.Scan(&r.ID, &r.TenantID, &r.FacilityID, &r.Name, &r.Capacity,
		&r.Status, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

const bookingColumns = `id::text, tenant_id::text, facility_id::text,
	room_id::text, booked_by_user_id::text, purpose, starts_at, ends_at,
	status, created_at, updated_at`

func scanBooking(row pgx.Row) (FacilityBooking, error) {
	var b FacilityBooking
	err := row.Scan(&b.ID, &b.TenantID, &b.FacilityID, &b.RoomID,
		&b.BookedByUserID, &b.Purpose, &b.StartsAt, &b.EndsAt, &b.Status,
		&b.CreatedAt, &b.UpdatedAt)
	return b, err
}

const assetColumns = `id::text, tenant_id::text, facility_id::text, name,
	category, quantity, condition, location, status, created_at, updated_at`

func scanAsset(row pgx.Row) (FacilityAsset, error) {
	var a FacilityAsset
	err := row.Scan(&a.ID, &a.TenantID, &a.FacilityID, &a.Name, &a.Category,
		&a.Quantity, &a.Condition, &a.Location, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

const maintenanceColumns = `id::text, tenant_id::text, facility_id::text,
	room_id::text, title, description, priority, status,
	reported_by_user_id::text, created_at, updated_at`

func scanMaintenance(row pgx.Row) (FacilityMaintenanceRequest, error) {
	var m FacilityMaintenanceRequest
	err := row.Scan(&m.ID, &m.TenantID, &m.FacilityID, &m.RoomID, &m.Title,
		&m.Description, &m.Priority, &m.Status, &m.ReportedByUserID,
		&m.CreatedAt, &m.UpdatedAt)
	return m, err
}

const stockCheckColumns = `id::text, tenant_id::text, facility_id::text,
	checked_by_user_id::text, check_date, discrepancy_count, notes,
	created_at, updated_at`

func scanStockCheck(row pgx.Row) (FacilityStockCheck, error) {
	var s FacilityStockCheck
	var checkDate time.Time
	err := row.Scan(&s.ID, &s.TenantID, &s.FacilityID, &s.CheckedByUserID,
		&checkDate, &s.DiscrepancyCount, &s.Notes, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return s, err
	}
	s.CheckDate = checkDate.Format("2006-01-02")
	return s, nil
}

const auditColumns = `id::text, tenant_id::text, actor_user_id::text,
	action, facility_id::text, booking_id::text, detail, created_at, updated_at`

func scanAudit(row pgx.Row) (FacilityAuditEntry, error) {
	var a FacilityAuditEntry
	err := row.Scan(&a.ID, &a.TenantID, &a.ActorUserID, &a.Action,
		&a.FacilityID, &a.BookingID, &a.Detail, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func validFacilityType(s string) bool {
	switch s {
	case "room", "lab", "auditorium", "sports_ground", "library_hall", "other":
		return true
	}
	return false
}

func validFacilityStatus(s string) bool {
	switch s {
	case "available", "maintenance", "closed":
		return true
	}
	return false
}

func validAssetCategory(s string) bool {
	switch s {
	case "equipment", "furniture", "lab_equipment", "sports", "other":
		return true
	}
	return false
}

func validAssetCondition(s string) bool {
	switch s {
	case "good", "fair", "poor", "damaged":
		return true
	}
	return false
}

func validAssetStatus(s string) bool {
	switch s {
	case "available", "issued", "maintenance", "retired":
		return true
	}
	return false
}

func validMaintenancePriority(s string) bool {
	switch s {
	case "low", "medium", "high", "urgent":
		return true
	}
	return false
}

func validMaintenanceStatus(s string) bool {
	switch s {
	case "open", "triaged", "in_progress", "resolved", "closed":
		return true
	}
	return false
}

// ---- facilities ----

// CreateFacility creates a facility on a campus of this tenant.
func (s *Service) CreateFacility(ctx context.Context, auth *identity.AuthContext, req FacilityCreateRequest, correlationID string) (*Facility, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.CampusID) {
		return nil, errNotFound("campus")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	if len(req.Name) > 128 {
		return nil, errValidation("name is at most 128 characters")
	}
	if !validFacilityType(req.FacilityType) {
		return nil, errValidation("facility_type is invalid")
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "campuses", tenant, req.CampusID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("campus")
	}
	var f Facility
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanFacility(tx.QueryRow(ctx,
			`INSERT INTO facilities (tenant_id, campus_id, name, facility_type, capacity)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+facilityColumns,
			tenant, req.CampusID, strings.TrimSpace(req.Name), req.FacilityType,
			nullableInt(req.Capacity)))
		if err != nil {
			return fmt.Errorf("facilities: create facility: %w", err)
		}
		f = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// ListFacilities lists facilities, newest first.
func (s *Service) ListFacilities(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FacilityListResponse, error) {
	tenant, err := requirePermission(auth, permFacilitiesRead)
	if err != nil {
		return FacilityListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM facilities WHERE tenant_id = $1`, tenant)
	if err != nil {
		return FacilityListResponse{}, fmt.Errorf("facilities: count facilities: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+facilityColumns+` FROM facilities WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return FacilityListResponse{}, fmt.Errorf("facilities: list facilities: %w", err)
	}
	defer rows.Close()
	facilities := []Facility{}
	for rows.Next() {
		f, err := scanFacility(rows)
		if err != nil {
			return FacilityListResponse{}, fmt.Errorf("facilities: scan facility: %w", err)
		}
		facilities = append(facilities, f)
	}
	if err := rows.Err(); err != nil {
		return FacilityListResponse{}, fmt.Errorf("facilities: list facilities: %w", err)
	}
	return FacilityListResponse{Data: facilities, Pagination: paginate(page, pageSize, total)}, nil
}

// GetFacility returns one facility, or 404 when it belongs to another tenant.
func (s *Service) GetFacility(ctx context.Context, auth *identity.AuthContext, id string) (*Facility, error) {
	tenant, err := requirePermission(auth, permFacilitiesRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("facility")
	}
	f, err := scanFacility(s.db.Pool().QueryRow(ctx,
		`SELECT `+facilityColumns+` FROM facilities WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("facility")
		}
		return nil, fmt.Errorf("facilities: get facility: %w", err)
	}
	return &f, nil
}

// UpdateFacility patches a facility.
func (s *Service) UpdateFacility(ctx context.Context, auth *identity.AuthContext, id string, req FacilityUpdateRequest) (*Facility, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("facility")
	}
	if req.FacilityType != nil && !validFacilityType(*req.FacilityType) {
		return nil, errValidation("facility_type is invalid")
	}
	if req.Status != nil && !validFacilityStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	var f Facility
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanFacility(tx.QueryRow(ctx,
			`UPDATE facilities SET
				name = COALESCE($3, name),
				facility_type = COALESCE($4, facility_type),
				capacity = COALESCE($5, capacity),
				status = COALESCE($6, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+facilityColumns,
			tenant, id, nullableString(req.Name), nullableString(req.FacilityType),
			nullableInt(req.Capacity), nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("facility")
			}
			return fmt.Errorf("facilities: update facility: %w", err)
		}
		f = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// ---- rooms ----

// CreateRoom creates a room inside a facility of this tenant.
func (s *Service) CreateRoom(ctx context.Context, auth *identity.AuthContext, req FacilityRoomCreateRequest, correlationID string) (*FacilityRoom, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.FacilityID) {
		return nil, errNotFound("facility")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	if len(req.Name) > 128 {
		return nil, errValidation("name is at most 128 characters")
	}
	if req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "facilities", tenant, req.FacilityID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("facility")
	}
	var room FacilityRoom
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanRoom(tx.QueryRow(ctx,
			`INSERT INTO facility_rooms (tenant_id, facility_id, name, capacity)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+roomColumns,
			tenant, req.FacilityID, strings.TrimSpace(req.Name), req.Capacity))
		if err != nil {
			return fmt.Errorf("facilities: create room: %w", err)
		}
		room = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// ListRooms lists rooms, newest first, optionally for one facility.
func (s *Service) ListRooms(ctx context.Context, auth *identity.AuthContext, facilityID string, page, pageSize int) (FacilityRoomListResponse, error) {
	tenant, err := requirePermission(auth, permFacilitiesRead)
	if err != nil {
		return FacilityRoomListResponse{}, err
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if facilityID != "" {
		if !validUUID(facilityID) {
			return FacilityRoomListResponse{}, errNotFound("facility")
		}
		args = append(args, facilityID)
		where += " AND facility_id = $2"
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM facility_rooms WHERE `+where, args...)
	if err != nil {
		return FacilityRoomListResponse{}, fmt.Errorf("facilities: count rooms: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+roomColumns+` FROM facility_rooms WHERE `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(append([]any{}, args...), limit, offset)...)
	if err != nil {
		return FacilityRoomListResponse{}, fmt.Errorf("facilities: list rooms: %w", err)
	}
	defer rows.Close()
	rooms := []FacilityRoom{}
	for rows.Next() {
		r, err := scanRoom(rows)
		if err != nil {
			return FacilityRoomListResponse{}, fmt.Errorf("facilities: scan room: %w", err)
		}
		rooms = append(rooms, r)
	}
	if err := rows.Err(); err != nil {
		return FacilityRoomListResponse{}, fmt.Errorf("facilities: list rooms: %w", err)
	}
	return FacilityRoomListResponse{Data: rooms, Pagination: paginate(page, pageSize, total)}, nil
}

// GetRoom returns one room, or 404 when it belongs to another tenant.
func (s *Service) GetRoom(ctx context.Context, auth *identity.AuthContext, id string) (*FacilityRoom, error) {
	tenant, err := requirePermission(auth, permFacilitiesRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("room")
	}
	r, err := scanRoom(s.db.Pool().QueryRow(ctx,
		`SELECT `+roomColumns+` FROM facility_rooms WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("room")
		}
		return nil, fmt.Errorf("facilities: get room: %w", err)
	}
	return &r, nil
}

// UpdateRoom patches a room.
func (s *Service) UpdateRoom(ctx context.Context, auth *identity.AuthContext, id string, req FacilityRoomUpdateRequest) (*FacilityRoom, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("room")
	}
	if req.Status != nil && !validFacilityStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	var room FacilityRoom
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanRoom(tx.QueryRow(ctx,
			`UPDATE facility_rooms SET
				name = COALESCE($3, name),
				capacity = COALESCE($4, capacity),
				status = COALESCE($5, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+roomColumns,
			tenant, id, nullableString(req.Name), nullableInt(req.Capacity), nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("room")
			}
			return fmt.Errorf("facilities: update room: %w", err)
		}
		room = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// ---- bookings ----

// CreateBooking books a facility, optionally one room, for the
// session user. An overlapping requested or approved booking is
// the contract's 409.
func (s *Service) CreateBooking(ctx context.Context, auth *identity.AuthContext, req FacilityBookingCreateRequest, correlationID string) (*FacilityBooking, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.FacilityID) {
		return nil, errNotFound("facility")
	}
	if req.RoomID != nil && !validUUID(*req.RoomID) {
		return nil, errNotFound("room")
	}
	if strings.TrimSpace(req.Purpose) == "" {
		return nil, errValidation("purpose is required")
	}
	if len(req.Purpose) > 256 {
		return nil, errValidation("purpose is at most 256 characters")
	}
	if req.StartsAt.IsZero() || req.EndsAt.IsZero() {
		return nil, errValidation("starts_at and ends_at are required")
	}
	if !req.EndsAt.After(req.StartsAt) {
		return nil, errValidation("ends_at must be after starts_at")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "facilities", tenant, req.FacilityID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("facility")
	}
	if req.RoomID != nil {
		if err := roomBelongsToFacility(ctx, s.db.Pool(), tenant, req.FacilityID, *req.RoomID); err != nil {
			return nil, err
		}
	}
	var booking FacilityBooking
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanBooking(tx.QueryRow(ctx,
			`INSERT INTO facility_bookings
				(tenant_id, facility_id, room_id, booked_by_user_id, purpose, starts_at, ends_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING `+bookingColumns,
			tenant, req.FacilityID, nullableString(req.RoomID), auth.User.ID,
			strings.TrimSpace(req.Purpose), req.StartsAt, req.EndsAt))
		if err != nil {
			if isBookingOverlap(err) {
				return errConflict("facilities.booking_conflict", "The requested time window conflicts with an existing booking.")
			}
			return fmt.Errorf("facilities: create booking: %w", err)
		}
		booking = row
		data := map[string]any{
			"booking_id": booking.ID, "facility_id": booking.FacilityID,
			"booked_by_user_id": booking.BookedByUserID,
			"starts_at":         booking.StartsAt.Format(time.RFC3339),
			"ends_at":           booking.EndsAt.Format(time.RFC3339),
		}
		if booking.RoomID != nil {
			data["room_id"] = *booking.RoomID
		}
		if err := appendEvent(ctx, s.outbox, tx, "facilities.booking.created", tenant, correlationID, data); err != nil {
			return err
		}
		return appendAudit(ctx, tx, tenant, auth.User.ID, "booking.created", &booking.FacilityID, &booking.ID, booking.Purpose)
	})
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

// ListBookings lists bookings, newest first.
func (s *Service) ListBookings(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FacilityBookingListResponse, error) {
	tenant, err := requirePermission(auth, permBookingRead)
	if err != nil {
		return FacilityBookingListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM facility_bookings WHERE tenant_id = $1`, tenant)
	if err != nil {
		return FacilityBookingListResponse{}, fmt.Errorf("facilities: count bookings: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+bookingColumns+` FROM facility_bookings WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return FacilityBookingListResponse{}, fmt.Errorf("facilities: list bookings: %w", err)
	}
	defer rows.Close()
	bookings := []FacilityBooking{}
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return FacilityBookingListResponse{}, fmt.Errorf("facilities: scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return FacilityBookingListResponse{}, fmt.Errorf("facilities: list bookings: %w", err)
	}
	return FacilityBookingListResponse{Data: bookings, Pagination: paginate(page, pageSize, total)}, nil
}

// GetBooking returns one booking, or 404 when it belongs to another tenant.
func (s *Service) GetBooking(ctx context.Context, auth *identity.AuthContext, id string) (*FacilityBooking, error) {
	tenant, err := requirePermission(auth, permBookingRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("booking")
	}
	b, err := scanBooking(s.db.Pool().QueryRow(ctx,
		`SELECT `+bookingColumns+` FROM facility_bookings WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("booking")
		}
		return nil, fmt.Errorf("facilities: get booking: %w", err)
	}
	return &b, nil
}

// UpdateBooking patches purpose or window of a requested or
// approved booking. The overlap trigger still guards the new
// window, and the change is audited.
func (s *Service) UpdateBooking(ctx context.Context, auth *identity.AuthContext, id string, req FacilityBookingUpdateRequest) (*FacilityBooking, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("booking")
	}
	if req.Purpose != nil && strings.TrimSpace(*req.Purpose) == "" {
		return nil, errValidation("purpose must not be empty")
	}
	var booking FacilityBooking
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var startsAt, endsAt time.Time
		var status string
		if err := tx.QueryRow(ctx,
			`SELECT starts_at, ends_at, status FROM facility_bookings WHERE tenant_id = $1 AND id = $2`,
			tenant, id).Scan(&startsAt, &endsAt, &status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("booking")
			}
			return fmt.Errorf("facilities: read booking: %w", err)
		}
		if status != "requested" && status != "approved" {
			return errConflict("facilities.booking_not_editable", "Only a requested or approved booking can be updated.")
		}
		if req.StartsAt != nil {
			startsAt = *req.StartsAt
		}
		if req.EndsAt != nil {
			endsAt = *req.EndsAt
		}
		if !endsAt.After(startsAt) {
			return errValidation("ends_at must be after starts_at")
		}
		row, err := scanBooking(tx.QueryRow(ctx,
			`UPDATE facility_bookings SET
				purpose = COALESCE($3, purpose),
				starts_at = $4, ends_at = $5,
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+bookingColumns,
			tenant, id, nullableString(req.Purpose), startsAt, endsAt))
		if err != nil {
			if isBookingOverlap(err) {
				return errConflict("facilities.booking_conflict", "The requested time window conflicts with an existing booking.")
			}
			return fmt.Errorf("facilities: update booking: %w", err)
		}
		booking = row
		return appendAudit(ctx, tx, tenant, auth.User.ID, "booking.updated", &booking.FacilityID, &booking.ID, booking.Purpose)
	})
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

// ApproveBooking approves a requested booking. The decision note
// is accepted per the contract but has no column to persist to.
func (s *Service) ApproveBooking(ctx context.Context, auth *identity.AuthContext, id string, req FacilityBookingApproveRequest) (*FacilityBooking, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	_ = req
	if !validUUID(id) {
		return nil, errNotFound("booking")
	}
	var booking FacilityBooking
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanBooking(tx.QueryRow(ctx,
			`UPDATE facility_bookings SET status = 'approved', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status = 'requested'
			 RETURNING `+bookingColumns,
			tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("facilities.booking_not_approvable", "Only a requested booking can be approved.")
			}
			return fmt.Errorf("facilities: approve booking: %w", err)
		}
		booking = row
		return appendAudit(ctx, tx, tenant, auth.User.ID, "booking.approved", &booking.FacilityID, &booking.ID, booking.Purpose)
	})
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

// CancelBooking cancels a requested or approved booking and
// emits facilities.booking.cancelled.
func (s *Service) CancelBooking(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*FacilityBooking, error) {
	tenant, err := requirePermission(auth, permBookingManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("booking")
	}
	var booking FacilityBooking
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanBooking(tx.QueryRow(ctx,
			`UPDATE facility_bookings SET status = 'cancelled', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status IN ('requested', 'approved')
			 RETURNING `+bookingColumns,
			tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("facilities.booking_not_cancellable", "Only a requested or approved booking can be cancelled.")
			}
			return fmt.Errorf("facilities: cancel booking: %w", err)
		}
		booking = row
		if err := appendEvent(ctx, s.outbox, tx, "facilities.booking.cancelled", tenant, correlationID, map[string]any{
			"booking_id": booking.ID, "facility_id": booking.FacilityID,
			"booked_by_user_id": booking.BookedByUserID,
		}); err != nil {
			return err
		}
		return appendAudit(ctx, tx, tenant, auth.User.ID, "booking.cancelled", &booking.FacilityID, &booking.ID, booking.Purpose)
	})
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

// ---- inventory ----

// CreateAsset creates an inventory asset in a facility of this tenant.
func (s *Service) CreateAsset(ctx context.Context, auth *identity.AuthContext, req FacilityAssetCreateRequest, correlationID string) (*FacilityAsset, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.FacilityID) {
		return nil, errNotFound("facility")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	if len(req.Name) > 128 {
		return nil, errValidation("name is at most 128 characters")
	}
	if !validAssetCategory(req.Category) {
		return nil, errValidation("category is invalid")
	}
	if req.Quantity < 0 {
		return nil, errValidation("quantity must not be negative")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "facilities", tenant, req.FacilityID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("facility")
	}
	var asset FacilityAsset
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanAsset(tx.QueryRow(ctx,
			`INSERT INTO facility_assets (tenant_id, facility_id, name, category, quantity)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+assetColumns,
			tenant, req.FacilityID, strings.TrimSpace(req.Name), req.Category, req.Quantity))
		if err != nil {
			return fmt.Errorf("facilities: create asset: %w", err)
		}
		asset = row
		return appendAudit(ctx, tx, tenant, auth.User.ID, "asset.created", &asset.FacilityID, nil, asset.Name)
	})
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

// ListAssets lists inventory assets, newest first.
func (s *Service) ListAssets(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FacilityAssetListResponse, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return FacilityAssetListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM facility_assets WHERE tenant_id = $1`, tenant)
	if err != nil {
		return FacilityAssetListResponse{}, fmt.Errorf("facilities: count assets: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+assetColumns+` FROM facility_assets WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return FacilityAssetListResponse{}, fmt.Errorf("facilities: list assets: %w", err)
	}
	defer rows.Close()
	assets := []FacilityAsset{}
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return FacilityAssetListResponse{}, fmt.Errorf("facilities: scan asset: %w", err)
		}
		assets = append(assets, a)
	}
	if err := rows.Err(); err != nil {
		return FacilityAssetListResponse{}, fmt.Errorf("facilities: list assets: %w", err)
	}
	return FacilityAssetListResponse{Data: assets, Pagination: paginate(page, pageSize, total)}, nil
}

// GetAsset returns one asset, or 404 when it belongs to another tenant.
func (s *Service) GetAsset(ctx context.Context, auth *identity.AuthContext, id string) (*FacilityAsset, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("asset")
	}
	a, err := scanAsset(s.db.Pool().QueryRow(ctx,
		`SELECT `+assetColumns+` FROM facility_assets WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("asset")
		}
		return nil, fmt.Errorf("facilities: get asset: %w", err)
	}
	return &a, nil
}

// UpdateAsset patches an asset. A status change to issued is the
// issue, and back to available is the return; the change is audited.
func (s *Service) UpdateAsset(ctx context.Context, auth *identity.AuthContext, id string, req FacilityAssetUpdateRequest) (*FacilityAsset, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("asset")
	}
	if req.Condition != nil && !validAssetCondition(*req.Condition) {
		return nil, errValidation("condition is invalid")
	}
	if req.Status != nil && !validAssetStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	if req.Quantity != nil && *req.Quantity < 0 {
		return nil, errValidation("quantity must not be negative")
	}
	if req.Location != nil && len(*req.Location) > 128 {
		return nil, errValidation("location is at most 128 characters")
	}
	var asset FacilityAsset
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanAsset(tx.QueryRow(ctx,
			`UPDATE facility_assets SET
				condition = COALESCE($3, condition),
				location = COALESCE($4, location),
				quantity = COALESCE($5, quantity),
				status = COALESCE($6, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+assetColumns,
			tenant, id, nullableString(req.Condition), nullableString(req.Location),
			nullableInt(req.Quantity), nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("asset")
			}
			return fmt.Errorf("facilities: update asset: %w", err)
		}
		asset = row
		action := "asset.updated"
		if req.Status != nil && *req.Status == "issued" {
			action = "asset.issued"
		} else if req.Status != nil && *req.Status == "available" {
			action = "asset.returned"
		}
		return appendAudit(ctx, tx, tenant, auth.User.ID, action, &asset.FacilityID, nil, asset.Name)
	})
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

// ---- stock checks ----

// CreateStockCheck records a stock check for a facility, by the
// session user, and audits it. The discrepancy count starts at
// zero: the contract create request carries none.
func (s *Service) CreateStockCheck(ctx context.Context, auth *identity.AuthContext, req FacilityStockCheckCreateRequest, correlationID string) (*FacilityStockCheck, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.FacilityID) {
		return nil, errNotFound("facility")
	}
	if !validDate(req.CheckDate) {
		return nil, errValidation("check_date must be a YYYY-MM-DD date")
	}
	if req.Notes != nil && len(*req.Notes) > 1024 {
		return nil, errValidation("notes is at most 1024 characters")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "facilities", tenant, req.FacilityID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("facility")
	}
	var check FacilityStockCheck
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanStockCheck(tx.QueryRow(ctx,
			`INSERT INTO facility_stock_checks
				(tenant_id, facility_id, checked_by_user_id, check_date, discrepancy_count, notes)
			 VALUES ($1, $2, $3, $4, 0, $5)
			 RETURNING `+stockCheckColumns,
			tenant, req.FacilityID, auth.User.ID, req.CheckDate, nullableString(req.Notes)))
		if err != nil {
			return fmt.Errorf("facilities: create stock check: %w", err)
		}
		check = row
		return appendAudit(ctx, tx, tenant, auth.User.ID, "stock_check.created", &check.FacilityID, nil, "")
	})
	if err != nil {
		return nil, err
	}
	return &check, nil
}

// ListStockChecks lists stock checks, newest first.
func (s *Service) ListStockChecks(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FacilityStockCheckListResponse, error) {
	tenant, err := requirePermission(auth, permInventoryManage)
	if err != nil {
		return FacilityStockCheckListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM facility_stock_checks WHERE tenant_id = $1`, tenant)
	if err != nil {
		return FacilityStockCheckListResponse{}, fmt.Errorf("facilities: count stock checks: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+stockCheckColumns+` FROM facility_stock_checks WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return FacilityStockCheckListResponse{}, fmt.Errorf("facilities: list stock checks: %w", err)
	}
	defer rows.Close()
	checks := []FacilityStockCheck{}
	for rows.Next() {
		c, err := scanStockCheck(rows)
		if err != nil {
			return FacilityStockCheckListResponse{}, fmt.Errorf("facilities: scan stock check: %w", err)
		}
		checks = append(checks, c)
	}
	if err := rows.Err(); err != nil {
		return FacilityStockCheckListResponse{}, fmt.Errorf("facilities: list stock checks: %w", err)
	}
	return FacilityStockCheckListResponse{Data: checks, Pagination: paginate(page, pageSize, total)}, nil
}

// ---- maintenance ----

// CreateMaintenanceRequest opens a maintenance request, reported
// by the session user, and emits facilities.maintenance.requested.
func (s *Service) CreateMaintenanceRequest(ctx context.Context, auth *identity.AuthContext, req FacilityMaintenanceRequestCreateRequest, correlationID string) (*FacilityMaintenanceRequest, error) {
	tenant, err := requirePermission(auth, permMaintenanceManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.FacilityID) {
		return nil, errNotFound("facility")
	}
	if req.RoomID != nil && !validUUID(*req.RoomID) {
		return nil, errNotFound("room")
	}
	if strings.TrimSpace(req.Title) == "" {
		return nil, errValidation("title is required")
	}
	if len(req.Title) > 128 {
		return nil, errValidation("title is at most 128 characters")
	}
	if strings.TrimSpace(req.Description) == "" {
		return nil, errValidation("description is required")
	}
	if len(req.Description) > 2048 {
		return nil, errValidation("description is at most 2048 characters")
	}
	if !validMaintenancePriority(req.Priority) {
		return nil, errValidation("priority is invalid")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "facilities", tenant, req.FacilityID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("facility")
	}
	if req.RoomID != nil {
		if err := roomBelongsToFacility(ctx, s.db.Pool(), tenant, req.FacilityID, *req.RoomID); err != nil {
			return nil, err
		}
	}
	var m FacilityMaintenanceRequest
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanMaintenance(tx.QueryRow(ctx,
			`INSERT INTO facility_maintenance_requests
				(tenant_id, facility_id, room_id, title, description, priority, reported_by_user_id)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING `+maintenanceColumns,
			tenant, req.FacilityID, nullableString(req.RoomID),
			strings.TrimSpace(req.Title), strings.TrimSpace(req.Description),
			req.Priority, auth.User.ID))
		if err != nil {
			return fmt.Errorf("facilities: create maintenance request: %w", err)
		}
		m = row
		return appendEvent(ctx, s.outbox, tx, "facilities.maintenance.requested", tenant, correlationID, map[string]any{
			"maintenance_id": m.ID, "facility_id": m.FacilityID,
			"priority": m.Priority, "reported_by_user_id": m.ReportedByUserID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ListMaintenanceRequests lists maintenance requests, newest first.
func (s *Service) ListMaintenanceRequests(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FacilityMaintenanceRequestListResponse, error) {
	tenant, err := requirePermission(auth, permMaintenanceRead)
	if err != nil {
		return FacilityMaintenanceRequestListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM facility_maintenance_requests WHERE tenant_id = $1`, tenant)
	if err != nil {
		return FacilityMaintenanceRequestListResponse{}, fmt.Errorf("facilities: count maintenance requests: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+maintenanceColumns+` FROM facility_maintenance_requests WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return FacilityMaintenanceRequestListResponse{}, fmt.Errorf("facilities: list maintenance requests: %w", err)
	}
	defer rows.Close()
	requests := []FacilityMaintenanceRequest{}
	for rows.Next() {
		m, err := scanMaintenance(rows)
		if err != nil {
			return FacilityMaintenanceRequestListResponse{}, fmt.Errorf("facilities: scan maintenance request: %w", err)
		}
		requests = append(requests, m)
	}
	if err := rows.Err(); err != nil {
		return FacilityMaintenanceRequestListResponse{}, fmt.Errorf("facilities: list maintenance requests: %w", err)
	}
	return FacilityMaintenanceRequestListResponse{Data: requests, Pagination: paginate(page, pageSize, total)}, nil
}

// GetMaintenanceRequest returns one maintenance request, or 404 cross-tenant.
func (s *Service) GetMaintenanceRequest(ctx context.Context, auth *identity.AuthContext, id string) (*FacilityMaintenanceRequest, error) {
	tenant, err := requirePermission(auth, permMaintenanceRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("maintenance request")
	}
	m, err := scanMaintenance(s.db.Pool().QueryRow(ctx,
		`SELECT `+maintenanceColumns+` FROM facility_maintenance_requests WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("maintenance request")
		}
		return nil, fmt.Errorf("facilities: get maintenance request: %w", err)
	}
	return &m, nil
}

// UpdateMaintenanceRequest patches priority or status (triage).
// A transition to resolved emits facilities.maintenance.resolved.
func (s *Service) UpdateMaintenanceRequest(ctx context.Context, auth *identity.AuthContext, id string, req FacilityMaintenanceRequestUpdateRequest, correlationID string) (*FacilityMaintenanceRequest, error) {
	tenant, err := requirePermission(auth, permMaintenanceManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("maintenance request")
	}
	if req.Priority != nil && !validMaintenancePriority(*req.Priority) {
		return nil, errValidation("priority is invalid")
	}
	if req.Status != nil && !validMaintenanceStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	var m FacilityMaintenanceRequest
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var prevStatus string
		if err := tx.QueryRow(ctx,
			`SELECT status FROM facility_maintenance_requests WHERE tenant_id = $1 AND id = $2`,
			tenant, id).Scan(&prevStatus); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("maintenance request")
			}
			return fmt.Errorf("facilities: read maintenance request: %w", err)
		}
		row, err := scanMaintenance(tx.QueryRow(ctx,
			`UPDATE facility_maintenance_requests SET
				priority = COALESCE($3, priority),
				status = COALESCE($4, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+maintenanceColumns,
			tenant, id, nullableString(req.Priority), nullableString(req.Status)))
		if err != nil {
			return fmt.Errorf("facilities: update maintenance request: %w", err)
		}
		m = row
		if req.Status != nil && *req.Status == "resolved" && prevStatus != "resolved" {
			return appendEvent(ctx, s.outbox, tx, "facilities.maintenance.resolved", tenant, correlationID, map[string]any{
				"maintenance_id": m.ID, "facility_id": m.FacilityID,
				"resolved_by_user_id": auth.User.ID,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ResolveMaintenanceRequest resolves an open, triaged, or
// in-progress request and emits facilities.maintenance.resolved.
func (s *Service) ResolveMaintenanceRequest(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*FacilityMaintenanceRequest, error) {
	tenant, err := requirePermission(auth, permMaintenanceManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("maintenance request")
	}
	var m FacilityMaintenanceRequest
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanMaintenance(tx.QueryRow(ctx,
			`UPDATE facility_maintenance_requests SET status = 'resolved', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status IN ('open', 'triaged', 'in_progress')
			 RETURNING `+maintenanceColumns,
			tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("facilities.maintenance_not_resolvable", "Only an open, triaged, or in-progress request can be resolved.")
			}
			return fmt.Errorf("facilities: resolve maintenance request: %w", err)
		}
		m = row
		return appendEvent(ctx, s.outbox, tx, "facilities.maintenance.resolved", tenant, correlationID, map[string]any{
			"maintenance_id": m.ID, "facility_id": m.FacilityID,
			"resolved_by_user_id": auth.User.ID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ---- audit trail ----

// ListAuditEntries lists audit trail rows, newest first,
// optionally filtered by facility or booking.
func (s *Service) ListAuditEntries(ctx context.Context, auth *identity.AuthContext, facilityID, bookingID string, page, pageSize int) (FacilityAuditEntryListResponse, error) {
	tenant, err := requirePermission(auth, permAuditRead)
	if err != nil {
		return FacilityAuditEntryListResponse{}, err
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if facilityID != "" {
		if !validUUID(facilityID) {
			return FacilityAuditEntryListResponse{}, errValidation("facility_id must be a valid UUID")
		}
		args = append(args, facilityID)
		where += fmt.Sprintf(" AND facility_id = $%d", len(args))
	}
	if bookingID != "" {
		if !validUUID(bookingID) {
			return FacilityAuditEntryListResponse{}, errValidation("booking_id must be a valid UUID")
		}
		args = append(args, bookingID)
		where += fmt.Sprintf(" AND booking_id = $%d", len(args))
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM facility_audit_entries WHERE `+where, args...)
	if err != nil {
		return FacilityAuditEntryListResponse{}, fmt.Errorf("facilities: count audit entries: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+auditColumns+` FROM facility_audit_entries WHERE `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(append([]any{}, args...), limit, offset)...)
	if err != nil {
		return FacilityAuditEntryListResponse{}, fmt.Errorf("facilities: list audit entries: %w", err)
	}
	defer rows.Close()
	entries := []FacilityAuditEntry{}
	for rows.Next() {
		a, err := scanAudit(rows)
		if err != nil {
			return FacilityAuditEntryListResponse{}, fmt.Errorf("facilities: scan audit entry: %w", err)
		}
		entries = append(entries, a)
	}
	if err := rows.Err(); err != nil {
		return FacilityAuditEntryListResponse{}, fmt.Errorf("facilities: list audit entries: %w", err)
	}
	return FacilityAuditEntryListResponse{Data: entries, Pagination: paginate(page, pageSize, total)}, nil
}
