import 'dart:ui' as ui;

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
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/ui/floating_pill_nav.dart';
import 'package:school_platform/core/ui/motion.dart' show Shimmer;
import 'package:school_platform/features/home/child_health.dart';
import 'package:school_platform/features/home/child_home_card.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/features/home/home_models.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart'
    show
        LenientFakeClient,
        buildAuth,
        depsFor,
        pageHandlers,
        studentTimetableResponse;
import 'bento_live_test.dart'
    show
        bentoDashboardScript,
        bentoHandlers,
        bentoInvoiceJson,
        bentoStudentJson;
import 'finance_repository_test.dart' show apiWithFake;
import 'chat_repository_test.dart' show conversationJson, messageJson, pageOf;
import 'test_client.dart';

/// The six overview tiles, by their visible label.
const homeTileLabels = [
  'Timetable',
  'Homework',
  'Grades',
  'Test results',
  'Circulars',
  'Events',
];

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

/// The full parent router with the reads the Home deep links need:
/// the shared bento handlers plus the single-student read the
/// child detail fetches, the route stops, and the thread.
Future<GoRouter> homeLavenderRouter() async {
  final built = buildAuth(['parent']);
  await built.auth.login(identifier: 'riya@example.school', password: 'secret');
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
  handlers['/api/v1/communication/conversations/thread-1/messages'] = (_) =>
      jsonResponse(pageOf([messageJson(conversationId: 'thread-1')]), 200);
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
  await built.auth.login(identifier: 'riya@example.school', password: 'secret');
  expect(built.auth.status, AuthStatus.authenticated);
  final handlers = pageHandlers();
  handlers['/api/v1/timetable/students/child-1'] = (_) => timetableResponse;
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
  group('overview Home: one screen of tiles', () {
    testWidgets('a child with no readable data still renders', (tester) async {
      // Only the students read answers; the overview still renders
      // the child and all six tiles.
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
      expect(find.textContaining('Riya Singh'), findsOneWidget);
      for (final label in homeTileLabels) {
        expect(
          find.bySemanticsLabel(RegExp('^($label): ')),
          findsOneWidget,
          reason: '$label tile',
        );
      }
      expect(find.text('Nothing to show yet'), findsNothing);
    });

    testWidgets('late fees come first on Home, from the real invoices', (
      tester,
    ) async {
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient({
          '/api/v1/students': (_) =>
              jsonResponse(pageOf([bentoStudentJson()]), 200),
          '/api/v1/finance/invoices': (_) => jsonResponse(
            pageOf([
              {...bentoInvoiceJson(), 'due_date': '2026-06-15'},
            ]),
            200,
          ),
        }),
        maxAttempts: 1,
      );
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
      final notice = find.bySemanticsLabel(RegExp('^Fees not paid: ₹6,000'));
      expect(
        tester.getTopLeft(notice).dy,
        lessThan(
          tester.getTopLeft(find.bySemanticsLabel(RegExp('^Homework: '))).dy,
        ),
      );
      expect(
        tester.getTopLeft(notice).dy,
        lessThan(tester.getTopLeft(find.text('Timetable not loaded')).dy),
      );
    });

    testWidgets('the first row shows at once and every row can be reached', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(402, 874);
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
      final first = find.bySemanticsLabel(RegExp('^Timetable: '));
      expect(tester.getRect(first).bottom, lessThanOrEqualTo(874));
      final last = find.bySemanticsLabel(RegExp('^Events: '));
      await tester.ensureVisible(last);
      await tester.pumpAndSettle();
      expect(tester.getRect(last).bottom, lessThanOrEqualTo(874));
    });

    testWidgets('each tile opens its full detail in a sheet', (tester) async {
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
      const details = {
        'Homework': 'Exercise 6.2, questions 1–14',
        'Grades': 'Report card',
        'Test results': 'Grammar test',
        'Circulars': 'Term 2 exam datesheet',
        'Events': 'Annual sports day',
      };
      for (final entry in details.entries) {
        await tester.tap(find.bySemanticsLabel(RegExp('^${entry.key}: ')));
        await tester.pumpAndSettle();
        expect(find.byType(BottomSheet), findsOneWidget, reason: entry.key);
        expect(find.text(entry.value), findsWidgets, reason: entry.key);
        Navigator.of(tester.element(find.byType(BottomSheet))).pop();
        await tester.pumpAndSettle();
        expect(find.byType(BottomSheet), findsNothing);
      }
    });

    testWidgets('loading shows Shimmer skeletons, not a spinner', (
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
      expect(find.byType(Shimmer), findsWidgets);
      expect(find.byType(CircularProgressIndicator), findsNothing);
      await tester.pumpAndSettle();
      expect(find.byType(Shimmer), findsNothing);
    });

    testWidgets('homework ticks off from its sheet', (tester) async {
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
      await tester.tap(find.bySemanticsLabel(RegExp('^Homework: ')));
      await tester.pumpAndSettle();
      final row = find.bySemanticsLabel(
        RegExp(r'^Maths: Exercise 6\.2.*Not done'),
      );
      expect(row, findsOneWidget);
      await tester.tap(row);
      await tester.pumpAndSettle();
      expect(
        find.bySemanticsLabel(RegExp(r'^Maths: Exercise 6\.2.*\. Done')),
        findsOneWidget,
      );
      // Home's own card follows the tick.
      Navigator.of(tester.element(find.byType(BottomSheet))).pop();
      await tester.pumpAndSettle();
      expect(find.text('2 due'), findsOneWidget);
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

    testWidgets('an overdue fee says where to pay on the child card', (
      tester,
    ) async {
      final child = HomeChild(id: 'child-1', name: 'Riya Singh');
      final invoice = Invoice(
        id: 'inv-overdue',
        studentId: 'child-1',
        invoiceNumber: 'INV-000002',
        status: 'overdue',
        total: const Money(1000000, 'INR'),
        paid: const Money(400000, 'INR'),
        outstanding: const Money(600000, 'INR'),
        currency: 'INR',
        dueDate: '2026-06-15',
        lines: const [],
        createdAt: DateTime.utc(2026, 6, 1),
      );
      final tapped = <String>[];
      await tester.pumpWidget(
        wrap(
          ChildHomeCard(
            health: ChildHealth(
              child: child,
              attendancePercent: 92,
              feePercent: 40,
              feeInvoice: invoice,
            ),
            onNavigate: tapped.add,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.textContaining('school fees department.'), findsOneWidget);
      expect(find.text('See attendance'), findsNothing);
      await tester.tap(find.text('See invoice'));
      expect(tapped, ['/fees/invoices/inv-overdue']);
    });

    testWidgets('low attendance puts a See attendance pill on the card', (
      tester,
    ) async {
      final tapped = <String>[];
      await tester.pumpWidget(
        wrap(
          ChildHomeCard(
            health: ChildHealth(
              child: HomeChild(id: 'child-1', name: 'Riya Singh'),
              attendancePercent: 62,
            ),
            onNavigate: tapped.add,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('62.0%'), findsOneWidget);
      expect(find.text('Not yet'), findsNothing);
      await tester.tap(find.text('See attendance'));
      expect(tapped, ['/learning/attendance?child=child-1']);
    });
  });

  group('floating nav is icon-only', () {
    testWidgets('no item shows visible text; labels live in semantics', (
      tester,
    ) async {
      await tester.pumpWidget(
        wrap(
          FloatingPillNav(
            items: const [
              FloatingPillNavItem(icon: Icons.home_outlined, label: 'Home'),
              FloatingPillNavItem(
                icon: Icons.school_outlined,
                activeIcon: Icons.school,
                label: 'Learning',
              ),
              FloatingPillNavItem(icon: Icons.payment, label: 'Pay'),
            ],
            activeIndex: 1,
            onTap: (_) {},
          ),
        ),
      );
      await tester.pumpAndSettle();
      for (final label in ['Home', 'Learning', 'Pay']) {
        expect(find.text(label), findsNothing);
        expect(find.bySemanticsLabel(label), findsOneWidget);
      }
      // The selected item swaps to its filled icon.
      expect(find.byIcon(Icons.school), findsOneWidget);
      expect(find.byIcon(Icons.school_outlined), findsNothing);
      final learning = tester.getSemantics(find.bySemanticsLabel('Learning'));
      final home = tester.getSemantics(find.bySemanticsLabel('Home'));
      expect(learning.flagsCollection.isSelected, ui.Tristate.isTrue);
      expect(home.flagsCollection.isSelected, ui.Tristate.isFalse);
    });

    testWidgets('reduced motion skips the selection animation', (tester) async {
      await tester.pumpWidget(
        MediaQuery(
          data: const MediaQueryData(disableAnimations: true),
          child: wrap(
            FloatingPillNav(
              items: const [
                FloatingPillNavItem(icon: Icons.home_outlined, label: 'Home'),
                FloatingPillNavItem(
                  icon: Icons.school_outlined,
                  label: 'Learning',
                ),
              ],
              activeIndex: 0,
              onTap: (_) {},
            ),
          ),
        ),
      );
      await tester.pump();
      final animated = tester.widgetList<AnimatedContainer>(
        find.byType(AnimatedContainer),
      );
      expect(animated, isNotEmpty);
      expect(animated.every((w) => w.duration == Duration.zero), isTrue);
    });
  });

  group('Learning as a parent (§3.3 fix 3)', () {
    testWidgets('a 403 on the timetable read walls Learning', (tester) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await learningRouter(
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission students.record.read is required.',
          ),
          403,
        ),
      );
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      router.go('/learning');
      await tester.pumpAndSettle();
      expect(find.text('Timetable coming soon'), findsOneWidget);
      expect(find.text('08:00'), findsNothing);
    });

    testWidgets('the same route renders when the read is allowed', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final router = await learningRouter(studentTimetableResponse(Uri()));
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      router.go('/learning');
      await tester.pumpAndSettle();
      expect(find.text('Timetable coming soon'), findsNothing);
      expect(find.text('Social Studies'), findsWidgets);
    });
  });
}
