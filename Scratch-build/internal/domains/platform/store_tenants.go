package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// Me reports whether the caller is a platform operator, and which role.
func (s *Service) Me(auth *identity.AuthContext) MeResponse {
	role := operatorRole(auth)
	return MeResponse{Operator: role != "", Role: role}
}

// ListTenants lists every institution with its plan and switched-off modules.
func (s *Service) ListTenants(ctx context.Context, auth *identity.AuthContext) (TenantListResponse, error) {
	if _, err := s.requireOperator(auth, false); err != nil {
		return TenantListResponse{}, err
	}
	if s.tenants == nil {
		return TenantListResponse{}, errPlatform("platform.unavailable", 503, "The tenant directory is not available.")
	}
	infos, err := s.tenants.ListTenants(ctx)
	if err != nil {
		return TenantListResponse{}, fmt.Errorf("platform: list tenants: %w", err)
	}
	snap := s.policy(ctx)
	out := TenantListResponse{Data: make([]TenantSummary, 0, len(infos))}
	for _, t := range infos {
		plan := snap.plans[t.ID]
		if plan == "" {
			plan = "standard"
		}
		disabled := []string{}
		for mod, on := range snap.entitlements[t.ID] {
			if !on {
				disabled = append(disabled, mod)
			}
		}
		sort.Strings(disabled)
		out.Data = append(out.Data, TenantSummary{
			ID: t.ID, LegalName: t.LegalName, ShortName: t.ShortName, Type: t.Type,
			Status: t.Status, Plan: plan, DisabledModules: disabled,
		})
	}
	return out, nil
}

// GetEntitlements returns every toggleable module for the tenant (default on).
func (s *Service) GetEntitlements(ctx context.Context, auth *identity.AuthContext, tenantID string) (*Entitlements, error) {
	if _, err := s.requireOperator(auth, false); err != nil {
		return nil, err
	}
	if !validUUID(tenantID) {
		return nil, errPlatform("platform.not_found", 404, "Tenant was not found.")
	}
	return s.readEntitlements(ctx, s.db.Pool(), tenantID)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (s *Service) readEntitlements(ctx context.Context, q querier, tenantID string) (*Entitlements, error) {
	mods := make(map[string]bool, len(ToggleableModules))
	for _, m := range ToggleableModules {
		mods[m] = true
	}
	rows, err := q.Query(ctx, `SELECT module, enabled FROM tenant_entitlements WHERE tenant_id = $1`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("platform: read entitlements: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var m string
		var on bool
		if err := rows.Scan(&m, &on); err != nil {
			return nil, fmt.Errorf("platform: scan entitlement: %w", err)
		}
		if isToggleable(m) {
			mods[m] = on
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("platform: read entitlements: %w", err)
	}
	return &Entitlements{TenantID: tenantID, Modules: mods}, nil
}

// UpdateEntitlements upserts the given module switches and audits the change.
func (s *Service) UpdateEntitlements(ctx context.Context, auth *identity.AuthContext, tenantID string, req EntitlementsUpdateRequest) (*Entitlements, error) {
	if _, err := s.requireOperator(auth, true); err != nil {
		return nil, err
	}
	if !validUUID(tenantID) {
		return nil, errPlatform("platform.not_found", 404, "Tenant was not found.")
	}
	if len(req.Modules) == 0 {
		return nil, errPlatform("platform.validation_failed", 400, "modules must name at least one module.")
	}
	for m := range req.Modules {
		if !isToggleable(m) {
			return nil, errPlatform("platform.validation_failed", 400, "Unknown module: "+m)
		}
	}
	var out *Entitlements
	err := pgx.BeginFunc(ctx, s.db.Pool(), func(tx pgx.Tx) error {
		for m, on := range req.Modules {
			if _, err := tx.Exec(ctx,
				`INSERT INTO tenant_entitlements (tenant_id, module, enabled, updated_at, updated_by)
				 VALUES ($1, $2, $3, now(), $4)
				 ON CONFLICT (tenant_id, module) DO UPDATE
				 SET enabled = EXCLUDED.enabled, updated_at = now(), updated_by = EXCLUDED.updated_by`,
				tenantID, m, on, auth.User.ID); err != nil {
				return fmt.Errorf("platform: upsert entitlement: %w", err)
			}
		}
		if err := s.audit(ctx, tx, auth.User.ID, "entitlements.update", tenantID, req); err != nil {
			return err
		}
		var err error
		out, err = s.readEntitlements(ctx, tx, tenantID)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.invalidate()
	return out, nil
}

// GetPlan returns the tenant's plan, or standard defaults when none is stored.
func (s *Service) GetPlan(ctx context.Context, auth *identity.AuthContext, tenantID string) (*Plan, error) {
	if _, err := s.requireOperator(auth, false); err != nil {
		return nil, err
	}
	if !validUUID(tenantID) {
		return nil, errPlatform("platform.not_found", 404, "Tenant was not found.")
	}
	p := &Plan{TenantID: tenantID, Plan: "standard"}
	err := s.db.Pool().QueryRow(ctx,
		`SELECT plan, max_students, max_staff, notes FROM tenant_plans WHERE tenant_id = $1`, tenantID).
		Scan(&p.Plan, &p.MaxStudents, &p.MaxStaff, &p.Notes)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("platform: read plan: %w", err)
	}
	p.RateMultiplier = planMultipliers[p.Plan]
	return p, nil
}

// UpdatePlan stores the tenant's plan and soft limits and audits the change.
func (s *Service) UpdatePlan(ctx context.Context, auth *identity.AuthContext, tenantID string, req PlanUpdateRequest) (*Plan, error) {
	if _, err := s.requireOperator(auth, true); err != nil {
		return nil, err
	}
	if !validUUID(tenantID) {
		return nil, errPlatform("platform.not_found", 404, "Tenant was not found.")
	}
	req.Plan = strings.ToLower(strings.TrimSpace(req.Plan))
	if _, ok := planMultipliers[req.Plan]; !ok {
		return nil, errPlatform("platform.validation_failed", 400, "plan must be free, standard, premium or enterprise.")
	}
	if (req.MaxStudents != nil && *req.MaxStudents < 0) || (req.MaxStaff != nil && *req.MaxStaff < 0) {
		return nil, errPlatform("platform.validation_failed", 400, "Seat limits cannot be negative.")
	}
	if req.Notes != nil && utf8.RuneCountInString(*req.Notes) > 2000 {
		return nil, errPlatform("platform.validation_failed", 400, "notes must be at most 2000 characters.")
	}
	notes := ""
	if req.Notes != nil {
		notes = *req.Notes
	}
	p := &Plan{TenantID: tenantID}
	err := pgx.BeginFunc(ctx, s.db.Pool(), func(tx pgx.Tx) error {
		// COALESCE keeps stored values for omitted fields.
		if err := tx.QueryRow(ctx,
			`INSERT INTO tenant_plans (tenant_id, plan, max_students, max_staff, notes, updated_at, updated_by)
			 VALUES ($1, $2, $3, $4, $5, now(), $6)
			 ON CONFLICT (tenant_id) DO UPDATE SET
			   plan = EXCLUDED.plan,
			   max_students = COALESCE($3, tenant_plans.max_students),
			   max_staff = COALESCE($4, tenant_plans.max_staff),
			   notes = CASE WHEN $7 THEN EXCLUDED.notes ELSE tenant_plans.notes END,
			   updated_at = now(), updated_by = EXCLUDED.updated_by
			 RETURNING plan, max_students, max_staff, notes`,
			tenantID, req.Plan, req.MaxStudents, req.MaxStaff, notes, auth.User.ID, req.Notes != nil).
			Scan(&p.Plan, &p.MaxStudents, &p.MaxStaff, &p.Notes); err != nil {
			return fmt.Errorf("platform: upsert plan: %w", err)
		}
		return s.audit(ctx, tx, auth.User.ID, "plan.update", tenantID, req)
	})
	if err != nil {
		return nil, err
	}
	p.RateMultiplier = planMultipliers[p.Plan]
	s.invalidate()
	return p, nil
}

// audit records one operator action inside the caller's transaction.
func (s *Service) audit(ctx context.Context, tx pgx.Tx, actorID, action, target string, detail any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("platform: encode audit detail: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO platform_audit (actor_user_id, action, target, detail) VALUES ($1, $2, $3, $4)`,
		actorID, action, target, raw); err != nil {
		return fmt.Errorf("platform: write audit: %w", err)
	}
	return nil
}
