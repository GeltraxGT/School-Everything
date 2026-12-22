// Invitations: invite a user into the session tenant, list and
// cancel invitations, and accept an invitation to create an
// account. The acceptance token is stored only as a hash. The
// create response returns it once to the inviter, who passes the link
// on; no list or read returns it. Someone who already has an account
// must give its current password, so holding a link is never enough
// to enter an existing account. Accepting creates the user, the
// membership, and a session in one transaction, and appends
// identity.user.created to the outbox in that same transaction.
package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
)

// CreateInvitation invites a user into the active tenant. It needs
// identity.user.invite and, for the assigned roles,
// identity.role.assign, both resolved from the caller's membership.
// The raw acceptance token is returned once, to the inviter.
func (s *Service) CreateInvitation(ctx context.Context, auth *AuthContext, req InvitationCreateRequest, correlationID string) (*Invitation, string, error) {
	_ = correlationID
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return nil, "", errIdentity("identity.forbidden", 403, "no active tenant for this session")
	}
	if auth.ActiveMembership == nil || !HasPermission(*auth.ActiveMembership, "identity.user.invite") {
		return nil, "", errIdentity("identity.forbidden", 403, "not permitted to invite users in this tenant")
	}
	if len(req.Roles) > 0 && !HasPermission(*auth.ActiveMembership, "identity.role.assign") {
		return nil, "", errIdentity("identity.forbidden", 403, "not permitted to assign roles in this tenant")
	}
	email := normalizeEmail(req.Email)
	if !validEmail(email) {
		return nil, "", errIdentity("identity.validation_failed", 400, "email is invalid")
	}
	if err := noPlatformRoles(req.Roles); err != nil {
		return nil, "", err
	}
	if err := validateRoles(req.Roles); err != nil {
		return nil, "", err
	}
	if member, err := s.alreadyMember(ctx, tenant, email); err != nil {
		return nil, "", fmt.Errorf("identity: check member: %w", err)
	} else if member {
		return nil, "", errIdentity("identity.already_member", 409, "This email already has access. Change their role in the staff list instead.")
	}
	days := req.ExpiresInDays
	if days == 0 {
		days = 7
	}
	if days < 1 || days > 30 {
		return nil, "", errIdentity("identity.validation_failed", 400, "expires_in_days must be between 1 and 30")
	}
	raw, err := rolesJSON(req.Roles)
	if err != nil {
		return nil, "", errIdentity("identity.validation_failed", 400, "roles are invalid")
	}
	token, err := newToken()
	if err != nil {
		return nil, "", err
	}
	now := time.Now().UTC()
	var inv Invitation
	var rolesRaw []byte
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO invitations (tenant_id, email, display_name, roles, status, token_hash, expires_at, invited_by_user_id, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, 'pending', $5, $6, $7, $7, $7)
		 RETURNING id::text, tenant_id::text, email, display_name, roles, status, created_at, expires_at, invited_by_user_id::text`,
		tenant, email, req.DisplayName, raw, hashToken(token), now.Add(time.Duration(days)*24*time.Hour), auth.User.ID).Scan(
		&inv.ID, &inv.TenantID, &inv.Email, &inv.DisplayName, &rolesRaw, &inv.Status, &inv.CreatedAt, &inv.ExpiresAt, &inv.InvitedByUserID)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, "", errIdentity("identity.invitation_exists", 409, "a pending invitation already exists for this email in this tenant")
		}
		return nil, "", fmt.Errorf("identity: create invitation: %w", err)
	}
	inv.Roles = parseRoles(rolesRaw)
	return &inv, token, nil
}

// ListInvitations returns invitations in the active tenant, newest
// first. It needs identity.user.read in that tenant.
func (s *Service) ListInvitations(ctx context.Context, auth *AuthContext, page, pageSize int) (InvitationListResponse, error) {
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return InvitationListResponse{}, errIdentity("identity.forbidden", 403, "no active tenant for this session")
	}
	if auth.ActiveMembership == nil || !HasPermission(*auth.ActiveMembership, "identity.user.read") {
		return InvitationListResponse{}, errIdentity("identity.forbidden", 403, "not permitted to read invitations in this tenant")
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return InvitationListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM invitations WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return InvitationListResponse{}, fmt.Errorf("identity: count invitations: %w", err)
	}
	rows, err := q.Query(ctx,
		`SELECT id::text, tenant_id::text, email, display_name, roles, status, created_at, expires_at, invited_by_user_id::text
		 FROM invitations WHERE tenant_id = $1
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		pageSize, (page-1)*pageSize)
	if err != nil {
		return InvitationListResponse{}, fmt.Errorf("identity: list invitations: %w", err)
	}
	defer rows.Close()
	data := []Invitation{}
	for rows.Next() {
		var inv Invitation
		var rolesRaw []byte
		var invitedBy *string
		if err := rows.Scan(&inv.ID, &inv.TenantID, &inv.Email, &inv.DisplayName, &rolesRaw, &inv.Status, &inv.CreatedAt, &inv.ExpiresAt, &invitedBy); err != nil {
			return InvitationListResponse{}, fmt.Errorf("identity: scan invitation: %w", err)
		}
		if invitedBy != nil {
			inv.InvitedByUserID = *invitedBy
		}
		inv.Roles = parseRoles(rolesRaw)
		data = append(data, inv)
	}
	if err := rows.Err(); err != nil {
		return InvitationListResponse{}, err
	}
	return InvitationListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CancelInvitation cancels a pending invitation in the active
// tenant. It needs identity.user.manage. Terminal states cannot be
// cancelled.
func (s *Service) CancelInvitation(ctx context.Context, auth *AuthContext, invitationID string) (*Invitation, error) {
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return nil, errIdentity("identity.forbidden", 403, "no active tenant for this session")
	}
	if auth.ActiveMembership == nil || !HasPermission(*auth.ActiveMembership, "identity.user.manage") {
		return nil, errIdentity("identity.forbidden", 403, "not permitted to manage users in this tenant")
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx,
		`SELECT id::text, tenant_id::text, email, display_name, roles, status, created_at, expires_at, invited_by_user_id::text
		 FROM invitations WHERE tenant_id = $1 AND id = $2`, invitationID)
	if err != nil {
		return nil, fmt.Errorf("identity: find invitation: %w", err)
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, errIdentity("identity.invitation_not_found", 404, "no invitation with this id exists in the session tenant")
	}
	var inv Invitation
	var rolesRaw []byte
	var invitedBy *string
	if err := rows.Scan(&inv.ID, &inv.TenantID, &inv.Email, &inv.DisplayName, &rolesRaw, &inv.Status, &inv.CreatedAt, &inv.ExpiresAt, &invitedBy); err != nil {
		return nil, fmt.Errorf("identity: scan invitation: %w", err)
	}
	if invitedBy != nil {
		inv.InvitedByUserID = *invitedBy
	}
	inv.Roles = parseRoles(rolesRaw)
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if inv.Status != "pending" {
		return nil, errIdentity("identity.invitation_not_pending", 409, "only a pending invitation can be cancelled")
	}
	if _, err := s.db.Pool().Exec(ctx,
		`UPDATE invitations SET status = 'cancelled', updated_at = now(), updated_by_user_id = $1
		 WHERE id = $2 AND tenant_id = $3 AND status = 'pending'`,
		auth.User.ID, invitationID, tenant); err != nil {
		return nil, fmt.Errorf("identity: cancel invitation: %w", err)
	}
	inv.Status = "cancelled"
	return &inv, nil
}

// AcceptInvitation accepts an invitation by its token, sets the
// account password, and creates the account with the invited roles
// in the invitation tenant. A token is single-use: it is consumed
// in the same transaction that creates the account. An expired or
// already-used token returns 401 and reveals nothing else.
func (s *Service) AcceptInvitation(ctx context.Context, rawToken string, req InvitationAcceptRequest, deviceLabel, correlationID string) (*LoginResult, error) {
	if strings.TrimSpace(rawToken) == "" || len(req.Password) < 8 {
		return nil, errIdentity("identity.validation_failed", 400, "a password of at least 8 characters is required")
	}
	inv, err := s.invitationByTokenHash(ctx, hashToken(rawToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errIdentity("identity.invitation_invalid", 401, "invitation token is invalid, expired, or already used")
		}
		return nil, err
	}
	now := time.Now().UTC()
	if inv.Status != "pending" {
		return nil, errIdentity("identity.invitation_invalid", 401, "invitation token is invalid, expired, or already used")
	}
	if now.After(inv.ExpiresAt) {
		_, _ = s.db.Pool().Exec(ctx,
			`UPDATE invitations SET status = 'expired', updated_at = now() WHERE id = $1 AND status = 'pending'`, inv.ID)
		return nil, errIdentity("identity.invitation_invalid", 401, "invitation token is invalid, expired, or already used")
	}
	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, errIdentity("identity.internal", 500, "password hashing failed")
	}
	displayName := req.DisplayName
	if displayName == "" {
		displayName = inv.DisplayName
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("identity: begin accept tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	// Re-check the invitation inside the transaction so two
	// concurrent accepts cannot both consume one token.
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM invitations WHERE id = $1 FOR UPDATE`, inv.ID).Scan(&status); err != nil {
		return nil, fmt.Errorf("identity: lock invitation: %w", err)
	}
	if status != "pending" {
		return nil, errIdentity("identity.invitation_invalid", 401, "invitation token is invalid, expired, or already used")
	}
	user, userHash, err := s.userByEmailTx(ctx, tx, inv.Email)
	created := false
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		userID := uuidString()
		if err := tx.QueryRow(ctx,
			`INSERT INTO users (id, email, password_hash, display_name, status, created_by_user_id, updated_by_user_id)
			 VALUES ($1, $2, $3, $4, 'active', $1, $1)
			 RETURNING id::text, email, display_name, status, created_at, updated_at`,
			userID, normalizeEmail(inv.Email), hash, displayName).Scan(
			&user.ID, &user.Email, &user.DisplayName, &user.Status, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("identity: create invited user: %w", err)
		}
		created = true
	} else {
		if user.Status == "deactivated" {
			return nil, errIdentity("identity.invitation_invalid", 401, "invitation token is invalid, expired, or already used")
		}
		if user.Status != "active" || s.loginRateLimited(normalizeEmail(inv.Email)) || !VerifyPassword(req.Password, userHash) {
			s.recordLoginFailure(normalizeEmail(inv.Email))
			return nil, errIdentity("identity.invalid_credentials", 401, "This email already has an account. Enter its current password.")
		}
		if displayName != "" && user.DisplayName == "" {
			_, _ = tx.Exec(ctx, `UPDATE users SET display_name = $1, updated_at = now() WHERE id = $2`, displayName, user.ID)
			user.DisplayName = displayName
		}
	}
	rolesRaw, err := rolesJSON(inv.Roles)
	if err != nil {
		return nil, errIdentity("identity.validation_failed", 400, "invitation roles are invalid")
	}
	var membershipID string
	err = tx.QueryRow(ctx,
		`INSERT INTO user_tenant_memberships (user_id, tenant_id, roles, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, 'active', $4, $4)
		 ON CONFLICT (user_id, tenant_id) DO UPDATE SET roles = EXCLUDED.roles, status = 'active', updated_at = now()
		 RETURNING id::text`,
		user.ID, inv.TenantID, rolesRaw, user.ID).Scan(&membershipID)
	if err != nil {
		return nil, fmt.Errorf("identity: create invited membership: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE invitations SET status = 'accepted', accepted_user_id = $1, updated_at = now(), updated_by_user_id = $1
		 WHERE id = $2 AND status = 'pending'`, user.ID, inv.ID); err != nil {
		return nil, fmt.Errorf("identity: accept invitation: %w", err)
	}
	if created {
		var actor *string
		if inv.InvitedByUserID != "" {
			actor = &inv.InvitedByUserID
		}
		_ = actor
		data := map[string]any{
			"user_id": user.ID, "tenant_id": inv.TenantID, "membership_id": membershipID,
		}
		if inv.InvitedByUserID != "" {
			data["actor_user_id"] = inv.InvitedByUserID
		}
		data["invitation_id"] = inv.ID
		if err := s.outbox.AppendTx(ctx, tx, events.Event{
			EventID: uuidString(), EventType: "identity.user.created", EventVersion: 1,
			TenantID: inv.TenantID, OccurredAt: now, CorrelationID: correlationID, Data: data,
		}); err != nil {
			return nil, err
		}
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
	sessionID := uuidString()
	familyID := uuidString()
	if _, err := tx.Exec(ctx,
		`INSERT INTO sessions (id, user_id, tenant_id, token_hash, csrf_token_hash, device_label, expires_at, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $2, $2)`,
		sessionID, user.ID, inv.TenantID, hashToken(sessionToken), hashToken(csrfToken), deviceLabel, now.Add(SessionLifetime)); err != nil {
		return nil, fmt.Errorf("identity: create accept session: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO refresh_tokens (id, session_id, user_id, tenant_id, token_hash, family_id, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		uuidString(), sessionID, user.ID, inv.TenantID, hashToken(refreshToken), familyID, now.Add(RefreshLifetime)); err != nil {
		return nil, fmt.Errorf("identity: create accept refresh token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("identity: commit accept tx: %w", err)
	}
	memberships, err := s.membershipsFor(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	tenant := inv.TenantID
	sess := Session{ID: sessionID, UserID: user.ID, TenantID: tenant, DeviceLabel: deviceLabel,
		CreatedAt: now, ExpiresAt: now.Add(SessionLifetime), LastSeenAt: now}
	return &LoginResult{
		Response:     LoginResponse{User: user, Session: sess, Memberships: memberships, ActiveTenantID: &tenant, CSRFToken: csrfToken},
		SessionToken: sessionToken, RefreshToken: refreshToken,
	}, nil
}

func (s *Service) invitationByTokenHash(ctx context.Context, tokenHash string) (invitationRecord, error) {
	var inv invitationRecord
	var rolesRaw []byte
	var invitedBy *string
	var accepted *string
	err := s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, email, display_name, roles, status, token_hash,
		 created_at, expires_at, invited_by_user_id::text, accepted_user_id::text
		 FROM invitations WHERE token_hash = $1`, tokenHash).Scan(
		&inv.ID, &inv.TenantID, &inv.Email, &inv.DisplayName, &rolesRaw, &inv.Status, &inv.TokenHash,
		&inv.CreatedAt, &inv.ExpiresAt, &invitedBy, &accepted)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return inv, pgx.ErrNoRows
		}
		return inv, fmt.Errorf("identity: find invitation: %w", err)
	}
	if invitedBy != nil {
		inv.InvitedByUserID = *invitedBy
	}
	if accepted != nil {
		inv.AcceptedUserID = accepted
	}
	inv.Roles = parseRoles(rolesRaw)
	return inv, nil
}

func (s *Service) userByEmailTx(ctx context.Context, tx pgx.Tx, email string) (User, string, error) {
	u, hash, err := scanUser(tx.QueryRow(ctx,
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
