import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_repository.dart';
import '../../core/auth/auth_state.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/components/components.dart';
import '../../core/models/models.dart';
import '../../core/navigation/app_role.dart';
import '../../core/storage/secure_credential_store.dart';
import '../../core/ui/caps_list.dart';
import '../../core/ui/editorial_tabs.dart';
import '../../core/ui/round_icon_button.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/tint_scaffold.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../auth/biometric_setting_tile.dart';
import '../auth/sessions_page.dart';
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
  });

  final AuthController auth;
  final AuthRepository repository;
  final BiometricUnlock biometric;
  final SecureCredentialStore store;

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

  Future<void> _signOut() async {
    await widget.auth.logout();
    if (!mounted) return;
    Navigator.of(context).maybePop();
  }

  void _openSessions() {
    Navigator.of(context).push(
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
    final colors = schoolColorsOf(context);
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
          body: ListView(
            padding: EdgeInsets.only(
              bottom: SchoolSpacing.xxxl + SchoolSpacing.lg + SchoolSpacing.lg,
            ),
            children: [
              SizedBox(height: SchoolSpacing.sm),
              // /me sits outside the tab shell (reached with go), so
              // it carries its own way back to Home.
              if (GoRouter.maybeOf(context) != null) ...[
                Align(
                  alignment: Alignment.centerLeft,
                  child: RoundIconButton(
                    icon: CupertinoIcons.chevron_back,
                    tooltip: 'Back',
                    onPressed: () => context.canPop()
                        ? context.pop()
                        : context.go('/home'),
                  ),
                ),
                SizedBox(height: SchoolSpacing.sm),
              ],
              Text(
                'Me',
                style: SchoolType.display.copyWith(color: colors.textTextPrimary),
              ),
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
    final colors = schoolColorsOf(context);
    if (me == null) return const SizedBox.shrink();
    final membership = me.activeMembership;
    final name = me.user.displayName.isEmpty ? me.user.email : me.user.displayName;
    final showAnalytics = availableRoles(me).any((r) => r != AppRole.family);
    final accountRows = <CapsListItem>[
      if (membership != null) CapsListItem(label: membership.tenantName),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          name,
          style: SchoolType.title.copyWith(color: colors.textTextPrimary),
        ),
        if (me.user.displayName.isNotEmpty) ...[
          SizedBox(height: SchoolSpacing.xs),
          Text(
            me.user.email,
            style: SchoolType.caption.copyWith(color: colors.textTextSecondary),
          ),
        ],
        if (membership != null && membership.roleNames.isNotEmpty) ...[
          SizedBox(height: SchoolSpacing.xs),
          Text(
            humanizeRoleNames(membership.roleNames),
            style: SchoolType.body.copyWith(
              color: colors.textLink,
              fontWeight: FontWeight.w500,
            ),
          ),
        ],
        SizedBox(height: SchoolSpacing.lg),
        CapsList(items: accountRows, rowHeight: kCapsRowHeight),
        if (showAnalytics) ...[
          SizedBox(height: SchoolSpacing.sm),
          CapsList(
            items: const [CapsListItem(label: 'Analytics')],
            rowHeight: kCapsRowHeight,
            onTap: (_) => context.go('/me/analytics'),
          ),
        ],
      ],
    );
  }

  Widget _childrenBody() {
    return ScreenStates.empty(
      title: 'No children linked',
      body: 'Children linked to your account appear on Home. Use + on Home to link one.',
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
          SizedBox(height: SchoolSpacing.lg),
        ],
        BiometricSettingTile(biometric: widget.biometric, store: widget.store),
        SizedBox(height: SchoolSpacing.lg),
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
