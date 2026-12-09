import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/components/top_bar.dart';
import 'package:school_platform/core/navigation/app_role.dart';
import 'package:school_platform/core/navigation/app_router.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/network/connectivity_monitor.dart';
import 'package:school_platform/core/notifications/notification_service.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart'
    show buildAuth, currentLocation, pageHandlers, LenientFakeClient;
import 'chat_repository_test.dart' show conversationJson, pageOf;
import 'finance_repository_test.dart' show apiWithFake;
import 'test_client.dart';

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

Map<String, dynamic> bentoStudentJson() => {
  'id': 'child-1',
  'first_name': 'Riya',
  'last_name': 'Singh',
  'enrollment_status': 'active',
  'academic_year_id': 'year-1',
  'structure_id': '8-A',
};

Map<String, dynamic> bentoTermJson() => {
  'id': 'term-half',
  'academic_year_id': 'year-1',
  'name': 'Half-yearly',
  'starts_on': '2026-09-01',
  'ends_on': '2026-12-20',
  'status': 'active',
};

Map<String, dynamic> bentoReportCardJson() => {
  'student_id': 'child-1',
  'term_id': 'term-half',
  'overall_percentage': 88.5,
  'overall_grade': 'A',
  'rank': 3,
  'assessments': [],
};

List<Map<String, dynamic>> bentoTimetableJson() => [
  for (var day = 1; day <= 7; day++)
    {
      'id': 'slot-d$day',
      'structure_id': '8-A',
      'subject_id': 'subj-social',
      'staff_user_id': 'teacher-1',
      'day_of_week': day,
      'starts_at': '08:00',
      'ends_at': '08:45',
      'status': 'scheduled',
    },
];

Map<String, dynamic> bentoInvoiceJson() => {
  'id': 'inv-1',
  'student_id': 'child-1',
  'invoice_number': 'INV-001',
  'status': 'issued',
  'total_amount': 10000,
  'paid_amount': 4000,
  'outstanding_amount': 6000,
  'currency': 'INR',
  'due_date': '2026-12-20',
  'lines': [],
  'created_at': '2026-12-06T10:00:00Z',
};

Map<String, dynamic> bentoAssignmentJson() => {
  'id': 'asg-1',
  'student_id': 'child-1',
  'academic_year_id': 'year-1',
  'route_id': 'route-7',
  'stop_id': 'stop-1',
  'pickup_status': 'pending',
  'drop_status': 'pending',
  'status': 'active',
  'created_at': '2026-12-06T08:00:00Z',
  'updated_at': '2026-12-06T08:00:00Z',
};

Map<String, dynamic> bentoRouteJson() => {
  'id': 'route-7',
  'name': 'Morning route',
  'code': '7',
  'start_point': 'North Gate',
  'end_point': 'School',
  'status': 'active',
  'created_at': '2026-12-06T08:00:00Z',
  'updated_at': '2026-12-06T08:00:00Z',
};

Map<String, dynamic> bentoNotificationJson() => {
  'id': 'notif-1',
  'user_id': 'user-1',
  'title': 'PTM 12 Dec',
  'body': 'Parent teacher meeting on 12 Dec.',
  'created_at': '2026-12-06T09:00:00Z',
};

/// The dashboard's reads, in the order [_load] sends them: the
/// students list, then per child attendance, structures, terms,
/// report cards, timetable, and invoices, then unread, inbox,
/// conversations, assignments, and the route.
List<http.Response> bentoDashboardScript() => [
  jsonResponse(pageOf([bentoStudentJson()]), 200),
  jsonResponse({
    'student_id': 'child-1',
    'from': '2026-11-07',
    'to': '2026-12-06',
    'total_sessions': 10,
    'present': 9,
    'absent': 1,
    'late': 0,
    'excused': 0,
    'attendance_percentage': 90.0,
  }, 200),
  jsonResponse(pageOf(<Map<String, dynamic>>[]), 200),
  jsonResponse(pageOf([bentoTermJson()]), 200),
  jsonResponse(pageOf([bentoReportCardJson()]), 200),
  jsonResponse(pageOf(bentoTimetableJson()), 200),
  jsonResponse(pageOf([bentoInvoiceJson()]), 200),
  jsonResponse({
    'data': [
      {'conversation_id': 'thread-1', 'unread_count': 2},
    ],
    'total_unread': 2,
  }, 200),
  jsonResponse(pageOf([bentoNotificationJson()]), 200),
  jsonResponse(
    pageOf([
      conversationJson(
        id: 'thread-1',
        type: 'teacher_parent',
        title: 'Class teacher',
      ),
    ]),
    200,
  ),
  jsonResponse(pageOf([bentoAssignmentJson()]), 200),
  jsonResponse(bentoRouteJson(), 200),
];

/// Path-based handlers for the full router: the page handlers plus
/// every read the Home bento makes, answered from real-shaped data.
Map<String, http.Response Function(Uri)> bentoHandlers() {
  final handlers = pageHandlers();
  handlers['/api/v1/students'] = (_) =>
      jsonResponse(pageOf([bentoStudentJson()]), 200);
  handlers['/api/v1/communication/unread'] = (_) => jsonResponse({
    'data': [
      {'conversation_id': 'thread-1', 'unread_count': 2},
    ],
    'total_unread': 2,
  }, 200);
  handlers['/api/v1/notifications/inbox'] = (_) =>
      jsonResponse(pageOf([bentoNotificationJson()]), 200);
  handlers['/api/v1/communication/conversations'] = (_) => jsonResponse(
    pageOf([
      conversationJson(
        id: 'thread-1',
        type: 'teacher_parent',
        title: 'Class teacher',
      ),
    ]),
    200,
  );
  handlers['/api/v1/institution/academic-years/year-1/terms'] = (_) =>
      jsonResponse(pageOf([bentoTermJson()]), 200);
  handlers['/api/v1/assessment/report-cards'] = (_) =>
      jsonResponse(pageOf([bentoReportCardJson()]), 200);
  handlers['/api/v1/timetable'] = (_) =>
      jsonResponse(pageOf(bentoTimetableJson()), 200);
  handlers['/api/v1/transport/assignments'] = (_) =>
      jsonResponse(pageOf([bentoAssignmentJson()]), 200);
  handlers['/api/v1/transport/routes/route-7'] = (_) =>
      jsonResponse(bentoRouteJson(), 200);
  handlers['/api/v1/transport/routes'] = (_) =>
      jsonResponse(pageOf([bentoRouteJson()]), 200);
  return handlers;
}

/// The full app router for a parent, with the theme controller
/// wired in the way main.dart wires it.
Future<GoRouter> routerWithBento(ThemeModeController controller) async {
  final built = buildAuth(['parent']);
  await built.auth.login(
    identifier: 'riya@example.school',
    password: 'secret',
  );
  expect(built.auth.status, AuthStatus.authenticated);
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: LenientFakeClient(bentoHandlers()),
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
    themeModeController: controller,
  );
  return buildAppRouter(deps, role: AppRole.family, initialLocation: '/home');
}

void main() {
  group('Home bento, live from scoped data', () {
    testWidgets('the lavender Home renders from real reads', (
      tester,
    ) async {
      // A tall surface keeps the hero and the feed on screen, so
      // no assertion needs the list to scroll first.
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final fake = FakeHttpClient(bentoDashboardScript());
      await tester.pumpWidget(
        wrap(
          DashboardPage(
            apiClient: apiWithFake(fake),
            currentUserId: 'user-1',
            initialChildId: 'child-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('My Children'), findsOneWidget);
      expect(find.text('Riya Singh'), findsOneWidget);
      for (final label in [
        'Attendance',
        'Homework',
        'Results',
        'Fees',
      ]) {
        expect(find.text(label), findsOneWidget, reason: label);
      }
      expect(find.text('90.0%'), findsOneWidget);
      expect(find.text('A · Rank 3'), findsOneWidget);
      expect(find.text('40% paid'), findsOneWidget);
      expect(find.text('Not yet'), findsOneWidget);
      expect(find.text('Estimated for this term'), findsOneWidget);
      expect(find.text('PTM 12 Dec'), findsOneWidget);
      expect(find.text('Fee due'), findsOneWidget);
      expect(find.text('₹6,000 · Due 20 Dec'), findsOneWidget);
      expect(find.text('Pay now'), findsOneWidget);
      expect(find.text('Next period'), findsOneWidget);
      expect(find.text('P1 · 08:00–08:45'), findsOneWidget);
      expect(find.text('Bus 7'), findsOneWidget);
      expect(find.text('Pickup pending'), findsOneWidget);
      expect(find.text('Class teacher'), findsOneWidget);
      expect(find.text('2 unread'), findsOneWidget);
      expect(find.text('Attendance — last 30 days'), findsNothing);
      expect(find.text('Messages'), findsNothing);
    });

    testWidgets('fee and attendance tiles navigate, back returns Home', (
      tester,
    ) async {
      // A tall surface keeps every tile on screen, so no tap ever
      // needs the list to scroll first.
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await routerWithBento(ThemeModeController());
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(find.text('Fee due'), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('fees')));
      await tester.pumpAndSettle();
      // A Home tile push leaves the URL at /home; the detail is
      // asserted by the page on screen, not the location.
      expect(currentLocation(router).split('?').first, '/home');
      expect(find.text('Invoice INV-2026-0114'), findsWidgets);

      // Fixup-U3: back from a Home tile detail returns to Home,
      // not to the tab root the detail belongs to.
      router.pop();
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/home');
      expect(find.text('Fee due'), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('attendance')));
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/home');
      expect(find.text('Attendance'), findsWidgets);

      router.pop();
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/home');
      expect(find.text('Fee due'), findsOneWidget);
    });
  });

  group('Me theme selector, live', () {
    testWidgets('the selector is supplied and switching changes the mode', (
      tester,
    ) async {
      final controller = ThemeModeController();
      final router = await routerWithBento(controller);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      router.go('/me');
      await tester.pumpAndSettle();
      expect(find.byType(ThemeModeSelector), findsOneWidget);
      expect(controller.mode, SchoolThemeMode.lavender);

      await tester.tap(find.text('Dark'));
      await tester.pumpAndSettle();
      expect(controller.mode, SchoolThemeMode.dark);
    });

    testWidgets('switching the selector swaps the active theme', (
      tester,
    ) async {
      final controller = ThemeModeController();
      await tester.pumpWidget(
        ListenableBuilder(
          listenable: controller,
          builder: (context, _) => MaterialApp(
            theme: schoolThemeDataFor(controller.mode),
            home: Scaffold(body: ThemeModeSelector(controller: controller)),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(
        schoolModeOf(tester.element(find.byType(ThemeModeSelector))),
        SchoolThemeMode.lavender,
      );
      await tester.tap(find.text('Dark'));
      await tester.pumpAndSettle();
      expect(
        schoolModeOf(tester.element(find.byType(ThemeModeSelector))),
        SchoolThemeMode.dark,
      );
      await tester.tap(find.text('High contrast'));
      await tester.pumpAndSettle();
      expect(
        schoolModeOf(tester.element(find.byType(ThemeModeSelector))),
        SchoolThemeMode.highContrast,
      );
    });
  });
}
