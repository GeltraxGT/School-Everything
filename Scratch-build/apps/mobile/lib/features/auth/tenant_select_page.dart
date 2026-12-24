import 'package:flutter/material.dart';

import '../../core/auth/auth_state.dart';
import '../../core/models/models.dart';
import '../../core/ui/ui.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../campus/campus_widgets.dart' show humanizeStatus;
import '../home/screen_states.dart';

/// Tenant picker. Shown when the session has no active tenant,
/// which happens when the user holds more than one active
/// membership. Each institution is an [ObjectCard]: school name as
/// the title, the roles as the blue subtitle, and an initials
/// avatar on the right. The user picks one and the app switches the
/// session's active tenant through the sanctioned endpoint
/// (ADR-011). Suspended memberships cannot be selected.
class TenantSelectPage extends StatelessWidget {
  const TenantSelectPage({super.key, required this.auth});

  final AuthController auth;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return TintScaffold(
      body: ListenableBuilder(
        listenable: auth,
        builder: (context, _) {
          final me = auth.me;
          final memberships = me?.memberships ?? const <Membership>[];
          final active = memberships.where((m) => m.isActive).toList();
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SizedBox(height: SchoolSpacing.sm),
              Text(
                'Choose your institution',
                style: SchoolType.display.copyWith(
                  color: colors.textTextPrimary,
                ),
              ),
              SizedBox(height: SchoolSpacing.lg),
              Expanded(
                child: active.isEmpty
                    ? ScreenStates.empty(
                        title: 'No active institution',
                        body:
                            'Your account has no active institution membership yet. '
                            'Ask your institution administrator to invite you.',
                      )
                    : ListView.separated(
                        padding: EdgeInsets.only(bottom: SchoolSpacing.lg),
                        itemCount: active.length,
                        separatorBuilder: (_, _) =>
                            SizedBox(height: SchoolSpacing.sm),
                        itemBuilder: (context, index) {
                          final membership = active[index];
                          final name = membership.tenantName.isEmpty
                              ? 'Institution'
                              : membership.tenantName;
                          final roles = membership.roleNames
                              .map(humanizeStatus)
                              .join(', ');
                          return ObjectCard(
                            title: name,
                            linkSubtitle: roles.isEmpty ? null : roles,
                            trailingImage: InitialsAvatar(
                              name: name,
                              size: SchoolSpacing.xxxl + SchoolSpacing.xl,
                            ),
                            onTap: () =>
                                auth.selectTenant(membershipId: membership.id),
                          );
                        },
                      ),
              ),
            ],
          );
        },
      ),
    );
  }
}
