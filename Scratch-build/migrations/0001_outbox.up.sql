-- 0001: platform-owned transactional outbox table.
-- Owner: internal/platform/events (platform). No domain module
-- writes to this table directly; domains append through
-- database.PostgresOutbox in the same transaction as their change.
-- Event payloads must not contain secrets or unnecessary student
-- data; consumers fetch authorized details through domain interfaces.
CREATE TABLE IF NOT EXISTS outbox_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id text NOT NULL UNIQUE,
    event_type text NOT NULL,
    event_version integer NOT NULL DEFAULT 1,
    tenant_id text NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    correlation_id text NOT NULL DEFAULT '',
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'done', 'dead')),
    attempts integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Relay scan: pending events for a tenant, oldest first.
CREATE INDEX IF NOT EXISTS idx_outbox_pending
    ON outbox_events (tenant_id, status, occurred_at, id)
    WHERE status = 'pending';

-- Idempotency / dedup lookups by event_id are served by the unique
-- constraint; this index supports per-type inspection.
CREATE INDEX IF NOT EXISTS idx_outbox_event_type
    ON outbox_events (event_type, occurred_at);
