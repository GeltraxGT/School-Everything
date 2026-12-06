-- 0007 down: drop the assessment-owned tables. The migrator is
-- up-only in production (see internal/platform/database/migrate.go);
-- this file exists so a test database can be reset by hand.
DROP TABLE IF EXISTS mark_corrections;
DROP TABLE IF EXISTS marks;
DROP TABLE IF EXISTS assessments;
DROP TABLE IF EXISTS grading_schemes;
