import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_repository.dart';
import '../../core/auth/auth_state.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/components/components.dart';
import '../../core/format/dates.dart';
import '../../core/models/models.dart';
import '../../core/navigation/app_role.dart';
import '../../core/storage/secure_credential_store.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/caps_list.dart';
import '../../core/ui/editorial_tabs.dart';
import '../../core/ui/glass.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/initials_avatar.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/sky.dart';
import '../../core/ui/tint_scaffold.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../auth/biometric_setting_tile.dart';
import '../academics/academic_repository.dart';
import '../auth/sessions_page.dart';
import '../flows/guardians_repository.dart';
import '../home/screen_states.dart';

/// Me / profile (phoneUI §1, ref 13). A large title, then editorial
/// caps tabs (ACCOUNT / CHILDREN / APP). Each tab body is airy
/// [CapsList] rows at 56pt. The APP tab holds the theme picker, the
/// biometric toggle, Devices and sessions, and Sign out as the last
/// row in the danger colour.
class ProfilePage extends StatefulWidget {
  const ProfilePage({
    super.key,
    required this.auth,
    required this.repository,
    required this.biometric,
    required this.store,
    this.themeMode,
    this.apiClient,
  });

  final AuthController auth;
  final AuthRepository repository;
  final BiometricUnlock biometric;
  final SecureCredentialStore store;

  /// Loads the linked children. Null in tests that do not need them.
  final ApiClient? apiClient;

  /// The app-wide theme controller, when the app wires it in.
  /// Null until main passes it through the router deps: the
  /// selector only renders when a real controller is present,
  /// never a throwaway one, so a tap actually changes the app
  /// theme.
  final ThemeModeController? themeMode;

  static const List<String> tabNames = ['Account', 'Children', 'App'];

  @override
  State<ProfilePage> createState() => _ProfilePageState();
}

class _ProfilePageState extends State<ProfilePage> {
  static const String _accountTab = 'Account';
  static const String _childrenTab = 'Children';
  static const String _appTab = 'App';

  static const int _devicesRow = 0;
  static const int _signOutRow = 1;

  int _tab = 0;

  // Kept in state so a rebuild does not refetch.
  late Future<List<_Child>>? _children = _loadChildren();

  Future<List<_Child>>? _loadChildren() {
    if (widget.apiClient == null) return null;
    final repo = AcademicRepository(apiClient: widget.apiClient!);
    Future<_Child> withClass(StudentRecord s) async {
      try {
        final week = await repo.fetchStudentTimetable(s.id);
        return (record: s, className: week.className);
      } catch (_) {
        return (record: s, className: '');
      }
    }

    return repo.fetchMyStudents().then(
      (all) => Future.wait(all.map(withClass)),
    );
  }

  late final Future<List<_Fact>> _facts = _loadFacts();

  /// What the server knows about this person beyond the session: the
  /// phone number of a parent, the classes and subjects of a teacher.
  /// Anything it does not know, or will not share, is left out.
  Future<List<_Fact>> _loadFacts() async {
    final api = widget.apiClient;
    final me = widget.auth.me;
    if (api == null || me == null) return const [];
    final roles = availableRoles(me);
    try {
      if (roles.contains(AppRole.teacher)) {
        final week = (await AcademicRepository(
          apiClient: api,
        ).fetchStaffTimetable(me.user.id)).periods;
        String list(Iterable<String> names) =>
            (names.where((n) => n.isNotEmpty && n != 'Class').toSet().toList()
                  ..sort())
                .join(', ');
        return [
          (
            icon: CupertinoIcons.book,
            label: 'Subjects',
            value: list(week.map((p) => p.subject)),
          ),
          (
            icon: CupertinoIcons.person_2,
            label: 'Classes',
            value: list(week.map((p) => p.detail)),
          ),
          (
            icon: CupertinoIcons.calendar,
            label: 'Periods a week',
            value: week.isEmpty ? '' : '${week.length}',
          ),
        ];
      }
      if (roles.contains(AppRole.family)) {
        final mine = (await GuardiansRepository(
          apiClient: api,
        ).fetchGuardians()).where((g) => g.userId == me.user.id);
        return [
          (
            icon: CupertinoIcons.phone,
            label: 'Phone',
            value: mine.firstOrNull?.phone ?? '',
          ),
        ];
      }
    } catch (_) {
      // The page still shows the account itself.
    }
    return const [];
  }

  Future<void> _signOut() async {
    await widget.auth.logout();
    if (!mounted) return;
    Navigator.of(context).maybePop();
  }

  void _openSessions() {
    Navigator.of(context, rootNavigator: true).push(
      MaterialPageRoute<void>(
        builder: (context) => SessionsPage(
          repository: widget.repository,
          onSignedOut: () => widget.auth.logout(),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.auth,
      builder: (context, _) {
        final me = widget.auth.me;
        // Children only make sense for a family role.
        final tabs = [
          _accountTab,
          if (availableRoles(me).contains(AppRole.family)) _childrenTab,
          _appTab,
        ];
        final tabIndex = _tab < tabs.length ? _tab : 0;
        return TintScaffold(
          title: 'Me',
          // /me sits outside the tab shell (reached with go), so
          // it carries its own way back to Home.
          onBack: GoRouter.maybeOf(context) == null
              ? null
              : () => context.canPop() ? context.pop() : context.go('/home'),
          body: ListView(
            padding: EdgeInsets.only(bottom: SchoolSpacing.xxl),
            children: [
              SizedBox(height: SchoolSpacing.lg),
              EditorialTabs(
                tabs: tabs,
                selectedIndex: tabIndex,
                onSelected: (i) => setState(() => _tab = i),
              ),
              SizedBox(height: SchoolSpacing.xl),
              AnimatedSwitcher(
                duration: motionDur(context, SchoolMotion.push),
                switchInCurve: kMotionEasing,
                switchOutCurve: kMotionEasing,
                child: KeyedSubtree(
                  key: ValueKey<String>(tabs[tabIndex]),
                  child: switch (tabs[tabIndex]) {
                    _childrenTab => _childrenBody(),
                    _appTab => _appBody(context, me),
                    _ => _accountBody(context, me),
                  },
                ),
              ),
            ],
          ),
        );
      },
    );
  }

  Widget _accountBody(BuildContext context, MeResponse? me) {
    if (me == null) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final membership = me.activeMembership;
    final name = me.user.displayName.isEmpty
        ? me.user.email
        : me.user.displayName;
    final showAnalytics = availableRoles(me).any((r) => r != AppRole.family);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        HomeCard(
          child: Row(
            children: [
              ExcludeSemantics(child: InitialsAvatar(name: name, size: 64)),
              const SizedBox(width: SchoolSpacing.lg),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      name,
                      style: SchoolType.title.copyWith(
                        fontWeight: FontWeight.w600,
                        color: colors.textTextPrimary,
                      ),
                    ),
                    if (membership != null &&
                        membership.roleNames.isNotEmpty) ...[
                      const SizedBox(height: SchoolSpacing.sm),
                      SoftPill(humanizeRoleNames(membership.roleNames)),
                    ],
                  ],
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: SchoolSpacing.sm),
        FutureBuilder<List<_Fact>>(
          future: _facts,
          builder: (context, snapshot) => _FactsCard([
            (
              icon: CupertinoIcons.building_2_fill,
              label: 'School',
              value: membership?.tenantName ?? '',
            ),
            (
              icon: CupertinoIcons.envelope,
              label: 'Email',
              value: me.user.email,
            ),
            ...?snapshot.data,
          ]),
        ),
        if (showAnalytics) ...[
          const SizedBox(height: SchoolSpacing.sm),
          CapsList(
            items: const [CapsListItem(label: 'Analytics')],
            rowHeight: kCapsRowHeight,
            onTap: (_) => context.push('/me/analytics'),
          ),
        ],
      ],
    );
  }

  Widget _noChildren() => ScreenStates.empty(
    title: 'No children linked',
    body:
        'Children linked to your account appear on Home. Use + on Home to link one.',
  );

  Widget _childrenBody() {
    final request = _children;
    if (request == null) return _noChildren();
    return FutureBuilder<List<_Child>>(
      future: request,
      builder: (context, snapshot) {
        // The loading and offline states need a bounded height here.
        if (snapshot.connectionState != ConnectionState.done) {
          return SizedBox(height: 400, child: ScreenStates.loading());
        }
        if (snapshot.hasError) {
          return SizedBox(
            height: 400,
            child: ScreenStates.error(
              toApiError(snapshot.error!),
              onRetry: () => setState(() {
                _children = _loadChildren();
              }),
            ),
          );
        }
        final children = snapshot.data ?? const <_Child>[];
        if (children.isEmpty) return _noChildren();
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final (i, child) in children.indexed) ...[
              if (i > 0) const SizedBox(height: SchoolSpacing.sm),
              _ChildCard(
                child: child,
                onTap: () => context.push('/students/${child.record.id}'),
              ),
            ],
          ],
        );
      },
    );
  }

  Widget _appBody(BuildContext context, MeResponse? me) {
    final colors = schoolColorsOf(context);
    final themeController = widget.themeMode;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (themeController != null) ...[
          Text(
            'Appearance',
            style: SchoolType.caption.copyWith(color: colors.textTextSecondary),
          ),
          SizedBox(height: SchoolSpacing.sm),
          ThemeModeSelector(controller: themeController),
          SizedBox(height: SchoolSpacing.xl),
        ],
        BiometricSettingTile(biometric: widget.biometric, store: widget.store),
        SizedBox(height: SchoolSpacing.sm),
        CapsList(
          rowHeight: kCapsRowHeight,
          items: const [
            CapsListItem(label: 'Devices and sessions'),
            CapsListItem(label: 'Sign out', isDanger: true),
          ],
          onTap: (row) {
            if (row == _devicesRow) {
              _openSessions();
            } else if (row == _signOutRow) {
              _signOut();
            }
          },
        ),
      ],
    );
  }
}

typedef _Child = ({StudentRecord record, String className});
typedef _Fact = ({IconData icon, String label, String value});

/// The known facts, one per row. A row without a value is not drawn.
class _FactsCard extends StatelessWidget {
  const _FactsCard(this.facts);

  final List<_Fact> facts;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final known = facts.where((f) => f.value.trim().isNotEmpty).toList();
    return HomeCard(
      child: AnimatedSize(
        duration: motionDur(context, SchoolMotion.push),
        curve: kEaseOut,
        alignment: Alignment.topCenter,
        child: Column(
          children: [
            for (final (i, f) in known.indexed) ...[
              if (i > 0) const SizedBox(height: SchoolSpacing.lg),
              MergeSemantics(
                child: Row(
                  children: [
                    IconBadge(icon: f.icon, color: c.brandPrimary, size: 44),
                    const SizedBox(width: SchoolSpacing.md),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            f.label,
                            style: SchoolType.caption.copyWith(
                              color: c.textTextSecondary,
                            ),
                          ),
                          Text(
                            f.value,
                            style: SchoolType.body.copyWith(
                              fontSize: 16,
                              fontWeight: FontWeight.w500,
                              color: c.textTextPrimary,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _ChildCard extends StatelessWidget {
  const _ChildCard({required this.child, required this.onTap});

  final _Child child;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final s = child.record;
    final lines = [
      [
        if (child.className.isNotEmpty) child.className,
        if (s.rollNumber != null) 'Roll ${s.rollNumber}',
      ].join(' · '),
      if (s.admissionNumber != null) 'Admission no. ${s.admissionNumber}',
      if (s.dateOfBirth != null) 'Born ${formatIsoDate(s.dateOfBirth!)}',
    ].where((l) => l.isNotEmpty).toList();
    return HomeCard(
      onTap: onTap,
      semanticsLabel: '${[s.displayName, ...lines].join(', ')}. Open details',
      child: Row(
        children: [
          SchoolIllustrations.avatarImage(s.id, size: 48),
          const SizedBox(width: SchoolSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  s.displayName,
                  style: SchoolType.body.copyWith(
                    fontSize: 16,
                    fontWeight: FontWeight.w600,
                    color: c.textTextPrimary,
                  ),
                ),
                for (final line in lines) ...[
                  const SizedBox(height: SchoolSpacing.xs),
                  Text(
                    line,
                    style: SchoolType.caption.copyWith(
                      color: c.textTextSecondary,
                    ),
                  ),
                ],
              ],
            ),
          ),
          Icon(CupertinoIcons.chevron_right, size: 16, color: c.textTextMuted),
        ],
      ),
    );
  }
}
