package platform

import (
	"encoding/json"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/edge"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

// TenantInfo is the internal tenant identity read by the console before
// it builds an API response.
type TenantInfo struct {
	ID        string
	LegalName string
	ShortName string
	Type      string
	Status    string
}

// TenantSummary is the operator-facing tenant row in the tenant list.
type TenantSummary struct {
	ID              string   `json:"id"`
	LegalName       string   `json:"legal_name"`
	ShortName       string   `json:"short_name"`
	Type            string   `json:"type"`
	Status          string   `json:"status"`
	Plan            string   `json:"plan"`
	DisabledModules []string `json:"disabled_modules"`
}

// TenantListResponse is the envelope for GET /api/v1/platform/tenants.
type TenantListResponse struct {
	Data []TenantSummary `json:"data"`
}

// Entitlements is the enabled module set of one tenant.
type Entitlements struct {
	TenantID string          `json:"tenant_id"`
	Modules  map[string]bool `json:"modules"`
}

// EntitlementsUpdateRequest replaces the enabled module set of a tenant.
type EntitlementsUpdateRequest struct {
	Modules map[string]bool `json:"modules"`
}

// Plan is the commercial plan of one tenant: the named tier, its rate
// multiplier, the soft seat limits, and free-form operator notes.
type Plan struct {
	TenantID       string  `json:"tenant_id"`
	Plan           string  `json:"plan"`
	RateMultiplier float64 `json:"rate_multiplier"`
	MaxStudents    *int    `json:"max_students"`
	MaxStaff       *int    `json:"max_staff"`
	Notes          string  `json:"notes"`
}

// PlanUpdateRequest changes a tenant plan. Absent nullable fields keep
// their stored value; explicit nulls clear a seat limit.
type PlanUpdateRequest struct {
	Plan        string  `json:"plan"`
	MaxStudents *int    `json:"max_students,omitempty"`
	MaxStaff    *int    `json:"max_staff,omitempty"`
	Notes       *string `json:"notes,omitempty"`
}

// Block is one platform-level blocklist row for an IP, user, or tenant.
type Block struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Value     string     `json:"value"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy *string    `json:"created_by,omitempty"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

// BlockCreateRequest creates a blocklist row.
type BlockCreateRequest struct {
	Kind      string     `json:"kind"`
	Value     string     `json:"value"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// BlockListResponse is the envelope for GET /api/v1/platform/blocks.
type BlockListResponse struct {
	Data []Block `json:"data"`
}

// AuditEntry is one operator action in the platform audit trail.
type AuditEntry struct {
	ID          string          `json:"id"`
	ActorUserID string          `json:"actor_user_id"`
	Action      string          `json:"action"`
	Target      string          `json:"target"`
	Detail      json.RawMessage `json:"detail"`
	CreatedAt   time.Time       `json:"created_at"`
}

// PageMeta is the shared pagination block.
type PageMeta struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

// AuditListResponse is the envelope for the platform audit list.
type AuditListResponse struct {
	Data       []AuditEntry `json:"data"`
	Pagination PageMeta     `json:"pagination"`
}

// MeResponse tells the caller whether it is an operator.
type MeResponse struct {
	Operator bool   `json:"operator"`
	Role     string `json:"role"`
}

// MyEntitlements is the tenant-facing view of its own entitlements.
type MyEntitlements struct {
	TenantID string          `json:"tenant_id"`
	Plan     string          `json:"plan"`
	Modules  map[string]bool `json:"modules"`
}

// UsageResponse is the per-tenant usage snapshot since a point in time.
type UsageResponse struct {
	Since time.Time    `json:"since"`
	Data  []edge.Usage `json:"data"`
}

// ToggleableModules is the exact, ordered list of modules an operator
// can switch per tenant.
var ToggleableModules = []string{
	"admissions",
	"academics",
	"timetable",
	"attendance",
	"assessment",
	"finance",
	"communication",
	"hostel",
	"library",
	"transport",
	"facilities",
	"analytics",
	"audit",
	"students",
	"guardians",
}

// planMultipliers is the rate multiplier each plan tier carries.
var planMultipliers = map[string]float64{
	"free":       0.5,
	"standard":   1,
	"premium":    2,
	"enterprise": 4,
}

// isToggleable reports whether module is in the operator-controlled set.
func isToggleable(module string) bool {
	for _, m := range ToggleableModules {
		if m == module {
			return true
		}
	}
	return false
}

// errPlatform builds a platform module error.
func errPlatform(code string, status int, msg string) *apperrors.AppError {
	return apperrors.New("platform", code, status, msg)
}

// errIdentity builds an identity module error, used when the console
// validates a session that identity owns.
func errIdentity(code string, status int, msg string) *apperrors.AppError {
	return apperrors.New("identity", code, status, msg)
}

// validUUID reports whether s is a canonical 8-4-4-4-12 hex UUID.
func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < 36; i++ {
		switch i {
		case 8, 13, 18, 23:
			if s[i] != '-' {
				return false
			}
		default:
			c := s[i]
			if !('0' <= c && c <= '9') && !('a' <= c && c <= 'f') && !('A' <= c && c <= 'F') {
				return false
			}
		}
	}
	return true
}
