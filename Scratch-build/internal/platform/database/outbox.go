// PostgreSQL transactional outbox. Events are written in the same
// transaction as the business change (AppendTx) and relayed later
// by a bounded worker. The table is platform-owned: migration 0001
// creates it, and no domain module writes to it directly.
//
// Note: this store intentionally does not implement the ctx-less
// events.Outbox interface in internal/platform/events. A durable
// write needs a context and a transaction; the in-memory
// MemoryOutbox keeps that interface for tests and local runs. The
// events owner should add a context-aware Append to the interface
// when the relay worker lands.
package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
)

// OutboxRow is one stored outbox event.
type OutboxRow struct {
	ID            string
	EventID       string
	EventType     string
	EventVersion  int
	TenantID      string
	OccurredAt    time.Time
	CorrelationID string
	Payload       json.RawMessage
	Status        string
	Attempts      int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// OutboxStatus values. A relay worker moves pending to done, or to
// dead after its retry budget is exhausted.
const (
	OutboxPending = "pending"
	OutboxDone    = "done"
	OutboxDead    = "dead"
)

// PostgresOutbox stores domain events in the outbox_events table.
type PostgresOutbox struct {
	db *DB
}

// NewPostgresOutbox returns the outbox store for db.
func NewPostgresOutbox(db *DB) *PostgresOutbox {
	return &PostgresOutbox{db: db}
}

// Append writes one event outside any business transaction. Prefer
// AppendTx: the event must land atomically with the change it
// describes, or the outbox cannot guarantee delivery.
func (o *PostgresOutbox) Append(ctx context.Context, e events.Event) error {
	if o.db == nil || o.db.pool == nil {
		return errors.New("database: pool is not open")
	}
	return appendOutbox(ctx, o.db.pool, e)
}

// AppendTx writes one event inside the caller's transaction. Call
// this from the same transaction as the business change.
func (o *PostgresOutbox) AppendTx(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if tx == nil {
		return errors.New("database: transaction is nil")
	}
	return appendOutbox(ctx, tx, e)
}

func appendOutbox(ctx context.Context, q interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}, e events.Event) error {
	if err := RequireTenant(e.TenantID); err != nil {
		return err
	}
	if e.EventID == "" {
		return errors.New("database: event_id is empty")
	}
	if e.EventType == "" {
		return errors.New("database: event_type is empty")
	}
	payload, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("database: marshal event data: %w", err)
	}
	occurredAt := e.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	const sql = `INSERT INTO outbox_events
		(event_id, event_type, event_version, tenant_id, occurred_at,
		 correlation_id, payload, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err = q.Exec(ctx, sql,
		e.EventID, e.EventType, e.EventVersion, e.TenantID,
		occurredAt, e.CorrelationID, payload, OutboxPending)
	if err != nil {
		return fmt.Errorf("database: append outbox event: %w", err)
	}
	return nil
}

// Pending returns the number of unrelayed events across all tenants.
// It is an observability count, not tenant data, so it takes no
// tenant ID.
func (o *PostgresOutbox) Pending(ctx context.Context) (int, error) {
	if o.db == nil || o.db.pool == nil {
		return 0, errors.New("database: pool is not open")
	}
	var n int
	err := o.db.pool.QueryRow(ctx,
		`SELECT count(*) FROM outbox_events WHERE status = $1`, OutboxPending).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("database: count pending outbox events: %w", err)
	}
	return n, nil
}

// ListPending returns pending events for one tenant, oldest first.
// The relay worker claims from this list; claiming and retry
// bookkeeping belong to the worker, not this store.
func (o *PostgresOutbox) ListPending(ctx context.Context, tenantID string, limit int) ([]OutboxRow, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	rows, err := o.db.QueryTenant(ctx, tenantID,
		`SELECT id, event_id, event_type, event_version, tenant_id,
			occurred_at, correlation_id, payload, status, attempts,
			created_at, updated_at
		 FROM outbox_events
		 WHERE tenant_id = $1 AND status = $2
		 ORDER BY occurred_at ASC, id ASC LIMIT $3`,
		tenantID, OutboxPending, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OutboxRow
	for rows.Next() {
		var r OutboxRow
		if err := rows.Scan(&r.ID, &r.EventID, &r.EventType, &r.EventVersion,
			&r.TenantID, &r.OccurredAt, &r.CorrelationID, &r.Payload,
			&r.Status, &r.Attempts, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("database: scan outbox row: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: list pending outbox events: %w", err)
	}
	return out, nil
}
