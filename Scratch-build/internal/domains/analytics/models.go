// Data shapes for the analytics domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly (Phase 5,
// Analytics tag). Dashboard summaries are derived read models
// with no table: they are computed from the domain tables at read
// time. Report filters are a jsonb object; the service validates
// their shape. Export format is CSV only; PDF is out of scope.
package analytics

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// EnrollmentDashboard is the GET /analytics/dashboard/enrollment shape.
type EnrollmentDashboard struct {
	AcademicYearID *string   `json:"academic_year_id,omitempty"`
	AsOf           time.Time `json:"as_of"`
	NewEnrolments  int       `json:"new_enrolments"`
	TenantID       string    `json:"tenant_id"`
	TotalStudents  int       `json:"total_students"`
	TransfersIn    int       `json:"transfers_in"`
	TransfersOut   int       `json:"transfers_out"`
	Withdrawals    int       `json:"withdrawals"`
}

// AttendanceDashboard is the GET /analytics/dashboard/attendance shape.
type AttendanceDashboard struct {
	Absent            int                 `json:"absent"`
	AsOf              time.Time           `json:"as_of"`
	AttendanceRate    float64             `json:"attendance_rate"`
	Daily             []AttendanceDay     `json:"daily"`
	ByClass           []AttendanceClass   `json:"by_class"`
	MostAbsent        []AttendanceStudent `json:"most_absent"`
	EscalatedAbsences int                 `json:"escalated_absences"`
	Late              int                 `json:"late"`
	Present           int                 `json:"present"`
	Sessions          int                 `json:"sessions"`
	TenantID          string              `json:"tenant_id"`
}

// AttendanceClass is one class in AttendanceDashboard.ByClass.
type AttendanceClass struct {
	StructureID string `json:"structure_id"`
	Name        string `json:"name"`
	Present     int    `json:"present"`
	Absent      int    `json:"absent"`
	Late        int    `json:"late"`
	Marked      int    `json:"marked"`
}

// AttendanceStudent is one student in AttendanceDashboard.MostAbsent.
// It carries the id only: names stay behind the students read
// permission, which this dashboard does not check.
type AttendanceStudent struct {
	StudentID string `json:"student_id"`
	Present   int    `json:"present"`
	Absent    int    `json:"absent"`
	Marked    int    `json:"marked"`
}

// AttendanceDay is one marked day in AttendanceDashboard.Daily.
type AttendanceDay struct {
	Date    string `json:"date"`
	Present int    `json:"present"`
	Absent  int    `json:"absent"`
	Late    int    `json:"late"`
	Marked  int    `json:"marked"`
}

// AcademicDashboard is the GET /analytics/dashboard/academic shape.
type AcademicDashboard struct {
	AbsentMarks      int       `json:"absent_marks"`
	AsOf             time.Time `json:"as_of"`
	Assessments      int       `json:"assessments"`
	AverageScore     *float64  `json:"average_score,omitempty"`
	PassRate         float64   `json:"pass_rate"`
	PublishedResults int       `json:"published_results"`
	TenantID         string    `json:"tenant_id"`
}

// FinanceDashboard is the GET /analytics/dashboard/finance shape.
// Amounts are major currency units; the ledger stores minor units.
type FinanceDashboard struct {
	AsOf              time.Time     `json:"as_of"`
	CollectedByMethod []MethodTotal `json:"collected_by_method"`
	CollectionRate    float64       `json:"collection_rate"`
	Currency          string        `json:"currency"`
	TenantID          string        `json:"tenant_id"`
	TotalCollected    float64       `json:"total_collected"`
	TotalInvoiced     float64       `json:"total_invoiced"`
	TotalOutstanding  float64       `json:"total_outstanding"`
	TotalOverdue      float64       `json:"total_overdue"`
}

// MethodTotal is the amount collected through one payment method.
type MethodTotal struct {
	Method string  `json:"method"`
	Amount float64 `json:"amount"`
}

// HostelDashboard is the GET /analytics/dashboard/hostel shape.
type HostelDashboard struct {
	ActiveOutpasses     int       `json:"active_outpasses"`
	AsOf                time.Time `json:"as_of"`
	OccupancyRate       float64   `json:"occupancy_rate"`
	OccupiedBeds        int       `json:"occupied_beds"`
	OpenTickets         int       `json:"open_tickets"`
	PendingApplications int       `json:"pending_applications"`
	TenantID            string    `json:"tenant_id"`
	TotalBeds           int       `json:"total_beds"`
}

// InfraMetrics is the GET /analytics/metrics shape. It carries no
// student data and no per-user data: process, database pool,
// WebSocket, and outbox health only. Every number is read from
// the running process or the database at call time.
type InfraMetrics struct {
	AsOf                   time.Time `json:"as_of"`
	CPUPercent             float64   `json:"cpu_percent"`
	DBPoolIdle             int       `json:"db_pool_idle"`
	DBPoolInUse            int       `json:"db_pool_in_use"`
	Goroutines             int       `json:"goroutines"`
	HTTPErrorRate          float64   `json:"http_error_rate"`
	HTTPRequestsTotal      int64     `json:"http_requests_total"`
	MemoryBytes            int64     `json:"memory_bytes"`
	OutboxDepth            int       `json:"outbox_depth"`
	OutboxOldestAgeSeconds int64     `json:"outbox_oldest_age_seconds"`
	TenantID               string    `json:"tenant_id"`
	WebSocketConnections   int64     `json:"websocket_connections"`
}

// ReportDefinition is one saved report definition.
type ReportDefinition struct {
	CreatedAt time.Time      `json:"created_at"`
	CreatedBy *string        `json:"created_by,omitempty"`
	Filters   map[string]any `json:"filters"`
	Format    string         `json:"format"`
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Scope     string         `json:"scope"`
	TenantID  string         `json:"tenant_id"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// ReportDefinitionCreateRequest is the POST /analytics/reports body.
type ReportDefinitionCreateRequest struct {
	Filters map[string]any `json:"filters,omitempty"`
	Format  string         `json:"format,omitempty"`
	Name    string         `json:"name"`
	Scope   string         `json:"scope"`
}

// ReportDefinitionUpdateRequest is the PATCH /analytics/reports/{id} body.
type ReportDefinitionUpdateRequest struct {
	Filters map[string]any `json:"filters,omitempty"`
	Format  *string        `json:"format,omitempty"`
	Name    *string        `json:"name,omitempty"`
}

// ReportDefinitionListResponse is the GET /analytics/reports shape.
type ReportDefinitionListResponse struct {
	Data       []ReportDefinition      `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// ReportRun is one run of a saved report definition.
type ReportRun struct {
	CreatedAt  time.Time  `json:"created_at"`
	Error      *string    `json:"error,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	ID         string     `json:"id"`
	ReportID   string     `json:"report_id"`
	RowCount   *int       `json:"row_count,omitempty"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	Status     string     `json:"status"`
	TenantID   string     `json:"tenant_id"`
}

// ReportRunListResponse is the GET /analytics/reports/{id}/runs shape.
type ReportRunListResponse struct {
	Data       []ReportRun             `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// ScheduledReport is one report definition on a schedule.
type ScheduledReport struct {
	Cadence    string    `json:"cadence"`
	CreatedAt  time.Time `json:"created_at"`
	ID         string    `json:"id"`
	IsActive   bool      `json:"is_active"`
	Name       string    `json:"name"`
	NextRunAt  time.Time `json:"next_run_at"`
	Recipients []string  `json:"recipients"`
	ReportID   string    `json:"report_id"`
	TenantID   string    `json:"tenant_id"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ScheduledReportCreateRequest is the POST /analytics/scheduled-reports body.
type ScheduledReportCreateRequest struct {
	Cadence    string   `json:"cadence"`
	Name       string   `json:"name"`
	NextRunAt  *string  `json:"next_run_at,omitempty"`
	Recipients []string `json:"recipients,omitempty"`
	ReportID   string   `json:"report_id"`
}

// ScheduledReportUpdateRequest is the PATCH /analytics/scheduled-reports/{id} body.
type ScheduledReportUpdateRequest struct {
	Cadence   *string `json:"cadence,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
	Name      *string `json:"name,omitempty"`
	NextRunAt *string `json:"next_run_at,omitempty"`
}

// ScheduledReportListResponse is the GET /analytics/scheduled-reports shape.
type ScheduledReportListResponse struct {
	Data       []ScheduledReport       `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// ExportJob is one CSV export job.
type ExportJob struct {
	CreatedAt     time.Time `json:"created_at"`
	DownloadURL   *string   `json:"download_url,omitempty"`
	FileSizeBytes *int64    `json:"file_size_bytes,omitempty"`
	Format        string    `json:"format"`
	ID            string    `json:"id"`
	ReportID      *string   `json:"report_id,omitempty"`
	Scope         string    `json:"scope"`
	Status        string    `json:"status"`
	TenantID      string    `json:"tenant_id"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ExportJobCreateRequest is the POST /analytics/exports body.
type ExportJobCreateRequest struct {
	Format   string  `json:"format"`
	ReportID *string `json:"report_id,omitempty"`
	Scope    string  `json:"scope"`
}

// ExportJobListResponse is the GET /analytics/exports shape.
type ExportJobListResponse struct {
	Data       []ExportJob             `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}
