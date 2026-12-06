-- 0016: identity sessions gain a nullable device_id linking a
-- session to a notifications device registration (migration 0010
-- devices table). A session created without a presented device
-- keeps device_id NULL and behaves exactly as before.
--
-- No foreign key to devices: devices belongs to the notifications
-- domain, and the modular-monolith boundary forbids a domain
-- owning another domain's table. The link is a plain UUID column
-- with an index; revocation is enforced at the service level by
-- the identity refresh path asking the notifications device
-- registry (identity.DeviceRegistry) whether the device is
-- revoked. A stale device_id (device row gone) is treated as not
-- revoked: the link is advisory, the session credential is still
-- the authority.
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS device_id uuid;
CREATE INDEX IF NOT EXISTS idx_sessions_device_id ON sessions (device_id);
