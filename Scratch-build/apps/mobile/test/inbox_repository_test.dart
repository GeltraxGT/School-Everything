import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/models/models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/notifications/inbox_repository.dart';

import 'test_client.dart';

Map<String, dynamic> notificationJson({
  String id = 'notif-1',
  bool isRead = false,
  String? deepLink,
}) =>
    {
      'id': id,
      'user_id': 'user-1',
      'title': 'Marks published',
      'body': 'Half Yearly results are out.',
      'category': 'assessment',
      'delivery_status': 'delivered',
      'deep_link': deepLink,
      'related_resource_type': 'assessment',
      'related_resource_id': 'assess-1',
      'is_read': isRead,
      'read_at': null,
      'created_at': '2026-12-06T09:00:00Z',
    };

Map<String, dynamic> preferencesJson({
  String? quietStart,
  String? quietEnd,
}) =>
    {
      'user_id': 'user-1',
      'push_enabled': true,
      'email_enabled': false,
      'sms_enabled': false,
      'lock_screen_privacy': 'minimal',
      'quiet_hours_start': quietStart,
      'quiet_hours_end': quietEnd,
      'quiet_hours_timezone': 'Asia/Kolkata',
      'categories': {'message': true, 'finance': false},
      'updated_at': '2026-12-06T09:00:00Z',
    };

Map<String, dynamic> deviceJson({String id = 'dev-1', bool revoked = false}) =>
    {
      'id': id,
      'user_id': 'user-1',
      'installation_id': 'install-1',
      'platform': 'android',
      'device_model': 'Pixel 8',
      'app_version': '0.1.0',
      'is_revoked': revoked,
      'revoked_at': null,
      'last_seen_at': '2026-12-06T09:00:00Z',
      'created_at': '2026-12-06T09:00:00Z',
    };

Map<String, dynamic> pageOf(List<Map<String, dynamic>> data) => {
      'data': data,
      'pagination': {
        'page': 1,
        'page_size': 20,
        'total_items': data.length,
        'total_pages': 1,
      },
    };

ApiClient apiWith(List<http.Response> responses) {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: FakeHttpClient(responses),
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return api;
}

void main() {
  group('InboxRepository', () {
    test('parses the contract notification shape', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([notificationJson(), notificationJson(id: 'notif-2')]),
          200,
        ),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final result =
          await InboxRepository(apiClient: api).fetchInbox();
      expect(result.notImplemented, isFalse);
      expect(result.items, hasLength(2));
      final item = result.items.first;
      expect(item.category, 'assessment');
      expect(item.deliveryStatus, 'delivered');
      expect(item.relatedResourceType, 'assessment');
      expect(item.isRead, isFalse);
    });

    test('501 surfaces as notImplemented', () async {
      final api = apiWith([
        jsonResponse(
          errorBody('platform.not_implemented', 'Not implemented yet'),
          501,
        ),
      ]);
      final result = await InboxRepository(apiClient: api).fetchInbox();
      expect(result.notImplemented, isTrue);
    });

    test('unreadCount counts unread items only', () {
      final repo = InboxRepository(
        apiClient: apiWith([]),
      );
      final items = [
        NotificationItem.fromJson(notificationJson(isRead: false)),
        NotificationItem.fromJson(
          notificationJson(id: 'notif-2', isRead: true),
        ),
      ];
      expect(repo.unreadCount(items), 1);
    });

    test('markRead posts to the notification read endpoint', () async {
      final fake = FakeHttpClient([
        jsonResponse(notificationJson(isRead: true), 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      final read =
          await InboxRepository(apiClient: api).markRead('notif-1');
      expect(read.isRead, isTrue);
      expect(fake.requests.first.url.path,
          '/api/v1/notifications/inbox/notif-1/read');
    });

    test('markAllRead posts to mark-all-read', () async {
      final fake = FakeHttpClient([jsonResponse({}, 200)]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      await InboxRepository(apiClient: api).markAllRead();
      expect(fake.requests.first.url.path,
          '/api/v1/notifications/inbox/mark-all-read');
    });
  });

  group('NotificationPreferences', () {
    test('parses quiet hours and per-category opt-outs', () async {
      final api = apiWith([
        jsonResponse(preferencesJson(quietStart: '22:00', quietEnd: '07:00'), 200),
      ]);
      final prefs =
          await InboxRepository(apiClient: api).fetchPreferences();
      expect(prefs.quietHoursOn, isTrue);
      expect(prefs.quietHoursStart, '22:00');
      expect(prefs.quietHoursTimezone, 'Asia/Kolkata');
      expect(prefs.categoryEnabled('message'), isTrue);
      expect(prefs.categoryEnabled('finance'), isFalse);
      // An absent category uses the tenant default (enabled).
      expect(prefs.categoryEnabled('system'), isTrue);
    });

    test('updating a category sends only that category', () async {
      final fake = FakeHttpClient([
        jsonResponse(preferencesJson(), 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      await InboxRepository(apiClient: api).updatePreferences(
        categories: {'finance': true},
      );
      final sentBody = jsonDecode(fake.requestBodies.first!)
          as Map<String, dynamic>;
      expect(sentBody, {'categories': {'finance': true}});
    });

    test('clearing quiet hours sends explicit nulls', () async {
      final fake = FakeHttpClient([
        jsonResponse(preferencesJson(), 200),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      await InboxRepository(apiClient: api)
          .updatePreferences(clearQuietHours: true);
      final sentBody = jsonDecode(fake.requestBodies.first!)
          as Map<String, dynamic>;
      expect(sentBody['quiet_hours_start'], isNull);
      expect(sentBody['quiet_hours_end'], isNull);
    });
  });

  group('DeviceRegistration', () {
    test('registerDevice sends the token in the body, never the URL',
        () async {
      final fake = FakeHttpClient([
        jsonResponse(deviceJson(), 201),
      ]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final device = await InboxRepository(apiClient: api).registerDevice(
        installationId: 'install-1',
        platform: 'android',
        deviceToken: 'fcm-token-secret',
        deviceModel: 'Pixel 8',
        appVersion: '0.1.0',
      );
      expect(device.id, 'dev-1');
      expect(device.isRevoked, isFalse);
      final request = fake.requests.first;
      expect(request.url.queryParameters.containsKey('device_token'), isFalse);
      expect(request.url.toString().contains('fcm-token-secret'), isFalse);
      final sentBody = jsonDecode(fake.requestBodies.first!)
          as Map<String, dynamic>;
      expect(sentBody['device_token'], 'fcm-token-secret');
      expect(sentBody['installation_id'], 'install-1');
      expect(request.headers['Idempotency-Key'], isNotEmpty);
    });

    test('revokeDevice posts to the revoke endpoint', () async {
      final fake = FakeHttpClient([jsonResponse(deviceJson(revoked: true), 200)]);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: fake,
        maxAttempts: 1,
      );
      await InboxRepository(apiClient: api).revokeDevice('dev-1');
      expect(fake.requests.first.url.path,
          '/api/v1/notifications/devices/dev-1/revoke');
    });

    test('fetchDevices parses the list', () async {
      final api = apiWith([
        jsonResponse(pageOf([deviceJson()]), 200),
      ]);
      final devices = await InboxRepository(apiClient: api).fetchDevices();
      expect(devices, hasLength(1));
      expect(devices.first.platform, 'android');
    });
  });
}
