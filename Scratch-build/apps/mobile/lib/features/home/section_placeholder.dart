import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// The state a not-yet-built section is in. Every placeholder names
/// its state instead of pretending the feature exists (ADR-013).
enum SectionState {
  /// The section is a skeleton the next unit builds.
  planned,

  /// The backend endpoint exists only as a 501 stub in the contract.
  notImplemented,

  /// The section tried to load and failed.
  error,

  /// The section loaded and has nothing to show.
  empty,

  /// The device is offline.
  offline,
}

/// Shared loading / empty / error / offline / not-implemented states
/// for feature sections. Feature units reuse this instead of each
/// inventing its own empty screen, so the states stay consistent
/// across the app (spec §14: every direction shows realistic empty,
/// loading, error, permission-denied, offline, and success states).
///
/// An error state shows the failure's correlation ID as
/// `Reference: <id>` when one is carried, exactly as the
/// page-level ErrorState does, so support gets the same ID from a
/// section failure as from a page failure. The ID is shown, not
/// hidden, because support needs it verbatim.
class SectionPlaceholder extends StatelessWidget {
  const SectionPlaceholder({
    super.key,
    required this.title,
    required this.body,
    this.state = SectionState.planned,
    this.correlationId,
    this.onRetry,
  });

  final String title;
  final String body;
  final SectionState state;

  /// Echoed `X-Correlation-ID` of the failed request, for support.
  /// Only rendered for error states; null renders nothing.
  final String? correlationId;
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final icon = switch (state) {
      SectionState.planned => CupertinoIcons.wrench,
      SectionState.notImplemented => CupertinoIcons.hourglass,
      SectionState.error => CupertinoIcons.exclamationmark_circle,
      SectionState.empty => CupertinoIcons.tray,
      SectionState.offline => CupertinoIcons.wifi_slash,
    };
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            // Same look as EmptyState and ErrorState.
            Icon(
              icon,
              size: 48,
              color: state == SectionState.error
                  ? colors.statusDanger
                  : colors.textTextMuted,
            ),
            const SizedBox(height: 16),
            Text(
              title,
              textAlign: TextAlign.center,
              style: SchoolType.title.copyWith(
                fontSize: 18,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: 8),
            Text(
              body,
              textAlign: TextAlign.center,
              style: SchoolType.body.copyWith(color: colors.textTextSecondary),
            ),
            if (correlationId != null) ...[
              const SizedBox(height: 8),
              SelectableText(
                'Reference: $correlationId',
                style: Theme.of(context).textTheme.bodySmall,
                textAlign: TextAlign.center,
              ),
            ],
            if (onRetry != null) ...[
              const SizedBox(height: 16),
              FilledButton(onPressed: onRetry, child: const Text('Retry')),
            ],
          ],
        ),
      ),
    );
  }
}
