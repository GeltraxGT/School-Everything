// Service is the identity domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Roles and permissions resolve from
// memberships stored server-side, never from a request parameter
// (ADR-011). Tenant-owned reads filter on tenant_id at the query
// boundary; the session's active tenant is the only tenant a
// request may touch.
package identity

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Lifetimes for the session credential and the refresh credential.
const (
	SessionLifetime = 12 * time.Hour
	RefreshLifetime = 30 * 24 * time.Hour
)

// CookieName is the session cookie name from the OpenAPI contract.
const CookieName = "session_id"

// CSRFHeader is the header carrying the CSRF token on unsafe
// cookie-authenticated requests.
const CSRFHeader = "X-CSRF-Token"

// DeviceStatus is the slice of a notifications device
// registration identity needs: who owns it and whether it is
// revoked. Identity never reads the notifications devices table
// itself; it asks the registry.
type DeviceStatus struct {
	UserID    string
	TenantID  string
	IsRevoked bool
}

// ErrDeviceNotFound is returned by a DeviceRegistry when the
// device id names no registration.
var ErrDeviceNotFound = errors.New("identity: device not found")

// DeviceRegistry is the minimal read surface identity needs from
// the notifications device registry. The production
// implementation lives in the notifications domain (a method on
// its Service); tests inject a double. Wiring is
// Service.WithDeviceRegistry, mirroring the attendance slot-reader
// setter: identity is constructed before the notifications
// service, so the registry cannot be a constructor argument.
// Until a registry is wired, sessions record a presented
// device_id but refresh cannot check revocation.
type DeviceRegistry interface {
	DeviceStatus(ctx context.Context, deviceID string) (DeviceStatus, error)
}

// Service owns identity persistence and rules.
type Service struct {
	db     *database.DB
	outbox *database.PostgresOutbox

	devices DeviceRegistry

	mu            sync.Mutex
	loginFailures map[string][]time.Time
}

// WithDeviceRegistry wires the notifications device registry used
// to validate a device presented at login and to block refresh
// for a revoked device. It returns the service for chaining.
func (s *Service) WithDeviceRegistry(r DeviceRegistry) *Service {
	s.devices = r
	return s
}

// NewService returns a Service bound to db. db must already have
// migrations applied; the server runs them at startup.
func NewService(db *database.DB) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), loginFailures: map[string][]time.Time{}}
}

// AuthContext is the authenticated caller for one request: the user,
// their memberships, the session, and the active membership (nil
// when the session has no active tenant yet).
type AuthContext struct {
	User             User
	Memberships      []Membership
	ActiveMembership *Membership
	Session          sessionRecord
}

// ActiveTenantID returns the session tenant, or "" when none is active.
func (a *AuthContext) ActiveTenantID() string {
	if a.ActiveMembership == nil {
		return ""
	}
	return a.ActiveMembership.TenantID
}

// LoginResult carries a login response plus the raw credentials the
// handler must set (session cookie value, refresh token). Raw values
// never go into a log or a stored record.
type LoginResult struct {
	Response     LoginResponse
	SessionToken string
	RefreshToken string
}

// RefreshResult carries a refresh response plus the raw rotated
// session token the handler must set as the cookie.
type RefreshResult struct {
	Response     RefreshResponse
	SessionToken string
}

func errIdentity(code string, status int, message string) error {
	return apperrors.New("identity", code, status, message)
}

func validEmail(email string) bool {
	email = strings.TrimSpace(email)
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	at := strings.Index(email, "@")
	return at > 0 && at < len(email)-1 && !strings.Contains(email, " ")
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validUUID reports whether s is a canonical hyphenated UUID:
// 8-4-4-4-12 hex digits. Device ids arrive from clients, so the
// shape is checked before the value reaches SQL.
func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < 36; i++ {
		c := s[i]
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

// uuidString formats a 128-bit hex id as a UUID string, for event
// ids and token families, which the event schemas type as uuid.
func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func scanUser(row pgx.Row) (User, string, error) {
	var u User
	var hash string
	var email, displayName string
	err := row.Scan(&u.ID, &email, &hash, &displayName, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return u, "", err
	}
	u.Email = email
	u.DisplayName = displayName
	return u, hash, nil
}

func rolesJSON(roles []RoleAssignment) ([]byte, error) {
	if roles == nil {
		roles = []RoleAssignment{}
	}
	return json.Marshal(roles)
}

func parseRoles(raw []byte) []RoleAssignment {
	var roles []RoleAssignment
	if len(raw) == 0 {
		return []RoleAssignment{}
	}
	if err := json.Unmarshal(raw, &roles); err != nil {
		return []RoleAssignment{}
	}
	if roles == nil {
		return []RoleAssignment{}
	}
	return roles
}

// CreateUser creates an active account. It is the bootstrap path
// for tests and for seeding; invitation acceptance has its own
// transactional path in invitations.go that also emits the event.
func (s *Service) CreateUser(ctx context.Context, email, password, displayName string) (*User, error) {
	email = normalizeEmail(email)
	if !validEmail(email) {
		return nil, errIdentity("identity.validation_failed", 400, "email is invalid")
	}
	if len(password) < 8 {
		return nil, errIdentity("identity.validation_failed", 400, "password must be at least 8 characters")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, errIdentity("identity.internal", 500, "password hashing failed")
	}
	var u User
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO users (email, password_hash, display_name, status)
		 VALUES ($1, $2, $3, 'active')
		 RETURNING id::text, email, display_name, status, created_at, updated_at`,
		email, hash, displayName).Scan(&u.ID, &u.Email, &u.DisplayName, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "idx_users_email_lower") || strings.Contains(err.Error(), "duplicate key") {
			return nil, errIdentity("identity.user_exists", 409, "a user with this email already exists")
		}
		return nil, fmt.Errorf("identity: create user: %w", err)
	}
	return &u, nil
}

// CreateMembership adds a membership for a user in a tenant. Roles
// are validated: every assignment needs a role, a scope type, and a
// scope id, and the scope type must be one the contract allows.
func (s *Service) CreateMembership(ctx context.Context, userID, tenantID string, roles []RoleAssignment, actorID string) (*Membership, error) {
	if err := validateRoles(roles); err != nil {
		return nil, err
	}
	raw, err := rolesJSON(roles)
	if err != nil {
		return nil, errIdentity("identity.validation_failed", 400, "roles are invalid")
	}
	var m Membership
	var rolesRaw []byte
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO user_tenant_memberships (user_id, tenant_id, roles, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, 'active', $4, $4)
		 RETURNING id::text, user_id::text, tenant_id::text, roles, status`,
		userID, tenantID, raw, nullableUUID(actorID)).Scan(&m.ID, &m.UserID, &m.TenantID, &rolesRaw, &m.Status)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, errIdentity("identity.membership_exists", 409, "membership already exists")
		}
		return nil, fmt.Errorf("identity: create membership: %w", err)
	}
	m.Roles = parseRoles(rolesRaw)
	return &m, nil
}

func nullableUUID(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func validateRoles(roles []RoleAssignment) error {
	if len(roles) == 0 {
		return errIdentity("identity.validation_failed", 400, "at least one role is required")
	}
	for _, r := range roles {
		if strings.TrimSpace(r.Role) == "" || strings.TrimSpace(r.ScopeType) == "" || strings.TrimSpace(r.ScopeID) == "" {
			return errIdentity("identity.validation_failed", 400, "every role assignment needs a role, scope_type, and scope_id")
		}
		switch r.ScopeType {
		case "tenant", "campus", "department", "class", "hostel_building", "resource":
		default:
			return errIdentity("identity.validation_failed", 400, "scope_type is invalid")
		}
	}
	return nil
}

// membershipsFor loads every membership of a user, newest first.
func (s *Service) membershipsFor(ctx context.Context, userID string) ([]Membership, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, user_id::text, tenant_id::text,
			COALESCE((SELECT t.legal_name FROM tenants t WHERE t.id = tenant_id), ''), roles, status
		 FROM user_tenant_memberships WHERE user_id = $1 ORDER BY created_at ASC`, userID)
	if err != nil {
		return nil, fmt.Errorf("identity: list memberships: %w", err)
	}
	defer rows.Close()
	out := []Membership{}
	for rows.Next() {
		var m Membership
		var raw []byte
		if err := rows.Scan(&m.ID, &m.UserID, &m.TenantID, &m.TenantName, &raw, &m.Status); err != nil {
			return nil, fmt.Errorf("identity: scan membership: %w", err)
		}
		m.Roles = parseRoles(raw)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Service) userByEmail(ctx context.Context, email string) (User, string, error) {
	u, hash, err := scanUser(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, email, password_hash, display_name, status, created_at, updated_at
		 FROM users WHERE lower(email) = $1`, normalizeEmail(email)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return u, "", pgx.ErrNoRows
		}
		return u, "", fmt.Errorf("identity: find user: %w", err)
	}
	return u, hash, nil
}

// loginRateLimited reports whether the identifier has failed too
// often recently. Failures age out after five minutes.
func (s *Service) loginRateLimited(identifier string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-5 * time.Minute)
	kept := s.loginFailures[identifier][:0]
	for _, t := range s.loginFailures[identifier] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	s.loginFailures[identifier] = kept
	return len(kept) >= 5
}

func (s *Service) recordLoginFailure(identifier string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loginFailures[identifier] = append(s.loginFailures[identifier], time.Now())
}

func (s *Service) clearLoginFailures(identifier string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.loginFailures, identifier)
}

// Login authenticates by email and password and creates a session
// plus a refresh token in one transaction. A failed login returns
// the same 401 whether the identifier exists or not.
func (s *Service) Login(ctx context.Context, req LoginRequest, correlationID string) (*LoginResult, error) {
	identifier := normalizeEmail(req.Identifier)
	if !validEmail(identifier) || req.Password == "" {
		return nil, errIdentity("identity.validation_failed", 400, "identifier and password are required")
	}
	if s.loginRateLimited(identifier) {
		return nil, errIdentity("identity.rate_limited", 429, "too many login attempts")
	}
	user, hash, err := s.userByEmail(ctx, identifier)
	if err != nil || user.Status != "active" || !VerifyPassword(req.Password, hash) {
		s.recordLoginFailure(identifier)
		return nil, errIdentity("identity.invalid_credentials", 401, "identifier or password is incorrect")
	}
	s.clearLoginFailures(identifier)
	memberships, err := s.membershipsFor(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	// A presented device binds this session to a notifications
	// device registration. With a registry wired, the device must
	// exist, belong to this user, and not be revoked; without one
	// the id is recorded unverified and the refresh check activates
	// once a registry is wired.
	var deviceIDParam any
	if strings.TrimSpace(req.DeviceID) != "" {
		if !validUUID(req.DeviceID) {
			return nil, errIdentity("identity.validation_failed", 400, "device_id is invalid")
		}
		if s.devices != nil {
			status, err := s.devices.DeviceStatus(ctx, req.DeviceID)
			if err != nil {
				if errors.Is(err, ErrDeviceNotFound) {
					return nil, errIdentity("identity.validation_failed", 400, "device_id is not a registered device")
				}
				return nil, fmt.Errorf("identity: check device: %w", err)
			}
			if status.UserID != user.ID {
				return nil, errIdentity("identity.validation_failed", 400, "device_id belongs to another user")
			}
			if status.IsRevoked {
				return nil, errIdentity("identity.validation_failed", 400, "device_id is revoked")
			}
		}
		deviceIDParam = req.DeviceID
	}
	var activeTenant *string
	active := 0
	for i := range memberships {
		if memberships[i].Status == "active" {
			active++
			t := memberships[i].TenantID
			activeTenant = &t
		}
	}
	if active != 1 {
		activeTenant = nil
	}
	sessionToken, err := newToken()
	if err != nil {
		return nil, err
	}
	csrfToken, err := newToken()
	if err != nil {
		return nil, err
	}
	refreshToken, err := newToken()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sessionID := uuidString()
	familyID := uuidString()
	refreshID := uuidString()
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("identity: begin login tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var tenantParam any
	if activeTenant != nil {
		tenantParam = *activeTenant
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO sessions (id, user_id, tenant_id, token_hash, csrf_token_hash, device_label, device_id, expires_at, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $2, $2)`,
		sessionID, user.ID, tenantParam, hashToken(sessionToken), hashToken(csrfToken), req.DeviceLabel, deviceIDParam, now.Add(SessionLifetime))
	if err != nil {
		return nil, fmt.Errorf("identity: create session: %w", err)
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO refresh_tokens (id, session_id, user_id, tenant_id, token_hash, family_id, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		refreshID, sessionID, user.ID, tenantParam, hashToken(refreshToken), familyID, now.Add(RefreshLifetime))
	if err != nil {
		return nil, fmt.Errorf("identity: create refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("identity: commit login tx: %w", err)
	}
	sess := Session{ID: sessionID, UserID: user.ID, DeviceLabel: req.DeviceLabel, CreatedAt: now, ExpiresAt: now.Add(SessionLifetime), LastSeenAt: now}
	if req.DeviceID != "" {
		sess.DeviceID = req.DeviceID
	}
	if activeTenant != nil {
		sess.TenantID = *activeTenant
	}
	if memberships == nil {
		memberships = []Membership{}
	}
	return &LoginResult{
		Response:     LoginResponse{User: user, Session: sess, Memberships: memberships, ActiveTenantID: activeTenant, CSRFToken: csrfToken},
		SessionToken: sessionToken, RefreshToken: refreshToken,
	}, nil
}

// LoadSession resolves the session cookie token to an AuthContext.
// A missing, revoked, or expired session is unauthenticated.
func (s *Service) LoadSession(ctx context.Context, rawToken string) (*AuthContext, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, errIdentity("identity.unauthenticated", 401, "no valid session was presented")
	}
	rec, err := s.sessionByTokenHash(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errIdentity("identity.unauthenticated", 401, "no valid session was presented")
		}
		return nil, err
	}
	if rec.RevokedAt != nil || time.Now().UTC().After(rec.ExpiresAt) {
		return nil, errIdentity("identity.unauthenticated", 401, "no valid session was presented")
	}
	user, _, err := s.userByID(ctx, rec.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errIdentity("identity.unauthenticated", 401, "no valid session was presented")
		}
		return nil, err
	}
	if user.Status != "active" {
		return nil, errIdentity("identity.unauthenticated", 401, "no valid session was presented")
	}
	memberships, err := s.membershipsFor(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	auth := &AuthContext{User: user, Memberships: memberships, Session: rec}
	for i := range memberships {
		if memberships[i].TenantID == rec.TenantID && memberships[i].Status == "active" {
			m := memberships[i]
			auth.ActiveMembership = &m
			break
		}
	}
	if memberships == nil {
		auth.Memberships = []Membership{}
	}
	return auth, nil
}

func (s *Service) userByID(ctx context.Context, id string) (User, string, error) {
	u, hash, err := scanUser(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, email, password_hash, display_name, status, created_at, updated_at
		 FROM users WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return u, "", pgx.ErrNoRows
		}
		return u, "", fmt.Errorf("identity: find user: %w", err)
	}
	return u, hash, nil
}

func scanSessionRow(row pgx.Row) (sessionRecord, error) {
	var rec sessionRecord
	var tenant *string
	var deviceID *string
	var revoked *time.Time
	err := row.Scan(&rec.ID, &rec.UserID, &tenant, &rec.TokenHash, &rec.CSRFTokenHash,
		&rec.DeviceLabel, &deviceID, &rec.CreatedAt, &rec.ExpiresAt, &rec.LastSeenAt, &revoked)
	if err != nil {
		return rec, err
	}
	if tenant != nil {
		rec.TenantID = *tenant
	}
	if deviceID != nil {
		rec.DeviceID = *deviceID
	}
	rec.RevokedAt = revoked
	return rec, nil
}

func (s *Service) sessionByTokenHash(ctx context.Context, tokenHash string) (sessionRecord, error) {
	return scanSessionRow(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, user_id::text, tenant_id::text, token_hash, csrf_token_hash,
		 device_label, device_id::text, created_at, expires_at, last_seen_at, revoked_at
		 FROM sessions WHERE token_hash = $1`, tokenHash))
}

// VerifyCSRF checks the X-CSRF-Token header against the session's
// stored CSRF hash. Comparison is over hashes, in constant time.
func (s *Service) VerifyCSRF(auth *AuthContext, rawToken string) bool {
	if rawToken == "" {
		return false
	}
	sum := sha256.Sum256([]byte(rawToken))
	got := hex.EncodeToString(sum[:])
	return subtleCompare(got, auth.Session.CSRFTokenHash)
}

func subtleCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := 0; i < len(a); i++ {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

// Me returns the authenticated user, all memberships, and the
// roles in the active tenant.
func (s *Service) Me(auth *AuthContext) MeResponse {
	roles := []RoleAssignment{}
	if auth.ActiveMembership != nil {
		roles = auth.ActiveMembership.Roles
	}
	memberships := auth.Memberships
	if memberships == nil {
		memberships = []Membership{}
	}
	var active *string
	if auth.ActiveMembership != nil {
		t := auth.ActiveMembership.TenantID
		active = &t
	}
	return MeResponse{User: auth.User, Memberships: memberships, ActiveTenantID: active, RolesInActiveTenant: roles}
}

// ListMemberships returns the caller's memberships, paginated.
func (s *Service) ListMemberships(ctx context.Context, auth *AuthContext, page, pageSize int) (MembershipListResponse, error) {
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM user_tenant_memberships WHERE user_id = $1`, auth.User.ID).Scan(&total); err != nil {
		return MembershipListResponse{}, fmt.Errorf("identity: count memberships: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, user_id::text, tenant_id::text,
			COALESCE((SELECT t.legal_name FROM tenants t WHERE t.id = tenant_id), ''), roles, status
		 FROM user_tenant_memberships WHERE user_id = $1
		 ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
		auth.User.ID, pageSize, (page-1)*pageSize)
	if err != nil {
		return MembershipListResponse{}, fmt.Errorf("identity: list memberships: %w", err)
	}
	defer rows.Close()
	data := []Membership{}
	for rows.Next() {
		var m Membership
		var raw []byte
		if err := rows.Scan(&m.ID, &m.UserID, &m.TenantID, &m.TenantName, &raw, &m.Status); err != nil {
			return MembershipListResponse{}, fmt.Errorf("identity: scan membership: %w", err)
		}
		m.Roles = parseRoles(raw)
		data = append(data, m)
	}
	if err := rows.Err(); err != nil {
		return MembershipListResponse{}, err
	}
	return MembershipListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// SelectTenant switches the session's active tenant to the named
// membership. The membership must belong to the caller and be
// active; another user's membership is forbidden.
func (s *Service) SelectTenant(ctx context.Context, auth *AuthContext, membershipID string) (MeResponse, error) {
	var found *Membership
	for i := range auth.Memberships {
		if auth.Memberships[i].ID == membershipID {
			m := auth.Memberships[i]
			found = &m
			break
		}
	}
	if found == nil {
		return MeResponse{}, errIdentity("identity.forbidden", 403, "the membership does not belong to the authenticated user or is suspended")
	}
	if found.Status != "active" {
		return MeResponse{}, errIdentity("identity.forbidden", 403, "the membership does not belong to the authenticated user or is suspended")
	}
	if _, err := s.db.Pool().Exec(ctx,
		`UPDATE sessions SET tenant_id = $1, updated_at = now() WHERE id = $2 AND revoked_at IS NULL`,
		found.TenantID, auth.Session.ID); err != nil {
		return MeResponse{}, fmt.Errorf("identity: select tenant: %w", err)
	}
	auth.Session.TenantID = found.TenantID
	auth.ActiveMembership = found
	return s.Me(auth), nil
}

// ListSessions returns the caller's own sessions in the active
// tenant, most recent first. Sessions in another tenant are
// invisible here: the query filters on the session tenant.
func (s *Service) ListSessions(ctx context.Context, auth *AuthContext, page, pageSize int) (SessionListResponse, error) {
	tenant := auth.ActiveTenantID()
	var total int
	var rows pgx.Rows
	var err error
	if tenant == "" {
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM sessions WHERE user_id = $1 AND tenant_id IS NULL AND revoked_at IS NULL`,
			auth.User.ID).Scan(&total); err != nil {
			return SessionListResponse{}, fmt.Errorf("identity: count sessions: %w", err)
		}
		rows, err = s.db.Pool().Query(ctx,
			`SELECT id::text, user_id::text, tenant_id::text, device_label, device_id::text, created_at, expires_at, last_seen_at
			 FROM sessions WHERE user_id = $1 AND tenant_id IS NULL AND revoked_at IS NULL
			 ORDER BY last_seen_at DESC LIMIT $2 OFFSET $3`,
			auth.User.ID, pageSize, (page-1)*pageSize)
	} else {
		q, err := database.NewTenantQuerier(s.db, tenant)
		if err != nil {
			return SessionListResponse{}, err
		}
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM sessions WHERE user_id = $1 AND tenant_id = $2 AND revoked_at IS NULL`,
			auth.User.ID, tenant).Scan(&total); err != nil {
			return SessionListResponse{}, fmt.Errorf("identity: count sessions: %w", err)
		}
		rows, err = q.Query(ctx,
			`SELECT id::text, user_id::text, tenant_id::text, device_label, device_id::text, created_at, expires_at, last_seen_at
			 FROM sessions WHERE tenant_id = $1 AND user_id = $2 AND revoked_at IS NULL
			 ORDER BY last_seen_at DESC LIMIT $3 OFFSET $4`,
			auth.User.ID, pageSize, (page-1)*pageSize)
	}
	if err != nil {
		return SessionListResponse{}, fmt.Errorf("identity: list sessions: %w", err)
	}
	defer rows.Close()
	data := []Session{}
	for rows.Next() {
		var sess Session
		var tenantID *string
		var deviceID *string
		if err := rows.Scan(&sess.ID, &sess.UserID, &tenantID, &sess.DeviceLabel, &deviceID, &sess.CreatedAt, &sess.ExpiresAt, &sess.LastSeenAt); err != nil {
			return SessionListResponse{}, fmt.Errorf("identity: scan session: %w", err)
		}
		if tenantID != nil {
			sess.TenantID = *tenantID
		}
		if deviceID != nil {
			sess.DeviceID = *deviceID
		}
		sess.IsCurrent = sess.ID == auth.Session.ID
		data = append(data, sess)
	}
	if err := rows.Err(); err != nil {
		return SessionListResponse{}, err
	}
	return SessionListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// revokeSessionTx revokes one session row and its refresh tokens
// inside tx and appends identity.session.revoked in the same
// transaction. The caller must already have proven the session
// belongs to the active tenant.
func (s *Service) revokeSessionTx(ctx context.Context, tx pgx.Tx, target sessionRecord, revokedBy, reason, correlationID string) error {
	now := time.Now().UTC()
	if _, err := tx.Exec(ctx,
		`UPDATE sessions SET revoked_at = $1, updated_at = now() WHERE id = $2 AND revoked_at IS NULL`,
		now, target.ID); err != nil {
		return fmt.Errorf("identity: revoke session: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1, updated_at = now() WHERE session_id = $2 AND revoked_at IS NULL`,
		now, target.ID); err != nil {
		return fmt.Errorf("identity: revoke refresh tokens: %w", err)
	}
	if target.TenantID == "" {
		return nil
	}
	data := map[string]any{
		"session_id": target.ID, "user_id": target.UserID,
		"tenant_id": target.TenantID, "revoked_by_user_id": revokedBy,
	}
	if reason != "" {
		data["reason"] = reason
	}
	return s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "identity.session.revoked", EventVersion: 1,
		TenantID: target.TenantID, OccurredAt: now, CorrelationID: correlationID,
		Data: data,
	})
}

// RevokeSession revokes one session by id. A user may always revoke
// their own sessions; revoking another user's session needs
// identity.session.revoke in the active tenant. A session in
// another tenant does not exist from this tenant's point of view:
// it returns 404, never 403, so tenant membership cannot be probed.
func (s *Service) RevokeSession(ctx context.Context, auth *AuthContext, sessionID, reason, correlationID string) error {
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return errIdentity("identity.forbidden", 403, "no active tenant for this session")
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return err
	}
	rows, err := q.Query(ctx,
		`SELECT id::text, user_id::text, tenant_id::text, token_hash, csrf_token_hash,
		 device_label, device_id::text, created_at, expires_at, last_seen_at, revoked_at
		 FROM sessions WHERE tenant_id = $1 AND id = $2 AND revoked_at IS NULL`, sessionID)
	if err != nil {
		return fmt.Errorf("identity: find session: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return errIdentity("identity.session_not_found", 404, "no session with this id exists in the active tenant")
	}
	target, err := scanSessionRow(rows)
	if err != nil {
		return fmt.Errorf("identity: scan session: %w", err)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if target.UserID != auth.User.ID {
		if auth.ActiveMembership == nil || !HasPermission(*auth.ActiveMembership, "identity.session.revoke") {
			return errIdentity("identity.forbidden", 403, "not permitted to revoke this session")
		}
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("identity: begin revoke tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := s.revokeSessionTx(ctx, tx, target, auth.User.ID, reason, correlationID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Logout revokes the current session. It never reports success for
// a session that was not revoked: an already-revoked session is
// unauthenticated before this point.
func (s *Service) Logout(ctx context.Context, auth *AuthContext, correlationID string) error {
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return fmt.Errorf("identity: begin logout tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := s.revokeSessionTx(ctx, tx, auth.Session, auth.User.ID, "logout", correlationID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Refresh rotates a refresh token. The presented token is revoked
// and a new token, session cookie value, and CSRF token are issued
// for the same session. Presenting an already-revoked token revokes
// the whole token family as a precaution.
func (s *Service) Refresh(ctx context.Context, rawToken, correlationID string) (*RefreshResult, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, errIdentity("identity.refresh_revoked", 401, "refresh token is invalid, expired, or already used")
	}
	rec, err := s.refreshByTokenHash(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errIdentity("identity.refresh_revoked", 401, "refresh token is invalid, expired, or already used")
		}
		return nil, err
	}
	if rec.RevokedAt != nil || time.Now().UTC().After(rec.ExpiresAt) {
		_ = s.revokeFamily(ctx, rec.FamilyID)
		return nil, errIdentity("identity.refresh_revoked", 401, "refresh token is invalid, expired, or already used")
	}
	sess, err := s.sessionByID(ctx, rec.SessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errIdentity("identity.refresh_revoked", 401, "refresh token is invalid, expired, or already used")
		}
		return nil, err
	}
	if sess.RevokedAt != nil || time.Now().UTC().After(sess.ExpiresAt) {
		return nil, errIdentity("identity.refresh_revoked", 401, "refresh token is invalid, expired, or already used")
	}
	// A session bound to a revoked device cannot refresh: the
	// whole token family and the session are revoked, exactly as
	// on refresh-token reuse. A stale link (device row gone) is
	// not a revocation; a registry failure is an internal error,
	// never a silent pass.
	if sess.DeviceID != "" && s.devices != nil {
		status, err := s.devices.DeviceStatus(ctx, sess.DeviceID)
		if err != nil {
			if !errors.Is(err, ErrDeviceNotFound) {
				return nil, fmt.Errorf("identity: check device revocation: %w", err)
			}
		} else if status.IsRevoked {
			_ = s.revokeFamily(ctx, rec.FamilyID)
			return nil, errIdentity("identity.refresh_revoked", 401, "refresh token is invalid, expired, or already used")
		}
	}
	newSessionToken, err := newToken()
	if err != nil {
		return nil, err
	}
	newCSRF, err := newToken()
	if err != nil {
		return nil, err
	}
	newRefresh, err := newToken()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	newRefreshID := uuidString()
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("identity: begin refresh tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var tenantParam any
	if rec.TenantID != nil {
		tenantParam = *rec.TenantID
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO refresh_tokens (id, session_id, user_id, tenant_id, token_hash, family_id, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		newRefreshID, rec.SessionID, rec.UserID, tenantParam, hashToken(newRefresh), rec.FamilyID, now.Add(RefreshLifetime)); err != nil {
		return nil, fmt.Errorf("identity: create refresh token: %w", err)
	}
	// Link after the insert: replaced_by_token_id is a foreign key
	// to the new token row, so it must exist first.
	if _, err := tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1, replaced_by_token_id = $2, updated_at = now() WHERE id = $3`,
		now, newRefreshID, rec.ID); err != nil {
		return nil, fmt.Errorf("identity: revoke old refresh token: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE sessions SET token_hash = $1, csrf_token_hash = $2, expires_at = $3, last_seen_at = $4, updated_at = now()
		 WHERE id = $5 AND revoked_at IS NULL`,
		hashToken(newSessionToken), hashToken(newCSRF), now.Add(SessionLifetime), now, rec.SessionID); err != nil {
		return nil, fmt.Errorf("identity: rotate session: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("identity: commit refresh tx: %w", err)
	}
	sess.TokenHash = hashToken(newSessionToken)
	sess.ExpiresAt = now.Add(SessionLifetime)
	sess.LastSeenAt = now
	out := Session{ID: sess.ID, UserID: sess.UserID, DeviceLabel: sess.DeviceLabel, DeviceID: sess.DeviceID,
		CreatedAt: sess.CreatedAt, ExpiresAt: sess.ExpiresAt, LastSeenAt: sess.LastSeenAt}
	if sess.TenantID != "" {
		out.TenantID = sess.TenantID
	}
	_ = correlationID
	return &RefreshResult{
		Response:     RefreshResponse{Session: out, RefreshToken: newRefresh, CSRFToken: newCSRF},
		SessionToken: newSessionToken,
	}, nil
}

func (s *Service) refreshByTokenHash(ctx context.Context, tokenHash string) (refreshRecord, error) {
	var rec refreshRecord
	err := s.db.Pool().QueryRow(ctx,
		`SELECT id::text, session_id::text, user_id::text, tenant_id::text, token_hash,
		 family_id::text, expires_at, revoked_at, replaced_by_token_id::text
		 FROM refresh_tokens WHERE token_hash = $1`, tokenHash).Scan(
		&rec.ID, &rec.SessionID, &rec.UserID, &rec.TenantID, &rec.TokenHash,
		&rec.FamilyID, &rec.ExpiresAt, &rec.RevokedAt, &rec.ReplacedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return rec, pgx.ErrNoRows
		}
		return rec, fmt.Errorf("identity: find refresh token: %w", err)
	}
	return rec, nil
}

func (s *Service) sessionByID(ctx context.Context, id string) (sessionRecord, error) {
	return scanSessionRow(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, user_id::text, tenant_id::text, token_hash, csrf_token_hash,
		 device_label, device_id::text, created_at, expires_at, last_seen_at, revoked_at
		 FROM sessions WHERE id = $1`, id))
}

// revokeFamily revokes every refresh token and session in a token
// family. It is the precaution on refresh-token reuse.
func (s *Service) revokeFamily(ctx context.Context, familyID string) error {
	now := time.Now().UTC()
	if _, err := s.db.Pool().Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1, updated_at = now()
		 WHERE family_id = $2 AND revoked_at IS NULL`, now, familyID); err != nil {
		return fmt.Errorf("identity: revoke token family: %w", err)
	}
	if _, err := s.db.Pool().Exec(ctx,
		`UPDATE sessions SET revoked_at = $1, updated_at = now()
		 WHERE id IN (SELECT session_id FROM refresh_tokens WHERE family_id = $2) AND revoked_at IS NULL`,
		now, familyID); err != nil {
		return fmt.Errorf("identity: revoke family sessions: %w", err)
	}
	return nil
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
