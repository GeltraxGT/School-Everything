import 'package:flutter/material.dart';

import '../../core/models/models.dart';

/// The roles the navigation shell knows about (brief section 4.2).
///
/// A role is a navigation hint only. The server decides what the
/// user may actually do; a tab never grants anything. Role names
/// come from the tenant and are configurable, so matching is by
/// substring on the lowercased preset name, the same way
/// [audienceFor] classifies the old family/staff split.
enum AppRole {
  family,
  teacher,
  warden,
  driver,
}

/// The tabs one role gets. Four per role, per CHANGES.md §3.1.
/// Campus (Library, Transport, Hostel, Facilities) is never a tab:
/// it lives under Home tiles and Me > Campus services. Me is never
/// a tab either: it opens from the top-right initials avatar.
enum AppTab {
  home,
  learning,
  fees,
  messages,
  me,
  classes,
  approvals,
  hostel,
  routes,
  incidents,
}

/// One tab in the bottom bar: its label, icon, and branch root path.
class ShellTab {
  const ShellTab({
    required this.tab,
    required this.label,
    required this.icon,
    required this.rootPath,
  });

  final AppTab tab;
  final String label;
  final IconData icon;

  /// Branch root path, for example `/learning`. Detail routes nest
  /// under it so each tab keeps its own back stack.
  final String rootPath;
}

const _homeTab = ShellTab(
  tab: AppTab.home,
  label: 'Home',
  icon: Icons.home_outlined,
  rootPath: '/home',
);
const _messagesTab = ShellTab(
  tab: AppTab.messages,
  label: 'Messages',
  icon: Icons.chat_bubble_outlined,
  rootPath: '/messages',
);

/// Me is not a tab (CHANGES.md §3.1): it stays a shell branch so
/// `/me` keeps its own back stack, but it opens from the top-right
/// initials avatar, never from the pill.
const ShellTab meTab = ShellTab(
  tab: AppTab.me,
  label: 'Me',
  icon: Icons.person_outlined,
  rootPath: '/me',
);

/// The bottom tabs for a role, from the CHANGES.md §3.1 table.
/// Four per role; Me is not a tab for any role.
///
/// Family: Home, Learning, Pay, Messages.
/// Teacher: Home, Classes, Approvals, Messages.
/// Warden: Home, Hostel, Approvals, Messages.
/// Driver: Home, Route, Incidents, Messages.
///
/// The Pay tab keeps the `/fees` route path: only its pill label
/// changes, so no route or deep link moves.
List<ShellTab> tabsForRole(AppRole role) {
  return switch (role) {
    AppRole.family => const [
      _homeTab,
      ShellTab(
        tab: AppTab.learning,
        label: 'Learning',
        icon: Icons.school_outlined,
        rootPath: '/learning',
      ),
      ShellTab(
        tab: AppTab.fees,
        label: 'Pay',
        icon: Icons.receipt_long_outlined,
        rootPath: '/fees',
      ),
      _messagesTab,
    ],
    AppRole.teacher => const [
      _homeTab,
      ShellTab(
        tab: AppTab.classes,
        label: 'Classes',
        icon: Icons.class_outlined,
        rootPath: '/classes',
      ),
      ShellTab(
        tab: AppTab.approvals,
        label: 'Approvals',
        icon: Icons.fact_check_outlined,
        rootPath: '/approvals',
      ),
      _messagesTab,
    ],
    AppRole.warden => const [
      _homeTab,
      ShellTab(
        tab: AppTab.hostel,
        label: 'Hostel',
        icon: Icons.bed_outlined,
        rootPath: '/hostel',
      ),
      ShellTab(
        tab: AppTab.approvals,
        label: 'Approvals',
        icon: Icons.fact_check_outlined,
        rootPath: '/approvals',
      ),
      _messagesTab,
    ],
    AppRole.driver => const [
      _homeTab,
      ShellTab(
        tab: AppTab.routes,
        label: 'Route',
        icon: Icons.directions_bus_outlined,
        rootPath: '/routes',
      ),
      ShellTab(
        tab: AppTab.incidents,
        label: 'Incidents',
        icon: Icons.report_problem_outlined,
        rootPath: '/incidents',
      ),
      _messagesTab,
    ],
  };
}

/// Every role the session holds, in shell priority order. A user
/// holding both family and staff roles gets the staff shell first,
/// matching the old [audienceFor] rule; the role switcher lets them
/// pick the other shell.
List<AppRole> availableRoles(MeResponse? me) {
  if (me == null) return const [AppRole.family];
  final roles = <String>{
    ...me.rolesInActiveTenant.map((r) => r.role),
    ...?me.activeMembership?.roleNames,
  }.map((r) => r.toLowerCase()).toSet();
  final found = <AppRole>[];
  if (roles.any((r) => r.contains('warden'))) found.add(AppRole.warden);
  if (roles.any(
    (r) =>
        r.contains('teacher') ||
        r.contains('faculty') ||
        r.contains('hod') ||
        r.contains('dean') ||
        r.contains('coordinator') ||
        r.contains('admin') ||
        r.contains('principal') ||
        r.contains('librarian') ||
        r.contains('accountant') ||
        r.contains('staff'),
  )) {
    found.add(AppRole.teacher);
  }
  if (roles.any((r) => r.contains('driver') || r.contains('transport'))) {
    found.add(AppRole.driver);
  }
  if (roles.any(
    (r) =>
        r.contains('parent') ||
        r.contains('guardian') ||
        r.contains('student'),
  )) {
    found.add(AppRole.family);
  }
  if (found.isEmpty) return const [AppRole.family];
  return found;
}

/// The role whose shell the user sees: the first available role.
/// An administrator, librarian, or accountant has no dedicated
/// shell in section 4.2, so they get the teacher shell as the
/// closest operational shell. That is a gap for the brief owners,
/// not a permission: the server still decides what they may do.
AppRole roleFor(MeResponse? me) {
  final roles = availableRoles(me);
  return roles.first;
}
