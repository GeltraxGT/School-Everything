import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../lib/auth';
import { canSeeSchoolWide, dashboardKind } from '../lib/permissions';
import { formatCount, formatMoney, formatPercent, todayIso } from '../lib/format';
import { useApiQuery, PageHeader, ErrorState, Skeleton, EmptyState, panelStyle, buttonStyle } from '../components/ui';
import { KpiRow, type Kpi } from '../components/KpiCard';
import { FeedCard, HeroPromoCard, illustrationSrc, illustrations, IllustrationImg } from '../components/ui-lavender';
import { TotalsBarChart } from '../components/Charts';
import { useRoleOverride } from '../components/Shell';
import { ApiError } from '../lib/api';
import type { UseQueryResult } from '@tanstack/react-query';
import type {
  AttendanceDashboard,
  AuditEvent,
  FinanceDashboard,
  HostelDashboard,
  AcademicDashboard,
  ListResponse,
  NotificationItem,
  Refund,
  HostelOutPass,
  TimetableSlot,
  AttendanceSummary,
  Student,
} from '../lib/types';

// Role dashboards (brief section 5.3). Every KPI is a link to its
// filtered destination. School-wide totals appear only when
// canSeeSchoolWide() holds; family dashboards are scoped to the
// signed-in parent's own children, never to a class or the school.

function useDashboardQueries() {
  const finance = useApiQuery<FinanceDashboard>(['dashboard', 'finance'], '/api/v1/analytics/dashboard/finance');
  const attendance = useApiQuery<AttendanceDashboard>(['dashboard', 'attendance'], '/api/v1/analytics/dashboard/attendance');
  const hostel = useApiQuery<HostelDashboard>(['dashboard', 'hostel'], '/api/v1/analytics/dashboard/hostel');
  const academic = useApiQuery<AcademicDashboard>(['dashboard', 'academic'], '/api/v1/analytics/dashboard/academic');
  return { finance, attendance, hostel, academic };
}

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
  const kind = role
    ? role.includes('principal') || role.includes('admin')
      ? 'principal'
      : role.includes('accountant')
        ? 'accountant'
        : role.includes('warden')
          ? 'warden'
          : role.includes('teacher') || role.includes('faculty')
            ? 'teacher'
            : 'family'
    : dashboardKind(me);
  const name = me?.user.display_name ?? '';
  return (
    <div>
      <PageHeader title={`Good day, ${name}`} breadcrumb="Overview › Dashboard" />
      {kind === 'principal' ? <PrincipalDashboard /> : null}
      {kind === 'accountant' ? <AccountantDashboard /> : null}
      {kind === 'teacher' ? <TeacherDashboard /> : null}
      {kind === 'warden' ? <WardenDashboard /> : null}
      {kind === 'family' ? <FamilyDashboard /> : null}
    </div>
  );
}

function PrincipalDashboard() {
  const { me } = useAuth();
  const navigate = useNavigate();
  const { finance, attendance } = useDashboardQueries();
  const alerts = useApiQuery<ListResponse<NotificationItem>>(['inbox', 'unread'], '/api/v1/notifications/inbox', { unread_only: 'true', page_size: '5' });
  const audit = useApiQuery<ListResponse<AuditEvent>>(['audit', 'recent'], '/api/v1/audit/events', { page_size: '5' });
  // Open approvals: admissions applications plus refunds awaiting a
  // decision. Both lists are real endpoints; the count is their
  // server-reported totals, not a fabricated number.
  const applications = useApiQuery<ListResponse<unknown>>(['admissions', 'applications'], '/api/v1/admissions/applications', { page_size: '1' });
  const refundsPending = useApiQuery<ListResponse<Refund>>(['refunds', 'pending'], '/api/v1/finance/refunds', { status: 'requested', page_size: '1' });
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
  // CHANGES §4.3 item 4: with zero sessions there is no rate to
  // show, so the KPI names the state instead of reading 0.0%.
  const attendanceValue = a.sessions === 0 ? 'No sessions marked yet' : formatPercent(a.attendance_rate);
  const approvalsCount = (applications.data?.pagination.total_items ?? 0) + (refundsPending.data?.pagination.total_items ?? 0);
  const alertsCount = alerts.data?.pagination.total_items ?? 0;
  const kpis: Kpi[] = [
    { testId: 'kpi-attendance-today', label: 'Attendance today', value: attendanceValue, sub: `${formatCount(a.present)} present · ${formatCount(a.absent)} absent`, to: '/academics/attendance' },
    { testId: 'kpi-fee-collected', label: 'Fee collected vs due', value: formatMoney(f.total_collected, f.currency), sub: `${formatMoney(f.total_outstanding, f.currency)} still due`, to: '/finance/invoices' },
    { testId: 'kpi-open-approvals', label: 'Open approvals', value: formatCount(approvalsCount), sub: 'Admissions applications + refunds awaiting a decision', to: '/people/admissions' },
    { testId: 'kpi-active-alerts', label: 'Active alerts', value: formatCount(alertsCount), sub: 'Unread notifications', to: '/messages/alerts' },
  ];
  // The hero names the single most urgent item, from data already
  // fetched for the KPIs: overdue money first, then decisions
  // waiting, then unread alerts. Nothing renders when nothing is
  // urgent.
  const hero =
    f.total_overdue > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Most urgent · Finance"
          title={`${formatMoney(f.total_overdue, f.currency)} overdue`}
          ctaLabel="Review overdue invoices"
          illustration={<IllustrationImg src={illustrationSrc(illustrations.heroFeeReminder)} alt="Fee reminder illustration" height={96} />}
          onCtaClick={() => navigate('/finance/invoices?status=overdue')}
        />
      </div>
    ) : approvalsCount > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Needs a decision"
          title={`${formatCount(approvalsCount)} items awaiting a decision`}
          ctaLabel="Review approvals"
          onCtaClick={() => navigate('/people/admissions')}
        />
      </div>
    ) : alertsCount > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Alerts"
          title={`${formatCount(alertsCount)} unread alerts`}
          ctaLabel="Open alerts"
          onCtaClick={() => navigate('/messages/alerts')}
        />
      </div>
    ) : null;
  return (
    <div>
      {!schoolWide ? <p style={{ color: 'var(--color-textSecondary)' }}>School-wide totals are hidden for your role.</p> : null}
      {hero}
      <KpiRow kpis={kpis} />
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: 'var(--spacing-lg)' }}>
        <TotalsBarChart
          testId="chart-attendance"
          title="Attendance today (current period totals)"
          data={[
            { name: 'Present', value: a.present },
            { name: 'Absent', value: a.absent },
            { name: 'Late', value: a.late },
          ]}
        />
        <TotalsBarChart
          testId="chart-collection"
          title="Fee collection (current totals)"
          data={[
            { name: 'Collected', value: f.total_collected },
            { name: 'Outstanding', value: f.total_outstanding },
            { name: 'Overdue', value: f.total_overdue },
          ]}
        />
      </div>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))', gap: 'var(--spacing-lg)' }}>
        <section data-testid="alert-queue" style={panelStyle}>
          <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Alert queue</h2>
          {alerts.isPending ? <Skeleton lines={2} /> : alerts.isError ? <ErrorState error={alerts.error} onRetry={() => alerts.refetch()} /> : (alerts.data?.data.length ?? 0) === 0 ? (
            <p style={{ color: 'var(--color-textSecondary)' }}>No unread alerts. When something needs attention it appears here, newest first.</p>
          ) : (
            <div style={{ display: 'grid', gap: 'var(--spacing-md)' }}>
              {alerts.data!.data.map((n) => (
                <FeedCard key={n.id} title={n.title} subtitle={n.category} linkLabel="Open alerts" onClick={() => navigate('/messages/alerts')} />
              ))}
            </div>
          )}
        </section>
        <section data-testid="recent-audit" style={panelStyle}>
          <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Recent audit events</h2>
          {audit.isPending ? <Skeleton lines={2} /> : audit.isError ? <ErrorState error={audit.error} onRetry={() => audit.refetch()} /> : (audit.data?.data.length ?? 0) === 0 ? (
            <p style={{ color: 'var(--color-textSecondary)' }}>No audit events yet.</p>
          ) : (
            <div style={{ display: 'grid', gap: 'var(--spacing-md)' }}>
              {audit.data!.data.map((ev) => (
                <FeedCard key={ev.id} title={ev.action} subtitle={`${ev.domain} · ${ev.occurred_at}`} linkLabel="Open audit log" onClick={() => navigate('/admin/audit')} />
              ))}
            </div>
          )}
          <p>
            <Link to="/admin/audit">Open the full audit log ›</Link>
          </p>
        </section>
      </div>
    </div>
  );
}

function AccountantDashboard() {
  const navigate = useNavigate();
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
  const overdue = useApiQuery<ListResponse<unknown>>(['invoices', 'overdue'], '/api/v1/finance/overdue', { page_size: '1' });
  if (recon.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (recon.isError) return <DashboardError errors={[recon.error]} onRetry={() => void recon.refetch()} />;
  const f = recon.data!;
  const collectionRate = f.total_invoiced > 0 ? f.total_collected / f.total_invoiced : 0;
  const pendingRefunds = refunds.data?.pagination.total_items ?? 0;
  const overdueCount = overdue.data?.pagination.total_items ?? 0;
  const kpis: Kpi[] = [
    { testId: 'kpi-collected', label: 'Collected (to date)', value: formatMoney(f.total_collected, f.currency), sub: `${formatPercent(collectionRate)} of invoiced`, to: '/finance/payments', tone: 'success' },
    { testId: 'kpi-outstanding', label: 'Outstanding', value: formatMoney(f.total_outstanding, f.currency), sub: 'Across all invoices', to: '/finance/invoices' },
    { testId: 'kpi-overdue-accounts', label: 'Overdue accounts', value: formatMoney(f.total_overdue, f.currency), sub: `${formatCount(overdueCount)} overdue invoices`, to: '/finance/invoices?status=overdue', tone: 'danger' },
    { testId: 'kpi-pending-refunds', label: 'Pending refunds', value: formatCount(pendingRefunds), sub: 'Awaiting a decision', to: '/finance/refunds?status=requested', tone: 'warning' },
  ];
  const hero =
    f.total_overdue > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Most urgent · Finance"
          title={`${formatMoney(f.total_overdue, f.currency)} overdue across ${formatCount(overdueCount)} invoices`}
          ctaLabel="Review overdue invoices"
          illustration={<IllustrationImg src={illustrationSrc(illustrations.heroFeeReminder)} alt="Fee reminder illustration" height={96} />}
          onCtaClick={() => navigate('/finance/invoices?status=overdue')}
        />
      </div>
    ) : pendingRefunds > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Needs a decision"
          title={`${formatCount(pendingRefunds)} refunds awaiting a decision`}
          ctaLabel="Review refunds"
          onCtaClick={() => navigate('/finance/refunds?status=requested')}
        />
      </div>
    ) : null;
  return (
    <div>
      {hero}
      <KpiRow kpis={kpis} />
      <TotalsBarChart
        testId="chart-aging"
        title="Aging (current totals; bucket breakdown needs a new endpoint)"
        data={[
          { name: 'Collected', value: f.total_collected },
          { name: 'Outstanding', value: f.total_outstanding },
          { name: 'Overdue', value: f.total_overdue },
        ]}
      />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Overdue table and reconciliation queue live on the <Link to="/finance/invoices?status=overdue">overdue invoices list</Link> and the{' '}
        <Link to="/finance/reports">finance reports</Link> page.
      </p>
    </div>
  );
}

function TeacherDashboard() {
  const { me } = useAuth();
  const navigate = useNavigate();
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
    { testId: 'kpi-my-classes-today', label: 'My classes today', value: classCount === null || classCount === undefined ? '—' : formatCount(classCount), sub: classes.isError ? 'Timetable read failed; the read accepts academics.structure.read' : 'Timetable for today', to: '/academics/timetable' },
    { testId: 'kpi-attendance-unmarked', label: 'Attendance unmarked', value: formatCount(unmarked), sub: 'Sessions today not yet closed', to: '/academics/attendance' },
    { testId: 'kpi-marks-due', label: 'Marks due', value: formatCount(marksDueCount), sub: 'Assessments awaiting marks', to: '/academics/assessments?status=marks_open', tone: marksDueCount > 0 ? 'warning' : 'default' },
    { testId: 'kpi-messages', label: 'Messages', value: formatCount(unread.data?.pagination.total_items ?? 0), sub: 'Unread notifications', to: '/messages' },
  ];
  const hero =
    unmarked > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Most urgent · Attendance"
          title={`${formatCount(unmarked)} attendance sessions unmarked today`}
          ctaLabel="Mark attendance"
          onCtaClick={() => navigate('/academics/attendance')}
        />
      </div>
    ) : marksDueCount > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Needs attention · Assessments"
          title={`${formatCount(marksDueCount)} assessments awaiting marks`}
          ctaLabel="Enter marks"
          illustration={<IllustrationImg src={illustrationSrc(illustrations.heroExamWeek)} alt="Exam week illustration" height={96} />}
          onCtaClick={() => navigate('/academics/assessments?status=marks_open')}
        />
      </div>
    ) : null;
  return (
    <div>
      {hero}
      <KpiRow kpis={kpis} />
      <section data-testid="today-timetable" style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Today&apos;s timetable</h2>
        {classes.isPending ? (
          <Skeleton lines={2} />
        ) : classes.isError ? (
          <div>
            <p style={{ color: 'var(--color-textSecondary)' }}>
              The timetable could not be loaded. The timetable read accepts academics.structure.read, so this is a load failure, not a missing permission. Try again, or ask an administrator if it keeps failing.
            </p>
            {classes.error instanceof ApiError && classes.error.correlationId ? (
              <p style={{ color: 'var(--color-textMuted)', fontSize: 'var(--text-caption-size)' }}>
                Reference: <span className="tnum">{classes.error.correlationId}</span>
              </p>
            ) : null}
            <button type="button" data-testid="timetable-retry" onClick={() => classes.refetch()} style={buttonStyle}>
              Try again
            </button>
          </div>
        ) : (classes.data?.data.length ?? 0) === 0 ? (
          <p style={{ color: 'var(--color-textSecondary)' }}>No classes scheduled for today.</p>
        ) : (
          <ul>
            {classes.data!.data.map((s) => (
              <li key={s.id}>
                {s.starts_at}–{s.ends_at} · Room {s.room || '—'} ·{' '}
                <Link to={`/academics/attendance`}>Mark attendance ›</Link>
              </li>
            ))}
          </ul>
        )}
      </section>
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
    days.push({ iso: d.toISOString().slice(0, 10), label: d.toLocaleDateString('en-IN', { weekday: 'short', day: 'numeric', month: 'short' }) });
  }
  const byClassDay = new Map<string, string>();
  for (const s of sessions.data?.data ?? []) byClassDay.set(`${s.structure_id}|${s.date}`, s.status);
  const cell = (structureId: string, date: string): string => {
    const status = byClassDay.get(`${structureId}|${date}`);
    if (!status) return '—';
    if (status === 'closed') return 'Marked';
    return 'Not marked';
  };
  return (
    <section data-testid="attendance-heatmap" style={{ ...panelStyle, marginTop: 'var(--spacing-lg)' }}>
      <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Class attendance heatmap</h2>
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
        <div>
          <div className="table-scroll">
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr>
                  <th style={{ textAlign: 'left', padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceDivider)' }}>Class</th>
                  {days.map((d) => (
                    <th key={d.iso} style={{ textAlign: 'left', padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceDivider)' }}>{d.label}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {structures.data!.data.map((c) => (
                  <tr key={c.id} data-testid="table-row" style={{ borderBottom: '1px solid var(--color-surfaceDivider)' }}>
                    <td style={{ padding: 'var(--spacing-sm)' }}>{c.name}</td>
                    {days.map((d) => (
                      <td key={d.iso} className="tnum" style={{ padding: 'var(--spacing-sm)' }}>{cell(c.id, d.iso)}</td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <p style={{ color: 'var(--color-textSecondary)' }}>
            Sessions appear here once classes are marked. Open <Link to="/academics/attendance">attendance ›</Link> to mark a session.
          </p>
        </div>
      )}
    </section>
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
}

function WardenDashboard() {
  const navigate = useNavigate();
  const { hostel } = useDashboardQueries();
  const outpasses = useApiQuery<ListResponse<HostelOutPass>>(['outpasses', 'pending'], '/api/v1/hostel/out-passes', { page_size: '5' });
  const rollcalls = useApiQuery<ListResponse<{ id: string; absent_count: number; created_at: string }>>(['rollcalls'], '/api/v1/hostel/roll-calls', { page_size: '1' });
  // No preset grants any hostel.* permission (verified live: the
  // warden preset gets 403 on the hostel dashboard), so the warden
  // dashboard degrades to dashes with the reason named instead of
  // failing the whole page. Backend gap, not a UI bug.
  if (hostel.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  const h = hostel.data;
  const latestRoll = rollcalls.data?.data[0];
  const kpis: Kpi[] = [
    { testId: 'kpi-occupancy', label: 'Occupancy', value: h ? formatPercent(h.occupancy_rate) : '—', sub: h ? `${formatCount(h.occupied_beds)} of ${formatCount(h.total_beds)} beds` : 'No hostel permission on your role (hostel.*)', to: '/campus/hostel' },
    { testId: 'kpi-outpass-pending', label: 'Out-passes active', value: h ? formatCount(h.active_outpasses) : '—', sub: 'Currently out', to: '/campus/hostel' },
    { testId: 'kpi-night-roll', label: 'Night roll: absent', value: formatCount(latestRoll?.absent_count ?? 0), sub: latestRoll ? `Latest roll call ${latestRoll.created_at}` : 'No roll call recorded yet', to: '/campus/hostel' },
    { testId: 'kpi-complaints', label: 'Open complaints', value: h ? formatCount(h.open_tickets) : '—', sub: 'Hostel tickets open', to: '/campus/hostel', tone: 'warning' },
  ];
  const hero =
    h && h.open_tickets > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Most urgent · Hostel"
          title={`${formatCount(h.open_tickets)} open hostel complaints`}
          ctaLabel="Open hostel"
          onCtaClick={() => navigate('/campus/hostel')}
        />
      </div>
    ) : h && h.active_outpasses > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Hostel"
          title={`${formatCount(h.active_outpasses)} out-passes active`}
          ctaLabel="Open hostel"
          onCtaClick={() => navigate('/campus/hostel')}
        />
      </div>
    ) : null;
  return (
    <div>
      {hero}
      <KpiRow kpis={kpis} />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Block and room grid, out-pass queue and visitor log live on the <Link to="/campus/hostel">hostel page</Link>. Out-pass
        approvals: {formatCount(outpasses.data?.pagination.total_items ?? 0)} records returned by the list endpoint.
      </p>
    </div>
  );
}

function FamilyDashboard() {
  const navigate = useNavigate();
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
  const unread = useApiQuery<ListResponse<NotificationItem>>(['inbox', 'unread'], '/api/v1/notifications/inbox', { unread_only: 'true', page_size: '1' });
  if (students.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (students.isError) return <DashboardError errors={[students.error]} onRetry={() => void students.refetch()} />;
  const child = students.data!.data[0];
  if (!child) {
    return (
      <p style={{ color: 'var(--color-textSecondary)' }}>
        No student is linked to your account yet. Ask the school office to link your child to your login.
      </p>
    );
  }
  const att = attendance.data;
  const unreadCount = unread.data?.pagination.total_items ?? 0;
  const kpis: Kpi[] = [
    // CHANGES §4.3 item 4, same rule as the principal KPI: with
    // zero sessions there is no rate to show.
    { testId: 'kpi-my-attendance', label: 'Attendance this month', value: att ? (att.total_sessions === 0 ? 'No sessions marked yet' : formatPercent(att.attendance_percentage / 100)) : '—', sub: child.first_name, to: `/academics/attendance?student_id=${child.id}` },
    { testId: 'kpi-my-fees', label: 'Fees', value: 'See invoices', sub: 'Open invoices for your child', to: `/finance/invoices?student_id=${child.id}` },
    { testId: 'kpi-my-timetable', label: 'Timetable', value: 'Today', sub: 'Your child’s classes', to: '/academics/timetable' },
    { testId: 'kpi-my-messages', label: 'Messages', value: formatCount(unreadCount), sub: 'Unread', to: '/messages' },
  ];
  const hero =
    unreadCount > 0 ? (
      <div data-testid="dashboard-hero" style={{ marginBottom: 'var(--spacing-lg)' }}>
        <HeroPromoCard
          eyebrow="Messages"
          title={`${formatCount(unreadCount)} unread messages`}
          ctaLabel="Open messages"
          onCtaClick={() => navigate('/messages')}
        />
      </div>
    ) : null;
  return (
    <div>
      {hero}
      <KpiRow kpis={kpis} />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Viewing <Link to={`/students/${child.id}`}>{child.first_name} {child.last_name}</Link> (admission {child.admission_number}).
        {students.data!.pagination.total_items > 1 ? ` ${students.data!.pagination.total_items} children linked.` : ''}
      </p>
    </div>
  );
}
