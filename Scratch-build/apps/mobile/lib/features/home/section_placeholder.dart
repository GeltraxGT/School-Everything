import 'package:flutter/material.dart';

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
class SectionPlaceholder extends StatelessWidget {
  const SectionPlaceholder({
    super.key,
    required this.title,
    required this.body,
    this.state = SectionState.planned,
    this.onRetry,
  });

  final String title;
  final String body;
  final SectionState state;
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    final icon = switch (state) {
      SectionState.planned => Icons.construction_outlined,
      SectionState.notImplemented => Icons.hourglass_empty,
      SectionState.error => Icons.error_outline,
      SectionState.empty => Icons.inbox_outlined,
      SectionState.offline => Icons.wifi_off_outlined,
    };
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 48),
            const SizedBox(height: 16),
            Text(title, style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(height: 8),
            Text(body, textAlign: TextAlign.center),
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
