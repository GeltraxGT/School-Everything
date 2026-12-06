-- 0006 down: local development and test resets only. The
-- migration runner never executes .down.sql files, and production
-- rollbacks are compensating migrations.
DROP TABLE IF EXISTS attendance_corrections;
DROP TABLE IF EXISTS attendance_records;
DROP TABLE IF EXISTS attendance_sessions;
DROP TABLE IF EXISTS timetable_substitutions;
DROP TABLE IF EXISTS timetable_slots;
