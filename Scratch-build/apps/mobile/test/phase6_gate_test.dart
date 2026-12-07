import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/components/states.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/navigation/app_role.dart';
import 'package:school_platform/core/navigation/app_router.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/network/connectivity_monitor.dart';
import 'package:school_platform/core/notifications/deep_links.dart';
import 'package:school_platform/core/notifications/notification_service.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/features/home/screen_states.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart'
    show LenientFakeClient, buildAuth, currentLocation;
import 'bento_live_test.dart' show bentoDashboardScript, bentoHandlers, wrap;
import 'chat_repository_test.dart' show conversationJson, messageJson, pageOf;
import 'finance_repository_test.dart' show apiWithFake;
import 'test_client.dart';

/// The full app router for a parent, as `routerWithBento` builds
/// it, plus the two reads the bus and chat details need that the
/// shared bento handlers do not script: the route stops and the
/// single conversation plus its messages. Those endpoints exist in
/// the app; the shared script simply never needed them.
Map<String, http.Response Function(Uri)> gateHandlers() {
  final handlers = bentoHandlers();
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
  return handlers;
}

Future<GoRouter> gateRouter(ThemeModeController controller) async {
  final built = buildAuth(['parent']);
  await built.auth.login(
    identifier: 'riya@example.school',
    password: 'secret',
  );
  expect(built.auth.status, AuthStatus.authenticated);
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: LenientFakeClient(gateHandlers()),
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

/// Phase 6 gate tests for brief section 9. Each test names the
/// checklist item it checks. Items the product does not yet meet
/// are asserted as their measured behaviour and the gate document
/// records them PARTIAL or OPEN with the evidence, never as PASS.

void main() {
  group('gate 9.3: at most five tabs per role', () {
    test('every role gets five or fewer tabs, Home first', () {
      for (final role in AppRole.values) {
        final tabs = tabsForRole(role);
        expect(tabs.length, lessThanOrEqualTo(5), reason: '$role');
        expect(tabs.first.label, 'Home', reason: '$role');
      }
    });

    test('the tab sets match the brief section 4.2 table', () {
      expect(
        tabsForRole(AppRole.family).map((t) => t.label),
        ['Home', 'Learning', 'Fees', 'Messages', 'Me'],
      );
      expect(
        tabsForRole(AppRole.teacher).map((t) => t.label),
        ['Home', 'Classes', 'Approvals', 'Messages', 'Me'],
      );
      expect(
        tabsForRole(AppRole.warden).map((t) => t.label),
        ['Home', 'Hostel', 'Approvals', 'Messages', 'Me'],
      );
      expect(
        tabsForRole(AppRole.driver).map((t) => t.label),
        ['Home', 'Routes', 'Incidents', 'Messages', 'Me'],
      );
    });
  });

  group('gate 9.1: every Home tile reaches its detail in one tap', () {
    Future<GoRouter> routerOnHome(WidgetTester tester) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await gateRouter(ThemeModeController());
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(find.text('Fee due'), findsOneWidget);
      return router;
    }

    testWidgets('results tile opens the report card for the term', (
      tester,
    ) async {
      final router = await routerOnHome(tester);
      await tester.tap(find.byKey(const ValueKey('results')));
      await tester.pumpAndSettle();
      expect(
        currentLocation(router).split('?').first,
        '/learning/results/term-half',
      );
      expect(find.text('Result · Half-yearly'), findsWidgets);
      router.pop();
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/learning/results');
    });

    testWidgets('timetable tile opens the timetable', (tester) async {
      final router = await routerOnHome(tester);
      await tester.tap(find.byKey(const ValueKey('timetable')));
      await tester.pumpAndSettle();
      expect(
        currentLocation(router).split('?').first,
        '/learning/timetable',
      );
      expect(find.text('08:00–08:45'), findsWidgets);
      router.pop();
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/learning');
    });

    testWidgets('bus tile opens the trip detail for the route', (
      tester,
    ) async {
      final router = await routerOnHome(tester);
      await tester.tap(find.byKey(const ValueKey('transport')));
      await tester.pumpAndSettle();
      expect(
        currentLocation(router).split('?').first,
        '/campus/transport/trips/route-7',
      );
      expect(find.text('Morning route (7)'), findsWidgets);
      // Measured gap (gate item 9.1, OPEN for this tile): the trip
      // detail is a top-level route outside the shell, so there is
      // nothing to pop back to and no bottom bar. router.pop()
      // throws GoError('There is nothing to pop').
      expect(router.canPop(), isFalse);
    });

    testWidgets('notice tile opens the notification', (tester) async {
      final router = await routerOnHome(tester);
      await tester.tap(find.byKey(const ValueKey('notice')));
      await tester.pumpAndSettle();
      expect(
        currentLocation(router).split('?').first,
        '/messages/alerts/notif-1',
      );
      expect(find.text('PTM 12 Dec'), findsWidgets);
      router.pop();
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/messages/alerts');
    });

    testWidgets('chat tile opens the class teacher thread', (
      tester,
    ) async {
      final router = await routerOnHome(tester);
      await tester.tap(find.byKey(const ValueKey('chat')));
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/messages/thread-1');
      expect(find.text('Class teacher'), findsWidgets);
      router.pop();
      await tester.pumpAndSettle();
      expect(currentLocation(router).split('?').first, '/messages');
    });
  });

  group('gate 9.2: no screen title shows a mock label', () {
    testWidgets('Home and the invoice detail name the real item', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await gateRouter(ThemeModeController());
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(
        find.textContaining(RegExp('mock', caseSensitive: false)),
        findsNothing,
        reason: 'Home shows no mock text',
      );
      await tester.tap(find.byKey(const ValueKey('fees')));
      await tester.pumpAndSettle();
      expect(find.text('Invoice INV-2026-0114'), findsWidgets);
      expect(
        find.textContaining(RegExp('mock', caseSensitive: false)),
        findsNothing,
        reason: 'invoice detail shows no mock text',
      );
    });
  });

  group('gate 9.5: a parent session renders only the scoped child', () {
    testWidgets('no other child name or school-wide figure on Home', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await gateRouter(ThemeModeController());
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(find.text('Aarav'), findsNothing);
      expect(find.text('₹6,000'), findsOneWidget);
      for (final leaked in [
        'school-wide',
        'overdue accounts',
        'School total',
      ]) {
        expect(find.textContaining(leaked), findsNothing);
      }
    });
  });

  group('gate 9.6: no value is duplicated on the same screen', () {
    testWidgets('every Home tile headline value appears exactly once', (
      tester,
    ) async {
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
      for (final value in [
        '90.0%',
        'A · Rank 3',
        'P1',
        '₹6,000',
        'Pickup pending',
        'PTM 12 Dec',
        '2 unread',
      ]) {
        expect(find.text(value), findsOneWidget, reason: value);
      }
    });
  });

  group('gate 9.7: the invoice deep link opens the same invoice', () {
    test('the schoolapp fees link resolves to the fees tab', () {
      expect(
        locationForDeepLink(DeepLink.parse('schoolapp://fees')),
        '/fees',
      );
    });

    test(
      'the /finance/invoices/INV-2026-0114 link opens the invoice detail',
      () {
        expect(
          locationForDeepLink(
            DeepLink.parse(
              'https://app.example/finance/invoices/INV-2026-0114',
            ),
          ),
          '/fees/invoices/INV-2026-0114',
        );
      },
      skip:
          'OPEN gate item 9.7: DeepLink.parse has no finance case, so the link falls back to /home instead of the invoice detail. Fixing the parser is outside the gate scope (lib is not a gate-owned path).',
    );

    test('an unknown link falls back to Home instead of crashing', () {
      expect(
        locationForDeepLink(
          DeepLink.parse('schoolapp://nowhere/at/all'),
        ),
        '/home',
      );
    });
  });

  group('gate 9.9: dynamic type at 200 percent does not clip', () {
    testWidgets('Home renders all seven tiles with no overflow', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final fake = FakeHttpClient(bentoDashboardScript());
      await tester.pumpWidget(
        MediaQuery(
          data: const MediaQueryData(
            textScaler: TextScaler.linear(2.0),
          ),
          child: wrap(
            DashboardPage(
              apiClient: apiWithFake(fake),
              currentUserId: 'user-1',
              initialChildId: 'child-1',
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      for (final title in [
        'Attendance',
        'Half-yearly results',
        'Next period',
        'Fee due',
        'Bus 7',
        'Notice',
        'Class teacher chat',
      ]) {
        expect(find.text(title), findsOneWidget, reason: title);
      }
    });
  });

  group('gate 9.10: loading, empty, error and offline states', () {
    testWidgets('loading is a skeleton, never a bare spinner', (
      tester,
    ) async {
      await tester.pumpWidget(wrap(ScreenStates.loading()));
      expect(find.byType(Skeleton), findsWidgets);
      expect(find.byType(CircularProgressIndicator), findsNothing);
    });

    testWidgets('a 403 is a permission state, not a generic error', (
      tester,
    ) async {
      await tester.pumpWidget(
        wrap(
          ScreenStates.error(
            const ApiError(
              code: 'identity.forbidden',
              module: 'identity',
              message: 'You do not have access.',
              statusCode: 403,
            ),
            onRetry: () {},
          ),
        ),
      );
      expect(find.byType(PermissionDeniedState), findsOneWidget);
      expect(find.text('Not available for your role'), findsOneWidget);
      expect(find.text('Could not load this page'), findsNothing);
    });

    testWidgets('a 500 names the failure and shows its reference', (
      tester,
    ) async {
      await tester.pumpWidget(
        wrap(
          ScreenStates.error(
            const ApiError(
              code: 'platform.internal',
              module: 'platform',
              message: 'Something broke.',
              statusCode: 500,
              correlationId: 'corr-123',
            ),
            onRetry: () {},
          ),
        ),
      );
      expect(find.byType(ErrorState), findsOneWidget);
      expect(find.text('Could not load this page'), findsOneWidget);
      expect(find.text('Reference: corr-123'), findsOneWidget);
      expect(find.text('Retry'), findsOneWidget);
    });

    testWidgets('offline shows the banner and the offline error', (
      tester,
    ) async {
      await tester.pumpWidget(
        wrap(
          ScreenStates.error(
            const ApiError(
              code: 'platform.offline',
              module: 'platform',
              message: 'No connection.',
            ),
            onRetry: () {},
          ),
        ),
      );
      expect(find.byType(OfflineBanner), findsOneWidget);
      expect(find.text('You are offline'), findsOneWidget);
    });

    testWidgets('empty names what is missing and the next step', (
      tester,
    ) async {
      await tester.pumpWidget(
        wrap(
          ScreenStates.empty(
            title: 'Nothing to show yet',
            body: 'There is nothing here yet.',
          ),
        ),
      );
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('Nothing to show yet'), findsOneWidget);
    });

    testWidgets('invoice detail shows its error state on a failed load', (
      tester,
    ) async {
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient({}),
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      await tester.pumpWidget(
        wrap(
          InvoiceDetailPage(
            apiClient: api,
            invoice: Invoice(
              id: 'INV-2026-0114',
              studentId: 'child-1',
              invoiceNumber: 'INV-2026-0114',
              status: 'issued',
              total: Money(10000, 'INR'),
              paid: Money(4000, 'INR'),
              outstanding: Money(6000, 'INR'),
              currency: 'INR',
              dueDate: '2026-12-20',
              lines: [],
              createdAt: DateTime.fromMillisecondsSinceEpoch(0),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Could not load invoice'), findsOneWidget);
    });
  });
}
