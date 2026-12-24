-- Mock data for the local demo school, so every admin screen has something
-- to show. Run `make seed` first, then `make mock`. All names are invented.
-- Dates are relative to today. Runs once: a second run changes nothing.
-- `/seed -reset` clears it together with the rest of the demo school.
\set ON_ERROR_STOP on
SET timezone = 'Asia/Kolkata';
SELECT EXISTS (SELECT 1 FROM students s JOIN tenants t ON t.id = s.tenant_id
               WHERE t.short_name = 'smoke-demo' AND s.id = md5('mock-student-1')::uuid) AS done,
       NOT EXISTS (SELECT 1 FROM tenants WHERE short_name = 'smoke-demo') AS missing \gset
\if :missing
  \echo 'No demo school found. Run: make seed'
  \quit
\endif
\if :done
  \echo 'Mock data is already loaded.'
  \quit
\endif

BEGIN;
SELECT setseed(0.42);
SELECT t.id AS t, y.id AS y, c.id AS c FROM tenants t
  JOIN academic_years y ON y.tenant_id = t.id JOIN campuses c ON c.tenant_id = t.id
  WHERE t.short_name = 'smoke-demo' ORDER BY y.created_at, c.created_at LIMIT 1 \gset
SELECT max(id::text) FILTER (WHERE email = 'admin@smoke.test') AS admin,
       max(id::text) FILTER (WHERE email = 'teacher@smoke.test') AS teacher,
       max(id::text) FILTER (WHERE email = 'staff1@smoke.test') AS staff1,
       max(id::text) FILTER (WHERE email = 'staff2@smoke.test') AS staff2,
       max(id::text) FILTER (WHERE email = 'warden@smoke.test') AS warden,
       max(id::text) FILTER (WHERE email = 'accountant@smoke.test') AS accountant,
       max(id::text) FILTER (WHERE email = 'parent@smoke.test') AS parent FROM users \gset
SELECT set_config('app.current_tenant_id', :'t', true);

-- Stable ids, a repeatable list pick, and "n days ago at hh:mm".
CREATE FUNCTION pg_temp.mid(k text) RETURNS uuid LANGUAGE sql IMMUTABLE AS $$ SELECT md5('mock-' || k)::uuid $$;
CREATE FUNCTION pg_temp.pick(a text[], n bigint) RETURNS text LANGUAGE sql IMMUTABLE AS $$ SELECT a[1 + n % array_length(a, 1)] $$;
CREATE FUNCTION pg_temp.ago(d numeric, hm time DEFAULT '10:00') RETURNS timestamptz LANGUAGE sql STABLE AS
  $$ SELECT least(current_date - floor(d)::int + hm, now())::timestamptz $$;

-- ---- people ----------------------------------------------------------
-- '!' is no valid hash: these accounts exist to be shown. The librarian and
-- the transport manager get a password below; nobody else can log in.
CREATE TEMP TABLE staff ON COMMIT DROP AS
SELECT pg_temp.mid('user-' || k) AS id, k, name, role FROM (VALUES
  ('math', 'Ritu Malhotra', 'teacher'), ('eng', 'Joseph Mathew', 'teacher'), ('sci', 'Farah Siddiqui', 'teacher'),
  ('hin', 'Suresh Tiwari', 'teacher'), ('sst', 'Nandini Rao', 'teacher'), ('pe', 'Vikram Rathore', 'teacher'),
  ('lib', 'Leela Menon', 'librarian'), ('transport', 'Gopal Yadav', 'transport_manager'),
  ('driver1', 'Ramesh Chauhan', 'driver'), ('driver2', 'Imran Sheikh', 'driver'), ('driver3', 'Balwinder Gill', 'driver')
) v(k, name, role);
INSERT INTO users (id, email, password_hash, display_name, status)
SELECT id, k || '.mock@smoke.test', '!', name, 'active' FROM staff ON CONFLICT (id) DO NOTHING; -- users survive a reset
INSERT INTO user_tenant_memberships (id, user_id, tenant_id, roles, status)
SELECT pg_temp.mid('member-' || k), id, :'t', jsonb_build_array(jsonb_build_object('role', role, 'scope_type', 'tenant', 'scope_id', :'t')), 'active' FROM staff;

-- One login per job, with the same demo password as warden@smoke.test:
-- a warden for each hostel, a gate guard, a librarian, a transport manager.
INSERT INTO users (id, email, password_hash, display_name, status)
SELECT pg_temp.mid('user-' || k), v.email, w.password_hash, name, 'active' FROM users w, (VALUES
  ('warden-f', 'warden.girls@smoke.test', 'Sunita Pillai'), ('guard', 'guard@smoke.test', 'Mohan Das')) v(k, email, name)
WHERE w.id = :'warden' ON CONFLICT (id) DO NOTHING;
UPDATE users SET password_hash = (SELECT password_hash FROM users WHERE id = :'warden') WHERE id IN (pg_temp.mid('user-lib'), pg_temp.mid('user-transport'));
INSERT INTO user_tenant_memberships (id, user_id, tenant_id, roles, status) SELECT pg_temp.mid('member-' || k), pg_temp.mid('user-' || k), :'t',
  jsonb_build_array(jsonb_build_object('role', role, 'scope_type', scope, 'scope_id', scope_id)), 'active' FROM (VALUES
  ('warden-f', 'hostel_warden', 'hostel_building', pg_temp.mid('house-f')::text), ('guard', 'gate_guard', 'tenant', :'t')) v(k, role, scope, scope_id);
UPDATE user_tenant_memberships SET roles = jsonb_build_array(jsonb_build_object('role', 'hostel_warden', 'scope_type', 'hostel_building', 'scope_id', pg_temp.mid('house-m')))
WHERE tenant_id = :'t' AND user_id = :'warden';

INSERT INTO academic_structures (id, tenant_id, kind, name, code, academic_year_id, parent_id, campus_id, created_at)
SELECT pg_temp.mid('G' || g), :'t', 'grade', 'Grade ' || g, 'G' || g, :'y', NULL::uuid, :'c'::uuid, now() + g * interval '2 ms' FROM unnest(ARRAY[6, 9, 10]) g;
INSERT INTO academic_structures (id, tenant_id, kind, name, code, academic_year_id, parent_id, campus_id, created_at)
SELECT pg_temp.mid('G' || g || '-A'), :'t', 'section', 'Grade ' || g || '-A', 'G' || g || '-A', :'y', pg_temp.mid('G' || g), :'c'::uuid, now() + g * interval '2 ms' + interval '1 ms' FROM unnest(ARRAY[6, 9, 10]) g;
CREATE TEMP TABLE class ON COMMIT DROP AS
SELECT id, name, code, code IN ('G6-A', 'G9-A', 'G10-A') AS is_new FROM academic_structures WHERE tenant_id = :'t' AND kind = 'section';

CREATE TEMP TABLE subj ON COMMIT DROP AS SELECT * FROM (VALUES
  (0, 'MATH', 'math', 'Mathematics'), (1, 'ENG', 'eng', 'English'), (2, 'SCI', 'sci', 'Science'),
  (3, 'HIN', 'hin', 'Hindi'), (4, 'SST', 'sst', 'Social Studies'), (5, 'PE', 'pe', 'Physical Education')) v(n, code, k, name);
INSERT INTO subjects (id, tenant_id, name, code, structure_id)
SELECT pg_temp.mid(s.code || c.code), :'t', s.name, s.code || '-' || c.code, c.id FROM subj s, class c WHERE c.is_new;
INSERT INTO faculty_assignments (tenant_id, staff_user_id, structure_id, subject_id, role, academic_year_id)
SELECT :'t', pg_temp.mid('user-' || s.k), c.id, pg_temp.mid(s.code || c.code), 'teacher', :'y' FROM subj s, class c WHERE c.is_new;
-- Subject = (period + day + class) mod 6 with one teacher per subject:
-- two of the new classes never need the same teacher at the same time.
INSERT INTO timetable_slots (tenant_id, structure_id, subject_id, staff_user_id, day_of_week, starts_at, ends_at, room, academic_year_id)
SELECT :'t', c.id, pg_temp.mid(s.code || c.code), pg_temp.mid('user-' || s.k), d, p.a, p.b, 'Room ' || c.code, :'y'
FROM (SELECT *, row_number() OVER (ORDER BY code) AS n FROM class WHERE is_new) c, generate_series(1, 5) d,
  (VALUES (0, '09:00', '09:45'), (1, '09:45', '10:30'), (2, '10:45', '11:30'), (3, '11:30', '12:15'), (4, '13:00', '13:45'), (5, '13:45', '14:30')) p(n, a, b),
  subj s WHERE s.n = (p.n + d + c.n) % 6;

CREATE TEMP TABLE pupil ON COMMIT DROP AS
SELECT pg_temp.mid('student-' || n) AS id, n, split_part(who, ' ', 1) AS first, split_part(who, ' ', 2) AS last, sex, code,
  n % 5 IN (1, 3) AS hostel, 0.80 + random() * 0.18 AS turnout, 48 + random() * 46 AS ability
FROM (SELECT row_number() OVER () AS n, * FROM (VALUES
  ('Arjun Mehta', 'm', 'G6-A'), ('Ira Kulkarni', 'f', 'G6-A'), ('Dev Bansal', 'm', 'G6-A'), ('Myra Joshi', 'f', 'G6-A'),
  ('Advait Pillai', 'm', 'G6-A'), ('Sara Qureshi', 'f', 'G6-A'), ('Yuvan Das', 'm', 'G6-A'), ('Kiara Bose', 'f', 'G6-A'),
  ('Nikhil Saxena', 'm', 'G9-A'), ('Tanvi Deshmukh', 'f', 'G9-A'), ('Rehan Ali', 'm', 'G9-A'), ('Pooja Chawla', 'f', 'G9-A'),
  ('Siddharth Menon', 'm', 'G9-A'), ('Aditi Ghosh', 'f', 'G9-A'), ('Karan Thakur', 'm', 'G9-A'), ('Riya Kapoor', 'f', 'G9-A'),
  ('Harsh Agarwal', 'm', 'G10-A'), ('Navya Shetty', 'f', 'G10-A'), ('Aman Dhillon', 'm', 'G10-A'), ('Ishita Banerjee', 'f', 'G10-A'),
  ('Rohan Naidu', 'm', 'G10-A'), ('Fatima Ansari', 'f', 'G10-A'), ('Varun Bhatt', 'm', 'G10-A'), ('Shreya Pandey', 'f', 'G10-A'),
  ('Atharv Jain', 'm', 'G7-A'), ('Avni Chopra', 'f', 'G7-A'), ('Neel Dutta', 'm', 'G7-A'), ('Pari Malik', 'f', 'G7-A'),
  ('Om Hegde', 'm', 'G7-A'), ('Trisha Roy', 'f', 'G7-A'), ('Laksh Arora', 'm', 'G8-A'), ('Mira Kaur', 'f', 'G8-A'),
  ('Ayaan Khan', 'm', 'G8-A'), ('Janvi Mishra', 'f', 'G8-A'), ('Tejas Kamble', 'm', 'G8-A'), ('Diya Fernandes', 'f', 'G8-A')
) v(who, sex, code)) x;
INSERT INTO students (id, tenant_id, admission_number, first_name, last_name, date_of_birth, structure_id, academic_year_id, campus_id, roll_number, residency, created_at)
SELECT p.id, :'t', 'SMK-' || lpad((100 + n)::text, 4, '0'), first, last,
  make_date(extract(year FROM current_date)::int - 5 - substring(code FROM '\d+')::int, 1 + (n * 5 % 12)::int, 1 + (n * 7 % 28)::int),
  c.id, :'y', :'c', lpad(n::text, 2, '0'), CASE WHEN hostel THEN 'hosteller' ELSE 'day_scholar' END, pg_temp.ago(170 - n)
FROM pupil p JOIN class c USING (code);
-- The hand-written pupils have no roll number of their own: 01, 02, ... per class.
UPDATE students s SET roll_number = lpad(r.n::text, 2, '0')
FROM (SELECT id, row_number() OVER (PARTITION BY structure_id ORDER BY admission_number) n
  FROM students WHERE tenant_id = :'t' AND roll_number IS NULL AND structure_id IS NOT NULL) r WHERE s.id = r.id;
INSERT INTO roster_memberships (tenant_id, structure_id, student_id, academic_year_id)
SELECT :'t', c.id, p.id, :'y' FROM pupil p JOIN class c USING (code);
INSERT INTO guardians (id, tenant_id, first_name, last_name, email, phone, emergency_priority)
SELECT pg_temp.mid('guardian-' || n), :'t',
  pg_temp.pick(ARRAY['Rajesh', 'Sunita', 'Anil', 'Kavita', 'Mahesh', 'Rekha', 'Sanjay', 'Meena', 'Vijay', 'Anita', 'Prakash', 'Geeta'], n), last,
  lower(first || '.' || last) || '.family@example.com', '98765' || (10000 + n), 1 FROM pupil;
INSERT INTO guardian_relationships (tenant_id, guardian_id, student_id, relationship_type, verified, verified_at, verified_by_user_id)
SELECT :'t', pg_temp.mid('guardian-' || n), id, CASE n % 2 WHEN 0 THEN 'father' ELSE 'mother' END, n % 6 <> 0,
  CASE WHEN n % 6 <> 0 THEN pg_temp.ago(150) END, CASE WHEN n % 6 <> 0 THEN :'admin'::uuid END FROM pupil;
-- A hostel family: Dev lives in the boys' hostel, and both he and his
-- mother can sign in to see his room.
INSERT INTO users (id, email, password_hash, display_name, status)
SELECT pg_temp.mid('user-' || k), v.email, w.password_hash, name, 'active' FROM users w, (VALUES
  ('parent-h', 'parent.hostel@smoke.test', 'Kavita Bansal'), ('student-h', 'student@smoke.test', 'Dev Bansal')) v(k, email, name)
WHERE w.id = :'warden' ON CONFLICT (id) DO NOTHING;
INSERT INTO user_tenant_memberships (id, user_id, tenant_id, roles, status)
SELECT pg_temp.mid('member-' || k), pg_temp.mid('user-' || k), :'t', jsonb_build_array(jsonb_build_object('role', role, 'scope_type', 'tenant', 'scope_id', :'t')), 'active'
FROM (VALUES ('parent-h', 'parent'), ('student-h', 'student')) v(k, role);
UPDATE guardians SET user_id = pg_temp.mid('user-parent-h') WHERE id = pg_temp.mid('guardian-3');
UPDATE students SET user_id = pg_temp.mid('user-student-h') WHERE id = pg_temp.mid('student-3');
INSERT INTO student_consents (tenant_id, student_id, consent_type, granted, granted_by_guardian_id)
SELECT :'t', id, k, random() < 0.85, pg_temp.mid('guardian-' || n) FROM pupil, unnest(ARRAY['photo_use', 'field_trip', 'medical_care']) k;
INSERT INTO student_status_changes (tenant_id, student_id, change_type, to_structure_id, to_academic_year_id, effective_on, reason)
SELECT :'t', p.id, 'transferred', c.id, :'y', current_date - 60, 'Moved from another school' FROM pupil p JOIN class c USING (code) WHERE n IN (12, 27);

-- ---- admissions ------------------------------------------------------
INSERT INTO admissions_enquiries (id, tenant_id, enquirer_name, enquirer_phone, applying_for_structure_id, academic_year_id, notes, status, created_at)
SELECT pg_temp.mid('enquiry-' || n), :'t', who, '99887' || (20000 + n), pg_temp.mid(pg_temp.pick(ARRAY['G6', 'G9', 'G10'], n)), :'y', note, st, pg_temp.ago(n * 3)
FROM (VALUES (1, 'Alok Srivastava', 'Asked about the hostel.', 'open'), (2, 'Bhavna Patil', 'Wants a campus visit.', 'open'), (3, 'Charu Nanda', 'Asked for the fee sheet.', 'open'),
  (4, 'Dinesh Reddy', 'Sibling already here.', 'open'), (5, 'Esha Kohli', 'Applied online.', 'converted'), (6, 'Firoz Khan', 'Applied online.', 'converted'),
  (7, 'Gauri Nair', 'Applied after a visit.', 'converted'), (8, 'Hemant Joshi', 'Chose a school nearer home.', 'closed'), (9, 'Indu Pillai', 'Asked about bus routes.', 'open')) v(n, who, note, st);
INSERT INTO admissions_applications (id, tenant_id, enquiry_id, applicant_first_name, applicant_last_name, date_of_birth, applying_for_structure_id, academic_year_id, status, review_notes, decided_at, decided_by_user_id, student_id, created_at)
SELECT pg_temp.mid('application-' || n), :'t', CASE WHEN n <= 3 THEN pg_temp.mid('enquiry-' || (n + 4)) END, first, last, current_date - 4000 - n * 37,
  pg_temp.mid(pg_temp.pick(ARRAY['G6', 'G9', 'G10'], n)), :'y', st, note, CASE WHEN st IN ('accepted', 'rejected', 'enrolled') THEN pg_temp.ago(n) END,
  CASE WHEN st IN ('accepted', 'rejected', 'enrolled') THEN :'admin'::uuid END, CASE WHEN st = 'enrolled' THEN pg_temp.mid('student-' || (n - 9)) END, pg_temp.ago(n * 2 + 1)
FROM (VALUES (1, 'Aanya', 'Kohli', 'submitted', NULL), (2, 'Zaid', 'Khan', 'submitted', NULL), (3, 'Vivaan', 'Nair', 'submitted', NULL), (4, 'Kavya', 'Rastogi', 'submitted', NULL),
  (5, 'Parth', 'Sinha', 'under_review', 'Waiting for the last school report.'), (6, 'Mahi', 'Goyal', 'under_review', 'Interview booked.'), (7, 'Rudra', 'Pawar', 'under_review', NULL),
  (8, 'Anvi', 'Sood', 'accepted', 'Strong entrance test.'), (9, 'Kunal', 'Bisht', 'accepted', NULL),
  (10, 'Arjun', 'Mehta', 'enrolled', NULL), (11, 'Ira', 'Kulkarni', 'enrolled', NULL), (12, 'Dev', 'Bansal', 'enrolled', NULL),
  (13, 'Samar', 'Gill', 'rejected', 'No seats left in this grade.'), (14, 'Tara', 'Dsouza', 'withdrawn', 'Family moved city.')) v(n, first, last, st, note);

-- ---- attendance: the new students join the days already marked ------
INSERT INTO attendance_sessions (id, tenant_id, structure_id, date, starts_at, status, marked_by_user_id, created_at)
SELECT pg_temp.mid('session-' || c.code || d.date), :'t', c.id, d.date, '09:00', 'closed', :'admin', d.date + time '09:10'
FROM class c, (SELECT DISTINCT date FROM attendance_sessions WHERE tenant_id = :'t') d WHERE c.is_new;
INSERT INTO attendance_records (tenant_id, session_id, student_id, status, marked_by_user_id, marked_at)
SELECT :'t', s.id, p.id, CASE WHEN r < turnout THEN 'present' WHEN r < turnout + 0.05 THEN 'late' WHEN r > 0.985 THEN 'excused' ELSE 'absent' END, :'admin', s.date + time '09:10'
FROM (SELECT p.*, s.id AS sid, random() AS r FROM pupil p JOIN class c USING (code) JOIN attendance_sessions s ON s.structure_id = c.id AND s.tenant_id = :'t') p
JOIN attendance_sessions s ON s.id = p.sid;
INSERT INTO attendance_corrections (tenant_id, session_id, student_id, requested_status, reason, requested_by_user_id)
SELECT DISTINCT ON (r.student_id) :'t', r.session_id, r.student_id, 'late', 'Bus was late, reached before the second lesson.', :'teacher'
FROM attendance_records r JOIN pupil p ON p.id = r.student_id WHERE r.status = 'absent' AND p.n IN (3, 14, 26) ORDER BY r.student_id, r.marked_at DESC;
INSERT INTO timetable_substitutions (tenant_id, slot_id, absent_staff_user_id, substitute_staff_user_id, date, status, approved_by_user_id)
SELECT :'t', id, staff_user_id, :'staff2', current_date + (8 - extract(isodow FROM current_date))::int, CASE WHEN starts_at = '09:00' THEN 'approved' ELSE 'requested' END, CASE WHEN starts_at = '09:00' THEN :'admin'::uuid END
FROM timetable_slots WHERE structure_id = pg_temp.mid('G9-A') AND day_of_week = 1 AND starts_at IN ('09:00', '10:45');

-- ---- terms, assessments, marks ---------------------------------------
INSERT INTO terms (id, tenant_id, academic_year_id, name, starts_on, ends_on, status)
SELECT pg_temp.mid('term-' || n), :'t', id, 'Term ' || n, starts_on + a, starts_on + b, st
FROM academic_years, (VALUES (1, 0, 182, 'closed'), (2, 183, 290, 'active'), (3, 291, 364, 'draft')) v(n, a, b, st) WHERE id = :'y';
INSERT INTO holidays (tenant_id, academic_year_id, campus_id, name, starts_on, ends_on)
SELECT :'t', :'y', :'c', v.name, starts_on + a, starts_on + b FROM academic_years,
  (VALUES ('Independence Day', 136, 136), ('Diwali break', 218, 224), ('Winter break', 268, 275), ('Republic Day', 300, 300)) v(name, a, b) WHERE id = :'y';
INSERT INTO grading_schemes (id, tenant_id, name, boundaries, pass_percentage, academic_year_id) VALUES (pg_temp.mid('scheme'), :'t', 'School grades', '[
  {"grade":"A+","min_percentage":90,"max_percentage":100},{"grade":"A","min_percentage":80,"max_percentage":89.99},{"grade":"B+","min_percentage":70,"max_percentage":79.99},
  {"grade":"B","min_percentage":60,"max_percentage":69.99},{"grade":"C","min_percentage":50,"max_percentage":59.99},{"grade":"D","min_percentage":35,"max_percentage":49.99},
  {"grade":"F","min_percentage":0,"max_percentage":34.99}]', 35, :'y');
INSERT INTO assessments (id, tenant_id, title, kind, subject_id, structure_id, term_id, grading_scheme_id, max_marks, weightage, held_on, status, created_at)
SELECT pg_temp.mid('assess-' || c.code || s.code || e.n), :'t', s.name || ' ' || e.title || ', ' || c.name, e.kind, sb.id, c.id, pg_temp.mid('term-' || e.term), pg_temp.mid('scheme'),
  e.max, e.weight, current_date - e.days - s.n, CASE WHEN e.n < 3 THEN 'published' ELSE pg_temp.pick(ARRAY['published', 'published', 'approved', 'marks_open', 'draft'], s.n) END, pg_temp.ago(e.days + s.n + 7)
FROM class c JOIN subj s ON s.code <> 'PE' JOIN subjects sb ON sb.tenant_id = :'t' AND sb.code = s.code || '-' || c.code,
  (VALUES (1, 'unit test 1', 'test', 1, 25, 25, 140), (2, 'half-yearly exam', 'exam', 1, 100, 75, 90), (3, 'unit test 2', 'test', 2, 25, 100, 12)) e(n, title, kind, term, max, weight, days);
-- Every enrolled student gets marks, the ten from `make seed` too.
INSERT INTO marks (tenant_id, assessment_id, student_id, marks, status, grade, moderated_by_user_id)
SELECT :'t', aid, sid, CASE WHEN there THEN round((pct * max_marks / 100)::numeric) END, CASE WHEN there THEN 'present' ELSE 'absent' END,
  CASE WHEN there AND st IN ('approved', 'published') THEN (SELECT b->>'grade' FROM grading_schemes g, jsonb_array_elements(g.boundaries) b
    WHERE g.id = pg_temp.mid('scheme') AND round((pct * max_marks / 100)::numeric) * 100 / max_marks >= (b->>'min_percentage')::numeric ORDER BY (b->>'min_percentage')::numeric DESC LIMIT 1) END,
  CASE WHEN st IN ('approved', 'published') THEN :'admin'::uuid END
FROM (SELECT a.id AS aid, a.max_marks, a.status AS st, s.id AS sid, random() < 0.97 AS there,
        greatest(12, least(99, coalesce(p.ability, 50 + (hashtext(s.id::text) & 1023) * 44 / 1023.0) + (random() - 0.5) * 22)) AS pct
      FROM assessments a JOIN students s ON s.tenant_id = a.tenant_id AND s.structure_id = a.structure_id LEFT JOIN pupil p ON p.id = s.id
      WHERE a.tenant_id = :'t' AND a.status <> 'draft') x;

-- ---- fees ------------------------------------------------------------
INSERT INTO finance_fee_heads (id, tenant_id, category, code, name, description)
SELECT pg_temp.mid('head-' || code), :'t', cat, code, name, about FROM (VALUES
  ('tuition', 'TUITION', 'Tuition fee', 'Teaching for one term'), ('hostel', 'HOSTEL', 'Hostel fee', 'Room and meals for one term'), ('transport', 'BUS', 'Bus fee', 'School bus for one term'),
  ('examination', 'EXAM', 'Exam fee', 'Half-yearly and final exams'), ('library', 'LIBRARY', 'Library fee', 'Yearly library membership'), ('other', 'ACTIVITY', 'Activity fee', 'Sports, music and trips')) v(cat, code, name, about);
INSERT INTO finance_fee_plans (id, tenant_id, fee_head_id, academic_year_id, name, amount_minor, currency, instalment_count, is_active)
SELECT pg_temp.mid('plan-' || k), :'t', pg_temp.mid('head-' || head), :'y', name, amt, 'INR', cnt, act FROM (VALUES
  ('junior', 'TUITION', 'Tuition, Grades 6 to 8', 3750000, 3, true), ('senior', 'TUITION', 'Tuition, Grades 9 and 10', 4650000, 3, true), ('hostel', 'HOSTEL', 'Hostel, shared room', 5400000, 3, true),
  ('bus', 'BUS', 'School bus, all routes', 960000, 3, true), ('exam', 'EXAM', 'Exams, full year', 120000, 1, true), ('library', 'LIBRARY', 'Library membership', 60000, 1, true),
  ('activity', 'ACTIVITY', 'Activities, last year', 180000, 1, false)) v(k, head, name, amt, cnt, act);
INSERT INTO finance_fee_schedules (tenant_id, fee_plan_id, name, amount_minor, currency, due_date, sequence)
SELECT :'t', id, 'Term ' || n, amount_minor / instalment_count, 'INR', current_date + (ARRAY[-150, -32, 33])[n], n
FROM finance_fee_plans p, generate_series(1, 3) n WHERE p.tenant_id = :'t' AND n <= p.instalment_count;

-- share = how much is paid. Three tuition terms, one bus or hostel bill.
CREATE TEMP TABLE bill ON COMMIT DROP AS
SELECT pg_temp.mid('invoice-' || p.n || '-' || v.k) AS id, row_number() OVER (ORDER BY v.issued, p.n) AS seq, p.id AS student, v.*,
  CASE v.k WHEN 'stay' THEN CASE WHEN hostel THEN 1800000 ELSE 320000 END ELSE CASE WHEN code IN ('G9-A', 'G10-A') THEN 1550000 ELSE 1250000 END END AS total,
  CASE v.k WHEN 'stay' THEN CASE WHEN hostel THEN 'Hostel fee, Term 2' ELSE 'Bus fee, Term 2' END ELSE 'Tuition fee, ' || v.label END AS line,
  CASE v.k WHEN 'stay' THEN CASE WHEN hostel THEN 'hostel' ELSE 'bus' END ELSE CASE WHEN code IN ('G9-A', 'G10-A') THEN 'senior' ELSE 'junior' END END AS plan,
  CASE v.k WHEN 't1' THEN CASE WHEN p.n % 17 = 0 THEN 0.5 ELSE 1 END WHEN 't2' THEN (ARRAY[1, 1, 0.5, 1, 0, 1, 1, 0.4, 1])[1 + p.n % 9]
    WHEN 'stay' THEN (ARRAY[1, 0, 1, 1, 0.5, 1, 1])[1 + p.n % 7] ELSE (ARRAY[0, 0, 1, 0, 0, 0, 0.5])[1 + p.n % 7] END AS share,
  pg_temp.pick(ARRAY['upi', 'upi', 'bank_transfer', 'card', 'upi', 'cash', 'cheque', 'gateway'], p.n + v.issued) AS method, (random() * 25)::int AS wait
FROM pupil p, (VALUES ('t1', 'Term 1', 165, -150), ('t2', 'Term 2', 60, -32), ('stay', '', 55, -40), ('t3', 'Term 3', 14, 33)) v(k, label, issued, due);
SELECT max(substr(invoice_number, 5)::int) AS inv0 FROM finance_invoices WHERE tenant_id = :'t' \gset
SELECT max(substr(receipt_number, 5)::int) AS rcp0 FROM finance_receipts WHERE tenant_id = :'t' \gset
INSERT INTO finance_invoices (id, tenant_id, student_id, academic_year_id, fee_plan_id, invoice_number, status, total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency, due_date, issued_at, idempotency_key, created_at)
SELECT id, :'t', student, :'y', pg_temp.mid('plan-' || plan), 'INV-' || lpad((:inv0 + seq)::text, 6, '0'),
  CASE WHEN k = 't3' AND share = 0 AND seq % 6 = 0 THEN 'draft' ELSE 'issued' END, total, 0, total, 'INR', current_date + due, pg_temp.ago(issued), 'mock-' || id, pg_temp.ago(issued) FROM bill;
UPDATE finance_invoices SET issued_at = NULL WHERE tenant_id = :'t' AND status = 'draft' AND idempotency_key LIKE 'mock-%';
INSERT INTO finance_invoice_lines (tenant_id, invoice_id, amount_minor, currency, description, source_type, source_id)
SELECT :'t', id, total, 'INR', line, 'fee_plan', pg_temp.mid('plan-' || plan) FROM bill;
INSERT INTO finance_payments (id, tenant_id, invoice_id, student_id, amount_minor, currency, method, gateway_reference, status, paid_at, receipt_id, recorded_by, idempotency_key, created_at)
SELECT pg_temp.mid('pay' || id), :'t', id, student, total * share, 'INR', method, CASE WHEN method = 'gateway' THEN 'mock_' || left(id::text, 8) END,
  CASE WHEN issued > 50 AND seq % 4 <> 0 THEN 'reconciled' ELSE 'recorded' END, at, pg_temp.mid('receipt' || id), :'accountant', 'mock-pay-' || id, at
FROM (SELECT *, pg_temp.ago(greatest(issued - 2 - wait, seq % 12), time '10:00' + (seq % 300) * interval '1 minute') AS at FROM bill) b WHERE share > 0;
INSERT INTO finance_receipts (id, tenant_id, payment_id, invoice_id, student_id, receipt_number, amount_minor, currency, issued_at)
SELECT receipt_id, tenant_id, id, invoice_id, student_id, 'RCP-' || lpad((:rcp0 + row_number() OVER (ORDER BY paid_at, id))::text, 6, '0'), amount_minor, 'INR', paid_at
FROM finance_payments WHERE tenant_id = :'t' AND idempotency_key LIKE 'mock-pay-%';

INSERT INTO finance_waivers (id, tenant_id, invoice_id, student_id, amount_minor, currency, reason, status, decided_by, created_at)
SELECT pg_temp.mid('waiver-' || r), :'t', id, student, (ARRAY[200000, 150000, 100000, 250000, 120000])[r], 'INR',
  (ARRAY['Family medical emergency', 'Second child discount missed', 'Late joining, part term', 'Father lost his job', 'Fee charged for a closed week'])[r],
  st, CASE WHEN st <> 'requested' THEN :'admin'::uuid END, pg_temp.ago(20 - r * 3)
FROM (SELECT *, row_number() OVER (ORDER BY seq) AS r FROM bill WHERE k IN ('t2', 'stay') AND share < 1) b JOIN (VALUES (1, 'approved'), (2, 'requested'), (3, 'rejected'), (4, 'requested'), (5, 'approved')) v(n, st) ON v.n = b.r;
INSERT INTO finance_refunds (id, tenant_id, payment_id, invoice_id, student_id, amount_minor, currency, reason, status, decided_by, idempotency_key, created_at)
SELECT pg_temp.mid('refund-' || r), :'t', pg_temp.mid('pay' || id), id, student, (ARRAY[50000, 80000, 120000, 60000, 90000])[r], 'INR',
  (ARRAY['Paid twice by mistake', 'Left the bus route', 'Trip was cancelled', 'Exam fee charged twice', 'Hostel room changed'])[r],
  st, CASE WHEN st <> 'requested' THEN :'admin'::uuid END, 'mock-refund-' || r, pg_temp.ago(10 - r)
FROM (SELECT *, row_number() OVER (ORDER BY seq DESC) AS r FROM bill WHERE k = 't2' AND share = 1) b JOIN (VALUES (1, 'requested'), (2, 'approved'), (3, 'requested'), (4, 'rejected'), (5, 'requested')) v(n, st) ON v.n = b.r;
-- Same rule as refreshInvoiceTotals in internal/domains/finance/repository.go.
UPDATE finance_invoices i SET paid_amount_minor = paid, outstanding_amount_minor = greatest(0, total_amount_minor - paid - waived),
  status = CASE WHEN total_amount_minor <= paid + waived THEN 'paid' WHEN paid > 0 OR waived > 0 THEN 'partially_paid' WHEN due_date < current_date THEN 'overdue' ELSE i.status END
FROM (SELECT b.id, coalesce((SELECT sum(amount_minor) FROM finance_payments WHERE invoice_id = b.id), 0) - coalesce((SELECT sum(amount_minor) FROM finance_refunds WHERE invoice_id = b.id AND status = 'approved'), 0) AS paid,
        coalesce((SELECT sum(amount_minor) FROM finance_waivers WHERE invoice_id = b.id AND status = 'approved'), 0) AS waived FROM bill b) x WHERE x.id = i.id;
INSERT INTO finance_ledger_entries (tenant_id, invoice_id, student_id, reference_id, entry_type, debit_amount_minor, credit_amount_minor, balance_after_minor, currency, description, created_at)
SELECT :'t', inv, student, ref, kind, dr, cr, sum(dr - cr) OVER (PARTITION BY student ORDER BY at, ord, ref), 'INR', about, at FROM (
  SELECT id AS inv, student_id AS student, id AS ref, 'invoice_issued' AS kind, total_amount_minor AS dr, 0::bigint AS cr, 'Invoice ' || invoice_number || ' issued' AS about, issued_at AS at, 1 AS ord
    FROM finance_invoices WHERE tenant_id = :'t' AND idempotency_key LIKE 'mock-%' AND status <> 'draft'
  UNION ALL SELECT invoice_id, student_id, id, 'payment_recorded', 0, amount_minor, 'Fee payment', paid_at, 2 FROM finance_payments WHERE tenant_id = :'t' AND idempotency_key LIKE 'mock-pay-%'
  UNION ALL SELECT invoice_id, student_id, id, 'waiver_approved', 0, amount_minor, 'Waiver approved', created_at, 3 FROM finance_waivers WHERE tenant_id = :'t' AND status = 'approved'
  UNION ALL SELECT invoice_id, student_id, id, 'refund_approved', amount_minor, 0, 'Refund approved', created_at, 4 FROM finance_refunds WHERE tenant_id = :'t' AND status = 'approved') e;
INSERT INTO finance_overdue_records (tenant_id, invoice_id, student_id, amount_minor, currency, due_date, days_overdue)
SELECT :'t', id, student_id, outstanding_amount_minor, 'INR', due_date, current_date - due_date FROM finance_invoices
WHERE tenant_id = :'t' AND idempotency_key LIKE 'mock-%' AND outstanding_amount_minor > 0 AND due_date < current_date AND status <> 'draft';
INSERT INTO finance_concessions (tenant_id, student_id, academic_year_id, fee_head_id, type, value_type, value_minor, value_percent, reason, status)
SELECT :'t', pg_temp.mid('student-' || n), :'y', pg_temp.mid('head-TUITION'), ty, CASE WHEN pct IS NULL THEN 'fixed_amount' ELSE 'percentage' END, amt, pct, why, st FROM (VALUES
  (2, 'percentage_discount', NULL::bigint, 10::numeric, 'Second child in school', 'active'), (6, 'percentage_discount', NULL, 25, 'Merit, top of the class', 'active'), (9, 'fixed_discount', 200000, NULL, 'Staff family', 'active'),
  (15, 'concession', 350000, NULL, 'Sports quota', 'active'), (21, 'percentage_discount', NULL, 50, 'Need based', 'active'), (28, 'fixed_discount', 100000, NULL, 'Paid the full year early', 'expired'), (33, 'percentage_discount', NULL, 10, 'Sibling has left', 'revoked')) v(n, ty, amt, pct, why, st);
INSERT INTO finance_scholarships (tenant_id, student_id, academic_year_id, name, provider, amount_minor, currency)
SELECT :'t', pg_temp.mid('student-' || n), :'y', name, who, amt, 'INR' FROM (VALUES (6, 'Merit scholarship', 'School trust', 1000000), (18, 'Science talent award', 'State board', 600000)) v(n, name, who, amt);

-- ---- hostel ----------------------------------------------------------
INSERT INTO hostel_buildings (id, tenant_id, campus_id, name, building_type, address)
SELECT pg_temp.mid('house-' || k), :'t', :'c', name, ty, addr FROM (VALUES ('m', 'Nilgiri House', 'boys', 'North side of campus'), ('f', 'Kaveri House', 'girls', 'Near the main gate')) v(k, name, ty, addr);
INSERT INTO hostel_blocks (id, tenant_id, building_id, name) SELECT pg_temp.mid('block-' || k), :'t', pg_temp.mid('house-' || k), 'Block A' FROM unnest(ARRAY['m', 'f']) k;
INSERT INTO hostel_floors (id, tenant_id, block_id, floor_number, name) SELECT pg_temp.mid('floor-' || k || f), :'t', pg_temp.mid('block-' || k), f, 'Floor ' || f FROM unnest(ARRAY['m', 'f']) k, generate_series(1, 2) f;
INSERT INTO hostel_rooms (id, tenant_id, floor_id, room_number, room_type, capacity) SELECT pg_temp.mid('room-' || k || f || r), :'t', pg_temp.mid('floor-' || k || f), (f * 100 + r)::text, 'double', 2 FROM unnest(ARRAY['m', 'f']) k, generate_series(1, 2) f, generate_series(1, 3) r;
INSERT INTO hostel_beds (id, tenant_id, room_id, bed_number) SELECT pg_temp.mid('bed-' || k || ((f - 1) * 6 + (r - 1) * 2 + b)), :'t', pg_temp.mid('room-' || k || f || r), 'B' || b FROM unnest(ARRAY['m', 'f']) k, generate_series(1, 2) f, generate_series(1, 3) r, generate_series(1, 2) b;
CREATE TEMP TABLE boarder ON COMMIT DROP AS SELECT *, row_number() OVER (PARTITION BY sex ORDER BY n) AS bed, row_number() OVER (ORDER BY n) AS b FROM pupil WHERE hostel;
INSERT INTO hostel_allocations (id, tenant_id, student_id, bed_id, building_id, room_id, academic_year_id, check_in_at)
SELECT pg_temp.mid('stay-' || b), :'t', p.id, h.id, pg_temp.mid('house-' || sex), h.room_id, :'y', pg_temp.ago(150) FROM boarder p JOIN hostel_beds h ON h.id = pg_temp.mid('bed-' || sex || bed);
UPDATE hostel_beds SET status = 'occupied' WHERE id IN (SELECT bed_id FROM hostel_allocations WHERE tenant_id = :'t');
UPDATE hostel_beds SET status = 'maintenance' WHERE id = pg_temp.mid('bed-f12');
UPDATE hostel_rooms SET status = 'occupied' WHERE tenant_id = :'t' AND NOT EXISTS (SELECT 1 FROM hostel_beds b WHERE b.room_id = hostel_rooms.id AND b.status <> 'occupied');
INSERT INTO hostel_wardens (tenant_id, user_id, building_id, role, duty_phone) VALUES (:'t', :'warden', pg_temp.mid('house-m'), 'warden', '9876512345'), (:'t', pg_temp.mid('user-warden-f'), pg_temp.mid('house-f'), 'warden', '9876512346');
INSERT INTO hostel_applications (tenant_id, student_id, academic_year_id, building_id, preferred_room_type, status, decision_note)
SELECT :'t', p.id, :'y', pg_temp.mid('house-' || sex), 'double', st, note FROM pupil p JOIN (VALUES (2, 'submitted', NULL), (5, 'submitted', NULL), (10, 'under_review', NULL), (12, 'waitlisted', 'Waiting for a free bed'), (4, 'approved', NULL), (7, 'approved', NULL), (9, 'approved', NULL), (15, 'rejected', 'Lives close to school')) v(n, st, note) USING (n);
INSERT INTO hostel_out_passes (id, tenant_id, student_id, allocation_id, reason, leave_at, expected_return_at, actual_return_at, approved_by_user_id, guardian_approved, status, created_at)
SELECT pg_temp.mid('pass-' || v.n), :'t', p.id, pg_temp.mid('stay-' || v.n), why, now() + go * interval '1 hour', now() + back * interval '1 hour', now() + done * interval '1 hour',
  CASE WHEN st NOT IN ('requested', 'rejected') THEN :'warden'::uuid END, st <> 'rejected', st, now() + (least(go, 0) - 5) * interval '1 hour'
FROM (VALUES (1, 'Dentist visit', -3, 5, NULL::numeric, 'approved'), (2, 'Weekend at home', -30, -4, NULL, 'approved'), (3, 'Cousin''s wedding', 20, 68, NULL, 'requested'), (4, 'Buying sports shoes', 4, 8, NULL, 'requested'),
  (5, 'Family function', -75, -27, -28, 'returned'), (6, 'Eye check-up', -52, -46, -47, 'returned'), (7, 'Birthday party', -26, -20, NULL, 'rejected'), (8, 'Grandparents visiting', -2, 6, NULL, 'approved'), (10, 'Science fair in town', 18, 26, NULL, 'requested'), (13, 'Eye test', 21, 24, NULL, 'requested')) v(n, why, go, back, done, st)
JOIN boarder p ON p.b = v.n;
INSERT INTO hostel_gate_movements (tenant_id, student_id, direction, out_pass_id, client_movement_id, client_recorded_at, recorded_at, recorded_by_user_id, late)
SELECT :'t', student_id, d, id, 'mock-' || d || '-' || id, at, at, :'warden', false FROM hostel_out_passes o, LATERAL (VALUES ('out', leave_at), ('in', actual_return_at)) v(d, at) WHERE tenant_id = :'t' AND status IN ('approved', 'returned') AND at IS NOT NULL;
INSERT INTO hostel_gate_movements (tenant_id, student_id, direction, client_movement_id, client_recorded_at, recorded_at, recorded_by_user_id, late)
SELECT :'t', id, d, 'mock-walk-' || d || b, at, at, :'warden', d = 'in' AND b = 12 FROM boarder, LATERAL (VALUES ('out', pg_temp.ago(b - 8, '16:30')), ('in', pg_temp.ago(b - 8, CASE WHEN b = 12 THEN time '20:40' ELSE time '18:15' END))) v(d, at) WHERE b BETWEEN 9 AND 13;
INSERT INTO hostel_visitors (tenant_id, student_id, visitor_name, visitor_phone, relation, visit_date, purpose, checked_in_at, checked_out_at, status)
SELECT :'t', p.id, v.name, '98111' || (30000 + v.n), rel, current_date - d, why, CASE WHEN st <> 'registered' THEN pg_temp.ago(d, '11:15') END, CASE WHEN st = 'checked_out' THEN pg_temp.ago(d, '12:30') END, st
FROM (VALUES (1, 'Rajiv Mehta', 'Father', 1, 'Dropping winter clothes', 'checked_out'), (3, 'Usha Pillai', 'Mother', 2, 'Weekend visit', 'checked_out'), (6, 'Salim Ali', 'Uncle', 3, 'Collecting for a trip', 'checked_out'),
  (9, 'Preeti Agarwal', 'Mother', 4, 'Meeting the warden', 'checked_out'), (11, 'Ravi Naidu', 'Brother', 0, 'Bringing books', 'registered'), (4, 'Kamala Bose', 'Grandmother', 6, 'Birthday visit', 'checked_out')) v(n, name, rel, d, why, st) JOIN boarder p ON p.b = v.n;
INSERT INTO hostel_roll_calls (id, tenant_id, building_id, roll_call_date, session, marked_by_user_id, status, created_at)
SELECT pg_temp.mid('roll-' || k || d), :'t', pg_temp.mid('house-' || k), current_date - d, 'night', :'warden', 'submitted', pg_temp.ago(d, '21:30') FROM unnest(ARRAY['m', 'f']) k, generate_series(1, 7) d;
INSERT INTO hostel_roll_call_records (tenant_id, roll_call_id, student_id, status)
SELECT :'t', pg_temp.mid('roll-' || sex || d), id, CASE WHEN r < 0.9 THEN 'present' WHEN r < 0.95 THEN 'on_leave' ELSE 'absent' END FROM (SELECT *, random() AS r FROM boarder, generate_series(1, 7) d) x;
UPDATE hostel_roll_calls c SET present_count = p, absent_count = a FROM (SELECT roll_call_id, count(*) FILTER (WHERE status = 'present') AS p, count(*) FILTER (WHERE status = 'absent') AS a FROM hostel_roll_call_records WHERE tenant_id = :'t' GROUP BY 1) x WHERE x.roll_call_id = c.id;
INSERT INTO hostel_mess_menus (tenant_id, building_id, menu_date, meal, items, published)
SELECT :'t', pg_temp.mid('house-' || k), current_date + d, meal, string_to_array(items, ', '), true FROM unnest(ARRAY['m', 'f']) k, generate_series(0, 6) d,
  (VALUES ('breakfast', 'Poha, Banana, Milk'), ('lunch', 'Rice, Dal, Seasonal vegetable, Curd'), ('snacks', 'Sprouts chaat, Tea'), ('dinner', 'Roti, Paneer curry, Salad')) v(meal, items);
INSERT INTO hostel_tickets (tenant_id, student_id, building_id, category, title, description, priority, status, created_at)
SELECT :'t', p.id, pg_temp.mid('house-' || sex), cat, ti, de, pr, st, pg_temp.ago(v.n) FROM (VALUES (1, 'plumbing', 'Tap leaking', 'Bathroom tap on floor 1 drips all night.', 'high', 'open'), (2, 'electrical', 'Fan not working', 'Ceiling fan stopped yesterday.', 'medium', 'in_progress'),
  (3, 'internet', 'Slow Wi-Fi', 'Cannot open study videos in the evening.', 'low', 'triaged'), (5, 'housekeeping', 'Extra cleaning', 'Corridor needs cleaning after the rain.', 'low', 'resolved'), (6, 'maintenance', 'Window latch broken', 'The window does not lock.', 'high', 'open')) v(n, cat, ti, de, pr, st) JOIN boarder p ON p.b = v.n;
INSERT INTO hostel_incidents (tenant_id, building_id, title, description, severity, status, reported_by_user_id)
VALUES (:'t', pg_temp.mid('house-m'), 'Late return', 'One student came back 40 minutes after the gate closed.', 'low', 'resolved', :'warden'), (:'t', pg_temp.mid('house-f'), 'Power cut', 'No power for two hours on floor 2.', 'medium', 'closed', :'warden');

-- ---- transport -------------------------------------------------------
INSERT INTO transport_vehicles (id, tenant_id, registration_number, vehicle_type, fuel_type, capacity, status)
SELECT pg_temp.mid('bus-' || n), :'t', reg, ty, fu, cap, st FROM (VALUES (1, 'MOCK-01-1001', 'bus', 'diesel', 40, 'active'), (2, 'MOCK-01-1002', 'bus', 'cng', 36, 'active'), (3, 'MOCK-01-1003', 'van', 'electric', 14, 'active'), (4, 'MOCK-01-1004', 'bus', 'diesel', 40, 'maintenance')) v(n, reg, ty, fu, cap, st);
INSERT INTO transport_vehicle_documents (tenant_id, vehicle_id, document_type, document_number, issued_at, expires_at, status)
SELECT :'t', pg_temp.mid('bus-' || n), ty, 'MOCK-' || upper(left(ty, 3)) || n, current_date - 340, current_date + 25 * n, CASE WHEN n = 1 THEN 'expiring' ELSE 'valid' END FROM generate_series(1, 4) n, unnest(ARRAY['insurance', 'fitness', 'pollution']) ty;
INSERT INTO transport_drivers (tenant_id, user_id, licence_number, licence_expires_at, phone) SELECT :'t', id, 'MOCK-DL-' || k, current_date + 700, '9811100000' FROM staff WHERE role = 'driver';
INSERT INTO transport_routes (id, tenant_id, name, code, start_point, end_point, estimated_duration_minutes, status)
SELECT pg_temp.mid('route-' || n), :'t', name, 'R' || n, a, 'School', mins, st FROM (VALUES (1, 'North loop', 'Civil Lines', 45, 'active'), (2, 'South loop', 'Lake View', 50, 'active'), (3, 'East line', 'Railway Colony', 35, 'active'), (4, 'West line', 'Green Park', 40, 'active'), (5, 'Old town', 'Clock Tower', 55, 'inactive')) v(n, name, a, mins, st);
INSERT INTO transport_stops (id, tenant_id, route_id, name, sequence, pickup_time)
SELECT pg_temp.mid('stop-' || r || s), :'t', pg_temp.mid('route-' || r), pg_temp.pick(ARRAY['Market Road', 'City Park', 'Temple Street', 'Hospital Gate', 'Post Office', 'Water Tank', 'Bus Stand'], r * 3 + s), s, to_char(time '07:15' + s * interval '8 minutes', 'HH24:MI') FROM generate_series(1, 5) r, generate_series(1, 4) s;
INSERT INTO transport_assignments (tenant_id, student_id, route_id, stop_id, academic_year_id, vehicle_id, pickup_status, drop_status)
SELECT :'t', id, pg_temp.mid('route-' || (1 + n % 4)), pg_temp.mid('stop-' || (1 + n % 4) || (1 + n % 3)), :'y', pg_temp.mid('bus-' || (1 + n % 3)), CASE WHEN n % 9 = 0 THEN 'absent' ELSE 'picked_up' END, 'pending' FROM pupil WHERE NOT hostel;

-- ---- library ---------------------------------------------------------
CREATE TEMP TABLE book ON COMMIT DROP AS SELECT row_number() OVER () AS n, * FROM (VALUES
  ('Wings of Fire', 'A. P. J. Abdul Kalam', 'non_fiction', 4), ('Malgudi Days', 'R. K. Narayan', 'fiction', 3), ('The Jungle Book', 'Rudyard Kipling', 'fiction', 3), ('The Room on the Roof', 'Ruskin Bond', 'fiction', 2),
  ('Panchatantra', 'Vishnu Sharma', 'fiction', 5), ('Gitanjali', 'Rabindranath Tagore', 'fiction', 2), ('The Discovery of India', 'Jawaharlal Nehru', 'non_fiction', 2), ('A Brief History of Time', 'Stephen Hawking', 'non_fiction', 2),
  ('The Diary of a Young Girl', 'Anne Frank', 'non_fiction', 3), ('Treasure Island', 'R. L. Stevenson', 'fiction', 3), ('Around the World in Eighty Days', 'Jules Verne', 'fiction', 2), ('Little Women', 'Louisa May Alcott', 'fiction', 2),
  ('Oxford School Atlas', 'Oxford University Press', 'reference', 4), ('Concise Oxford Dictionary', 'Oxford University Press', 'reference', 4), ('Godaan', 'Munshi Premchand', 'fiction', 3), ('My Experiments with Truth', 'M. K. Gandhi', 'non_fiction', 3),
  ('Science Reader, Grade 9', 'School Science Department', 'textbook', 6), ('Maths Practice Book, Grade 10', 'School Maths Department', 'textbook', 6)) v(title, author, cat, copies);
INSERT INTO library_catalogue_items (id, tenant_id, title, author, language, category, total_copies, available_copies)
SELECT pg_temp.mid('book-' || n), :'t', title, author, CASE WHEN title = 'Godaan' THEN 'Hindi' ELSE 'English' END, cat, copies, copies FROM book;
INSERT INTO library_copies (id, tenant_id, catalogue_item_id, barcode, location) SELECT pg_temp.mid('copy-' || n || '-' || c), :'t', pg_temp.mid('book-' || n), 'LIB-' || lpad((n * 100 + c)::text, 5, '0'), 'Shelf ' || chr(65 + (n % 6)::int) FROM book, generate_series(1, copies) c;
INSERT INTO library_loans (id, tenant_id, copy_id, student_id, issued_at, due_at, returned_at, status, renewed_count)
SELECT pg_temp.mid('loan-' || n), :'t', pg_temp.mid('copy-' || (1 + n % 18) || '-' || (1 + n / 18)), pg_temp.mid('student-' || (1 + n * 7 % 36)), pg_temp.ago(out), pg_temp.ago(out) + interval '14 days',
  CASE WHEN st = 'returned' THEN pg_temp.ago(out - 10) END, st, CASE WHEN st = 'renewed' THEN 1 ELSE 0 END
FROM (SELECT n, st, CASE st WHEN 'returned' THEN 40 + n WHEN 'overdue' THEN 17 + n / 2 ELSE 1 + n % 12 END AS out FROM (SELECT n, CASE WHEN n % 9 = 1 THEN 'renewed' WHEN n % 3 = 0 THEN 'active' WHEN n % 5 = 0 THEN 'overdue' ELSE 'returned' END AS st FROM generate_series(0, 32) n) a) b;
UPDATE library_copies SET status = 'on_loan' WHERE id IN (SELECT copy_id FROM library_loans WHERE tenant_id = :'t' AND status <> 'returned');
UPDATE library_catalogue_items i SET available_copies = (SELECT count(*) FROM library_copies c WHERE c.catalogue_item_id = i.id AND c.status = 'available') WHERE tenant_id = :'t';
INSERT INTO library_fines (tenant_id, student_id, loan_id, amount, currency, reason, status) SELECT :'t', student_id, id, 5 * greatest(1, current_date - due_at::date), 'INR', 'overdue', 'unpaid' FROM library_loans WHERE tenant_id = :'t' AND status = 'overdue';
INSERT INTO library_reservations (tenant_id, catalogue_item_id, student_id, status, queue_position) SELECT :'t', pg_temp.mid('book-' || n), pg_temp.mid('student-' || (n + 20)), 'active', 1 FROM unnest(ARRAY[4, 6, 8]) n;

-- ---- facilities ------------------------------------------------------
INSERT INTO facilities (id, tenant_id, campus_id, name, facility_type, capacity, status)
SELECT pg_temp.mid('place-' || n), :'t', :'c', name, ty, cap, st FROM (VALUES (1, 'Main auditorium', 'auditorium', 400, 'available'), (2, 'Science lab', 'lab', 36, 'available'), (3, 'Computer lab', 'lab', 40, 'maintenance'), (4, 'Cricket ground', 'sports_ground', 200, 'available'),
  (5, 'Basketball court', 'sports_ground', 60, 'available'), (6, 'Reading hall', 'library_hall', 80, 'available'), (7, 'Music room', 'room', 25, 'available'), (8, 'Swimming pool', 'other', 30, 'closed')) v(n, name, ty, cap, st);
INSERT INTO facility_rooms (tenant_id, facility_id, name, capacity) SELECT :'t', pg_temp.mid('place-' || f), name, cap FROM (VALUES (1, 'Green room', 20), (2, 'Physics bench', 18), (2, 'Chemistry bench', 18), (6, 'Quiet corner', 20)) v(f, name, cap);
INSERT INTO facility_bookings (tenant_id, facility_id, booked_by_user_id, purpose, starts_at, ends_at, status)
SELECT :'t', pg_temp.mid('place-' || f), pg_temp.mid('user-' || who), why, current_date + d + time '10:00', current_date + d + time '12:00', st FROM (VALUES (1, 'eng', 'Annual day rehearsal', 2, 'approved'), (1, 'sst', 'Debate final', 5, 'requested'), (2, 'sci', 'Grade 10 practical', 1, 'approved'),
  (4, 'pe', 'Inter-house cricket', 3, 'approved'), (5, 'pe', 'Team trials', 1, 'requested'), (7, 'hin', 'Choir practice', -2, 'completed')) v(f, who, why, d, st);
INSERT INTO facility_maintenance_requests (tenant_id, facility_id, title, description, priority, status, reported_by_user_id)
SELECT :'t', pg_temp.mid('place-' || f), ti, de, pr, st, :'admin' FROM (VALUES (3, 'Air conditioner broken', 'The lab is too hot to use after lunch.', 'high', 'in_progress'), (8, 'Pool filter service', 'Yearly service is due before summer.', 'medium', 'open'), (1, 'Two stage lights out', 'Lights 4 and 7 do not switch on.', 'low', 'triaged')) v(f, ti, de, pr, st);
INSERT INTO facility_assets (tenant_id, facility_id, name, category, quantity, condition) SELECT :'t', pg_temp.mid('place-' || f), name, cat, q, co FROM (VALUES (2, 'Microscope', 'lab_equipment', 12, 'good'), (3, 'Desktop computer', 'equipment', 40, 'fair'), (4, 'Cricket kit', 'sports', 6, 'good'), (7, 'Keyboard', 'equipment', 5, 'good')) v(f, name, cat, q, co);

-- ---- messages and alerts ---------------------------------------------
CREATE TEMP TABLE chat ON COMMIT DROP AS SELECT * FROM (VALUES
  ('annual', 'announcement', 'Annual day: rehearsal plan', NULL, 1), ('winter', 'announcement', 'Winter break dates', NULL, 3), ('ptm', 'announcement', 'Parent-teacher meeting on Saturday', NULL, 6), ('bus', 'announcement', 'North loop bus: new timing', NULL, 9),
  ('g7', 'class', 'Grade 7-A notices', 'G7-A', 0), ('g10', 'class', 'Grade 10-A exam help', 'G10-A', 2), ('staffroom', 'group', 'Staff room', NULL, 0), ('sports', 'group', 'Sports day team', NULL, 4),
  ('hostel', 'hostel', 'Hostel wardens', NULL, 1), ('fees', 'direct', 'Fees desk', NULL, 0)) v(k, type, title, code, d);
INSERT INTO conversations (id, tenant_id, type, title, structure_id, audience_type, created_by_user_id, created_at)
SELECT pg_temp.mid('chat-' || k), :'t', type, title, c.id, CASE WHEN type = 'announcement' THEN 'all' END, :'admin', pg_temp.ago(d + 10) FROM chat LEFT JOIN class c USING (code);
INSERT INTO conversation_members (tenant_id, conversation_id, user_id, role)
SELECT :'t', pg_temp.mid('chat-' || k), u.id, CASE WHEN u.id = :'admin' THEN 'admin' ELSE 'member' END FROM chat JOIN user_tenant_memberships m ON m.tenant_id = :'t' JOIN users u ON u.id = m.user_id
WHERE u.id = :'admin' OR type = 'announcement' OR (k = 'g7' AND u.id IN (:'teacher', :'parent')) OR (k IN ('g10', 'staffroom', 'sports') AND m.roles->0->>'role' = 'teacher')
  OR (k = 'staffroom' AND u.id IN (:'teacher', :'staff1', :'staff2')) OR (k = 'hostel' AND u.id = :'warden') OR (k = 'fees' AND u.id = :'accountant');
INSERT INTO messages (id, tenant_id, conversation_id, sender_user_id, body, idempotency_key, created_at)
SELECT pg_temp.mid('msg-' || k || n), :'t', pg_temp.mid('chat-' || k), who::uuid, body, 'mock-' || k || n, least(now(), pg_temp.ago(d, '08:30') + n * interval '9 minutes') - (4 - n) * interval '1 second' FROM (VALUES
  ('annual', 1, :'admin', 'Rehearsals start this week in the main auditorium. Grade 6 goes first at 10:00.'), ('winter', 1, :'admin', 'School is closed for the winter break. The hostel stays open for students who asked to stay.'),
  ('ptm', 1, :'admin', 'Please come between 9:00 and 13:00. Report cards for Term 1 will be shared.'), ('bus', 1, :'admin', 'The North loop bus now leaves Civil Lines ten minutes earlier, at 7:15.'),
  ('g7', 1, :'teacher', 'Maths practice sheet 6 is due tomorrow.'), ('g7', 2, :'parent', 'Aarav was unwell. Can he hand it in on Friday?'), ('g7', 3, :'teacher', 'Of course. I hope he feels better soon.'),
  ('g10', 1, pg_temp.mid('user-math')::text, 'Extra maths class on Thursday at 14:45.'), ('g10', 2, pg_temp.mid('user-sci')::text, 'Science practical lists are on the lab door.'),
  ('staffroom', 1, pg_temp.mid('user-eng')::text, 'Can someone cover my second lesson on Monday?'), ('staffroom', 2, :'staff2', 'I am free then. I will take it.'), ('staffroom', 3, pg_temp.mid('user-eng')::text, 'Thank you! The worksheet is on my desk.'),
  ('sports', 1, pg_temp.mid('user-pe')::text, 'We need four more volunteers for the relay track.'), ('sports', 2, :'admin', 'I have asked Grade 10. They will send names today.'),
  ('hostel', 1, :'warden', 'One tap on floor 1 is leaking. The plumber comes at 16:00.'), ('hostel', 2, :'admin', 'Thanks. Tell me if it needs a part.'),
  ('fees', 1, :'accountant', 'Three refund requests need your approval.'), ('fees', 2, :'admin', 'I will check them today.'), ('fees', 3, :'accountant', 'Thank you. I also sent reminders for the overdue invoices.')) v(k, n, who, body) JOIN chat USING (k);
UPDATE conversations c SET last_message_at = m.created_at, last_message_preview = left(m.body, 120) FROM (SELECT DISTINCT ON (conversation_id) * FROM messages WHERE tenant_id = :'t' ORDER BY conversation_id, created_at DESC) m WHERE m.conversation_id = c.id AND c.id IN (SELECT pg_temp.mid('chat-' || k) FROM chat);
INSERT INTO message_reads (tenant_id, conversation_id, user_id, last_read_message_id, last_read_at)
SELECT DISTINCT ON (m.conversation_id) :'t', m.conversation_id, :'admin'::uuid, m.id, m.created_at FROM messages m JOIN chat ON m.conversation_id = pg_temp.mid('chat-' || k) WHERE k IN ('annual', 'winter', 'ptm', 'bus', 'sports', 'hostel') ORDER BY m.conversation_id, m.created_at DESC;
INSERT INTO notification_templates (tenant_id, key, name, category, channels, default_title_template, default_body_template)
SELECT :'t', k, name, cat, string_to_array(ch, ','), ti, bo FROM (VALUES ('mock.fee_due', 'Fee due reminder', 'finance', 'in_app,push,email', 'Fees due on {{due_date}}', '{{amount}} is due for {{student}}.'), ('mock.absent', 'Absent today', 'attendance', 'in_app,push,sms', '{{student}} was absent today', 'Please tell us the reason.'),
  ('mock.result', 'Result published', 'assessment', 'in_app,push', '{{assessment}} result is out', 'Open Results to see the marks.'), ('mock.message', 'New message', 'message', 'in_app,push', 'Message from {{sender}}', '{{preview}}'), ('mock.admission', 'Application update', 'admissions', 'in_app,email', 'Application {{status}}', 'Your application is now {{status}}.')) v(k, name, cat, ch, ti, bo);
INSERT INTO notifications (tenant_id, user_id, category, title, body, delivery_status, dedup_key, read_at, created_at)
SELECT :'t', who::uuid, cat, ti, bo, 'delivered', 'mock-' || n, CASE WHEN hrs > 20 THEN now() - (hrs - 2) * interval '1 hour' END, now() - hrs * interval '1 hour' FROM (VALUES
  (1, :'admin', 'finance', '3 refunds need your approval', 'The fees desk sent them today.', 1), (2, :'admin', 'admissions', '4 new applications', 'They are waiting for a first review.', 3), (3, :'admin', 'system', 'Bus insurance ends soon', 'MOCK-01-1001 needs a renewal this month.', 7), (4, :'admin', 'message', 'New message in Fees desk', 'I also sent reminders for the overdue invoices.', 9),
  (5, :'admin', 'attendance', 'All classes marked', 'Attendance is complete for every class.', 26), (6, :'admin', 'assessment', 'Unit test 2 results published', 'Mathematics and English are out.', 50), (7, :'admin', 'finance', 'Payment received', 'Term 3 tuition, paid early.', 74), (8, :'admin', 'announcement', 'Annual day plan sent', 'Everyone in school can see it.', 98),
  (9, :'teacher', 'attendance', 'Correction request sent', 'The office will check it.', 5), (10, :'teacher', 'message', 'Reply from a parent', 'Can he hand it in on Friday?', 8), (11, :'teacher', 'assessment', 'Marks still open', 'Hindi unit test 2 needs marks.', 30),
  (12, :'parent', 'finance', 'Fees due next month', 'Term 3 tuition is due soon.', 6), (13, :'parent', 'assessment', 'New results', 'Mathematics unit test 2 is published.', 28), (14, :'accountant', 'finance', 'New overdue invoices', 'Send a reminder to the families.', 4), (15, :'warden', 'system', 'Out-pass overdue', 'One student has not come back yet.', 2)) v(n, who, cat, ti, bo, hrs);

-- ---- reports, exports, audit and logs --------------------------------
INSERT INTO analytics_report_definitions (id, tenant_id, name, scope, created_by) SELECT pg_temp.mid('report-' || n), :'t', name, sc, :'admin' FROM (VALUES (1, 'Fees collected this term', 'finance'), (2, 'Overdue invoices by class', 'finance'), (3, 'Monthly attendance', 'attendance'), (4, 'Unit test results', 'academic'), (5, 'Hostel occupancy', 'hostel'), (6, 'Student list', 'enrollment')) v(n, name, sc);
INSERT INTO analytics_report_runs (tenant_id, report_id, status, row_count, started_at, finished_at) SELECT :'t', pg_temp.mid('report-' || n), 'succeeded', 20 + n * 9, pg_temp.ago(n), pg_temp.ago(n) + interval '4 seconds' FROM generate_series(1, 6) n;
INSERT INTO analytics_scheduled_reports (tenant_id, report_id, name, cadence, next_run_at) VALUES (:'t', pg_temp.mid('report-2'), 'Overdue invoices, every Monday', 'weekly', now() + interval '5 days'), (:'t', pg_temp.mid('report-3'), 'Attendance, every month', 'monthly', now() + interval '12 days');
INSERT INTO analytics_export_jobs (tenant_id, report_id, scope, status, file_size_bytes, created_at, updated_at)
SELECT :'t', pg_temp.mid('report-' || (1 + n % 6)), pg_temp.pick(ARRAY['finance', 'finance', 'attendance', 'academic', 'hostel', 'enrollment'], n), st, CASE WHEN st = 'succeeded' THEN 4096 * (n + 2) END, pg_temp.ago(n * 2), pg_temp.ago(n * 2) FROM (VALUES (0, 'queued'), (1, 'running'), (2, 'succeeded'), (3, 'succeeded'), (4, 'succeeded'), (5, 'failed'), (6, 'succeeded'), (7, 'succeeded')) v(n, st);
INSERT INTO audit_events (tenant_id, domain, action, actor_id, actor_type, resource_type, resource_id, occurred_at)
SELECT :'t', dom, act, who::uuid, 'user', res, pg_temp.mid('audit-' || n), now() - (n * 5 + 1) * interval '1 hour' FROM generate_series(0, 35) n JOIN (VALUES (0, 'finance', 'finance.payment.recorded', :'accountant', 'payment'), (1, 'attendance', 'attendance.marked', :'teacher', 'attendance_session'), (2, 'students', 'students.student.updated', :'admin', 'student'),
  (3, 'hostel', 'hostel.outpass.approved', :'warden', 'out_pass'), (4, 'assessment', 'assessment.results.published', :'admin', 'assessment'), (5, 'timetable', 'timetable.slot.changed', :'admin', 'timetable_slot'), (6, 'admissions', 'admissions.application.reviewed', :'admin', 'application'), (7, 'finance', 'finance.waiver.approved', :'admin', 'waiver')) v(m, dom, act, who, res) ON v.m = n % 8;
INSERT INTO app_log_entries (tenant_id, module, operation, severity, message, correlation_id, duration_ms, error_code, occurred_at)
SELECT :'t', mod, op, sev, msg, 'mock-' || left(md5(n::text), 12), 12 + (n * 37 % 400), err, now() - (n * 3) * interval '1 hour' FROM generate_series(0, 35) n JOIN (VALUES (0, 'finance', 'record_payment', 'info', 'Payment recorded', NULL), (1, 'attendance', 'close_session', 'info', 'Attendance session closed', NULL), (2, 'notifications', 'send_push', 'warn', 'Push delivery retried once', 'notifications.retry'),
  (3, 'identity', 'refresh_session', 'info', 'Session refreshed', NULL), (4, 'analytics', 'export_csv', 'error', 'Export failed: no space for the file', 'analytics.export_failed'), (5, 'transport', 'check_documents', 'warn', 'Bus insurance ends within 30 days', NULL), (6, 'timetable', 'generate', 'info', 'Timetable plan created', NULL)) v(m, mod, op, sev, msg, err) ON v.m = n % 7;

-- ---- self-check: money must add up -----------------------------------
DO $$ BEGIN
  IF EXISTS (SELECT 1 FROM finance_invoices i WHERE i.idempotency_key LIKE 'mock-%' AND i.status <> 'draft' AND i.outstanding_amount_minor <>
      (SELECT sum(debit_amount_minor - credit_amount_minor) FROM finance_ledger_entries l WHERE l.invoice_id = i.id)) THEN RAISE EXCEPTION 'mock: ledger and invoices disagree'; END IF;
  IF EXISTS (SELECT 1 FROM timetable_slots a JOIN timetable_slots b ON a.id < b.id AND a.tenant_id = b.tenant_id AND a.staff_user_id = b.staff_user_id AND a.day_of_week = b.day_of_week AND a.starts_at < b.ends_at AND b.starts_at < a.ends_at
      WHERE a.staff_user_id IN (SELECT id FROM staff)) THEN RAISE EXCEPTION 'mock: a teacher is double booked'; END IF;
END $$;
COMMIT;
\echo 'Mock data loaded.'
