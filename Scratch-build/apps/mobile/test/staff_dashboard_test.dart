import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/staff/staff_dashboard_page.dart';

/// Routes by request path, so the dashboard's several loads can
/// complete in any order.
class _RoutedClient extends http.BaseClient {
  _RoutedClient(this.routes);
  final Map<String, Object> routes;

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final body = routes[request.url.path] ?? {'data': []};
    return http.StreamedResponse(
      Stream.value(utf8.encode(jsonEncode(body))),
      200,
      headers: {'content-type': 'application/json'},
    );
  }
}

Map<String, Object> _slot(String id, String start, String end, String sub) => {
  'id': id,
  'structure_id': 'st-8a',
  'subject_id': sub,
  'staff_user_id': 'u1',
  'day_of_week': 4,
  'starts_at': start,
  'ends_at': end,
  'status': 'scheduled',
};

Map<String, Object> _routes(
  List<Map<String, Object>> slots,
  List<Map<String, Object>> sessions,
) {
  final now = DateTime.utc(2026, 12, 10).toIso8601String();
  return {
    '/api/v1/identity/auth/me': {
      'user': {
        'id': 'u1',
        'email': 't@x.test',
        'display_name': 'Tara Teacher',
        'status': 'active',
        'created_at': now,
        'updated_at': now,
      },
      'memberships': [],
      'roles_in_active_tenant': [],
    },
    '/api/v1/timetable': {'data': slots},
    '/api/v1/attendance/sessions': {'data': sessions},
    '/api/v1/academics/structures': {
      'data': [
        {'id': 'st-8a', 'name': 'Grade 8-A', 'kind': 'section', 'code': 'G8-A'},
      ],
    },
    '/api/v1/academics/subjects': {
      'data': [
        {'id': 'sub-en', 'name': 'English'},
        {'id': 'sub-ma', 'name': 'Mathematics'},
      ],
    },
  };
}

Future<void> _pump(WidgetTester tester, Map<String, Object> routes) async {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: _RoutedClient(routes),
    maxAttempts: 1,
  );
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: StaffDashboardPage(
          apiClient: api,
          // Thursday 10 Dec 2026, 09:50.
          clock: () => DateTime(2026, 12, 10, 9, 50),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets(
    '3 slots, 1 marked: three cards, one Done, next action names first pending',
    (tester) async {
      await _pump(
        tester,
        _routes(
          [
            _slot('s1', '09:00', '09:45', 'sub-ma'),
            _slot('s2', '09:45', '10:30', 'sub-en'),
            _slot('s3', '11:00', '11:45', 'sub-ma'),
          ],
          [
            {
              'id': 'a1',
              'structure_id': 'st-8a',
              'timetable_slot_id': 's1',
              'date': '2026-12-10',
              'starts_at': '09:00',
              'status': 'closed',
            },
          ],
        ),
      );
      expect(find.text('Good morning, Tara'), findsOneWidget);
      expect(
        find.text('Thursday 10 Dec · 3 periods · 1 marked'),
        findsOneWidget,
      );
      expect(find.byKey(const ValueKey('period-card-s1')), findsOneWidget);
      expect(find.byKey(const ValueKey('period-card-s2')), findsOneWidget);
      expect(find.byKey(const ValueKey('period-card-s3')), findsOneWidget);
      expect(find.text('Done'), findsOneWidget);
      expect(find.text('Now'), findsOneWidget);
      expect(find.text('Mark attendance · 8-A English'), findsOneWidget);
      expect(find.text('Mark now'), findsOneWidget);
    },
  );

  testWidgets('0 slots shows the no-classes empty state', (tester) async {
    await _pump(tester, _routes([], []));
    expect(find.text('No classes today. Enjoy the break.'), findsOneWidget);
    expect(find.byType(FilledButton), findsNothing);
  });
}
