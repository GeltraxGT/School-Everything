// Re-creates the drill-down test data in a scratch_web database
// (idempotent: exits 0 when the seeded student already exists).
// Run with the Go backend up on :8080, after the U6 smoke users
// exist and their passwords are the test-only value (see README.md).
// Creates, as admin@smoke.test: academic year 2026-27, Grade 8,
// student Asha Smoke (SMK-0001), guardian Smoke Parent linked to
// parent@smoke.test, and two invoices: INV-000001 (issued, due
// 2027-01-15) and INV-000002 (overdue by due date 2026-06-15).
// Then seeds attendance sessions for Grade 8 (see seedSessions):
// that step runs on every invocation, not behind the student
// early exit, because the heatmap proof needs sessions even on a
// database where the student was seeded by an earlier run.
// Nothing here touches the app code or any production data.

// The one seeded student (helpers.ts SEEDED_STUDENT_ID).
const SEEDED_STUDENT_ID = '023008a1-be3c-fa25-bb84-6b49d4a101f3';

const BASE = process.env.SMOKE_API_BASE ?? 'http://127.0.0.1:8080';
const PASSWORD = process.env.SMOKE_PASSWORD ?? 'smoke-test-only';

async function req(path, { method = 'GET', token, csrf, body, idem } = {}) {
  const headers = { 'Content-Type': 'application/json', 'X-Correlation-ID': 'seed-smoke-data' };
  if (token) headers.Cookie = token;
  if (csrf) headers['X-CSRF-Token'] = csrf;
  if (idem) headers['Idempotency-Key'] = idem;
  const res = await fetch(`${BASE}${path}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  const text = await res.text();
  let json = null;
  try { json = JSON.parse(text); } catch { /* plain-text 404s */ }
  if (!res.ok) throw new Error(`${method} ${path} -> ${res.status} ${text.slice(0, 200)}`);
  return { json, setCookie: res.headers.get('set-cookie') };
}

const login = await req('/api/v1/identity/auth/login', {
  method: 'POST',
  body: { identifier: 'admin@smoke.test', password: PASSWORD, device_label: 'seed-smoke-data' },
});
const cookie = (login.setCookie ?? '').split(';')[0];
const csrf = login.json.csrf_token;
const call = (path, opts = {}) => req(path, { token: cookie, csrf, ...opts });

const students = await call('/api/v1/students?page_size=20');
if (students.json.data.some((s) => s.admission_number === 'SMK-0001')) {
  console.log('seed-smoke-data: SMK-0001 already exists, keeping student and invoices.');
} else {
const year = await call('/api/v1/institution/academic-years', {
  method: 'POST',
  body: { name: '2026-27', starts_on: '2026-04-01', ends_on: '2027-03-31' },
});
const structure = await call('/api/v1/academics/structures', {
  method: 'POST',
  body: { kind: 'grade', name: 'Grade 8', code: 'G8', academic_year_id: year.json.id },
});
const student = await call('/api/v1/students', {
  method: 'POST',
  body: {
    first_name: 'Asha',
    last_name: 'Smoke',
    date_of_birth: '2013-05-01',
    admission_number: 'SMK-0001',
    structure_id: structure.json.id,
    academic_year_id: year.json.id,
  },
});
// There is no list-users endpoint, so the parent's id comes from
// logging in as parent@smoke.test: the login response carries user.id.
const parentLogin = await req('/api/v1/identity/auth/login', {
  method: 'POST',
  body: { identifier: 'parent@smoke.test', password: PASSWORD, device_label: 'seed-smoke-data' },
});
const parentUserId = parentLogin.json.user.id;
const guardian = await call('/api/v1/guardians', {
  method: 'POST',
  body: {
    first_name: 'Smoke',
    last_name: 'Parent',
    email: 'parent@smoke.test',
    phone: '9876500001',
    // parent@smoke.test's user id, looked up at run time (see
    // parentUserId below), so a re-seeded database cannot leave a
    // stale id here.
    user_id: parentUserId,
  },
});
await call(`/api/v1/guardians/${guardian.json.id}/relationships`, {
  method: 'POST',
  body: { student_id: student.json.id, relationship_type: 'mother' },
});
for (const [key, due] of [['seed-inv-1', '2027-01-15'], ['seed-inv-2', '2026-06-15']]) {
  await call('/api/v1/finance/invoices', {
    method: 'POST',
    idem: key,
    body: {
      student_id: student.json.id,
      due_date: due,
      lines: [{ source_type: 'other', description: `Tuition ${due.slice(0, 7)}`, amount: 8500, currency: 'INR' }],
    },
  });
}
console.log(`seed-smoke-data: student ${student.json.id} with 2 invoices.`);
}

await seedSessions();
await seedReportCards();

// Attendance sessions for the teacher-dashboard heatmap. Two
// sessions are seeded for Grade 8 on days before today, so the
// "Attendance unmarked" KPI (which counts only today's sessions)
// stays 0: yesterday, marked open with the seeded student
// present and then closed through the HTTP close endpoint, so
// the heatmap renders one "Marked" cell; and the day before,
// left scheduled, so it renders "Not marked". Existing sessions
// are matched on structure + date + starts_at and never
// recreated, and an already-closed session is never re-closed,
// so re-running the script is a no-op.
async function seedSessions() {
  const structures = await call('/api/v1/academics/structures?page_size=20');
  const g8 = structures.json.data.find((s) => s.code === 'G8')
    ?? structures.json.data.find((s) => s.name === 'Grade 8');
  if (!g8) throw new Error('seed-smoke-data: Grade 8 structure not found');
  const daysAgo = (n) => {
    const d = new Date();
    d.setDate(d.getDate() - n);
    return d.toISOString().slice(0, 10);
  };
  const wanted = [
    { date: daysAgo(1), starts_at: '09:00', mark: true, close: true },
    { date: daysAgo(2), starts_at: '09:00', mark: false, close: false },
  ];
  const existing = await call('/api/v1/attendance/sessions?page_size=100');
  const have = new Map(existing.json.data.map((s) => [`${s.structure_id}|${s.date}|${s.starts_at}`, s]));
  // Marking needs attendance.mark, which the teacher preset
  // holds; the admin login is used for creation only.
  const teacherLogin = await req('/api/v1/identity/auth/login', {
    method: 'POST',
    body: { identifier: 'teacher@smoke.test', password: PASSWORD, device_label: 'seed-smoke-data' },
  });
  const teacherCookie = (teacherLogin.setCookie ?? '').split(';')[0];
  const teacherCall = (path, opts = {}) => req(path, { token: teacherCookie, csrf: teacherLogin.json.csrf_token, ...opts });
  for (const w of wanted) {
    const key = `${g8.id}|${w.date}|${w.starts_at}`;
    let sess = have.get(key);
    if (!sess) {
      const created = await call('/api/v1/attendance/sessions', {
        method: 'POST',
        body: { structure_id: g8.id, date: w.date, starts_at: w.starts_at },
      });
      sess = created.json;
      console.log(`seed-smoke-data: session ${sess.id} ${w.date} ${w.starts_at} scheduled.`);
    } else {
      console.log(`seed-smoke-data: session ${sess.id} ${w.date} ${w.starts_at} already exists (${sess.status}).`);
    }
    if (w.mark && sess.status === 'scheduled') {
      await teacherCall(`/api/v1/attendance/sessions/${sess.id}/mark`, {
        method: 'POST',
        body: { records: [{ student_id: SEEDED_STUDENT_ID, status: 'present' }] },
      });
      sess = { ...sess, status: 'open' };
      console.log(`seed-smoke-data: session ${sess.id} marked open.`);
    }
    // Closing finalises the session, so the heatmap renders a
    // "Marked" cell for it. The close endpoint accepts scheduled
    // and open sessions and 409s on an already-closed one, so a
    // session that is already closed is skipped, never re-closed.
    // The admin login is used: admin@smoke.test holds the
    // explicit permission grant, which includes attendance.mark.
    if (w.close && sess.status !== 'closed') {
      await call(`/api/v1/attendance/sessions/${sess.id}/close`, { method: 'POST' });
      console.log(`seed-smoke-data: session ${sess.id} closed.`);
    } else if (w.close) {
      console.log(`seed-smoke-data: session ${sess.id} already closed, nothing to do.`);
    }
  }
}

// Report cards for the Results page (tests/results.spec.ts).
// Runs on every invocation, not behind the student early exit,
// so a database seeded by an earlier run still gets the report
// cards. Everything goes through the API, in the assessment
// domain's own flow: term (draft, then PATCHed active) ->
// subject -> assessment -> marks -> moderate -> approve ->
// publish, after which GET /report-cards returns the card.
// Matching is by name/code/title, and a published assessment is
// never re-entered (re-entering marks on a published assessment
// 409s), so re-running the script is a no-op. Three published
// assessments: Asha 85 in Term 1 (the active term), Ravi 60 in
// Term 1, Asha 70 in Term 2, so switching either picker changes
// the card the page shows. Term 3 has no published marks, so
// selecting it shows the page's empty state
// (tests/screen-states.spec.ts results entry). Ravi Smoke
// (SMK-0002) is a second Grade 8 student with no guardian link,
// so the parent still sees only Asha while staff see both.
async function seedReportCards() {
  const years = await call('/api/v1/institution/academic-years?page_size=20');
  const year = years.json.data.find((y) => y.name === '2026-27');
  if (!year) throw new Error('seed-smoke-data: academic year 2026-27 not found');
  const structures = await call('/api/v1/academics/structures?page_size=20');
  const g8 = structures.json.data.find((s) => s.code === 'G8')
    ?? structures.json.data.find((s) => s.name === 'Grade 8');
  if (!g8) throw new Error('seed-smoke-data: Grade 8 structure not found');
  const students = await call('/api/v1/students?page_size=50');
  const asha = students.json.data.find((s) => s.admission_number === 'SMK-0001');
  if (!asha) throw new Error('seed-smoke-data: SMK-0001 not found');
  let ravi = students.json.data.find((s) => s.admission_number === 'SMK-0002');
  if (!ravi) {
    const created = await call('/api/v1/students', {
      method: 'POST',
      body: {
        first_name: 'Ravi',
        last_name: 'Smoke',
        date_of_birth: '2013-09-01',
        admission_number: 'SMK-0002',
        structure_id: g8.id,
        academic_year_id: year.id,
      },
    });
    ravi = created.json;
    console.log(`seed-smoke-data: student ${ravi.id} (SMK-0002) created.`);
  } else {
    console.log('seed-smoke-data: SMK-0002 already exists.');
  }
  const terms = await call(`/api/v1/institution/academic-years/${year.id}/terms?page_size=50`);
  const ensureTerm = async (name, startsOn, endsOn, activate) => {
    let term = terms.json.data.find((t) => t.name === name);
    if (!term) {
      const created = await call(`/api/v1/institution/academic-years/${year.id}/terms`, {
        method: 'POST',
        body: { name, starts_on: startsOn, ends_on: endsOn },
      });
      term = created.json;
      console.log(`seed-smoke-data: term ${name} (${term.id}) created.`);
    } else {
      console.log(`seed-smoke-data: term ${name} already exists (${term.status}).`);
    }
    if (activate && term.status !== 'active') {
      const updated = await call(`/api/v1/institution/terms/${term.id}`, {
        method: 'PATCH',
        body: { status: 'active' },
      });
      term = updated.json;
      console.log(`seed-smoke-data: term ${name} activated.`);
    }
    return term;
  };
  const term1 = await ensureTerm('Term 1', '2026-04-01', '2026-09-30', true);
  const term2 = await ensureTerm('Term 2', '2026-10-01', '2027-03-31', false);
  // No published marks: selecting this term shows the empty
  // state. Dates must fall inside the 2026-27 year; the API
  // does not forbid overlap, and Term 1 + Term 2 already tile
  // the year, so this term overlaps Term 2 by design.
  await ensureTerm('Term 3', '2027-01-01', '2027-03-31', false);
  const subjects = await call('/api/v1/academics/subjects?page_size=50');
  let subject = subjects.json.data.find((s) => s.code === 'SMK-MATH');
  if (!subject) {
    const created = await call('/api/v1/academics/subjects', {
      method: 'POST',
      body: { name: 'Mathematics', code: 'SMK-MATH' },
    });
    subject = created.json;
    console.log(`seed-smoke-data: subject SMK-MATH (${subject.id}) created.`);
  } else {
    console.log('seed-smoke-data: subject SMK-MATH already exists.');
  }
  const assessments = await call('/api/v1/assessment/assessments?page_size=100');
  const ensurePublished = async (title, termId, heldOn, marks) => {
    let a = assessments.json.data.find((x) => x.title === title);
    if (a && a.status === 'published') {
      console.log(`seed-smoke-data: assessment ${title} already published, nothing to do.`);
      return a;
    }
    if (!a) {
      const created = await call('/api/v1/assessment/assessments', {
        method: 'POST',
        body: {
          title, kind: 'test', subject_id: subject.id, structure_id: g8.id,
          term_id: termId, max_marks: 100, held_on: heldOn,
        },
      });
      a = created.json;
      console.log(`seed-smoke-data: assessment ${title} (${a.id}) created.`);
    }
    if (a.status === 'draft' || a.status === 'marks_open') {
      await call(`/api/v1/assessment/assessments/${a.id}/marks`, {
        method: 'POST',
        body: { marks },
      });
      console.log(`seed-smoke-data: marks entered for ${title}.`);
      a = { ...a, status: 'marks_open' };
    }
    // Run only the steps the current status still needs, so a
    // half-finished earlier run resumes instead of 409ing.
    const remaining = a.status === 'marks_open'
      ? ['moderate', 'approve', 'publish']
      : a.status === 'moderated'
        ? ['approve', 'publish']
        : a.status === 'approved'
          ? ['publish']
          : [];
    for (const step of remaining) {
      const res = await call(`/api/v1/assessment/assessments/${a.id}/${step}`, { method: 'POST' });
      a = res.json;
      console.log(`seed-smoke-data: assessment ${title} ${step === 'publish' ? 'published' : `${step}d`} (${a.status}).`);
    }
    return a;
  };
  await ensurePublished('Smoke Maths Test 1', term1.id, '2026-08-15', [{ student_id: asha.id, marks: 85 }]);
  await ensurePublished('Smoke Maths Test 2', term1.id, '2026-08-22', [{ student_id: ravi.id, marks: 60 }]);
  await ensurePublished('Smoke Maths Test 3', term2.id, '2026-11-15', [{ student_id: asha.id, marks: 70 }]);
}
