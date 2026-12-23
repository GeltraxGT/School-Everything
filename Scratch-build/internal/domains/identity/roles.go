// Permission presets from PRODUCT_SCOPE section 4.3. Permissions
// are the unit of authorization; roles are bundles of permissions.
// Role names are configurable per tenant, so presets are looked up
// by a normalized name and an unknown role grants nothing (fail
// closed). No role name is hard-coded in handler business logic:
// handlers ask HasPermission, which resolves from the membership
// stored server-side, never from a request parameter (ADR-011,
// QA-002 must-never-recur).
package identity

import "strings"

// rolePermissions maps a normalized role preset name to the
// permissions PRODUCT_SCOPE grants it. Only the identity permissions
// and the permissions this slice checks are listed; other domains
// extend this table when their contracts land. The chat presets
// (administrator, coordinator, teacher, class teacher, parent,
// student, hostel warden) also hold communication.conversation.read
// and the own-use notifications permissions (inbox read,
// preferences manage, device manage, template read): PRODUCT_SCOPE
// section 4.3 grants preferences.manage to every authenticated
// user, and a role that can chat must be able to read its inbox
// and manage its own devices without an explicit grant.
var rolePermissions = map[string][]string{
	"institution_administrator": {
		"identity.user.invite", "identity.user.read", "identity.user.manage",
		"identity.role.assign", "identity.role.read", "identity.session.revoke",
		"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage",
		"institution.import.run", "institution.audit.read",
		"students.record.manage", "admissions.application.create", "admissions.application.review",
		"academics.structure.read", "academics.structure.manage", "academics.timetable.manage",
		"assessment.marks.moderate", "assessment.results.publish",
		"finance.fee.configure", "finance.fee.read", "finance.invoice.manage",
		"finance.payment.read", "finance.payment.refund", "finance.ledger.read",
		"finance.concession.manage", "finance.reminder.manage",
		"communication.message.send", "communication.conversation.read", "communication.conversation.manage",
		"communication.moderate", "notifications.inbox.read", "notifications.preferences.manage",
		"notifications.device.manage", "notifications.template.read",
		"analytics.reports.read", "analytics.dashboard.read", "analytics.report.manage",
		"analytics.metrics.read", "audit.read",
		"audit.log.read", "audit.log.manage", "audit.export.manage",
		"support.ticket.manage",
		// APP.md §5.2: the institution runs its own hostels end to end.
		"hostel.structure.read", "hostel.structure.manage", "hostel.application.create", "hostel.application.read",
		"hostel.allocation.read", "hostel.allocation.manage", "hostel.leave.approve",
		"hostel.outpass.create", "hostel.outpass.read", "hostel.visitor.read", "hostel.visitor.manage",
		"hostel.rollcall.read", "hostel.gate.record", "hostel.gate.read",
		"hostel.ticket.read", "hostel.ticket.manage",
		// The administrator can open every list they are asked to manage.
		"students.record.read", "attendance.mark", "attendance.correct", "finance.invoice.read", "finance.concession.read",
		"transport.route.read", "transport.assignment.read", "transport.vehicle.read",
		"library.catalogue.read", "library.circulation.read", "library.fine.read",
		"facilities.read", "facilities.booking.read", "facilities.maintenance.read",
	},
	"institution_owner": {
		"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage",
		"analytics.reports.read", "analytics.dashboard.read",
	},
	"principal": {
		"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage",
		"analytics.reports.read", "analytics.dashboard.read",
	},
	"director": {
		"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage",
		"analytics.reports.read", "analytics.dashboard.read",
	},
	"it_operations_administrator": {
		"identity.user.invite", "identity.session.revoke",
		"institution.import.run", "support.ticket.manage",
		"analytics.metrics.read", "audit.log.manage",
	},
	"it_administrator": {
		"identity.user.invite", "identity.session.revoke",
		"institution.import.run", "support.ticket.manage",
		"analytics.metrics.read", "audit.log.manage",
	},
	"hr_staff_administrator": {
		"identity.user.read", "hr.staff.manage", "hr.leave.approve",
	},
	"auditor": {
		"identity.user.read", "identity.role.read",
		"institution.profile.read", "institution.audit.read",
		"academics.structure.read",
		"finance.fee.read", "finance.ledger.read",
		"analytics.reports.read", "analytics.dashboard.read",
		"audit.read", "audit.log.read", "audit.export.manage",
	},
	"campus_administrator": {
		"institution.profile.read", "institution.campus.manage",
	},
	"academic_coordinator": {
		"students.record.manage", "admissions.application.create", "admissions.application.review",
		"academics.structure.read", "academics.structure.manage", "academics.timetable.manage",
		"attendance.correct",
		"assessment.marks.moderate", "assessment.results.publish",
		"communication.conversation.read", "communication.moderate",
		"notifications.inbox.read", "notifications.preferences.manage",
		"notifications.device.manage", "notifications.template.read",
		"analytics.reports.read", "analytics.dashboard.read", "analytics.report.manage",
	},
	"teacher":           {"students.record.read", "academics.structure.read", "attendance.mark", "attendance.correct", "assessment.marks.enter", "finance.payment.record", "communication.message.send", "communication.conversation.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage", "notifications.template.read"},
	"class_teacher":     {"students.record.read", "academics.structure.read", "attendance.mark", "attendance.correct", "assessment.marks.enter", "finance.payment.record", "communication.message.send", "communication.conversation.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage", "notifications.template.read"},
	"parent":            {"students.record.read", "hostel.application.create", "admissions.application.create", "finance.invoice.read", "finance.payment.read", "finance.concession.read", "communication.message.send", "communication.conversation.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage", "notifications.template.read"},
	"student":           {"students.record.read", "hostel.application.create", "finance.invoice.read", "finance.payment.read", "finance.concession.read", "communication.message.send", "communication.conversation.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage", "notifications.template.read"},
	"accountant":        {"students.record.read", "finance.fee.configure", "finance.fee.read", "finance.invoice.read", "finance.invoice.manage", "finance.payment.read", "finance.payment.record", "finance.payment.refund", "finance.ledger.read", "finance.concession.read", "finance.concession.manage", "finance.reminder.manage", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage"},
	"librarian":         {"students.record.read", "library.catalogue.read", "library.catalogue.manage", "library.circulation.read", "library.circulation.manage", "library.fine.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage"},
	"transport_manager": {"students.record.read", "transport.route.read", "transport.route.manage", "transport.vehicle.read", "transport.vehicle.manage", "transport.driver.manage", "transport.assignment.read", "transport.assignment.manage", "transport.trip.manage", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage"},
	"hostel_warden": {"students.record.read", "attendance.mark", "communication.conversation.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage", "notifications.template.read",
		// APP.md §5.2: wardens run out-passes and the gate IN/OUT log.
		"hostel.structure.read", "hostel.application.read", "hostel.allocation.read", "hostel.allocation.manage",
		"hostel.outpass.create", "hostel.outpass.read", "hostel.leave.approve", "hostel.visitor.read", "hostel.visitor.manage",
		"hostel.rollcall.read", "hostel.gate.record", "hostel.gate.read", "hostel.ticket.read", "hostel.ticket.manage"},
	// gate_guard records campus/hostel gate movements and sees out-passes; nothing else.
	"gate_guard": {"hostel.gate.record", "hostel.gate.read", "hostel.outpass.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage"},
}

// normalizeRole lowercases a role name and turns spaces and dashes
// into underscores, so "Institution administrator" and
// "institution_administrator" resolve to the same preset.
func normalizeRole(role string) string {
	r := strings.ToLower(strings.TrimSpace(role))
	r = strings.ReplaceAll(r, " ", "_")
	r = strings.ReplaceAll(r, "-", "_")
	return r
}

// PermissionsFor returns the effective permissions of one role
// assignment. An assignment that carries explicit permissions keeps
// them; otherwise the preset for its role name applies. An unknown
// role grants nothing.
func PermissionsFor(a RoleAssignment) []string {
	if len(a.Permissions) > 0 {
		return append([]string(nil), a.Permissions...)
	}
	return append([]string(nil), rolePermissions[normalizeRole(a.Role)]...)
}

// MembershipPermissions is the union of the effective permissions
// of every role assignment on a membership.
func MembershipPermissions(m Membership) []string {
	seen := map[string]bool{}
	var out []string
	for _, a := range m.Roles {
		for _, p := range PermissionsFor(a) {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// HasPermission reports whether the membership grants permission in
// its tenant. Scope narrowing beyond the tenant (campus, class) is
// enforced by the owning domain; identity only answers the
// tenant-level question for its own endpoints.
func HasPermission(m Membership, permission string) bool {
	for _, p := range MembershipPermissions(m) {
		if p == permission {
			return true
		}
	}
	return false
}

// MembershipIsOwnScoped reports whether the membership is an
// own-scope membership: every role assignment is a parent or
// student preset, so the holder may see only their own record
// and their linked children. A membership holding any other
// role (teacher, accountant, administrator, or a custom role)
// is staff-scoped: the owning domain reads tenant-wide, as
// today. A membership with no roles is not own-scoped.
func MembershipIsOwnScoped(m Membership) bool {
	if len(m.Roles) == 0 {
		return false
	}
	for _, a := range m.Roles {
		switch normalizeRole(a.Role) {
		case "parent", "student":
		default:
			return false
		}
	}
	return true
}
