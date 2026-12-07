// Data shapes for the audit and log-analyzer domain. DTO field
// names and JSON shapes follow api/openapi/openapi.json exactly
// (0.5.0-phase5, Audit tag). Audit events and application log
// entries are append-only rows written by the platform, never by
// clients: there is no public log-ingestion write endpoint, so
// this package defines no create request for either row type.
// Saved searches and export jobs are the only writes this
// domain exposes, plus the derived error-group refresh.
package loganalyzer

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// AuditEvent is one append-only audit entry: who changed what,
// when, under which tenant, and from which authorized workflow.
// Details never contain secrets, passwords, tokens, or message
// contents.
type AuditEvent struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	Domain       string         `json:"domain"`
	Action       string         `json:"action"`
	ActorID      *string        `json:"actor_id"`
	ActorType    string         `json:"actor_type"`
	ResourceType *string        `json:"resource_type"`
	ResourceID   *string        `json:"resource_id"`
	Workflow     *string        `json:"workflow"`
	Details      map[string]any `json:"details"`
	OccurredAt   time.Time      `json:"occurred_at"`
}

// AuditEventListResponse is the GET /audit/events shape.
type AuditEventListResponse struct {
	Data       []AuditEvent            `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// AuditEventFilter is the query surface for GET /audit/events.
type AuditEventFilter struct {
	ActorID    string
	Domain     string
	Action     string
	ResourceID string
	From       *time.Time
	To         *time.Time
}

// AppLogEntry is one structured application log entry written by
// the platform (spec section 12). Its message never contains
// passwords, tokens, secrets, message bodies, or unnecessary
// personal data; the export path redacts anything that looks
// like a secret anyway.
type AppLogEntry struct {
	ID            string    `json:"id"`
	TenantID      *string   `json:"tenant_id"`
	Module        string    `json:"module"`
	Operation     string    `json:"operation"`
	Severity      string    `json:"severity"`
	Message       string    `json:"message"`
	CorrelationID string    `json:"correlation_id"`
	ActorID       *string   `json:"actor_id"`
	DurationMs    *int      `json:"duration_ms"`
	ErrorCode     *string   `json:"error_code"`
	OccurredAt    time.Time `json:"occurred_at"`
}

// AppLogEntryListResponse is the GET /audit/logs shape.
type AppLogEntryListResponse struct {
	Data       []AppLogEntry           `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// LogFilter is the query surface for GET /audit/logs and for
// executing a saved search.
type LogFilter struct {
	From          *time.Time
	To            *time.Time
	Severity      string
	Module        string
	CorrelationID string
	Query         string
}

// ErrorGroup is one group of log entries sharing an error code
// and module: the error-grouping view of the log analyzer.
type ErrorGroup struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenant_id"`
	Module              string    `json:"module"`
	ErrorCode           string    `json:"error_code"`
	Message             *string   `json:"message"`
	OccurrenceCount     int       `json:"occurrence_count"`
	FirstSeen           time.Time `json:"first_seen"`
	LastSeen            time.Time `json:"last_seen"`
	SampleCorrelationID *string   `json:"sample_correlation_id"`
}

// ErrorGroupListResponse is the GET /audit/error-groups shape.
type ErrorGroupListResponse struct {
	Data       []ErrorGroup            `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// SavedSearch is a named set of log-analyzer filters owned by
// one user in one tenant.
type SavedSearch struct {
	ID        string         `json:"id"`
	TenantID  string         `json:"tenant_id"`
	OwnerID   string         `json:"owner_id"`
	Name      string         `json:"name"`
	Query     map[string]any `json:"query"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// SavedSearchListResponse is the GET /audit/saved-searches shape.
type SavedSearchListResponse struct {
	Data       []SavedSearch           `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// SavedSearchCreateRequest is the POST /audit/saved-searches body.
type SavedSearchCreateRequest struct {
	Name  string         `json:"name"`
	Query map[string]any `json:"query"`
}

// SavedSearchUpdateRequest is the PATCH /audit/saved-searches/{id}
// body. Only the listed fields may change.
type SavedSearchUpdateRequest struct {
	Name  *string        `json:"name,omitempty"`
	Query map[string]any `json:"query,omitempty"`
}

// AuditExportJob is one safe CSV export job for audit events or
// application logs. Format is CSV only; PDF is out of scope.
type AuditExportJob struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Scope       string    `json:"scope"`
	Format      string    `json:"format"`
	Status      string    `json:"status"`
	RecordCount *int      `json:"record_count"`
	DownloadURL *string   `json:"download_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AuditExportJobCreateRequest is the POST /audit/exports body.
// Filters limits what the export contains, for example a time
// range or domain; its keys are the same filter names the list
// endpoints accept.
type AuditExportJobCreateRequest struct {
	Scope   string         `json:"scope"`
	Format  string         `json:"format"`
	Filters map[string]any `json:"filters,omitempty"`
}

// CorrelationTrace is everything the platform recorded under one
// correlation ID: the application log entries and the audit
// events for one request or job, in time order. Audit events
// carry no correlation_id column, so the trace matches them on
// details.correlation_id.
type CorrelationTrace struct {
	CorrelationID string        `json:"correlation_id"`
	TenantID      *string       `json:"tenant_id"`
	LogEntries    []AppLogEntry `json:"log_entries"`
	AuditEvents   []AuditEvent  `json:"audit_events"`
}
