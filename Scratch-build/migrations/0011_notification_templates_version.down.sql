-- 0011 down: drop the template version column.
ALTER TABLE notification_templates DROP COLUMN IF EXISTS version;
