import 'package:flutter/material.dart';

import '../../core/auth/auth_state.dart';
import '../../core/models/models.dart';

/// Tenant picker. Shown when the session has no active tenant,
/// which happens when the user holds more than one active
/// membership. Each row is a membership the server returned; the
/// user picks one and the app switches the session's active tenant
/// through the sanctioned endpoint (ADR-011). Suspended
/// memberships cannot be selected.
class TenantSelectPage extends StatelessWidget {
  const TenantSelectPage({super.key, required this.auth});

  final AuthController auth;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Choose your institution')),
      body: ListenableBuilder(
        listenable: auth,
        builder: (context, _) {
          final me = auth.me;
          final memberships = me?.memberships ?? const <Membership>[];
          final active = memberships.where((m) => m.isActive).toList();
          if (active.isEmpty) {
            return const Center(
              child: Padding(
                padding: EdgeInsets.all(24),
                child: Text(
                  'Your account has no active institution membership yet. '
                  'Ask your institution administrator to invite you.',
                  textAlign: TextAlign.center,
                ),
              ),
            );
          }
          return ListView.separated(
            padding: const EdgeInsets.all(16),
            itemCount: active.length,
            separatorBuilder: (_, _) => const SizedBox(height: 8),
            itemBuilder: (context, index) {
              final membership = active[index];
              final roles = membership.roleNames.join(', ');
              return Card(
                child: ListTile(
                  title: Text(
                    membership.tenantName.isEmpty
                        ? 'Institution'
                        : membership.tenantName,
                  ),
                  subtitle: roles.isEmpty ? null : Text(roles),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => auth.selectTenant(membershipId: membership.id),
                ),
              );
            },
          );
        },
      ),
    );
  }
}
