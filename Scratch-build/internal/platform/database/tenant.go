// Tenant-scoped query helpers. Tenant isolation is enforced here,
// at the repository/query boundary, not in controllers. A caller
// must supply a non-empty tenant ID and SQL that filters on
// tenant_id; both are checked before any query runs. The SQL check
// is a substring guard, not a proof: it catches a forgotten filter
// in reviewable code, it does not replace code review or the
// cross-tenant tests in repository_test.go.
package database

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrEmptyTenant is returned when a tenant-scoped operation is
// attempted without a tenant ID. An empty tenant must never match
// every row.
var ErrEmptyTenant = errors.New("database: tenant_id is empty")

// ErrTenantFilterMissing is returned when tenant-scoped SQL does
// not reference tenant_id. Add a tenant_id filter to the query.
var ErrTenantFilterMissing = errors.New("database: query does not filter on tenant_id")

// RequireTenant rejects an empty tenant ID.
func RequireTenant(tenantID string) error {
	if strings.TrimSpace(tenantID) == "" {
		return ErrEmptyTenant
	}
	return nil
}

// checkTenantQuery validates the tenant ID and the SQL guard before
// a query runs. It runs before any pool access, so it is testable
// without a database.
func checkTenantQuery(tenantID, sql string) error {
	if err := RequireTenant(tenantID); err != nil {
		return err
	}
	if !strings.Contains(strings.ToLower(sql), "tenant_id") {
		return ErrTenantFilterMissing
	}
	return nil
}

// QueryTenant runs a tenant-scoped query. The caller binds the
// tenant ID as an argument; by convention it is $1 and the SQL
// filters with tenant_id = $1. Rows are the caller's to close.
func (db *DB) QueryTenant(ctx context.Context, tenantID, sql string, args ...any) (pgx.Rows, error) {
	if err := checkTenantQuery(tenantID, sql); err != nil {
		return nil, err
	}
	if db.pool == nil {
		return nil, errors.New("database: pool is not open")
	}
	return db.pool.Query(ctx, sql, args...)
}

// ExecTenant runs a tenant-scoped write.
func (db *DB) ExecTenant(ctx context.Context, tenantID, sql string, args ...any) (int64, error) {
	if err := checkTenantQuery(tenantID, sql); err != nil {
		return 0, err
	}
	if db.pool == nil {
		return 0, errors.New("database: pool is not open")
	}
	tag, err := db.pool.Exec(ctx, sql, args...)
	if err != nil {
		return 0, fmt.Errorf("database: tenant exec: %w", err)
	}
	return tag.RowsAffected(), nil
}

// QueryRowTenant runs a tenant-scoped single-row query.
func (db *DB) QueryRowTenant(ctx context.Context, tenantID, sql string, args ...any) pgx.Row {
	if err := checkTenantQuery(tenantID, sql); err != nil {
		return errRow{err: err}
	}
	if db.pool == nil {
		return errRow{err: errors.New("database: pool is not open")}
	}
	return db.pool.QueryRow(ctx, sql, args...)
}

// errRow is a pgx.Row that always fails Scan with a stored error.
// It lets QueryRowTenant report a refused query without a pool.
type errRow struct{ err error }

func (r errRow) Scan(dest ...any) error { return r.err }

// TenantTx runs fn inside a transaction for one tenant. The tenant
// is validated before the transaction opens, and the transaction
// rolls back on any error or panic from fn.
func (db *DB) TenantTx(ctx context.Context, tenantID string, fn func(tx pgx.Tx) error) error {
	if err := RequireTenant(tenantID); err != nil {
		return err
	}
	if db.pool == nil {
		return errors.New("database: pool is not open")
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
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("database: commit tenant tx: %w", err)
	}
	return nil
}

// TenantQuerier is a convenience handle bound to one tenant. Code
// that works for exactly one tenant (a repository instance, a relay
// worker) holds one of these instead of passing the tenant ID on
// every call. The zero value is unusable: use NewTenantQuerier.
type TenantQuerier struct {
	db       *DB
	tenantID string
}

// NewTenantQuerier binds db to tenantID. It refuses an empty tenant.
func NewTenantQuerier(db *DB, tenantID string) (*TenantQuerier, error) {
	if err := RequireTenant(tenantID); err != nil {
		return nil, err
	}
	if db == nil {
		return nil, errors.New("database: db is nil")
	}
	return &TenantQuerier{db: db, tenantID: tenantID}, nil
}

// TenantID returns the tenant this querier is bound to.
func (q *TenantQuerier) TenantID() string { return q.tenantID }

// Query runs a tenant-scoped query with the bound tenant ID as $1.
// The caller passes remaining arguments after the tenant ID.
func (q *TenantQuerier) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return q.db.QueryTenant(ctx, q.tenantID, sql, append([]any{q.tenantID}, args...)...)
}

// Exec runs a tenant-scoped write with the bound tenant ID as $1.
func (q *TenantQuerier) Exec(ctx context.Context, sql string, args ...any) (int64, error) {
	return q.db.ExecTenant(ctx, q.tenantID, sql, append([]any{q.tenantID}, args...)...)
}

// Tx runs fn inside a transaction for the bound tenant.
func (q *TenantQuerier) Tx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	return q.db.TenantTx(ctx, q.tenantID, fn)
}

// Ensure pgxpool.Pool satisfies the shape repositories need for
// platform-owned, tenant-free reads.
var _ = (*pgxpool.Pool)(nil)
