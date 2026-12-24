import 'package:flutter/material.dart';

import '../../core/components/components.dart';
import '../../core/errors/api_error.dart';
import '../../core/ui/object_card.dart';
import '../../theme/app_theme.dart';

/// Shared loading / error / empty states for the wired feature
/// pages (brief section 7). Loading is a [Shimmer] skeleton shaped
/// like an object card, never a bare spinner. Errors name the failure, show the correlation ID for
/// support, and offer a retry. A 403 is a permission state, never
/// a generic error and never an empty list.
class ScreenStates {
  const ScreenStates._();

  static Widget loading({int rows = 4}) {
    return ListView(
      padding: EdgeInsets.all(SchoolSpacing.lg),
      physics: const NeverScrollableScrollPhysics(),
      children: [
        for (var i = 0; i < rows; i++) ...[
          const ObjectCardSkeleton(),
          SizedBox(height: SchoolSpacing.sm),
        ],
      ],
    );
  }

  static Widget error(
    ApiError error, {
    required VoidCallback onRetry,
    String? title,
  }) {
    if (error.isForbidden || error.statusCode == 403) {
      return PermissionDeniedState(
        title: title ?? 'Not available for your role',
        body: error.message,
      );
    }
    if (error.code == 'platform.offline') {
      return Column(
        children: [
          const OfflineBanner(),
          Expanded(
            child: ErrorState(
              title: 'You are offline',
              message: error.message,
              correlationId: error.correlationId,
              onRetry: onRetry,
            ),
          ),
        ],
      );
    }
    return ErrorState(
      title: title ?? 'Could not load this page',
      message: error.message,
      correlationId: error.correlationId,
      onRetry: onRetry,
    );
  }

  /// [illustration] is accepted but not drawn: the artwork has an
  /// opaque pale ground, which shows as a tile on the canvas, so the
  /// standard icon is used.
  static Widget empty({
    required String title,
    required String body,
    String? actionLabel,
    VoidCallback? onAction,
    Widget? illustration,
  }) {
    return EmptyState(
      title: title,
      body: body,
      actionLabel: actionLabel,
      onAction: onAction,
    );
  }
}

/// Converts a load failure into the [ApiError] the states above
/// render. Transport failures become the offline error.
ApiError toApiError(Object e) {
  if (e is ApiError) return e;
  if (e is TransportException) {
    return ApiError(
      code: 'platform.offline',
      module: 'platform',
      message: e.message,
    );
  }
  return ApiError(code: 'platform.error', module: 'platform', message: '$e');
}
