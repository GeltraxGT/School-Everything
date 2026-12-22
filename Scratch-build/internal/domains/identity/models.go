// Data shapes for the identity domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly; the database
// columns are the same shapes plus audit metadata. A User carries
// no tenant and no roles on its own: roles live on a Membership,
// scoped to one tenant (PRODUCT_SCOPE section 4.2).
package identity

import "time"

// RoleAssignment is one scoped role assignment. Every assignment
// carries a scope; an assignment without a scope is invalid.
type RoleAssignment struct {
	Role        string   `json:"role"`
	ScopeType   string   `json:"scope_type"`
	ScopeID     string   `json:"scope_id"`
	Permissions []string `json:"permissions,omitempty"`
}

// User is the authenticated account.
type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email,omitempty"`
	DisplayName string    `json:"display_name,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Membership is one user's membership in one tenant.
type Membership struct {
	ID         string           `json:"id"`
	UserID     string           `json:"user_id"`
	TenantID   string           `json:"tenant_id"`
	TenantName string           `json:"tenant_name,omitempty"`
	Roles      []RoleAssignment `json:"roles"`
	Status     string           `json:"status"`
}

// Session is one authenticated session. The session identifier in
// this shape is an identifier, not the credential: the credential
// travels only in the HttpOnly session cookie. DeviceID is the
// notifications device registration this session is bound to, when
// the client presented one at login; empty when no device was
// presented.
type Session struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	TenantID    string    `json:"tenant_id,omitempty"`
	DeviceLabel string    `json:"device_label,omitempty"`
	DeviceID    string    `json:"device_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
	IsCurrent   bool      `json:"is_current,omitempty"`
}

// LoginResponse is the login and invitation-accept response shape.
type LoginResponse struct {
	User           User         `json:"user"`
	Session        Session      `json:"session"`
	Memberships    []Membership `json:"memberships"`
	ActiveTenantID *string      `json:"active_tenant_id"`
	CSRFToken      string       `json:"csrf_token"`
}

// MeResponse is the GET /auth/me response shape.
type MeResponse struct {
	User                User             `json:"user"`
	Memberships         []Membership     `json:"memberships"`
	ActiveTenantID      *string          `json:"active_tenant_id"`
	RolesInActiveTenant []RoleAssignment `json:"roles_in_active_tenant"`
}

// RefreshResponse is the POST /auth/refresh response shape.
type RefreshResponse struct {
	Session      Session `json:"session"`
	RefreshToken string  `json:"refresh_token"`
	CSRFToken    string  `json:"csrf_token"`
}

// PaginationMeta follows the contract PaginationMeta shape.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// MembershipListResponse is the GET /auth/memberships shape.
type MembershipListResponse struct {
	Data       []Membership   `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// SessionListResponse is the GET /auth/sessions shape.
type SessionListResponse struct {
	Data       []Session      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Invitation is one invitation record. The acceptance token is
// returned once, to the inviter who created it (invitationCreated),
// and travels otherwise only in the accept path.
type Invitation struct {
	ID              string           `json:"id"`
	TenantID        string           `json:"tenant_id"`
	Email           string           `json:"email"`
	DisplayName     string           `json:"display_name,omitempty"`
	Roles           []RoleAssignment `json:"roles"`
	Status          string           `json:"status"`
	CreatedAt       time.Time        `json:"created_at"`
	ExpiresAt       time.Time        `json:"expires_at"`
	InvitedByUserID string           `json:"invited_by_user_id,omitempty"`
}

// InvitationListResponse is the GET /invitations shape.
type InvitationListResponse struct {
	Data       []Invitation   `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// LoginRequest is the POST /auth/login body. DeviceID is the
// notifications device registration the client presents, when it
// has one: the session is bound to that device, so revoking the
// device blocks the session's refresh tokens. It is optional and
// not yet in the OpenAPI LoginRequest schema; a client that omits
// it logs in exactly as before with a NULL device link.
type LoginRequest struct {
	Identifier  string `json:"identifier"`
	Password    string `json:"password"`
	DeviceLabel string `json:"device_label,omitempty"`
	DeviceID    string `json:"device_id,omitempty"`
}

// TenantSelectRequest is the POST /auth/tenant/select body.
type TenantSelectRequest struct {
	MembershipID string `json:"membership_id"`
}

// InvitationCreateRequest is the POST /invitations body.
type InvitationCreateRequest struct {
	Email         string           `json:"email"`
	DisplayName   string           `json:"display_name,omitempty"`
	Roles         []RoleAssignment `json:"roles"`
	ExpiresInDays int              `json:"expires_in_days,omitempty"`
}

// InvitationAcceptRequest is the POST /invitations/{token}/accept body.
type InvitationAcceptRequest struct {
	Password    string `json:"password"`
	DisplayName string `json:"display_name,omitempty"`
}

// SessionRevokeRequest is the optional POST revoke body.
type SessionRevokeRequest struct {
	Reason string `json:"reason,omitempty"`
}

// sessionRecord is the stored session row, including the credential
// hashes that never leave the server.
type sessionRecord struct {
	Session
	TokenHash     string
	CSRFTokenHash string
	RevokedAt     *time.Time
}

// refreshRecord is the stored refresh-token row.
type refreshRecord struct {
	ID         string
	SessionID  string
	UserID     string
	TenantID   *string
	TokenHash  string
	FamilyID   string
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	ReplacedBy *string
}

// invitationRecord is the stored invitation row, including the
// token hash that never leaves the server.
type invitationRecord struct {
	Invitation
	TokenHash      string
	AcceptedUserID *string
}
