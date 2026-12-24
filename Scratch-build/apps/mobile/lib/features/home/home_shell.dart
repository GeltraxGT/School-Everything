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
import '../../core/ui/motion.dart';
import '../../core/ui/pickers.dart';
import '../../core/ui/sky.dart';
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

  /// A tab remembers the address it was left at, with the child chosen
  /// then. Open it with the child chosen now.
  void _openTab(int i) {
    final path = widget.tabs[i].rootPath;
    final child = widget.scope.selectedChildId;
    if (child == null || !isChildScoped(path)) {
      widget.navigationShell.goBranch(i);
    } else {
      context.go('$path?child=${Uri.encodeQueryComponent(child)}');
    }
  }

  List<AppRole> get _availableRoles => availableRoles(_auth.me);

  @override
  Widget build(BuildContext context) {
    // The shell only ever draws tab roots: details cover it on the root
    // navigator. Read the tab from the shell, never from the URL, so the
    // screen under a swipe-back keeps its own header.
    final tab = widget.tabs[widget.navigationShell.currentIndex];
    final me = _auth.me;
    final name = me?.user.displayName.isNotEmpty == true
        ? me!.user.displayName
        : (me?.user.email ?? '');
    // Tab roots show their title here, level with the round buttons;
    // [ShellTitleScope] tells the page not to repeat it.
    final c = schoolColorsOf(context);
    final home = tab.rootPath == '/home';
    final scaffold = Scaffold(
      extendBody: true,
      backgroundColor: Colors.transparent,
      appBar: AppBar(
        backgroundColor: Colors.transparent,
        toolbarHeight: 68,
        centerTitle: false,
        titleSpacing: SchoolSpacing.lg,
        systemOverlayStyle: SystemUiOverlayStyle.light,
        title: home && name.isNotEmpty
            ? ShellTitle(
                name.split(' ').first,
                eyebrow: greetingFor(DateTime.now()),
                color: c.skyOn,
              )
            : ShellTitle(tab.label, color: c.skyOn),
        actions: [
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
            onAvatar: () => context.push('/me'),
          ),
        ],
      ),
      body: Column(
        children: [
          StreamBuilder<bool>(
            stream: _connectivity.onConnectivityChanged,
            initialData: _connectivity.isOnline,
            builder: (context, snapshot) {
              return AnimatedSize(
                duration: motionDur(context, SchoolMotion.push),
                curve: kMotionEasing,
                alignment: Alignment.topCenter,
                child: snapshot.data == true
                    ? const SizedBox(width: double.infinity)
                    : const _OfflineNote(),
              );
            },
          ),
          Expanded(
            child: ShellTitleScope(
              child: home
                  ? widget.navigationShell
                  : Padding(
                      padding: const EdgeInsets.only(top: SchoolSpacing.sm),
                      child: SkyPanel(
                        color: c.skyCanvas,
                        // Pages start 16 down, so with this the first
                        // content clears the round corners by 24.
                        child: Padding(
                          padding: const EdgeInsets.only(top: SchoolSpacing.sm),
                          child: widget.navigationShell,
                        ),
                      ),
                    ),
            ),
          ),
        ],
      ),
      bottomNavigationBar: Stack(
        children: [
          Positioned.fill(child: _EdgeFade(color: c.skyCanvas)),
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
                  onTap: _openTab,
                ),
              ),
            ),
          ),
        ],
      ),
    );
    return SkyBackground(child: scaffold);
  }
}

/// Says the phone is offline without alarming: it is not the user's fault
/// and nothing is lost. Red is kept for what they must act on.
class _OfflineNote extends StatelessWidget {
  const _OfflineNote();

  @override
  Widget build(BuildContext context) {
    final ink = schoolColorsOf(context).skyOn;
    return Semantics(
      liveRegion: true,
      container: true,
      child: Container(
        margin: const EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          0,
          SchoolSpacing.lg,
          SchoolSpacing.sm,
        ),
        padding: const EdgeInsets.symmetric(
          vertical: SchoolSpacing.sm,
          horizontal: SchoolSpacing.lg,
        ),
        // The same glass as the round buttons above it.
        decoration: BoxDecoration(
          color: ink.withValues(alpha: 0.16),
          border: Border.all(color: ink.withValues(alpha: 0.28)),
          borderRadius: BorderRadius.circular(SchoolRadius.card),
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(CupertinoIcons.wifi_slash, size: 16, color: ink),
            const SizedBox(width: SchoolSpacing.sm),
            Flexible(
              child: Text(
                'No internet. Showing what loaded last.',
                style: SchoolType.caption.copyWith(color: ink),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Fades scrolling content into the canvas at a floating bar's edge.
class _EdgeFade extends StatelessWidget {
  const _EdgeFade({required this.color});

  final Color color;

  @override
  Widget build(BuildContext context) => IgnorePointer(
    child: DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.bottomCenter,
          end: Alignment.topCenter,
          // Solid up to the middle of the pill, so no text shows below it.
          colors: [color, color, color.withValues(alpha: 0)],
          stops: const [0, 0.6, 1],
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
        label: 'Fees due',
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
        label: 'Enter marks',
        icon: CupertinoIcons.square_pencil,
        onTap: () => push('/enter-marks'),
      ),
      (
        label: 'My timetable',
        icon: CupertinoIcons.calendar,
        onTap: () => push('/my-timetable'),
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
Future<void> _showQuickActionSheet(BuildContext context, AppRole role) async {
  final actions = _quickActionsFor(context, role);
  final i = await showChoiceSheet(
    context,
    title: 'Quick actions',
    options: [for (final a in actions) (icon: a.icon, label: a.label)],
  );
  if (i != null && context.mounted) actions[i].onTap();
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

  static String _name(AppRole role) => switch (role) {
    AppRole.family => 'Family',
    AppRole.teacher => 'Teacher',
    AppRole.warden => 'Warden',
    AppRole.driver => 'Driver',
  };

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    return Padding(
      padding: const EdgeInsets.only(right: SchoolSpacing.xs),
      child: Pressable(
        onTap: () async {
          final i = await showOptionSheet(
            context,
            title: 'Use the app as',
            options: [for (final role in roles) _name(role)],
            selected: roles.indexOf(selected),
          );
          if (i != null && roles[i] != selected) onSelected(roles[i]);
        },
        semanticsLabel: 'Role: ${_name(selected)}. Change',
        child: SizedBox(
          height: 48,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                _name(selected),
                style: SchoolType.body.copyWith(color: c.skyOn),
              ),
              const SizedBox(width: SchoolSpacing.xs),
              Icon(CupertinoIcons.chevron_down, size: 16, color: c.skyOn),
            ],
          ),
        ),
      ),
    );
  }
}
