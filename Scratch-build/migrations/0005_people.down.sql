-- 0005 down: drop every table migration 0005 created.
-- Local development and test resets only; production rollbacks
-- are compensating migrations, never a down migration.
-- students and admissions_applications reference each other
-- (fk_students_application_id, fk_applications_student_id), so
-- neither table can drop first: drop both constraints, then the
-- tables.
ALTER TABLE IF EXISTS students
    DROP CONSTRAINT IF EXISTS fk_students_application_id;
ALTER TABLE IF EXISTS admissions_applications
    DROP CONSTRAINT IF EXISTS fk_applications_student_id;
DROP TABLE IF EXISTS student_status_changes;
DROP TABLE IF EXISTS application_guardians;
DROP TABLE IF EXISTS student_consents;
DROP TABLE IF EXISTS guardian_relationships;
DROP TABLE IF EXISTS admissions_applications;
DROP TABLE IF EXISTS students;
DROP TABLE IF EXISTS guardians;
DROP TABLE IF EXISTS admissions_enquiries;
