import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/navigation/app_router.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../notifications/inbox_page.dart';

/// The Alerts inbox as a full-height sheet (CHANGES.md §3.1).
///
/// The bell in the shell top bar opens this instead of navigating:
/// the inbox is the same [InboxPage] the `/messages/alerts` route
/// shows, so no second inbox exists. A notification whose deep
/// link points at a conversation closes the sheet first, then
/// navigates to the thread.
Future<void> showAlertsSheet(
  BuildContext context,
  AppRouterDeps deps,
) {
  final colors = schoolColorsOf(context);
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    backgroundColor: colors.surfaceSurface,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.sheet),
      ),
    ),
    builder: (sheetContext) => SizedBox(
      height: MediaQuery.of(sheetContext).size.height,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const SizedBox(height: SchoolSpacing.sm),
          Center(
            child: Container(
              width: 36,
              height: 4,
              decoration: BoxDecoration(
                color: colors.surfaceChip,
                borderRadius: BorderRadius.circular(SchoolRadius.pill),
              ),
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(
              SchoolSpacing.lg,
              SchoolSpacing.sm,
              SchoolSpacing.sm,
              0,
            ),
            child: Row(
              children: [
                Text('Alerts', style: SchoolType.title),
                const Spacer(),
                IconButton(
                  icon: const Icon(CupertinoIcons.xmark),
                  tooltip: 'Close alerts',
                  onPressed: () => Navigator.of(sheetContext).pop(),
                ),
              ],
            ),
          ),
          Expanded(
            child: InboxPage(
              apiClient: deps.apiClient,
              notificationService: deps.notificationService,
              biometric: deps.biometric,
              onOpenConversation: (conversationId) {
                Navigator.of(sheetContext).pop();
                GoRouter.of(context).go('/messages/$conversationId');
              },
            ),
          ),
        ],
      ),
    ),
  );
}
