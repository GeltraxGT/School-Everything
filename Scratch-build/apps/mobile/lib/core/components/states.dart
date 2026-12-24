import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Shared screen states (brief section 7). Every state names what
/// happened, what the user can do next, and, for errors, a
/// correlation ID for support. Loading is a skeleton, never a bare
/// spinner: a spinner gives no sense of what is coming.
///
/// The §6.2 line illustrations replace the plain icon wherever
/// the state has a matching one: [EmptyState] takes an
/// [illustration] widget (empty messages), [ErrorState] takes
/// one for the offline case. [PermissionDeniedState] shows the lock
/// icon: its artwork has an opaque ground that reads as a tile.
///
/// Empty state: explains why there is nothing and offers the next action.
class EmptyState extends StatelessWidget {
  const EmptyState({
    super.key,
    required this.title,
    required this.body,
    this.actionLabel,
    this.onAction,
    this.icon = CupertinoIcons.tray,
    this.illustration,
  });

  final String title;
  final String body;
  final String? actionLabel;
  final VoidCallback? onAction;
  final IconData icon;
  final Widget? illustration;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Center(
      child: Padding(
        padding: EdgeInsets.all(SchoolSpacing.xl),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (illustration != null)
              SizedBox(height: 120, child: illustration)
            else
              Icon(icon, size: SchoolSpacing.xxxl, color: colors.textTextMuted),
            SizedBox(height: SchoolSpacing.lg),
            Text(
              title,
              style: SchoolType.title.copyWith(
                fontSize: 18,
                fontWeight: FontWeight.w600,
              ),
              textAlign: TextAlign.center,
            ),
            SizedBox(height: SchoolSpacing.sm),
            Text(
              body,
              style: SchoolType.body.copyWith(color: colors.textTextSecondary),
              textAlign: TextAlign.center,
            ),
            if (actionLabel != null && onAction != null) ...[
              SizedBox(height: SchoolSpacing.lg),
              FilledButton(onPressed: onAction, child: Text(actionLabel!)),
            ],
          ],
        ),
      ),
    );
  }
}

/// Error state: plain message, retry, and the correlation ID.
/// The ID is shown, not hidden, because support needs it verbatim.
class ErrorState extends StatelessWidget {
  const ErrorState({
    super.key,
    required this.title,
    required this.message,
    this.correlationId,
    this.onRetry,
    this.illustration,
  });

  final String title;
  final String message;
  final String? correlationId;
  final VoidCallback? onRetry;
  final Widget? illustration;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Center(
      child: Padding(
        padding: EdgeInsets.all(SchoolSpacing.xl),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (illustration != null)
              SizedBox(height: 120, child: illustration)
            else
              Icon(
                CupertinoIcons.exclamationmark_circle,
                size: SchoolSpacing.xxxl,
                color: colors.statusDanger,
              ),
            SizedBox(height: SchoolSpacing.lg),
            Text(
              title,
              style: SchoolType.title.copyWith(
                fontSize: 18,
                fontWeight: FontWeight.w600,
              ),
              textAlign: TextAlign.center,
            ),
            SizedBox(height: SchoolSpacing.sm),
            Text(
              message,
              style: SchoolType.body.copyWith(color: colors.textTextSecondary),
              textAlign: TextAlign.center,
            ),
            if (correlationId != null) ...[
              SizedBox(height: SchoolSpacing.sm),
              SelectableText(
                'Reference: $correlationId',
                style: SchoolType.caption.copyWith(color: colors.textTextMuted),
                textAlign: TextAlign.center,
              ),
            ],
            if (onRetry != null) ...[
              SizedBox(height: SchoolSpacing.lg),
              FilledButton(onPressed: onRetry, child: const Text('Retry')),
            ],
          ],
        ),
      ),
    );
  }
}

/// No-permission state: names the missing access and the next step
/// instead of showing a blank screen or a generic error.
class PermissionDeniedState extends StatelessWidget {
  const PermissionDeniedState({
    super.key,
    required this.title,
    required this.body,
    this.onAction,
    this.actionLabel = 'Ask your school admin',
  });

  final String title;
  final String body;
  final VoidCallback? onAction;
  final String actionLabel;

  @override
  Widget build(BuildContext context) {
    return EmptyState(
      title: title,
      body: body,
      icon: CupertinoIcons.lock,
      actionLabel: onAction == null ? null : actionLabel,
      onAction: onAction,
    );
  }
}

/// Loading skeleton: a shimmer-free block shaped like the content
/// it stands in for. Animation is skipped when the platform asks
/// for reduced motion.
class Skeleton extends StatelessWidget {
  const Skeleton({
    super.key,
    this.width,
    this.height = SchoolSpacing.lg,
    this.borderRadius,
  });

  final double? width;
  final double height;
  final double? borderRadius;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final reduceMotion = MediaQuery.of(context).disableAnimations;
    final block = Container(
      width: width,
      height: height,
      decoration: BoxDecoration(
        color: colors.surfaceSurfaceRaised,
        borderRadius: BorderRadius.circular(
          borderRadius ?? SchoolRadius.control,
        ),
        border: Border.all(color: colors.surfaceBorder),
      ),
    );
    if (reduceMotion) return block;
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0.35, end: 1.0),
      duration: SchoolMotion.push,
      builder: (context, opacity, child) =>
          Opacity(opacity: opacity, child: child),
      child: block,
    );
  }
}

/// A skeleton list shaped like tile rows, for Home loading.
class SkeletonBento extends StatelessWidget {
  const SkeletonBento({super.key, this.tileCount = 4});

  final int tileCount;

  @override
  Widget build(BuildContext context) {
    return GridView.builder(
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
        crossAxisCount: 2,
        mainAxisSpacing: SchoolSpacing.sm,
        crossAxisSpacing: SchoolSpacing.sm,
        childAspectRatio: 1.35,
      ),
      itemCount: tileCount,
      itemBuilder: (context, _) => const Skeleton(height: double.infinity),
    );
  }
}

/// Offline banner: shown above stale data with the last-synced time.
/// Data stays visible underneath; the banner never replaces it.
class OfflineBanner extends StatelessWidget {
  const OfflineBanner({super.key, this.lastSyncedLabel});

  final String? lastSyncedLabel;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Container(
      width: double.infinity,
      padding: EdgeInsets.symmetric(
        horizontal: SchoolSpacing.lg,
        vertical: SchoolSpacing.sm,
      ),
      color: colors.brandPrimaryContainer,
      child: Row(
        children: [
          Icon(
            CupertinoIcons.wifi_slash,
            size: SchoolSpacing.lg,
            color: colors.textTextPrimary,
          ),
          SizedBox(width: SchoolSpacing.sm),
          Expanded(
            child: Text(
              lastSyncedLabel == null
                  ? 'You are offline. Showing the last saved data.'
                  : 'You are offline. Last synced $lastSyncedLabel.',
              style: SchoolType.caption.copyWith(color: colors.textTextPrimary),
            ),
          ),
        ],
      ),
    );
  }
}

/// Toast: a short confirmation or warning over the current screen.
/// Use [showSchoolToast] from a callback; the widget form exists so
/// tests can assert the exact text and styling without a scaffold.
class SchoolToast extends StatelessWidget {
  const SchoolToast({super.key, required this.message, this.isError = false});

  final String message;
  final bool isError;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: SchoolSpacing.lg,
        vertical: SchoolSpacing.md,
      ),
      decoration: BoxDecoration(
        color: isError ? colors.statusDanger : colors.textTextPrimary,
        borderRadius: BorderRadius.circular(SchoolRadius.control),
      ),
      child: Text(
        message,
        style: SchoolType.body.copyWith(color: colors.surfaceSurface),
      ),
    );
  }
}

void showSchoolToast(
  BuildContext context,
  String message, {
  bool isError = false,
}) {
  ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(
      content: SchoolToast(message: message, isError: isError),
      backgroundColor: Colors.transparent,
      elevation: 0,
      behavior: SnackBarBehavior.floating,
      duration: const Duration(seconds: 3),
    ),
  );
}
