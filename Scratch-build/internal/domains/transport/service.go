// Service is the transport domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant resolution comes from the
// authenticated session, never from a request field (ADR-011):
// every method takes the identity AuthContext and derives the
// tenant from its active membership. Permissions resolve from the
// membership stored server-side.
//
// Persist-then-deliver (ADR-006): every route change, student
// mapping, vehicle assignment, trip status change, and expiring
// document writes its outbox record in the same transaction as
// the business change, through TenantTxWithSetting. Vehicle,
// driver, and attendant CRUD have no event schema in api/events,
// so they write no event.
//
// A trip is a pickup or drop leg of an assignment (migration
// 0014): there is no trips table, and the latest leg state lives
// on the assignment row as pickup_status and drop_status.
// Maintenance reminders are derived from vehicle document expiry
// dates; no table holds them.
//
// The stop-on-route rule is a service rule, not a database
// constraint: an assignment's stop must belong to its route.
// One active assignment per student per academic year is also a
// service rule (the contract's 409), checked before insert.
package transport

import (
	"context"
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

// Permissions enforced here, per the OpenAPI contract.
const (
	permRouteRead        = "transport.route.read"
	permRouteManage      = "transport.route.manage"
	permVehicleRead      = "transport.vehicle.read"
	permVehicleManage    = "transport.vehicle.manage"
	permDriverManage     = "transport.driver.manage"
	permAssignmentRead   = "transport.assignment.read"
	permAssignmentManage = "transport.assignment.manage"
	permTripManage       = "transport.trip.manage"
)

// DocumentExpiringDays is the default window for maintenance
// reminders and for the document.expiring event.
const DocumentExpiringDays = 30

// Service owns transport persistence and rules.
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

func errTrans(code string, status int, message string) error {
	return apperrors.New("transport", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errTrans("transport.not_found", 404, what+" was not found.")
}

func errValidation(message string) error {
	return errTrans("transport.validation_failed", 400, message)
}

func errConflict(code, message string) error {
	return errTrans(code, 409, message)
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

func nullableFloat(f *float64) any {
	if f == nil {
		return nil
	}
	return *f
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

// isUniqueViolation reports whether err is a PostgreSQL unique
// violation (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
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
		return false, fmt.Errorf("transport: check %s: %w", table, err)
	}
	return found > 0, nil
}

func userExists(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID string) (bool, error) {
	var found int
	err := q.QueryRow(ctx,
		`SELECT count(*) FROM users WHERE id = $1`, userID).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("transport: check user: %w", err)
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

const routeColumns = `id::text, tenant_id::text, name, code, start_point,
	end_point, estimated_duration_minutes, status, created_at, updated_at`

func scanRoute(row pgx.Row) (Route, error) {
	var r Route
	err := row.Scan(&r.ID, &r.TenantID, &r.Name, &r.Code, &r.StartPoint,
		&r.EndPoint, &r.EstimatedDurationMinutes, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

const stopColumns = `id::text, tenant_id::text, route_id::text, name,
	sequence, latitude, longitude, pickup_time, created_at, updated_at`

func scanStop(row pgx.Row) (Stop, error) {
	var s Stop
	err := row.Scan(&s.ID, &s.TenantID, &s.RouteID, &s.Name, &s.Sequence,
		&s.Latitude, &s.Longitude, &s.PickupTime, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

const vehicleColumns = `id::text, tenant_id::text, registration_number,
	vehicle_type, fuel_type, capacity, status, created_at, updated_at`

func scanVehicle(row pgx.Row) (Vehicle, error) {
	var v Vehicle
	err := row.Scan(&v.ID, &v.TenantID, &v.RegistrationNumber, &v.VehicleType,
		&v.FuelType, &v.Capacity, &v.Status, &v.CreatedAt, &v.UpdatedAt)
	return v, err
}

const documentColumns = `id::text, tenant_id::text, vehicle_id::text,
	document_type, document_number, issued_at, expires_at, status,
	created_at, updated_at`

// scanDocumentDates scans a document row where issued_at and
// expires_at come back as dates. pgx scans a date into
// time.Time; the DTO carries YYYY-MM-DD strings.
func scanDocumentDates(row pgx.Row) (VehicleDocument, error) {
	var d VehicleDocument
	var issuedAt *time.Time
	var expiresAt time.Time
	err := row.Scan(&d.ID, &d.TenantID, &d.VehicleID, &d.DocumentType,
		&d.DocumentNumber, &issuedAt, &expiresAt, &d.Status, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return d, err
	}
	if issuedAt != nil {
		s := issuedAt.Format("2006-01-02")
		d.IssuedAt = &s
	}
	d.ExpiresAt = expiresAt.Format("2006-01-02")
	return d, nil
}

const driverColumns = `id::text, tenant_id::text, user_id::text,
	licence_number, licence_expires_at, phone, status, created_at, updated_at`

func scanDriver(row pgx.Row) (Driver, error) {
	var d Driver
	var expiresAt time.Time
	err := row.Scan(&d.ID, &d.TenantID, &d.UserID, &d.LicenceNumber,
		&expiresAt, &d.Phone, &d.Status, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return d, err
	}
	d.LicenceExpiresAt = expiresAt.Format("2006-01-02")
	return d, nil
}

const attendantColumns = `id::text, tenant_id::text, user_id::text,
	phone, status, created_at, updated_at`

func scanAttendant(row pgx.Row) (Attendant, error) {
	var a Attendant
	err := row.Scan(&a.ID, &a.TenantID, &a.UserID, &a.Phone, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

const assignmentColumns = `id::text, tenant_id::text, student_id::text,
	route_id::text, stop_id::text, academic_year_id::text, vehicle_id::text,
	status, pickup_status, drop_status, created_at, updated_at`

func scanAssignment(row pgx.Row) (Assignment, error) {
	var a Assignment
	err := row.Scan(&a.ID, &a.TenantID, &a.StudentID, &a.RouteID, &a.StopID,
		&a.AcademicYearID, &a.VehicleID, &a.Status, &a.PickupStatus, &a.DropStatus,
		&a.CreatedAt, &a.UpdatedAt)
	return a, err
}

// validRouteStatus reports whether s is a route status.
func validRouteStatus(s string) bool { return s == "active" || s == "inactive" }

func validVehicleType(s string) bool {
	switch s {
	case "bus", "van", "car":
		return true
	}
	return false
}

func validFuelType(s string) bool {
	switch s {
	case "diesel", "petrol", "electric", "cng":
		return true
	}
	return false
}

func validVehicleStatus(s string) bool {
	switch s {
	case "active", "maintenance", "retired":
		return true
	}
	return false
}

func validDocumentType(s string) bool {
	switch s {
	case "registration", "insurance", "fitness", "permit", "pollution":
		return true
	}
	return false
}

// ---- routes ----

// CreateRoute creates a route and emits transport.route.changed.
func (s *Service) CreateRoute(ctx context.Context, auth *identity.AuthContext, req RouteCreateRequest, correlationID string) (*Route, error) {
	tenant, err := requirePermission(auth, permRouteManage)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	if len(req.Name) > 128 {
		return nil, errValidation("name is at most 128 characters")
	}
	if strings.TrimSpace(req.Code) == "" {
		return nil, errValidation("code is required")
	}
	if len(req.Code) > 32 {
		return nil, errValidation("code is at most 32 characters")
	}
	if strings.TrimSpace(req.StartPoint) == "" {
		return nil, errValidation("start_point is required")
	}
	if strings.TrimSpace(req.EndPoint) == "" {
		return nil, errValidation("end_point is required")
	}
	if req.EstimatedDurationMinutes != nil && *req.EstimatedDurationMinutes <= 0 {
		return nil, errValidation("estimated_duration_minutes must be positive")
	}
	var route Route
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanRoute(tx.QueryRow(ctx,
			`INSERT INTO transport_routes
				(tenant_id, name, code, start_point, end_point, estimated_duration_minutes)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+routeColumns,
			tenant, strings.TrimSpace(req.Name), strings.TrimSpace(req.Code),
			strings.TrimSpace(req.StartPoint), strings.TrimSpace(req.EndPoint),
			nullableInt(req.EstimatedDurationMinutes)))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("transport.route_exists", "A route with this code already exists.")
			}
			return fmt.Errorf("transport: create route: %w", err)
		}
		route = row
		return appendEvent(ctx, s.outbox, tx, "transport.route.changed", tenant, correlationID, map[string]any{
			"route_id": route.ID, "change": "created",
		})
	})
	if err != nil {
		return nil, err
	}
	return &route, nil
}

// ListRoutes lists routes, newest first.
func (s *Service) ListRoutes(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (RouteListResponse, error) {
	tenant, err := requirePermission(auth, permRouteRead)
	if err != nil {
		return RouteListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_routes WHERE tenant_id = $1`, tenant)
	if err != nil {
		return RouteListResponse{}, fmt.Errorf("transport: count routes: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+routeColumns+` FROM transport_routes WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return RouteListResponse{}, fmt.Errorf("transport: list routes: %w", err)
	}
	defer rows.Close()
	routes := []Route{}
	for rows.Next() {
		r, err := scanRoute(rows)
		if err != nil {
			return RouteListResponse{}, fmt.Errorf("transport: scan route: %w", err)
		}
		routes = append(routes, r)
	}
	if err := rows.Err(); err != nil {
		return RouteListResponse{}, fmt.Errorf("transport: list routes: %w", err)
	}
	return RouteListResponse{Data: routes, Pagination: paginate(page, pageSize, total)}, nil
}

// GetRoute returns one route, or 404 when it belongs to another tenant.
func (s *Service) GetRoute(ctx context.Context, auth *identity.AuthContext, id string) (*Route, error) {
	tenant, err := requirePermission(auth, permRouteRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("route")
	}
	r, err := scanRoute(s.db.Pool().QueryRow(ctx,
		`SELECT `+routeColumns+` FROM transport_routes WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("route")
		}
		return nil, fmt.Errorf("transport: get route: %w", err)
	}
	return &r, nil
}

// UpdateRoute patches a route and emits transport.route.changed.
func (s *Service) UpdateRoute(ctx context.Context, auth *identity.AuthContext, id string, req RouteUpdateRequest, correlationID string) (*Route, error) {
	tenant, err := requirePermission(auth, permRouteManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("route")
	}
	if req.Status != nil && !validRouteStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	if req.EstimatedDurationMinutes != nil && *req.EstimatedDurationMinutes <= 0 {
		return nil, errValidation("estimated_duration_minutes must be positive")
	}
	var route Route
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanRoute(tx.QueryRow(ctx,
			`UPDATE transport_routes SET
				name = COALESCE($3, name),
				start_point = COALESCE($4, start_point),
				end_point = COALESCE($5, end_point),
				estimated_duration_minutes = COALESCE($6, estimated_duration_minutes),
				status = COALESCE($7, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+routeColumns,
			tenant, id, nullableString(req.Name), nullableString(req.StartPoint),
			nullableString(req.EndPoint), nullableInt(req.EstimatedDurationMinutes),
			nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("route")
			}
			return fmt.Errorf("transport: update route: %w", err)
		}
		route = row
		return appendEvent(ctx, s.outbox, tx, "transport.route.changed", tenant, correlationID, map[string]any{
			"route_id": route.ID, "change": "updated",
		})
	})
	if err != nil {
		return nil, err
	}
	return &route, nil
}

// ---- stops ----

// CreateStop adds a stop to a route and emits route.changed.
func (s *Service) CreateStop(ctx context.Context, auth *identity.AuthContext, req StopCreateRequest, correlationID string) (*Stop, error) {
	tenant, err := requirePermission(auth, permRouteManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.RouteID) {
		return nil, errNotFound("route")
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	if len(req.Name) > 128 {
		return nil, errValidation("name is at most 128 characters")
	}
	if req.Sequence < 1 {
		return nil, errValidation("sequence must be at least 1")
	}
	if req.PickupTime != nil && !validPickupTime(*req.PickupTime) {
		return nil, errValidation("pickup_time must be HH:MM")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "transport_routes", tenant, req.RouteID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("route")
	}
	var stop Stop
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanStop(tx.QueryRow(ctx,
			`INSERT INTO transport_stops
				(tenant_id, route_id, name, sequence, latitude, longitude, pickup_time)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING `+stopColumns,
			tenant, req.RouteID, strings.TrimSpace(req.Name), req.Sequence,
			nullableFloat(req.Latitude), nullableFloat(req.Longitude), nullableString(req.PickupTime)))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("transport.stop_exists", "A stop with this sequence already exists on the route.")
			}
			return fmt.Errorf("transport: create stop: %w", err)
		}
		stop = row
		return appendEvent(ctx, s.outbox, tx, "transport.route.changed", tenant, correlationID, map[string]any{
			"route_id": req.RouteID, "change": "stop_created",
		})
	})
	if err != nil {
		return nil, err
	}
	return &stop, nil
}

func validPickupTime(s string) bool {
	if len(s) != 5 || s[2] != ':' {
		return false
	}
	for i, c := range s {
		if i == 2 {
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	h := (s[0]-'0')*10 + (s[1] - '0')
	m := (s[3]-'0')*10 + (s[4] - '0')
	return h <= 23 && m <= 59
}

// ListStops lists the stops of one route, in sequence order.
func (s *Service) ListStops(ctx context.Context, auth *identity.AuthContext, routeID string, page, pageSize int) (StopListResponse, error) {
	tenant, err := requirePermission(auth, permRouteRead)
	if err != nil {
		return StopListResponse{}, err
	}
	if !validUUID(routeID) {
		return StopListResponse{}, errNotFound("route")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "transport_routes", tenant, routeID)
	if err != nil {
		return StopListResponse{}, err
	}
	if !ok {
		return StopListResponse{}, errNotFound("route")
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_stops WHERE tenant_id = $1 AND route_id = $2`, tenant, routeID)
	if err != nil {
		return StopListResponse{}, fmt.Errorf("transport: count stops: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+stopColumns+` FROM transport_stops WHERE tenant_id = $1 AND route_id = $2
		 ORDER BY sequence ASC, id ASC LIMIT $3 OFFSET $4`,
		tenant, routeID, limit, offset)
	if err != nil {
		return StopListResponse{}, fmt.Errorf("transport: list stops: %w", err)
	}
	defer rows.Close()
	stops := []Stop{}
	for rows.Next() {
		st, err := scanStop(rows)
		if err != nil {
			return StopListResponse{}, fmt.Errorf("transport: scan stop: %w", err)
		}
		stops = append(stops, st)
	}
	if err := rows.Err(); err != nil {
		return StopListResponse{}, fmt.Errorf("transport: list stops: %w", err)
	}
	return StopListResponse{Data: stops, Pagination: paginate(page, pageSize, total)}, nil
}

// GetStop returns one stop, or 404 when it belongs to another tenant.
func (s *Service) GetStop(ctx context.Context, auth *identity.AuthContext, id string) (*Stop, error) {
	tenant, err := requirePermission(auth, permRouteRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("stop")
	}
	st, err := scanStop(s.db.Pool().QueryRow(ctx,
		`SELECT `+stopColumns+` FROM transport_stops WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("stop")
		}
		return nil, fmt.Errorf("transport: get stop: %w", err)
	}
	return &st, nil
}

// UpdateStop patches a stop and emits route.changed for its route.
func (s *Service) UpdateStop(ctx context.Context, auth *identity.AuthContext, id string, req StopUpdateRequest, correlationID string) (*Stop, error) {
	tenant, err := requirePermission(auth, permRouteManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("stop")
	}
	if req.Sequence != nil && *req.Sequence < 1 {
		return nil, errValidation("sequence must be at least 1")
	}
	if req.PickupTime != nil && !validPickupTime(*req.PickupTime) {
		return nil, errValidation("pickup_time must be HH:MM")
	}
	var stop Stop
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanStop(tx.QueryRow(ctx,
			`UPDATE transport_stops SET
				name = COALESCE($3, name),
				sequence = COALESCE($4, sequence),
				latitude = COALESCE($5, latitude),
				longitude = COALESCE($6, longitude),
				pickup_time = COALESCE($7, pickup_time),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+stopColumns,
			tenant, id, nullableString(req.Name), nullableInt(req.Sequence),
			nullableFloat(req.Latitude), nullableFloat(req.Longitude), nullableString(req.PickupTime)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("stop")
			}
			if isUniqueViolation(err) {
				return errConflict("transport.stop_exists", "A stop with this sequence already exists on the route.")
			}
			return fmt.Errorf("transport: update stop: %w", err)
		}
		stop = row
		return appendEvent(ctx, s.outbox, tx, "transport.route.changed", tenant, correlationID, map[string]any{
			"route_id": stop.RouteID, "change": "stop_updated",
		})
	})
	if err != nil {
		return nil, err
	}
	return &stop, nil
}

// ---- vehicles ----

// CreateVehicle creates a vehicle. Vehicles have no event schema.
func (s *Service) CreateVehicle(ctx context.Context, auth *identity.AuthContext, req VehicleCreateRequest, correlationID string) (*Vehicle, error) {
	tenant, err := requirePermission(auth, permVehicleManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if strings.TrimSpace(req.RegistrationNumber) == "" {
		return nil, errValidation("registration_number is required")
	}
	if len(req.RegistrationNumber) > 32 {
		return nil, errValidation("registration_number is at most 32 characters")
	}
	if !validVehicleType(req.VehicleType) {
		return nil, errValidation("vehicle_type is invalid")
	}
	if req.FuelType != nil && !validFuelType(*req.FuelType) {
		return nil, errValidation("fuel_type is invalid")
	}
	if req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	var v Vehicle
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanVehicle(tx.QueryRow(ctx,
			`INSERT INTO transport_vehicles
				(tenant_id, registration_number, vehicle_type, fuel_type, capacity)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+vehicleColumns,
			tenant, strings.TrimSpace(req.RegistrationNumber), req.VehicleType,
			nullableString(req.FuelType), req.Capacity))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("transport.vehicle_exists", "A vehicle with this registration number already exists.")
			}
			return fmt.Errorf("transport: create vehicle: %w", err)
		}
		v = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// ListVehicles lists vehicles, newest first.
func (s *Service) ListVehicles(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (VehicleListResponse, error) {
	tenant, err := requirePermission(auth, permVehicleRead)
	if err != nil {
		return VehicleListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_vehicles WHERE tenant_id = $1`, tenant)
	if err != nil {
		return VehicleListResponse{}, fmt.Errorf("transport: count vehicles: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+vehicleColumns+` FROM transport_vehicles WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return VehicleListResponse{}, fmt.Errorf("transport: list vehicles: %w", err)
	}
	defer rows.Close()
	vehicles := []Vehicle{}
	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return VehicleListResponse{}, fmt.Errorf("transport: scan vehicle: %w", err)
		}
		vehicles = append(vehicles, v)
	}
	if err := rows.Err(); err != nil {
		return VehicleListResponse{}, fmt.Errorf("transport: list vehicles: %w", err)
	}
	return VehicleListResponse{Data: vehicles, Pagination: paginate(page, pageSize, total)}, nil
}

// GetVehicle returns one vehicle, or 404 when it belongs to another tenant.
func (s *Service) GetVehicle(ctx context.Context, auth *identity.AuthContext, id string) (*Vehicle, error) {
	tenant, err := requirePermission(auth, permVehicleRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("vehicle")
	}
	v, err := scanVehicle(s.db.Pool().QueryRow(ctx,
		`SELECT `+vehicleColumns+` FROM transport_vehicles WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("vehicle")
		}
		return nil, fmt.Errorf("transport: get vehicle: %w", err)
	}
	return &v, nil
}

// UpdateVehicle patches a vehicle.
func (s *Service) UpdateVehicle(ctx context.Context, auth *identity.AuthContext, id string, req VehicleUpdateRequest) (*Vehicle, error) {
	tenant, err := requirePermission(auth, permVehicleManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("vehicle")
	}
	if req.FuelType != nil && !validFuelType(*req.FuelType) {
		return nil, errValidation("fuel_type is invalid")
	}
	if req.Status != nil && !validVehicleStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return nil, errValidation("capacity must be positive")
	}
	var v Vehicle
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanVehicle(tx.QueryRow(ctx,
			`UPDATE transport_vehicles SET
				capacity = COALESCE($3, capacity),
				fuel_type = COALESCE($4, fuel_type),
				status = COALESCE($5, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+vehicleColumns,
			tenant, id, nullableInt(req.Capacity), nullableString(req.FuelType), nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("vehicle")
			}
			return fmt.Errorf("transport: update vehicle: %w", err)
		}
		v = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// ---- vehicle documents ----

// CreateDocument adds a document to a vehicle. When the document
// expires within DocumentExpiringDays it also emits
// transport.vehicle.document.expiring, in the same transaction.
func (s *Service) CreateDocument(ctx context.Context, auth *identity.AuthContext, req VehicleDocumentCreateRequest, correlationID string) (*VehicleDocument, error) {
	tenant, err := requirePermission(auth, permVehicleManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.VehicleID) {
		return nil, errNotFound("vehicle")
	}
	if !validDocumentType(req.DocumentType) {
		return nil, errValidation("document_type is invalid")
	}
	if strings.TrimSpace(req.DocumentNumber) == "" {
		return nil, errValidation("document_number is required")
	}
	if len(req.DocumentNumber) > 64 {
		return nil, errValidation("document_number is at most 64 characters")
	}
	if !validDate(req.ExpiresAt) {
		return nil, errValidation("expires_at must be a YYYY-MM-DD date")
	}
	if req.IssuedAt != nil && !validDate(*req.IssuedAt) {
		return nil, errValidation("issued_at must be a YYYY-MM-DD date")
	}
	if req.IssuedAt != nil && req.ExpiresAt < *req.IssuedAt {
		return nil, errValidation("expires_at must not be before issued_at")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "transport_vehicles", tenant, req.VehicleID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("vehicle")
	}
	var doc VehicleDocument
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanDocumentDates(tx.QueryRow(ctx,
			`INSERT INTO transport_vehicle_documents
				(tenant_id, vehicle_id, document_type, document_number, issued_at, expires_at)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+documentColumns,
			tenant, req.VehicleID, req.DocumentType, strings.TrimSpace(req.DocumentNumber),
			nullableString(req.IssuedAt), req.ExpiresAt))
		if err != nil {
			return fmt.Errorf("transport: create document: %w", err)
		}
		doc = row
		expires, _ := time.Parse("2006-01-02", doc.ExpiresAt)
		if !expires.IsZero() && !expires.After(time.Now().UTC().Add(DocumentExpiringDays*24*time.Hour)) {
			return appendEvent(ctx, s.outbox, tx, "transport.vehicle.document.expiring", tenant, correlationID, map[string]any{
				"document_id": doc.ID, "vehicle_id": doc.VehicleID,
				"document_type": doc.DocumentType, "expires_at": doc.ExpiresAt,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// GetDocument returns one vehicle document, or 404 cross-tenant.
func (s *Service) GetDocument(ctx context.Context, auth *identity.AuthContext, id string) (*VehicleDocument, error) {
	tenant, err := requirePermission(auth, permVehicleRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("document")
	}
	d, err := scanDocumentDates(s.db.Pool().QueryRow(ctx,
		`SELECT `+documentColumns+` FROM transport_vehicle_documents WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("document")
		}
		return nil, fmt.Errorf("transport: get document: %w", err)
	}
	return &d, nil
}

// ListDocuments lists the documents of one vehicle, soonest expiry first.
func (s *Service) ListDocuments(ctx context.Context, auth *identity.AuthContext, vehicleID string, page, pageSize int) (VehicleDocumentListResponse, error) {
	tenant, err := requirePermission(auth, permVehicleRead)
	if err != nil {
		return VehicleDocumentListResponse{}, err
	}
	if !validUUID(vehicleID) {
		return VehicleDocumentListResponse{}, errNotFound("vehicle")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "transport_vehicles", tenant, vehicleID)
	if err != nil {
		return VehicleDocumentListResponse{}, err
	}
	if !ok {
		return VehicleDocumentListResponse{}, errNotFound("vehicle")
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_vehicle_documents WHERE tenant_id = $1 AND vehicle_id = $2`, tenant, vehicleID)
	if err != nil {
		return VehicleDocumentListResponse{}, fmt.Errorf("transport: count documents: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+documentColumns+` FROM transport_vehicle_documents
		 WHERE tenant_id = $1 AND vehicle_id = $2
		 ORDER BY expires_at ASC, id ASC LIMIT $3 OFFSET $4`,
		tenant, vehicleID, limit, offset)
	if err != nil {
		return VehicleDocumentListResponse{}, fmt.Errorf("transport: list documents: %w", err)
	}
	defer rows.Close()
	docs := []VehicleDocument{}
	for rows.Next() {
		d, err := scanDocumentDates(rows)
		if err != nil {
			return VehicleDocumentListResponse{}, fmt.Errorf("transport: scan document: %w", err)
		}
		docs = append(docs, d)
	}
	if err := rows.Err(); err != nil {
		return VehicleDocumentListResponse{}, fmt.Errorf("transport: list documents: %w", err)
	}
	return VehicleDocumentListResponse{Data: docs, Pagination: paginate(page, pageSize, total)}, nil
}

// ListMaintenanceReminders lists documents expiring within the
// given days (default DocumentExpiringDays), soonest first.
// Expired documents are excluded: they are past reminding.
func (s *Service) ListMaintenanceReminders(ctx context.Context, auth *identity.AuthContext, days int, page, pageSize int) (VehicleDocumentListResponse, error) {
	tenant, err := requirePermission(auth, permVehicleRead)
	if err != nil {
		return VehicleDocumentListResponse{}, err
	}
	if days <= 0 {
		days = DocumentExpiringDays
	}
	cutoff := time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour).Format("2006-01-02")
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_vehicle_documents
		 WHERE tenant_id = $1 AND status <> 'expired' AND expires_at <= $2`,
		tenant, cutoff)
	if err != nil {
		return VehicleDocumentListResponse{}, fmt.Errorf("transport: count reminders: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+documentColumns+` FROM transport_vehicle_documents
		 WHERE tenant_id = $1 AND status <> 'expired' AND expires_at <= $2
		 ORDER BY expires_at ASC, id ASC LIMIT $3 OFFSET $4`,
		tenant, cutoff, limit, offset)
	if err != nil {
		return VehicleDocumentListResponse{}, fmt.Errorf("transport: list reminders: %w", err)
	}
	defer rows.Close()
	docs := []VehicleDocument{}
	for rows.Next() {
		d, err := scanDocumentDates(rows)
		if err != nil {
			return VehicleDocumentListResponse{}, fmt.Errorf("transport: scan reminder: %w", err)
		}
		docs = append(docs, d)
	}
	if err := rows.Err(); err != nil {
		return VehicleDocumentListResponse{}, fmt.Errorf("transport: list reminders: %w", err)
	}
	return VehicleDocumentListResponse{Data: docs, Pagination: paginate(page, pageSize, total)}, nil
}

// ---- drivers and attendants ----

// CreateDriver creates a driver for a global user. The user must
// exist; users are global and carry no tenant.
func (s *Service) CreateDriver(ctx context.Context, auth *identity.AuthContext, req DriverCreateRequest, correlationID string) (*Driver, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.UserID) {
		return nil, errValidation("user_id must be a valid UUID")
	}
	if strings.TrimSpace(req.LicenceNumber) == "" {
		return nil, errValidation("licence_number is required")
	}
	if len(req.LicenceNumber) > 64 {
		return nil, errValidation("licence_number is at most 64 characters")
	}
	if !validDate(req.LicenceExpiresAt) {
		return nil, errValidation("licence_expires_at must be a YYYY-MM-DD date")
	}
	if req.Phone != nil && len(*req.Phone) > 32 {
		return nil, errValidation("phone is at most 32 characters")
	}
	ok, err := userExists(ctx, s.db.Pool(), req.UserID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errValidation("user_id does not name a user")
	}
	var d Driver
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanDriver(tx.QueryRow(ctx,
			`INSERT INTO transport_drivers
				(tenant_id, user_id, licence_number, licence_expires_at, phone)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+driverColumns,
			tenant, req.UserID, strings.TrimSpace(req.LicenceNumber),
			req.LicenceExpiresAt, nullableString(req.Phone)))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("transport.driver_exists", "A driver already exists for this user.")
			}
			return fmt.Errorf("transport: create driver: %w", err)
		}
		d = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// ListDrivers lists drivers, newest first.
func (s *Service) ListDrivers(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (DriverListResponse, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return DriverListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_drivers WHERE tenant_id = $1`, tenant)
	if err != nil {
		return DriverListResponse{}, fmt.Errorf("transport: count drivers: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+driverColumns+` FROM transport_drivers WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return DriverListResponse{}, fmt.Errorf("transport: list drivers: %w", err)
	}
	defer rows.Close()
	drivers := []Driver{}
	for rows.Next() {
		d, err := scanDriver(rows)
		if err != nil {
			return DriverListResponse{}, fmt.Errorf("transport: scan driver: %w", err)
		}
		drivers = append(drivers, d)
	}
	if err := rows.Err(); err != nil {
		return DriverListResponse{}, fmt.Errorf("transport: list drivers: %w", err)
	}
	return DriverListResponse{Data: drivers, Pagination: paginate(page, pageSize, total)}, nil
}

// GetDriver returns one driver, or 404 cross-tenant.
func (s *Service) GetDriver(ctx context.Context, auth *identity.AuthContext, id string) (*Driver, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("driver")
	}
	d, err := scanDriver(s.db.Pool().QueryRow(ctx,
		`SELECT `+driverColumns+` FROM transport_drivers WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("driver")
		}
		return nil, fmt.Errorf("transport: get driver: %w", err)
	}
	return &d, nil
}

// UpdateDriver patches a driver.
func (s *Service) UpdateDriver(ctx context.Context, auth *identity.AuthContext, id string, req DriverUpdateRequest) (*Driver, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("driver")
	}
	if req.LicenceExpiresAt != nil && !validDate(*req.LicenceExpiresAt) {
		return nil, errValidation("licence_expires_at must be a YYYY-MM-DD date")
	}
	if req.Status != nil && *req.Status != "active" && *req.Status != "inactive" && *req.Status != "suspended" {
		return nil, errValidation("status is invalid")
	}
	var d Driver
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanDriver(tx.QueryRow(ctx,
			`UPDATE transport_drivers SET
				licence_number = COALESCE($3, licence_number),
				licence_expires_at = COALESCE($4, licence_expires_at),
				phone = COALESCE($5, phone),
				status = COALESCE($6, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+driverColumns,
			tenant, id, nullableString(req.LicenceNumber), nullableString(req.LicenceExpiresAt),
			nullableString(req.Phone), nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("driver")
			}
			return fmt.Errorf("transport: update driver: %w", err)
		}
		d = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// CreateAttendant creates an attendant for a global user.
func (s *Service) CreateAttendant(ctx context.Context, auth *identity.AuthContext, req AttendantCreateRequest, correlationID string) (*Attendant, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.UserID) {
		return nil, errValidation("user_id must be a valid UUID")
	}
	if req.Phone != nil && len(*req.Phone) > 32 {
		return nil, errValidation("phone is at most 32 characters")
	}
	ok, err := userExists(ctx, s.db.Pool(), req.UserID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errValidation("user_id does not name a user")
	}
	var a Attendant
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanAttendant(tx.QueryRow(ctx,
			`INSERT INTO transport_attendants (tenant_id, user_id, phone)
			 VALUES ($1, $2, $3)
			 RETURNING `+attendantColumns,
			tenant, req.UserID, nullableString(req.Phone)))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("transport.attendant_exists", "An attendant already exists for this user.")
			}
			return fmt.Errorf("transport: create attendant: %w", err)
		}
		a = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ListAttendants lists attendants, newest first.
func (s *Service) ListAttendants(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (AttendantListResponse, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return AttendantListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_attendants WHERE tenant_id = $1`, tenant)
	if err != nil {
		return AttendantListResponse{}, fmt.Errorf("transport: count attendants: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+attendantColumns+` FROM transport_attendants WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return AttendantListResponse{}, fmt.Errorf("transport: list attendants: %w", err)
	}
	defer rows.Close()
	attendants := []Attendant{}
	for rows.Next() {
		a, err := scanAttendant(rows)
		if err != nil {
			return AttendantListResponse{}, fmt.Errorf("transport: scan attendant: %w", err)
		}
		attendants = append(attendants, a)
	}
	if err := rows.Err(); err != nil {
		return AttendantListResponse{}, fmt.Errorf("transport: list attendants: %w", err)
	}
	return AttendantListResponse{Data: attendants, Pagination: paginate(page, pageSize, total)}, nil
}

// GetAttendant returns one attendant, or 404 cross-tenant.
func (s *Service) GetAttendant(ctx context.Context, auth *identity.AuthContext, id string) (*Attendant, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("attendant")
	}
	a, err := scanAttendant(s.db.Pool().QueryRow(ctx,
		`SELECT `+attendantColumns+` FROM transport_attendants WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("attendant")
		}
		return nil, fmt.Errorf("transport: get attendant: %w", err)
	}
	return &a, nil
}

// UpdateAttendant patches an attendant.
func (s *Service) UpdateAttendant(ctx context.Context, auth *identity.AuthContext, id string, req AttendantUpdateRequest) (*Attendant, error) {
	tenant, err := requirePermission(auth, permDriverManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("attendant")
	}
	if req.Status != nil && *req.Status != "active" && *req.Status != "inactive" {
		return nil, errValidation("status is invalid")
	}
	var a Attendant
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanAttendant(tx.QueryRow(ctx,
			`UPDATE transport_attendants SET
				phone = COALESCE($3, phone),
				status = COALESCE($4, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+attendantColumns,
			tenant, id, nullableString(req.Phone), nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("attendant")
			}
			return fmt.Errorf("transport: update attendant: %w", err)
		}
		a = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ---- assignments ----

// checkStopOnRoute enforces the service rule: the stop must
// belong to the route, in this tenant. A stop from another route
// is a 409; a missing stop or route is a 404.
func checkStopOnRoute(ctx context.Context, tx pgx.Tx, tenant, routeID, stopID string) error {
	var stopRoute string
	if err := tx.QueryRow(ctx,
		`SELECT route_id::text FROM transport_stops WHERE tenant_id = $1 AND id = $2`,
		tenant, stopID).Scan(&stopRoute); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotFound("stop")
		}
		return fmt.Errorf("transport: read stop for assignment: %w", err)
	}
	if stopRoute != routeID {
		return errConflict("transport.stop_not_on_route", "The stop does not belong to the route.")
	}
	return nil
}

// CreateAssignment maps a student to a route and stop for one
// academic year. One active assignment per student per year:
// a second one is the contract's 409.
func (s *Service) CreateAssignment(ctx context.Context, auth *identity.AuthContext, req AssignmentCreateRequest, correlationID string) (*Assignment, error) {
	tenant, err := requirePermission(auth, permAssignmentManage)
	if err != nil {
		return nil, err
	}
	for _, id := range []string{req.StudentID, req.RouteID, req.StopID, req.AcademicYearID} {
		if !validUUID(id) {
			return nil, errValidation("student_id, route_id, stop_id, and academic_year_id must be valid UUIDs")
		}
	}
	for _, check := range []struct {
		table, id, what string
	}{
		{"students", req.StudentID, "student"},
		{"transport_routes", req.RouteID, "route"},
		{"academic_years", req.AcademicYearID, "academic year"},
	} {
		ok, err := existsInTenant(ctx, s.db.Pool(), check.table, tenant, check.id)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errNotFound(check.what)
		}
	}
	var a Assignment
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if err := checkStopOnRoute(ctx, tx, tenant, req.RouteID, req.StopID); err != nil {
			return err
		}
		var existing int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM transport_assignments
			 WHERE tenant_id = $1 AND student_id = $2 AND academic_year_id = $3 AND status = 'active'`,
			tenant, req.StudentID, req.AcademicYearID).Scan(&existing); err != nil {
			return fmt.Errorf("transport: check active assignment: %w", err)
		}
		if existing > 0 {
			return errConflict("transport.assignment_exists", "An active transport assignment for this student and academic year already exists.")
		}
		row, err := scanAssignment(tx.QueryRow(ctx,
			`INSERT INTO transport_assignments
				(tenant_id, student_id, route_id, stop_id, academic_year_id)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+assignmentColumns,
			tenant, req.StudentID, req.RouteID, req.StopID, req.AcademicYearID))
		if err != nil {
			return fmt.Errorf("transport: create assignment: %w", err)
		}
		a = row
		return appendEvent(ctx, s.outbox, tx, "transport.student.mapped", tenant, correlationID, map[string]any{
			"assignment_id": a.ID, "student_id": a.StudentID,
			"route_id": a.RouteID, "stop_id": a.StopID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ListAssignments lists assignments, newest first.
func (s *Service) ListAssignments(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (AssignmentListResponse, error) {
	tenant, err := requirePermission(auth, permAssignmentRead)
	if err != nil {
		return AssignmentListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM transport_assignments WHERE tenant_id = $1`, tenant)
	if err != nil {
		return AssignmentListResponse{}, fmt.Errorf("transport: count assignments: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+assignmentColumns+` FROM transport_assignments WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return AssignmentListResponse{}, fmt.Errorf("transport: list assignments: %w", err)
	}
	defer rows.Close()
	assignments := []Assignment{}
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return AssignmentListResponse{}, fmt.Errorf("transport: scan assignment: %w", err)
		}
		assignments = append(assignments, a)
	}
	if err := rows.Err(); err != nil {
		return AssignmentListResponse{}, fmt.Errorf("transport: list assignments: %w", err)
	}
	return AssignmentListResponse{Data: assignments, Pagination: paginate(page, pageSize, total)}, nil
}

// GetAssignment returns one assignment, or 404 cross-tenant.
func (s *Service) GetAssignment(ctx context.Context, auth *identity.AuthContext, id string) (*Assignment, error) {
	tenant, err := requirePermission(auth, permAssignmentRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("assignment")
	}
	a, err := scanAssignment(s.db.Pool().QueryRow(ctx,
		`SELECT `+assignmentColumns+` FROM transport_assignments WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("assignment")
		}
		return nil, fmt.Errorf("transport: get assignment: %w", err)
	}
	return &a, nil
}

// UpdateAssignment patches an assignment. A route or stop change
// re-checks stop-on-route and emits student.mapped. Setting a
// vehicle for the first time emits route.assigned.
func (s *Service) UpdateAssignment(ctx context.Context, auth *identity.AuthContext, id string, req AssignmentUpdateRequest, correlationID string) (*Assignment, error) {
	tenant, err := requirePermission(auth, permAssignmentManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("assignment")
	}
	if req.RouteID != nil && !validUUID(*req.RouteID) {
		return nil, errNotFound("route")
	}
	if req.StopID != nil && !validUUID(*req.StopID) {
		return nil, errNotFound("stop")
	}
	if req.VehicleID != nil && *req.VehicleID != "" && !validUUID(*req.VehicleID) {
		return nil, errNotFound("vehicle")
	}
	if req.Status != nil && *req.Status != "active" && *req.Status != "cancelled" && *req.Status != "completed" {
		return nil, errValidation("status is invalid")
	}
	var a Assignment
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var prev Assignment
		prev, err := scanAssignment(tx.QueryRow(ctx,
			`SELECT `+assignmentColumns+` FROM transport_assignments WHERE tenant_id = $1 AND id = $2`,
			tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("assignment")
			}
			return fmt.Errorf("transport: read assignment: %w", err)
		}
		routeID := prev.RouteID
		if req.RouteID != nil {
			routeID = *req.RouteID
		}
		stopID := prev.StopID
		if req.StopID != nil {
			stopID = *req.StopID
		}
		if req.RouteID != nil || req.StopID != nil {
			ok, err := existsInTenant(ctx, tx, "transport_routes", tenant, routeID)
			if err != nil {
				return err
			}
			if !ok {
				return errNotFound("route")
			}
			if err := checkStopOnRoute(ctx, tx, tenant, routeID, stopID); err != nil {
				return err
			}
		}
		vehicleID := prev.VehicleID
		vehicleChanged := false
		if req.VehicleID != nil {
			if *req.VehicleID == "" {
				vehicleID = nil
			} else {
				ok, err := existsInTenant(ctx, tx, "transport_vehicles", tenant, *req.VehicleID)
				if err != nil {
					return err
				}
				if !ok {
					return errNotFound("vehicle")
				}
				if prev.VehicleID == nil || *prev.VehicleID != *req.VehicleID {
					vehicleChanged = true
				}
				vehicleID = req.VehicleID
			}
		}
		row, err := scanAssignment(tx.QueryRow(ctx,
			`UPDATE transport_assignments SET
				route_id = $3, stop_id = $4, vehicle_id = $5,
				status = COALESCE($6, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+assignmentColumns,
			tenant, id, routeID, stopID, nullableString(vehicleID), nullableString(req.Status)))
		if err != nil {
			return fmt.Errorf("transport: update assignment: %w", err)
		}
		a = row
		if req.RouteID != nil || req.StopID != nil {
			if err := appendEvent(ctx, s.outbox, tx, "transport.student.mapped", tenant, correlationID, map[string]any{
				"assignment_id": a.ID, "student_id": a.StudentID,
				"route_id": a.RouteID, "stop_id": a.StopID,
			}); err != nil {
				return err
			}
		}
		if vehicleChanged && vehicleID != nil {
			if err := appendEvent(ctx, s.outbox, tx, "transport.route.assigned", tenant, correlationID, map[string]any{
				"route_id": a.RouteID, "vehicle_id": *vehicleID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// CancelAssignment cancels an active assignment.
func (s *Service) CancelAssignment(ctx context.Context, auth *identity.AuthContext, id string) (*Assignment, error) {
	tenant, err := requirePermission(auth, permAssignmentManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("assignment")
	}
	var a Assignment
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanAssignment(tx.QueryRow(ctx,
			`UPDATE transport_assignments SET status = 'cancelled', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status = 'active'
			 RETURNING `+assignmentColumns,
			tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("transport.assignment_not_active", "Only an active assignment can be cancelled.")
			}
			return fmt.Errorf("transport: cancel assignment: %w", err)
		}
		a = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// recordLeg records one trip leg on an active assignment and
// emits transport.trip.status.changed. recorded_at is accepted
// per the contract but has no column to persist to; the leg
// state itself is the record.
func (s *Service) recordLeg(ctx context.Context, auth *identity.AuthContext, id, leg, status, correlationID string) (*Assignment, error) {
	tenant, err := requirePermission(auth, permTripManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("assignment")
	}
	column := "pickup_status"
	if leg == "drop" {
		column = "drop_status"
	}
	var a Assignment
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanAssignment(tx.QueryRow(ctx,
			`UPDATE transport_assignments SET `+column+` = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status = 'active'
			 RETURNING `+assignmentColumns,
			tenant, id, status))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("transport.assignment_not_active", "Only an active assignment can record a trip.")
			}
			return fmt.Errorf("transport: record trip leg: %w", err)
		}
		a = row
		return appendEvent(ctx, s.outbox, tx, "transport.trip.status.changed", tenant, correlationID, map[string]any{
			"assignment_id": a.ID, "student_id": a.StudentID,
			"leg": leg, "status": status,
		})
	})
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// RecordPickup records the pickup leg of an assignment.
func (s *Service) RecordPickup(ctx context.Context, auth *identity.AuthContext, id string, req PickupRequest, correlationID string) (*Assignment, error) {
	if req.Status != "picked_up" && req.Status != "absent" {
		return nil, errValidation("status must be picked_up or absent")
	}
	return s.recordLeg(ctx, auth, id, "pickup", req.Status, correlationID)
}

// RecordDrop records the drop leg of an assignment.
func (s *Service) RecordDrop(ctx context.Context, auth *identity.AuthContext, id string, req DropRequest, correlationID string) (*Assignment, error) {
	if req.Status != "dropped" && req.Status != "absent" {
		return nil, errValidation("status must be dropped or absent")
	}
	return s.recordLeg(ctx, auth, id, "drop", req.Status, correlationID)
}
