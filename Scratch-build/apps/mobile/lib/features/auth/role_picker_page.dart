import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_state.dart';
import '../../core/components/components.dart';
import '../../core/navigation/app_role.dart';
import '../../core/navigation/navigation_scope.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../home/screen_states.dart';

/// Standalone role picker for `/role`. Roles come from the
/// session (`availableRoles`), never from a typed string: a role
/// the session does not hold cannot be picked. Each role is an
/// [ObjectCard] (title, blue blurb subtitle, initials avatar); the
/// current role carries a text "Current role" pill. Picking a role
/// re-scopes the shell through [NavigationScope] and returns Home.
class RolePickerPage extends StatelessWidget {
  const RolePickerPage({super.key, required this.auth, required this.scope});

  final AuthController auth;
  final NavigationScope scope;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final roles = availableRoles(auth.me);
    final current = scope.effectiveRole(auth.me);
    return TintScaffold(
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(height: SchoolSpacing.sm),
          Text(
            'Choose your role',
            style: SchoolType.display.copyWith(color: colors.textTextPrimary),
          ),
          SizedBox(height: SchoolSpacing.lg),
          Expanded(
            child: roles.isEmpty
                ? ScreenStates.empty(
                    title: 'No role on this account',
                    body:
                        'Your account has no role on this institution yet. Ask your school admin to check your roles.',
                  )
                : ListView.separated(
                    padding: EdgeInsets.only(bottom: SchoolSpacing.lg),
                    itemCount: roles.length,
                    separatorBuilder: (_, _) =>
                        SizedBox(height: SchoolSpacing.sm),
                    itemBuilder: (context, index) {
                      final role = roles[index];
                      final selected = role == current;
                      return ObjectCard(
                        title: _label(role),
                        linkSubtitle: _blurb(role),
                        trailingImage: InitialsAvatar(
                          name: _label(role),
                          size: SchoolSpacing.xxxl + SchoolSpacing.xl,
                        ),
                        status: selected
                            ? const StatusPill(
                                label: 'Current role',
                                kind: PillKind.success,
                              )
                            : null,
                        onTap: () {
                          scope.selectRole(role);
                          context.go('/home');
                        },
                      );
                    },
                  ),
          ),
        ],
      ),
    );
  }

  String _label(AppRole role) {
    return switch (role) {
      AppRole.family => 'Family',
      AppRole.teacher => 'Teacher',
      AppRole.warden => 'Warden',
      AppRole.driver => 'Transport',
    };
  }

  String _blurb(AppRole role) {
    return switch (role) {
      AppRole.family => 'Parent or student: Home, Learning, Fees, Messages.',
      AppRole.teacher => 'Classes, approvals, messages.',
      AppRole.warden => 'Hostel, approvals, messages.',
      AppRole.driver => 'Routes, incidents, messages.',
    };
  }
}
