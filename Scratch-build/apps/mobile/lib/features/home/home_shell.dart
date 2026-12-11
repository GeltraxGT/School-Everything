import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../core/ui/aurora_backdrop.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_state.dart';
import '../../core/components/top_bar.dart';
import '../../core/navigation/app_role.dart';
import '../../core/navigation/app_router.dart';
import '../../core/navigation/navigation_scope.dart';
import '../../core/network/connectivity_monitor.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/ui/floating_pill_nav.dart';
import '../../core/ui/large_title.dart';
import '../../features/flows/post_notice_sheet.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../alerts/alerts_sheet.dart';

/// Home shell and navigation.
///
/// The shell is a thin frame around the router's
/// [StatefulNavigationShell]: the floating pill is the role's tab
/// table from [tabsForRole] (four icon-only items, CHANGES.md
/// §3.1), each tab keeps its own back stack because the branches
/// are a [StatefulShellRoute], and detail screens are routes
/// nested under their tab, never index lookups. There is no
/// label-based navigation left here: tabs are addressed by branch
/// index, details by path. Me is not a pill item: it stays a shell
/// branch opened from the top-right initials avatar.
///
/// The top bar carries the child and role switchers. Switching
/// either re-scopes every tab through [NavigationScope] without a
/// restart: the router redirect rewrites the current location with
/// the new child, and a role switch rebuilds the router with the
/// new role's branches.
///
/// The shell owns no socket of its own: the shared realtime socket
/// lives in [AppRouterDeps] (created in main) and is handed to the
/// chat pages by the router.
class HomeShell extends StatefulWidget {
  const HomeShell({
    super.key,
    required this.navigationShell,
    required this.deps,
    required this.scope,
    required this.role,
    required this.tabs,
  });

  final StatefulNavigationShell navigationShell;
  final AppRouterDeps deps;
  final NavigationScope scope;
  final AppRole role;
  final List<ShellTab> tabs;

  @override
  State<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends State<HomeShell> {
  ChatSocket get _socket => widget.deps.socket;
  AuthController get _auth => widget.deps.auth;
  ConnectivityMonitor get _connectivity => widget.deps.connectivity;

  @override
  void initState() {
    super.initState();
    unawaited(_socket.connect());
    _loadChildren();
  }

  /// Loads the parent's children once, to pick the default child
  /// for the scope. A failure is silent: the dashboard loads the
  /// same list and reports the error on its own card.
  Future<void> _loadChildren() async {
    if (widget.role != AppRole.family) return;
    try {
      final students = await AcademicRepository(
        apiClient: widget.deps.apiClient,
      ).fetchMyStudents();
      if (!mounted) return;
      if (widget.scope.selectedChildId == null && students.isNotEmpty) {
        widget.scope.selectChild(students.first.id);
      }
    } catch (_) {
      // Left to the dashboard, which shows the error on its card.
    }
  }

  /// Per tab root: has its large title scrolled away (phoneUI §2.1)?
  final Map<String, bool> _collapsed = {};

  void _setCollapsed(String path, bool value) {
    if (_collapsed[path] == value) return;
    setState(() => _collapsed[path] = value);
  }

  List<AppRole> get _availableRoles => availableRoles(_auth.me);

  @override
  Widget build(BuildContext context) {
    final location = GoRouterState.of(context).uri;
    if (isDetailWithOwnScaffold(location.path)) {
      // No second Scaffold: the detail page brings its own AppBar
      // and back arrow. A bare Material keeps the offstage branch
      // pages (which are built too) supplied with a Material
      // ancestor for their dropdowns and cards.
      return Material(child: widget.navigationShell);
    }
    final me = _auth.me;
    final name = me?.user.displayName.isNotEmpty == true
        ? me!.user.displayName
        : (me?.user.email ?? '');
    // A tab root's page draws its own large title (phoneUI §2.1), so
    // the bar stays empty there instead of repeating a greeting.
    final detailTitle = routeTitleFor(location);
    final tabLabel = [
      for (final t in widget.tabs)
        if (t.rootPath == location.path && t.rootPath != '/home') t.label,
      if (location.path == meTab.rootPath) meTab.label,
    ].firstOrNull;
    return AuroraBackdrop(
      child: Scaffold(
        extendBody: true,
        backgroundColor: Colors.transparent,
        appBar: AppBar(
          backgroundColor: Colors.transparent,
          surfaceTintColor: Colors.transparent,
          // Transparent bar can't infer contrast; pin it to the theme.
          systemOverlayStyle: Theme.of(context).brightness == Brightness.dark
              ? SystemUiOverlayStyle.light
              : SystemUiOverlayStyle.dark,
          scrolledUnderElevation: SchoolElevation.row,
          leading: isShellDetailLocation(location)
              ? BackButton(onPressed: () => context.pop())
              : null,
          title: detailTitle != null
              ? Text(detailTitle)
              : (tabLabel == null
                    ? const Text('')
                    : CollapsedBarTitle(
                        title: tabLabel,
                        collapsed: _collapsed[location.path] ?? false,
                      )),
          // The child switcher lives as avatar chips under "My Children"
          // (dashboard_page.dart) so this title is never truncated.
          // A pushed detail keeps its title readable: the shell's
          // round actions only sit on tab roots.
          actions: isShellDetailLocation(location)
              ? null
              : [
                  if (_availableRoles.length > 1)
                    _RoleSwitcher(
                      roles: _availableRoles,
                      selected: widget.scope.effectiveRole(me),
                      onSelected: (role) => widget.scope.selectRole(role),
                    ),
                  ShellTopBarActions(
                    displayName: name,
                    onQuickAction: () =>
                        _showQuickActionSheet(context, widget.role),
                    onAlerts: () => showAlertsSheet(context, widget.deps),
                    onAvatar: () => context.go('/me'),
                  ),
                ],
        ),
        body: Column(
          children: [
            StreamBuilder<bool>(
              stream: _connectivity.onConnectivityChanged,
              initialData: _connectivity.isOnline,
              builder: (context, snapshot) {
                if (snapshot.data == true) return const SizedBox.shrink();
                return Container(
                  width: double.infinity,
                  padding: const EdgeInsets.symmetric(
                    vertical: 8,
                    horizontal: 16,
                  ),
                  color: Theme.of(context).colorScheme.errorContainer,
                  child: const Text(
                    'You are offline. Changes will be queued and sent when you reconnect.',
                    textAlign: TextAlign.center,
                  ),
                );
              },
            ),
            Expanded(
              child: LargeTitleCollapseListener(
                onCollapsedChanged: (v) => _setCollapsed(location.path, v),
                child: widget.navigationShell,
              ),
            ),
          ],
        ),
        bottomNavigationBar: SafeArea(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(
              SchoolSpacing.lg,
              SchoolSpacing.sm,
              SchoolSpacing.lg,
              SchoolSpacing.md,
            ),
            child: Center(
              heightFactor: 1,
              child: FloatingPillNav(
                items: [
                  for (final tab in widget.tabs)
                    FloatingPillNavItem(
                      icon: tab.icon,
                      activeIcon: tab.activeIcon,
                      label: tab.label,
                    ),
                ],
                activeIndex: widget.navigationShell.currentIndex,
                onTap: widget.navigationShell.goBranch,
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// One entry in the role quick-action sheet: its label, icon, and
/// what a tap does. Every action opens a real screen or sheet.
typedef _QuickAction = ({String label, IconData icon, VoidCallback onTap});

List<_QuickAction> _quickActionsFor(BuildContext context, AppRole role) {
  void go(String location) => context.go(location);
  void push(String location) => unawaited(context.push(location));

  return switch (role) {
    AppRole.family => [
      (
        label: 'Link a child',
        icon: Icons.person_add_alt_outlined,
        onTap: () => push('/link-child'),
      ),
      (
        label: 'Apply leave',
        icon: Icons.event_busy_outlined,
        onTap: () => push('/leave/apply'),
      ),
      (
        label: 'Request out-pass',
        icon: Icons.directions_walk_outlined,
        onTap: () => push('/out-pass/new'),
      ),
      (
        label: 'Upload document',
        icon: Icons.upload_file_outlined,
        onTap: () => push('/upload-document'),
      ),
      (
        label: 'Pay fee',
        icon: Icons.payments_outlined,
        onTap: () => go('/fees'),
      ),
    ],
    AppRole.teacher => [
      (
        label: 'Mark attendance',
        icon: Icons.how_to_reg_outlined,
        onTap: () => go('/classes'),
      ),
      (
        label: 'Post notice',
        icon: Icons.campaign_outlined,
        onTap: () => unawaited(showPostNoticeSheet(context)),
      ),
    ],
    AppRole.warden => [
      (
        label: 'Review out-passes',
        icon: Icons.list_alt_outlined,
        onTap: () => go('/hostel/out-pass'),
      ),
      (
        label: 'Take roll call',
        icon: Icons.groups_outlined,
        onTap: () => go('/hostel/roll-call'),
      ),
    ],
    AppRole.driver => [
      (
        label: 'View route',
        icon: Icons.directions_bus_outlined,
        onTap: () => go('/routes'),
      ),
      (
        label: 'Report incident',
        icon: Icons.report_problem_outlined,
        onTap: () => go('/incidents'),
      ),
    ],
  };
}

/// The `+` quick-action sheet (CHANGES.md §3.1): the role's
/// actions from [_quickActionsFor]. A tap closes the sheet first,
/// then navigates to the action's screen.
Future<void> _showQuickActionSheet(BuildContext context, AppRole role) {
  final colors = schoolColorsOf(context);
  final actions = _quickActionsFor(context, role);
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    backgroundColor: colors.surfaceSurface,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.sheet),
      ),
    ),
    builder: (sheetContext) => SafeArea(
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const SizedBox(height: SchoolSpacing.sm),
            Center(
              child: Container(
                width: 36,
                height: 4,
                decoration: BoxDecoration(
                  color: colors.surfaceChip,
                  borderRadius: BorderRadius.circular(SchoolRadius.pill),
                ),
              ),
            ),
            Padding(
              padding: const EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                SchoolSpacing.sm,
                SchoolSpacing.lg,
                SchoolSpacing.sm,
              ),
              child: Text('Quick actions', style: SchoolType.title),
            ),
            for (final action in actions)
              ListTile(
                leading: Icon(action.icon),
                title: Text(action.label),
                onTap: () {
                  Navigator.of(sheetContext).pop();
                  action.onTap();
                },
              ),
            const SizedBox(height: SchoolSpacing.sm),
          ],
        ),
      ),
    ),
  );
}

class _RoleSwitcher extends StatelessWidget {
  const _RoleSwitcher({
    required this.roles,
    required this.selected,
    required this.onSelected,
  });

  final List<AppRole> roles;
  final AppRole selected;
  final ValueChanged<AppRole> onSelected;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(right: 4),
      child: DropdownButton<AppRole>(
        value: selected,
        underline: const SizedBox.shrink(),
        icon: const Icon(Icons.expand_more),
        items: [
          for (final role in roles)
            DropdownMenuItem(value: role, child: Text(role.name)),
        ],
        onChanged: (role) {
          if (role != null) onSelected(role);
        },
      ),
    );
  }
}
