import 'dart:async';

import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import 'package:go_router/go_router.dart';

import '../../core/auth/auth_state.dart';
import '../../core/components/top_bar.dart';
import '../../core/navigation/app_role.dart';
import '../../core/navigation/app_router.dart';
import '../../core/navigation/navigation_scope.dart';
import '../../core/network/connectivity_monitor.dart';
import '../../core/realtime/chat_socket.dart';
import '../../core/ui/floating_pill_nav.dart';
import '../../core/ui/glass.dart';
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
    // Tab roots show their title here, level with the round buttons;
    // [ShellTitleScope] tells the page not to repeat it.
    final detailTitle = routeTitleFor(location);
    final tabLabel = [
      for (final t in widget.tabs)
        if (t.rootPath == location.path) t.label,
      if (location.path == meTab.rootPath) meTab.label,
    ].firstOrNull;
    final canvas = schoolColorsOf(context).surfaceBg;
    final onDetail = isShellDetailLocation(location);
    return Scaffold(
      extendBody: true,
      backgroundColor: canvas,
      appBar: AppBar(
        backgroundColor: canvas,
        toolbarHeight: onDetail ? null : 68,
        centerTitle: onDetail,
        titleSpacing: onDetail ? null : SchoolSpacing.lg,
        systemOverlayStyle: Theme.of(context).brightness == Brightness.dark
            ? SystemUiOverlayStyle.light
            : SystemUiOverlayStyle.dark,
        leading: onDetail ? BackButton(onPressed: () => context.pop()) : null,
        title: detailTitle != null
            ? Text(detailTitle)
            : location.path == '/home' && name.isNotEmpty
            ? ShellTitle(
                name.split(' ').first,
                eyebrow: greetingFor(DateTime.now()),
              )
            : ShellTitle(tabLabel ?? ''),
        // A pushed detail keeps its title readable: the round actions
        // only sit on tab roots.
        actions: onDetail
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
            child: ShellTitleScope(
              child: Stack(
                children: [
                  Positioned.fill(child: widget.navigationShell),
                  // Content dissolves under the bar instead of being
                  // cut by a hard line.
                  Positioned(
                    top: 0,
                    left: 0,
                    right: 0,
                    height: SchoolSpacing.md,
                    child: _EdgeFade(color: canvas, fromTop: true),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
      bottomNavigationBar: Stack(
        children: [
          Positioned.fill(child: _EdgeFade(color: canvas, fromTop: false)),
          SafeArea(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                SchoolSpacing.sm,
                SchoolSpacing.lg,
                0,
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
        ],
      ),
    );
  }
}

/// Fades scrolling content into the canvas at a floating bar's edge.
class _EdgeFade extends StatelessWidget {
  const _EdgeFade({required this.color, required this.fromTop});

  final Color color;
  final bool fromTop;

  @override
  Widget build(BuildContext context) => IgnorePointer(
    child: DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: fromTop ? Alignment.topCenter : Alignment.bottomCenter,
          end: fromTop ? Alignment.bottomCenter : Alignment.topCenter,
          colors: [
            color.withValues(alpha: fromTop ? 1 : 0.9),
            color.withValues(alpha: 0),
          ],
        ),
      ),
    ),
  );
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
        icon: CupertinoIcons.person_add,
        onTap: () => push('/link-child'),
      ),
      (
        label: 'Apply leave',
        icon: CupertinoIcons.calendar_badge_minus,
        onTap: () => push('/leave/apply'),
      ),
      (
        label: 'Request out-pass',
        icon: CupertinoIcons.arrow_right_square,
        onTap: () => push('/out-pass/new'),
      ),
      (
        label: 'Upload document',
        icon: CupertinoIcons.square_arrow_up,
        onTap: () => push('/upload-document'),
      ),
      (
        label: 'Pay fee',
        icon: CupertinoIcons.creditcard,
        onTap: () => go('/fees'),
      ),
    ],
    AppRole.teacher => [
      (
        label: 'Mark attendance',
        icon: CupertinoIcons.person_crop_circle_badge_checkmark,
        onTap: () => go('/classes'),
      ),
      (
        label: 'Post notice',
        icon: CupertinoIcons.doc_text,
        onTap: () => unawaited(showPostNoticeSheet(context)),
      ),
    ],
    AppRole.warden => [
      (
        label: 'Review out-passes',
        icon: CupertinoIcons.list_bullet,
        onTap: () => go('/hostel/out-pass'),
      ),
      (
        label: 'Take roll call',
        icon: CupertinoIcons.person_3,
        onTap: () => go('/hostel/roll-call'),
      ),
    ],
    AppRole.driver => [
      (
        label: 'View route',
        icon: CupertinoIcons.bus,
        onTap: () => go('/routes'),
      ),
      (
        label: 'Report incident',
        icon: CupertinoIcons.exclamationmark_triangle,
        onTap: () => go('/incidents'),
      ),
    ],
  };
}

/// The `+` quick-action sheet (CHANGES.md §3.1): the role's
/// actions from [_quickActionsFor]. A tap closes the sheet first,
/// then navigates to the action's screen.
Future<void> _showQuickActionSheet(BuildContext context, AppRole role) {
  final actions = _quickActionsFor(context, role);
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    backgroundColor: Colors.transparent,
    elevation: 0,
    barrierColor: Colors.black.withValues(alpha: 0.22),
    builder: (sheetContext) {
      final colors = schoolColorsOf(sheetContext);
      return SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(
            SchoolSpacing.sm,
            0,
            SchoolSpacing.sm,
            SchoolSpacing.sm,
          ),
          child: Glass(
            fillAlpha: 0.78,
            shape: RoundedSuperellipseBorder(
              borderRadius: BorderRadius.circular(SchoolRadius.sheet + 6),
            ),
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(SchoolSpacing.lg),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding: const EdgeInsets.fromLTRB(
                      SchoolSpacing.xs,
                      SchoolSpacing.xs,
                      SchoolSpacing.xs,
                      SchoolSpacing.md,
                    ),
                    child: Text(
                      'Quick actions',
                      style: SchoolType.title.copyWith(
                        fontWeight: FontWeight.w700,
                        color: colors.textTextPrimary,
                      ),
                    ),
                  ),
                  for (final action in actions)
                    ListTile(
                      contentPadding: const EdgeInsets.symmetric(
                        horizontal: SchoolSpacing.xs,
                      ),
                      minTileHeight: 58,
                      leading: IconBadge(
                        icon: action.icon,
                        color: colors.brandPrimary,
                        size: 38,
                      ),
                      title: Text(action.label),
                      trailing: Icon(
                        CupertinoIcons.chevron_right,
                        size: 16,
                        color: colors.textTextMuted,
                      ),
                      onTap: () {
                        Navigator.of(sheetContext).pop();
                        action.onTap();
                      },
                    ),
                ],
              ),
            ),
          ),
        ),
      );
    },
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
        icon: const Icon(CupertinoIcons.chevron_down),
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
