import type { MeResponse } from './types';

// Role visibility is derived from the session, never hard-coded as
// a permission matrix. The server is the authority: a nav item is
// shown only when the session's roles in the active tenant carry
// one of the permissions the corresponding read endpoint actually
// enforces (checked against the Go services, not guessed from URL
// segments: ListSlots and GetSlot accept academics.timetable.manage
// or academics.structure.read, list
// attendance sessions requires attendance.mark, report cards
// require students.record.read). Items a role cannot access are
// hidden, not greyed out. The server still enforces every
// permission; the UI only hides what the server would refuse.
// Role-name substrings are used ONLY to pick which dashboard layout
// to show (a display choice, not an authorization decision).
//
// How permissions reach the client: GET /me returns each role
// assignment with its `permissions` array ONLY when the assignment
// carries explicit permissions. For preset roles the field is
// omitted entirely, so the client resolves the preset name through
// PRESET_PERMISSIONS below, which is a verbatim mirror of
// internal/domains/identity/roles.go (rolePermissions). That mirror
// is a stopgap, not a second source of truth: the backend should
// serve the preset table (or the resolved permissions on /me) and
// this mirror should be deleted then. If the backend table changes
// and the mirror does not, the worst case is a nav item shown that
// the server then refuses with 403, which every screen already
// renders as a plain error with a retry; nothing is ever granted
// by the mirror. Unknown roles grant nothing (fail closed).
//
// A permission can be wider than a job: a warden may read a student
// record, but report cards are not a warden's screen. nav.ts names
// those cases (notFor).

export function normalizeRole(role: string): string {
  return role.toLowerCase().trim().replaceAll(' ', '_').replaceAll('-', '_');
}

/** Verbatim mirror of identity/roles.go rolePermissions. */
const PRESET_PERMISSIONS: Record<string, string[]> = {
  // Platform operators (APP.md §5.1): a UI-only marker that shows the
  // Owner console; the platform module enforces the role server-side.
  platform_owner: ['platform.console'],
  platform_developer: ['platform.console'],
  platform_support: ['platform.console'],
  institution_administrator: [
    'identity.user.invite', 'identity.user.read', 'identity.user.manage',
    'identity.role.assign', 'identity.role.read', 'identity.session.revoke',
    'institution.profile.read', 'institution.profile.manage',
    'institution.config.manage', 'institution.campus.manage',
    'institution.import.run', 'institution.audit.read',
    'students.record.manage', 'admissions.application.create', 'admissions.application.review',
    'academics.structure.read', 'academics.structure.manage', 'academics.timetable.manage',
    'assessment.marks.moderate', 'assessment.results.publish',
    'finance.fee.configure', 'finance.fee.read', 'finance.invoice.manage',
    'finance.payment.read', 'finance.payment.refund', 'finance.ledger.read',
    'finance.concession.manage', 'finance.reminder.manage',
    'communication.message.send', 'communication.conversation.read', 'communication.conversation.manage',
    'communication.moderate', 'notifications.inbox.read', 'notifications.preferences.manage',
    'notifications.device.manage', 'notifications.template.read',
    'analytics.reports.read', 'analytics.dashboard.read', 'analytics.report.manage',
    'analytics.metrics.read', 'audit.read',
    'audit.log.read', 'audit.log.manage', 'audit.export.manage',
    'support.ticket.manage',
    'hostel.structure.read', 'hostel.structure.manage', 'hostel.application.create', 'hostel.application.read',
    'hostel.allocation.read', 'hostel.allocation.manage', 'hostel.leave.approve',
    'hostel.outpass.create', 'hostel.outpass.read', 'hostel.visitor.read', 'hostel.visitor.manage',
    'hostel.rollcall.read', 'hostel.gate.record', 'hostel.gate.read', 'hostel.ticket.read', 'hostel.ticket.manage',
    'students.record.read', 'attendance.mark', 'attendance.correct', 'finance.invoice.read', 'finance.concession.read',
    'transport.route.read', 'transport.assignment.read', 'transport.vehicle.read',
    'library.catalogue.read', 'library.circulation.read', 'library.fine.read',
    'facilities.read', 'facilities.booking.read', 'facilities.maintenance.read',
  ],
  institution_owner: [
    'institution.profile.read', 'institution.profile.manage',
    'institution.config.manage', 'institution.campus.manage',
    'analytics.reports.read', 'analytics.dashboard.read',
  ],
  principal: [
    'institution.profile.read', 'institution.profile.manage',
    'institution.config.manage', 'institution.campus.manage',
    'analytics.reports.read', 'analytics.dashboard.read',
  ],
  director: [
    'institution.profile.read', 'institution.profile.manage',
    'institution.config.manage', 'institution.campus.manage',
    'analytics.reports.read', 'analytics.dashboard.read',
  ],
  it_operations_administrator: [
    'identity.user.invite', 'identity.session.revoke',
    'institution.import.run', 'support.ticket.manage',
    'analytics.metrics.read', 'audit.log.manage',
  ],
  it_administrator: [
    'identity.user.invite', 'identity.session.revoke',
    'institution.import.run', 'support.ticket.manage',
    'analytics.metrics.read', 'audit.log.manage',
  ],
  hr_staff_administrator: ['identity.user.read', 'hr.staff.manage', 'hr.leave.approve'],
  auditor: [
    'identity.user.read', 'identity.role.read',
    'institution.profile.read', 'institution.audit.read',
    'academics.structure.read',
    'finance.fee.read', 'finance.ledger.read',
    'analytics.reports.read', 'analytics.dashboard.read',
    'audit.read', 'audit.log.read', 'audit.export.manage',
  ],
  campus_administrator: ['institution.profile.read', 'institution.campus.manage'],
  academic_coordinator: [
    'students.record.manage', 'admissions.application.create', 'admissions.application.review',
    'academics.structure.read', 'academics.structure.manage', 'academics.timetable.manage',
    'attendance.correct',
    'assessment.marks.moderate', 'assessment.results.publish',
    'communication.conversation.read', 'communication.moderate',
    'notifications.inbox.read', 'notifications.preferences.manage',
    'notifications.device.manage', 'notifications.template.read',
    'analytics.reports.read', 'analytics.dashboard.read', 'analytics.report.manage',
  ],
  teacher: [
    'students.record.read', 'academics.structure.read', 'attendance.mark', 'attendance.correct',
    'assessment.marks.enter', 'finance.payment.record', 'communication.message.send',
    'communication.conversation.read', 'notifications.inbox.read', 'notifications.preferences.manage',
    'notifications.device.manage', 'notifications.template.read',
  ],
  class_teacher: [
    'students.record.read', 'academics.structure.read', 'attendance.mark', 'attendance.correct',
    'assessment.marks.enter', 'finance.payment.record', 'communication.message.send',
    'communication.conversation.read', 'notifications.inbox.read', 'notifications.preferences.manage',
    'notifications.device.manage', 'notifications.template.read',
  ],
  parent: [
    'students.record.read', 'hostel.application.create', 'admissions.application.create', 'finance.invoice.read', 'finance.payment.read',
    'finance.concession.read', 'communication.message.send', 'communication.conversation.read',
    'notifications.inbox.read', 'notifications.preferences.manage', 'notifications.device.manage',
    'notifications.template.read',
  ],
  student: [
    'students.record.read', 'hostel.application.create', 'finance.invoice.read', 'finance.payment.read', 'finance.concession.read',
    'communication.message.send', 'communication.conversation.read',
    'notifications.inbox.read', 'notifications.preferences.manage', 'notifications.device.manage',
    'notifications.template.read',
  ],
  accountant: [
    'students.record.read', 'finance.fee.configure', 'finance.fee.read', 'finance.invoice.read',
    'finance.invoice.manage', 'finance.payment.read', 'finance.payment.record', 'finance.payment.refund',
    'finance.ledger.read', 'finance.concession.read', 'finance.concession.manage', 'finance.reminder.manage',
    'notifications.inbox.read', 'notifications.preferences.manage', 'notifications.device.manage',
  ],
  librarian: [
    'students.record.read', 'library.catalogue.read', 'library.catalogue.manage',
    'library.circulation.read', 'library.circulation.manage', 'library.fine.read',
    'notifications.inbox.read', 'notifications.preferences.manage', 'notifications.device.manage',
  ],
  transport_manager: [
    'students.record.read', 'transport.route.read', 'transport.route.manage', 'transport.vehicle.read', 'transport.vehicle.manage',
    'transport.driver.manage', 'transport.assignment.read', 'transport.assignment.manage', 'transport.trip.manage',
    'notifications.inbox.read', 'notifications.preferences.manage', 'notifications.device.manage',
  ],
  hostel_warden: [
    'students.record.read', 'attendance.mark', 'communication.conversation.read',
    'notifications.inbox.read', 'notifications.preferences.manage', 'notifications.device.manage',
    'notifications.template.read',
    'hostel.structure.read', 'hostel.application.read', 'hostel.allocation.read', 'hostel.allocation.manage',
    'hostel.outpass.create', 'hostel.outpass.read', 'hostel.leave.approve', 'hostel.visitor.read', 'hostel.visitor.manage',
    'hostel.rollcall.read', 'hostel.gate.record', 'hostel.gate.read', 'hostel.ticket.read', 'hostel.ticket.manage',
  ],
  gate_guard: [
    'hostel.gate.record', 'hostel.gate.read', 'hostel.outpass.read',
    'notifications.inbox.read', 'notifications.preferences.manage', 'notifications.device.manage',
  ],
};

/** The jobs an administrator can give. Not listed: parents and
 *  students (linked through their records) and platform roles. */
export const STAFF_ROLES = [
  { value: 'institution_administrator', label: 'Administrator', does: 'Runs the school: staff, students, fees, hostels and settings.' },
  { value: 'academic_coordinator', label: 'Academic coordinator', does: 'Classes, timetable, admissions and results.' },
  { value: 'teacher', label: 'Teacher', does: 'Attendance, marks and messages for classes.' },
  { value: 'accountant', label: 'Accountant', does: 'Fee plans, invoices, payments, refunds and waivers.' },
  { value: 'hostel_warden', label: 'Hostel warden', does: 'Beds, roll call, out-passes, visitors, complaints and the gate of chosen hostels.' },
  { value: 'gate_guard', label: 'Gate guard', does: 'Marks hostel students in and out.' },
  { value: 'librarian', label: 'Librarian', does: 'Books, loans and fines.' },
  { value: 'transport_manager', label: 'Transport manager', does: 'Routes, vehicles and drivers.' },
];

export function sessionPermissions(me: MeResponse | null): Set<string> {
  if (!me) return new Set();
  const out = new Set<string>();
  for (const r of me.roles_in_active_tenant) {
    // An assignment that carries explicit permissions keeps them
    // (backend rule, identity/roles.go PermissionsFor); otherwise
    // the preset for its role name applies.
    const perms = r.permissions && r.permissions.length > 0 ? r.permissions : (PRESET_PERMISSIONS[normalizeRole(r.role)] ?? []);
    for (const p of perms) out.add(p);
  }
  return out;
}

export function sessionRoleNames(me: MeResponse | null): string[] {
  if (!me) return [];
  const names = new Set<string>();
  for (const m of me.memberships) for (const r of m.roles) names.add(r.role.toLowerCase());
  for (const r of me.roles_in_active_tenant) names.add(r.role.toLowerCase());
  return [...names];
}

export function hasAnyPermission(me: MeResponse | null, permissions: string[]): boolean {
  const perms = sessionPermissions(me);
  return permissions.some((p) => perms.has(p));
}

export function hasPermission(me: MeResponse | null, permission: string): boolean {
  return sessionPermissions(me).has(permission);
}

/** A user with no permissions at all (e.g. no active tenant) sees
 *  only the tenant picker and their profile; every domain item hides. */
export function isStaff(me: MeResponse | null): boolean {
  const names = sessionRoleNames(me);
  return names.some((n) =>
    ['teacher', 'faculty', 'hod', 'dean', 'coordinator', 'admin', 'principal', 'librarian', 'accountant', 'warden', 'staff', 'driver'].some((k) =>
      n.includes(k),
    ),
  );
}

/** True when every role this person holds is in the list. */
export function onlyHasRoles(me: MeResponse | null, roles: string[]): boolean {
  const held = (me?.roles_in_active_tenant ?? []).map((r) => normalizeRole(r.role));
  return held.length > 0 && held.every((r) => roles.includes(r));
}

/** 'staff' is anyone whose job has no dashboard of its own yet
 *  (librarian, transport, gate): they get their screens as cards. */
export type DashboardKind = 'principal' | 'accountant' | 'teacher' | 'warden' | 'family' | 'staff';

export function dashboardKind(me: MeResponse | null): DashboardKind {
  return dashboardForRoles(sessionRoleNames(me));
}

export function dashboardForRoles(names: string[]): DashboardKind {
  const has = (k: string) => names.some((n) => n.includes(k));
  if (has('principal') || has('admin')) return 'principal';
  if (has('accountant')) return 'accountant';
  if (has('warden')) return 'warden';
  if (has('teacher') || has('faculty') || has('hod') || has('dean') || has('coordinator')) return 'teacher';
  return has('parent') || has('student') || names.length === 0 ? 'family' : 'staff';
}

/** School-wide totals and alert queues appear only to staff roles
 *  holding the permission. A parent never sees another family's or
 *  class's data: family dashboards are scoped to their own children
 *  (the ?child= scope, same as mobile). */
export function canSeeSchoolWide(me: MeResponse | null): boolean {
  return (
    isStaff(me) &&
    hasAnyPermission(me, ['analytics.dashboard.read', 'finance.invoice.read', 'attendance.mark', 'students.record.read'])
  );
}
