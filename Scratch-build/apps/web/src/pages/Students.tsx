import { Link, useParams, useSearchParams } from 'react-router-dom';
import { ListPage, DetailQuery } from '../components/ListPage';
import { PageHeader, useApiQuery, panelStyle, Skeleton, ErrorState } from '../components/ui';
import { formatDate, formatMoney, formatPercent } from '../lib/format';
import { studentName, type AttendanceSummary, type Guardian, type Invoice, type ListResponse, type Student } from '../lib/types';

export function StudentsPage() {
  return (
    <ListPage<Student>
      title="Students"
      breadcrumb="People › Students"
      endpoint="/api/v1/students"
      queryKey={['students']}
      detailBase="/students"
      emptyTitle="No students yet"
      emptyBody="Students appear here once admissions enrols them. Start from Admissions if you expected records."
      testId="students-table"
      columns={[
        { header: 'Student', render: (s) => studentName(s) },
        { header: 'Admission no.', render: (s) => s.admission_number },
        { header: 'Roll no.', render: (s) => s.roll_number || '—' },
        { header: 'Status', render: (s) => s.enrollment_status },
      ]}
    />
  );
}

export function StudentDetailPage() {
  const { id } = useParams();
  const [params] = useSearchParams();
  const student = useApiQuery<Student>(['student', id], `/api/v1/students/${id}`);
  const guardians = useApiQuery<ListResponse<Guardian>>(['student', id, 'guardians'], `/api/v1/students/${id}/guardians`);
  const attendance = useApiQuery<AttendanceSummary>(['student', id, 'attendance'], '/api/v1/attendance/summary', { student_id: id });
  const invoices = useApiQuery<ListResponse<Invoice>>(['student', id, 'invoices'], '/api/v1/finance/invoices', { student_id: id, page_size: '5' });
  return (
    <div>
      <PageHeader title="Student profile" breadcrumb="People › Students › Profile" />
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
    </div>
  );
}
