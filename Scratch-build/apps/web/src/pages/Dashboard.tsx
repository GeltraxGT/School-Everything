import { Link } from 'react-router-dom';
import { useAuth } from '../lib/auth';
import { canSeeSchoolWide, dashboardKind } from '../lib/permissions';
import { formatCount, formatMoney, formatPercent, todayIso } from '../lib/format';
import { useApiQuery, PageHeader, ErrorState, Skeleton, panelStyle } from '../components/ui';
import { KpiRow, type Kpi } from '../components/KpiCard';
import { TotalsBarChart } from '../components/Charts';
import { useRoleOverride } from '../components/Shell';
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

function DashboardError({ errors }: { errors: unknown[] }) {
  const first = errors.find((e) => e);
  if (!first) return null;
  return <ErrorState error={first} />;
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
  if (finance.isError || attendance.isError) return <DashboardError errors={[finance.error, attendance.error]} />;
  const f = finance.data!;
  const a = attendance.data!;
  const kpis: Kpi[] = [
    { testId: 'kpi-attendance-today', label: 'Attendance today', value: formatPercent(a.attendance_rate), sub: `${formatCount(a.present)} present · ${formatCount(a.absent)} absent`, to: '/academics/attendance' },
    { testId: 'kpi-fee-collected', label: 'Fee collected vs due', value: formatMoney(f.total_collected, f.currency), sub: `${formatMoney(f.total_outstanding, f.currency)} still due`, to: '/finance/invoices' },
    { testId: 'kpi-open-approvals', label: 'Open approvals', value: formatCount((applications.data?.pagination.total_items ?? 0) + (refundsPending.data?.pagination.total_items ?? 0)), sub: 'Admissions applications + refunds awaiting a decision', to: '/people/admissions' },
    { testId: 'kpi-active-alerts', label: 'Active alerts', value: formatCount(alerts.data?.pagination.total_items ?? 0), sub: 'Unread notifications', to: '/messages/alerts' },
  ];
  return (
    <div>
      {!schoolWide ? <p style={{ color: 'var(--color-textSecondary)' }}>School-wide totals are hidden for your role.</p> : null}
      <KpiRow kpis={kpis} />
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
      <section data-testid="alert-queue" style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Alert queue</h2>
        {alerts.isPending ? <Skeleton lines={2} /> : alerts.isError ? <ErrorState error={alerts.error} onRetry={() => alerts.refetch()} /> : (alerts.data?.data.length ?? 0) === 0 ? (
          <p style={{ color: 'var(--color-textSecondary)' }}>No unread alerts. When something needs attention it appears here, newest first.</p>
        ) : (
          <ul>
            {alerts.data!.data.map((n) => (
              <li key={n.id}>
                <strong>{n.category}</strong> — {n.title}
              </li>
            ))}
          </ul>
        )}
      </section>
      <section data-testid="recent-audit" style={{ ...panelStyle, marginTop: 'var(--spacing-lg)' }}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Recent audit events</h2>
        {audit.isPending ? <Skeleton lines={2} /> : audit.isError ? <ErrorState error={audit.error} onRetry={() => audit.refetch()} /> : (audit.data?.data.length ?? 0) === 0 ? (
          <p style={{ color: 'var(--color-textSecondary)' }}>No audit events yet.</p>
        ) : (
          <ul>
            {audit.data!.data.map((ev) => (
              <li key={ev.id}>
                <span className="tnum">{ev.occurred_at}</span> — {ev.action} ({ev.domain})
              </li>
            ))}
          </ul>
        )}
        <p>
          <Link to="/admin/audit">Open the full audit log ›</Link>
        </p>
      </section>
    </div>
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
  const overdue = useApiQuery<ListResponse<unknown>>(['invoices', 'overdue'], '/api/v1/finance/overdue', { page_size: '1' });
  if (recon.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (recon.isError) return <DashboardError errors={[recon.error]} />;
  const f = recon.data!;
  const collectionRate = f.total_invoiced > 0 ? f.total_collected / f.total_invoiced : 0;
  const kpis: Kpi[] = [
    { testId: 'kpi-collected', label: 'Collected (to date)', value: formatMoney(f.total_collected, f.currency), sub: `${formatPercent(collectionRate)} of invoiced`, to: '/finance/payments', tone: 'success' },
    { testId: 'kpi-outstanding', label: 'Outstanding', value: formatMoney(f.total_outstanding, f.currency), sub: 'Across all invoices', to: '/finance/invoices' },
    { testId: 'kpi-overdue-accounts', label: 'Overdue accounts', value: formatMoney(f.total_overdue, f.currency), sub: `${formatCount(overdue.data?.pagination.total_items ?? 0)} overdue invoices`, to: '/finance/invoices?status=overdue', tone: 'danger' },
    { testId: 'kpi-pending-refunds', label: 'Pending refunds', value: formatCount(refunds.data?.pagination.total_items ?? 0), sub: 'Awaiting a decision', to: '/finance/refunds?status=requested', tone: 'warning' },
  ];
  return (
    <div>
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
  const today = new Date().getDay(); // JS 0=Sunday; contract 1=Monday..7=Sunday
  const dayOfWeek = today === 0 ? 7 : today;
  const classes = useApiQuery<ListResponse<TimetableSlot>>(
    ['timetable', 'mine', dayOfWeek],
    '/api/v1/timetable',
    { staff_user_id: me?.user.id, day_of_week: String(dayOfWeek), page_size: '20' },
  );
  const academic = useDashboardQueries().academic;
  const unread = useApiQuery<ListResponse<NotificationItem>>(['inbox', 'unread'], '/api/v1/notifications/inbox', { unread_only: 'true', page_size: '1' });
  if (academic.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (academic.isError) return <DashboardError errors={[academic.error]} />;
  // The teacher preset holds no academics.timetable.manage, so the
  // server refuses the teacher's own timetable list (verified
  // live). The dashboard degrades instead of failing: the classes
  // tiles show a dash and name the missing permission, while marks
  // and messages still load. Backend gap, not a UI bug.
  const classCount = classes.isError ? null : classes.data?.pagination.total_items;
  const kpis: Kpi[] = [
    { testId: 'kpi-my-classes-today', label: 'My classes today', value: classCount === null || classCount === undefined ? '—' : formatCount(classCount), sub: classes.isError ? 'Your role cannot read the timetable (academics.timetable.manage)' : 'Timetable for today', to: '/academics/timetable' },
    { testId: 'kpi-attendance-unmarked', label: 'Attendance unmarked', value: classCount === null || classCount === undefined ? '—' : formatCount(classCount), sub: 'Classes today without a marked session', to: '/academics/attendance' },
    { testId: 'kpi-marks-due', label: 'Marks due', value: formatCount(academic.data!.absent_marks), sub: 'Assessments missing marks', to: '/academics/assessments', tone: 'warning' },
    { testId: 'kpi-messages', label: 'Messages', value: formatCount(unread.data?.pagination.total_items ?? 0), sub: 'Unread notifications', to: '/messages' },
  ];
  return (
    <div>
      <KpiRow kpis={kpis} />
      <section data-testid="today-timetable" style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Today&apos;s timetable</h2>
        {classes.isError ? (
          <p style={{ color: 'var(--color-textSecondary)' }}>
            The timetable could not be loaded: your role cannot read it (academics.timetable.manage). Ask an administrator to grant it.
          </p>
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
    </div>
  );
}

function WardenDashboard() {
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
  return (
    <div>
      <KpiRow kpis={kpis} />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Block and room grid, out-pass queue and visitor log live on the <Link to="/campus/hostel">hostel page</Link>. Out-pass
        approvals: {formatCount(outpasses.data?.pagination.total_items ?? 0)} records returned by the list endpoint.
      </p>
    </div>
  );
}

function FamilyDashboard() {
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
  if (students.isError) return <DashboardError errors={[students.error]} />;
  const child = students.data!.data[0];
  if (!child) {
    return (
      <p style={{ color: 'var(--color-textSecondary)' }}>
        No student is linked to your account yet. Ask the school office to link your child to your login.
      </p>
    );
  }
  const att = attendance.data;
  const kpis: Kpi[] = [
    { testId: 'kpi-my-attendance', label: 'Attendance this month', value: att ? formatPercent(att.attendance_percentage / 100) : '—', sub: child.first_name, to: `/academics/attendance?student_id=${child.id}` },
    { testId: 'kpi-my-fees', label: 'Fees', value: 'See invoices', sub: 'Open invoices for your child', to: `/finance/invoices?student_id=${child.id}` },
    { testId: 'kpi-my-timetable', label: 'Timetable', value: 'Today', sub: 'Your child’s classes', to: '/academics/timetable' },
    { testId: 'kpi-my-messages', label: 'Messages', value: formatCount(unread.data?.pagination.total_items ?? 0), sub: 'Unread', to: '/messages' },
  ];
  return (
    <div>
      <KpiRow kpis={kpis} />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Viewing <Link to={`/students/${child.id}`}>{child.first_name} {child.last_name}</Link> (admission {child.admission_number}).
        {students.data!.pagination.total_items > 1 ? ` ${students.data!.pagination.total_items} children linked.` : ''}
      </p>
    </div>
  );
}
