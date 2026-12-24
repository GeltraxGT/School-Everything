import 'package:flutter/cupertino.dart' show CupertinoIcons;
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
    this.activeIcon,
  });

  final AppTab tab;
  final String label;
  final IconData icon;

  /// Filled icon for the selected state.
  final IconData? activeIcon;

  /// Branch root path, for example `/learning`. Detail routes nest
  /// under it so each tab keeps its own back stack.
  final String rootPath;
}

const _homeTab = ShellTab(
  tab: AppTab.home,
  label: 'Home',
  icon: CupertinoIcons.house,
  activeIcon: CupertinoIcons.house_fill,
  rootPath: '/home',
);
const _messagesTab = ShellTab(
  tab: AppTab.messages,
  label: 'Messages',
  icon: CupertinoIcons.chat_bubble,
  activeIcon: CupertinoIcons.chat_bubble_fill,
  rootPath: '/messages',
);

/// Me is not a tab (CHANGES.md §3.1): it stays a shell branch so
/// `/me` keeps its own back stack, but it opens from the top-right
/// initials avatar, never from the pill.
const ShellTab meTab = ShellTab(
  tab: AppTab.me,
  label: 'Me',
  icon: CupertinoIcons.person,
  rootPath: '/me',
);

/// The bottom tabs for a role, from the CHANGES.md §3.1 table.
/// Four per role; Me is not a tab for any role.
///
/// Family: Home, Learning, Fees, Messages.
/// Teacher: Home, Classes, Approvals, Messages.
/// Warden: Home, Hostel, Approvals, Messages.
/// Driver: Home, Route, Incidents, Messages.
List<ShellTab> tabsForRole(AppRole role) {
  return switch (role) {
    AppRole.family => const [
      _homeTab,
      ShellTab(
        tab: AppTab.learning,
        label: 'Learning',
        icon: CupertinoIcons.book,
        activeIcon: CupertinoIcons.book_fill,
        rootPath: '/learning',
      ),
      ShellTab(
        tab: AppTab.fees,
        label: 'Fees',
        icon: CupertinoIcons.creditcard,
        activeIcon: CupertinoIcons.creditcard_fill,
        rootPath: '/fees',
      ),
      _messagesTab,
    ],
    AppRole.teacher => const [
      _homeTab,
      ShellTab(
        tab: AppTab.classes,
        label: 'Classes',
        icon: CupertinoIcons.rectangle_stack_person_crop,
        activeIcon: CupertinoIcons.rectangle_stack_person_crop_fill,
        rootPath: '/classes',
      ),
      ShellTab(
        tab: AppTab.approvals,
        label: 'Approvals',
        icon: CupertinoIcons.checkmark_seal,
        activeIcon: CupertinoIcons.checkmark_seal_fill,
        rootPath: '/approvals',
      ),
      _messagesTab,
    ],
    AppRole.warden => const [
      _homeTab,
      ShellTab(
        tab: AppTab.hostel,
        label: 'Hostel',
        icon: CupertinoIcons.bed_double,
        activeIcon: CupertinoIcons.bed_double_fill,
        rootPath: '/hostel',
      ),
      ShellTab(
        tab: AppTab.approvals,
        label: 'Approvals',
        icon: CupertinoIcons.checkmark_seal,
        activeIcon: CupertinoIcons.checkmark_seal_fill,
        rootPath: '/approvals',
      ),
      _messagesTab,
    ],
    AppRole.driver => const [
      _homeTab,
      ShellTab(
        tab: AppTab.routes,
        label: 'Route',
        icon: CupertinoIcons.bus,
        rootPath: '/routes',
      ),
      ShellTab(
        tab: AppTab.incidents,
        label: 'Incidents',
        icon: CupertinoIcons.exclamationmark_triangle,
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
  final roles = _roleNames(me);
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

Set<String> _roleNames(MeResponse me) => <String>{
  ...me.rolesInActiveTenant.map((r) => r.role),
  ...?me.activeMembership?.roleNames,
}.map((r) => r.toLowerCase()).toSet();

/// The family shell serves students too; this is only who pays for them.
bool isParent(MeResponse? me) =>
    me != null &&
    _roleNames(
      me,
    ).any((r) => r.contains('parent') || r.contains('guardian'));

/// The role whose shell the user sees: the first available role.
/// An administrator, librarian, or accountant has no dedicated
/// shell in section 4.2, so they get the teacher shell as the
/// closest operational shell. That is a gap for the brief owners,
/// not a permission: the server still decides what they may do.
AppRole roleFor(MeResponse? me) {
  final roles = availableRoles(me);
  return roles.first;
}

/// `TEACHER`, `CLASS_TEACHER` becomes `Teacher · Class teacher`.
String humanizeRoleNames(Iterable<String> names) => names
    .map((n) {
      final words = n.trim().replaceAll(RegExp(r'[_\-\s]+'), ' ').toLowerCase();
      return words.isEmpty ? words : words[0].toUpperCase() + words.substring(1);
    })
    .where((n) => n.isNotEmpty)
    .join(' · ');
