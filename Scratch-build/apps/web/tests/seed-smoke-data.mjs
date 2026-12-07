// Re-creates the drill-down test data in a scratch_web database
// (idempotent: exits 0 when the seeded student already exists).
// Run with the Go backend up on :8080, after the U6 smoke users
// exist and their passwords are the test-only value (see README.md).
// Creates, as admin@smoke.test: academic year 2026-27, Grade 8,
// student Asha Smoke (SMK-0001), guardian Smoke Parent linked to
// parent@smoke.test, and two invoices: INV-000001 (issued, due
// 2027-01-15) and INV-000002 (overdue by due date 2026-06-15).
// Nothing here touches the app code or any production data.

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
  console.log('seed-smoke-data: SMK-0001 already exists, nothing to do.');
  process.exit(0);
}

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
const guardian = await call('/api/v1/guardians', {
  method: 'POST',
  body: {
    first_name: 'Smoke',
    last_name: 'Parent',
    email: 'parent@smoke.test',
    phone: '9876500001',
    // U6-seeded parent@smoke.test id in scratch_web. There is no
    // list-users endpoint, so if the database is re-seeded and the
    // parent gets a new id, update this value to match.
    user_id: '15d49bc6-b499-4f64-ac5c-a2fb320e9675',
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
