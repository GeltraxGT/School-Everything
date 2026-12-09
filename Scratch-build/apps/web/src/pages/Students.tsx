import { Link, useParams, useSearchParams } from 'react-router-dom';
import { ListPage, DetailQuery } from '../components/ListPage';
import { PageHeader, useApiQuery, panelStyle, Skeleton, ErrorState } from '../components/ui';
import { StudentHealthBars } from '../components/ListChrome';
import { formatDate, formatMoney, formatPercent } from '../lib/format';
import { studentName, type AttendanceSummary, type Guardian, type Invoice, type ListResponse, type Student } from '../lib/types';

export function StudentsPage() {
  const structures = useApiQuery<ListResponse<{ id: string; name: string }>>(
    ['structures', 'names'],
    '/api/v1/academics/structures',
    { page: '1', page_size: '50' },
  );
  const structureName = (id: string) => structures.data?.data.find((s) => s.id === id)?.name;
  return (
    <ListPage<Student>
      title="Students"
      breadcrumb="People › Students"
      endpoint="/api/v1/students"
      queryKey={['students']}
      detailBase="/students"
      statusParam="enrollment_status"
      statusOptions={['enrolled', 'transferred', 'promoted', 'withdrawn', 'alumni']}
      emptyTitle="No students yet"
      emptyBody="Students appear here once admissions enrols them. Start from Admissions if you expected records."
      testId="students-table"
      gridCard={(s) => ({
        title: studentName(s),
        subtitle: `${structureName(s.structure_id) ?? '—'} · ${s.admission_number}`,
        avatarName: studentName(s),
        status: <StudentHealthBars studentId={s.id} />,
      })}
      renderDetail={(s) => <StudentDetailContent studentId={s.id} />}
      detailTitle={(s) => studentName(s)}
      columns={[
        { header: 'Student', render: (s) => studentName(s) },
        { header: 'Admission no.', render: (s) => s.admission_number },
        { header: 'Roll no.', render: (s) => s.roll_number || '—' },
        { header: 'Status', render: (s) => s.enrollment_status },
      ]}
    />
  );
}

// The student profile body, shared by the full page and the 480px
// detail drawer on the Students list: the same queries, the same
// sections, the same states.
export function StudentDetailContent({ studentId }: { studentId: string }) {
  const [params] = useSearchParams();
  const student = useApiQuery<Student>(['student', studentId], `/api/v1/students/${studentId}`);
  const guardians = useApiQuery<ListResponse<Guardian>>(['student', studentId, 'guardians'], `/api/v1/students/${studentId}/guardians`);
  const attendance = useApiQuery<AttendanceSummary>(['student', studentId, 'attendance'], '/api/v1/attendance/summary', { student_id: studentId });
  const invoices = useApiQuery<ListResponse<Invoice>>(['student', studentId, 'invoices'], '/api/v1/finance/invoices', { student_id: studentId, page_size: '5' });
  return (
    <DetailQuery query={student} emptyTitle="Student not found" emptyBody="The student may have been withdrawn, or the link is stale.">
      {(s) => (
        <div>
          <section data-testid="student-profile" style={panelStyle}>
            <h2 style={{ fontSize: 'var(--text-title-size)', marginTop: 0 }}>{studentName(s)}</h2>
            <p>Admission {s.admission_number} · Roll {s.roll_number || '—'} · {s.enrollment_status}</p>
            <p style={{ color: 'var(--color-textSecondary)' }}>Date of birth {formatDate(s.date_of_birth)}</p>
            <nav style={{ display: 'flex', gap: 'var(--spacing-lg)', flexWrap: 'wrap', marginTop: 'var(--spacing-md)' }} aria-label="Student sections">
              <Link to={`/academics/attendance?student_id=${s.id}`}>Attendance ›</Link>
              <Link to="/academics/results">Results ›</Link>
              <Link to="/messages">Messages ›</Link>
              <Link to={`/finance/invoices?student_id=${s.id}`}>Invoices ›</Link>
            </nav>
          </section>
          <section data-testid="student-attendance" style={{ ...panelStyle, marginTop: 'var(--spacing-lg)' }}>
            <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Attendance</h2>
            {attendance.isPending ? <Skeleton lines={2} /> : attendance.isError ? (
              <ErrorState error={attendance.error} onRetry={() => attendance.refetch()} />
            ) : attendance.data ? (
              <p className="tnum">
                {formatPercent((attendance.data.attendance_percentage ?? 0) / 100)} · {attendance.data.present} present,{' '}
                {attendance.data.absent} absent, {attendance.data.late} late of {attendance.data.total_sessions} sessions
              </p>
            ) : <p>No attendance recorded yet.</p>}
          </section>
          <section data-testid="student-guardians" style={{ ...panelStyle, marginTop: 'var(--spacing-lg)' }}>
            <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Guardians</h2>
            {guardians.isPending ? <Skeleton lines={2} /> : guardians.isError ? (
              <ErrorState error={guardians.error} onRetry={() => guardians.refetch()} />
            ) : (guardians.data?.data.length ?? 0) === 0 ? (
              <p style={{ color: 'var(--color-textSecondary)' }}>No guardians linked.</p>
            ) : (
              <ul>
                {guardians.data!.data.map((g) => (
                  <li key={g.id}>{g.first_name} {g.last_name} — {g.email} · {g.phone}</li>
                ))}
              </ul>
            )}
          </section>
          <section data-testid="student-invoices" style={{ ...panelStyle, marginTop: 'var(--spacing-lg)' }}>
            <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Invoices</h2>
            {invoices.isPending ? <Skeleton lines={2} /> : invoices.isError ? (
              <ErrorState error={invoices.error} onRetry={() => invoices.refetch()} />
            ) : (invoices.data?.data.length ?? 0) === 0 ? (
              <p style={{ color: 'var(--color-textSecondary)' }}>No invoices for this student.</p>
            ) : (
              <ul>
                {invoices.data!.data.map((inv) => (
                  <li key={inv.id}>
                    <Link to={`/finance/invoices/${inv.id}`}>{inv.invoice_number}</Link> —{' '}
                    <span className="tnum">{formatMoney(inv.outstanding_amount, inv.currency)}</span> outstanding ({inv.status})
                  </li>
                ))}
              </ul>
            )}
            <p style={{ color: 'var(--color-textMuted)', fontSize: 'var(--text-caption-size)' }}>
              {params.get('child') ? `Scoped to child ${params.get('child')}.` : ''}
            </p>
          </section>
        </div>
      )}
    </DetailQuery>
  );
}

export function StudentDetailPage() {
  const { id } = useParams();
  return (
    <div>
      <PageHeader title="Student profile" breadcrumb="People › Students › Profile" />
      <StudentDetailContent studentId={id ?? ''} />
    </div>
  );
}
