import { Link, useSearchParams } from 'react-router-dom';
import { ListPage } from '../components/ListPage';
import { PageHeader, useApiQuery, panelStyle, Skeleton, ErrorState, EmptyState } from '../components/ui';
import { formatDate, formatPercent } from '../lib/format';
import type { AttendanceSummary, TimetableSlot } from '../lib/types';

interface AcademicStructure { id: string; name: string; code?: string; level?: string }
interface Assessment { id: string; title: string; kind: string; status: string; held_on: string; max_marks: number }
interface ReportCard { id?: string; student_id: string; term_id: string; overall_percentage: number; overall_grade: string; rank: number }
interface AttendanceSession { id: string; date: string; status: string; structure_id: string }

export function ClassesPage() {
  return (
    <ListPage<AcademicStructure>
      title="Classes & Sections" breadcrumb="Academics › Classes & Sections" endpoint="/api/v1/academics/structures" queryKey={['structures']}
      detailBase={null} emptyTitle="No classes yet" emptyBody="Academic structures (classes and sections) appear here once the academic year is set up." testId="classes-table"
      columns={[
        { header: 'Class', render: (s) => s.name },
        { header: 'Code', render: (s) => s.code ?? '—' },
        { header: 'Level', render: (s) => s.level ?? '—' },
      ]}
    />
  );
}

export function TimetablePage() {
  const [params] = useSearchParams();
  const query = useApiQuery<{ data: TimetableSlot[]; pagination: { total_items: number } }>(
    ['timetable', params.get('staff_user_id') ?? undefined, params.get('day_of_week') ?? undefined],
    '/api/v1/timetable',
    { staff_user_id: params.get('staff_user_id') ?? undefined, day_of_week: params.get('day_of_week') ?? undefined, page_size: '50' },
  );
  const days = ['', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
  return (
    <div>
      <PageHeader title="Timetable" breadcrumb="Academics › Timetable" />
      {query.isPending ? <Skeleton testId="loading-skeleton" lines={6} /> : query.isError ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : (query.data?.data.length ?? 0) === 0 ? (
        <EmptyState title="No timetable slots" body="Slots appear here once the timetable is published for the term." />
      ) : (
        <div className="table-scroll" style={panelStyle}>
          <table data-testid="timetable-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr>{['Day', 'Time', 'Room', 'Status'].map((h) => <th key={h} style={{ textAlign: 'left', padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceDivider)' }}>{h}</th>)}</tr></thead>
            <tbody>
              {query.data!.data.map((s) => (
                <tr key={s.id} data-testid="table-row" style={{ borderBottom: '1px solid var(--color-surfaceDivider)' }}>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{days[s.day_of_week] ?? s.day_of_week}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{s.starts_at}–{s.ends_at}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{s.room || '—'}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{s.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

export function AttendancePage() {
  const [params] = useSearchParams();
  const studentId = params.get('student_id') ?? '';
  const summary = useApiQuery<AttendanceSummary>(
    ['attendance', 'summary', studentId],
    '/api/v1/attendance/summary',
    { student_id: studentId || undefined },
    studentId !== '',
  );
  return (
    <div>
      <PageHeader title="Attendance" breadcrumb="Academics › Attendance" />
      {studentId && summary.isPending ? (
        <section data-testid="attendance-summary" style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
          <Skeleton lines={2} />
        </section>
      ) : studentId && summary.isError ? (
        <section data-testid="attendance-summary" style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
          <ErrorState error={summary.error} onRetry={() => summary.refetch()} />
        </section>
      ) : studentId && summary.data ? (
        <section data-testid="attendance-summary" style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
          <p>
            <Link to={`/students/${studentId}`}>Student profile ›</Link>
          </p>
          <p className="tnum">
            {formatPercent((summary.data.attendance_percentage ?? 0) / 100)} · {summary.data.present} present,{' '}
            {summary.data.absent} absent, {summary.data.late} late of {summary.data.total_sessions} sessions
          </p>
        </section>
      ) : null}
      <ListPage<AttendanceSession>
        title="Attendance sessions" breadcrumb="Academics › Attendance › Sessions" endpoint="/api/v1/attendance/sessions" queryKey={['attendance-sessions']}
        detailBase={null} emptyTitle="No attendance sessions" emptyBody="Sessions appear here once classes are marked." testId="attendance-table"
        columns={[
          { header: 'Date', render: (s) => formatDate(s.date) },
          { header: 'Status', render: (s) => s.status },
          { header: 'Class', render: (s) => <Link to="/academics/classes">{s.structure_id.slice(0, 8)}…</Link> },
        ]}
      />
    </div>
  );
}

export function AssessmentsPage() {
  return (
    <ListPage<Assessment>
      title="Assessments" breadcrumb="Academics › Assessments" endpoint="/api/v1/assessment/assessments" queryKey={['assessments']}
      detailBase={null} statusOptions={['draft', 'published', 'approved']}
      emptyTitle="No assessments" emptyBody="Assessments appear here once teachers create them for a term." testId="assessments-table"
      columns={[
        { header: 'Assessment', render: (a) => a.title },
        { header: 'Kind', render: (a) => a.kind },
        { header: 'Held on', render: (a) => formatDate(a.held_on) },
        { header: 'Max marks', render: (a) => String(a.max_marks) },
        { header: 'Status', render: (a) => a.status },
      ]}
    />
  );
}

export function ResultsPage() {
  return (
    <ListPage<ReportCard>
      title="Results" breadcrumb="Academics › Results" endpoint="/api/v1/assessment/report-cards" queryKey={['report-cards']}
      detailBase={null} emptyTitle="No results published" emptyBody="Report cards appear here once assessments are published." testId="results-table"
      rowKey={(r) => `${r.student_id}:${r.term_id}`}
      columns={[
        { header: 'Student', render: (r) => <Link to={`/students/${r.student_id}`}>{r.student_id.slice(0, 8)}…</Link> },
        { header: 'Overall', render: (r) => `${r.overall_percentage}%` },
        { header: 'Grade', render: (r) => r.overall_grade },
        { header: 'Rank', render: (r) => String(r.rank) },
      ]}
    />
  );
}
