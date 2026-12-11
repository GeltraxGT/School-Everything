package platform

import (
	"context"
	"fmt"
	"net"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/edge"
)

const blockColumns = `id::text, kind, value, reason, expires_at, created_at, created_by::text, revoked_at`

func scanBlock(row pgx.Row) (Block, error) {
	var b Block
	err := row.Scan(&b.ID, &b.Kind, &b.Value, &b.Reason, &b.ExpiresAt, &b.CreatedAt, &b.CreatedBy, &b.RevokedAt)
	return b, err
}

// ListBlocks lists blocks, newest first; activeOnly hides revoked and expired ones.
func (s *Service) ListBlocks(ctx context.Context, auth *identity.AuthContext, activeOnly bool) (BlockListResponse, error) {
	if _, err := s.requireOperator(auth, false); err != nil {
		return BlockListResponse{}, err
	}
	where := ""
	if activeOnly {
		where = `WHERE revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())`
	}
	rows, err := s.db.Pool().Query(ctx, `SELECT `+blockColumns+` FROM platform_blocks `+where+` ORDER BY created_at DESC LIMIT 500`)
	if err != nil {
		return BlockListResponse{}, fmt.Errorf("platform: list blocks: %w", err)
	}
	defer rows.Close()
	out := BlockListResponse{Data: []Block{}}
	for rows.Next() {
		b, err := scanBlock(rows)
		if err != nil {
			return BlockListResponse{}, fmt.Errorf("platform: scan block: %w", err)
		}
		out.Data = append(out.Data, b)
	}
	return out, rows.Err()
}

// CreateBlock blocks an IP, user or tenant, optionally until expires_at.
func (s *Service) CreateBlock(ctx context.Context, auth *identity.AuthContext, req BlockCreateRequest) (*Block, error) {
	if _, err := s.requireOperator(auth, true); err != nil {
		return nil, err
	}
	req.Kind = strings.ToLower(strings.TrimSpace(req.Kind))
	req.Value = strings.TrimSpace(req.Value)
	switch {
	case req.Value == "" || len(req.Value) > 200:
		return nil, errPlatform("platform.validation_failed", 400, "value must be 1-200 characters.")
	case req.Kind == "ip":
		ip := net.ParseIP(req.Value)
		if ip == nil {
			return nil, errPlatform("platform.validation_failed", 400, "value must be an IP address.")
		}
		req.Value = ip.String() // canonical form, so lookups match RemoteAddr
	case req.Kind == "user" || req.Kind == "tenant":
		if !validUUID(req.Value) {
			return nil, errPlatform("platform.validation_failed", 400, "value must be a UUID.")
		}
		req.Value = strings.ToLower(req.Value)
	default:
		return nil, errPlatform("platform.validation_failed", 400, "kind must be ip, user or tenant.")
	}
	if utf8.RuneCountInString(req.Reason) > 500 {
		return nil, errPlatform("platform.validation_failed", 400, "reason must be at most 500 characters.")
	}
	if req.ExpiresAt != nil && !req.ExpiresAt.After(s.now()) {
		return nil, errPlatform("platform.validation_failed", 400, "expires_at must be in the future.")
	}
	var b Block
	err := pgx.BeginFunc(ctx, s.db.Pool(), func(tx pgx.Tx) error {
		var err error
		b, err = scanBlock(tx.QueryRow(ctx,
			`INSERT INTO platform_blocks (kind, value, reason, expires_at, created_by)
			 VALUES ($1, $2, $3, $4, $5) RETURNING `+blockColumns,
			req.Kind, req.Value, strings.TrimSpace(req.Reason), req.ExpiresAt, auth.User.ID))
		if err != nil {
			return fmt.Errorf("platform: create block: %w", err)
		}
		return s.audit(ctx, tx, auth.User.ID, "block.create", req.Kind+":"+req.Value, req)
	})
	if err != nil {
		return nil, err
	}
	s.invalidate()
	return &b, nil
}

// RevokeBlock lifts an active block.
func (s *Service) RevokeBlock(ctx context.Context, auth *identity.AuthContext, blockID string) error {
	if _, err := s.requireOperator(auth, true); err != nil {
		return err
	}
	if !validUUID(blockID) {
		return errPlatform("platform.not_found", 404, "Block was not found.")
	}
	err := pgx.BeginFunc(ctx, s.db.Pool(), func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE platform_blocks SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`, blockID)
		if err != nil {
			return fmt.Errorf("platform: revoke block: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return errPlatform("platform.not_found", 404, "Block was not found.")
		}
		return s.audit(ctx, tx, auth.User.ID, "block.revoke", blockID, map[string]string{"block_id": blockID})
	})
	if err != nil {
		return err
	}
	s.invalidate()
	return nil
}

// Usage returns the edge's per-tenant counters since process start.
func (s *Service) Usage(_ context.Context, auth *identity.AuthContext) (UsageResponse, error) {
	if _, err := s.requireOperator(auth, false); err != nil {
		return UsageResponse{}, err
	}
	if s.usage == nil {
		return UsageResponse{Since: s.now(), Data: []edge.Usage{}}, nil
	}
	since, rows := s.usage.Usage()
	if rows == nil {
		rows = []edge.Usage{}
	}
	return UsageResponse{Since: since, Data: rows}, nil
}

// ListAudit pages through operator actions, newest first.
func (s *Service) ListAudit(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (AuditListResponse, error) {
	if _, err := s.requireOperator(auth, false); err != nil {
		return AuditListResponse{}, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, actor_user_id::text, action, target, detail, created_at
		 FROM platform_audit ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2`,
		pageSize, (page-1)*pageSize)
	if err != nil {
		return AuditListResponse{}, fmt.Errorf("platform: list audit: %w", err)
	}
	defer rows.Close()
	out := AuditListResponse{Data: []AuditEntry{}, Pagination: PageMeta{Page: page, PageSize: pageSize}}
	for rows.Next() {
		var a AuditEntry
		if err := rows.Scan(&a.ID, &a.ActorUserID, &a.Action, &a.Target, &a.Detail, &a.CreatedAt); err != nil {
			return AuditListResponse{}, fmt.Errorf("platform: scan audit: %w", err)
		}
		out.Data = append(out.Data, a)
	}
	return out, rows.Err()
}

// MyEntitlements is the tenant-facing read: which modules the caller's
// active institution may use, so web and mobile can hide the rest.
func (s *Service) MyEntitlements(ctx context.Context, auth *identity.AuthContext) (*MyEntitlements, error) {
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return nil, errIdentity("identity.tenant_missing", 403, "Select an institution first.")
	}
	snap := s.policy(ctx)
	mods := make(map[string]bool, len(ToggleableModules))
	for _, m := range ToggleableModules {
		on, ok := snap.entitlements[tenant][m]
		mods[m] = !ok || on
	}
	plan := snap.plans[tenant]
	if plan == "" {
		plan = "standard"
	}
	return &MyEntitlements{TenantID: tenant, Plan: plan, Modules: mods}, nil
}
