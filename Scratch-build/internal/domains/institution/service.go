// Service is the institution domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant resolution comes from the
// authenticated session, never from a request parameter, header, or
// body field (ADR-011). Tenant-owned reads and writes filter on
// tenant_id at the query boundary; a record in another tenant does
// not exist from this tenant's point of view (404, never 403), so
// tenant membership cannot be probed.
package institution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Authenticator is the identity interface this domain consumes:
// session resolution and CSRF verification. It is satisfied by
// identity.Service. The institution domain never reads identity
// tables directly (DOMAIN_MAP section 3.1 upstream: identity).
type Authenticator interface {
	LoadSession(ctx context.Context, rawToken string) (*identity.AuthContext, error)
	VerifyCSRF(auth *identity.AuthContext, rawToken string) bool
}

// Service owns institution persistence and rules.
type Service struct {
	db     *database.DB
	outbox *database.PostgresOutbox
	auth   Authenticator
}

// NewService returns a Service bound to db, authenticating through
// auth. db must already have migrations applied; the server runs
// them at startup. auth must not be nil: without it no request can
// be authenticated, and every endpoint reports 503 instead.
func NewService(db *database.DB, auth Authenticator) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), auth: auth}
}

// Auth returns the authenticator, for handlers.
func (s *Service) Auth() Authenticator { return s.auth }

func errInst(code string, status int, message string) error {
	return apperrors.New("institution", code, status, message)
}

func errIdent(code string, status int, message string) error {
	return apperrors.New("identity", code, status, message)
}

func errValidation(message string) error {
	return errInst("institution.validation_failed", 400, message)
}

// uuidString formats a 128-bit hex id as a UUID string, for event
// ids and outbox dedup keys, which the event schemas type as uuid.
func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// normalizeRole lowercases a role name and turns spaces and dashes
// into underscores, matching identity's preset lookup, so
// "Institution administrator" and "institution_administrator"
// resolve to the same preset.
func normalizeRole(role string) string {
	r := strings.ToLower(strings.TrimSpace(role))
	r = strings.ReplaceAll(r, " ", "_")
	r = strings.ReplaceAll(r, "-", "_")
	return r
}

// institutionRolePermissions is the institution slice of the
// PRODUCT_SCOPE section 4.3 permissions matrix. Identity's preset
// table (internal/domains/identity/roles.go) is the authority for
// identity permissions and already grants most of these to the
// institution administrator and owner; this table is consulted
// after it, and exists because identity's table does not grant
// institution.profile.read to every staff role, which PRODUCT_SCOPE
// section 4.3 does ("All staff roles in scope, Auditor"). It never
// grants a permission identity's table denies to an assignment
// carrying explicit permissions: an assignment with explicit
// permissions keeps exactly those, and this table is not consulted
// for it. If identity's table ever gains the full institution
// matrix, this table becomes redundant and should be deleted.
var institutionRolePermissions = map[string][]string{
	"institution_owner": {"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage"},
	"institution_administrator": {"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage", "institution.audit.read"},
	"principal": {"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage"},
	"director": {"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage"},
	"campus_administrator":        {"institution.profile.read", "institution.campus.manage"},
	"academic_coordinator":        {"institution.profile.read"},
	"teacher":                     {"institution.profile.read"},
	"class_teacher":               {"institution.profile.read"},
	"accountant":                  {"institution.profile.read"},
	"librarian":                   {"institution.profile.read"},
	"transport_manager":           {"institution.profile.read"},
	"hostel_warden":               {"institution.profile.read"},
	"security":                    {"institution.profile.read"},
	"hr_staff_administrator":      {"institution.profile.read"},
	"it_operations_administrator": {"institution.profile.read"},
	"it_administrator":            {"institution.profile.read"},
	"auditor":                     {"institution.profile.read", "institution.audit.read"},
}

// hasPermission reports whether one membership grants permission in
// its tenant. Explicit permissions on an assignment are exact: they
// are the assignment's whole permission set. Otherwise the identity
// preset table applies first, then the institution preset table.
func hasPermission(m identity.Membership, permission string) bool {
	for _, a := range m.Roles {
		if len(a.Permissions) > 0 {
			for _, p := range a.Permissions {
				if p == permission {
					return true
				}
			}
			continue
		}
		single := identity.Membership{Roles: []identity.RoleAssignment{a}}
		if identity.HasPermission(single, permission) {
			return true
		}
		for _, p := range institutionRolePermissions[normalizeRole(a.Role)] {
			if p == permission {
				return true
			}
		}
	}
	return false
}

// isPlatformOwner reports whether any active membership of the
// caller carries the platform-owner role, or the explicit
// platform.tenant.create permission from the contract
// (x-required-permission on POST /tenants, activate, suspend).
// Platform operators are not bound to one tenant: the check scans
// every membership, not just the active one, because a platform
// session may have no active tenant at all.
func isPlatformOwner(auth *identity.AuthContext) bool {
	for _, m := range auth.Memberships {
		if m.Status != "active" {
			continue
		}
		if hasPermission(m, "platform.tenant.create") {
			return true
		}
		for _, a := range m.Roles {
			if normalizeRole(a.Role) == "platform_owner" {
				return true
			}
		}
	}
	return false
}

// isPlatformReader reports whether the caller may read any tenant
// by id (GET /tenants/{tenantId}): platform-owner and
// platform-support roles only, per the contract.
func isPlatformReader(auth *identity.AuthContext) bool {
	if isPlatformOwner(auth) {
		return true
	}
	for _, m := range auth.Memberships {
		if m.Status != "active" {
			continue
		}
		for _, a := range m.Roles {
			if normalizeRole(a.Role) == "platform_support" {
				return true
			}
		}
	}
	return false
}

// requireSessionTenant resolves the session tenant and the
// permission for one tenant-scoped operation. A session with no
// active tenant, or without the permission in that tenant, is
// forbidden (identity.forbidden, 403), matching the contract.
func requireSessionTenant(auth *identity.AuthContext, permission string) (string, error) {
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return "", errIdent("identity.forbidden", 403, "no active tenant for this session")
	}
	if auth.ActiveMembership == nil || !hasPermission(*auth.ActiveMembership, permission) {
		return "", errIdent("identity.forbidden", 403, "Permission "+permission+" is required.")
	}
	return tenant, nil
}

func validEmail(email string) bool {
	email = strings.TrimSpace(email)
	if len(email) < 3 || len(email) > 254 {
		return false
	}
	at := strings.Index(email, "@")
	return at > 0 && at < len(email)-1 && !strings.Contains(email, " ")
}

func validTenantType(t string) bool {
	switch t {
	case "school", "college", "university", "hostel":
		return true
	}
	return false
}

// validStatusTransition enforces the contract lifecycle for
// academic years and terms: draft may become active or closed,
// active may become closed, closed is read-only history.
func validStatusTransition(current, next string) bool {
	if next == current {
		return true
	}
	switch current {
	case "draft":
		return next == "active" || next == "closed"
	case "active":
		return next == "closed"
	case "closed":
		return false
	}
	return false
}

func scanTenant(row pgx.Row) (Tenant, error) {
	var t Tenant
	err := row.Scan(&t.ID, &t.LegalName, &t.ShortName, &t.Type, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func scanCampus(row pgx.Row) (Campus, error) {
	var c Campus
	var address *string
	err := row.Scan(&c.ID, &c.TenantID, &c.Name, &c.Code, &c.Timezone, &address, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return c, err
	}
	if address != nil {
		c.Address = *address
	}
	return c, nil
}

func scanYear(row pgx.Row) (AcademicYear, error) {
	var y AcademicYear
	var campusID *string
	var starts, ends time.Time
	err := row.Scan(&y.ID, &y.TenantID, &campusID, &y.Name, &starts, &ends, &y.Status, &y.CreatedAt, &y.UpdatedAt)
	if err != nil {
		return y, err
	}
	y.CampusID = campusID
	y.StartsOn = Date{starts}
	y.EndsOn = Date{ends}
	return y, nil
}

func scanTerm(row pgx.Row) (Term, error) {
	var t Term
	var starts, ends time.Time
	err := row.Scan(&t.ID, &t.TenantID, &t.AcademicYearID, &t.Name, &starts, &ends, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return t, err
	}
	t.StartsOn = Date{starts}
	t.EndsOn = Date{ends}
	return t, nil
}

func scanHoliday(row pgx.Row) (Holiday, error) {
	var h Holiday
	var campusID *string
	var starts, ends time.Time
	err := row.Scan(&h.ID, &h.TenantID, &h.AcademicYearID, &campusID, &h.Name, &starts, &ends, &h.CreatedAt, &h.UpdatedAt)
	if err != nil {
		return h, err
	}
	h.CampusID = campusID
	h.StartsOn = Date{starts}
	h.EndsOn = Date{ends}
	return h, nil
}

// tenantByID reads one tenant row by id, platform-wide (no tenant
// scoping: the caller is a platform operator naming the tenant
// being administered, or the session-tenant reader below).
func (s *Service) tenantByID(ctx context.Context, tenantID string) (Tenant, error) {
	t, err := scanTenant(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, legal_name, short_name, type, status, created_at, updated_at
		 FROM tenants WHERE id = $1`, tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return t, errInst("institution.tenant_not_found", 404, "No tenant with this id exists.")
		}
		return t, fmt.Errorf("institution: find tenant: %w", err)
	}
	return t, nil
}

// TenantByID is the published tenant-registry read other domains
// use (DOMAIN_MAP section 3.1): tenant by ID, no session needed
// because the caller has already authorized the read.
func (s *Service) TenantByID(ctx context.Context, tenantID string) (Tenant, error) {
	return s.tenantByID(ctx, tenantID)
}

// ListTenants is the published platform-wide tenant directory read
// for the platform (Owner console) domain. No session: the caller
// (the platform module) has already verified a platform operator.
// ponytail: capped at 1000 rows, add pagination when tenants outgrow it.
func (s *Service) ListTenants(ctx context.Context) ([]Tenant, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, legal_name, short_name, type, status, created_at, updated_at
		 FROM tenants ORDER BY legal_name LIMIT 1000`)
	if err != nil {
		return nil, fmt.Errorf("institution: list tenants: %w", err)
	}
	defer rows.Close()
	var out []Tenant
	for rows.Next() {
		t, err := scanTenant(rows)
		if err != nil {
			return nil, fmt.Errorf("institution: scan tenant: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreateTenant onboards a new tenant. Platform-owner only. The
// tenant starts as pending_approval and becomes active only
// through ActivateTenant. A version-1 configuration row is created
// in the same transaction, and institution.tenant.created is
// appended to the outbox in that transaction.
func (s *Service) CreateTenant(ctx context.Context, auth *identity.AuthContext, req TenantCreateRequest, correlationID string) (*Tenant, error) {
	if !isPlatformOwner(auth) {
		return nil, errIdent("identity.forbidden", 403, "Platform-owner role required.")
	}
	legalName := strings.TrimSpace(req.LegalName)
	if legalName == "" || len(legalName) > 256 {
		return nil, errValidation("legal_name is required and must be at most 256 characters")
	}
	if len(req.ShortName) > 64 {
		return nil, errValidation("short_name must be at most 64 characters")
	}
	if !validTenantType(req.Type) {
		return nil, errValidation("type must be school, college, university, or hostel")
	}
	if req.ContactEmail != "" && !validEmail(req.ContactEmail) {
		return nil, errValidation("contact_email is invalid")
	}
	now := time.Now().UTC()
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("institution: begin create tenant tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var t Tenant
	err = tx.QueryRow(ctx,
		`INSERT INTO tenants (legal_name, short_name, type, status, address, contact_email, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, 'pending_approval', $4, $5, $6, $6)
		 RETURNING id::text, legal_name, short_name, type, status, created_at, updated_at`,
		legalName, req.ShortName, req.Type, req.Address, req.ContactEmail, auth.User.ID).Scan(
		&t.ID, &t.LegalName, &t.ShortName, &t.Type, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("institution: create tenant: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO tenant_configs (tenant_id, config_version, sections) VALUES ($1, 1, '{}'::jsonb)`,
		t.ID); err != nil {
		return nil, fmt.Errorf("institution: create tenant config: %w", err)
	}
	if err := s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "institution.tenant.created", EventVersion: 1,
		TenantID: t.ID, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"tenant_id": t.ID, "tenant_type": t.Type,
			"legal_name": t.LegalName, "created_by_user_id": auth.User.ID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("institution: commit create tenant tx: %w", err)
	}
	return &t, nil
}

// GetTenant reads one tenant by id. Platform-owner and
// platform-support roles only; the path names the tenant being
// administered, not the caller's session tenant.
func (s *Service) GetTenant(ctx context.Context, auth *identity.AuthContext, tenantID string) (*Tenant, error) {
	if !isPlatformReader(auth) {
		return nil, errIdent("identity.forbidden", 403, "Platform role required.")
	}
	t, err := s.tenantByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// ActivateTenant moves a pending_approval tenant to active. Any
// other status is a conflict: only a pending tenant can be
// activated. Activation does not re-emit institution.tenant.created.
func (s *Service) ActivateTenant(ctx context.Context, auth *identity.AuthContext, tenantID string) (*Tenant, error) {
	if !isPlatformOwner(auth) {
		return nil, errIdent("identity.forbidden", 403, "Platform-owner role required.")
	}
	t, err := s.tenantByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if t.Status != "pending_approval" {
		return nil, errInst("institution.tenant_not_pending", 409, "Only a pending_approval tenant can be activated.")
	}
	if err := s.db.Pool().QueryRow(ctx,
		`UPDATE tenants SET status = 'active', updated_at = now(), updated_by_user_id = $1
		 WHERE id = $2 RETURNING id::text, legal_name, short_name, type, status, created_at, updated_at`,
		auth.User.ID, tenantID).Scan(&t.ID, &t.LegalName, &t.ShortName, &t.Type, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, fmt.Errorf("institution: activate tenant: %w", err)
	}
	return &t, nil
}

// SuspendTenant moves an active tenant to suspended. Any other
// status is a conflict: only an active tenant can be suspended.
func (s *Service) SuspendTenant(ctx context.Context, auth *identity.AuthContext, tenantID string) (*Tenant, error) {
	if !isPlatformOwner(auth) {
		return nil, errIdent("identity.forbidden", 403, "Platform-owner role required.")
	}
	t, err := s.tenantByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if t.Status != "active" {
		return nil, errInst("institution.tenant_not_active", 409, "Only an active tenant can be suspended.")
	}
	if err := s.db.Pool().QueryRow(ctx,
		`UPDATE tenants SET status = 'suspended', updated_at = now(), updated_by_user_id = $1
		 WHERE id = $2 RETURNING id::text, legal_name, short_name, type, status, created_at, updated_at`,
		auth.User.ID, tenantID).Scan(&t.ID, &t.LegalName, &t.ShortName, &t.Type, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, fmt.Errorf("institution: suspend tenant: %w", err)
	}
	return &t, nil
}

// GetSessionTenant reads the institution profile of the session tenant.
func (s *Service) GetSessionTenant(ctx context.Context, auth *identity.AuthContext) (*Tenant, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return nil, err
	}
	t, err := s.tenantByID(ctx, tenant)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// UpdateSessionTenant updates the allowlisted profile fields of
// the session tenant (legal_name, short_name only). Status changes
// go through the platform activate/suspend endpoints.
func (s *Service) UpdateSessionTenant(ctx context.Context, auth *identity.AuthContext, req TenantUpdateRequest) (*Tenant, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.manage")
	if err != nil {
		return nil, err
	}
	if req.LegalName == nil && req.ShortName == nil {
		return nil, errValidation("at least one updatable field is required")
	}
	t, err := s.tenantByID(ctx, tenant)
	if err != nil {
		return nil, err
	}
	if req.LegalName != nil {
		name := strings.TrimSpace(*req.LegalName)
		if name == "" || len(name) > 256 {
			return nil, errValidation("legal_name must be non-empty and at most 256 characters")
		}
		t.LegalName = name
	}
	if req.ShortName != nil {
		if len(*req.ShortName) > 64 {
			return nil, errValidation("short_name must be at most 64 characters")
		}
		t.ShortName = *req.ShortName
	}
	if err := s.db.Pool().QueryRow(ctx,
		`UPDATE tenants SET legal_name = $1, short_name = $2, updated_at = now(), updated_by_user_id = $3
		 WHERE id = $4 RETURNING id::text, legal_name, short_name, type, status, created_at, updated_at`,
		t.LegalName, t.ShortName, auth.User.ID, tenant).Scan(
		&t.ID, &t.LegalName, &t.ShortName, &t.Type, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, fmt.Errorf("institution: update tenant: %w", err)
	}
	return &t, nil
}

// knownDomains are the DOMAIN_MAP domain names a tenant may enable.
var knownDomains = map[string]bool{
	"institution": true, "identity": true, "admissions": true,
	"students": true, "guardians": true, "academics": true,
	"timetable": true, "attendance": true, "assessment": true,
	"finance": true, "communication": true, "notifications": true,
	"hostel": true, "library": true, "transport": true,
	"facilities": true, "hr": true, "analytics": true,
	"audit": true, "support": true,
}

// sectionsFromRow decodes the stored sections object into a config
// response. Missing sections stay absent, per the contract.
func sectionsIntoConfig(tenantID string, version int, raw []byte, updatedAt time.Time, updatedBy string) (InstitutionConfig, error) {
	cfg := InstitutionConfig{TenantID: tenantID, ConfigVersion: version, UpdatedAt: updatedAt, UpdatedByUserID: updatedBy}
	if len(raw) == 0 {
		return cfg, nil
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(raw, &sections); err != nil {
		return cfg, fmt.Errorf("institution: decode config sections: %w", err)
	}
	cfg.AcademicCalendar = sections["academic_calendar"]
	cfg.AcademicStruct = sections["academic_structure"]
	cfg.Branding = sections["branding"]
	cfg.Communication = sections["communication"]
	cfg.Finance = sections["finance"]
	cfg.Grading = sections["grading"]
	cfg.Hostel = sections["hostel"]
	cfg.Identity = sections["identity"]
	cfg.Notifications = sections["notifications"]
	cfg.PlansAndLimits = sections["plans_and_limits"]
	cfg.Policies = sections["policies"]
	if rawModules, ok := sections["modules_enabled"]; ok {
		var modules []string
		if err := json.Unmarshal(rawModules, &modules); err != nil {
			return cfg, fmt.Errorf("institution: decode modules_enabled: %w", err)
		}
		cfg.ModulesEnabled = modules
	}
	return cfg, nil
}

// GetConfig reads the configuration of the session tenant, with
// its current config_version. A tenant with no stored row (only
// possible for a tenant that predates the config table) reads as
// the version-1 baseline with no sections set.
func (s *Service) GetConfig(ctx context.Context, auth *identity.AuthContext) (*InstitutionConfig, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return nil, err
	}
	var version int
	var raw []byte
	var updatedAt time.Time
	var updatedBy *string
	err = s.db.Pool().QueryRow(ctx,
		`SELECT config_version, sections, updated_at, updated_by_user_id::text
		 FROM tenant_configs WHERE tenant_id = $1`, tenant).Scan(&version, &raw, &updatedAt, &updatedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			cfg := InstitutionConfig{TenantID: tenant, ConfigVersion: 1, UpdatedAt: time.Now().UTC()}
			return &cfg, nil
		}
		return nil, fmt.Errorf("institution: read config: %w", err)
	}
	by := ""
	if updatedBy != nil {
		by = *updatedBy
	}
	cfg, err := sectionsIntoConfig(tenant, version, raw, updatedAt, by)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// UpdateConfig applies a partial configuration update to the
// session tenant. Every accepted change increments config_version,
// writes one config history entry, and emits
// institution.config.changed, all in one transaction. An empty
// update performs no write and returns 400 (ADR-013: an
// unperformed write never returns success).
func (s *Service) UpdateConfig(ctx context.Context, auth *identity.AuthContext, req ConfigUpdateRequest, correlationID string) (*InstitutionConfig, error) {
	tenant, err := requireSessionTenant(auth, "institution.config.manage")
	if err != nil {
		return nil, err
	}
	changed := map[string]json.RawMessage{}
	addSection := func(name string, raw *json.RawMessage) error {
		if raw == nil {
			return nil
		}
		trimmed := strings.TrimSpace(string(*raw))
		if !strings.HasPrefix(trimmed, "{") {
			return errValidation("configuration section " + name + " must be a JSON object")
		}
		changed[name] = *raw
		return nil
	}
	for _, pair := range []struct {
		name string
		raw  *json.RawMessage
	}{
		{"academic_calendar", req.AcademicCalendar},
		{"academic_structure", req.AcademicStruct},
		{"branding", req.Branding},
		{"communication", req.Communication},
		{"finance", req.Finance},
		{"grading", req.Grading},
		{"hostel", req.Hostel},
		{"identity", req.Identity},
		{"notifications", req.Notifications},
		{"plans_and_limits", req.PlansAndLimits},
		{"policies", req.Policies},
	} {
		if err := addSection(pair.name, pair.raw); err != nil {
			return nil, err
		}
	}
	if req.ModulesEnabled != nil {
		for _, domain := range *req.ModulesEnabled {
			if !knownDomains[domain] {
				return nil, errValidation("modules_enabled names unknown domain " + domain)
			}
		}
		raw, err := json.Marshal(*req.ModulesEnabled)
		if err != nil {
			return nil, errValidation("modules_enabled is invalid")
		}
		changed["modules_enabled"] = raw
	}
	if len(changed) == 0 {
		return nil, errValidation("no configuration sections were provided")
	}
	changedNames := make([]string, 0, len(changed))
	for name := range changed {
		changedNames = append(changedNames, name)
	}
	sort.Strings(changedNames)

	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("institution: begin config tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var current []byte
	err = tx.QueryRow(ctx,
		`SELECT sections FROM tenant_configs WHERE tenant_id = $1 FOR UPDATE`, tenant).Scan(&current)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("institution: lock config: %w", err)
	}
	sections := map[string]json.RawMessage{}
	if len(current) > 0 {
		if err := json.Unmarshal(current, &sections); err != nil {
			return nil, fmt.Errorf("institution: decode config sections: %w", err)
		}
	}
	for name, raw := range changed {
		sections[name] = raw
	}
	merged, err := json.Marshal(sections)
	if err != nil {
		return nil, errValidation("configuration sections are invalid")
	}
	now := time.Now().UTC()
	var version int
	var updatedAt time.Time
	var updatedBy *string
	err = tx.QueryRow(ctx,
		`INSERT INTO tenant_configs (tenant_id, config_version, sections, updated_at, updated_by_user_id)
		 VALUES ($1, 2, $2, $3, $4)
		 ON CONFLICT (tenant_id) DO UPDATE
		   SET config_version = tenant_configs.config_version + 1,
		       sections = EXCLUDED.sections,
		       updated_at = EXCLUDED.updated_at,
		       updated_by_user_id = EXCLUDED.updated_by_user_id
		 RETURNING config_version, updated_at, updated_by_user_id::text`,
		tenant, merged, now, auth.User.ID).Scan(&version, &updatedAt, &updatedBy)
	if err != nil {
		return nil, fmt.Errorf("institution: update config: %w", err)
	}
	auditID := uuidString()
	if _, err := tx.Exec(ctx,
		`INSERT INTO config_history (id, tenant_id, config_version, actor_user_id, changed_sections, workflow, changed_at)
		 VALUES ($1, $2, $3, $4, $5, 'tenant_config_update', $6)`,
		auditID, tenant, version, auth.User.ID, changedNames, now); err != nil {
		return nil, fmt.Errorf("institution: write config history: %w", err)
	}
	if err := s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "institution.config.changed", EventVersion: 1,
		TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"tenant_id": tenant, "config_version": version,
			"changed_sections": changedNames, "actor_user_id": auth.User.ID,
			"audit_entry_id": auditID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("institution: commit config tx: %w", err)
	}
	by := ""
	if updatedBy != nil {
		by = *updatedBy
	}
	cfg, err := sectionsIntoConfig(tenant, version, merged, updatedAt, by)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// ListConfigHistory reads the audit history of configuration
// changes for the session tenant, newest first.
func (s *Service) ListConfigHistory(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (ConfigHistoryResponse, error) {
	tenant, err := requireSessionTenant(auth, "institution.audit.read")
	if err != nil {
		return ConfigHistoryResponse{}, err
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return ConfigHistoryResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM config_history WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return ConfigHistoryResponse{}, fmt.Errorf("institution: count config history: %w", err)
	}
	rows, err := q.Query(ctx,
		`SELECT id::text, tenant_id::text, actor_user_id::text, changed_at, changed_sections, config_version, workflow
		 FROM config_history WHERE tenant_id = $1
		 ORDER BY changed_at DESC, id DESC LIMIT $2 OFFSET $3`,
		pageSize, (page-1)*pageSize)
	if err != nil {
		return ConfigHistoryResponse{}, fmt.Errorf("institution: list config history: %w", err)
	}
	defer rows.Close()
	data := []ConfigHistoryEntry{}
	for rows.Next() {
		var e ConfigHistoryEntry
		if err := rows.Scan(&e.AuditEntryID, &e.TenantID, &e.ActorUserID, &e.ChangedAt, &e.ChangedSections, &e.ConfigVersion, &e.Workflow); err != nil {
			return ConfigHistoryResponse{}, fmt.Errorf("institution: scan config history: %w", err)
		}
		if e.ChangedSections == nil {
			e.ChangedSections = []string{}
		}
		data = append(data, e)
	}
	if err := rows.Err(); err != nil {
		return ConfigHistoryResponse{}, err
	}
	return ConfigHistoryResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}
