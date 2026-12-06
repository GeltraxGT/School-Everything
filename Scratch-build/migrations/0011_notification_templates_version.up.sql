-- 0011: version column on notification_templates. The U6 brief
-- requires versioned templates, but migration 0010 created the
-- table without a version: every template update must bump a
-- monotonically increasing version so consumers can tell whether
-- the template they rendered against is still current. The
-- OpenAPI NotificationTemplate schema has no version field, so
-- the version stays internal (json:"-" on the DTO) until a
-- contract revision exposes it; the service stamps 1 on create
-- and increments on update.
ALTER TABLE notification_templates
    ADD COLUMN IF NOT EXISTS version integer NOT NULL DEFAULT 1
    CHECK (version >= 1);
