// Migration runner. Migrations are plain forward-only SQL files
// named <version>_<name>.up.sql, applied in version order inside
// one transaction each, and recorded in schema_migrations with a
// SHA-256 checksum. Re-running is a no-op for applied versions, and
// a checksum change on an applied migration fails loudly instead of
// silently diverging a database.
//
// Why a small runner instead of golang-migrate or goose: neither
// was in the module cache, and the maintained tools would add a
// second dependency and a CLI for a single-table schema at this
// stage. The runner is deliberately narrow (up-only, no down
// execution; rollbacks are compensating migrations) and its
// behaviour is covered by migrate_test.go against a real database.
// If the schema grows past a handful of migrations or needs
// down-migration execution in production, replace this with
// golang-migrate and keep the same file naming and the
// schema_migrations table shape. See docs/database/
// MIGRATION_CONVENTIONS.md.
package database

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

// Migrator applies SQL migrations from an fs.FS. Pass the embedded
// migrations directory from the caller: the database package cannot
// embed ../../migrations itself, so cmd/server owns the embed and
// hands the filesystem in. See docs/database/MIGRATION_CONVENTIONS.md.
type Migrator struct {
	db   *DB
	fsys fs.FS
	dir  string
}

// NewMigrator returns a Migrator reading *.up.sql files from dir
// inside fsys. dir is "." when fsys is already rooted at the
// migrations directory.
func NewMigrator(db *DB, fsys fs.FS, dir string) (*Migrator, error) {
	if db == nil || db.pool == nil {
		return nil, errors.New("database: pool is not open")
	}
	if fsys == nil {
		return nil, errors.New("database: migration filesystem is nil")
	}
	return &Migrator{db: db, fsys: fsys, dir: dir}, nil
}

// Migration is one applied or pending migration file.
type Migration struct {
	Version  int
	Name     string
	Checksum string
}

// Migrate applies every pending migration in version order and
// returns the versions it applied this run, in order. An empty
// result means the database was already current.
func (m *Migrator) Migrate(ctx context.Context) ([]int, error) {
	pending, err := m.listMigrations()
	if err != nil {
		return nil, err
	}
	if err := m.ensureTable(ctx); err != nil {
		return nil, err
	}
	applied, err := m.appliedVersions(ctx)
	if err != nil {
		return nil, err
	}
	var done []int
	for _, mig := range pending {
		if _, ok := applied[mig.Version]; ok {
			if applied[mig.Version] != mig.Checksum {
				return done, fmt.Errorf(
					"database: migration %04d checksum changed after it was applied; do not edit applied migrations, write a new one",
					mig.Version)
			}
			continue
		}
		if err := m.applyOne(ctx, mig); err != nil {
			return done, err
		}
		done = append(done, mig.Version)
	}
	return done, nil
}

// Applied returns the versions already recorded in schema_migrations.
func (m *Migrator) Applied(ctx context.Context) ([]int, error) {
	if err := m.ensureTable(ctx); err != nil {
		return nil, err
	}
	applied, err := m.appliedVersions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(applied))
	for v := range applied {
		out = append(out, v)
	}
	sort.Ints(out)
	return out, nil
}

func (m *Migrator) listMigrations() ([]Migration, error) {
	entries, err := fs.ReadDir(m.fsys, m.dir)
	if err != nil {
		return nil, fmt.Errorf("database: read migrations: %w", err)
	}
	var out []Migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		base := strings.TrimSuffix(e.Name(), ".up.sql")
		parts := strings.SplitN(base, "_", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return nil, fmt.Errorf("database: bad migration name %q, want <version>_<name>.up.sql", e.Name())
		}
		v, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("database: bad migration version in %q: %w", e.Name(), err)
		}
		raw, err := fs.ReadFile(m.fsys, joinPath(m.dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("database: read migration %q: %w", e.Name(), err)
		}
		sum := sha256.Sum256(raw)
		out = append(out, Migration{Version: v, Name: parts[1], Checksum: hex.EncodeToString(sum[:])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	for i := 1; i < len(out); i++ {
		if out[i].Version == out[i-1].Version {
			return nil, fmt.Errorf("database: duplicate migration version %04d", out[i].Version)
		}
	}
	return out, nil
}

func joinPath(dir, name string) string {
	if dir == "." || dir == "" {
		return name
	}
	return strings.TrimSuffix(dir, "/") + "/" + name
}

func (m *Migrator) ensureTable(ctx context.Context) error {
	const sql = `CREATE TABLE IF NOT EXISTS schema_migrations (
		version integer PRIMARY KEY,
		name text NOT NULL,
		checksum text NOT NULL,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`
	_, err := m.db.pool.Exec(ctx, sql)
	if err != nil {
		return fmt.Errorf("database: create schema_migrations: %w", err)
	}
	return nil
}

func (m *Migrator) appliedVersions(ctx context.Context) (map[int]string, error) {
	rows, err := m.db.pool.Query(ctx, `SELECT version, checksum FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("database: read schema_migrations: %w", err)
	}
	defer rows.Close()
	out := make(map[int]string)
	for rows.Next() {
		var v int
		var sum string
		if err := rows.Scan(&v, &sum); err != nil {
			return nil, fmt.Errorf("database: scan schema_migrations: %w", err)
		}
		out[v] = sum
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("database: read schema_migrations: %w", err)
	}
	return out, nil
}

func (m *Migrator) applyOne(ctx context.Context, mig Migration) error {
	raw, err := fs.ReadFile(m.fsys, joinPath(m.dir, migrationFile(mig)))
	if err != nil {
		return fmt.Errorf("database: read migration %04d: %w", mig.Version, err)
	}
	tx, err := m.db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("database: begin migration %04d: %w", mig.Version, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, string(raw)); err != nil {
		return fmt.Errorf("database: apply migration %04d (%s): %w", mig.Version, mig.Name, err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version, name, checksum) VALUES ($1, $2, $3)`,
		mig.Version, mig.Name, mig.Checksum); err != nil {
		return fmt.Errorf("database: record migration %04d: %w", mig.Version, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("database: commit migration %04d: %w", mig.Version, err)
	}
	return nil
}

func migrationFile(mig Migration) string {
	return fmt.Sprintf("%04d_%s.up.sql", mig.Version, mig.Name)
}
