// Data shapes for the institution domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly; the database
// columns are the same shapes plus audit metadata. A Tenant is the
// institution (ADR-004); campuses, academic years, terms, and
// holidays are tenant-owned records, always read and written with
// the session tenant (ADR-011). No request body in this domain
// accepts a tenant_id: the tenant comes from the session.
package institution

import (
	"encoding/json"
	"strings"
	"time"
)

// Date is a calendar date in YYYY-MM-DD form, as the contract types
// starts_on and ends_on. It rejects timestamps and malformed dates
// at the boundary instead of silently truncating them.
type Date struct {
	time.Time
}

// MarshalJSON renders the date as YYYY-MM-DD.
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.Format("2006-01-02"))
}

// UnmarshalJSON accepts only YYYY-MM-DD.
func (d *Date) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	if err != nil {
		return err
	}
	d.Time = t
	return nil
}

// String renders the date as YYYY-MM-DD for SQL parameters.
func (d Date) String() string {
	return d.Format("2006-01-02")
}

// Tenant is one institution record: the tenant registry row.
type Tenant struct {
	ID        string    `json:"id"`
	LegalName string    `json:"legal_name"`
	ShortName string    `json:"short_name"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TenantCreateRequest is the POST /institution/tenants body.
// Platform-operator only; the tenant starts as pending_approval.
type TenantCreateRequest struct {
	LegalName    string `json:"legal_name"`
	ShortName    string `json:"short_name,omitempty"`
	Type         string `json:"type"`
	Address      string `json:"address,omitempty"`
	ContactEmail string `json:"contact_email,omitempty"`
}

// TenantUpdateRequest is the PATCH /institution/tenant body.
// Only legal_name and short_name may change; status changes go
// through the platform activate/suspend endpoints.
type TenantUpdateRequest struct {
	LegalName *string `json:"legal_name,omitempty"`
	ShortName *string `json:"short_name,omitempty"`
}

// Campus is one campus inside a tenant. A campus is a scope, never
// a tenant of its own (PRODUCT_SCOPE section 3).
type Campus struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Timezone  string    `json:"timezone"`
	Address   string    `json:"address,omitempty"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CampusCreateRequest is the POST /institution/campuses body.
type CampusCreateRequest struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	Timezone string `json:"timezone,omitempty"`
	Address  string `json:"address,omitempty"`
}

// CampusUpdateRequest is the PATCH /institution/campuses/{campusId}
// body. Only the listed fields may change.
type CampusUpdateRequest struct {
	Name     *string `json:"name,omitempty"`
	Address  *string `json:"address,omitempty"`
	Timezone *string `json:"timezone,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// CampusListResponse is the GET /institution/campuses shape.
type CampusListResponse struct {
	Data       []Campus       `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// InstitutionConfig is the tenant configuration: one record per
// tenant, versioned, with an audit history. Every section is an
// opaque JSON object; the service validates that each supplied
// section is an object and that modules_enabled names domains from
// DOMAIN_MAP, but the contents of a section are configuration data,
// not code, so they are not decoded into Go structs here.
type InstitutionConfig struct {
	TenantID         string          `json:"tenant_id"`
	ConfigVersion    int             `json:"config_version"`
	AcademicCalendar json.RawMessage `json:"academic_calendar,omitempty"`
	AcademicStruct   json.RawMessage `json:"academic_structure,omitempty"`
	Branding         json.RawMessage `json:"branding,omitempty"`
	Communication    json.RawMessage `json:"communication,omitempty"`
	Finance          json.RawMessage `json:"finance,omitempty"`
	Grading          json.RawMessage `json:"grading,omitempty"`
	Hostel           json.RawMessage `json:"hostel,omitempty"`
	Identity         json.RawMessage `json:"identity,omitempty"`
	ModulesEnabled   []string        `json:"modules_enabled,omitempty"`
	Notifications    json.RawMessage `json:"notifications,omitempty"`
	PlansAndLimits   json.RawMessage `json:"plans_and_limits,omitempty"`
	Policies         json.RawMessage `json:"policies,omitempty"`
	UpdatedAt        time.Time       `json:"updated_at"`
	UpdatedByUserID  string          `json:"updated_by_user_id,omitempty"`
}

// ConfigUpdateRequest is the PATCH /institution/config body. Only
// the listed sections may change; config_version and tenant_id are
// server-assigned and never accepted from the client.
type ConfigUpdateRequest struct {
	AcademicCalendar *json.RawMessage `json:"academic_calendar,omitempty"`
	AcademicStruct   *json.RawMessage `json:"academic_structure,omitempty"`
	Branding         *json.RawMessage `json:"branding,omitempty"`
	Communication    *json.RawMessage `json:"communication,omitempty"`
	Finance          *json.RawMessage `json:"finance,omitempty"`
	Grading          *json.RawMessage `json:"grading,omitempty"`
	Hostel           *json.RawMessage `json:"hostel,omitempty"`
	Identity         *json.RawMessage `json:"identity,omitempty"`
	ModulesEnabled   *[]string        `json:"modules_enabled,omitempty"`
	Notifications    *json.RawMessage `json:"notifications,omitempty"`
	PlansAndLimits   *json.RawMessage `json:"plans_and_limits,omitempty"`
	Policies         *json.RawMessage `json:"policies,omitempty"`
}

// ConfigHistoryEntry is one audited configuration change.
type ConfigHistoryEntry struct {
	AuditEntryID    string    `json:"audit_entry_id"`
	TenantID        string    `json:"tenant_id"`
	ActorUserID     string    `json:"actor_user_id"`
	ChangedAt       time.Time `json:"changed_at"`
	ChangedSections []string  `json:"changed_sections"`
	ConfigVersion   int       `json:"config_version"`
	Workflow        string    `json:"workflow,omitempty"`
}

// ConfigHistoryResponse is the GET /institution/config/history shape.
type ConfigHistoryResponse struct {
	Data       []ConfigHistoryEntry `json:"data"`
	Pagination PaginationMeta       `json:"pagination"`
}

// AcademicYear is one academic year of a tenant, optionally for one
// campus (CampusID nil means all campuses).
type AcademicYear struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	CampusID  *string   `json:"campus_id,omitempty"`
	Name      string    `json:"name"`
	StartsOn  Date      `json:"starts_on"`
	EndsOn    Date      `json:"ends_on"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AcademicYearCreateRequest is the POST /institution/academic-years body.
type AcademicYearCreateRequest struct {
	Name     string  `json:"name"`
	CampusID *string `json:"campus_id,omitempty"`
	StartsOn Date    `json:"starts_on"`
	EndsOn   Date    `json:"ends_on"`
}

// AcademicYearUpdateRequest is the PATCH academic-year body. Only
// the listed fields may change; id and tenant_id never do.
type AcademicYearUpdateRequest struct {
	Name     *string `json:"name,omitempty"`
	StartsOn *Date   `json:"starts_on,omitempty"`
	EndsOn   *Date   `json:"ends_on,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// AcademicYearListResponse is the GET /institution/academic-years shape.
type AcademicYearListResponse struct {
	Data       []AcademicYear `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Term is one term inside an academic year of a tenant.
type Term struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	AcademicYearID string    `json:"academic_year_id"`
	Name           string    `json:"name"`
	StartsOn       Date      `json:"starts_on"`
	EndsOn         Date      `json:"ends_on"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TermCreateRequest is the POST academic-year terms body.
type TermCreateRequest struct {
	Name     string `json:"name"`
	StartsOn Date   `json:"starts_on"`
	EndsOn   Date   `json:"ends_on"`
}

// TermUpdateRequest is the PATCH /institution/terms/{termId} body.
type TermUpdateRequest struct {
	Name     *string `json:"name,omitempty"`
	StartsOn *Date   `json:"starts_on,omitempty"`
	EndsOn   *Date   `json:"ends_on,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// TermListResponse is the GET academic-year terms shape.
type TermListResponse struct {
	Data       []Term         `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Holiday is one holiday inside an academic year of a tenant,
// optionally for one campus (CampusID nil means all campuses).
type Holiday struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	AcademicYearID string    `json:"academic_year_id"`
	CampusID       *string   `json:"campus_id,omitempty"`
	Name           string    `json:"name"`
	StartsOn       Date      `json:"starts_on"`
	EndsOn         Date      `json:"ends_on"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// HolidayCreateRequest is the POST /institution/holidays body.
type HolidayCreateRequest struct {
	AcademicYearID string  `json:"academic_year_id"`
	CampusID       *string `json:"campus_id,omitempty"`
	Name           string  `json:"name"`
	StartsOn       Date    `json:"starts_on"`
	EndsOn         Date    `json:"ends_on"`
}

// HolidayListResponse is the GET /institution/holidays shape.
type HolidayListResponse struct {
	Data       []Holiday      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// PaginationMeta follows the contract PaginationMeta shape.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// paginate builds PaginationMeta: page and page_size as requested
// (page_size already clamped to 1..100 by the handler), total_pages
// rounding up.
func paginate(page, pageSize, total int) PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}
