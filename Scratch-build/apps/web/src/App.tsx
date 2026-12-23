import { Navigate, Route, Routes, useLocation, useParams } from 'react-router-dom';
import { useAuth } from './lib/auth';
import { canOpenPath } from './components/nav';
import { NoPermission, PageHeader, Skeleton, panelStyle } from './components/ui';
import { LoginPage } from './pages/Login';
import { lazy, type ComponentType, type ReactNode } from 'react';
import { OfflineNote, PageLoad, Unreachable } from './components/Connection';

// Each page file downloads when it is first opened, so a phone on a
// weak signal gets the sign-in form without waiting for the whole app.
function page<M, K extends keyof M>(load: () => Promise<M>, name: K) {
  return lazy(async () => ({ default: (await load())[name] as ComponentType }));
}
const Shell = page(() => import('./components/Shell'), 'Shell');
const DashboardPage = page(() => import('./pages/Dashboard'), 'DashboardPage');
const StudentsPage = page(() => import('./pages/Students'), 'StudentsPage');
const StudentDetailPage = page(() => import('./pages/Students'), 'StudentDetailPage');
const FeePlansPage = page(() => import('./pages/Finance'), 'FeePlansPage');
const FinanceReportsPage = page(() => import('./pages/Finance'), 'FinanceReportsPage');
const ConcessionsPage = page(() => import('./pages/Finance'), 'ConcessionsPage');
const WaiversPage = page(() => import('./pages/Finance'), 'WaiversPage');
const InvoiceDetailPage = page(() => import('./pages/Finance'), 'InvoiceDetailPage');
const InvoicesPage = page(() => import('./pages/Finance'), 'InvoicesPage');
const PaymentsPage = page(() => import('./pages/Finance'), 'PaymentsPage');
const RefundsPage = page(() => import('./pages/Finance'), 'RefundsPage');
const AssessmentsPage = page(() => import('./pages/Academics'), 'AssessmentsPage');
const AttendancePage = page(() => import('./pages/Academics'), 'AttendancePage');
const ClassesPage = page(() => import('./pages/Academics'), 'ClassesPage');
const ResultsPage = page(() => import('./pages/Academics'), 'ResultsPage');
const TimetablePage = page(() => import('./pages/Timetable'), 'TimetablePage');
const TimetablePlannerPage = page(() => import('./pages/Timetable'), 'TimetablePlannerPage');
const AdmissionsPage = page(() => import('./pages/People'), 'AdmissionsPage');
const EnquiriesPage = page(() => import('./pages/People'), 'EnquiriesPage');
const GuardiansPage = page(() => import('./pages/People'), 'GuardiansPage');
const InstitutionSettingsPage = page(() => import('./pages/People'), 'InstitutionSettingsPage');
const RolesPage = page(() => import('./pages/People'), 'RolesPage');
const AdmitStudentWizard = page(() => import('./pages/Wizards'), 'AdmitStudentWizard');
const CreateFeePlanWizard = page(() => import('./pages/Wizards'), 'CreateFeePlanWizard');
const HostelBuildingsPage = page(() => import('./pages/Hostel'), 'HostelBuildingsPage');
const HostelPage = page(() => import('./pages/Hostel'), 'HostelPage');
const HostelBedsPage = page(() => import('./pages/HostelBeds'), 'HostelBedsPage');
const RollCallPage = page(() => import('./pages/HostelBeds'), 'RollCallPage');
const InvitePage = page(() => import('./pages/Staff'), 'InvitePage');
const StaffPage = page(() => import('./pages/Staff'), 'StaffPage');
const FacilitiesPage = page(() => import('./pages/Campus'), 'FacilitiesPage');
const LibraryLoansPage = page(() => import('./pages/Campus'), 'LibraryLoansPage');
const LibraryOverduePage = page(() => import('./pages/Campus'), 'LibraryOverduePage');
const LibraryPage = page(() => import('./pages/Campus'), 'LibraryPage');
const TransportPage = page(() => import('./pages/Campus'), 'TransportPage');
const AlertsPage = page(() => import('./pages/Misc'), 'AlertsPage');
const AnalyticsPage = page(() => import('./pages/Misc'), 'AnalyticsPage');
const AnnouncementsPage = page(() => import('./pages/Misc'), 'AnnouncementsPage');
const AuditPage = page(() => import('./pages/Misc'), 'AuditPage');
const ConversationsPage = page(() => import('./pages/Misc'), 'ConversationsPage');
const ExportsPage = page(() => import('./pages/Misc'), 'ExportsPage');
const MessageThreadPage = page(() => import('./pages/Misc'), 'MessageThreadPage');
const NotificationRulesPage = page(() => import('./pages/Misc'), 'NotificationRulesPage');
const SystemLogsPage = page(() => import('./pages/Misc'), 'SystemLogsPage');
const OwnerConsole = page(() => import('./pages/Owner'), 'default');
const HostelGatePage = page(() => import('./pages/HostelGate'), 'default');

// Route table (brief section 6): the same nouns and URLs the mobile
// go_router table uses, so a link works on either surface:
// /students/:id, /finance/invoices/:id, /messages/:threadId.
// Mobile-only tab roots get redirects to their web equivalents
// (/fees -> /finance/invoices, /learning/* -> /academics/*).

function RequireAuth({ children }: { children: ReactNode }) {
  const { me, loading, unreachable } = useAuth();
  const location = useLocation();
  if (loading)
    return (
      <div style={{ padding: 'var(--spacing-lg)' }}>
        <Skeleton testId="loading-skeleton" lines={4} />
      </div>
    );
  // No answer is not the same as signed out.
  if (!me && unreachable) return <Unreachable />;
  if (!me) return <Navigate to="/login" state={{ from: location.pathname }} replace />;
  if (!me.active_tenant_id && me.memberships.length > 0) {
    return location.pathname === '/tenant' ? <>{children}</> : <Navigate to="/tenant" replace />;
  }
  return <>{children}</>;
}

function RequireDomain({ path, children }: { path: string; children: ReactNode }) {
  const { me } = useAuth();
  if (!canOpenPath(me, path)) return <NoPermission />;
  return <>{children}</>;
}

// The mobile-noun alias /fees/invoices/:id redirects to the web
// detail /finance/invoices/:id. Navigate cannot interpolate route
// params on its own, so this wrapper reads the id and carries it.
function FeesInvoiceRedirect() {
  const { id } = useParams();
  return <Navigate to={`/finance/invoices/${id}`} replace />;
}

function TenantPage() {
  const { me, selectTenant } = useAuth();
  const open = (me?.memberships ?? []).filter((m) => m.status === 'active');
  return (
    <div style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', padding: 'var(--spacing-lg)' }}>
      <div data-testid="tenant-picker" style={{ ...panelStyle, width: '100%', maxWidth: '420px' }}>
        <h1 style={{ fontSize: 'var(--text-title-size)', marginTop: 0 }}>{open.length ? 'Choose your campus' : 'You have no access right now'}</h1>
        <p style={{ color: 'var(--color-textTextSecondary)' }}>{open.length ? 'Your account belongs to more than one campus. Pick the one to work in.' : 'Your school has turned off this account. Ask an administrator to restore it.'}</p>
        <ul style={{ listStyle: 'none', padding: 0 }}>
          {open.map((m) => (
            <li key={m.id} style={{ marginTop: 'var(--spacing-sm)' }}>
              <button
                type="button"
                data-testid="tenant-option"
                onClick={() => void selectTenant(m.id)}
                style={{ width: '100%', textAlign: 'left', padding: 'var(--spacing-md)', borderRadius: 'var(--radius-control)', border: '1px solid var(--color-surfaceBorder)', background: 'var(--color-surfaceSurface)', cursor: 'pointer', color: 'inherit' }}
              >
                {m.tenant_name}
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}

function NotFoundPage() {
  return (
    <div>
      <PageHeader title="Page not found" breadcrumb="—" />
      <p style={{ color: 'var(--color-textTextSecondary)' }}>
        There is no page at this address. <a href="/home">Go to the dashboard</a>.
      </p>
    </div>
  );
}

export default function App() {
  return (
    <PageLoad>
    <OfflineNote />
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/invite" element={<InvitePage />} />
      <Route
        path="/tenant"
        element={
          <RequireAuth>
            <TenantPage />
          </RequireAuth>
        }
      />
      <Route
        element={
          <RequireAuth>
            <Shell />
          </RequireAuth>
        }
      >
        <Route path="/" element={<Navigate to="/home" replace />} />
        <Route path="/home" element={<DashboardPage />} />
        <Route path="/students" element={<RequireDomain path="/students"><StudentsPage /></RequireDomain>} />
        <Route path="/students/:id" element={<RequireDomain path="/students/:id"><StudentDetailPage /></RequireDomain>} />
        <Route path="/people/staff" element={<RequireDomain path="/people/staff"><StaffPage /></RequireDomain>} />
        <Route path="/people/guardians" element={<RequireDomain path="/people/guardians"><GuardiansPage /></RequireDomain>} />
        <Route path="/people/admissions" element={<RequireDomain path="/people/admissions"><AdmissionsPage /></RequireDomain>} />
        <Route path="/people/admissions/new" element={<RequireDomain path="/people/admissions/new"><AdmitStudentWizard /></RequireDomain>} />
        <Route path="/people/admissions/enquiries" element={<RequireDomain path="/people/admissions/enquiries"><EnquiriesPage /></RequireDomain>} />
        <Route path="/academics/classes" element={<RequireDomain path="/academics/classes"><ClassesPage /></RequireDomain>} />
        <Route path="/academics/timetable" element={<RequireDomain path="/academics/timetable"><TimetablePage /></RequireDomain>} />
        <Route path="/academics/timetable/create" element={<RequireDomain path="/academics/timetable"><TimetablePlannerPage /></RequireDomain>} />
        <Route path="/academics/attendance" element={<RequireDomain path="/academics/attendance"><AttendancePage /></RequireDomain>} />
        <Route path="/academics/assessments" element={<RequireDomain path="/academics/assessments"><AssessmentsPage /></RequireDomain>} />
        <Route path="/academics/results" element={<RequireDomain path="/academics/results"><ResultsPage /></RequireDomain>} />
        <Route path="/finance/fee-plans" element={<RequireDomain path="/finance/fee-plans"><FeePlansPage /></RequireDomain>} />
        <Route path="/finance/fee-plans/new" element={<RequireDomain path="/finance/fee-plans/new"><CreateFeePlanWizard /></RequireDomain>} />
        <Route path="/finance/invoices" element={<RequireDomain path="/finance/invoices"><InvoicesPage /></RequireDomain>} />
        <Route path="/finance/invoices/:id" element={<RequireDomain path="/finance/invoices/:id"><InvoiceDetailPage /></RequireDomain>} />
        <Route path="/finance/payments" element={<RequireDomain path="/finance/payments"><PaymentsPage /></RequireDomain>} />
        <Route path="/finance/concessions" element={<RequireDomain path="/finance/concessions"><ConcessionsPage /></RequireDomain>} />
        <Route path="/finance/waivers" element={<RequireDomain path="/finance/waivers"><WaiversPage /></RequireDomain>} />
        <Route path="/finance/refunds" element={<RequireDomain path="/finance/refunds"><RefundsPage /></RequireDomain>} />
        <Route path="/finance/reports" element={<RequireDomain path="/finance/reports"><FinanceReportsPage /></RequireDomain>} />
        <Route path="/campus/hostel" element={<RequireDomain path="/campus/hostel"><HostelPage /></RequireDomain>} />
        <Route path="/campus/hostel/beds" element={<RequireDomain path="/campus/hostel/beds"><HostelBedsPage /></RequireDomain>} />
        <Route path="/campus/hostel/roll-call" element={<RequireDomain path="/campus/hostel/roll-call"><RollCallPage /></RequireDomain>} />
        <Route path="/campus/hostel/buildings" element={<RequireDomain path="/campus/hostel/buildings"><HostelBuildingsPage /></RequireDomain>} />
        <Route path="/campus/hostel/gate" element={<RequireDomain path="/campus/hostel/gate"><HostelGatePage /></RequireDomain>} />
        <Route path="/campus/transport" element={<RequireDomain path="/campus/transport"><TransportPage /></RequireDomain>} />
        <Route path="/campus/library" element={<RequireDomain path="/campus/library"><LibraryPage /></RequireDomain>} />
        <Route path="/campus/library/loans" element={<RequireDomain path="/campus/library/loans"><LibraryLoansPage /></RequireDomain>} />
        <Route path="/campus/library/overdue" element={<RequireDomain path="/campus/library/overdue"><LibraryOverduePage /></RequireDomain>} />
        <Route path="/campus/facilities" element={<RequireDomain path="/campus/facilities"><FacilitiesPage /></RequireDomain>} />
        <Route path="/communication/announcements" element={<RequireDomain path="/communication/announcements"><AnnouncementsPage /></RequireDomain>} />
        <Route path="/messages" element={<RequireDomain path="/messages"><ConversationsPage /></RequireDomain>} />
        <Route path="/messages/alerts" element={<AlertsPage />} />
        <Route path="/messages/:threadId" element={<RequireDomain path="/messages/:threadId"><MessageThreadPage /></RequireDomain>} />
        <Route path="/communication/notification-rules" element={<RequireDomain path="/communication/notification-rules"><NotificationRulesPage /></RequireDomain>} />
        <Route path="/insights/analytics" element={<RequireDomain path="/insights/analytics"><AnalyticsPage /></RequireDomain>} />
        <Route path="/insights/exports" element={<RequireDomain path="/insights/exports"><ExportsPage /></RequireDomain>} />
        <Route path="/admin/settings" element={<RequireDomain path="/admin/settings"><InstitutionSettingsPage /></RequireDomain>} />
        <Route path="/admin/roles" element={<RequireDomain path="/admin/roles"><RolesPage /></RequireDomain>} />
        <Route path="/admin/audit" element={<RequireDomain path="/admin/audit"><AuditPage /></RequireDomain>} />
        <Route path="/admin/logs" element={<RequireDomain path="/admin/logs"><SystemLogsPage /></RequireDomain>} />
        <Route path="/owner" element={<RequireDomain path="/owner"><OwnerConsole /></RequireDomain>} />
        {/* Mobile tab-root aliases (brief section 6, same nouns). */}
        <Route path="/fees" element={<Navigate to="/finance/invoices" replace />} />
        <Route path="/fees/invoices/:id" element={<FeesInvoiceRedirect />} />
        <Route path="/learning/timetable" element={<Navigate to="/academics/timetable" replace />} />
        <Route path="/learning/attendance" element={<Navigate to="/academics/attendance" replace />} />
        <Route path="/learning/results" element={<Navigate to="/academics/results" replace />} />
        <Route path="/me" element={<Navigate to="/home" replace />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
    </PageLoad>
  );
}
