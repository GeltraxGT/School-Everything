-- 0016 down: drop the sessions.device_id link and its index.
DROP INDEX IF EXISTS idx_sessions_device_id;
ALTER TABLE sessions DROP COLUMN IF EXISTS device_id;
