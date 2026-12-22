import { useEffect, useState, type CSSProperties } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { Select } from '../components/Select';
import { ListPage } from '../components/ListPage';
import { cardStyle, GroupCountTabs, prettyFilterValue, tableCellStyle, tableHeadStyle } from '../components/ListChrome';
import { AttendanceTrend, ClassBars } from '../components/Charts';
import { DataCard, MiniTicks, StatusPill, TickBar, attendanceParts } from '../components/Data';
import { useClassNames } from '../components/lookups';
import { useAuth } from '../lib/auth';
import { hasAnyPermission } from '../lib/permissions';
import { PageHeader, useApiQuery, Skeleton, ErrorState, EmptyState } from '../components/ui';
import { formatDate, formatPercent } from '../lib/format';
import type { AttendanceDashboard, AttendanceSummary, ListResponse, Student } from '../lib/types';
import { studentName } from '../lib/types';

interface AcademicStructure { id: string; name: string; kind?: string }
interface Assessment { id: string; title: string; kind: string; status: string; held_on: string; max_marks: number }
interface ReportMark { assessment_id: string; marks: number | null; grade: string | null; absent: boolean }
interface ReportCard { student_id: string; term_id: string; overall_percentage: number | null; overall_grade: string | null; rank: number | null; assessments: ReportMark[] }
interface TranscriptMark { assessment_id: string; title: string; max_marks: number; marks: number | null; grade: string | null; absent: boolean }
interface TermItem { id: string; academic_year_id: string; name: string; status: string }
interface AttendanceSession { id: string; date: string; status: string; structure_id: string }

export function ClassesPage() {
  const { me } = useAuth();
  // ponytail: counts from the first 100 students; a count on the class is the upgrade.
  const students = useApiQuery<ListResponse<Student>>(['students', 'by-class'], '/api/v1/students', { page_size: '100' });
  const attendance = useApiQuery<AttendanceDashboard>(['dashboard', 'attendance'], '/api/v1/analytics/dashboard/attendance', {}, hasAnyPermission(me, ['analytics.dashboard.read']));
  const size = (id: string) => (students.data?.data ?? []).filter((s) => s.structure_id === id).length;
  const rate = (id: string) => {
    const c = attendance.data?.by_class?.find((x) => x.structure_id === id);
    return c && c.marked > 0 ? c.present / c.marked : null;
  };
  return (
    <ListPage<AcademicStructure>
      title="Classes & Sections" breadcrumb="Academics › Classes & Sections" endpoint="/api/v1/academics/structures" queryKey={['structures']}
      detailBase={null} emptyTitle="No classes yet" emptyBody="Academic structures (classes and sections) appear here once the academic year is set up." testId="classes-table"
      gridCard={(s) => ({ title: s.name, subtitle: size(s.id) > 0 ? `${size(s.id)} students` : prettyFilterValue(s.kind ?? 'class') })}
      columns={[
        { header: 'Class', render: (s) => <span style={{ fontWeight: 500 }}>{s.name}</span> },
        { header: 'Type', render: (s) => prettyFilterValue(s.kind ?? '—') },
        { header: 'Students', render: (s) => <span className="tabular">{size(s.id) || '—'}</span> },
        { header: 'Attendance', render: (s) => { const r = rate(s.id); return r === null ? '—' : <MiniTicks value={r} tone="good" text={formatPercent(r)} />; } },
      ]}
    />
  );
}

function ChildrenAttendance() {
  const query = useApiQuery<ListResponse<Student>>(['students', 'mine'], '/api/v1/students', { page_size: '5' });
  if (query.isPending) return <Skeleton lines={3} />;
  if (query.isError) return <ErrorState error={query.error} onRetry={() => query.refetch()} />;
  if (query.data.data.length === 0) return <EmptyState title="No child linked yet" body="Ask the school office to link your child to your login." />;
  return <div className="form-stack">{query.data.data.map((s) => <AttendanceOverview key={s.id} studentId={s.id} title={studentName(s)} />)}</div>;
}

/** Above the sessions: one student's record, or the school's trend. */
function AttendanceOverview({ studentId, title = 'This student' }: { studentId: string; title?: string }) {
  const { me } = useAuth();
  const schoolWide = studentId === '' && hasAnyPermission(me, ['analytics.dashboard.read']);
  const school = useApiQuery<AttendanceDashboard>(['dashboard', 'attendance'], '/api/v1/analytics/dashboard/attendance', {}, schoolWide);
  const summary = useApiQuery<AttendanceSummary>(['attendance', 'summary', studentId], '/api/v1/attendance/summary', { student_id: studentId || undefined }, studentId !== '');
  if (studentId !== '') {
    return (
      <DataCard testId="attendance-summary" title={title}>
        {summary.isPending ? <Skeleton lines={2} /> : summary.isError ? <ErrorState error={summary.error} onRetry={() => summary.refetch()} /> : (
          <>
            <p style={{ marginBottom: 'var(--spacing-lg)' }}>
              <strong className="tabular">{formatPercent((summary.data.attendance_percentage ?? 0) / 100)}</strong> present over {summary.data.total_sessions} sessions
            </p>
            <TickBar segments={attendanceParts(summary.data)} total={summary.data.total_sessions} />
            <p style={{ marginTop: 'var(--spacing-lg)' }}><Link to={`/students/${studentId}`}>Student profile ›</Link></p>
          </>
        )}
      </DataCard>
    );
  }
  if (!school.data) return null;
  return (
    <div className="bento">
      <AttendanceTrend testId="attendance-trend" area="bento-wide" title="Daily attendance" days={school.data.daily ?? []} />
      <ClassBars testId="attendance-classes" area="bento-side" classes={school.data.by_class ?? []} />
    </div>
  );
}

export function AttendancePage() {
  const [params] = useSearchParams();
  const { me } = useAuth();
  const className = useClassNames();
  // The session list belongs to whoever marks it. A family reads its
  // own children, a coordinator the school's trend.
  if (!hasAnyPermission(me, ['attendance.mark'])) {
    const one = params.get('student_id') ?? '';
    return (
      <div>
        <PageHeader title="Attendance" breadcrumb="Academics › Attendance" />
        <GroupCountTabs activeTo="/academics/attendance" />
        {one || hasAnyPermission(me, ['analytics.dashboard.read']) ? <AttendanceOverview studentId={one} /> : <ChildrenAttendance />}
      </div>
    );
  }
  return (
    <ListPage<AttendanceSession>
      title="Attendance" breadcrumb="Academics › Attendance" endpoint="/api/v1/attendance/sessions" queryKey={['attendance-sessions']}
      summary={<AttendanceOverview studentId={params.get('student_id') ?? ''} />}
      detailBase={null} statusOptions={['scheduled', 'open', 'closed']}
      emptyTitle="No attendance sessions" emptyBody="Sessions appear here once classes are marked." testId="attendance-table"
      gridCard={(s) => ({ title: formatDate(s.date), subtitle: className(s.structure_id), status: <StatusPill status={s.status} /> })}
      columns={[
        { header: 'Date', render: (s) => formatDate(s.date) },
        { header: 'Class', render: (s) => className(s.structure_id) },
        { header: 'Status', render: (s) => <StatusPill status={s.status} /> },
      ]}
    />
  );
}

export function AssessmentsPage() {
  return (
    <ListPage<Assessment>
      title="Assessments" breadcrumb="Academics › Assessments" endpoint="/api/v1/assessment/assessments" queryKey={['assessments']}
      detailBase={null} statusOptions={['draft', 'published', 'approved']}
      emptyTitle="No assessments" emptyBody="Assessments appear here once teachers create them for a term." testId="assessments-table"
      gridCard={(a) => ({ title: a.title, subtitle: `${prettyFilterValue(a.kind)}, ${formatDate(a.held_on)}`, status: <StatusPill status={a.status} /> })}
      columns={[
        { header: 'Assessment', render: (a) => a.title },
        { header: 'Kind', render: (a) => prettyFilterValue(a.kind) },
        { header: 'Held on', render: (a) => formatDate(a.held_on) },
        { header: 'Max marks', render: (a) => String(a.max_marks) },
        { header: 'Status', render: (a) => <StatusPill status={a.status} /> },
      ]}
    />
  );
}

const pickerStyle: CSSProperties = { display: 'grid', gap: 'var(--spacing-xs)', flex: '0 1 280px', minWidth: 0, fontSize: 'var(--text-label-size)', fontWeight: 500 };

// Results port of the mobile results flow
// (apps/mobile/lib/features/academics/results_page.dart): the
// student picker auto-selects the single visible student, the term
// picker defaults to the active term, and report cards are fetched
// with student_id + term_id. The generic ListPage cannot carry the
// picker params (the endpoint 400s without them), so this page is
// standalone. The term list is the one read the family roles do
// not have: GET /terms needs institution.profile.read, which the
// institution overlay grants to every staff role but not to
// parent/student, so for those roles the term picker stays
// disabled behind a per-section error instead of a fabricated
// term id; the student picker and the rest of the page keep
// working.
export function ResultsPage() {
  const studentsQuery = useApiQuery<ListResponse<Student>>(
    ['results-students'],
    '/api/v1/students',
    { page: '1', page_size: '50' },
  );
  const students = studentsQuery.data?.data ?? [];
  const [selectedStudentId, setSelectedStudentId] = useState<string | null>(null);
  const [selectedTermId, setSelectedTermId] = useState<string | null>(null);
  useEffect(() => {
    if (students.length === 0) return;
    if (selectedStudentId === null || !students.some((s) => s.id === selectedStudentId)) {
      setSelectedStudentId(students[0].id);
    }
  }, [students, selectedStudentId]);
  const selectedStudent = students.find((s) => s.id === selectedStudentId) ?? null;
  const termsQuery = useApiQuery<ListResponse<TermItem>>(
    ['results-terms', selectedStudent?.academic_year_id],
    selectedStudent ? `/api/v1/institution/academic-years/${selectedStudent.academic_year_id}/terms` : '',
    { page: '1', page_size: '50' },
    selectedStudent !== null && selectedStudent.academic_year_id !== '',
  );
  const terms = termsQuery.data?.data ?? [];
  useEffect(() => {
    if (terms.length === 0) return;
    if (selectedTermId === null || !terms.some((t) => t.id === selectedTermId)) {
      setSelectedTermId(terms.find((t) => t.status === 'active')?.id ?? terms[0].id);
    }
  }, [terms, selectedTermId]);
  const cardsQuery = useApiQuery<ListResponse<ReportCard>>(
    ['report-cards', selectedStudentId ?? undefined, selectedTermId ?? undefined],
    '/api/v1/assessment/report-cards',
    { student_id: selectedStudentId ?? undefined, term_id: selectedTermId ?? undefined },
    selectedStudentId !== null && selectedTermId !== null,
  );
  // The report card carries ids only; the transcript has the titles.
  const transcript = useApiQuery<{ assessments: TranscriptMark[] }>(
    ['transcript', selectedStudentId ?? undefined],
    `/api/v1/assessment/transcripts/${selectedStudentId ?? ''}`,
    { academic_year_id: selectedStudent?.academic_year_id },
    selectedStudent !== null,
  );
  const cards = cardsQuery.data?.data ?? [];
  const card = cards.length > 0 && cards[0].assessments.length > 0 ? cards[0] : null;
  if (studentsQuery.isPending) {
    return (
      <div>
        <PageHeader title="Results" breadcrumb="Academics › Results" />
        <GroupCountTabs activeTo="/academics/results" />
        <Skeleton testId="loading-skeleton" lines={6} />
      </div>
    );
  }
  if (studentsQuery.isError) {
    return (
      <div>
        <PageHeader title="Results" breadcrumb="Academics › Results" />
        <GroupCountTabs activeTo="/academics/results" />
        <ErrorState error={studentsQuery.error} onRetry={() => studentsQuery.refetch()} />
      </div>
    );
  }
  if (students.length === 0) {
    return (
      <div>
        <PageHeader title="Results" breadcrumb="Academics › Results" />
        <GroupCountTabs activeTo="/academics/results" />
        <EmptyState title="No students linked" body="No student record is visible to this account yet." />
      </div>
    );
  }
  return (
    <div>
      <PageHeader title="Results" breadcrumb="Academics › Results" />
      <GroupCountTabs activeTo="/academics/results" />
      <div style={{ display: 'flex', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-lg)', flexWrap: 'wrap' }}>
        <div style={pickerStyle}>
          <span>Student</span>
          <Select
            label="Student"
            testId="student-picker"
            value={selectedStudentId ?? ''}
            onChange={(id) => {
              setSelectedStudentId(id);
              setSelectedTermId(null);
            }}
            options={students.map((s) => ({ value: s.id, label: `${studentName(s)} (${s.admission_number})` }))}
          />
        </div>
        <div style={pickerStyle}>
          <span>Term</span>
          <Select
            label="Term"
            testId="term-picker"
            value={selectedTermId ?? ''}
            disabled={termsQuery.isPending || termsQuery.isError || terms.length === 0}
            onChange={setSelectedTermId}
            placeholder={termsQuery.isError ? 'Terms unavailable' : termsQuery.isPending ? 'Loading…' : 'No terms yet'}
            options={terms.map((t) => ({ value: t.id, label: t.name }))}
          />
        </div>
      </div>
      {termsQuery.isError ? (
        <div data-testid="terms-error" role="alert" style={{ ...cardStyle, marginBottom: 'var(--spacing-lg)' }}>
          <p style={{ margin: 0, fontWeight: 600 }}>Terms could not be loaded</p>
          <p style={{ color: 'var(--color-textTextSecondary)' }}>
            {termsQuery.error instanceof Error ? termsQuery.error.message : 'Something went wrong loading the terms.'}
          </p>
          <button type="button" data-testid="terms-retry" onClick={() => termsQuery.refetch()} style={{ background: 'var(--color-brandPrimary)', color: 'var(--color-brandOnPrimary)', border: 'none', borderRadius: 'var(--radius-control)', padding: 'var(--spacing-sm) var(--spacing-lg)', minHeight: 'var(--touch-min-target)', cursor: 'pointer', fontWeight: 600 }}>
            Try again
          </button>
        </div>
      ) : null}
      {termsQuery.isError ? null : termsQuery.isPending ? (
        <Skeleton testId="loading-skeleton" lines={6} />
      ) : terms.length === 0 ? (
        <EmptyState title="No terms yet" body="Terms appear here once the academic year is set up." />
      ) : selectedTermId === null || cardsQuery.isPending ? (
        <Skeleton testId="loading-skeleton" lines={6} />
      ) : cardsQuery.isError ? (
        <ErrorState error={cardsQuery.error} onRetry={() => cardsQuery.refetch()} />
      ) : card === null ? (
        <EmptyState title="No results published" body="Report cards appear here once assessments are published for this student and term." />
      ) : (
        <>
        <div className="table-scroll" style={{ ...cardStyle, padding: 0 }}>
          <table data-testid="results-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr>{['Student', 'Overall', 'Grade', 'Rank'].map((h) => <th key={h} style={tableHeadStyle}>{h}</th>)}</tr></thead>
            <tbody>
              <tr data-testid="table-row" style={{ borderBottom: '1px solid var(--color-surfaceDivider)' }}>
                <td style={tableCellStyle}>
                  <Link to={`/students/${card.student_id}`}>{selectedStudent ? studentName(selectedStudent) : card.student_id.slice(0, 8)}</Link>
                </td>
                <td style={tableCellStyle}>{card.overall_percentage === null ? '—' : `${card.overall_percentage}%`}</td>
                <td style={tableCellStyle}>{card.overall_grade ?? '—'}</td>
                <td style={tableCellStyle}>{card.rank === null ? '—' : String(card.rank)}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <SubjectMarks marks={(transcript.data?.assessments ?? []).filter((m) => card.assessments.some((a) => a.assessment_id === m.assessment_id))} />
        </>
      )}
    </div>
  );
}

/** The tests behind the overall figure. */
function SubjectMarks({ marks }: { marks: TranscriptMark[] }) {
  if (marks.length === 0) return null;
  return (
    <div className="table-scroll" style={{ ...cardStyle, padding: 0, marginTop: 'var(--spacing-lg)' }}>
      <table data-testid="results-subjects" style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead><tr>{['Test', 'Marks', 'Score', 'Grade'].map((h) => <th key={h} scope="col" style={tableHeadStyle}>{h}</th>)}</tr></thead>
        <tbody>
          {marks.map((m) => {
            const share = m.absent || m.marks === null || m.max_marks === 0 ? null : m.marks / m.max_marks;
            return (
              <tr key={m.assessment_id}>
                <td style={tableCellStyle}>{m.title}</td>
                <td className="tabular" style={tableCellStyle}>{share === null ? '—' : `${m.marks} of ${m.max_marks}`}</td>
                <td style={tableCellStyle}>{share === null ? '—' : <MiniTicks value={share} tone="money" text={formatPercent(share)} />}</td>
                <td style={tableCellStyle}>{m.absent ? <StatusPill status="absent" /> : (m.grade ?? '—')}</td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
