// Staff accounts: list the people who work in the active tenant,
// change what they do, and switch their access off or on. Parents
// and students are not staff and are managed with their records.
package identity

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// StaffMember is one staff account in the active tenant.
type StaffMember struct {
	ID          string           `json:"id"`
	Email       string           `json:"email"`
	DisplayName string           `json:"display_name"`
	Roles       []RoleAssignment `json:"roles"`
	Status      string           `json:"status"`
	CreatedAt   time.Time        `json:"created_at"`
}

type StaffListResponse struct {
	Data       []StaffMember  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// StaffUpdateRequest changes roles, access, or both.
type StaffUpdateRequest struct {
	Roles  []RoleAssignment `json:"roles,omitempty"`
	Status string           `json:"status,omitempty"`
}

const staffWhere = `m.tenant_id = $1 AND EXISTS (SELECT 1 FROM jsonb_array_elements(m.roles) r WHERE lower(r->>'role') NOT IN ('parent', 'student'))`

func requireActive(auth *AuthContext, permission string) (string, error) {
	tenant := auth.ActiveTenantID()
	if tenant == "" || !HasPermission(*auth.ActiveMembership, permission) {
		return "", errIdentity("identity.forbidden", 403, "not permitted to manage staff in this tenant")
	}
	return tenant, nil
}

// noPlatformRoles: platform roles span every tenant and are granted
// only out of band, never by a tenant administrator.
func noPlatformRoles(roles []RoleAssignment) error {
	for _, r := range roles {
		if strings.HasPrefix(normalizeRole(r.Role), "platform_") {
			return errIdentity("identity.forbidden", 403, "platform roles cannot be assigned here")
		}
	}
	return nil
}

func scanStaff(row pgx.Row) (StaffMember, error) {
	var m StaffMember
	var raw []byte
	err := row.Scan(&m.ID, &m.Email, &m.DisplayName, &raw, &m.Status, &m.CreatedAt)
	m.Roles = parseRoles(raw)
	return m, err
}

const staffColumns = `u.id::text, u.email, u.display_name, m.roles, m.status, m.created_at`

// ListStaff lists staff accounts by name. It needs identity.user.read.
func (s *Service) ListStaff(ctx context.Context, auth *AuthContext, status string, page, pageSize int) (StaffListResponse, error) {
	out := StaffListResponse{Data: []StaffMember{}}
	tenant, err := requireActive(auth, "identity.user.read")
	if err != nil {
		return out, err
	}
	if status != "" && status != "active" && status != "suspended" {
		return out, errIdentity("identity.validation_failed", 400, "status is invalid")
	}
	from := ` FROM user_tenant_memberships m JOIN users u ON u.id = m.user_id WHERE ` + staffWhere + ` AND ($2 = '' OR m.status = $2)`
	var total int
	if err := s.db.Pool().QueryRow(ctx, `SELECT count(*)`+from, tenant, status).Scan(&total); err != nil {
		return out, fmt.Errorf("identity: count staff: %w", err)
	}
	out.Pagination = paginate(page, pageSize, total)
	rows, err := s.db.Pool().Query(ctx, `SELECT `+staffColumns+from+` ORDER BY lower(u.display_name), u.id LIMIT $3 OFFSET $4`, tenant, status, pageSize, (page-1)*pageSize)
	if err != nil {
		return out, fmt.Errorf("identity: list staff: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		m, err := scanStaff(rows)
		if err != nil {
			return out, fmt.Errorf("identity: scan staff: %w", err)
		}
		out.Data = append(out.Data, m)
	}
	return out, rows.Err()
}

// UpdateStaff changes a staff member's roles or access. Nobody can
// change their own account here, so a school always keeps the
// administrator who is acting. Suspending ends every open session.
func (s *Service) UpdateStaff(ctx context.Context, auth *AuthContext, userID string, req StaffUpdateRequest, correlationID string) (*StaffMember, error) {
	tenant, err := requireActive(auth, "identity.user.manage")
	if err != nil {
		return nil, err
	}
	if !validUUID(userID) {
		return nil, errIdentity("identity.validation_failed", 400, "user id is not a valid UUID")
	}
	if userID == auth.User.ID {
		return nil, errIdentity("identity.own_account", 409, "You cannot change your own access. Ask another administrator.")
	}
	if req.Roles == nil && req.Status == "" {
		return nil, errIdentity("identity.validation_failed", 400, "nothing to change")
	}
	if req.Status != "" && req.Status != "active" && req.Status != "suspended" {
		return nil, errIdentity("identity.validation_failed", 400, "status is invalid")
	}
	if req.Roles != nil {
		if _, err := requireActive(auth, "identity.role.assign"); err != nil {
			return nil, err
		}
		if err := validateRoles(req.Roles); err != nil {
			return nil, err
		}
		if err := noPlatformRoles(req.Roles); err != nil {
			return nil, err
		}
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("identity: begin staff tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	m, err := scanStaff(tx.QueryRow(ctx, `SELECT `+staffColumns+` FROM user_tenant_memberships m JOIN users u ON u.id = m.user_id
		WHERE `+staffWhere+` AND m.user_id = $2 FOR UPDATE OF m`, tenant, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errIdentity("identity.user_not_found", 404, "no staff member with this id works in this school")
	}
	if err != nil {
		return nil, fmt.Errorf("identity: find staff: %w", err)
	}
	if err := noPlatformRoles(m.Roles); err != nil {
		return nil, err
	}
	if req.Roles != nil {
		m.Roles = req.Roles
	}
	if req.Status != "" {
		m.Status = req.Status
	}
	raw, err := rolesJSON(m.Roles)
	if err != nil {
		return nil, errIdentity("identity.validation_failed", 400, "roles are invalid")
	}
	if _, err := tx.Exec(ctx, `UPDATE user_tenant_memberships SET roles = $3, status = $4, updated_at = now(), updated_by_user_id = $5
		WHERE tenant_id = $1 AND user_id = $2`, tenant, userID, raw, m.Status, auth.User.ID); err != nil {
		return nil, fmt.Errorf("identity: update staff: %w", err)
	}
	if m.Status == "suspended" {
		if err := s.revokeTenantSessionsTx(ctx, tx, tenant, userID, auth.User.ID, correlationID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("identity: commit staff tx: %w", err)
	}
	return &m, nil
}

func (s *Service) revokeTenantSessionsTx(ctx context.Context, tx pgx.Tx, tenant, userID, by, correlationID string) error {
	rows, err := tx.Query(ctx, `SELECT id::text FROM sessions WHERE tenant_id = $1 AND user_id = $2 AND revoked_at IS NULL`, tenant, userID)
	if err != nil {
		return fmt.Errorf("identity: list staff sessions: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("identity: scan staff sessions: %w", err)
	}
	for _, id := range ids {
		if err := s.revokeSessionTx(ctx, tx, sessionRecord{Session: Session{ID: id, UserID: userID, TenantID: tenant}}, by, "access removed", correlationID); err != nil {
			return err
		}
	}
	return nil
}

// alreadyMember reports whether an email already has active access,
// so an invitation cannot silently replace that person's roles.
func (s *Service) alreadyMember(ctx context.Context, tenant, email string) (bool, error) {
	var ok bool
	err := s.db.Pool().QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_tenant_memberships m JOIN users u ON u.id = m.user_id
		WHERE m.tenant_id = $1 AND lower(u.email) = $2 AND m.status = 'active')`, tenant, email).Scan(&ok)
	return ok, err
}

func (h *handler) staffList(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListStaff(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) staffUpdate(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil || !h.requireCSRF(w, r, auth) {
		return
	}
	var req StaffUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	res, err := h.svc.UpdateStaff(r.Context(), auth, r.PathValue("userId"), req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// invitationCreated is the create response: the invitation plus the
// one-time accept token. The product sends no email yet, so the
// inviter passes the link on. The token is shown once, only here.
type invitationCreated struct {
	Invitation
	AcceptToken string `json:"accept_token"`
}
