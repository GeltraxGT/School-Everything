-- 0010: notifications-owned tables: inbox notifications,
-- per-user preferences, tenant-scoped templates, device
-- registrations, and push delivery attempts.
-- Owner: internal/domains/notifications. No other module writes
-- to these tables; other modules read notification data through
-- the notifications interface, never by direct SQL.
--
-- Foreign keys follow the 0009 convention. notification_id and
-- device_id reference tables created here or in 0009-adjacent
-- scope, so they carry FKs. User references FK users (0002).
-- tenant_id is a plain UUID with NO FK to tenants, following
-- 0004-0007 and 0009: tenant existence is enforced by membership
-- in the service layer (ADR-011).
--
-- The contract calls the notification classifier "category"
-- (message, assessment, attendance, admissions, finance,
-- announcement, system); there is no separate "type" column.
-- dedup_key is UNIQUE per (tenant, user, category, key) through a
-- partial unique index, so a retried notification stores one
-- row while rows without a dedup key never collide with each
-- other. Delivery is never guaranteed: delivery_status records
-- queued/sent/delivered/failed, and push_deliveries keeps the
-- per-device attempt history with last_error as the dead-letter
-- trail. The inbox is the source of truth for what a user has
-- seen; push payloads carry only minimal content.
--
-- Devices store a token hash, never the raw token: there is no
-- device_token column anywhere in this migration. The contract
-- says the token is write-only, accepted on registration, never
-- returned, and never logged. Rotating the token for the same
-- installation updates the registration instead of creating a
-- duplicate: one row per (tenant, user, installation_id).
-- is_revoked is kept consistent with revoked_at by CHECK.
CREATE TABLE IF NOT EXISTS notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id),
    category text NOT NULL
        CHECK (category IN ('message', 'assessment', 'attendance', 'admissions', 'finance', 'announcement', 'system')),
    title text NOT NULL,
    body text NOT NULL DEFAULT '',
    data jsonb NOT NULL DEFAULT '{}'::jsonb,
    deep_link text,
    related_resource_type text,
    related_resource_id uuid,
    delivery_status text NOT NULL DEFAULT 'queued'
        CHECK (delivery_status IN ('queued', 'sent', 'delivered', 'failed')),
    dedup_key text,
    read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (char_length(title) <= 200),
    CHECK (char_length(body) <= 1000)
);

-- One row per dedup key: a retried notification stores once.
-- Partial, so rows with no dedup key never collide.
CREATE UNIQUE INDEX IF NOT EXISTS idx_notifications_dedup
    ON notifications (tenant_id, user_id, category, dedup_key)
    WHERE dedup_key IS NOT NULL;

-- Inbox list by user, newest first.
CREATE INDEX IF NOT EXISTS idx_notifications_tenant_user_created
    ON notifications (tenant_id, user_id, created_at DESC, id DESC);
-- Unread inbox: the unread-only list and badge count.
CREATE INDEX IF NOT EXISTS idx_notifications_unread
    ON notifications (tenant_id, user_id, created_at DESC)
    WHERE read_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_notifications_tenant_category
    ON notifications (tenant_id, category, created_at DESC);

CREATE TABLE IF NOT EXISTS notification_preferences (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id),
    push_enabled boolean NOT NULL DEFAULT true,
    email_enabled boolean NOT NULL DEFAULT true,
    sms_enabled boolean NOT NULL DEFAULT false,
    lock_screen_privacy text NOT NULL DEFAULT 'minimal'
        CHECK (lock_screen_privacy IN ('minimal', 'full')),
    quiet_hours_start text
        CHECK (quiet_hours_start IS NULL OR quiet_hours_start ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    quiet_hours_end text
        CHECK (quiet_hours_end IS NULL OR quiet_hours_end ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    quiet_hours_timezone text,
    categories jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, user_id),
    CHECK ((quiet_hours_start IS NULL) = (quiet_hours_end IS NULL))
);

CREATE INDEX IF NOT EXISTS idx_notification_preferences_tenant_user
    ON notification_preferences (tenant_id, user_id);

CREATE TABLE IF NOT EXISTS notification_templates (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    key text NOT NULL,
    name text NOT NULL,
    category text NOT NULL
        CHECK (category IN ('message', 'assessment', 'attendance', 'admissions', 'finance', 'announcement', 'system')),
    channels text[] NOT NULL DEFAULT '{}',
    default_title_template text NOT NULL,
    default_body_template text NOT NULL,
    locales jsonb NOT NULL DEFAULT '[]'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, key),
    CHECK (char_length(key) <= 128),
    CHECK (char_length(name) <= 200),
    CHECK (char_length(default_title_template) <= 500),
    CHECK (char_length(default_body_template) <= 2000)
);

CREATE INDEX IF NOT EXISTS idx_notification_templates_tenant_category
    ON notification_templates (tenant_id, category);

CREATE TABLE IF NOT EXISTS devices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id),
    installation_id text NOT NULL,
    platform text NOT NULL
        CHECK (platform IN ('android', 'ios', 'web')),
    token_hash text NOT NULL,
    device_model text,
    app_version text,
    is_revoked boolean NOT NULL DEFAULT false,
    revoked_at timestamptz,
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, user_id, installation_id),
    CHECK (char_length(installation_id) <= 128),
    CHECK (is_revoked = (revoked_at IS NOT NULL))
);

-- Device lookup by user: the devices a push fan-out targets.
CREATE INDEX IF NOT EXISTS idx_devices_tenant_user
    ON devices (tenant_id, user_id, platform);
-- Active devices only: revoked rows are skipped by delivery.
CREATE INDEX IF NOT EXISTS idx_devices_active
    ON devices (tenant_id, user_id, last_seen_at DESC)
    WHERE revoked_at IS NULL;
-- Token-hash lookup for rotation and invalid-token cleanup.
CREATE INDEX IF NOT EXISTS idx_devices_token_hash
    ON devices (token_hash);

CREATE TABLE IF NOT EXISTS push_deliveries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    notification_id uuid NOT NULL REFERENCES notifications (id) ON DELETE CASCADE,
    device_id uuid REFERENCES devices (id) ON DELETE SET NULL,
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'sent', 'delivered', 'failed')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_push_deliveries_notification
    ON push_deliveries (tenant_id, notification_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_push_deliveries_device
    ON push_deliveries (tenant_id, device_id, created_at DESC);
-- Retry scan: queued or failed deliveries, oldest first.
CREATE INDEX IF NOT EXISTS idx_push_deliveries_retry
    ON push_deliveries (tenant_id, status, created_at ASC)
    WHERE status IN ('queued', 'failed');

-- Row-level security, defense in depth only, following 0008: the
-- query-boundary checks and the cross-tenant tests are the real
-- isolation guarantee. The application connects as the table
-- owner today, so these policies bite for a future non-owner app
-- role, not for the owner connection.
ALTER TABLE notifications ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE devices ENABLE ROW LEVEL SECURITY;
ALTER TABLE push_deliveries ENABLE ROW LEVEL SECURITY;

CREATE POLICY notifications_tenant_isolation ON notifications
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY notification_preferences_tenant_isolation ON notification_preferences
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY notification_templates_tenant_isolation ON notification_templates
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY devices_tenant_isolation ON devices
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY push_deliveries_tenant_isolation ON push_deliveries
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
