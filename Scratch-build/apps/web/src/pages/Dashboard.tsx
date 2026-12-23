import { Link, Navigate } from 'react-router-dom';
import { useAuth } from '../lib/auth';
import { canSeeSchoolWide, dashboardForRoles, dashboardKind, onlyHasRoles, sessionRoleNames } from '../lib/permissions';
import { eventName, dueLabel, formatCount, formatDate, formatDateTime, formatMoney, formatPercent, isoDay, todayIso } from '../lib/format';
import { useApiQuery, PageHeader, ErrorState, Skeleton, EmptyState, buttonStyle } from '../components/ui';
import { KpiRow, type Kpi } from '../components/KpiCard';
import { AttendanceTrend, ClassBars, CollectionGauge, ShareBarsCard, StepDownChart } from '../components/Charts';
import { DataCard, Quiet, RowList, StatusPill, TickBar, attendanceParts } from '../components/Data';
import { useClassNames, useStudentNames, useSubjectNames } from '../components/lookups';
import { ITEM_DESCRIPTIONS, useRoleOverride } from '../components/Shell';
import { visibleNavGroups } from '../components/nav';
import { WaitingCard, useWaiting } from '../components/Actions';
import { WardenHome } from './Hostel';
import { FamilyHostelCard } from './HostelBeds';
import { ApiError } from '../lib/api';
import { prettyFilterValue, tableCellStyle, tableHeadStyle } from '../components/ListChrome';
import type { UseQueryResult } from '@tanstack/react-query';
import type {
  AttendanceDashboard,
  AuditEvent,
  FinanceDashboard,
  Invoice,
  ListResponse,
  NotificationItem,
  Payment,
  Refund,
  TimetableSlot,
  AttendanceSummary,
  Student,
} from '../lib/types';

// One stack per role: the parent spaces the sections, never the
// children. minmax(0, 1fr) stops wide tables stretching the page.
const stackStyle: React.CSSProperties = { display: 'grid', gridTemplateColumns: 'minmax(0, 1fr)', gap: 'var(--spacing-lg)' };

// Role dashboards (brief section 5.3). Every KPI is a link to its
// filtered destination. School-wide totals appear only when
// canSeeSchoolWide() holds; family dashboards are scoped to the
// signed-in parent's own children, never to a class or the school.

function DashboardError({ errors, onRetry }: { errors: unknown[]; onRetry?: () => void }) {
  const first = errors.find((e) => e);
  if (!first) return null;
  // The retry refetches the dashboard queries the same way the
  // screen's normal load does (each caller passes its own
  // refetch), mirroring the teacher dashboard's error + retry.
  return <ErrorState error={first} onRetry={onRetry} />;
}

export function DashboardPage() {
  const { me } = useAuth();
  const { role } = useRoleOverride();
  const kind = role ? dashboardForRoles([role]) : dashboardKind(me);
  const name = me?.user.display_name ?? '';
  return (
    <div>
      <PageHeader title={`Good day, ${name}`} breadcrumb="Overview › Dashboard" />
      {kind === 'principal' ? <PrincipalDashboard /> : null}
      {kind === 'accountant' ? <AccountantDashboard /> : null}
      {kind === 'teacher' ? <TeacherDashboard /> : null}
      {kind === 'warden' ? <WardenHome /> : null}
      {kind === 'staff' ? (onlyHasRoles(me, ['gate_guard']) ? <Navigate to="/campus/hostel/gate" replace /> : <StaffHome />) : null}
      {kind === 'family' ? <FamilyDashboard /> : null}
    </div>
  );
}

const METHOD_LABELS: Record<string, string> = { upi: 'UPI' };

function feeSteps(f: { total_invoiced: number; total_collected: number; total_outstanding: number; total_overdue: number }) {
  return [
    { name: 'Invoiced', value: f.total_invoiced, to: '/finance/invoices' },
    { name: 'Still due', value: f.total_outstanding, to: '/finance/invoices' },
    { name: 'Collected', value: f.total_collected, to: '/finance/payments' },
    { name: 'Overdue', value: f.total_overdue, to: '/finance/invoices?status=overdue', alert: true },
  ];
}

function PrincipalDashboard() {
  const { me } = useAuth();
  const finance = useApiQuery<FinanceDashboard>(['dashboard', 'finance'], '/api/v1/analytics/dashboard/finance');
  const attendance = useApiQuery<AttendanceDashboard>(['dashboard', 'attendance'], '/api/v1/analytics/dashboard/attendance');
  const overdue = useOverdueInvoices();
  const alerts = useApiQuery<ListResponse<NotificationItem>>(['inbox', 'unread'], '/api/v1/notifications/inbox', { unread_only: 'true', page_size: '5' });
  const audit = useApiQuery<ListResponse<AuditEvent>>(['audit', 'recent'], '/api/v1/audit/events', { page_size: '5' });
  // Requests this person can decide: the same list the card shows.
  const waiting = useWaiting();
  // Sessions the registers have closed: the "marked" count behind the
  // attendance KPI sub-line (the dashboard endpoint only returns totals).
  const sessionsMarked = useApiQuery<ListResponse<unknown>>(
    ['attendance', 'sessions', 'marked'],
    '/api/v1/attendance/sessions',
    { status: 'closed', page_size: '1' },
  );
  const schoolWide = canSeeSchoolWide(me);
  if (finance.isPending || attendance.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (finance.isError || attendance.isError)
    return (
      <DashboardError
        errors={[finance.error, attendance.error]}
        onRetry={() => {
          void finance.refetch();
          void attendance.refetch();
        }}
      />
    );
  const f = finance.data!;
  const a = attendance.data!;
  // CHANGES §4.3 item 4 and CHANGES-ui-polish §2 (Unit R): with no
  // marked records there is no rate, so the KPI says so instead of
  // reading 0.0%. The figure is the latest marked day, named when it
  // is not today, never the all-time average under a "today" label.
  const daily = a.daily ?? [];
  const latest = daily[daily.length - 1];
  const markedSessions = sessionsMarked.data?.pagination.total_items ?? 0;
  const approvalsCount = waiting.total;
  const alertsCount = alerts.data?.pagination.total_items ?? 0;
  const overdueCount = overdue.data?.pagination.total_items;
  const kpis: Kpi[] = [
    {
      testId: 'kpi-attendance-today',
      label: !latest || latest.date === todayIso() ? 'Attendance today' : `Attendance, ${formatDate(latest.date)}`,
      value: latest && latest.marked > 0 ? formatPercent(latest.present / latest.marked) : 'Not marked yet',
      chip: latest ? (latest.absent > 0 ? { text: `${formatCount(latest.absent)} absent`, tone: 'alert' } : { text: 'None absent', tone: 'good' }) : undefined,
      sub: `${formatCount(latest ? markedSessions : 0)} of ${formatCount(a.sessions)} sessions marked`,
      to: '/academics/attendance',
    },
    { testId: 'kpi-fee-collected', label: 'Fees still due', value: formatMoney(f.total_outstanding, f.currency), chip: f.total_overdue > 0 ? { text: `${formatMoney(f.total_overdue, f.currency)} overdue`, tone: 'alert' } : undefined, sub: `${formatMoney(f.total_collected, f.currency)} collected`, to: '/finance/invoices' },
    { testId: 'kpi-open-approvals', label: 'Open approvals', value: formatCount(approvalsCount), chip: approvalsCount > 0 ? { text: 'Needs a decision', tone: 'wait' } : { text: 'All clear', tone: 'good' }, sub: 'Admissions, fees and hostel', to: '/people/admissions' },
    { testId: 'kpi-active-alerts', label: 'Unread alerts', value: formatCount(alertsCount), chip: alertsCount > 0 ? { text: 'To read', tone: 'wait' } : { text: 'All clear', tone: 'good' }, sub: 'Notifications to you', to: '/messages/alerts' },
  ];
  return (
    <div style={stackStyle}>
      {!schoolWide ? <Quiet>School-wide totals are hidden for your role.</Quiet> : null}
      <KpiRow kpis={kpis} />
      <div className="bento"><WaitingCard /></div>
      <div className="bento">
        <StepDownChart testId="chart-collection" area="bento-wide" title="Fee collection" total={f.total_invoiced} currency={f.currency} steps={feeSteps(f)} />
        <CollectionGauge collected={f.total_collected} overdue={f.total_overdue} invoiced={f.total_invoiced} currency={f.currency} overdueCount={overdueCount} />
      </div>
      <div className="bento">
        <AttendanceTrend testId="chart-attendance" area="bento-wide" title="Attendance" days={daily} />
        <ClassBars testId="chart-classes" area="bento-side" classes={a.by_class ?? []} />
      </div>
      <div className="bento">
        <OverdueCard query={overdue} area="bento-side" />
        <MostAbsentCard rows={a.most_absent ?? []} area="bento-side" />
        <ShareBarsCard
          testId="chart-methods"
          area="bento-side"
          title="Collected by method"
          total={f.total_collected}
          chip={`${Math.round(f.collection_rate * 100)}% of invoiced`}
          currency={f.currency}
          to="/finance/payments"
          linkLabel="Open payments"
          parts={(f.collected_by_method ?? []).map((m) => ({ label: METHOD_LABELS[m.method] ?? prettyFilterValue(m.method), value: m.amount }))}
          emptyText="No payments recorded yet."
        />
      </div>
      <div className="bento">
        <DataCard testId="alert-queue" area="bento-half" title="Alerts" to="/messages/alerts" linkLabel="Open alerts">
          {alerts.isPending ? <Skeleton lines={2} /> : alerts.isError ? <ErrorState error={alerts.error} onRetry={() => alerts.refetch()} /> : (
            <RowList empty="No unread alerts." rows={alerts.data.data.map((n) => ({ id: n.id, title: n.title, sub: prettyFilterValue(n.category), to: '/messages/alerts', trailing: formatDate(n.created_at) }))} />
          )}
        </DataCard>
        <DataCard testId="recent-audit" area="bento-half" title="Recent activity" to="/admin/audit" linkLabel="Open the audit log">
          {audit.isPending ? <Skeleton lines={2} /> : audit.isError ? <ErrorState error={audit.error} onRetry={() => audit.refetch()} /> : (
            <RowList empty="No activity recorded yet." rows={audit.data.data.map((ev) => ({ id: ev.id, title: eventName(ev.action), sub: prettyFilterValue(ev.domain), to: '/admin/audit', trailing: formatDateTime(ev.occurred_at) }))} />
          )}
        </DataCard>
      </div>
    </div>
  );
}

const useOverdueInvoices = () =>
  useApiQuery<ListResponse<Invoice>>(['invoices', 'overdue', 'top'], '/api/v1/finance/invoices', { status: 'overdue', page_size: '4' });

/** Overdue invoices by name: the follow-up list behind the total. */
function OverdueCard({ query, area }: { query: ReturnType<typeof useOverdueInvoices>; area: string }) {
  const rows = query.data?.data ?? [];
  const name = useStudentNames(rows.map((r) => r.student_id));
  return (
    <DataCard testId="overdue-list" area={area} title="Overdue fees" to="/finance/invoices?status=overdue" linkLabel="Open overdue invoices">
      {query.isPending ? <Skeleton lines={4} /> : query.isError ? <ErrorState error={query.error} onRetry={() => query.refetch()} /> : (
        <RowList
          empty="Nothing is overdue."
          rows={rows.map((r) => ({ id: r.id, title: name(r.student_id), sub: dueLabel(r.due_date), to: `/finance/invoices/${r.id}`, trailing: formatMoney(r.outstanding_amount, r.currency) }))}
        />
      )}
    </DataCard>
  );
}

function MostAbsentCard({ rows, area }: { rows: NonNullable<AttendanceDashboard['most_absent']>; area: string }) {
  const top = rows.slice(0, 4);
  const name = useStudentNames(top.map((r) => r.student_id));
  return (
    <DataCard testId="most-absent" area={area} title="Most absent" to="/students" linkLabel="Open students">
      <RowList
        empty="No absences recorded."
        rows={top.map((r) => ({ id: r.student_id, title: name(r.student_id), sub: `Absent ${r.absent} of ${r.marked} days`, to: `/students/${r.student_id}`, trailing: `${Math.round((r.absent / r.marked) * 100)}%` }))}
      />
    </DataCard>
  );
}

function AccountantDashboard() {
  // The accountant preset holds no analytics.dashboard.read, so the
  // analytics finance dashboard 403s for accountants (verified
  // live). The reconciliation summary and the overdue list are the
  // endpoints accountants CAN read, so the dashboard is built on
  // those instead of the dashboard endpoint.
  const recon = useApiQuery<{
    total_collected: number;
    total_invoiced: number;
    total_outstanding: number;
    total_overdue: number;
    currency: string;
  }>(['finance', 'reconciliation'], '/api/v1/finance/reconciliation');
  const refunds = useApiQuery<ListResponse<Refund>>(['refunds', 'pending'], '/api/v1/finance/refunds', { status: 'requested', page_size: '5' });
  const overdue = useOverdueInvoices();
  const payments = useApiQuery<ListResponse<Payment>>(['payments', 'recent'], '/api/v1/finance/payments', { page_size: '4' });
  const payer = useStudentNames((payments.data?.data ?? []).map((p) => p.student_id));
  if (recon.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (recon.isError) return <DashboardError errors={[recon.error]} onRetry={() => void recon.refetch()} />;
  const f = recon.data!;
  const collectionRate = f.total_invoiced > 0 ? f.total_collected / f.total_invoiced : 0;
  const pendingRefunds = refunds.data?.pagination.total_items ?? 0;
  const overdueCount = overdue.data?.pagination.total_items ?? 0;
  const kpis: Kpi[] = [
    { testId: 'kpi-collected', label: 'Collected to date', value: formatMoney(f.total_collected, f.currency), sub: `${formatPercent(collectionRate)} of invoiced`, to: '/finance/payments' },
    { testId: 'kpi-outstanding', label: 'Still due', value: formatMoney(f.total_outstanding, f.currency), sub: 'Across all invoices', to: '/finance/invoices' },
    { testId: 'kpi-overdue-accounts', label: 'Overdue', value: formatMoney(f.total_overdue, f.currency), chip: overdueCount > 0 ? { text: `${formatCount(overdueCount)} ${overdueCount === 1 ? 'invoice' : 'invoices'}`, tone: 'alert' } : undefined, sub: 'Past the due date', to: '/finance/invoices?status=overdue' },
    { testId: 'kpi-pending-refunds', label: 'Pending refunds', value: formatCount(pendingRefunds), chip: pendingRefunds > 0 ? { text: 'Needs a decision', tone: 'wait' } : { text: 'All clear', tone: 'good' }, sub: 'Awaiting a decision', to: '/finance/refunds?status=requested' },
  ];
  return (
    <div style={stackStyle}>
      <KpiRow kpis={kpis} />
      <div className="bento"><WaitingCard /></div>
      <div className="bento">
        <StepDownChart testId="chart-aging" area="bento-wide" title="Fee collection" total={f.total_invoiced} currency={f.currency} steps={feeSteps(f)} />
        <CollectionGauge collected={f.total_collected} overdue={f.total_overdue} invoiced={f.total_invoiced} currency={f.currency} overdueCount={overdueCount} />
        <OverdueCard query={overdue} area="bento-half" />
        <DataCard testId="recent-payments" area="bento-half" title="Recent payments" to="/finance/payments" linkLabel="Open payments">
          {payments.isPending ? <Skeleton lines={4} /> : payments.isError ? <ErrorState error={payments.error} onRetry={() => payments.refetch()} /> : (
            <RowList
              empty="No payments recorded yet."
              rows={payments.data.data.map((p) => ({ id: p.id, title: payer(p.student_id), sub: `${METHOD_LABELS[p.method] ?? prettyFilterValue(p.method)}, ${formatDate(p.paid_at)}`, to: `/finance/invoices/${p.invoice_id}`, trailing: formatMoney(p.amount, p.currency) }))}
            />
          )}
        </DataCard>
      </div>
    </div>
  );
}

function TeacherDashboard() {
  const { me } = useAuth();
  const className = useClassNames();
  const subjectName = useSubjectNames();
  const today = new Date().getDay(); // JS 0=Sunday; contract 1=Monday..7=Sunday
  const dayOfWeek = today === 0 ? 7 : today;
  const todayStr = todayIso();
  // The teacher preset holds no analytics.dashboard.read, so the
  // academic analytics dashboard 403s for teachers (verified
  // live). The dashboard is therefore built ONLY from endpoints
  // the teacher preset can read, and no query gates the whole
  // page: a failed section degrades in place instead of failing
  // the dashboard. The timetable read accepts
  // academics.structure.read (backend gap 3, fixed with option
  // (i)), which the teacher preset holds, so the teacher's own
  // slots load; timetable writes still require
  // academics.timetable.manage.
  const classes = useApiQuery<ListResponse<TimetableSlot>>(
    ['timetable', 'mine', dayOfWeek],
    '/api/v1/timetable',
    { staff_user_id: me?.user.id, day_of_week: String(dayOfWeek), page_size: '20' },
  );
  const sessionsToday = useApiQuery<ListResponse<AttendanceSessionLite>>(
    ['attendance', 'sessions', 'today', todayStr],
    '/api/v1/attendance/sessions',
    { date: todayStr, page_size: '50' },
  );
  const marksDue = useApiQuery<ListResponse<unknown>>(
    ['assessments', 'marks-open'],
    '/api/v1/assessment/assessments',
    { status: 'marks_open', page_size: '1' },
  );
  const unread = useApiQuery<ListResponse<NotificationItem>>(['inbox', 'unread'], '/api/v1/notifications/inbox', { unread_only: 'true', page_size: '1' });
  const structures = useApiQuery<ListResponse<AcademicStructureLite>>(
    ['structures', 'heatmap'],
    '/api/v1/academics/structures',
    { page_size: '20' },
  );
  const sessionsRecent = useApiQuery<ListResponse<AttendanceSessionLite>>(
    ['attendance', 'sessions', 'recent'],
    '/api/v1/attendance/sessions',
    { page_size: '100' },
  );
  const kpiPending = classes.isPending || sessionsToday.isPending || marksDue.isPending || unread.isPending;
  const kpiErrors = [sessionsToday.error, marksDue.error, unread.error].filter((e) => e);
  if (kpiPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (kpiErrors.length > 0) {
    return (
      <ErrorState
        error={kpiErrors[0]}
        onRetry={() => {
          void sessionsToday.refetch();
          void marksDue.refetch();
          void unread.refetch();
        }}
      />
    );
  }
  const classCount = classes.isError ? null : classes.data?.pagination.total_items;
  // Unmarked means a session scheduled for today that is not yet
  // closed: scheduled and open sessions still need marking.
  const unmarked = (sessionsToday.data?.data ?? []).filter((s) => s.status !== 'closed').length;
  const marksDueCount = marksDue.data?.pagination.total_items ?? 0;
  const kpis: Kpi[] = [
    { testId: 'kpi-my-classes-today', label: 'My classes today', value: classCount === null || classCount === undefined ? '—' : formatCount(classCount), sub: classes.isError ? 'The timetable could not be loaded' : 'On your timetable', to: '/academics/timetable' },
    { testId: 'kpi-attendance-unmarked', label: 'Attendance to mark', value: formatCount(unmarked), chip: unmarked > 0 ? { text: 'Mark today', tone: 'wait' } : { text: 'All clear', tone: 'good' }, sub: 'Sessions still open today', to: '/academics/attendance' },
    { testId: 'kpi-marks-due', label: 'Marks to enter', value: formatCount(marksDueCount), chip: marksDueCount > 0 ? { text: 'Waiting', tone: 'wait' } : { text: 'All clear', tone: 'good' }, sub: 'Assessments open for marks', to: '/academics/assessments?status=marks_open' },
    { testId: 'kpi-messages', label: 'Messages', value: formatCount(unread.data?.pagination.total_items ?? 0), sub: 'Unread notifications', to: '/messages' },
  ];
  return (
    <div style={stackStyle}>
      <KpiRow kpis={kpis} />
      <DataCard testId="today-timetable" title="Today's timetable" to="/academics/timetable" linkLabel="Open the timetable">
        {classes.isPending ? (
          <Skeleton lines={2} />
        ) : classes.isError ? (
          <div>
            <Quiet>The timetable could not be loaded. Try again, or ask an administrator if it keeps failing.</Quiet>
            {classes.error instanceof ApiError && classes.error.correlationId ? (
              <p style={{ color: 'var(--color-textTextMuted)', fontSize: 'var(--text-caption-size)' }}>
                Reference: <span className="tabular">{classes.error.correlationId}</span>
              </p>
            ) : null}
            <button type="button" data-testid="timetable-retry" onClick={() => classes.refetch()} style={{ ...buttonStyle, marginTop: 'var(--spacing-md)' }}>
              Try again
            </button>
          </div>
        ) : (
          <RowList
            empty="No classes scheduled for today."
            rows={[...classes.data.data]
              .sort((x, y) => x.starts_at.localeCompare(y.starts_at))
              .map((s) => ({ id: s.id, title: subjectName(s.subject_id), sub: `${className(s.structure_id)}, ${s.room || 'no room set'}`, to: '/academics/attendance', trailing: `${s.starts_at} to ${s.ends_at}` }))}
          />
        )}
      </DataCard>
      <AttendanceHeatmap structures={structures} sessions={sessionsRecent} />
    </div>
  );
}

// Class attendance heatmap: one row per class the teacher can
// read (academics.structure.read), one column per day for the
// last five days, each cell the attendance-session status for
// that class on that day. Built from the sessions list the
// teacher preset can read (attendance.mark); a class with no
// session on a day shows a dash, not a fabricated figure.
function AttendanceHeatmap({
  structures,
  sessions,
}: {
  structures: UseQueryResult<ListResponse<AcademicStructureLite>>;
  sessions: UseQueryResult<ListResponse<AttendanceSessionLite>>;
}) {
  const days: { iso: string; label: string }[] = [];
  for (let i = 4; i >= 0; i -= 1) {
    const d = new Date();
    d.setDate(d.getDate() - i);
    days.push({ iso: isoDay(d), label: d.toLocaleDateString('en-IN', { weekday: 'short', day: 'numeric', month: 'short' }) });
  }
  // A grade that holds sections is marked section by section, never itself.
  const rows = structures.data?.data ?? [];
  const classes = rows.filter((c) => !rows.some((x) => x.parent_id === c.id));
  const byClassDay = new Map<string, string>();
  for (const s of sessions.data?.data ?? []) byClassDay.set(`${s.structure_id}|${s.date}`, s.status);
  const cell = (structureId: string, date: string) => {
    const status = byClassDay.get(`${structureId}|${date}`);
    if (!status) return <span style={{ color: 'var(--color-textTextMuted)' }}>—</span>;
    return <StatusPill status={status === 'closed' ? 'Marked' : 'Not marked'} />;
  };
  return (
    <DataCard testId="attendance-heatmap" title="Class attendance heatmap" to="/academics/attendance" linkLabel="Open attendance">
      {structures.isPending || sessions.isPending ? (
        <Skeleton lines={3} />
      ) : structures.isError || sessions.isError ? (
        <ErrorState
          error={structures.error ?? sessions.error}
          onRetry={() => {
            void structures.refetch();
            void sessions.refetch();
          }}
        />
      ) : (structures.data?.data.length ?? 0) === 0 ? (
        <EmptyState
          title="No classes yet"
          body="Classes appear here once the academic year is set up."
          action={<Link to="/academics/classes">Open classes ›</Link>}
        />
      ) : (sessions.data?.data.length ?? 0) === 0 ? (
        <EmptyState
          title="No attendance sessions yet"
          body="Sessions appear here once classes are marked."
          action={<Link to="/academics/attendance">Mark attendance ›</Link>}
        />
      ) : (
        <div className="table-scroll">
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr>
                {['Class', ...days.map((d) => d.label)].map((h) => <th key={h} scope="col" style={tableHeadStyle}>{h}</th>)}
              </tr>
            </thead>
            <tbody>
              {classes.map((c) => (
                <tr key={c.id} data-testid="table-row">
                  <td style={tableCellStyle}>{c.name}</td>
                  {days.map((d) => <td key={d.iso} style={tableCellStyle}>{cell(c.id, d.iso)}</td>)}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </DataCard>
  );
}

interface AttendanceSessionLite {
  id: string;
  date: string;
  status: string;
  structure_id: string;
}

interface AcademicStructureLite {
  id: string;
  name: string;
  code?: string;
  level?: string;
  parent_id?: string | null;
}

/** For jobs with one or two screens: those screens, one tap away. */
function StaffHome() {
  const { me } = useAuth();
  const groups = visibleNavGroups(me).filter((g) => g.label !== 'Overview');
  if (groups.length === 0) return <Quiet>Your role has no screens yet. Ask an administrator if you expected some.</Quiet>;
  return (
    <div className="bento" data-testid="staff-home">
      {groups.map((g) => (
        <DataCard key={g.label} title={g.label} area="bento-half">
          <RowList empty="" rows={g.items.map((i) => ({ id: i.testId, title: i.label, sub: ITEM_DESCRIPTIONS[i.testId] ?? '', to: i.to }))} />
        </DataCard>
      ))}
    </div>
  );
}

function FamilyDashboard() {
  // A student signs in to the same screen, about themselves.
  const whose = sessionRoleNames(useAuth().me).some((r) => r.includes('student')) ? 'Your' : 'Your child’s';
  // Scoped to the parent's own children only: the students list the
  // server returns for this session is already family-scoped.
  const students = useApiQuery<ListResponse<Student>>(['students', 'mine'], '/api/v1/students', { page_size: '5' });
  const childId = students.data?.data[0]?.id;
  const attendance = useApiQuery<AttendanceSummary>(
    ['attendance', 'summary', childId],
    '/api/v1/attendance/summary',
    { student_id: childId, from: `${todayIso().slice(0, 8)}01`, to: todayIso() },
    childId !== undefined,
  );
  const invoices = useApiQuery<ListResponse<Invoice>>(['student', childId, 'invoices'], '/api/v1/finance/invoices', { student_id: childId, page_size: '50' }, childId !== undefined);
  const unread = useApiQuery<ListResponse<NotificationItem>>(['inbox', 'unread'], '/api/v1/notifications/inbox', { unread_only: 'true', page_size: '1' });
  if (students.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (students.isError) return <DashboardError errors={[students.error]} onRetry={() => void students.refetch()} />;
  const child = students.data!.data[0];
  if (!child) {
    return (
      <p style={{ color: 'var(--color-textTextSecondary)' }}>
        No student is linked to your account yet. Ask the school office to link your child to your login.
      </p>
    );
  }
  const att = attendance.data;
  const unreadCount = unread.data?.pagination.total_items ?? 0;
  const bills = invoices.data?.data ?? [];
  const due = bills.reduce((n, i) => n + i.outstanding_amount, 0);
  const overdueBills = bills.filter((i) => i.status === 'overdue').length;
  const kpis: Kpi[] = [
    // CHANGES §4.3 item 4, same rule as the principal KPI: with
    // zero sessions there is no rate to show.
    { testId: 'kpi-my-attendance', label: 'Attendance this month', value: att ? (att.total_sessions === 0 ? 'No sessions marked yet' : formatPercent(att.attendance_percentage / 100)) : '—', chip: att && att.absent > 0 ? { text: `${att.absent} absent`, tone: 'alert' } : undefined, sub: child.first_name, to: `/academics/attendance?student_id=${child.id}` },
    { testId: 'kpi-my-fees', label: 'Fees to pay', value: invoices.data ? formatMoney(due, bills[0]?.currency) : '—', chip: overdueBills > 0 ? { text: `${overdueBills} overdue`, tone: 'alert' } : undefined, sub: `${whose} invoices`, to: `/finance/invoices?student_id=${child.id}` },
    { testId: 'kpi-my-timetable', label: 'Timetable', value: 'Today', sub: `${whose} classes`, to: '/academics/timetable' },
    { testId: 'kpi-my-messages', label: 'Messages', value: formatCount(unreadCount), chip: unreadCount > 0 ? { text: 'To read', tone: 'wait' } : undefined, sub: 'Unread', to: '/messages' },
  ];
  return (
    <div style={stackStyle}>
      <KpiRow kpis={kpis} />
      <div className="bento">
        <DataCard title={`${child.first_name}’s attendance`} area="bento-half" to={`/academics/attendance?student_id=${child.id}`} linkLabel="Open attendance">
          {attendance.isPending ? <Skeleton lines={2} /> : attendance.isError ? <ErrorState error={attendance.error} onRetry={() => attendance.refetch()} /> : attendance.data.total_sessions === 0 ? <Quiet>No sessions marked this month.</Quiet> : (
            <TickBar segments={attendanceParts(attendance.data)} total={attendance.data.total_sessions} />
          )}
        </DataCard>
        <DataCard title="Fees" area="bento-half" to={`/finance/invoices?student_id=${child.id}`} linkLabel="Open invoices">
          {invoices.isPending ? <Skeleton lines={2} /> : invoices.isError ? <ErrorState error={invoices.error} onRetry={() => invoices.refetch()} /> : (
            <RowList empty="No invoices yet." rows={bills.slice(0, 4).map((i) => ({ id: i.id, title: i.invoice_number, sub: i.outstanding_amount > 0 ? dueLabel(i.due_date) : 'Nothing to pay', to: `/finance/invoices/${i.id}`, trailing: <StatusPill status={i.status} /> }))} />
          )}
        </DataCard>
        <FamilyHostelCard />
      </div>
      <Quiet>
        Viewing <Link to={`/students/${child.id}`}>{child.first_name} {child.last_name}</Link> (admission {child.admission_number}).
        {students.data!.pagination.total_items > 1 ? ` ${students.data!.pagination.total_items} children linked.` : ''}
      </Quiet>
    </div>
  );
}
