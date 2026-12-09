import 'dart:async';

import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_state.dart';
import '../../core/components/top_bar.dart';
import '../../core/models/models.dart';
import '../../core/navigation/app_role.dart';
import '../../core/navigation/app_router.dart';
import '../../core/navigation/navigation_scope.dart';
import '../../core/network/connectivity_monitor.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/ui/floating_pill_nav.dart';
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
  List<StudentRecord> _children = const [];
  bool _childrenLoaded = false;

  ChatSocket get _socket => widget.deps.socket;
  AuthController get _auth => widget.deps.auth;
  ConnectivityMonitor get _connectivity => widget.deps.connectivity;

  @override
  void initState() {
    super.initState();
    unawaited(_socket.connect());
    _loadChildren();
  }

  /// Loads the parent's children once, for the top-bar switcher.
  /// A failure leaves the switcher hidden instead of failing the
  /// shell: the dashboard loads the same list and reports the
  /// error on its own card.
  Future<void> _loadChildren() async {
    if (widget.role != AppRole.family) return;
    try {
      final students = await AcademicRepository(
        apiClient: widget.deps.apiClient,
      ).fetchMyStudents();
      if (!mounted) return;
      setState(() {
        _children = students;
        _childrenLoaded = true;
      });
      if (widget.scope.selectedChildId == null && students.isNotEmpty) {
        widget.scope.selectChild(students.first.id);
      }
    } catch (_) {
      if (!mounted) return;
      setState(() => _childrenLoaded = true);
    }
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
    final title =
        routeTitleFor(location) ?? (name.isEmpty ? 'School Platform' : name);
    return Scaffold(
      extendBody: true,
      appBar: AppBar(
        leading: isShellDetailLocation(location)
            ? BackButton(onPressed: () => context.pop())
            : null,
        title: Text(title),
        actions: [
          if (_childrenLoaded && _children.length > 1)
            _ChildSwitcher(
              children: _children,
              selectedId: widget.scope.selectedChildId,
              onSelected: (id) => widget.scope.selectChild(id),
            ),
          if (_availableRoles.length > 1)
            _RoleSwitcher(
              roles: _availableRoles,
              selected: widget.scope.effectiveRole(me),
              onSelected: (role) => widget.scope.selectRole(role),
            ),
          ShellTopBarActions(
            displayName: name,
            onQuickAction: () => _showQuickActionSheet(context, widget.role),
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
          Expanded(child: widget.navigationShell),
        ],
      ),
      bottomNavigationBar: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(
            SchoolSpacing.lg,
            SchoolSpacing.sm,
            SchoolSpacing.lg,
            SchoolSpacing.xl,
          ),
          child: Center(
            heightFactor: 1,
            child: FloatingPillNav(
              items: [
                for (final tab in widget.tabs)
                  FloatingPillNavItem(icon: tab.icon, label: tab.label),
              ],
              activeIndex: widget.navigationShell.currentIndex,
              onTap: widget.navigationShell.goBranch,
            ),
          ),
        ),
      ),
    );
  }
}

/// One entry in the role quick-action sheet: its label, icon, and
/// what a tap does. Actions whose screen does not exist yet close
/// the sheet and say so, instead of navigating nowhere.
typedef _QuickAction = ({
  String label,
  IconData icon,
  VoidCallback onTap,
});

List<_QuickAction> _quickActionsFor(BuildContext context, AppRole role) {
  void go(String location) => context.go(location);
  void push(String location) => unawaited(context.push(location));
  void notBuiltYet(String label) {
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text('$label is not built yet.')),
    );
  }

  return switch (role) {
    AppRole.family => [
      (
        label: 'Apply leave',
        icon: Icons.event_busy_outlined,
        onTap: () => notBuiltYet('Apply leave'),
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
        onTap: () => notBuiltYet('Post notice'),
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
/// then navigates or reports the action as not built yet.
Future<void> _showQuickActionSheet(BuildContext context, AppRole role) {
  final colors = schoolColorsOf(context);
  final actions = _quickActionsFor(context, role);
  return showModalBottomSheet<void>(
    context: context,
    backgroundColor: colors.surfaceSurface,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.sheet),
      ),
    ),
    builder: (sheetContext) => SafeArea(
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
  );
}

class _ChildSwitcher extends StatelessWidget {
  const _ChildSwitcher({
    required this.children,
    required this.selectedId,
    required this.onSelected,
  });

  final List<StudentRecord> children;
  final String? selectedId;
  final ValueChanged<String> onSelected;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(right: 4),
      child: DropdownButton<String>(
        value: children.any((s) => s.id == selectedId) ? selectedId : null,
        hint: const Text('Child'),
        underline: const SizedBox.shrink(),
        icon: const Icon(Icons.expand_more),
        items: [
          for (final child in children)
            DropdownMenuItem(value: child.id, child: Text(child.displayName)),
        ],
        onChanged: (id) {
          if (id != null) onSelected(id);
        },
      ),
    );
  }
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
