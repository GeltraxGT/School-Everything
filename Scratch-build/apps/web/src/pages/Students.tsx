import { Link, useParams } from 'react-router-dom';
import { ListPage, DetailQuery } from '../components/ListPage';
import { PageHeader, useApiQuery, Skeleton, ErrorState } from '../components/ui';
import { controlStyle, StudentHealthBars } from '../components/ListChrome';
import { DataCard, Facts, Person, Quiet, RowList, StatusPill, TickBar, attendanceParts } from '../components/Data';
import { useClassNames } from '../components/lookups';
import { useAuth } from '../lib/auth';
import { onlyHasRoles } from '../lib/permissions';
import { dueLabel, formatDate, formatMoney, formatPercent } from '../lib/format';
import { studentName, type AttendanceSummary, type Guardian, type Invoice, type ListResponse, type Student } from '../lib/types';

export function StudentsPage() {
  // A warden works with hostellers; day scholars are noise here.
  const hostellers = onlyHasRoles(useAuth().me, ['hostel_warden']);
  const className = useClassNames();
  return (
    <ListPage<Student>
      title={hostellers ? 'Hostel students' : 'Students'}
      filter={hostellers ? { residency: 'hosteller' } : undefined}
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
        subtitle: `${className(s.structure_id)}, ${s.admission_number}`,
        avatarName: studentName(s),
        status: <StudentHealthBars studentId={s.id} />,
      })}
      renderDetail={(s) => <StudentDetailContent studentId={s.id} />}
      detailTitle={(s) => studentName(s)}
      columns={[
        { header: 'Student', render: (s) => <Person name={studentName(s)} /> },
        { header: 'Class', render: (s) => className(s.structure_id) },
        { header: 'Admission no.', render: (s) => <span className="tabular">{s.admission_number}</span> },
        { header: 'Status', render: (s) => <StatusPill status={s.enrollment_status} /> },
      ]}
    />
  );
}

const sectionLink: React.CSSProperties = { ...controlStyle, display: 'inline-flex', alignItems: 'center', textDecoration: 'none' };

// The student profile body, shared by the full page and the 480px
// detail drawer on the Students list: the same queries, the same
// sections, the same states.
export function StudentDetailContent({ studentId }: { studentId: string }) {
  const student = useApiQuery<Student>(['student', studentId], `/api/v1/students/${studentId}`);
  const guardians = useApiQuery<ListResponse<Guardian>>(['student', studentId, 'guardians'], `/api/v1/students/${studentId}/guardians`);
  const attendance = useApiQuery<AttendanceSummary>(['student', studentId, 'attendance'], '/api/v1/attendance/summary', { student_id: studentId });
  const invoices = useApiQuery<ListResponse<Invoice>>(['student', studentId, 'invoices'], '/api/v1/finance/invoices', { student_id: studentId, page_size: '5' });
  return (
    <DetailQuery query={student} emptyTitle="Student not found" emptyBody="The student may have been withdrawn, or the link is stale.">
      {(s) => (
        <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1fr)', gap: 'var(--spacing-lg)' }}>
          <DataCard testId="student-profile" title={studentName(s)}>
            <Facts
              items={[
                { label: 'Status', value: <StatusPill status={s.enrollment_status} /> },
                { label: 'Admission no.', value: s.admission_number },
                ...(s.roll_number ? [{ label: 'Roll no.', value: s.roll_number }] : []),
                { label: 'Date of birth', value: formatDate(s.date_of_birth) },
              ]}
            />
            <nav style={{ display: 'flex', gap: 'var(--spacing-sm)', flexWrap: 'wrap', marginTop: 'var(--spacing-lg)' }} aria-label="Student sections">
              <Link style={sectionLink} to={`/academics/attendance?student_id=${s.id}`}>Attendance</Link>
              <Link style={sectionLink} to="/academics/results">Results</Link>
              <Link style={sectionLink} to="/messages">Messages</Link>
              <Link style={sectionLink} to={`/finance/invoices?student_id=${s.id}`}>Invoices</Link>
            </nav>
          </DataCard>
          <DataCard testId="student-attendance" title="Attendance">
            {attendance.isPending ? <Skeleton lines={2} /> : attendance.isError ? (
              <ErrorState error={attendance.error} onRetry={() => attendance.refetch()} />
            ) : attendance.data.total_sessions === 0 ? <Quiet>No attendance recorded yet.</Quiet> : (
              <>
                <p style={{ marginBottom: 'var(--spacing-lg)' }}><strong className="tabular">{formatPercent(attendance.data.attendance_percentage / 100)}</strong> present over {attendance.data.total_sessions} sessions</p>
                <TickBar segments={attendanceParts(attendance.data)} total={attendance.data.total_sessions} />
              </>
            )}
          </DataCard>
          <DataCard testId="student-guardians" title="Guardians">
            {guardians.isPending ? <Skeleton lines={2} /> : guardians.isError ? (
              <ErrorState error={guardians.error} onRetry={() => guardians.refetch()} />
            ) : (
              <RowList empty="No guardians linked." rows={guardians.data.data.map((g) => ({ id: g.id, title: `${g.first_name} ${g.last_name}`, sub: g.email || 'No email', trailing: g.phone }))} />
            )}
          </DataCard>
          <DataCard testId="student-invoices" title="Invoices">
            {invoices.isPending ? <Skeleton lines={2} /> : invoices.isError ? (
              <ErrorState error={invoices.error} onRetry={() => invoices.refetch()} />
            ) : (
              <RowList
                empty="No invoices for this student."
                rows={invoices.data.data.map((inv) => ({ id: inv.id, title: inv.invoice_number, sub: inv.outstanding_amount > 0 ? `${formatMoney(inv.outstanding_amount, inv.currency)} due, ${dueLabel(inv.due_date).toLowerCase()}` : 'Nothing to pay', to: `/finance/invoices/${inv.id}`, trailing: <StatusPill status={inv.status} /> }))}
              />
            )}
          </DataCard>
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
