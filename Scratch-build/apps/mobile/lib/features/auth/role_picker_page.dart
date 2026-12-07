import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_state.dart';
import '../../core/navigation/app_role.dart';
import '../../core/navigation/navigation_scope.dart';
import '../home/screen_states.dart';

/// Standalone role picker for `/role`. Roles come from the
/// session (`availableRoles`), never from a typed string: a role
/// the session does not hold cannot be picked. Picking a role
/// re-scopes the shell through [NavigationScope] and returns Home.
/// This replaces the old tenant-picker stand-in.
class RolePickerPage extends StatelessWidget {
  const RolePickerPage({
    super.key,
    required this.auth,
    required this.scope,
  });

  final AuthController auth;
  final NavigationScope scope;

  @override
  Widget build(BuildContext context) {
    final roles = availableRoles(auth.me);
    final current = scope.effectiveRole(auth.me);
    return Scaffold(
      appBar: AppBar(title: const Text('Choose your role')),
      body: roles.isEmpty
          ? ScreenStates.empty(
              title: 'No role on this account',
              body:
                  'Your account has no role on this institution yet. Ask your school admin to check your roles.',
            )
          : ListView.separated(
              padding: const EdgeInsets.all(16),
              itemCount: roles.length,
              separatorBuilder: (_, _) => const SizedBox(height: 8),
              itemBuilder: (context, index) {
                final role = roles[index];
                final selected = role == current;
                return Card(
                  child: ListTile(
                    title: Text(_label(role)),
                    subtitle: Text(_blurb(role)),
                    trailing: selected
                        ? const Icon(Icons.check_circle_outlined)
                        : const Icon(Icons.chevron_right),
                    onTap: () {
                      scope.selectRole(role);
                      context.go('/home');
                    },
                  ),
                );
              },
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
