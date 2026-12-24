import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/ui/floating_pill_nav.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/navigation/app_role.dart';
import 'package:school_platform/core/navigation/app_router.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/models/models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/network/connectivity_monitor.dart';
import 'package:school_platform/core/notifications/deep_links.dart';
import 'package:school_platform/core/notifications/notification_service.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/academics/attendance_page.dart';
import 'package:school_platform/features/auth/login_page.dart';
import 'package:school_platform/features/academics/result_detail_page.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';

import 'chat_repository_test.dart' show conversationJson, messageJson, pageOf;
import 'models_test.dart' show membershipJson, sessionJson, userJson;
import 'test_client.dart';

Map<String, dynamic> loginJsonFor(List<String> roles) => {
  'user': userJson(),
  'session': sessionJson(),
  'memberships': [membershipJson(roles: roles)],
  'csrf_token': 'csrf-1',
  'active_tenant_id': 't-1',
};

Map<String, dynamic> meJsonFor(List<String> roles) => {
  'user': userJson(),
  'memberships': [membershipJson(roles: roles)],
  'roles_in_active_tenant': [
    for (final role in roles)
      {
        'role': role,
        'scope_type': 'tenant',
        'scope_id': 't-1',
        'permissions': <String>[],
      },
  ],
  'active_tenant_id': 't-1',
};

Map<String, dynamic> studentJson({
  String id = 'child-1',
  String firstName = 'Riya',
  String lastName = 'Singh',
}) => {
  'id': id,
  'first_name': firstName,
  'last_name': lastName,
  'enrollment_status': 'active',
};

Map<String, dynamic> invoiceJson({String id = 'INV-2026-0114'}) => {
  'id': id,
  'student_id': 'child-1',
  'invoice_number': id,
  'status': 'issued',
  'total_amount': 10000,
  'paid_amount': 4000,
  'outstanding_amount': 6000,
  'currency': 'INR',
  'due_date': '2099-01-10',
  'lines': [],
  'tenant_id': 't-1',
  'created_at': '2026-12-06T10:00:00Z',
  'updated_at': '2026-12-06T10:00:00Z',
};

/// Answers page requests by path. Anything unscripted answers 501
/// `platform.not_implemented`, which the pages render as an empty
/// or error state instead of crashing, so a router test only needs
/// to script the endpoints its assertions read.
class LenientFakeClient extends http.BaseClient {
  LenientFakeClient(this._handlers);

  final Map<String, http.Response Function(Uri url)> _handlers;
  final List<Uri> requests = [];

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    requests.add(request.url);
    final handler = _handlers[request.url.path];
    final response = handler != null
        ? handler(request.url)
        : jsonResponse(
            errorBody('platform.not_implemented', 'Not implemented.'),
            501,
          );
    return http.StreamedResponse(
      Stream.value(utf8.encode(response.body)),
      response.statusCode,
      headers: response.headers,
    );
  }
}

/// The weekly timetable of one child, a class at 08:00 every day.
http.Response studentTimetableResponse(Uri _) => jsonResponse({
  'student_id': 'child-1',
  'class_name': 'Grade 8-A',
  'data': [
    for (var day = 1; day <= 7; day++)
      {
        'id': 'slot-$day',
        'day_of_week': day,
        'starts_at': '08:00',
        'ends_at': '08:45',
        'subject_name': 'Social Studies',
        'teacher_name': 'Tara Teacher',
        'room': 'Room 8-A',
      },
  ],
}, 200);

Map<String, dynamic> timetableSlotJson() => {
  'id': 'slot-1',
  'structure_id': 'struct-1',
  'subject_id': 'subj-1',
  'staff_user_id': 'teacher-1',
  'day_of_week': DateTime.now().weekday,
  'starts_at': '08:00',
  'ends_at': '08:45',
  'status': 'scheduled',
  'room': 'Room 8-A',
};

Map<String, http.Response Function(Uri)> pageHandlers() {
  return {
    '/api/v1/students': (_) => jsonResponse(
      pageOf([studentJson(), studentJson(id: 'child-2', firstName: 'Aarav')]),
      200,
    ),
    '/api/v1/timetable/students/child-1': studentTimetableResponse,
    '/api/v1/timetable/students/child-2': studentTimetableResponse,
    '/api/v1/timetable': (_) =>
        jsonResponse(pageOf([timetableSlotJson()]), 200),
    '/api/v1/attendance/summary': (_) => jsonResponse({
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
    '/api/v1/communication/unread': (_) =>
        jsonResponse({'data': [], 'total_unread': 0}, 200),
    '/api/v1/communication/conversations': (_) => jsonResponse(pageOf([]), 200),
    '/api/v1/notifications/inbox': (_) => jsonResponse(pageOf([]), 200),
    '/api/v1/finance/invoices': (_) =>
        jsonResponse(pageOf([invoiceJson()]), 200),
    '/api/v1/finance/invoices/INV-2026-0114': (_) =>
        jsonResponse(invoiceJson(), 200),
    '/api/v1/finance/balances/child-1': (_) => jsonResponse({
      'student_id': 'child-1',
      'currency': 'INR',
      'total_outstanding': 6000,
      'overdue_amount': 0,
      'invoice_count': 1,
      'updated_at': '2026-12-06T10:00:00Z',
    }, 200),
    '/api/v1/finance/balances/child-2': (_) => jsonResponse({
      'student_id': 'child-2',
      'currency': 'INR',
      'total_outstanding': 0,
      'overdue_amount': 0,
      'invoice_count': 0,
      'updated_at': '2026-12-06T10:00:00Z',
    }, 200),
    '/api/v1/finance/receipts': (_) => jsonResponse(pageOf([]), 200),
    '/api/v1/communication/conversations/conv-1': (_) =>
        jsonResponse(conversationJson(title: 'Class teacher'), 200),
    '/api/v1/communication/conversations/conv-1/messages': (_) =>
        jsonResponse(pageOf([messageJson(body: 'Hello there')]), 200),
  };
}

({AuthController auth, AuthRepository repo, InMemoryCredentialStore store})
buildAuth(List<String> roles, {List<http.Response>? extraScripted}) {
  final store = InMemoryCredentialStore();
  final scripted = [
    jsonResponse(loginJsonFor(roles), 200),
    jsonResponse(meJsonFor(roles), 200),
    ...?extraScripted,
  ];
  final client = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: FakeHttpClient(scripted),
    maxAttempts: 1,
  );
  final repo = AuthRepository(apiClient: client, credentialStore: store);
  client.onUnauthorized = () => repo.tryRefresh();
  return (auth: AuthController(repository: repo), repo: repo, store: store);
}

AppRouterDeps depsFor({
  required AuthController auth,
  required AuthRepository repo,
  required InMemoryCredentialStore store,
  NavigationScope? scope,
  LenientFakeClient? pagesClient,
}) {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: pagesClient ?? LenientFakeClient(pageHandlers()),
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return AppRouterDeps(
    auth: auth,
    authRepository: repo,
    apiClient: api,
    credentialStore: store,
    connectivity: ConnectivityMonitor(),
    outbox: Outbox(),
    biometric: FakeBiometricUnlock(),
    socket: FakeChatSocket(),
    scope: scope ?? NavigationScope(),
    notificationService: FakeNotificationService(),
  );
}

Future<GoRouter> routerFor(
  List<String> roles, {
  AppRole? role,
  String initialLocation = '/home',
  NavigationScope? scope,
  List<http.Response>? extraScripted,
}) async {
  final built = buildAuth(roles, extraScripted: extraScripted);
  await built.auth.login(identifier: 'riya@example.school', password: 'secret');
  expect(built.auth.status, AuthStatus.authenticated);
  final deps = depsFor(
    auth: built.auth,
    repo: built.repo,
    store: built.store,
    scope: scope,
  );
  return buildAppRouter(deps, role: role, initialLocation: initialLocation);
}

String currentLocation(GoRouter router) {
  return router.routerDelegate.currentConfiguration.uri.toString();
}

void main() {
  group('tabsForRole', () {
    test('every role has exactly 4 tabs, Me is never a tab', () {
      for (final role in AppRole.values) {
        expect(tabsForRole(role).length, 4);
        expect(tabsForRole(role).map((t) => t.tab), isNot(contains(AppTab.me)));
      }
    });

    test('parent tabs are Home, Learning, Pay, Messages', () {
      expect(tabsForRole(AppRole.family).map((t) => t.label).toList(), [
        'Home',
        'Learning',
        'Fees',
        'Messages',
      ]);
    });

    test('teacher tabs are Home, Classes, Approvals, Messages', () {
      expect(tabsForRole(AppRole.teacher).map((t) => t.label).toList(), [
        'Home',
        'Classes',
        'Approvals',
        'Messages',
      ]);
    });

    test('warden tabs are Home, Hostel, Approvals, Messages', () {
      expect(tabsForRole(AppRole.warden).map((t) => t.label).toList(), [
        'Home',
        'Hostel',
        'Approvals',
        'Messages',
      ]);
    });

    test('driver tabs are Home, Route, Incidents, Messages', () {
      expect(tabsForRole(AppRole.driver).map((t) => t.label).toList(), [
        'Home',
        'Route',
        'Incidents',
        'Messages',
      ]);
    });

    test('no role gets a Campus tab', () {
      for (final role in AppRole.values) {
        expect(
          tabsForRole(role).map((t) => t.label),
          isNot(contains('Campus')),
        );
      }
    });
  });

  group('roleFor', () {
    test('parent resolves to family, teacher to teacher', () {
      expect(
        roleFor(MeResponse.fromJson(meJsonFor(['parent']))),
        AppRole.family,
      );
      expect(
        roleFor(MeResponse.fromJson(meJsonFor(['teacher']))),
        AppRole.teacher,
      );
    });

    test('warden and driver resolve to their own shells', () {
      expect(
        roleFor(MeResponse.fromJson(meJsonFor(['warden']))),
        AppRole.warden,
      );
      expect(
        roleFor(MeResponse.fromJson(meJsonFor(['driver']))),
        AppRole.driver,
      );
    });

    test('staff wins when a user holds both family and staff roles', () {
      expect(
        roleFor(MeResponse.fromJson(meJsonFor(['parent', 'teacher']))),
        AppRole.teacher,
      );
    });

    test('administrator falls back to the teacher shell', () {
      expect(
        roleFor(MeResponse.fromJson(meJsonFor(['institution_administrator']))),
        AppRole.teacher,
      );
    });
  });

  group('locationForDeepLink', () {
    test('chat, conversation, and alert links resolve to message routes', () {
      expect(
        locationForDeepLink(DeepLink.parse('schoolapp://chat')),
        '/messages',
      );
      expect(
        locationForDeepLink(DeepLink.parse('schoolapp://chat/conv-9')),
        '/messages/conv-9',
      );
      expect(
        locationForDeepLink(
          DeepLink.parse('schoolapp://notifications/notif-7'),
        ),
        '/messages/alerts/notif-7',
      );
    });

    test('unknown links fall back to home', () {
      expect(locationForDeepLink(DeepLink.parse('schoolapp://bogus')), '/home');
    });

    test('invoice links in either noun form resolve to the invoice detail', () {
      expect(
        locationForDeepLink(
          DeepLink.parse('schoolapp://finance/invoices/INV-2026-0114'),
        ),
        '/fees/invoices/INV-2026-0114',
      );
      expect(
        locationForDeepLink(
          DeepLink.parse('schoolapp://fees/invoices/INV-2026-0114'),
        ),
        '/fees/invoices/INV-2026-0114',
      );
      expect(
        locationForDeepLink(
          DeepLink.parse('https://app.example/finance/invoices/INV-2026-0114'),
        ),
        '/fees/invoices/INV-2026-0114',
      );
    });
  });

  group('router redirect', () {
    testWidgets('unauthenticated access to /fees lands on /login', (
      tester,
    ) async {
      final built = buildAuth(['parent']);
      final deps = depsFor(
        auth: built.auth,
        repo: built.repo,
        store: built.store,
      );
      final router = buildAppRouter(deps, initialLocation: '/fees');
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(currentLocation(router), '/login');
      expect(find.byType(LoginPage), findsOneWidget);
    });

    testWidgets(
      'a parent deep link to an invoice opens Invoice INV-2026-0114',
      (tester) async {
        final router = await routerFor([
          'parent',
        ], initialLocation: '/fees/invoices/INV-2026-0114');
        await tester.pumpWidget(MaterialApp.router(routerConfig: router));
        await tester.pumpAndSettle();
        // The shell scopes the child-carrying invoice route to the
        // first child it loaded, so the child query joins the URL.
        expect(
          currentLocation(router),
          '/fees/invoices/INV-2026-0114?child=child-1',
        );
        expect(find.byType(InvoiceDetailPage), findsOneWidget);
        expect(find.text('Invoice INV-2026-0114'), findsWidgets);
      },
    );

    testWidgets(
      'attendance deep link keeps its child and term query parameters',
      (tester) async {
        final router = await routerFor([
          'parent',
        ], initialLocation: '/learning/attendance?child=child-2&term=2026-1');
        await tester.pumpWidget(MaterialApp.router(routerConfig: router));
        await tester.pumpAndSettle();
        expect(
          currentLocation(router),
          '/learning/attendance?child=child-2&term=2026-1',
        );
        expect(find.byType(AttendancePage), findsOneWidget);
        expect(find.text('Attendance'), findsWidgets);
      },
    );

    testWidgets('a thread deep link opens the conversation thread', (
      tester,
    ) async {
      final router = await routerFor([
        'parent',
      ], initialLocation: '/messages/conv-1');
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(currentLocation(router), '/messages/conv-1');
      expect(find.text('Hello there'), findsOneWidget);
    });
  });

  group('tab back stacks', () {
    testWidgets('a detail covers the nav, slides, and swipes back', (
      tester,
    ) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(
        MaterialApp.router(
          theme: schoolThemeDataFor(SchoolThemeMode.lavender),
          routerConfig: router,
        ),
      );
      await tester.pumpAndSettle();
      expect(currentLocation(router), '/home?child=child-1');

      router.go('/learning/attendance');
      await tester.pumpAndSettle();
      expect(find.byType(AttendancePage), findsOneWidget);
      expect(find.byType(FloatingPillNav), findsNothing);

      // The back arrow returns to the Learning tab.
      await tester.tap(find.byType(BackButton));
      await tester.pumpAndSettle();
      expect(find.byType(AttendancePage), findsNothing);
      expect(find.byType(FloatingPillNav), findsOneWidget);
      expect(currentLocation(router), '/learning?child=child-1');

      // A drag from the left edge does the same. This fails when a route
      // falls back to go_router's page without a transition.
      router.go('/learning/attendance');
      await tester.pumpAndSettle();
      await tester.timedDragFrom(
        const Offset(2, 300),
        const Offset(600, 0),
        const Duration(milliseconds: 300),
      );
      await tester.pumpAndSettle();
      expect(find.byType(AttendancePage), findsNothing);
      expect(currentLocation(router), '/learning?child=child-1');
    });
  });

  group('child and role re-scoping', () {
    testWidgets(
      'switching the selected child rewrites the child query parameter',
      (tester) async {
        final scope = NavigationScope();
        final router = await routerFor(
          ['parent'],
          scope: scope,
          initialLocation: '/learning/attendance?term=2026-1',
        );
        await tester.pumpWidget(MaterialApp.router(routerConfig: router));
        await tester.pumpAndSettle();
        scope.selectChild('child-1');
        await tester.pumpAndSettle();
        expect(
          currentLocation(router),
          '/learning/attendance?term=2026-1&child=child-1',
        );
        scope.selectChild('child-2');
        await tester.pumpAndSettle();
        expect(
          currentLocation(router),
          '/learning/attendance?term=2026-1&child=child-2',
        );
      },
    );

    testWidgets('a teacher shell shows Classes and not Learning', (
      tester,
    ) async {
      final router = await routerFor(['teacher']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(find.bySemanticsLabel('Classes'), findsOneWidget);
      expect(find.bySemanticsLabel('Approvals'), findsOneWidget);
      expect(find.bySemanticsLabel('Learning'), findsNothing);
      expect(find.bySemanticsLabel('Fees'), findsNothing);
    });

    testWidgets('a warden shell shows Hostel, a driver shell shows Route', (
      tester,
    ) async {
      final wardenRouter = await routerFor(['warden']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: wardenRouter));
      await tester.pumpAndSettle();
      expect(find.bySemanticsLabel('Hostel'), findsOneWidget);

      final driverRouter = await routerFor(['driver']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: driverRouter));
      await tester.pumpAndSettle();
      expect(find.bySemanticsLabel('Route'), findsOneWidget);
      expect(find.bySemanticsLabel('Incidents'), findsOneWidget);
    });
  });

  group('lock screen', () {
    testWidgets('locking returns to the exact screen left after unlock', (
      tester,
    ) async {
      final scope = NavigationScope();
      final built = buildAuth(
        ['parent'],
        extraScripted: [
          jsonResponse(meJsonFor(['parent']), 200),
        ],
      );
      await built.auth.login(
        identifier: 'riya@example.school',
        password: 'secret',
      );
      expect(built.auth.status, AuthStatus.authenticated);
      await built.store.writeBiometricEnabled(true);
      final deps = depsFor(
        auth: built.auth,
        repo: built.repo,
        store: built.store,
        scope: scope,
      );
      final router = buildAppRouter(
        deps,
        initialLocation: '/learning/attendance?child=child-1&term=2026-1',
      );
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(
        currentLocation(router),
        '/learning/attendance?child=child-1&term=2026-1',
      );

      built.auth.lock();
      // The redirect to /lock fires synchronously on lock(); a
      // pump would already run the fake biometric auto-unlock, so
      // the /lock location is asserted before pumping.
      expect(currentLocation(router), '/lock');

      await tester.pumpAndSettle();
      expect(
        currentLocation(router),
        '/learning/attendance?child=child-1&term=2026-1',
      );
      expect(find.byType(AttendancePage), findsOneWidget);
    });
  });

  group('detail routes resolve to real screens', () {
    testWidgets('a result id opens the result detail page', (tester) async {
      final router = await routerFor([
        'parent',
      ], initialLocation: '/learning/results/half-yearly?child=child-1');
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(find.byType(ResultDetailPage), findsOneWidget);
    });
  });
}
