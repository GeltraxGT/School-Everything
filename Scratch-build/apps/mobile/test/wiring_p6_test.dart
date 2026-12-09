import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/navigation/app_role.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/models/models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/academics/child_picker_page.dart';
import 'package:school_platform/features/academics/result_detail_page.dart';
import 'package:school_platform/features/academics/student_detail_page.dart';
import 'package:school_platform/features/auth/role_picker_page.dart';
import 'package:school_platform/features/chat/message_thread_page.dart';
import 'package:school_platform/features/finance/pay_page.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/features/home/home_models.dart';

import 'app_router_test.dart'
    show
        LenientFakeClient,
        currentLocation,
        meJsonFor,
        pageHandlers,
        routerFor,
        studentJson;
import 'chat_repository_test.dart' show conversationJson, messageJson, pageOf;
import 'finance_repository_test.dart'
    show apiWithFake, invoiceJson, paymentJson, receiptJson;
import 'sample_data.dart';
import 'test_client.dart';

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

Map<String, dynamic> studentWithYear({
  String id = 'child-1',
  String firstName = 'Riya',
}) => {
  'id': id,
  'first_name': firstName,
  'last_name': 'Singh',
  'enrollment_status': 'active',
  'academic_year_id': 'year-1',
};

void main() {
  group('reconciled route table: every Home tile destination resolves', () {
    Future<void> assertResolves(
      WidgetTester tester,
      List<String> roles,
      AppRole role,
      List<HomeTileData> tiles,
    ) async {
      final router = await routerFor(roles, role: role);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      for (final tile in tiles) {
        router.go(tile.destination);
        await tester.pumpAndSettle();
        expect(
          find.textContaining('No page for'),
          findsNothing,
          reason: 'tile ${tile.id} fires ${tile.destination}',
        );
        expect(
          currentLocation(router).split('?').first,
          tile.destination.split('?').first,
        );
      }
    }

    testWidgets('parent tiles', (tester) async {
      await assertResolves(
        tester,
        ['parent'],
        AppRole.family,
        parentHomeTiles(sampleParentData()),
      );
    });

    testWidgets('student tiles', (tester) async {
      await assertResolves(
        tester,
        ['student'],
        AppRole.family,
        studentHomeTiles(sampleStudentData()),
      );
    });

    testWidgets('teacher tiles', (tester) async {
      await assertResolves(
        tester,
        ['teacher'],
        AppRole.teacher,
        teacherHomeTiles(sampleTeacherData),
      );
    });

    testWidgets('warden tiles', (tester) async {
      await assertResolves(
        tester,
        ['warden'],
        AppRole.warden,
        wardenHomeTiles(sampleWardenData),
      );
    });

    testWidgets('transport tiles', (tester) async {
      await assertResolves(
        tester,
        ['driver'],
        AppRole.driver,
        transportHomeTiles(sampleTransportData),
      );
    });

    testWidgets('pickers, student detail, and analytics resolve', (
      tester,
    ) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      for (final location in [
        '/role',
        '/child',
        '/students/child-1',
        '/me/analytics',
      ]) {
        router.go(location);
        await tester.pumpAndSettle();
        expect(
          find.textContaining('No page for'),
          findsNothing,
          reason: location,
        );
      }
      expect(find.text('Analytics'), findsWidgets);

      final driverRouter = await routerFor(['driver'], role: AppRole.driver);
      await tester.pumpWidget(
        MaterialApp.router(routerConfig: driverRouter),
      );
      await tester.pumpAndSettle();
      driverRouter.go('/incidents');
      await tester.pumpAndSettle();
      expect(find.textContaining('No page for'), findsNothing);
      expect(find.text('Incidents'), findsWidgets);
    });
  });

  group('fee to payment flow', () {
    testWidgets('invoice detail to pay to receipt states', (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(invoiceJson(), 200),
        jsonResponse(paymentJson(), 200),
      ]);
      await tester.pumpWidget(
        wrap(PayPage(apiClient: apiWithFake(fake), invoiceId: 'inv-1')),
      );
      await tester.pumpAndSettle();
      expect(find.text('Invoice INV-001'), findsOneWidget);
      expect(find.text('Pay INR 6,000.00'), findsOneWidget);

      await tester.enterText(find.byType(TextField).first, '6000');
      await tester.tap(find.text('Pay INR 6,000.00'));
      await tester.pumpAndSettle();
      expect(find.text('Payment recorded'), findsOneWidget);
      expect(find.text('View receipt'), findsOneWidget);

      final post = fake.requests[1];
      expect(post.url.path, '/api/v1/finance/payments');
      expect(post.headers['Idempotency-Key'], isNotNull);
      expect(
        jsonDecode(fake.requestBodies[1]!)['amount'],
        6000,
      );
    });

    testWidgets('a failed payment retries with the same idempotency key', (
      tester,
    ) async {
      final fake = FakeHttpClient([
        jsonResponse(invoiceJson(), 200),
        jsonResponse(
          errorBody('finance.payment_failed', 'The payment did not go through.'),
          500,
        ),
        jsonResponse(paymentJson(), 200),
      ]);
      await tester.pumpWidget(
        wrap(PayPage(apiClient: apiWithFake(fake), invoiceId: 'inv-1')),
      );
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField).first, '6000');
      await tester.tap(find.text('Pay INR 6,000.00'));
      await tester.pumpAndSettle();
      expect(find.text('The payment did not go through.'), findsOneWidget);

      await tester.tap(find.text('Pay INR 6,000.00'));
      await tester.pumpAndSettle();
      expect(find.text('Payment recorded'), findsOneWidget);
      expect(
        fake.requests[1].headers['Idempotency-Key'],
        fake.requests[2].headers['Idempotency-Key'],
      );
    });

    test('receipt lookup lists receipts for the invoice', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([receiptJson()]), 200),
      ]);
      final api = apiWithFake(fake);
      final receipts = await api
          .get('/api/v1/finance/receipts', query: {'invoice_id': 'inv-1'});
      expect(receipts.statusCode, 200);
    });
  });

  group('parent scoping', () {
    testWidgets('dashboard follows the scoped child', (tester) async {
      // Path-based handlers: Home loads every linked child, so a
      // scripted-order client cannot express the reads.
      final handlers = pageHandlers();
      handlers['/api/v1/students'] = (_) => jsonResponse(
        pageOf([
          studentWithYear(),
          studentWithYear(id: 'child-2', firstName: 'Aarav'),
        ]),
        200,
      );
      handlers['/api/v1/attendance/summary'] = (uri) {
        final scoped = uri.queryParameters['student_id'] == 'child-2';
        return jsonResponse({
          'student_id': uri.queryParameters['student_id'],
          'from': '2026-11-07',
          'to': '2026-12-06',
          'total_sessions': scoped ? 10 : 0,
          'present': scoped ? 9 : 0,
          'absent': scoped ? 1 : 0,
          'late': 0,
          'excused': 0,
          'attendance_percentage': scoped ? 90.0 : null,
        }, 200);
      };
      final client = LenientFakeClient(handlers);
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: client,
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      await tester.pumpWidget(
        wrap(
          DashboardPage(
            apiClient: api,
            currentUserId: 'user-1',
            initialChildId: 'child-2',
          ),
        ),
      );
      await tester.pumpAndSettle();
      final summaryRequests = client.requests.where(
        (u) => u.path == '/api/v1/attendance/summary',
      );
      expect(
        summaryRequests.map((u) => u.queryParameters['student_id']),
        contains('child-2'),
      );
      expect(find.text('90.0%'), findsOneWidget);
      // The scoped child is listed first, above the other child.
      expect(
        tester.getTopLeft(find.text('Aarav Singh')).dy,
        lessThan(tester.getTopLeft(find.text('Riya Singh')).dy),
      );
    });

    testWidgets('a parent session renders no school-wide figures', (
      tester,
    ) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentWithYear()]), 200),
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
        jsonResponse({'data': [], 'total_unread': 0}, 200),
        jsonResponse(pageOf([]), 200),
      ]);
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
      for (final leaked in [
        '214 overdue',
        '31.8',
        'school-wide',
        'overdue accounts',
      ]) {
        expect(find.textContaining(leaked), findsNothing);
      }
      expect(find.text('90.0%'), findsOneWidget);
    });

    test('no parent tile links to the school-wide analytics page', () {
      final destinations = parentHomeTiles(
        sampleParentData(),
      ).map((t) => t.destination);
      expect(
        destinations.any((d) => d.contains('analytics')),
        isFalse,
      );
    });
  });

  group('thread route fetches by id', () {
    testWidgets('the title names the conversation, not the id', (
      tester,
    ) async {
      final fake = FakeHttpClient([
        jsonResponse(conversationJson(title: 'Class teacher'), 200),
        jsonResponse(pageOf([messageJson(body: 'Hello there')]), 200),
        jsonResponse({
          'conversation_id': 'conv-1',
          'user_id': 'user-1',
          'unread_count': 0,
          'last_read_message_id': 'msg-1',
        }, 200),
      ]);
      await tester.pumpWidget(
        wrap(
          MessageThreadPage(
            apiClient: apiWithFake(fake),
            outbox: Outbox(),
            currentUserId: 'user-1',
            conversationId: 'conv-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Class teacher'), findsOneWidget);
      expect(find.text('Hello there'), findsOneWidget);
      expect(fake.requests.first.url.path,
          '/api/v1/communication/conversations/conv-1');
    });
  });

  group('student and result detail', () {
    testWidgets('student detail shows the record and its links', (
      tester,
    ) async {
      // The detail loads the record, then the shared health
      // loader: attendance summary, terms, the term report card,
      // and invoices, in that order.
      final fake = FakeHttpClient([
        jsonResponse(studentWithYear(), 200),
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
        jsonResponse(
          pageOf([
            {
              'id': 'term-half',
              'academic_year_id': 'year-1',
              'name': 'Half-yearly',
              'starts_on': '2026-09-01',
              'ends_on': '2026-12-20',
              'status': 'active',
            },
          ]),
          200,
        ),
        jsonResponse(
          pageOf([
            {
              'student_id': 'child-1',
              'term_id': 'term-half',
              'overall_percentage': 88.5,
              'overall_grade': 'A',
              'rank': 3,
              'assessments': [],
            },
          ]),
          200,
        ),
        jsonResponse(pageOf([invoiceJson()]), 200),
      ]);
      await tester.pumpWidget(
        wrap(
          StudentDetailPage(
            apiClient: apiWithFake(fake),
            studentId: 'child-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Riya Singh'), findsWidgets);
      expect(find.text('Attendance'), findsOneWidget);
      expect(find.text('Results'), findsOneWidget);
      expect(find.text('Fees'), findsOneWidget);
      expect(find.text('90.0%'), findsOneWidget);
      expect(find.text('A · Rank 3'), findsOneWidget);
      expect(find.text('40% paid'), findsOneWidget);
    });

    testWidgets('result detail loads the term report card', (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentWithYear()]), 200),
        jsonResponse(
          pageOf([
            {
              'id': 'term-half',
              'academic_year_id': 'year-1',
              'name': 'Half-yearly',
              'starts_on': '2026-09-01',
              'ends_on': '2026-12-20',
              'status': 'active',
            },
          ]),
          200,
        ),
        jsonResponse(
          pageOf([
            {
              'student_id': 'child-1',
              'term_id': 'term-half',
              'overall_percentage': 88.5,
              'overall_grade': 'A',
              'rank': 3,
              'assessments': [
                {
                  'id': 'mark-1',
                  'assessment_id': 'asm-1',
                  'student_id': 'child-1',
                  'absent': false,
                  'corrected': false,
                  'marks': 88,
                  'grade': 'A',
                },
              ],
            },
          ]),
          200,
        ),
      ]);
      await tester.pumpWidget(
        wrap(
          ResultDetailPage(
            apiClient: apiWithFake(fake),
            resultId: 'half-yearly',
            initialChildId: 'child-1',
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Result · Half-yearly'), findsOneWidget);
      expect(find.textContaining('88.5%'), findsOneWidget);
      expect(find.textContaining('Rank 3'), findsOneWidget);
    });
  });

  group('pickers', () {
    testWidgets('child picker scopes the shell to the picked child', (
      tester,
    ) async {
      final scope = NavigationScope();
      final fake = FakeHttpClient([
        jsonResponse(
          pageOf([studentJson(), studentJson(id: 'child-2', firstName: 'Aarav')]),
          200,
        ),
      ]);
      final router = GoRouter(
        initialLocation: '/child',
        routes: [
          GoRoute(
            path: '/child',
            builder: (context, state) => ChildPickerPage(
              apiClient: apiWithFake(fake),
              scope: scope,
            ),
          ),
          GoRoute(
            path: '/home',
            builder: (context, state) =>
                const Scaffold(body: Text('Home')),
          ),
        ],
      );
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Aarav Singh'));
      await tester.pumpAndSettle();
      expect(scope.selectedChildId, 'child-2');
      expect(find.text('Home'), findsOneWidget);
    });

    testWidgets('role picker lists only the session roles', (tester) async {
      final scope = NavigationScope();
      final router = GoRouter(
        initialLocation: '/role',
        routes: [
          GoRoute(
            path: '/role',
            builder: (context, state) => RolePickerPage(
              auth: _FakeAuth(),
              scope: scope,
            ),
          ),
          GoRoute(
            path: '/home',
            builder: (context, state) =>
                const Scaffold(body: Text('Home')),
          ),
        ],
      );
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();
      expect(find.text('Teacher'), findsOneWidget);
      expect(find.text('Family'), findsOneWidget);
      await tester.tap(find.text('Teacher'));
      await tester.pumpAndSettle();
      expect(scope.selectedRole, AppRole.teacher);
    });
  });
}

/// Minimal [AuthController] stand-in carrying a teacher and a
/// parent membership, so the role picker test does not need a
/// login round-trip. Only `me` is read by the picker.
class _FakeAuth extends AuthController {
  _FakeAuth()
      : _me = MeResponse.fromJson(meJsonFor(['teacher', 'parent'])),
        super(
          repository: AuthRepository(
            apiClient: apiWithFake(FakeHttpClient([])),
            credentialStore: InMemoryCredentialStore(),
          ),
        );

  final MeResponse _me;

  @override
  MeResponse? get me => _me;
}
