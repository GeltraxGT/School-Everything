import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/auth/auth_state.dart';
import '../../core/components/components.dart';
import '../../core/navigation/app_role.dart';
import '../../theme/theme_mode.dart';
import '../../core/auth/biometric_unlock.dart';
import '../../core/auth/auth_repository.dart';
import '../../core/storage/secure_credential_store.dart';
import '../auth/biometric_setting_tile.dart';
import '../auth/sessions_page.dart';

/// Profile and security settings. Shows the signed-in account, the
/// active institution and roles, the biometric unlock setting, the
/// device/session list, and sign-out.
class ProfilePage extends StatelessWidget {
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
  /// theme. See the wiring report for the one-line follow-up.
  final ThemeModeController? themeMode;

  @override
  Widget build(BuildContext context) {
    final me = auth.me;
    final membership = me?.activeMembership;
    return Scaffold(
      appBar: AppBar(title: const Text('Profile and security')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (me != null) ...[
            ListTile(
              title: Text(
                me.user.displayName.isEmpty ? me.user.email : me.user.displayName,
              ),
              subtitle: Text(me.user.email),
            ),
            if (membership != null)
              ListTile(
                title: Text(membership.tenantName),
                subtitle: Text(membership.roleNames.join(', ')),
              ),
            const Divider(),
          ],
          BiometricSettingTile(biometric: biometric, store: store),
          if (themeMode != null)
            ThemeModeSelector(controller: themeMode!),
          if (availableRoles(me).any((r) => r != AppRole.family))
            ListTile(
              title: const Text('Analytics'),
              subtitle: const Text(
                'School-wide enrollment, attendance, academic, finance, and hostel summaries.',
              ),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => context.go('/me/analytics'),
            ),
          ListTile(
            title: const Text('Devices and sessions'),
            subtitle: const Text('See signed-in devices and revoke any of them.'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (context) => SessionsPage(
                  repository: repository,
                  onSignedOut: () => auth.logout(),
                ),
              ),
            ),
          ),
          const Divider(),
          ListTile(
            title: const Text('Sign out'),
            leading: const Icon(Icons.logout),
            onTap: () async {
              await auth.logout();
              if (context.mounted) Navigator.of(context).pop();
            },
          ),
        ],
      ),
    );
  }
}
