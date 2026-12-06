// Bounded outbox relay. The relay claims pending outbox rows, hands
// each one to a Dispatcher, and marks it done on success. A dispatch
// failure increments attempts and schedules the next try with
// exponential backoff; after MaxAttempts failures the row is
// dead-lettered (status dead) and never retried. Dead rows are data:
// inspect them, fix the cause, and requeue by hand (set status back
// to pending); the relay never deletes rows.
//
// Concurrency is bounded: one RunOnce pass claims at most BatchSize
// rows, and rows are locked with SELECT ... FOR UPDATE SKIP LOCKED,
// so N concurrent workers never deliver the same row twice. The
// default is a single worker; cmd/worker caps the count at 8.
//
// The row lock is held while Dispatch runs, so a dispatcher must be
// quick and idempotent: a crash or context cancel mid-batch rolls
// the transaction back and the rows stay pending for the next pass.
// Delivery is at-least-once, never at-most-once.
//
// There is no external broker (ADR-003): the dispatcher is the
// delivery seam. A real consumer implements Dispatcher and is wired
// in cmd/worker; until one exists the worker logs each event.
package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Dispatcher delivers one claimed outbox row. Returning nil means
// delivered: the relay marks the row done. Returning an error means
// not delivered: the relay retries it with backoff and eventually
// dead-letters it. Implementations must be idempotent: a row can be
// dispatched again after a crash between delivery and the commit
// that marks it done.
type Dispatcher interface {
	Dispatch(ctx context.Context, row OutboxRow) error
}

// RelayConfig bounds the relay. Zero fields take the defaults.
type RelayConfig struct {
	// BatchSize caps rows claimed per pass. Default 100.
	BatchSize int
	// MaxAttempts caps delivery attempts per row, including the
	// first. Default 5. A row that fails MaxAttempts times is dead.
	MaxAttempts int
	// BackoffBase is the delay before the second attempt. Each
	// later attempt doubles it, capped by BackoffCap. Default 1s.
	BackoffBase time.Duration
	// BackoffCap is the longest delay between attempts. Default 5m.
	BackoffCap time.Duration
	// PollInterval is the pause between passes in Run. Default 5s.
	PollInterval time.Duration
}

// DefaultRelayConfig returns the bounded defaults.
func DefaultRelayConfig() RelayConfig {
	return RelayConfig{
		BatchSize:    100,
		MaxAttempts:  5,
		BackoffBase:  time.Second,
		BackoffCap:   5 * time.Minute,
		PollInterval: 5 * time.Second,
	}
}

// RelayStats counts one RunOnce pass. Counts are per pass, not
// cumulative; cmd/worker logs them and the process owner aggregates.
type RelayStats struct {
	Claimed      int
	Delivered    int
	Failed       int
	DeadLettered int
}

// Relay moves pending outbox rows through a Dispatcher.
type Relay struct {
	db       *DB
	dispatch Dispatcher
	cfg      RelayConfig
}

// NewRelay returns a Relay over db. dispatch must not be nil; a
// nil dispatcher would silently drop events, so it fails here.
func NewRelay(db *DB, dispatch Dispatcher, cfg RelayConfig) (*Relay, error) {
	if db == nil || db.pool == nil {
		return nil, errors.New("database: pool is not open")
	}
	if dispatch == nil {
		return nil, errors.New("database: relay dispatcher is nil")
	}
	def := DefaultRelayConfig()
	if cfg.BatchSize == 0 {
		cfg.BatchSize = def.BatchSize
	}
	if cfg.MaxAttempts == 0 {
		cfg.MaxAttempts = def.MaxAttempts
	}
	if cfg.BackoffBase == 0 {
		cfg.BackoffBase = def.BackoffBase
	}
	if cfg.BackoffCap == 0 {
		cfg.BackoffCap = def.BackoffCap
	}
	if cfg.PollInterval == 0 {
		cfg.PollInterval = def.PollInterval
	}
	if cfg.BatchSize < 1 {
		return nil, fmt.Errorf("database: relay batch size %d is below 1", cfg.BatchSize)
	}
	if cfg.MaxAttempts < 1 {
		return nil, fmt.Errorf("database: relay max attempts %d is below 1", cfg.MaxAttempts)
	}
	return &Relay{db: db, dispatch: dispatch, cfg: cfg}, nil
}

// Backoff returns the delay before attempt n (1-based): the base
// doubled per failure, capped. Attempt 1 has no delay: it is the
// first delivery, not a retry.
func (r *Relay) Backoff(attempt int) time.Duration {
	if attempt <= 1 {
		return 0
	}
	d := r.cfg.BackoffBase
	for i := 2; i < attempt; i++ {
		d *= 2
		if d >= r.cfg.BackoffCap {
			return r.cfg.BackoffCap
		}
	}
	if d > r.cfg.BackoffCap {
		return r.cfg.BackoffCap
	}
	return d
}

// RunOnce claims one batch of pending rows and delivers them. It
// returns the pass counts; a nil error with zero claimed means the
// outbox was empty (or every pending row is still in backoff).
func (r *Relay) RunOnce(ctx context.Context) (RelayStats, error) {
	var stats RelayStats
	tx, err := r.db.pool.Begin(ctx)
	if err != nil {
		return stats, fmt.Errorf("database: relay begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx,
		`SELECT id, event_id, event_type, event_version, tenant_id,
			occurred_at, correlation_id, payload, status, attempts,
			created_at, updated_at
		 FROM outbox_events
		 WHERE status = $1
		   AND (next_attempt_at IS NULL OR next_attempt_at <= now())
		 ORDER BY occurred_at ASC, id ASC
		 LIMIT $2
		 FOR UPDATE SKIP LOCKED`,
		OutboxPending, r.cfg.BatchSize)
	if err != nil {
		return stats, fmt.Errorf("database: relay claim: %w", err)
	}
	var claimed []OutboxRow
	for rows.Next() {
		var row OutboxRow
		if err := rows.Scan(&row.ID, &row.EventID, &row.EventType, &row.EventVersion,
			&row.TenantID, &row.OccurredAt, &row.CorrelationID, &row.Payload,
			&row.Status, &row.Attempts, &row.CreatedAt, &row.UpdatedAt); err != nil {
			rows.Close()
			return stats, fmt.Errorf("database: relay scan: %w", err)
		}
		claimed = append(claimed, row)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return stats, fmt.Errorf("database: relay claim rows: %w", err)
	}
	stats.Claimed = len(claimed)

	for _, row := range claimed {
		if err := r.dispatch.Dispatch(ctx, row); err != nil {
			stats.Failed++
			attempts := row.Attempts + 1
			if attempts >= r.cfg.MaxAttempts {
				if _, err := tx.Exec(ctx,
					`UPDATE outbox_events SET status = $1, attempts = $2,
						next_attempt_at = NULL, updated_at = now() WHERE id = $3`,
					OutboxDead, attempts, row.ID); err != nil {
					return stats, fmt.Errorf("database: relay dead-letter %s: %w", row.EventID, err)
				}
				stats.DeadLettered++
				continue
			}
			delay := r.Backoff(attempts + 1)
			if _, err := tx.Exec(ctx,
				`UPDATE outbox_events SET attempts = $1,
					next_attempt_at = now() + ($2::bigint * interval '1 millisecond'),
					updated_at = now()
				 WHERE id = $3`,
				attempts, delay.Milliseconds(), row.ID); err != nil {
				return stats, fmt.Errorf("database: relay schedule retry %s: %w", row.EventID, err)
			}
			continue
		}
		if _, err := tx.Exec(ctx,
			`UPDATE outbox_events SET status = $1, updated_at = now() WHERE id = $2`,
			OutboxDone, row.ID); err != nil {
			return stats, fmt.Errorf("database: relay mark done %s: %w", row.EventID, err)
		}
		stats.Delivered++
	}

	if err := tx.Commit(ctx); err != nil {
		return stats, fmt.Errorf("database: relay commit: %w", err)
	}
	return stats, nil
}

// Run loops RunOnce until ctx is done, logging each pass that
// claimed work and each pass that errored. A failed pass does not
// stop the loop: the next poll retries. Callers run one Run per
// worker goroutine; concurrent Runs are safe (SKIP LOCKED).
func (r *Relay) Run(ctx context.Context, log *slog.Logger) {
	ticker := time.NewTicker(r.cfg.PollInterval)
	defer ticker.Stop()
	for {
		stats, err := r.RunOnce(ctx)
		if err != nil {
			log.Error("relay.pass_failed", "error", err)
		} else if stats.Claimed > 0 {
			log.Info("relay.pass",
				"claimed", stats.Claimed,
				"delivered", stats.Delivered,
				"failed", stats.Failed,
				"dead_lettered", stats.DeadLettered)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
