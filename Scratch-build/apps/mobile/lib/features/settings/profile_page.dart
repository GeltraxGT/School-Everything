import 'package:flutter/material.dart';

import '../../core/auth/auth_state.dart';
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
  });

  final AuthController auth;
  final AuthRepository repository;
  final BiometricUnlock biometric;
  final SecureCredentialStore store;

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
