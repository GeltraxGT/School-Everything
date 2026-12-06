import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/features/academics/fees_page.dart';
import 'package:school_platform/features/academics/timetable_page.dart';
import 'package:school_platform/features/chat/conversations_page.dart';
import 'package:school_platform/features/notifications/inbox_page.dart';

import 'chat_repository_test.dart' show conversationJson, messageJson, pageOf;
import 'inbox_repository_test.dart' show notificationJson;
import 'test_client.dart';

ApiClient apiWithFake(FakeHttpClient fake) {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: fake,
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return api;
}

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

void main() {
  group('ConversationsPage widget', () {
    testWidgets('shows unread badges and the type filter', (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([
            conversationJson(id: 'conv-1', title: 'Grade 8-A'),
            conversationJson(id: 'conv-2', type: 'group', title: 'PTA'),
          ]),
          200,
        ),
        jsonResponse({
          'data': [
            {'conversation_id': 'conv-1', 'unread_count': 2},
          ],
          'total_unread': 2,
        }, 200),
      ]);
      await tester.pumpWidget(
        wrap(
          ConversationsPage(
            apiClient: apiWithFake(fake),
            outbox: Outbox(),
            currentUserId: 'user-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Grade 8-A'), findsOneWidget);
      expect(find.text('PTA'), findsOneWidget);
      expect(find.text('2 unread message(s)'), findsOneWidget);
      expect(find.text('2'), findsOneWidget);
      expect(find.text('Direct'), findsOneWidget);
      expect(find.text('Teacher–parent'), findsOneWidget);
    });

    testWidgets('search shows matching messages', (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([conversationJson()]), 200),
        jsonResponse({'data': [], 'total_unread': 0}, 200),
        jsonResponse(pageOf([messageJson(body: 'Homework due Friday')]), 200),
      ]);
      await tester.pumpWidget(
        wrap(
          ConversationsPage(
            apiClient: apiWithFake(fake),
            outbox: Outbox(),
            currentUserId: 'user-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField), 'homework');
      await tester.testTextInput.receiveAction(TextInputAction.search);
      await tester.pumpAndSettle();
      expect(find.text('Homework due Friday'), findsOneWidget);
    });
  });

  group('InboxPage widget', () {
    testWidgets('mark-all-read appears when unread, tap marks read',
        (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([notificationJson(), notificationJson(id: 'notif-2')]),
          200,
        ),
        jsonResponse(notificationJson(isRead: true), 200),
      ]);
      await tester.pumpWidget(
        wrap(InboxPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.text('2 unread'), findsOneWidget);
      expect(find.text('Mark all read'), findsOneWidget);
      await tester.tap(find.text('Marks published').first);
      await tester.pumpAndSettle();
      // The detail dialog opens after the read is confirmed.
      expect(find.text('Half Yearly results are out.'), findsWidgets);
      expect(
        fake.requests.any(
          (r) => r.url.path == '/api/v1/notifications/inbox/notif-1/read',
        ),
        isTrue,
      );
    });
  });

  group('FeesPage', () {
    testWidgets('states exactly why fees are not wired', (tester) async {
      await tester.pumpWidget(wrap(const FeesPage()));
      expect(find.text('Fees are not available yet'), findsOneWidget);
      expect(
        find.textContaining('GET /api/v1/finance/invoices'),
        findsOneWidget,
      );
      expect(find.textContaining('501'), findsOneWidget);
    });
  });

  group('TimetablePage widget', () {
    testWidgets('403 renders the permission reason, not empty slots',
        (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission academics.timetable.manage is required.',
          ),
          403,
        ),
      ]);
      await tester.pumpWidget(
        wrap(TimetablePage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(
        find.text('Timetable is not available for your role'),
        findsOneWidget,
      );
      expect(
        find.textContaining('academics.timetable.manage'),
        findsOneWidget,
      );
    });
  });
}
