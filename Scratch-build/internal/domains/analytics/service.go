// Service is the analytics domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant resolution comes from the
// authenticated session, never from a request field (ADR-011):
// every method takes the identity AuthContext and derives the
// tenant from its active membership. Permissions resolve from the
// membership stored server-side.
//
// Analytics is an event sink: it consumes domain events and
// publishes only its own lifecycle events,
// analytics.report.generated and analytics.export.completed.
// Persist-then-deliver (ADR-006): each of those events is written
// to the outbox in the same transaction as the run or export
// completion it describes, through TenantTxWithSetting.
//
// Dashboard summaries are derived read models computed from the
// domain tables at read time, tenant-scoped, with no reporting
// views in the schema yet: the contract README says summaries are
// derived from domain events and reporting views, but migration
// 0018 creates no views and no view exists in this phase, so the
// only reconcilable source is the underlying records themselves.
// The queries below are read-only aggregates over those records;
// a reporting-view layer is a coordinator follow-up, not a reason
// to return unreconciled numbers.
//
// Cross-tenant ids are 404, never 403, so tenant membership
// cannot be probed. Unauthenticated callers get 401; callers
// without the contract permission get 403.
package analytics

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions enforced here, per the OpenAPI contract and
// PRODUCT_SCOPE section 4.3.
const (
	permDashboardRead = "analytics.dashboard.read"
	permReportsRead   = "analytics.reports.read"
	permReportManage  = "analytics.report.manage"
	permMetricsRead   = "analytics.metrics.read"
)

// Event types, per api/events (ADR-014 dotted form).
const (
	eventReportGenerated = "analytics.report.generated"
	eventExportCompleted = "analytics.export.completed"
)

// Scopes for report definitions, per migration 0018.
var reportScopes = map[string]bool{
	"enrollment": true, "attendance": true, "academic": true,
	"finance": true, "hostel": true, "operational": true,
}

// Export scopes add audit; report scopes do not include it.
var exportScopes = map[string]bool{
	"enrollment": true, "attendance": true, "academic": true,
	"finance": true, "hostel": true, "audit": true, "operational": true,
}

const (
	runQueued    = "queued"
	runRunning   = "running"
	runSucceeded = "succeeded"
	runFailed    = "failed"
)

// Service owns analytics persistence and rules.
type Service struct {
	db     *database.DB
	outbox *database.PostgresOutbox
	auth   *identity.Service

	mu      sync.Mutex
	exports map[string]storedExport
}

// storedExport holds the CSV bytes of a completed export job.
// There is no object storage in this phase, so the bytes live in
// memory keyed by export id; a process restart makes the download
// return 404, which the contract names as the stale-link outcome.
type storedExport struct {
	tenantID string
	csv      []byte
}

// NewService returns a Service bound to db. auth resolves sessions
// and verifies CSRF tokens for the handlers; db must already have
// migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), auth: auth, exports: map[string]storedExport{}}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

func errAnalytics(code string, status int, message string) error {
	return apperrors.New("analytics", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errAnalytics("analytics.not_found", 404, what+" was not found.")
}

func errValidation(message string) error {
	return errAnalytics("analytics.validation_failed", 400, message)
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

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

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

func paginate(page, pageSize, total int) identity.PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return identity.PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

func appendEvent(ctx context.Context, outbox *database.PostgresOutbox, tx pgx.Tx, eventType, tenant, correlationID string, data map[string]any) error {
	return outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

// ---- report filters ----

// reportFilters is the validated form of a report's filters jsonb.
// Only these keys are accepted; values are strings. Unknown keys
// or non-string values are a 400, so a typo cannot silently
// change what a report covers.
type reportFilters struct {
	AcademicYearID string
	Status         string
	StudentID      string
	FromDate       string
	ToDate         string
}

func parseFilters(raw map[string]any) (reportFilters, error) {
	var f reportFilters
	for k, v := range raw {
		s, ok := v.(string)
		if !ok {
			return f, errValidation("filters." + k + " must be a string")
		}
		switch k {
		case "academic_year_id":
			if !validUUID(s) {
				return f, errValidation("filters.academic_year_id is not a valid UUID")
			}
			f.AcademicYearID = s
		case "status":
			if strings.TrimSpace(s) == "" {
				return f, errValidation("filters.status must not be empty")
			}
			f.Status = s
		case "student_id":
			if !validUUID(s) {
				return f, errValidation("filters.student_id is not a valid UUID")
			}
			f.StudentID = s
		case "from_date":
			if !validDate(s) {
				return f, errValidation("filters.from_date must be a YYYY-MM-DD date")
			}
			f.FromDate = s
		case "to_date":
			if !validDate(s) {
				return f, errValidation("filters.to_date must be a YYYY-MM-DD date")
			}
			f.ToDate = s
		default:
			return f, errValidation("filters." + k + " is not a supported filter")
		}
	}
	if f.FromDate != "" && f.ToDate != "" && f.FromDate > f.ToDate {
		return f, errValidation("filters.from_date must not be after filters.to_date")
	}
	return f, nil
}

func filtersJSON(f map[string]any) ([]byte, error) {
	if f == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(f)
}

// nextRunAt computes the first run time for a cadence when the
// caller does not name one.
func nextRunAt(cadence string, now time.Time) time.Time {
	switch cadence {
	case "daily":
		return now.Add(24 * time.Hour)
	case "weekly":
		return now.Add(7 * 24 * time.Hour)
	case "monthly":
		return now.AddDate(0, 1, 0)
	default:
		return now.Add(24 * time.Hour)
	}
}

func validCadence(c string) bool {
	return c == "daily" || c == "weekly" || c == "monthly"
}

// ---- report definitions ----

const reportColumns = `id::text, tenant_id::text, name, scope, format,
	filters, created_by::text, created_at, updated_at`

func scanReport(row pgx.Row) (ReportDefinition, error) {
	var r ReportDefinition
	var filters []byte
	var createdBy *string
	err := row.Scan(&r.ID, &r.TenantID, &r.Name, &r.Scope, &r.Format,
		&filters, &createdBy, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return r, err
	}
	r.CreatedBy = createdBy
	if len(filters) == 0 {
		r.Filters = map[string]any{}
	} else if err := json.Unmarshal(filters, &r.Filters); err != nil {
		return r, err
	}
	if r.Filters == nil {
		r.Filters = map[string]any{}
	}
	return r, nil
}

func validateReportCreate(req ReportDefinitionCreateRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return errValidation("name is required")
	}
	if len(req.Name) > 128 {
		return errValidation("name must be at most 128 characters")
	}
	if !reportScopes[req.Scope] {
		return errValidation("scope is invalid")
	}
	if req.Format != "" && req.Format != "csv" && req.Format != "json" {
		return errValidation("format is invalid")
	}
	if _, err := parseFilters(req.Filters); err != nil {
		return err
	}
	return nil
}

// CreateReport creates a saved report definition.
func (s *Service) CreateReport(ctx context.Context, auth *identity.AuthContext, req ReportDefinitionCreateRequest) (*ReportDefinition, error) {
	tenant, err := requirePermission(auth, permReportManage)
	if err != nil {
		return nil, err
	}
	if err := validateReportCreate(req); err != nil {
		return nil, err
	}
	format := req.Format
	if format == "" {
		format = "csv"
	}
	filters, err := filtersJSON(req.Filters)
	if err != nil {
		return nil, errValidation("filters are invalid")
	}
	var createdBy any
	if auth.User.ID != "" {
		createdBy = auth.User.ID
	}
	var created ReportDefinition
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanReport(tx.QueryRow(ctx,
			`INSERT INTO analytics_report_definitions (tenant_id, name, scope, format, filters, created_by)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+reportColumns,
			tenant, strings.TrimSpace(req.Name), req.Scope, format, filters, createdBy))
		if err != nil {
			return fmt.Errorf("analytics: create report: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListReports lists report definitions of the session tenant, newest first.
func (s *Service) ListReports(ctx context.Context, auth *identity.AuthContext, scope string, page, pageSize int) (ReportDefinitionListResponse, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return ReportDefinitionListResponse{}, err
	}
	if scope != "" && !reportScopes[scope] {
		return ReportDefinitionListResponse{}, errValidation("scope is invalid")
	}
	where := `WHERE tenant_id = $1`
	args := []any{tenant}
	if scope != "" {
		where += ` AND scope = $2`
		args = append(args, scope)
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM analytics_report_definitions `+where, args...).Scan(&total); err != nil {
		return ReportDefinitionListResponse{}, fmt.Errorf("analytics: count reports: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+reportColumns+`
		 FROM analytics_report_definitions `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return ReportDefinitionListResponse{}, fmt.Errorf("analytics: list reports: %w", err)
	}
	defer rows.Close()
	out := ReportDefinitionListResponse{Data: []ReportDefinition{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanReport(rows)
		if err != nil {
			return ReportDefinitionListResponse{}, fmt.Errorf("analytics: scan report: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetReport reads one report definition of the session tenant.
func (s *Service) GetReport(ctx context.Context, auth *identity.AuthContext, id string) (*ReportDefinition, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("report id is not a valid UUID")
	}
	r, err := scanReport(s.db.Pool().QueryRow(ctx,
		`SELECT `+reportColumns+`
		 FROM analytics_report_definitions WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Report definition")
		}
		return nil, fmt.Errorf("analytics: find report: %w", err)
	}
	return &r, nil
}

// UpdateReport updates a report definition. Only allowlisted fields change.
func (s *Service) UpdateReport(ctx context.Context, auth *identity.AuthContext, id string, req ReportDefinitionUpdateRequest) (*ReportDefinition, error) {
	tenant, err := requirePermission(auth, permReportManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("report id is not a valid UUID")
	}
	if req.Name != nil {
		if strings.TrimSpace(*req.Name) == "" {
			return nil, errValidation("name must not be empty")
		}
		if len(*req.Name) > 128 {
			return nil, errValidation("name must be at most 128 characters")
		}
	}
	if req.Format != nil && *req.Format != "csv" && *req.Format != "json" {
		return nil, errValidation("format is invalid")
	}
	if req.Filters != nil {
		if _, err := parseFilters(req.Filters); err != nil {
			return nil, err
		}
	}
	var updated ReportDefinition
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		cur, err := scanReport(tx.QueryRow(ctx,
			`SELECT `+reportColumns+`
			 FROM analytics_report_definitions WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Report definition")
			}
			return fmt.Errorf("analytics: find report: %w", err)
		}
		name := cur.Name
		if req.Name != nil {
			name = strings.TrimSpace(*req.Name)
		}
		format := cur.Format
		if req.Format != nil {
			format = *req.Format
		}
		filters := cur.Filters
		if req.Filters != nil {
			filters = req.Filters
		}
		raw, err := filtersJSON(filters)
		if err != nil {
			return errValidation("filters are invalid")
		}
		row, err := scanReport(tx.QueryRow(ctx,
			`UPDATE analytics_report_definitions
			 SET name = $3, format = $4, filters = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+reportColumns,
			tenant, id, name, format, raw))
		if err != nil {
			return fmt.Errorf("analytics: update report: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- report runs ----

const runColumns = `id::text, tenant_id::text, report_id::text, status,
	row_count, error, started_at, finished_at, created_at`

func scanRun(row pgx.Row) (ReportRun, error) {
	var r ReportRun
	err := row.Scan(&r.ID, &r.TenantID, &r.ReportID, &r.Status,
		&r.RowCount, &r.Error, &r.StartedAt, &r.FinishedAt, &r.CreatedAt)
	return r, err
}

// RunReport runs one saved report definition. The contract calls
// the run asynchronous: it is created queued and the caller polls
// it. There is no background worker in this phase, so the service
// executes the run synchronously inside the request and returns
// the run already succeeded (or failed, with the reason recorded);
// the queued state is still created first, so polling the run id
// observes the same lifecycle. The completion update and the
// analytics.report.generated outbox event commit in one
// transaction (ADR-006).
func (s *Service) RunReport(ctx context.Context, auth *identity.AuthContext, reportID, correlationID string) (*ReportRun, error) {
	tenant, err := requirePermission(auth, permReportManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(reportID) {
		return nil, errValidation("report id is not a valid UUID")
	}
	var def ReportDefinition
	var run ReportRun
	started := time.Now().UTC()
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		d, err := scanReport(tx.QueryRow(ctx,
			`SELECT `+reportColumns+`
			 FROM analytics_report_definitions WHERE tenant_id = $1 AND id = $2`, tenant, reportID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Report definition")
			}
			return fmt.Errorf("analytics: find report: %w", err)
		}
		def = d
		r, err := scanRun(tx.QueryRow(ctx,
			`INSERT INTO analytics_report_runs (tenant_id, report_id, status, started_at)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+runColumns,
			tenant, reportID, runQueued, started))
		if err != nil {
			return fmt.Errorf("analytics: create run: %w", err)
		}
		run = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	filters, ferr := parseFilters(def.Filters)
	if ferr != nil {
		return s.failRun(ctx, tenant, run.ID, ferr.Error())
	}
	_, rows, rerr := s.reportRows(ctx, tenant, def.Scope, filters)
	if rerr != nil {
		return s.failRun(ctx, tenant, run.ID, "report query failed")
	}
	finished := time.Now().UTC()
	rowCount := len(rows)
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		r, err := scanRun(tx.QueryRow(ctx,
			`UPDATE analytics_report_runs
			 SET status = $3, row_count = $4, finished_at = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+runColumns,
			tenant, run.ID, runSucceeded, rowCount, finished))
		if err != nil {
			return fmt.Errorf("analytics: complete run: %w", err)
		}
		run = r
		return appendEvent(ctx, s.outbox, tx, eventReportGenerated, tenant, correlationID, map[string]any{
			"report_id": def.ID, "report_run_id": run.ID, "row_count": rowCount,
		})
	})
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// failRun records a failed run. No outbox event exists for a
// failed run: analytics.report.generated fires only on success.
func (s *Service) failRun(ctx context.Context, tenant, runID, message string) (*ReportRun, error) {
	if len(message) > 1024 {
		message = message[:1024]
	}
	finished := time.Now().UTC()
	var run ReportRun
	err := s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		r, err := scanRun(tx.QueryRow(ctx,
			`UPDATE analytics_report_runs
			 SET status = $3, error = $4, finished_at = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+runColumns,
			tenant, runID, runFailed, message, finished))
		if err != nil {
			return fmt.Errorf("analytics: fail run: %w", err)
		}
		run = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// GetReportRun reads one report run of the session tenant.
func (s *Service) GetReportRun(ctx context.Context, auth *identity.AuthContext, id string) (*ReportRun, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("report run id is not a valid UUID")
	}
	r, err := scanRun(s.db.Pool().QueryRow(ctx,
		`SELECT `+runColumns+`
		 FROM analytics_report_runs WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Report run")
		}
		return nil, fmt.Errorf("analytics: find run: %w", err)
	}
	return &r, nil
}

// ListReportRuns lists runs of one report definition, newest first.
func (s *Service) ListReportRuns(ctx context.Context, auth *identity.AuthContext, reportID string, page, pageSize int) (ReportRunListResponse, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return ReportRunListResponse{}, err
	}
	if !validUUID(reportID) {
		return ReportRunListResponse{}, errValidation("report id is not a valid UUID")
	}
	if _, err := s.GetReport(ctx, auth, reportID); err != nil {
		return ReportRunListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM analytics_report_runs WHERE tenant_id = $1 AND report_id = $2`,
		tenant, reportID).Scan(&total); err != nil {
		return ReportRunListResponse{}, fmt.Errorf("analytics: count runs: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+runColumns+`
		 FROM analytics_report_runs WHERE tenant_id = $1 AND report_id = $2
		 ORDER BY created_at DESC, id DESC LIMIT $3 OFFSET $4`,
		tenant, reportID, pageSize, (page-1)*pageSize)
	if err != nil {
		return ReportRunListResponse{}, fmt.Errorf("analytics: list runs: %w", err)
	}
	defer rows.Close()
	out := ReportRunListResponse{Data: []ReportRun{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return ReportRunListResponse{}, fmt.Errorf("analytics: scan run: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// ---- scheduled reports ----

const scheduledColumns = `id::text, tenant_id::text, report_id::text, name,
	cadence, is_active, next_run_at, recipients, created_at, updated_at`

func scanScheduled(row pgx.Row) (ScheduledReport, error) {
	var r ScheduledReport
	var recipients pgtype.Array[string]
	err := row.Scan(&r.ID, &r.TenantID, &r.ReportID, &r.Name,
		&r.Cadence, &r.IsActive, &r.NextRunAt, &recipients, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return r, err
	}
	r.Recipients = recipients.Elements
	if r.Recipients == nil {
		r.Recipients = []string{}
	}
	return r, nil
}

// CreateScheduledReport schedules a saved report definition.
func (s *Service) CreateScheduledReport(ctx context.Context, auth *identity.AuthContext, req ScheduledReportCreateRequest) (*ScheduledReport, error) {
	tenant, err := requirePermission(auth, permReportManage)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" {
		return nil, errValidation("name is required")
	}
	if len(req.Name) > 128 {
		return nil, errValidation("name must be at most 128 characters")
	}
	if !validCadence(req.Cadence) {
		return nil, errValidation("cadence is invalid")
	}
	if !validUUID(req.ReportID) {
		return nil, errValidation("report_id is not a valid UUID")
	}
	for _, id := range req.Recipients {
		if !validUUID(id) {
			return nil, errValidation("recipients must be user UUIDs")
		}
	}
	now := time.Now().UTC()
	nextRun := nextRunAt(req.Cadence, now)
	if req.NextRunAt != nil && strings.TrimSpace(*req.NextRunAt) != "" {
		t, err := time.Parse(time.RFC3339, *req.NextRunAt)
		if err != nil {
			return nil, errValidation("next_run_at must be RFC 3339")
		}
		nextRun = t.UTC()
	}
	recipients := req.Recipients
	if recipients == nil {
		recipients = []string{}
	}
	var created ScheduledReport
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var found int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM analytics_report_definitions WHERE tenant_id = $1 AND id = $2`,
			tenant, req.ReportID).Scan(&found); err != nil {
			return fmt.Errorf("analytics: check report: %w", err)
		}
		if found == 0 {
			return errNotFound("Report definition")
		}
		for _, id := range recipients {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE id = $1`, id).Scan(&n); err != nil {
				return fmt.Errorf("analytics: check recipient: %w", err)
			}
			if n == 0 {
				return errValidation("recipients must be existing users")
			}
		}
		row, err := scanScheduled(tx.QueryRow(ctx,
			`INSERT INTO analytics_scheduled_reports (tenant_id, report_id, name, cadence, next_run_at, recipients)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+scheduledColumns,
			tenant, req.ReportID, strings.TrimSpace(req.Name), req.Cadence, nextRun, recipients))
		if err != nil {
			return fmt.Errorf("analytics: create scheduled report: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// ListScheduledReports lists scheduled reports of the session tenant.
func (s *Service) ListScheduledReports(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (ScheduledReportListResponse, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return ScheduledReportListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM analytics_scheduled_reports WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return ScheduledReportListResponse{}, fmt.Errorf("analytics: count scheduled reports: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+scheduledColumns+`
		 FROM analytics_scheduled_reports WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return ScheduledReportListResponse{}, fmt.Errorf("analytics: list scheduled reports: %w", err)
	}
	defer rows.Close()
	out := ScheduledReportListResponse{Data: []ScheduledReport{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanScheduled(rows)
		if err != nil {
			return ScheduledReportListResponse{}, fmt.Errorf("analytics: scan scheduled report: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetScheduledReport reads one scheduled report of the session tenant.
func (s *Service) GetScheduledReport(ctx context.Context, auth *identity.AuthContext, id string) (*ScheduledReport, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("scheduled report id is not a valid UUID")
	}
	r, err := scanScheduled(s.db.Pool().QueryRow(ctx,
		`SELECT `+scheduledColumns+`
		 FROM analytics_scheduled_reports WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Scheduled report")
		}
		return nil, fmt.Errorf("analytics: find scheduled report: %w", err)
	}
	return &r, nil
}

// UpdateScheduledReport updates a scheduled report. Only
// allowlisted fields change; a cadence change on its own does not
// move next_run_at unless the caller names a new one.
func (s *Service) UpdateScheduledReport(ctx context.Context, auth *identity.AuthContext, id string, req ScheduledReportUpdateRequest) (*ScheduledReport, error) {
	tenant, err := requirePermission(auth, permReportManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("scheduled report id is not a valid UUID")
	}
	if req.Name != nil {
		if strings.TrimSpace(*req.Name) == "" {
			return nil, errValidation("name must not be empty")
		}
		if len(*req.Name) > 128 {
			return nil, errValidation("name must be at most 128 characters")
		}
	}
	if req.Cadence != nil && !validCadence(*req.Cadence) {
		return nil, errValidation("cadence is invalid")
	}
	var nextRun *time.Time
	if req.NextRunAt != nil {
		t, err := time.Parse(time.RFC3339, *req.NextRunAt)
		if err != nil {
			return nil, errValidation("next_run_at must be RFC 3339")
		}
		u := t.UTC()
		nextRun = &u
	}
	var updated ScheduledReport
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		cur, err := scanScheduled(tx.QueryRow(ctx,
			`SELECT `+scheduledColumns+`
			 FROM analytics_scheduled_reports WHERE tenant_id = $1 AND id = $2 FOR UPDATE`, tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Scheduled report")
			}
			return fmt.Errorf("analytics: find scheduled report: %w", err)
		}
		name := cur.Name
		if req.Name != nil {
			name = strings.TrimSpace(*req.Name)
		}
		cadence := cur.Cadence
		if req.Cadence != nil {
			cadence = *req.Cadence
		}
		isActive := cur.IsActive
		if req.IsActive != nil {
			isActive = *req.IsActive
		}
		next := cur.NextRunAt
		if nextRun != nil {
			next = *nextRun
		}
		row, err := scanScheduled(tx.QueryRow(ctx,
			`UPDATE analytics_scheduled_reports
			 SET name = $3, cadence = $4, is_active = $5, next_run_at = $6, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+scheduledColumns,
			tenant, id, name, cadence, isActive, next))
		if err != nil {
			return fmt.Errorf("analytics: update scheduled report: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// DeleteScheduledReport deletes a scheduled report of the session tenant.
func (s *Service) DeleteScheduledReport(ctx context.Context, auth *identity.AuthContext, id string) error {
	tenant, err := requirePermission(auth, permReportManage)
	if err != nil {
		return err
	}
	if !validUUID(id) {
		return errValidation("scheduled report id is not a valid UUID")
	}
	var deleted int64
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`DELETE FROM analytics_scheduled_reports WHERE tenant_id = $1 AND id = $2`, tenant, id)
		if err != nil {
			return fmt.Errorf("analytics: delete scheduled report: %w", err)
		}
		deleted = tag.RowsAffected()
		return nil
	})
	if err != nil {
		return err
	}
	if deleted == 0 {
		return errNotFound("Scheduled report")
	}
	return nil
}

// ---- exports ----

const exportColumns = `id::text, tenant_id::text, report_id::text, scope,
	format, status, download_url, file_size_bytes, created_at, updated_at`

func scanExport(row pgx.Row) (ExportJob, error) {
	var e ExportJob
	err := row.Scan(&e.ID, &e.TenantID, &e.ReportID, &e.Scope,
		&e.Format, &e.Status, &e.DownloadURL, &e.FileSizeBytes, &e.CreatedAt, &e.UpdatedAt)
	return e, err
}

func (s *Service) storeExport(tenant, id string, csvBytes []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exports[id] = storedExport{tenantID: tenant, csv: csvBytes}
}

func (s *Service) loadExport(tenant, id string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.exports[id]
	if !ok || e.tenantID != tenant {
		return nil, false
	}
	return e.csv, true
}

// CreateExport requests a CSV export. Like a report run, there is
// no background worker in this phase, so the export is generated
// synchronously and returned already succeeded; the queued state
// is still created first, so polling observes the same lifecycle.
// The completion update and the analytics.export.completed outbox
// event commit in one transaction (ADR-006). PDF is out of scope:
// any format other than csv is a 400.
func (s *Service) CreateExport(ctx context.Context, auth *identity.AuthContext, req ExportJobCreateRequest, correlationID string) (*ExportJob, error) {
	tenant, err := requirePermission(auth, permReportManage)
	if err != nil {
		return nil, err
	}
	if req.Format != "csv" {
		return nil, errValidation("format must be csv")
	}
	if !exportScopes[req.Scope] {
		return nil, errValidation("scope is invalid")
	}
	var report *ReportDefinition
	var filters reportFilters
	if req.ReportID != nil && strings.TrimSpace(*req.ReportID) != "" {
		if !validUUID(*req.ReportID) {
			return nil, errValidation("report_id is not a valid UUID")
		}
		r, err := scanReport(s.db.Pool().QueryRow(ctx,
			`SELECT `+reportColumns+`
			 FROM analytics_report_definitions WHERE tenant_id = $1 AND id = $2`, tenant, *req.ReportID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errNotFound("Report definition")
			}
			return nil, fmt.Errorf("analytics: find report: %w", err)
		}
		report = &r
		filters, err = parseFilters(r.Filters)
		if err != nil {
			return nil, err
		}
		if report.Scope != req.Scope {
			return nil, errValidation("scope does not match the report definition scope")
		}
	}
	var job ExportJob
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var reportID any
		if report != nil {
			reportID = report.ID
		}
		j, err := scanExport(tx.QueryRow(ctx,
			`INSERT INTO analytics_export_jobs (tenant_id, report_id, scope, format, status)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+exportColumns,
			tenant, reportID, req.Scope, "csv", runQueued))
		if err != nil {
			return fmt.Errorf("analytics: create export: %w", err)
		}
		job = j
		return nil
	})
	if err != nil {
		return nil, err
	}
	header, rows, rerr := s.reportRows(ctx, tenant, req.Scope, filters)
	if rerr != nil {
		return s.failExport(ctx, tenant, job.ID)
	}
	csvBytes, cerr := buildCSV(header, rows)
	if cerr != nil {
		return s.failExport(ctx, tenant, job.ID)
	}
	size := int64(len(csvBytes))
	downloadURL := "/api/v1/analytics/exports/" + job.ID + "/download"
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		j, err := scanExport(tx.QueryRow(ctx,
			`UPDATE analytics_export_jobs
			 SET status = $3, download_url = $4, file_size_bytes = $5, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+exportColumns,
			tenant, job.ID, runSucceeded, downloadURL, size))
		if err != nil {
			return fmt.Errorf("analytics: complete export: %w", err)
		}
		job = j
		data := map[string]any{"export_id": job.ID, "format": "csv", "scope": req.Scope}
		if report != nil {
			data["report_id"] = report.ID
		}
		return appendEvent(ctx, s.outbox, tx, eventExportCompleted, tenant, correlationID, data)
	})
	if err != nil {
		return nil, err
	}
	s.storeExport(tenant, job.ID, csvBytes)
	return &job, nil
}

// failExport records a failed export job. No outbox event exists
// for a failed export.
func (s *Service) failExport(ctx context.Context, tenant, jobID string) (*ExportJob, error) {
	var job ExportJob
	err := s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		j, err := scanExport(tx.QueryRow(ctx,
			`UPDATE analytics_export_jobs
			 SET status = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+exportColumns,
			tenant, jobID, runFailed))
		if err != nil {
			return fmt.Errorf("analytics: fail export: %w", err)
		}
		job = j
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &job, nil
}

// ListExports lists export jobs of the session tenant, most recent first.
func (s *Service) ListExports(ctx context.Context, auth *identity.AuthContext, status string, page, pageSize int) (ExportJobListResponse, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return ExportJobListResponse{}, err
	}
	if status != "" {
		switch status {
		case runQueued, runRunning, runSucceeded, runFailed:
		default:
			return ExportJobListResponse{}, errValidation("status is invalid")
		}
	}
	where := `WHERE tenant_id = $1`
	args := []any{tenant}
	if status != "" {
		where += ` AND status = $2`
		args = append(args, status)
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM analytics_export_jobs `+where, args...).Scan(&total); err != nil {
		return ExportJobListResponse{}, fmt.Errorf("analytics: count exports: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+exportColumns+`
		 FROM analytics_export_jobs `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return ExportJobListResponse{}, fmt.Errorf("analytics: list exports: %w", err)
	}
	defer rows.Close()
	out := ExportJobListResponse{Data: []ExportJob{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		e, err := scanExport(rows)
		if err != nil {
			return ExportJobListResponse{}, fmt.Errorf("analytics: scan export: %w", err)
		}
		out.Data = append(out.Data, e)
	}
	return out, rows.Err()
}

// GetExport reads one export job of the session tenant.
func (s *Service) GetExport(ctx context.Context, auth *identity.AuthContext, id string) (*ExportJob, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errValidation("export id is not a valid UUID")
	}
	e, err := scanExport(s.db.Pool().QueryRow(ctx,
		`SELECT `+exportColumns+`
		 FROM analytics_export_jobs WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Export job")
		}
		return nil, fmt.Errorf("analytics: find export: %w", err)
	}
	return &e, nil
}

// DownloadExport returns the CSV bytes of one completed export
// job. A job that has not succeeded, or whose bytes are gone
// (process restart), is a 404, the contract's stale-link outcome.
func (s *Service) DownloadExport(ctx context.Context, auth *identity.AuthContext, id string) ([]byte, error) {
	tenant, err := requirePermission(auth, permReportsRead)
	if err != nil {
		return nil, err
	}
	job, err := s.GetExport(ctx, auth, id)
	if err != nil {
		return nil, err
	}
	if job.Status != runSucceeded {
		return nil, errNotFound("Export job")
	}
	csvBytes, ok := s.loadExport(tenant, id)
	if !ok {
		return nil, errNotFound("Export job")
	}
	return csvBytes, nil
}

// buildCSV renders header plus rows as CSV bytes.
func buildCSV(header []string, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(header); err != nil {
		return nil, err
	}
	for _, row := range rows {
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}
