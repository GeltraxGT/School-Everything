import { useEffect, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { ListPage } from '../components/ListPage';
import { GroupCountTabs, StatusChipRail, ViewToggle, useListView } from '../components/ListChrome';
import { ObjectCard, illustrationSrc, illustrations, IllustrationImg } from '../components/ui-lavender';
import { PageHeader, useApiQuery, panelStyle, Skeleton, ErrorState, EmptyState } from '../components/ui';
import { formatDate, formatPercent } from '../lib/format';
import type { AttendanceSummary, ListResponse, Student, TimetableSlot } from '../lib/types';
import { studentName } from '../lib/types';

interface AcademicStructure { id: string; name: string; code?: string; level?: string }
interface Assessment { id: string; title: string; kind: string; status: string; held_on: string; max_marks: number }
interface ReportMark { assessment_id: string; marks: number | null; grade: string | null; absent: boolean }
interface ReportCard { student_id: string; term_id: string; overall_percentage: number | null; overall_grade: string | null; rank: number | null; assessments: ReportMark[] }
interface TermItem { id: string; academic_year_id: string; name: string; status: string }
interface AttendanceSession { id: string; date: string; status: string; structure_id: string }

export function ClassesPage() {
  return (
    <ListPage<AcademicStructure>
      title="Classes & Sections" breadcrumb="Academics › Classes & Sections" endpoint="/api/v1/academics/structures" queryKey={['structures']}
      detailBase={null} emptyTitle="No classes yet" emptyBody="Academic structures (classes and sections) appear here once the academic year is set up." testId="classes-table"
      gridCard={(s) => ({ title: s.name, subtitle: `${s.code ?? '—'} · ${s.level ?? '—'}` })}
      columns={[
        { header: 'Class', render: (s) => s.name },
        { header: 'Code', render: (s) => s.code ?? '—' },
        { header: 'Level', render: (s) => s.level ?? '—' },
      ]}
    />
  );
}

const WEEKDAYS = ['', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

export function TimetablePage() {
  const [params] = useSearchParams();
  const day = params.get('day_of_week') ?? '';
  const [view, setView] = useListView('/academics/timetable');
  const query = useApiQuery<{ data: TimetableSlot[]; pagination: { total_items: number } }>(
    ['timetable', params.get('staff_user_id') ?? undefined, params.get('day_of_week') ?? undefined],
    '/api/v1/timetable',
    { staff_user_id: params.get('staff_user_id') ?? undefined, day_of_week: params.get('day_of_week') ?? undefined, page_size: '50' },
  );
  const slots = query.data?.data ?? [];
  return (
    <div>
      <PageHeader title="Timetable" breadcrumb="Academics › Timetable" />
      <GroupCountTabs activeTo="/academics/timetable" />
      <StatusChipRail endpoint="/api/v1/timetable" param="day_of_week" options={['1', '2', '3', '4', '5', '6', '7']} labels={{ '1': 'Monday', '2': 'Tuesday', '3': 'Wednesday', '4': 'Thursday', '5': 'Friday', '6': 'Saturday', '7': 'Sunday' }} />
      <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 'var(--spacing-lg)' }}>
        <ViewToggle view={view} onChange={setView} />
      </div>
      {query.isPending ? <Skeleton testId="loading-skeleton" lines={6} /> : query.isError ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : slots.length === 0 ? (
        <EmptyState title="No timetable slots" body="Slots appear here once the timetable is published for the term." />
      ) : view === 'grid' ? (
        <div data-testid="timetable-grid" style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 'var(--spacing-lg)' }}>
          {slots.map((s) => (
            <ObjectCard
              key={s.id}
              title={`${WEEKDAYS[s.day_of_week] ?? s.day_of_week} ${s.starts_at}–${s.ends_at}`}
              linkSubtitle={`Room ${s.room || '—'} · ${s.status}`}
              trailing={<IllustrationImg src={illustrationSrc(illustrations.timetable)} alt="Timetable illustration" height={72} />}
              testId="grid-card"
            />
          ))}
        </div>
      ) : (
        <div className="table-scroll" style={panelStyle}>
          <table data-testid="timetable-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr>{['Day', 'Time', 'Room', 'Status'].map((h) => <th key={h} style={{ textAlign: 'left', padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceDivider)' }}>{h}</th>)}</tr></thead>
            <tbody>
              {slots.map((s) => (
                <tr key={s.id} data-testid="table-row" style={{ borderBottom: '1px solid var(--color-surfaceDivider)' }}>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{WEEKDAYS[s.day_of_week] ?? s.day_of_week}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{s.starts_at}–{s.ends_at}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{s.room || '—'}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{s.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {day ? <p style={{ color: 'var(--color-textSecondary)' }}>Filtered: {WEEKDAYS[Number(day)] ?? day}.</p> : null}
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
        detailBase={null} statusOptions={['scheduled', 'open', 'closed']}
        emptyTitle="No attendance sessions" emptyBody="Sessions appear here once classes are marked." testId="attendance-table"
        gridCard={(s) => ({ title: formatDate(s.date), subtitle: `${s.status} · Class ${s.structure_id.slice(0, 8)}`, imageSrc: illustrationSrc(illustrations.attendance) })}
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
      gridCard={(a) => ({ title: a.title, subtitle: `${a.kind} · Held ${formatDate(a.held_on)} · ${a.status}`, imageSrc: illustrationSrc(illustrations.results) })}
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
  const cards = cardsQuery.data?.data ?? [];
  const card = cards.length > 0 && cards[0].assessments.length > 0 ? cards[0] : null;
  const selectStyle: React.CSSProperties = {
    padding: 'var(--spacing-xs)',
    borderRadius: 'var(--radius-control)',
    background: 'var(--color-surfaceSurface)',
    color: 'inherit',
  };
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
        <label style={{ fontSize: 'var(--text-label-size)' }}>
          Student{' '}
          <select
            data-testid="student-picker"
            value={selectedStudentId ?? ''}
            onChange={(e) => {
              setSelectedStudentId(e.target.value);
              setSelectedTermId(null);
            }}
            style={selectStyle}
          >
            {students.map((s) => (
              <option key={s.id} value={s.id}>
                {studentName(s)} ({s.admission_number})
              </option>
            ))}
          </select>
        </label>
        <label style={{ fontSize: 'var(--text-label-size)' }}>
          Term{' '}
          <select
            data-testid="term-picker"
            value={selectedTermId ?? ''}
            disabled={termsQuery.isPending || termsQuery.isError || terms.length === 0}
            onChange={(e) => setSelectedTermId(e.target.value)}
            style={selectStyle}
          >
            {termsQuery.isError ? (
              <option value="">Terms unavailable</option>
            ) : (
              terms.map((t) => (
                <option key={t.id} value={t.id}>
                  {t.name}
                </option>
              ))
            )}
          </select>
        </label>
      </div>
      {termsQuery.isError ? (
        <div data-testid="terms-error" role="alert" style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
          <p style={{ margin: 0, fontWeight: 600 }}>Terms could not be loaded</p>
          <p style={{ color: 'var(--color-textSecondary)' }}>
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
        <div className="table-scroll" style={panelStyle}>
          <table data-testid="results-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr>{['Student', 'Overall', 'Grade', 'Rank'].map((h) => <th key={h} style={{ textAlign: 'left', padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceDivider)' }}>{h}</th>)}</tr></thead>
            <tbody>
              <tr data-testid="table-row" style={{ borderBottom: '1px solid var(--color-surfaceDivider)' }}>
                <td style={{ padding: 'var(--spacing-sm)' }}>
                  <Link to={`/students/${card.student_id}`}>{selectedStudent ? studentName(selectedStudent) : card.student_id.slice(0, 8)}</Link>
                </td>
                <td style={{ padding: 'var(--spacing-sm)' }}>{card.overall_percentage === null ? '—' : `${card.overall_percentage}%`}</td>
                <td style={{ padding: 'var(--spacing-sm)' }}>{card.overall_grade ?? '—'}</td>
                <td style={{ padding: 'var(--spacing-sm)' }}>{card.rank === null ? '—' : String(card.rank)}</td>
              </tr>
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
