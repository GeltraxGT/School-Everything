import type { MeResponse } from '../lib/types';
import { hasAnyPermission, onlyHasRoles } from '../lib/permissions';

// SideNav, grouped by backend domain (brief section 5.2). Each item
// names the exact permissions its read endpoint enforces (see
// lib/permissions.ts for the source of each). Visibility is derived
// from the session: an item shows only when the session carries one
// of those permissions. Items a role cannot access are hidden, not
// greyed out. The Dashboard is the one item every signed-in user
// gets. The server still enforces every permission.

export interface NavItem {
  label: string;
  to: string;
  testId: string;
  /** Permissions, any one of which shows the item. Empty = everyone. */
  perms: string[];
  /** Jobs that hold the permission for another reason (a warden reads
   *  student records, not report cards). Hidden when a person has no
   *  other role. */
  notFor?: string[];
}

const CAMPUS_STAFF = ['hostel_warden', 'librarian', 'transport_manager', 'gate_guard'];
const NOT_TEACHING = [...CAMPUS_STAFF, 'accountant'];

export interface NavGroup {
  label: string;
  items: NavItem[];
}

export const NAV_GROUPS: NavGroup[] = [
  { label: 'Overview', items: [{ label: 'Dashboard', to: '/home', testId: 'nav-dashboard', perms: [] }] },
  {
    label: 'People',
    items: [
      { label: 'Students', to: '/students', testId: 'nav-students', perms: ['students.record.read', 'students.record.manage'] },
      { label: 'Staff', to: '/people/staff', testId: 'nav-staff', perms: ['identity.user.read'] },
      { label: 'Guardians', to: '/people/guardians', testId: 'nav-guardians', perms: ['students.record.read', 'students.record.manage'], notFor: CAMPUS_STAFF },
      { label: 'Admissions', to: '/people/admissions', testId: 'nav-admissions', perms: ['admissions.application.review', 'students.record.manage'] },
    ],
  },
  {
    label: 'Academics',
    items: [
      { label: 'Classes & Sections', to: '/academics/classes', testId: 'nav-classes', perms: ['academics.structure.read'] },
      { label: 'Timetable', to: '/academics/timetable', testId: 'nav-timetable', perms: ['academics.timetable.manage', 'academics.structure.read'] },
      { label: 'Attendance', to: '/academics/attendance', testId: 'nav-attendance', perms: ['attendance.mark', 'attendance.correct', 'students.record.read', 'students.record.manage'], notFor: NOT_TEACHING },
      { label: 'Assessments', to: '/academics/assessments', testId: 'nav-assessments', perms: ['assessment.marks.enter'] },
      { label: 'Results', to: '/academics/results', testId: 'nav-results', perms: ['students.record.read'], notFor: NOT_TEACHING },
    ],
  },
  {
    label: 'Finance',
    items: [
      { label: 'Fee plans', to: '/finance/fee-plans', testId: 'nav-fee-plans', perms: ['finance.fee.read'] },
      { label: 'Invoices', to: '/finance/invoices', testId: 'nav-invoices', perms: ['finance.invoice.read'] },
      { label: 'Payments', to: '/finance/payments', testId: 'nav-payments', perms: ['finance.payment.read'] },
      { label: 'Concessions & Waivers', to: '/finance/concessions', testId: 'nav-concessions', perms: ['finance.concession.read'] },
      { label: 'Refunds', to: '/finance/refunds', testId: 'nav-refunds', perms: ['finance.payment.refund'] },
      { label: 'Reports', to: '/finance/reports', testId: 'nav-finance-reports', perms: ['finance.ledger.read', 'analytics.reports.read'] },
    ],
  },
  {
    label: 'Campus',
    items: [
      { label: 'Hostel', to: '/campus/hostel', testId: 'nav-hostel', perms: ['hostel.structure.read', 'hostel.application.read', 'hostel.allocation.read', 'hostel.outpass.read', 'hostel.visitor.read', 'hostel.mess.read'], notFor: ['gate_guard'] },
      { label: 'Beds', to: '/campus/hostel/beds', testId: 'nav-hostel-beds', perms: ['hostel.allocation.read'] },
      { label: 'Roll call', to: '/campus/hostel/roll-call', testId: 'nav-hostel-roll', perms: ['hostel.rollcall.read'] },
      { label: 'Hostels & rooms', to: '/campus/hostel/buildings', testId: 'nav-hostel-buildings', perms: ['hostel.structure.manage'] },
      { label: 'Hostel gate', to: '/campus/hostel/gate', testId: 'nav-hostel-gate', perms: ['hostel.gate.record', 'hostel.gate.read'] },
      { label: 'Transport', to: '/campus/transport', testId: 'nav-transport', perms: ['transport.route.read', 'transport.assignment.read', 'transport.vehicle.read'] },
      { label: 'Library', to: '/campus/library', testId: 'nav-library', perms: ['library.catalogue.read', 'library.circulation.read', 'library.fine.read'] },
      { label: 'Facilities', to: '/campus/facilities', testId: 'nav-facilities', perms: ['facilities.read', 'facilities.booking.read', 'facilities.maintenance.read'] },
    ],
  },
  {
    label: 'Communication',
    items: [
      { label: 'Announcements', to: '/communication/announcements', testId: 'nav-announcements', perms: ['communication.conversation.read'] },
      { label: 'Conversations', to: '/messages', testId: 'nav-messages', perms: ['communication.conversation.read'] },
      { label: 'Notification rules', to: '/communication/notification-rules', testId: 'nav-notification-rules', perms: ['communication.moderate'] },
    ],
  },
  {
    label: 'Insights',
    items: [
      { label: 'Analytics', to: '/insights/analytics', testId: 'nav-analytics', perms: ['analytics.dashboard.read'] },
      { label: 'Exports', to: '/insights/exports', testId: 'nav-exports', perms: ['analytics.reports.read', 'analytics.dashboard.read'] },
    ],
  },
  {
    label: 'Admin',
    items: [
      { label: 'Institution settings', to: '/admin/settings', testId: 'nav-settings', perms: ['institution.config.manage', 'institution.profile.read'] },
      { label: 'Roles & permissions', to: '/admin/roles', testId: 'nav-roles', perms: ['identity.role.read', 'identity.user.read'] },
      { label: 'Audit log', to: '/admin/audit', testId: 'nav-audit', perms: ['audit.read', 'audit.log.read'] },
      { label: 'System logs', to: '/admin/logs', testId: 'nav-logs', perms: ['audit.log.read'] },
    ],
  },
  {
    label: 'Platform',
    items: [{ label: 'Owner console', to: '/owner', testId: 'nav-owner', perms: ['platform.console'] }],
  },
];

/** Backend module behind each nav route prefix, for tenant
 *  entitlements (APP.md §4.3). Unlisted routes are always on. */
const ROUTE_MODULES: [string, string][] = [
  ['/students', 'students'],
  ['/people/guardians', 'guardians'],
  ['/people/admissions', 'admissions'],
  ['/academics/classes', 'academics'],
  ['/academics/timetable', 'timetable'],
  ['/academics/attendance', 'attendance'],
  ['/academics/assessments', 'assessment'],
  ['/academics/results', 'assessment'],
  ['/finance', 'finance'],
  ['/campus/hostel', 'hostel'],
  ['/campus/transport', 'transport'],
  ['/campus/library', 'library'],
  ['/campus/facilities', 'facilities'],
  ['/communication/announcements', 'communication'],
  ['/messages', 'communication'],
  ['/insights', 'analytics'],
  ['/admin/audit', 'audit'],
  ['/admin/logs', 'audit'],
];

export function moduleForPath(path: string): string | null {
  for (const [prefix, mod] of ROUTE_MODULES) {
    if (path === prefix || path.startsWith(`${prefix}/`)) return mod;
  }
  return null;
}

const allows = (me: MeResponse | null, item: Pick<NavItem, 'perms' | 'notFor'>) =>
  (item.perms.length === 0 || hasAnyPermission(me, item.perms)) && !(item.notFor && onlyHasRoles(me, item.notFor));

/** Role-filtered groups, minus modules the institution's plan has
 *  switched off (modules null = entitlements unknown, show all). */
export function visibleNavGroups(me: MeResponse | null, modules: Record<string, boolean> | null = null): NavGroup[] {
  const enabled = (to: string) => {
    const mod = moduleForPath(to);
    return !modules || !mod || modules[mod] !== false;
  };
  return NAV_GROUPS.map((g) => ({
    ...g,
    items: g.items.filter((item) => allows(me, item) && enabled(item.to)),
  })).filter((g) => g.items.length > 0);
}

/** The permission list for one route, looked up by path, so the
 *  route guard and the nav use the same rule. Detail routes inherit
 *  their list parent's permissions; sub-pages name their own. */
const SUBPAGE_PERMS: Record<string, string[]> = {
  '/students/:id': ['students.record.read'],
  '/finance/invoices/:id': ['finance.invoice.read'],
  '/finance/waivers': ['finance.concession.read'],
  '/people/admissions/enquiries': ['admissions.application.review', 'students.record.manage'],
  '/people/admissions/new': ['admissions.application.create'],
  '/finance/fee-plans/new': ['finance.fee.configure'],
  '/campus/hostel/beds': ['hostel.allocation.read'],
  '/campus/hostel/roll-call': ['hostel.rollcall.read'],
  '/campus/hostel/buildings': ['hostel.structure.manage'],
  '/campus/hostel/gate': ['hostel.gate.record', 'hostel.gate.read'],
  '/campus/library/loans': ['library.circulation.read'],
  '/campus/library/overdue': ['library.circulation.read', 'library.fine.read'],
  '/messages/:threadId': ['communication.conversation.read'],
};

export function canOpenPath(me: MeResponse | null, path: string): boolean {
  return allows(me, ruleForPath(path));
}

function ruleForPath(path: string): Pick<NavItem, 'perms' | 'notFor'> {
  if (SUBPAGE_PERMS[path]) return { perms: SUBPAGE_PERMS[path] };
  for (const g of NAV_GROUPS) {
    for (const item of g.items) {
      if (path === item.to || path.startsWith(`${item.to}/`)) return item;
    }
  }
  return { perms: [] };
}
