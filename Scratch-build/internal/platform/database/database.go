// Package database owns the single PostgreSQL access path for the
// platform: one pgx pool, tenant-scoped query helpers, the
// transactional outbox store, and the migration runner. Domain
// modules never open their own connections and never write SQL
// against another module's tables. Tenant isolation is enforced at
// this boundary: every tenant query carries a non-empty tenant ID,
// and the helpers refuse to run a tenant query that does not filter
// on tenant_id. PostgreSQL Row-Level Security is defense-in-depth
// only and is not relied on here.
package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config is the pool configuration. All limits are explicit so the
// deployment stays inside the 0.5 CPU / 512 MB envelope in
// ARCHITECTURE.md: a small pool, short idle time, and no unbounded
// connection growth. PostgreSQL itself is expected to run outside
// the Go process (managed, or colocated with its own reservation).
type Config struct {
	// DSN is the PostgreSQL connection string, from DATABASE_URL.
	// It must never be committed to source; see docs/database/.
	DSN string
	// MaxConns caps pooled connections. Default 8.
	MaxConns int32
	// MinConns keeps this many idle connections warm. Default 1.
	MinConns int32
	// MaxConnLifetime closes a connection after this long. Default 30m.
	MaxConnLifetime time.Duration
	// MaxConnIdleTime closes an idle connection after this long. Default 5m.
	MaxConnIdleTime time.Duration
	// HealthCheckPeriod is how often the pool pings idle connections. Default 1m.
	HealthCheckPeriod time.Duration
	// ConnectTimeout bounds establishing a new connection. Default 5s.
	ConnectTimeout time.Duration
}

// DefaultConfig returns a Config with the bounded defaults applied.
func DefaultConfig(dsn string) Config {
	return Config{
		DSN:               dsn,
		MaxConns:          8,
		MinConns:          1,
		MaxConnLifetime:   30 * time.Minute,
		MaxConnIdleTime:   5 * time.Minute,
		HealthCheckPeriod: time.Minute,
		ConnectTimeout:    5 * time.Second,
	}
}

// ErrNoDSN is returned when no DATABASE_URL is configured.
var ErrNoDSN = errors.New("database: DATABASE_URL is not set")

// ParseConfig parses the DSN and applies the bounded pool settings.
// A zero field in cfg keeps the default for that field; an explicit
// MaxConns above 32 is rejected because it cannot fit the resource
// envelope without a measured justification.
func ParseConfig(cfg Config) (*pgxpool.Config, error) {
	if cfg.DSN == "" {
		return nil, ErrNoDSN
	}
	def := DefaultConfig(cfg.DSN)
	if cfg.MaxConns == 0 {
		cfg.MaxConns = def.MaxConns
	}
	if cfg.MinConns == 0 {
		cfg.MinConns = def.MinConns
	}
	if cfg.MaxConnLifetime == 0 {
		cfg.MaxConnLifetime = def.MaxConnLifetime
	}
	if cfg.MaxConnIdleTime == 0 {
		cfg.MaxConnIdleTime = def.MaxConnIdleTime
	}
	if cfg.HealthCheckPeriod == 0 {
		cfg.HealthCheckPeriod = def.HealthCheckPeriod
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = def.ConnectTimeout
	}
	if cfg.MaxConns > 32 {
		return nil, fmt.Errorf("database: MaxConns %d exceeds the 32-connection envelope cap", cfg.MaxConns)
	}
	if cfg.MinConns > cfg.MaxConns {
		return nil, fmt.Errorf("database: MinConns %d exceeds MaxConns %d", cfg.MinConns, cfg.MaxConns)
	}
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("database: invalid DATABASE_URL: %w", err)
	}
	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolCfg.HealthCheckPeriod = cfg.HealthCheckPeriod
	poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout
	// Timestamps are UTC everywhere, regardless of the timezone the
	// host process or the PostgreSQL cluster was started with. Two
	// parts, both needed. First, the session timezone is UTC, so
	// server-side time functions and text-format timestamps render
	// in UTC. Second, pgx decodes timestamptz into time.Local by
	// default (its TimestamptzCodec ScanLocation is nil, and the
	// binary decode builds the value with time.Unix), so under a
	// non-UTC process timezone every scanned timestamp came back
	// with a local offset and the API returned e.g. 14:30+05:30
	// for an instant stored as 09:00Z. Each pgx connection gets
	// its own type map, so the scan location is set per
	// connection in AfterConnect rather than once on the config.
	if poolCfg.ConnConfig.RuntimeParams == nil {
		poolCfg.ConnConfig.RuntimeParams = map[string]string{}
	}
	poolCfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	poolCfg.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		if typ, ok := conn.TypeMap().TypeForOID(pgtype.TimestamptzOID); ok {
			if codec, ok := typ.Codec.(*pgtype.TimestamptzCodec); ok {
				codec.ScanLocation = time.UTC
			}
		}
		return nil
	}
	return poolCfg, nil
}

// DB is the platform database handle. It wraps a single pgx pool.
// Use the tenant-scoped helpers for tenant-owned data; use Pool
// only for platform-owned, tenant-free work such as migrations.
type DB struct {
	pool *pgxpool.Pool
}

// New opens the pool and pings the server once, so a bad DSN fails
// fast at startup instead of on the first request.
func New(ctx context.Context, cfg Config) (*DB, error) {
	poolCfg, err := ParseConfig(cfg)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database: open pool: %w", err)
	}
	db := &DB{pool: pool}
	if err := db.Health(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return db, nil
}

// NewFromDSN is New with the bounded defaults and the given DSN.
func NewFromDSN(ctx context.Context, dsn string) (*DB, error) {
	return New(ctx, DefaultConfig(dsn))
}

// Pool returns the underlying pool for platform-owned, tenant-free
// work only (migrations, health probes). Tenant-owned queries must
// go through the tenant-scoped helpers.
func (db *DB) Pool() *pgxpool.Pool { return db.pool }

// Close drains the pool.
func (db *DB) Close() {
	if db.pool != nil {
		db.pool.Close()
	}
}

// Health pings the database. This is the check /health/ready calls:
// the HTTP server reports ready only when Health returns nil. The
// wiring lives with the httpserver owner; see docs/database/.
func (db *DB) Health(ctx context.Context) error {
	if db.pool == nil {
		return errors.New("database: pool is not open")
	}
	if err := db.pool.Ping(ctx); err != nil {
		return fmt.Errorf("database: ping: %w", err)
	}
	return nil
}

// Stats exposes pool statistics for observability (DB pool + query
// latency metrics per ARCHITECTURE.md).
func (db *DB) Stats() *pgxpool.Stat {
	if db.pool == nil {
		return nil
	}
	s := db.pool.Stat()
	return s
}
