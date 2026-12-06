import 'package:uuid/uuid.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';

/// Notification inbox, preferences, and device registration,
/// backed by the Phase 3 notifications API (openapi v0.3.0-phase3).
///
/// Rules:
/// - The inbox is the source of truth push reconciles against:
///   push delivery is not guaranteed, so on reconnect the app
///   re-fetches this list instead of trusting what arrived.
/// - 501 `platform.not_implemented` is surfaced as
///   [InboxResult.notImplemented] instead of fabricating items
///   (ADR-013).
/// - The push token is write-only: it is accepted on registration,
///   never returned, never logged, and never put in a URL. The
///   repository takes the token as a parameter and never stores it.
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

  Future<NotificationItem> fetchNotification(String notificationId) async {
    final response = await _api.get(
      '/api/v1/notifications/inbox/$notificationId',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected notification response');
    }
    return NotificationItem.fromJson(body);
  }

  Future<NotificationItem> markRead(String notificationId) async {
    final response = await _api.post(
      '/api/v1/notifications/inbox/$notificationId/read',
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected notification response');
    }
    return NotificationItem.fromJson(body);
  }

  Future<void> markAllRead() async {
    await _api.post('/api/v1/notifications/inbox/mark-all-read');
  }

  int unreadCount(List<NotificationItem> items) =>
      items.where((item) => !item.isRead).length;

  Future<NotificationPreferences> fetchPreferences() async {
    final response = await _api.get('/api/v1/notifications/preferences');
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected preferences response');
    }
    return NotificationPreferences.fromJson(body);
  }

  /// Updates preferences. A null field is left unchanged, except
  /// [clearQuietHours]: when true the request sends explicit null
  /// for quiet-hours start and end, which clears quiet hours
  /// (the server pairs start and end: setting one without the
  /// other is rejected).
  Future<NotificationPreferences> updatePreferences({
    bool? pushEnabled,
    bool? emailEnabled,
    bool? smsEnabled,
    String? lockScreenPrivacy,
    String? quietHoursStart,
    String? quietHoursEnd,
    String? quietHoursTimezone,
    bool clearQuietHours = false,
    Map<String, bool>? categories,
  }) async {
    final Map<String, Object?> requestBody = {};
    if (pushEnabled != null) requestBody['push_enabled'] = pushEnabled;
    if (emailEnabled != null) requestBody['email_enabled'] = emailEnabled;
    if (smsEnabled != null) requestBody['sms_enabled'] = smsEnabled;
    if (lockScreenPrivacy != null) {
      requestBody['lock_screen_privacy'] = lockScreenPrivacy;
    }
    if (clearQuietHours) {
      requestBody['quiet_hours_start'] = null;
      requestBody['quiet_hours_end'] = null;
    } else {
      if (quietHoursStart != null) requestBody['quiet_hours_start'] = quietHoursStart;
      if (quietHoursEnd != null) requestBody['quiet_hours_end'] = quietHoursEnd;
      if (quietHoursTimezone != null) {
        requestBody['quiet_hours_timezone'] = quietHoursTimezone;
      }
    }
    if (categories != null) requestBody['categories'] = categories;
    final response = await _api.patch(
      '/api/v1/notifications/preferences',
      jsonBody: requestBody,
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected preferences response');
    }
    return NotificationPreferences.fromJson(body);
  }

  /// Registers this installation for push delivery. The
  /// [deviceToken] is the FCM/APNs token for this install; it is
  /// sent once in the request body and never stored by the app.
  /// The [installationId] is stable across token rotations for
  /// the same app install; rotating the token updates the existing
  /// registration instead of creating a duplicate.
  Future<DeviceRegistration> registerDevice({
    required String installationId,
    required String platform,
    required String deviceToken,
    String? deviceModel,
    String? appVersion,
  }) async {
    final Map<String, Object?> requestBody = {
      'installation_id': installationId,
      'platform': platform,
      'device_token': deviceToken,
    };
    if (deviceModel != null) requestBody['device_model'] = deviceModel;
    if (appVersion != null) requestBody['app_version'] = appVersion;
    final response = await _api.post(
      '/api/v1/notifications/devices',
      jsonBody: requestBody,
      idempotencyKey: const Uuid().v4(),
    );
    final body = response.body;
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected device response');
    }
    return DeviceRegistration.fromJson(body);
  }

  Future<List<DeviceRegistration>> fetchDevices() async {
    final response = await _api.get('/api/v1/notifications/devices');
    final body = response.body;
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(DeviceRegistration.fromJson)
        .toList(growable: false);
  }

  Future<void> revokeDevice(String deviceId) async {
    await _api.post('/api/v1/notifications/devices/$deviceId/revoke');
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
