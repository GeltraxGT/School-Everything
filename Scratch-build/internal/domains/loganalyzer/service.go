// Service is the audit and log-analyzer domain's business logic.
// Handlers do HTTP plumbing only; every rule lives here and is
// tested through the service and through HTTP. Tenant resolution
// comes from the authenticated session, never from a request
// field (ADR-011): every method takes the identity AuthContext
// and derives the tenant from its active membership. Permissions
// resolve from the membership stored server-side.
//
// Audit events and application log entries are append-only rows
// written by the platform: this package exposes no HTTP write
// for them, and the 0019 triggers reject UPDATE and DELETE at
// the database layer. The only writes are saved searches, export
// jobs (whose CSV bytes are generated synchronously and held in
// memory for download), the derived error-group refresh, and the
// audit-trail row that records each export.
//
// Cross-tenant ids are 404, never 403, so tenant membership
// cannot be probed. Unauthenticated callers get 401; callers
// without the contract permission get 403.
package loganalyzer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

// Permissions enforced here, per the OpenAPI contract and
// PRODUCT_SCOPE section 4.3.
const (
	permAuditRead    = "audit.read"
	permLogRead      = "audit.log.read"
	permLogManage    = "audit.log.manage"
	permExportManage = "audit.export.manage"
)

// maxExportRows caps one export so a single request cannot dump
// an unbounded table into memory.
const maxExportRows = 10000

// Service owns audit and log-analyzer persistence and rules.
type Service struct {
	db      *database.DB
	auth    *identity.Service
	mu      sync.RWMutex
	exports map[string][]byte
}

// NewService returns a Service bound to db. auth resolves sessions
// and verifies CSRF tokens for the handlers; db must already have
// migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return &Service{db: db, auth: auth, exports: map[string][]byte{}}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

func errAudit(code string, status int, message string) error {
	return apperrors.New("audit", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errAudit("audit.not_found", 404, what+" was not found.")
}

func errValidation(message string) error {
	return errAudit("audit.validation_failed", 400, message)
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

func validSeverity(s string) bool {
	switch s {
	case "debug", "info", "warn", "error":
		return true
	}
	return false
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

// parseFilterTime parses one RFC 3339 filter value. An empty
// value means no bound; an unparseable value is a 400.
func parseFilterTime(v string) (*time.Time, error) {
	if strings.TrimSpace(v) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(v))
	if err != nil {
		return nil, errValidation("time filter is not a valid RFC 3339 timestamp")
	}
	return &t, nil
}

func validateRange(from, to *time.Time) error {
	if from != nil && to != nil && from.After(*to) {
		return errValidation("from must not be after to")
	}
	return nil
}

// ---- row scanning ----

const auditEventColumns = `id::text, tenant_id::text, domain, action,
	actor_id::text, actor_type, resource_type, resource_id::text,
	workflow, details, occurred_at`

func scanAuditEvent(row pgx.Row) (AuditEvent, error) {
	var e AuditEvent
	var details []byte
	err := row.Scan(&e.ID, &e.TenantID, &e.Domain, &e.Action,
		&e.ActorID, &e.ActorType, &e.ResourceType, &e.ResourceID,
		&e.Workflow, &details, &e.OccurredAt)
	if err != nil {
		return e, err
	}
	e.Details = map[string]any{}
	if len(details) > 0 {
		if err := json.Unmarshal(details, &e.Details); err != nil {
			return e, fmt.Errorf("loganalyzer: decode audit details: %w", err)
		}
	}
	return e, nil
}

const appLogColumns = `id::text, tenant_id::text, module, operation,
	severity, message, correlation_id, actor_id::text, duration_ms,
	error_code, occurred_at`

func scanAppLogEntry(row pgx.Row) (AppLogEntry, error) {
	var e AppLogEntry
	err := row.Scan(&e.ID, &e.TenantID, &e.Module, &e.Operation,
		&e.Severity, &e.Message, &e.CorrelationID, &e.ActorID,
		&e.DurationMs, &e.ErrorCode, &e.OccurredAt)
	return e, err
}

const errorGroupColumns = `id::text, tenant_id::text, module, error_code,
	message, occurrence_count, first_seen, last_seen, sample_correlation_id`

func scanErrorGroup(row pgx.Row) (ErrorGroup, error) {
	var g ErrorGroup
	err := row.Scan(&g.ID, &g.TenantID, &g.Module, &g.ErrorCode,
		&g.Message, &g.OccurrenceCount, &g.FirstSeen, &g.LastSeen,
		&g.SampleCorrelationID)
	return g, err
}

const savedSearchColumns = `id::text, tenant_id::text, owner_id::text,
	name, query, created_at, updated_at`

func scanSavedSearch(row pgx.Row) (SavedSearch, error) {
	var s SavedSearch
	var query []byte
	err := row.Scan(&s.ID, &s.TenantID, &s.OwnerID, &s.Name, &query,
		&s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return s, err
	}
	s.Query = map[string]any{}
	if len(query) > 0 {
		if err := json.Unmarshal(query, &s.Query); err != nil {
			return s, fmt.Errorf("loganalyzer: decode saved search query: %w", err)
		}
	}
	return s, nil
}

const exportJobColumns = `id::text, tenant_id::text, scope, format,
	status, record_count, download_url, created_at, updated_at`

func scanExportJob(row pgx.Row) (AuditExportJob, error) {
	var j AuditExportJob
	err := row.Scan(&j.ID, &j.TenantID, &j.Scope, &j.Format, &j.Status,
		&j.RecordCount, &j.DownloadURL, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

// ---- audit events ----

// ListAuditEvents lists audit events of the session tenant,
// newest first, filtered by actor, domain, action, resource,
// and time range.
func (s *Service) ListAuditEvents(ctx context.Context, auth *identity.AuthContext, f AuditEventFilter, page, pageSize int) (AuditEventListResponse, error) {
	tenant, err := requirePermission(auth, permAuditRead)
	if err != nil {
		return AuditEventListResponse{}, err
	}
	if err := validateRange(f.From, f.To); err != nil {
		return AuditEventListResponse{}, err
	}
	if f.ActorID != "" && !validUUID(f.ActorID) {
		return AuditEventListResponse{}, errValidation("actor_id is not a valid UUID")
	}
	if f.ResourceID != "" && !validUUID(f.ResourceID) {
		return AuditEventListResponse{}, errValidation("resource_id is not a valid UUID")
	}
	where, args := auditEventWhere(tenant, f)
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM audit_events `+where, args...).Scan(&total); err != nil {
		return AuditEventListResponse{}, fmt.Errorf("loganalyzer: count audit events: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+auditEventColumns+` FROM audit_events `+where+`
		 ORDER BY occurred_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)),
		args...)
	if err != nil {
		return AuditEventListResponse{}, fmt.Errorf("loganalyzer: list audit events: %w", err)
	}
	defer rows.Close()
	out := AuditEventListResponse{Data: []AuditEvent{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		e, err := scanAuditEvent(rows)
		if err != nil {
			return AuditEventListResponse{}, fmt.Errorf("loganalyzer: scan audit event: %w", err)
		}
		out.Data = append(out.Data, e)
	}
	return out, rows.Err()
}

// auditEventWhere builds the tenant-scoped WHERE clause for an
// audit-event filter. Arguments are positional, in order.
func auditEventWhere(tenant string, f AuditEventFilter) (string, []any) {
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	add := func(cond string, v any) {
		args = append(args, v)
		where += fmt.Sprintf(" AND %s = $%d", cond, len(args))
	}
	if f.ActorID != "" {
		add("actor_id", f.ActorID)
	}
	if f.Domain != "" {
		add("domain", f.Domain)
	}
	if f.Action != "" {
		add("action", f.Action)
	}
	if f.ResourceID != "" {
		add("resource_id", f.ResourceID)
	}
	if f.From != nil {
		args = append(args, *f.From)
		where += fmt.Sprintf(" AND occurred_at >= $%d", len(args))
	}
	if f.To != nil {
		args = append(args, *f.To)
		where += fmt.Sprintf(" AND occurred_at <= $%d", len(args))
	}
	return where, args
}

// GetAuditEvent reads one audit event of the session tenant.
func (s *Service) GetAuditEvent(ctx context.Context, auth *identity.AuthContext, id string) (*AuditEvent, error) {
	tenant, err := requirePermission(auth, permAuditRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("audit event id is not a valid UUID")
	}
	e, err := scanAuditEvent(s.db.Pool().QueryRow(ctx,
		`SELECT `+auditEventColumns+`
		 FROM audit_events WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Audit event")
		}
		return nil, fmt.Errorf("loganalyzer: find audit event: %w", err)
	}
	return &e, nil
}

// RecordAuditEvent persists one audit event for the platform.
// This is an internal call for the platform and other domains,
// not an HTTP endpoint: clients never write audit rows. The
// caller supplies the tenant; there is no session to resolve.
func (s *Service) RecordAuditEvent(ctx context.Context, tenant string, e AuditEvent) (*AuditEvent, error) {
	if strings.TrimSpace(tenant) == "" || !validUUID(tenant) {
		return nil, errValidation("tenant_id is not a valid UUID")
	}
	if strings.TrimSpace(e.Domain) == "" || len(e.Domain) > 64 {
		return nil, errValidation("domain is required and at most 64 characters")
	}
	if strings.TrimSpace(e.Action) == "" || len(e.Action) > 128 {
		return nil, errValidation("action is required and at most 128 characters")
	}
	if e.ActorType == "" {
		e.ActorType = "user"
	}
	switch e.ActorType {
	case "user", "system", "support":
	default:
		return nil, errValidation("actor_type is invalid")
	}
	if e.ActorID != nil && *e.ActorID != "" && !validUUID(*e.ActorID) {
		return nil, errValidation("actor_id is not a valid UUID")
	}
	if e.ResourceID != nil && *e.ResourceID != "" && !validUUID(*e.ResourceID) {
		return nil, errValidation("resource_id is not a valid UUID")
	}
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return nil, errValidation("details is not valid JSON")
	}
	var created AuditEvent
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanAuditEvent(tx.QueryRow(ctx,
			`INSERT INTO audit_events (tenant_id, domain, action, actor_id, actor_type,
				resource_type, resource_id, workflow, details)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			 RETURNING `+auditEventColumns,
			tenant, strings.TrimSpace(e.Domain), strings.TrimSpace(e.Action),
			nullableString(e.ActorID), e.ActorType, nullableString(e.ResourceType),
			nullableString(e.ResourceID), nullableString(e.Workflow), detailsJSON))
		if err != nil {
			return fmt.Errorf("loganalyzer: record audit event: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func nullableString(s *string) any {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return *s
}

// ---- application logs ----

// SearchLogs searches application log entries of the session
// tenant, newest first, filtered by severity, module, time
// range, correlation ID, and free text over the message.
func (s *Service) SearchLogs(ctx context.Context, auth *identity.AuthContext, f LogFilter, page, pageSize int) (AppLogEntryListResponse, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return AppLogEntryListResponse{}, err
	}
	if err := validateRange(f.From, f.To); err != nil {
		return AppLogEntryListResponse{}, err
	}
	if f.Severity != "" && !validSeverity(f.Severity) {
		return AppLogEntryListResponse{}, errValidation("severity is invalid")
	}
	return s.searchLogs(ctx, tenant, f, page, pageSize)
}

func (s *Service) searchLogs(ctx context.Context, tenant string, f LogFilter, page, pageSize int) (AppLogEntryListResponse, error) {
	where, args := logWhere(tenant, f)
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM app_log_entries `+where, args...).Scan(&total); err != nil {
		return AppLogEntryListResponse{}, fmt.Errorf("loganalyzer: count log entries: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+appLogColumns+` FROM app_log_entries `+where+`
		 ORDER BY occurred_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)),
		args...)
	if err != nil {
		return AppLogEntryListResponse{}, fmt.Errorf("loganalyzer: search log entries: %w", err)
	}
	defer rows.Close()
	out := AppLogEntryListResponse{Data: []AppLogEntry{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		e, err := scanAppLogEntry(rows)
		if err != nil {
			return AppLogEntryListResponse{}, fmt.Errorf("loganalyzer: scan log entry: %w", err)
		}
		out.Data = append(out.Data, e)
	}
	return out, rows.Err()
}

// logWhere builds the tenant-scoped WHERE clause for a log
// filter. Free text matches the message case-insensitively.
func logWhere(tenant string, f LogFilter) (string, []any) {
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if f.Severity != "" {
		args = append(args, f.Severity)
		where += fmt.Sprintf(" AND severity = $%d", len(args))
	}
	if f.Module != "" {
		args = append(args, f.Module)
		where += fmt.Sprintf(" AND module = $%d", len(args))
	}
	if f.CorrelationID != "" {
		args = append(args, f.CorrelationID)
		where += fmt.Sprintf(" AND correlation_id = $%d", len(args))
	}
	if f.Query != "" {
		args = append(args, "%"+f.Query+"%")
		where += fmt.Sprintf(" AND message ILIKE $%d", len(args))
	}
	if f.From != nil {
		args = append(args, *f.From)
		where += fmt.Sprintf(" AND occurred_at >= $%d", len(args))
	}
	if f.To != nil {
		args = append(args, *f.To)
		where += fmt.Sprintf(" AND occurred_at <= $%d", len(args))
	}
	return where, args
}

// GetLogEntry reads one application log entry of the session tenant.
func (s *Service) GetLogEntry(ctx context.Context, auth *identity.AuthContext, id string) (*AppLogEntry, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("log entry id is not a valid UUID")
	}
	e, err := scanAppLogEntry(s.db.Pool().QueryRow(ctx,
		`SELECT `+appLogColumns+`
		 FROM app_log_entries WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Application log entry")
		}
		return nil, fmt.Errorf("loganalyzer: find log entry: %w", err)
	}
	return &e, nil
}

// ---- error groups ----

// ListErrorGroups lists the derived error groups of the session
// tenant, most recently seen first. An optional module filter
// narrows the list.
func (s *Service) ListErrorGroups(ctx context.Context, auth *identity.AuthContext, module string, page, pageSize int) (ErrorGroupListResponse, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return ErrorGroupListResponse{}, err
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if module != "" {
		args = append(args, module)
		where += fmt.Sprintf(" AND module = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM audit_error_groups `+where, args...).Scan(&total); err != nil {
		return ErrorGroupListResponse{}, fmt.Errorf("loganalyzer: count error groups: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+errorGroupColumns+` FROM audit_error_groups `+where+`
		 ORDER BY last_seen DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)),
		args...)
	if err != nil {
		return ErrorGroupListResponse{}, fmt.Errorf("loganalyzer: list error groups: %w", err)
	}
	defer rows.Close()
	out := ErrorGroupListResponse{Data: []ErrorGroup{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		g, err := scanErrorGroup(rows)
		if err != nil {
			return ErrorGroupListResponse{}, fmt.Errorf("loganalyzer: scan error group: %w", err)
		}
		out.Data = append(out.Data, g)
	}
	return out, rows.Err()
}

// GetErrorGroup reads one error group of the session tenant.
func (s *Service) GetErrorGroup(ctx context.Context, auth *identity.AuthContext, id string) (*ErrorGroup, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("error group id is not a valid UUID")
	}
	g, err := scanErrorGroup(s.db.Pool().QueryRow(ctx,
		`SELECT `+errorGroupColumns+`
		 FROM audit_error_groups WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Error group")
		}
		return nil, fmt.Errorf("loganalyzer: find error group: %w", err)
	}
	return &g, nil
}

// RefreshErrorGroups recomputes the tenant's error groups from
// its error log entries (severity error with an error code),
// grouped by module and error code with a count and first and
// last seen. Groups with no remaining error entries disappear.
// The platform log writer calls this after persisting error
// entries; it is not an HTTP operation. It needs the manage
// permission because it rewrites the derived table.
func (s *Service) RefreshErrorGroups(ctx context.Context, auth *identity.AuthContext) (int, error) {
	tenant, err := requirePermission(auth, permLogManage)
	if err != nil {
		return 0, err
	}
	var count int
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`DELETE FROM audit_error_groups WHERE tenant_id = $1`, tenant); err != nil {
			return fmt.Errorf("loganalyzer: clear error groups: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO audit_error_groups
				(tenant_id, module, error_code, message, occurrence_count,
				 first_seen, last_seen, sample_correlation_id)
			 SELECT tenant_id, module, error_code,
				(array_agg(message ORDER BY occurred_at DESC))[1],
				count(*),
				min(occurred_at), max(occurred_at),
				(array_agg(correlation_id ORDER BY occurred_at DESC))[1]
			 FROM app_log_entries
			 WHERE tenant_id = $1 AND severity = 'error' AND error_code IS NOT NULL
			 GROUP BY tenant_id, module, error_code`,
			tenant); err != nil {
			return fmt.Errorf("loganalyzer: rebuild error groups: %w", err)
		}
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM audit_error_groups WHERE tenant_id = $1`, tenant).Scan(&count); err != nil {
			return fmt.Errorf("loganalyzer: count error groups: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

// ---- correlation trace ----

// GetCorrelationTrace returns the ordered entries for one
// correlation ID across application logs and audit events of the
// session tenant. A correlation ID with no entry in either table
// is a 404, so an unknown id cannot be told apart from another
// tenant's id.
func (s *Service) GetCorrelationTrace(ctx context.Context, auth *identity.AuthContext, correlationID string) (*CorrelationTrace, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(correlationID) == "" || len(correlationID) > 128 {
		return nil, errValidation("correlation id is required and at most 128 characters")
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+appLogColumns+`
		 FROM app_log_entries
		 WHERE tenant_id = $1 AND correlation_id = $2
		 ORDER BY occurred_at ASC, id ASC`, tenant, correlationID)
	if err != nil {
		return nil, fmt.Errorf("loganalyzer: trace log entries: %w", err)
	}
	trace := &CorrelationTrace{CorrelationID: correlationID, TenantID: &tenant,
		LogEntries: []AppLogEntry{}, AuditEvents: []AuditEvent{}}
	for rows.Next() {
		e, err := scanAppLogEntry(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("loganalyzer: scan trace log entry: %w", err)
		}
		trace.LogEntries = append(trace.LogEntries, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("loganalyzer: trace log entries: %w", err)
	}
	rows.Close()
	evRows, err := s.db.Pool().Query(ctx,
		`SELECT `+auditEventColumns+`
		 FROM audit_events
		 WHERE tenant_id = $1 AND details->>'correlation_id' = $2
		 ORDER BY occurred_at ASC, id ASC`, tenant, correlationID)
	if err != nil {
		return nil, fmt.Errorf("loganalyzer: trace audit events: %w", err)
	}
	defer evRows.Close()
	for evRows.Next() {
		e, err := scanAuditEvent(evRows)
		if err != nil {
			return nil, fmt.Errorf("loganalyzer: scan trace audit event: %w", err)
		}
		trace.AuditEvents = append(trace.AuditEvents, e)
	}
	if err := evRows.Err(); err != nil {
		return nil, fmt.Errorf("loganalyzer: trace audit events: %w", err)
	}
	if len(trace.LogEntries) == 0 && len(trace.AuditEvents) == 0 {
		return nil, errNotFound("Correlation trace")
	}
	return trace, nil
}

// ---- saved searches ----

// savedSearchQueryKeys are the filter names a saved search may
// hold. Anything else is rejected at the boundary so a stored
// query can never smuggle an unexpected filter into execution.
var savedSearchQueryKeys = map[string]bool{
	"from": true, "to": true, "severity": true, "module": true,
	"correlation_id": true, "q": true,
	"domain": true, "action": true, "actor_id": true, "resource_id": true,
}

// validateSavedSearchQuery checks a stored query object: only
// known keys, string values only, a valid severity, and
// parseable time bounds.
func validateSavedSearchQuery(query map[string]any) error {
	if query == nil {
		return errValidation("query is required")
	}
	for k, v := range query {
		if !savedSearchQueryKeys[k] {
			return errValidation("query key " + k + " is not supported")
		}
		s, ok := v.(string)
		if !ok {
			return errValidation("query value for " + k + " must be a string")
		}
		switch k {
		case "severity":
			if s != "" && !validSeverity(s) {
				return errValidation("query severity is invalid")
			}
		case "from", "to":
			if _, err := parseFilterTime(s); err != nil {
				return err
			}
		}
	}
	from, _ := parseFilterTime(queryString(query, "from"))
	to, _ := parseFilterTime(queryString(query, "to"))
	return validateRange(from, to)
}

func queryString(query map[string]any, key string) string {
	if v, ok := query[key].(string); ok {
		return v
	}
	return ""
}

// logFilterFromQuery turns a validated saved-search query into
// the log filter it executes with. Audit-only keys (domain,
// action, actor_id, resource_id) have no log meaning and are
// ignored on execution.
func logFilterFromQuery(query map[string]any) (LogFilter, error) {
	var f LogFilter
	var err error
	if f.From, err = parseFilterTime(queryString(query, "from")); err != nil {
		return f, err
	}
	if f.To, err = parseFilterTime(queryString(query, "to")); err != nil {
		return f, err
	}
	f.Severity = queryString(query, "severity")
	f.Module = queryString(query, "module")
	f.CorrelationID = queryString(query, "correlation_id")
	f.Query = queryString(query, "q")
	return f, nil
}

// ListSavedSearches lists the session tenant's saved searches,
// newest first.
func (s *Service) ListSavedSearches(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (SavedSearchListResponse, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return SavedSearchListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM audit_saved_searches WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return SavedSearchListResponse{}, fmt.Errorf("loganalyzer: count saved searches: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+savedSearchColumns+`
		 FROM audit_saved_searches WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return SavedSearchListResponse{}, fmt.Errorf("loganalyzer: list saved searches: %w", err)
	}
	defer rows.Close()
	out := SavedSearchListResponse{Data: []SavedSearch{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		sv, err := scanSavedSearch(rows)
		if err != nil {
			return SavedSearchListResponse{}, fmt.Errorf("loganalyzer: scan saved search: %w", err)
		}
		out.Data = append(out.Data, sv)
	}
	return out, rows.Err()
}

// GetSavedSearch reads one saved search of the session tenant.
func (s *Service) GetSavedSearch(ctx context.Context, auth *identity.AuthContext, id string) (*SavedSearch, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("saved search id is not a valid UUID")
	}
	sv, err := scanSavedSearch(s.db.Pool().QueryRow(ctx,
		`SELECT `+savedSearchColumns+`
		 FROM audit_saved_searches WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Saved search")
		}
		return nil, fmt.Errorf("loganalyzer: find saved search: %w", err)
	}
	return &sv, nil
}

// CreateSavedSearch saves a named log-analyzer search for the
// calling user. The owner is always the session user, never a
// client-supplied field.
func (s *Service) CreateSavedSearch(ctx context.Context, auth *identity.AuthContext, req SavedSearchCreateRequest) (*SavedSearch, error) {
	tenant, err := requirePermission(auth, permLogManage)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 128 {
		return nil, errValidation("name is required and at most 128 characters")
	}
	if err := validateSavedSearchQuery(req.Query); err != nil {
		return nil, err
	}
	queryJSON, err := json.Marshal(req.Query)
	if err != nil {
		return nil, errValidation("query is not valid JSON")
	}
	var created SavedSearch
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanSavedSearch(tx.QueryRow(ctx,
			`INSERT INTO audit_saved_searches (tenant_id, owner_id, name, query)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+savedSearchColumns,
			tenant, auth.User.ID, name, queryJSON))
		if err != nil {
			return fmt.Errorf("loganalyzer: create saved search: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateSavedSearch updates a saved search. Only name and query
// may change; owner and tenant never do.
func (s *Service) UpdateSavedSearch(ctx context.Context, auth *identity.AuthContext, id string, req SavedSearchUpdateRequest) (*SavedSearch, error) {
	tenant, err := requirePermission(auth, permLogManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("saved search id is not a valid UUID")
	}
	if req.Name != nil && (strings.TrimSpace(*req.Name) == "" || len(strings.TrimSpace(*req.Name)) > 128) {
		return nil, errValidation("name must not be empty and at most 128 characters")
	}
	if req.Query != nil {
		if err := validateSavedSearchQuery(req.Query); err != nil {
			return nil, err
		}
	}
	var updated SavedSearch
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		cur, err := scanSavedSearch(tx.QueryRow(ctx,
			`SELECT `+savedSearchColumns+`
			 FROM audit_saved_searches WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Saved search")
			}
			return fmt.Errorf("loganalyzer: find saved search: %w", err)
		}
		name := cur.Name
		if req.Name != nil {
			name = strings.TrimSpace(*req.Name)
		}
		query := cur.Query
		if req.Query != nil {
			query = req.Query
		}
		queryJSON, err := json.Marshal(query)
		if err != nil {
			return errValidation("query is not valid JSON")
		}
		row, err := scanSavedSearch(tx.QueryRow(ctx,
			`UPDATE audit_saved_searches
			 SET name = $3, query = $4, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+savedSearchColumns,
			tenant, id, name, queryJSON))
		if err != nil {
			return fmt.Errorf("loganalyzer: update saved search: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteSavedSearch deletes a saved search of the session tenant
// and returns the deleted row, per the contract's 200 shape.
func (s *Service) DeleteSavedSearch(ctx context.Context, auth *identity.AuthContext, id string) (*SavedSearch, error) {
	tenant, err := requirePermission(auth, permLogManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("saved search id is not a valid UUID")
	}
	var deleted SavedSearch
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanSavedSearch(tx.QueryRow(ctx,
			`DELETE FROM audit_saved_searches
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+savedSearchColumns, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Saved search")
			}
			return fmt.Errorf("loganalyzer: delete saved search: %w", err)
		}
		deleted = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &deleted, nil
}

// ExecuteSavedSearch runs a saved search: it loads the stored
// filters and searches the session tenant's application logs
// with them. There is no separate execute route in the contract;
// the UI executes a saved search by applying its filters to the
// log search, and this method is that execution.
func (s *Service) ExecuteSavedSearch(ctx context.Context, auth *identity.AuthContext, id string, page, pageSize int) (AppLogEntryListResponse, error) {
	tenant, err := requirePermission(auth, permLogRead)
	if err != nil {
		return AppLogEntryListResponse{}, err
	}
	sv, err := s.GetSavedSearch(ctx, auth, id)
	if err != nil {
		return AppLogEntryListResponse{}, err
	}
	f, err := logFilterFromQuery(sv.Query)
	if err != nil {
		return AppLogEntryListResponse{}, err
	}
	if err := validateRange(f.From, f.To); err != nil {
		return AppLogEntryListResponse{}, err
	}
	if f.Severity != "" && !validSeverity(f.Severity) {
		return AppLogEntryListResponse{}, errValidation("severity is invalid")
	}
	return s.searchLogs(ctx, tenant, f, page, pageSize)
}

// ---- safe exports ----

// CreateExport builds a safe CSV export for the session tenant
// and records the export in the audit trail in the same
// transaction. The CSV is generated synchronously from the
// tenant-scoped rows matching the requested filters, redacted,
// and held in memory for download; the job row itself stores no
// row content and no filters. Only CSV is supported.
func (s *Service) CreateExport(ctx context.Context, auth *identity.AuthContext, req AuditExportJobCreateRequest) (*AuditExportJob, error) {
	tenant, err := requirePermission(auth, permExportManage)
	if err != nil {
		return nil, err
	}
	switch req.Scope {
	case "audit_events", "app_logs":
	default:
		return nil, errValidation("scope must be audit_events or app_logs")
	}
	format := req.Format
	if format == "" {
		format = "csv"
	}
	if format != "csv" {
		return nil, errValidation("format must be csv")
	}
	auditFilter, logFilter, err := exportFilters(req.Filters)
	if err != nil {
		return nil, err
	}
	var csvBytes []byte
	var count int
	switch req.Scope {
	case "audit_events":
		events, err := s.listAuditEventsForExport(ctx, tenant, auditFilter)
		if err != nil {
			return nil, err
		}
		csvBytes, err = auditEventCSV(events)
		if err != nil {
			return nil, fmt.Errorf("loganalyzer: render audit export: %w", err)
		}
		count = len(events)
	default:
		entries, err := s.listLogsForExport(ctx, tenant, logFilter)
		if err != nil {
			return nil, err
		}
		csvBytes, err = appLogCSV(entries)
		if err != nil {
			return nil, fmt.Errorf("loganalyzer: render log export: %w", err)
		}
		count = len(entries)
	}
	var created AuditExportJob
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanExportJob(tx.QueryRow(ctx,
			`INSERT INTO audit_export_jobs (tenant_id, scope, format, status, record_count)
			 VALUES ($1, $2, 'csv', 'succeeded', $3)
			 RETURNING `+exportJobColumns,
			tenant, req.Scope, count))
		if err != nil {
			return fmt.Errorf("loganalyzer: create export job: %w", err)
		}
		created = row
		download := "/api/v1/audit/exports/" + created.ID + "/download"
		if _, err := tx.Exec(ctx,
			`UPDATE audit_export_jobs SET download_url = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, created.ID, download); err != nil {
			return fmt.Errorf("loganalyzer: set export download url: %w", err)
		}
		created.DownloadURL = &download
		detailsJSON, _ := json.Marshal(map[string]any{
			"scope": req.Scope, "format": "csv", "record_count": count,
			"export_id": created.ID,
		})
		if _, err := tx.Exec(ctx,
			`INSERT INTO audit_events (tenant_id, domain, action, actor_id, actor_type, details)
			 VALUES ($1, 'audit', 'audit.export.requested', $2, 'user', $3)`,
			tenant, nullableString(&auth.User.ID), detailsJSON); err != nil {
			return fmt.Errorf("loganalyzer: record export in audit trail: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.exports[created.ID] = csvBytes
	s.mu.Unlock()
	return &created, nil
}

// exportFilters parses the free-form filters object of an export
// request into the audit-event and log filters it can express.
// Unknown keys are rejected so an export cannot silently ignore
// a filter the caller thought was applied.
func exportFilters(filters map[string]any) (AuditEventFilter, LogFilter, error) {
	var af AuditEventFilter
	var lf LogFilter
	for k, v := range filters {
		s, ok := v.(string)
		if !ok {
			return af, lf, errValidation("export filter " + k + " must be a string")
		}
		switch k {
		case "from", "to":
			t, err := parseFilterTime(s)
			if err != nil {
				return af, lf, err
			}
			if k == "from" {
				af.From, lf.From = t, t
			} else {
				af.To, lf.To = t, t
			}
		case "domain":
			af.Domain = s
		case "action":
			af.Action = s
		case "actor_id":
			if s != "" && !validUUID(s) {
				return af, lf, errValidation("actor_id is not a valid UUID")
			}
			af.ActorID = s
		case "resource_id":
			if s != "" && !validUUID(s) {
				return af, lf, errValidation("resource_id is not a valid UUID")
			}
			af.ResourceID = s
		case "severity":
			if s != "" && !validSeverity(s) {
				return af, lf, errValidation("severity is invalid")
			}
			lf.Severity = s
		case "module":
			lf.Module = s
		case "correlation_id":
			lf.CorrelationID = s
		case "q":
			lf.Query = s
		default:
			return af, lf, errValidation("export filter " + k + " is not supported")
		}
	}
	if err := validateRange(af.From, af.To); err != nil {
		return af, lf, err
	}
	return af, lf, nil
}

func (s *Service) listAuditEventsForExport(ctx context.Context, tenant string, f AuditEventFilter) ([]AuditEvent, error) {
	where, args := auditEventWhere(tenant, f)
	args = append(args, maxExportRows)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+auditEventColumns+` FROM audit_events `+where+`
		 ORDER BY occurred_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("loganalyzer: export audit events: %w", err)
	}
	defer rows.Close()
	out := []AuditEvent{}
	for rows.Next() {
		e, err := scanAuditEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("loganalyzer: scan export audit event: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Service) listLogsForExport(ctx context.Context, tenant string, f LogFilter) ([]AppLogEntry, error) {
	where, args := logWhere(tenant, f)
	args = append(args, maxExportRows)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+appLogColumns+` FROM app_log_entries `+where+`
		 ORDER BY occurred_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("loganalyzer: export log entries: %w", err)
	}
	defer rows.Close()
	out := []AppLogEntry{}
	for rows.Next() {
		e, err := scanAppLogEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("loganalyzer: scan export log entry: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// GetExport reads one export job of the session tenant.
func (s *Service) GetExport(ctx context.Context, auth *identity.AuthContext, id string) (*AuditExportJob, error) {
	tenant, err := requirePermission(auth, permAuditRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("export id is not a valid UUID")
	}
	j, err := scanExportJob(s.db.Pool().QueryRow(ctx,
		`SELECT `+exportJobColumns+`
		 FROM audit_export_jobs WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Audit export job")
		}
		return nil, fmt.Errorf("loganalyzer: find export job: %w", err)
	}
	return &j, nil
}

// DownloadExport returns the CSV bytes of a succeeded export job
// of the session tenant. Bytes are held in memory since creation;
// after a process restart they are gone and the download is a
// 404, while the job row and its audit-trail record remain.
func (s *Service) DownloadExport(ctx context.Context, auth *identity.AuthContext, id string) ([]byte, error) {
	job, err := s.GetExport(ctx, auth, id)
	if err != nil {
		return nil, err
	}
	if job.Status != "succeeded" {
		return nil, errNotFound("Audit export job")
	}
	s.mu.RLock()
	data, ok := s.exports[id]
	s.mu.RUnlock()
	if !ok {
		return nil, errNotFound("Audit export job")
	}
	return data, nil
}
