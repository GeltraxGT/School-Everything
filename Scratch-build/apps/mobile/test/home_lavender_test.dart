import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/navigation/app_role.dart';
import 'package:school_platform/core/navigation/app_router.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/network/connectivity_monitor.dart';
import 'package:school_platform/core/notifications/notification_service.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/core/ui/initials_avatar.dart';
import 'package:school_platform/core/ui/object_card.dart';
import 'package:school_platform/features/academics/attendance_page.dart';
import 'package:school_platform/features/academics/result_detail_page.dart';
import 'package:school_platform/features/academics/student_detail_page.dart';
import 'package:school_platform/features/academics/timetable_page.dart';
import 'package:school_platform/features/campus/trip_detail_page.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/features/home/home_models.dart';
import 'package:school_platform/features/notifications/inbox_page.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart'
    show
        LenientFakeClient,
        buildAuth,
        depsFor,
        pageHandlers;
import 'bento_live_test.dart' show bentoHandlers, bentoStudentJson;
import 'chat_repository_test.dart'
    show conversationJson, messageJson, pageOf;
import 'test_client.dart';

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

/// The full parent router with the reads the Home deep links need:
/// the shared bento handlers plus the single-student read the
/// child detail fetches, the route stops, and the thread.
Future<GoRouter> homeLavenderRouter() async {
  final built = buildAuth(['parent']);
  await built.auth.login(
    identifier: 'riya@example.school',
    password: 'secret',
  );
  expect(built.auth.status, AuthStatus.authenticated);
  final handlers = bentoHandlers();
  handlers['/api/v1/students/child-1'] = (_) =>
      jsonResponse(bentoStudentJson(), 200);
  handlers['/api/v1/transport/routes/route-7/stops'] = (_) =>
      jsonResponse(pageOf(<Map<String, dynamic>>[]), 200);
  handlers['/api/v1/communication/conversations/thread-1'] = (_) =>
      jsonResponse(
        conversationJson(
          id: 'thread-1',
          type: 'teacher_parent',
          title: 'Class teacher',
        ),
        200,
      );
  handlers['/api/v1/communication/conversations/thread-1/messages'] =
      (_) => jsonResponse(
        pageOf([messageJson(conversationId: 'thread-1')]),
        200,
      );
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: LenientFakeClient(handlers),
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  final deps = AppRouterDeps(
    auth: built.auth,
    authRepository: built.repo,
    apiClient: api,
    credentialStore: built.store,
    connectivity: ConnectivityMonitor(),
    outbox: Outbox(),
    biometric: FakeBiometricUnlock(),
    socket: FakeChatSocket(),
    scope: NavigationScope(),
    notificationService: FakeNotificationService(),
    themeModeController: ThemeModeController(),
  );
  return buildAppRouter(deps, role: AppRole.family, initialLocation: '/home');
}

/// A parent router whose only difference from the default is the
/// answer `GET /api/v1/timetable` gives. Same role, same route,
/// same data otherwise, so a wall in one run and slots in the
/// other can only be the permission answer.
Future<GoRouter> learningRouter(http.Response timetableResponse) async {
  final built = buildAuth(['parent']);
  await built.auth.login(
    identifier: 'riya@example.school',
    password: 'secret',
  );
  expect(built.auth.status, AuthStatus.authenticated);
  final handlers = pageHandlers();
  handlers['/api/v1/timetable'] = (_) => timetableResponse;
  final deps = depsFor(
    auth: built.auth,
    repo: built.repo,
    store: built.store,
    pagesClient: LenientFakeClient(handlers),
  );
  return buildAppRouter(deps, role: AppRole.family, initialLocation: '/home');
}

Map<String, dynamic> overdueInvoiceJson() => {
  'id': 'inv-overdue',
  'student_id': 'child-1',
  'invoice_number': 'INV-000002',
  'status': 'overdue',
  'total_amount': 10000,
  'paid_amount': 4000,
  'outstanding_amount': 6000,
  'currency': 'INR',
  'due_date': '2026-06-15',
  'lines': [],
  'created_at': '2026-06-01T10:00:00Z',
};

void main() {
  group('lavender Home: missing data never hides a card (§3.3 fix 1)', () {
    testWidgets('a child with no readable data still renders', (
      tester,
    ) async {
      // One linked child; every enrichment read answers 501, so
      // every bar has no data. The card and the feed empty state
      // must still render.
      final handlers = <String, http.Response Function(Uri)>{
        '/api/v1/students': (_) =>
            jsonResponse(pageOf([bentoStudentJson()]), 200),
      };
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient(handlers),
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      await tester.pumpWidget(
        wrap(
          DashboardPage(
            apiClient: api,
            currentUserId: 'user-1',
            initialChildId: 'child-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('My Children'), findsOneWidget);
      expect(find.text('Riya Singh'), findsOneWidget);
      expect(find.text('Not yet'), findsNWidgets(4));
      expect(find.text('Nothing new yet'), findsOneWidget);
      expect(find.text('Nothing to show yet'), findsNothing);
    });
  });

  group('lavender Home: every card and bar deep-links', () {
    testWidgets('child card, bars, hero, and feed all navigate', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await homeLavenderRouter();
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(find.text('Fee due'), findsOneWidget);

      // Tap the avatar in the title row: the card centre is the
      // health-bars row, and a tap there would hit a bar instead.
      // The shell AppBar carries its own avatar, so scope the
      // finder to the card.
      await tester.tap(
        find.descendant(
          of: find.byType(ObjectCard),
          matching: find.byType(InitialsAvatar),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(StudentDetailPage), findsOneWidget);
      expect(find.text('Details'), findsOneWidget);
      router.pop();
      await tester.pumpAndSettle();
      expect(find.text('Fee due'), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('attendance')));
      await tester.pumpAndSettle();
      expect(find.byType(AttendancePage), findsOneWidget);
      router.pop();
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const ValueKey('results')));
      await tester.pumpAndSettle();
      expect(find.byType(ResultDetailPage), findsOneWidget);
      router.pop();
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const ValueKey('fees')));
      await tester.pumpAndSettle();
      expect(find.byType(InvoiceDetailPage), findsOneWidget);
      router.pop();
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const ValueKey('timetable')));
      await tester.pumpAndSettle();
      expect(find.byType(TimetablePage), findsOneWidget);
      router.pop();
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const ValueKey('transport')));
      await tester.pumpAndSettle();
      expect(find.byType(TripDetailPage), findsOneWidget);
      router.pop();
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const ValueKey('notice')));
      await tester.pumpAndSettle();
      expect(find.byType(InboxPage), findsOneWidget);
      router.pop();
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const ValueKey('chat')));
      await tester.pumpAndSettle();
      expect(find.text('Class teacher'), findsWidgets);
      router.pop();
      await tester.pumpAndSettle();
      expect(find.text('Fee due'), findsOneWidget);
    });
  });

  group('lavender Home: overdue fees (§3.3 fix 2)', () {
    test('isFeeOverdue names overdue from status or a past due date', () {
      expect(
        isFeeOverdue(
          status: 'overdue',
          dueDate: '2026-12-20',
          outstandingMinorUnits: 600000,
          now: DateTime(2026, 12, 9),
        ),
        isTrue,
      );
      expect(
        isFeeOverdue(
          status: 'issued',
          dueDate: '2026-06-15',
          outstandingMinorUnits: 600000,
          now: DateTime(2026, 12, 9),
        ),
        isTrue,
      );
      expect(
        isFeeOverdue(
          status: 'issued',
          dueDate: '2026-12-20',
          outstandingMinorUnits: 600000,
          now: DateTime(2026, 12, 9),
        ),
        isFalse,
      );
      expect(
        isFeeOverdue(
          status: 'paid',
          dueDate: '2026-06-15',
          outstandingMinorUnits: 0,
          now: DateTime(2026, 12, 9),
        ),
        isFalse,
      );
    });

    testWidgets('an overdue invoice reads Overdue, never Due', (
      tester,
    ) async {
      // A tall surface keeps the fee feed card on screen.
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final handlers = bentoHandlers();
      handlers['/api/v1/finance/invoices'] = (_) =>
          jsonResponse(pageOf([overdueInvoiceJson()]), 200);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient(handlers),
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      await tester.pumpWidget(
        wrap(
          DashboardPage(
            apiClient: api,
            currentUserId: 'user-1',
            initialChildId: 'child-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('₹6,000 · Overdue'), findsOneWidget);
      expect(find.text('Overdue'), findsOneWidget);
      expect(find.textContaining('Due 15 Jun'), findsNothing);
    });
  });

  group('Learning as a parent (§3.3 fix 3)', () {
    testWidgets('a 403 on the timetable read walls Learning', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      // Exactly what the backend returns for a parent: gap 3
      // option (i) lets reads accept academics.structure.read,
      // which the parent preset does not hold.
      final router = await learningRouter(
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission academics.timetable.manage or academics.structure.read is required.',
          ),
          403,
        ),
      );
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      router.go('/learning');
      await tester.pumpAndSettle();
      expect(
        find.text('Timetable is not available for your role'),
        findsOneWidget,
      );
      expect(find.text('08:00–08:45'), findsNothing);
    });

    testWidgets('the same route renders when the read is allowed', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await learningRouter(
        jsonResponse(
          pageOf([
            {
              'id': 'slot-1',
              'structure_id': 'struct-1',
              'subject_id': 'subj-1',
              'staff_user_id': 'teacher-1',
              'day_of_week': DateTime.now().weekday,
              'starts_at': '08:00',
              'ends_at': '08:45',
              'status': 'scheduled',
              'room': 'Room 8-A',
            },
          ]),
          200,
        ),
      );
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      router.go('/learning');
      await tester.pumpAndSettle();
      expect(
        find.text('Timetable is not available for your role'),
        findsNothing,
      );
      expect(find.text('08:00–08:45'), findsWidgets);
    });
  });
}
