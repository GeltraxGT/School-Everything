// Tenant session helpers for the Phase 3 tables. RLS policies
// read tenant scope from the PostgreSQL session setting
// app.current_tenant_id (see docs/database/RLS.md). The setting
// must be applied with SET LOCAL inside the transaction that does
// the tenant work, so it can never leak into the next tenant's
// transaction on a pooled connection. A plain SET on a pooled
// connection would leak, so it is never used here.
//
// These helpers do not change the real isolation guarantee: the
// query-boundary checks in tenant.go still refuse an empty tenant
// and a query without a tenant_id filter, and the application
// still connects as the table owner today, so RLS stays inert
// for the owner connection until a non-owner app role is used.
// What they add is the wiring RLS.md lists as the second step:
// a tenant transaction that sets the setting, so the policies
// are correct and enforced the day that role exists.
package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// SetTenantContext sets app.current_tenant_id for the current
// transaction only (SET LOCAL). It refuses an empty tenant
// before touching the database. Call it at the start of a tenant
// transaction, before any tenant-scoped statement runs.
func SetTenantContext(ctx context.Context, tx pgx.Tx, tenantID string) error {
	if err := RequireTenant(tenantID); err != nil {
		return err
	}
	if tx == nil {
		return fmt.Errorf("database: transaction is nil")
	}
	if _, err := tx.Exec(ctx,
		`SELECT set_config('app.current_tenant_id', $1, true)`, tenantID); err != nil {
		return fmt.Errorf("database: set tenant context: %w", err)
	}
	return nil
}

// TenantTxWithSetting runs fn inside a transaction for one
// tenant and sets app.current_tenant_id with SET LOCAL before fn
// runs, so RLS policies see the tenant for every statement in
// the transaction. It validates the tenant before the
// transaction opens and rolls back on any error or panic from
// fn, exactly like TenantTx.
func (db *DB) TenantTxWithSetting(ctx context.Context, tenantID string, fn func(tx pgx.Tx) error) error {
	if err := RequireTenant(tenantID); err != nil {
		return err
	}
	if db.pool == nil {
		return fmt.Errorf("database: pool is not open")
	}
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("database: begin tenant tx: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err := SetTenantContext(ctx, tx, tenantID); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("database: commit tenant tx: %w", err)
	}
	return nil
}
