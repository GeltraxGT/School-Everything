import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';

/// Notification inbox, backed by GET /api/v1/notifications/inbox.
///
/// Contract status: the endpoint is a planned-only stub in openapi
/// v0.2.0-phase2 and returns 501 `platform.not_implemented`
/// (ADR-013: an endpoint either performs its effect or returns an
/// error). This repository surfaces that state as
/// [InboxResult.notImplemented] instead of fabricating items, and
/// the inbox page renders the "not yet available" state. The moment
/// the Phase 3 contract lands, the only change is the response
/// parsing; the call site stays the same.
class InboxRepository {
  InboxRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  Future<InboxResult> fetchInbox({int page = 1, int pageSize = 20}) async {
    try {
      final response = await _api.get(
        '/api/v1/notifications/inbox',
        query: {'page': '$page', 'page_size': '$pageSize'},
      );
      final body = response.body;
      if (body is! Map<String, dynamic>) return const InboxResult(items: []);
      final data = body['data'];
      if (data is! List) return const InboxResult(items: []);
      return InboxResult(
        items: data
            .whereType<Map<String, dynamic>>()
            .map(NotificationItem.fromJson)
            .toList(growable: false),
      );
    } on ApiError catch (e) {
      if (e.isNotImplemented) return const InboxResult.notImplemented();
      rethrow;
    }
  }
}

class InboxResult {
  const InboxResult({required this.items}) : notImplemented = false;
  const InboxResult.notImplemented()
      : items = const [],
        notImplemented = true;

  final List<NotificationItem> items;

  /// True when the backend reports the endpoint as planned but not
  /// implemented. The UI renders that state, not an empty inbox.
  final bool notImplemented;
}
