# Migration conventions

## Tool

Migrations run through the small reviewed runner in
`internal/platform/database` (`Migrator`), not golang-migrate or
goose. At this stage the schema is one platform-owned table, and
neither maintained tool was in the local module cache. The runner
is deliberately narrow and its behaviour is covered by
`repository_test.go` against a real database. Replace it with
golang-migrate when the schema grows past a handful of migrations
or when down-migration execution is needed in production, keeping
the same file naming and the `schema_migrations` table shape.

## Files

`migrations/<version>_<name>.up.sql`, version zero-padded to four
digits (`0001_outbox.up.sql`). A matching `.down.sql` may exist
for local development and test resets only. The runner never
executes `.down.sql` files.

## Rules

- Forward-only. Never edit a migration that has been applied
  anywhere. A checksum change on an applied migration fails the
  run loudly. Fix schema with a new migration.
- One transaction per migration. A failed migration leaves no
  partial schema behind.
- Production rollbacks are compensating migrations, never a down
  migration against live data.
- A migration creates only tables its owning module owns. Identity
  and academic tables belong to their domain owners and must not
  appear here. `0001` creates only the platform-owned
  `outbox_events` table.
- Every table gets `created_at` / `updated_at` defaults and, for
  tenant-owned rows, a `tenant_id` column. IDs are UUIDs
  (`gen_random_uuid()`), never sequential or guessable.
- Indexes follow actual query patterns. The outbox relay scans
  pending events per tenant, oldest first, so `0001` indexes
  `(tenant_id, status, occurred_at, id)` for that scan.

## Recording

Applied migrations live in `schema_migrations`
(`version`, `name`, `checksum`, `applied_at`). The runner
re-running is a no-op for applied versions.

## Wiring

The database package cannot embed `../../migrations` itself, so
the server owns the embed and hands the filesystem to the runner:

```go
//go:embed migrations
var migrationsFS embed.FS

mig, err := database.NewMigrator(db, migrationsFS, "migrations")
applied, err := mig.Migrate(ctx)
```

Run migrations at startup before serving traffic, and fail startup
on migration error. Never hand-edit production schema.

## Tests

Repository tests apply migrations from the checked-in directory
with `os.DirFS` and assert idempotency (`TestMigrateIsIdempotent`).
A test database is required; see `docs/database/POSTGRES_SETUP.md`.
