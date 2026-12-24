import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/components/states.dart';
import 'package:school_platform/core/ui/motion.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/models/models.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/academics/attendance_page.dart';
import 'package:school_platform/features/academics/child_picker_page.dart';
import 'package:school_platform/features/academics/fees_page.dart';
import 'package:school_platform/features/academics/result_detail_page.dart';
import 'package:school_platform/features/academics/results_page.dart';
import 'package:school_platform/features/academics/student_detail_page.dart';
import 'package:school_platform/features/academics/timetable_page.dart';
import 'package:school_platform/features/campus/facilities_page.dart';
import 'package:school_platform/features/campus/hostel_page.dart';
import 'package:school_platform/features/campus/incidents_page.dart';
import 'package:school_platform/features/campus/library_page.dart';
import 'package:school_platform/features/campus/out_pass_page.dart';
import 'package:school_platform/features/campus/roll_call_page.dart';
import 'package:school_platform/features/campus/rooms_page.dart';
import 'package:school_platform/features/campus/route_detail_page.dart';
import 'package:school_platform/features/campus/transport_page.dart';
import 'package:school_platform/features/campus/trip_detail_page.dart';
import 'package:school_platform/features/auth/lock_screen.dart';
import 'package:school_platform/features/auth/login_page.dart';
import 'package:school_platform/features/auth/role_picker_page.dart';
import 'package:school_platform/features/auth/sessions_page.dart';
import 'package:school_platform/features/auth/tenant_select_page.dart';
import 'package:school_platform/features/chat/conversations_page.dart';
import 'package:school_platform/features/chat/message_thread_page.dart';
import 'package:school_platform/features/finance/analytics_dashboard_page.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';
import 'package:school_platform/features/finance/invoice_receipt_page.dart';
import 'package:school_platform/features/finance/pay_page.dart';
import 'package:school_platform/features/finance/receipt_detail_page.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/features/home/section_placeholder.dart';
import 'package:school_platform/features/notifications/inbox_page.dart';
import 'package:school_platform/features/notifications/preferences_page.dart';
import 'package:school_platform/features/staff/approvals_page.dart';
import 'package:school_platform/features/staff/attendance_marking_page.dart';
import 'package:school_platform/features/staff/marks_entry_page.dart';
import 'package:school_platform/features/staff/staff_dashboard_page.dart';

import 'academic_repository_test.dart' show studentJson;
import 'app_router_test.dart' show LenientFakeClient;
import 'auth_state_test.dart' show repositoryFor;
import 'campus_pages_widget_test.dart' show wrap;
import 'campus_repository_test.dart' show pageOf;
import 'chat_controller_test.dart' show offlineApi;
import 'chat_repository_test.dart' show conversationJson;
import 'fake_auth_repository.dart';
import 'finance_repository_test.dart' show invoiceJson, receiptJson;
import 'inbox_repository_test.dart' show deviceJson, preferencesJson;
import 'models_test.dart' show loginJson, meJson, membershipJson, sessionJson;
import 'test_client.dart';

/// Per-screen proof for gate item 10 (exhaustive part): every data
/// screen renders loading as a skeleton, error with a retry and a
/// correlation ID, and offline with the banner, through the shared
/// [ScreenStates] components; empty states are proven per screen in
/// the second group below. Headless widget tests only: no
/// real-device or live-network claim is made here.
///
/// Screens with no async load (splash, profile, campus hub) have no
/// such state to prove and are recorded in the inventory in the
/// handoff, not here. The follow-up groups below prove the states
/// U4a left unproven: notification preferences and sessions (shared
/// states, via HTTP and via the [FakeAuthRepository] harness),
/// tenant select (empty, converted to the shared state here), and
/// login and lock (inline error banner on failure and on offline
/// failure; their loading is the submit-button spinner, an action
/// spinner rather than a page skeleton, so no skeleton assertion
/// applies there). Two shared empty branches are unreachable by
/// construction and are recorded as such in the handoff instead of
/// faked into a test: the preferences `No preferences` branch
/// (fetchPreferences returns an object on every success) and the
/// role picker `No role on this account` branch (availableRoles
/// falls back to Family when nothing matches). What is proven for
/// those two screens is the behaviour a user can actually reach:
/// the empty devices list, and the Family fallback.

/// A client whose requests wait on a gate: the page stays in its
/// loading state until the test releases the gate, so the test can
/// assert the skeleton and then let the requests finish cleanly
/// (a never-completing request would leave ApiClient's 30s timeout
/// timer pending at teardown).
class GatedHttpClient extends http.BaseClient {
  final _gate = Completer<http.Response>();

  void release(http.Response response) {
    if (!_gate.isCompleted) _gate.complete(response);
  }

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final response = await _gate.future;
    return http.StreamedResponse(
      Stream.value(utf8.encode(response.body)),
      response.statusCode,
      headers: response.headers,
    );
  }
}

/// A client that fails every request with a 500 envelope.
class FailHttpClient extends http.BaseClient {
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final body = jsonEncode(errorBody('platform.internal', 'Something broke.'));
    return http.StreamedResponse(
      Stream.value(utf8.encode(body)),
      500,
      headers: {'content-type': 'application/json'},
    );
  }
}

ApiClient apiWithClient(http.BaseClient client) {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: client,
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return api;
}

/// An [AuthRepository] over the given client, with the 401 hook
/// wired to its own refresh, as the app wires it.
AuthRepository authRepoWithClient(ApiClient api) {
  final repo = AuthRepository(
    apiClient: api,
    credentialStore: InMemoryCredentialStore(),
  );
  api.onUnauthorized = () => repo.tryRefresh();
  return repo;
}

/// Every list endpoint answers with an empty page; the unread
/// counts endpoint answers with zero. Object endpoints are added
/// per test where a page needs one.
Map<String, http.Response Function(Uri)> emptyHandlers() {
  final handlers = <String, http.Response Function(Uri)>{};
  for (final path in [
    '/api/v1/students',
    '/api/v1/timetable',
    '/api/v1/attendance/sessions',
    '/api/v1/attendance/corrections',
    '/api/v1/attendance/summary',
    '/api/v1/assessment/report-cards',
    '/api/v1/assessment/assessments',
    '/api/v1/timetable/substitutions',
    '/api/v1/admissions/applications',
    '/api/v1/academics/structures',
    '/api/v1/communication/conversations',
    '/api/v1/notifications/inbox',
    '/api/v1/finance/invoices',
    '/api/v1/finance/receipts',
    '/api/v1/finance/payments',
    '/api/v1/finance/fee-heads',
    '/api/v1/finance/fee-plans',
    '/api/v1/finance/fee-schedules',
    '/api/v1/hostel/applications',
    '/api/v1/hostel/allocations',
    '/api/v1/hostel/out-passes',
    '/api/v1/hostel/visitors',
    '/api/v1/hostel/mess/menus',
    '/api/v1/hostel/mess/meal-attendance',
    '/api/v1/hostel/roll-calls',
    '/api/v1/hostel/incidents',
    '/api/v1/hostel/buildings',
    '/api/v1/institution/academic-years',
    '/api/v1/library/catalogue',
    '/api/v1/library/loans',
    '/api/v1/library/overdue',
    '/api/v1/library/reservations',
    '/api/v1/library/fines',
    '/api/v1/library/copies',
    '/api/v1/transport/assignments',
    '/api/v1/transport/routes',
    '/api/v1/facilities',
    '/api/v1/facilities/bookings',
    '/api/v1/facilities/maintenance',
    '/api/v1/facilities/rooms',
  ]) {
    handlers[path] = (_) => jsonResponse(pageOf([]), 200);
  }
  handlers['/api/v1/communication/unread'] = (_) =>
      jsonResponse({'total_unread': 0, 'by_conversation': {}}, 200);
  return handlers;
}

Invoice _placeholderInvoice() => Invoice(
  id: 'INV-2026-0114',
  studentId: 'child-1',
  invoiceNumber: 'INV-2026-0114',
  status: 'issued',
  total: const Money(10000, 'INR'),
  paid: const Money(4000, 'INR'),
  outstanding: const Money(6000, 'INR'),
  currency: 'INR',
  dueDate: '2026-12-20',
  lines: const [],
  createdAt: DateTime.fromMillisecondsSinceEpoch(0),
);

Receipt _placeholderReceipt() => Receipt.fromJson(receiptJson(id: 'rcpt-1'));

/// Every data screen, built from the [ApiClient] the test supplies.
typedef PageBuilder = Widget Function(ApiClient api);

final Map<String, PageBuilder> dataPages = {
  'Fees': (api) => FeesPage(apiClient: api),
  'Timetable': (api) => TimetablePage(apiClient: api),
  'Attendance': (api) => AttendancePage(apiClient: api),
  'Results': (api) => ResultsPage(apiClient: api),
  'Result detail': (api) =>
      ResultDetailPage(apiClient: api, resultId: 'term-half'),
  'Student detail': (api) =>
      StudentDetailPage(apiClient: api, studentId: 'student-1'),
  'Child picker': (api) =>
      ChildPickerPage(apiClient: api, scope: NavigationScope()),
  'Family home': (api) => DashboardPage(
    apiClient: api,
    currentUserId: 'user-1',
    initialChildId: 'child-1',
  ),
  'Staff home': (api) => StaffDashboardPage(apiClient: api),
  'Hostel': (api) => HostelPage(apiClient: api),
  'Library': (api) => LibraryPage(apiClient: api),
  'Transport': (api) => TransportPage(apiClient: api),
  'Facilities': (api) => FacilitiesPage(apiClient: api),
  'Trip detail': (api) => TripDetailPage(apiClient: api, tripId: 'trip-1'),
  'Route detail': (api) => RouteDetailPage(apiClient: api, routeId: 'route-1'),
  'Rooms': (api) => RoomsPage(apiClient: api),
  'Out-pass': (api) => OutPassPage(apiClient: api),
  'Roll call': (api) => RollCallPage(apiClient: api),
  'Incidents': (api) => IncidentsPage(apiClient: api),
  'Conversations': (api) => ConversationsPage(
    apiClient: api,
    outbox: Outbox(),
    currentUserId: 'user-1',
    socket: FakeChatSocket(),
  ),
  'Message thread': (api) => MessageThreadPage(
    apiClient: api,
    outbox: Outbox(),
    currentUserId: 'user-1',
    conversationId: 'thread-1',
    socket: FakeChatSocket(),
  ),
  'Inbox': (api) => InboxPage(apiClient: api),
  'Invoice detail': (api) =>
      InvoiceDetailPage(apiClient: api, invoice: _placeholderInvoice()),
  'Pay': (api) => PayPage(apiClient: api, invoiceId: 'INV-2026-0114'),
  'Invoice receipts': (api) =>
      InvoiceReceiptPage(apiClient: api, invoiceId: 'INV-2026-0114'),
  'Receipt detail': (api) =>
      ReceiptDetailPage(apiClient: api, receipt: _placeholderReceipt()),
  'Analytics': (api) => AnalyticsDashboardPage(apiClient: api),
  'Approvals': (api) =>
      ApprovalsPage(apiClient: api, biometric: FakeBiometricUnlock()),
  'Attendance marking': (api) =>
      AttendanceMarkingPage(apiClient: api, biometric: FakeBiometricUnlock()),
  'Marks entry': (api) => MarksEntryPage(apiClient: api, classId: 'class-1'),
};

void main() {
  group('screen states: loading is a skeleton, never a spinner', () {
    for (final entry in dataPages.entries) {
      testWidgets('${entry.key} shows a skeleton while loading', (
        tester,
      ) async {
        final gated = GatedHttpClient();
        await tester.pumpWidget(wrap(entry.value(apiWithClient(gated))));
        await tester.pump();
        expect(
          find.byWidgetPredicate((w) => w is Skeleton || w is Shimmer),
          findsWidgets,
          reason: entry.key,
        );
        expect(
          find.byType(CircularProgressIndicator),
          findsNothing,
          reason: entry.key,
        );
        gated.release(
          jsonResponse(errorBody('platform.internal', 'Released.'), 500),
        );
        await tester.pumpAndSettle();
      });
    }
  });

  group('screen states: a 500 shows retry and a correlation ID', () {
    for (final entry in dataPages.entries) {
      testWidgets('${entry.key} shows its error state on a failed load', (
        tester,
      ) async {
        await tester.pumpWidget(
          wrap(entry.value(apiWithClient(FailHttpClient()))),
        );
        await tester.pumpAndSettle();
        expect(find.byType(ErrorState), findsWidgets, reason: entry.key);
        expect(
          find.textContaining('Reference:'),
          findsWidgets,
          reason: entry.key,
        );
        expect(find.text('Retry'), findsWidgets, reason: entry.key);
      });
    }
  });

  group('screen states: offline shows the banner and offline error', () {
    for (final entry in dataPages.entries) {
      testWidgets('${entry.key} shows the offline state', (tester) async {
        await tester.pumpWidget(wrap(entry.value(offlineApi())));
        await tester.pumpAndSettle();
        expect(find.byType(OfflineBanner), findsWidgets, reason: entry.key);
        expect(find.text('You are offline'), findsWidgets, reason: entry.key);
      });
    }
  });

  group('screen states: empty names what is missing', () {
    ApiClient emptyApi({
      Map<String, http.Response Function(Uri)> extraHandlers = const {},
    }) {
      final handlers = emptyHandlers()..addAll(extraHandlers);
      return apiWithClient(LenientFakeClient(handlers));
    }

    testWidgets('students-linked pages show No students linked', (
      tester,
    ) async {
      final api = emptyApi();
      for (final build in <Widget>[
        FeesPage(apiClient: api),
        AttendancePage(apiClient: api),
        ResultsPage(apiClient: api),
        HostelPage(apiClient: api),
        LibraryPage(apiClient: api),
        TransportPage(apiClient: api),
      ]) {
        await tester.pumpWidget(wrap(build));
        await tester.pumpAndSettle();
        expect(find.byType(EmptyState), findsWidgets);
        expect(find.text('No students linked'), findsWidgets);
      }
    });

    testWidgets('child picker shows No children linked', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(ChildPickerPage(apiClient: api, scope: NavigationScope())),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('No children linked'), findsOneWidget);
    });

    testWidgets('timetable without a linked child says how to start', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(TimetablePage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No timetable yet'), findsOneWidget);
    });

    testWidgets('result detail shows No published results yet', (tester) async {
      final api = emptyApi(
        extraHandlers: {
          '/api/v1/students': (_) => jsonResponse(
            pageOf([
              {...studentJson(), 'academic_year_id': 'year-1'},
            ]),
            200,
          ),
          '/api/v1/institution/academic-years/year-1/terms': (_) =>
              jsonResponse(
                pageOf([
                  {
                    'id': 'term-half',
                    'academic_year_id': 'year-1',
                    'name': 'Half-yearly',
                    'starts_on': '2026-01-01',
                    'ends_on': '2026-06-30',
                    'status': 'active',
                  },
                ]),
                200,
              ),
        },
      );
      await tester.pumpWidget(
        wrap(ResultDetailPage(apiClient: api, resultId: 'term-half')),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No published results yet'), findsOneWidget);
    });

    testWidgets('inbox shows No notifications', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(InboxPage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No notifications'), findsOneWidget);
    });

    testWidgets('conversations show No conversations yet', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(
          ConversationsPage(
            apiClient: api,
            outbox: Outbox(),
            currentUserId: 'user-1',
            socket: FakeChatSocket(),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No conversations yet'), findsOneWidget);
    });

    testWidgets('message thread shows No messages yet', (tester) async {
      final api = emptyApi(
        extraHandlers: {
          '/api/v1/communication/conversations/thread-1': (_) => jsonResponse(
            conversationJson(
              id: 'thread-1',
              type: 'teacher_parent',
              title: 'Class teacher',
            ),
            200,
          ),
          '/api/v1/communication/conversations/thread-1/messages': (_) =>
              jsonResponse(pageOf(<Map<String, dynamic>>[]), 200),
        },
      );
      await tester.pumpWidget(
        wrap(
          MessageThreadPage(
            apiClient: api,
            outbox: Outbox(),
            currentUserId: 'user-1',
            conversationId: 'thread-1',
            socket: FakeChatSocket(),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No messages yet'), findsOneWidget);
    });

    testWidgets('attendance marking shows No classes assigned', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(
          AttendanceMarkingPage(
            apiClient: api,
            biometric: FakeBiometricUnlock(),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No classes assigned'), findsOneWidget);
    });

    testWidgets('marks entry shows No tests waiting for marks', (
      tester,
    ) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(MarksEntryPage(apiClient: api, classId: 'class-1')),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No tests waiting for marks'), findsOneWidget);
    });

    testWidgets('incidents show No incidents reported', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(IncidentsPage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('No incidents reported'), findsOneWidget);
    });

    testWidgets('rooms show No rooms yet', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(RoomsPage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No rooms yet'), findsOneWidget);
    });

    testWidgets('out-passes show No out-passes', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(OutPassPage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No out-passes'), findsOneWidget);
    });

    testWidgets('roll call shows No roll-calls yet', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(RollCallPage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('No roll-calls yet'), findsOneWidget);
    });

    testWidgets('trip detail shows Trip not found', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(TripDetailPage(apiClient: api, tripId: 'trip-1')),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('Trip not found'), findsOneWidget);
    });

    testWidgets('invoice receipts show No receipt yet', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(InvoiceReceiptPage(apiClient: api, invoiceId: 'INV-2026-0114')),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('No receipt yet'), findsOneWidget);
    });

    testWidgets('invoice with no lines names the empty lines', (tester) async {
      final api = emptyApi(
        extraHandlers: {
          '/api/v1/finance/invoices/INV-2026-0114': (_) => jsonResponse({
            ...invoiceJson(),
            'lines': <Map<String, dynamic>>[],
          }, 200),
        },
      );
      await tester.pumpWidget(
        wrap(InvoiceDetailPage(apiClient: api, invoice: _placeholderInvoice())),
      );
      await tester.pumpAndSettle();
      expect(find.text('This invoice has no lines.'), findsOneWidget);
    });

    testWidgets('family home shows Nothing to show yet', (tester) async {
      final api = emptyApi();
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
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('Nothing to show yet'), findsOneWidget);
    });

    testWidgets('staff home with no periods shows the no-classes empty', (
      tester,
    ) async {
      // CHANGES-ui-polish.md Unit P: an empty timetable replaces the
      // old three section empties with one illustrated state.
      final stamp = DateTime.utc(2026, 12, 10).toIso8601String();
      final api = emptyApi(
        extraHandlers: {
          '/api/v1/identity/auth/me': (_) => jsonResponse({
            'user': {
              'id': 'u1',
              'email': 't@x.test',
              'display_name': 'Tara Teacher',
              'status': 'active',
              'created_at': stamp,
              'updated_at': stamp,
            },
            'memberships': [],
            'roles_in_active_tenant': [],
          }, 200),
        },
      );
      await tester.pumpWidget(wrap(StaffDashboardPage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.text('No classes today. Enjoy the break.'), findsOneWidget);
      expect(find.text('No sessions scheduled for today.'), findsNothing);
    });

    testWidgets('approvals show their four section empties', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(ApprovalsPage(apiClient: api, biometric: FakeBiometricUnlock())),
      );
      await tester.pumpAndSettle();
      expect(find.text('No corrections awaiting a decision.'), findsOneWidget);
      expect(
        find.text('No substitutions awaiting a decision.'),
        findsOneWidget,
      );
      expect(
        find.text('No moderated assessments awaiting approval.'),
        findsOneWidget,
      );
      expect(find.text('No applications awaiting a decision.'), findsOneWidget);
    });
  });

  group('screen states follow-up: notification preferences', () {
    testWidgets('shows a skeleton while loading', (tester) async {
      final gated = GatedHttpClient();
      await tester.pumpWidget(
        wrap(NotificationPreferencesPage(apiClient: apiWithClient(gated))),
      );
      await tester.pump();
      expect(find.byType(Skeleton), findsWidgets);
      expect(find.byType(CircularProgressIndicator), findsNothing);
      gated.release(
        jsonResponse(errorBody('platform.internal', 'Released.'), 500),
      );
      await tester.pumpAndSettle();
    });

    testWidgets('shows its error state on a failed load', (tester) async {
      await tester.pumpWidget(
        wrap(
          NotificationPreferencesPage(
            apiClient: apiWithClient(FailHttpClient()),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(ErrorState), findsOneWidget);
      expect(find.text('Could not load preferences'), findsOneWidget);
      expect(find.textContaining('Reference:'), findsOneWidget);
      expect(find.text('Retry'), findsOneWidget);
    });

    testWidgets('shows the offline state', (tester) async {
      await tester.pumpWidget(
        wrap(NotificationPreferencesPage(apiClient: offlineApi())),
      );
      await tester.pumpAndSettle();
      expect(find.byType(OfflineBanner), findsOneWidget);
      expect(find.text('You are offline'), findsOneWidget);
    });

    testWidgets('loaded with no devices names the empty devices list', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 4000);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final api = apiWithClient(
        LenientFakeClient({
          '/api/v1/notifications/preferences': (_) =>
              jsonResponse(preferencesJson(), 200),
          '/api/v1/notifications/devices': (_) => jsonResponse(pageOf([]), 200),
        }),
      );
      await tester.pumpWidget(
        wrap(NotificationPreferencesPage(apiClient: api)),
      );
      await tester.pumpAndSettle();
      expect(find.text('Push notifications'), findsOneWidget);
      expect(find.text('No devices registered yet.'), findsOneWidget);
      expect(find.byType(EmptyState), findsNothing);
    });

    testWidgets('loaded with a device lists it', (tester) async {
      tester.view.physicalSize = const Size(800, 4000);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final api = apiWithClient(
        LenientFakeClient({
          '/api/v1/notifications/preferences': (_) =>
              jsonResponse(preferencesJson(), 200),
          '/api/v1/notifications/devices': (_) =>
              jsonResponse(pageOf([deviceJson()]), 200),
        }),
      );
      await tester.pumpWidget(
        wrap(NotificationPreferencesPage(apiClient: api)),
      );
      await tester.pumpAndSettle();
      expect(find.text('android — Pixel 8'), findsOneWidget);
    });
  });

  group('screen states follow-up: sessions', () {
    testWidgets('shows a skeleton while loading', (tester) async {
      final gate = Completer<List<SessionInfo>>();
      await tester.pumpWidget(
        wrap(
          SessionsPage(
            repository: FakeAuthRepository(onSessions: () => gate.future),
            onSignedOut: () {},
          ),
        ),
      );
      await tester.pump();
      expect(find.byType(Skeleton), findsWidgets);
      expect(find.byType(CircularProgressIndicator), findsNothing);
      gate.complete(const []);
      await tester.pumpAndSettle();
    });

    testWidgets('shows its error state on a failed load', (tester) async {
      final repo = FakeAuthRepository(
        onSessions: () => Future.error(
          const ApiError(
            code: 'platform.internal',
            module: 'platform',
            message: 'Something broke.',
            correlationId: 'corr-sessions-1',
          ),
        ),
      );
      await tester.pumpWidget(
        wrap(SessionsPage(repository: repo, onSignedOut: () {})),
      );
      await tester.pumpAndSettle();
      expect(find.byType(ErrorState), findsOneWidget);
      expect(find.text('Could not load sessions'), findsOneWidget);
      expect(find.text('Reference: corr-sessions-1'), findsOneWidget);
      expect(find.text('Retry'), findsOneWidget);
    });

    testWidgets('shows the offline state', (tester) async {
      final repo = FakeAuthRepository(
        onSessions: () => Future.error(
          const TransportException(
            'Could not reach the server. Check your connection.',
          ),
        ),
      );
      await tester.pumpWidget(
        wrap(SessionsPage(repository: repo, onSignedOut: () {})),
      );
      await tester.pumpAndSettle();
      expect(find.byType(OfflineBanner), findsOneWidget);
      expect(find.text('You are offline'), findsOneWidget);
    });

    testWidgets('shows No sessions found when the list is empty', (
      tester,
    ) async {
      final repo = FakeAuthRepository(onSessions: () => Future.value(const []));
      await tester.pumpWidget(
        wrap(SessionsPage(repository: repo, onSignedOut: () {})),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('No sessions found'), findsOneWidget);
    });

    testWidgets('lists a session when one exists', (tester) async {
      final repo = FakeAuthRepository(
        onSessions: () => Future.value([SessionInfo.fromJson(sessionJson())]),
      );
      await tester.pumpWidget(
        wrap(SessionsPage(repository: repo, onSignedOut: () {})),
      );
      await tester.pumpAndSettle();
      expect(find.text('Pixel 8'), findsOneWidget);
      expect(find.text('This device'), findsOneWidget);
    });
  });

  group('screen states follow-up: role picker role fallback', () {
    Future<AuthController> authWithRole(String role) async {
      final store = InMemoryCredentialStore();
      final login = {
        ...loginJson(),
        'memberships': [
          membershipJson(roles: [role]),
        ],
      };
      final me = {
        ...meJson(),
        'memberships': [
          membershipJson(roles: [role]),
        ],
        'roles_in_active_tenant': [
          {
            'role': role,
            'scope_type': 'tenant',
            'scope_id': 't-1',
            'permissions': <String>[],
          },
        ],
      };
      final repo = repositoryFor([
        jsonResponse(login, 200),
        jsonResponse(me, 200),
      ], store);
      final auth = AuthController(repository: repo);
      await auth.login(identifier: 'riya@example.school', password: 'secret');
      return auth;
    }

    testWidgets('falls back to Family when no role matches a shell', (
      tester,
    ) async {
      final auth = await authWithRole('auditor');
      await tester.pumpWidget(
        wrap(RolePickerPage(auth: auth, scope: NavigationScope())),
      );
      await tester.pumpAndSettle();
      expect(find.text('Family'), findsOneWidget);
      expect(find.byType(EmptyState), findsNothing);
    });

    testWidgets('lists Family when the session holds a parent role', (
      tester,
    ) async {
      final auth = await authWithRole('parent');
      await tester.pumpWidget(
        wrap(RolePickerPage(auth: auth, scope: NavigationScope())),
      );
      await tester.pumpAndSettle();
      expect(find.text('Family'), findsOneWidget);
      expect(find.byType(EmptyState), findsNothing);
    });
  });

  group('screen states follow-up: tenant select empty', () {
    Future<AuthController> authNeedingTenant({
      List<Map<String, dynamic>> memberships = const [],
    }) async {
      final store = InMemoryCredentialStore();
      final login = {
        ...loginJson(activeTenantId: null),
        'memberships': memberships,
      };
      final repo = repositoryFor([jsonResponse(login, 200)], store);
      final auth = AuthController(repository: repo);
      await auth.login(identifier: 'riya@example.school', password: 'secret');
      return auth;
    }

    testWidgets('shows the shared empty state with no memberships', (
      tester,
    ) async {
      final auth = await authNeedingTenant();
      await tester.pumpWidget(wrap(TenantSelectPage(auth: auth)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsOneWidget);
      expect(find.text('No active institution'), findsOneWidget);
      expect(
        find.text(
          'Your account has no active institution membership yet. '
          'Ask your institution administrator to invite you.',
        ),
        findsOneWidget,
      );
    });

    testWidgets('lists the institution when a membership exists', (
      tester,
    ) async {
      final auth = await authNeedingTenant(memberships: [membershipJson()]);
      await tester.pumpWidget(wrap(TenantSelectPage(auth: auth)));
      await tester.pumpAndSettle();
      expect(find.text('Greenwood High'), findsOneWidget);
      expect(find.byType(EmptyState), findsNothing);
    });
  });

  group('screen states follow-up: login inline error', () {
    Future<void> submitLogin(
      WidgetTester tester, {
      String identifier = 'riya@example.school',
      String password = 'wrong',
    }) async {
      await tester.pumpAndSettle();
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Email or username'),
        identifier,
      );
      await tester.enterText(
        find.widgetWithText(TextFormField, 'Password'),
        password,
      );
      await tester.pump();
      await tester.tap(find.widgetWithText(FilledButton, 'Sign in'));
    }

    testWidgets('shows the inline banner on a failed login', (tester) async {
      final repo = repositoryFor([
        jsonResponse(
          errorBody(
            'identity.invalid_credentials',
            'Identifier or password is incorrect.',
          ),
          401,
        ),
      ], InMemoryCredentialStore());
      final auth = AuthController(repository: repo);
      await tester.pumpWidget(
        wrap(
          LoginPage(
            auth: auth,
            biometric: FakeBiometricUnlock(),
            onBiometricEnrolled: () {},
          ),
        ),
      );
      await submitLogin(tester);
      await tester.pumpAndSettle();
      expect(auth.status, AuthStatus.failure);
      expect(find.text('Identifier or password is incorrect.'), findsWidgets);
    });

    testWidgets('shows the submit spinner while logging in, then the banner', (
      tester,
    ) async {
      final gated = GatedHttpClient();
      final repo = authRepoWithClient(apiWithClient(gated));
      final auth = AuthController(repository: repo);
      await tester.pumpWidget(
        wrap(
          LoginPage(
            auth: auth,
            biometric: FakeBiometricUnlock(),
            onBiometricEnrolled: () {},
          ),
        ),
      );
      await submitLogin(tester);
      await tester.pump();
      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      gated.release(
        jsonResponse(
          errorBody(
            'identity.invalid_credentials',
            'Identifier or password is incorrect.',
          ),
          401,
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Identifier or password is incorrect.'), findsWidgets);
    });

    testWidgets('shows the banner when the login request is offline', (
      tester,
    ) async {
      final repo = authRepoWithClient(offlineApi());
      final auth = AuthController(repository: repo);
      await tester.pumpWidget(
        wrap(
          LoginPage(
            auth: auth,
            biometric: FakeBiometricUnlock(),
            onBiometricEnrolled: () {},
          ),
        ),
      );
      await submitLogin(tester);
      await tester.pumpAndSettle();
      expect(auth.status, AuthStatus.failure);
      expect(
        find.text('Could not reach the server. Check your connection.'),
        findsWidgets,
      );
    });
  });

  group('screen states follow-up: lock screen inline error', () {
    Future<void> submitUnlock(
      WidgetTester tester, {
      String password = 'wrong',
    }) async {
      await tester.enterText(
        find.widgetWithText(TextField, 'Password'),
        password,
      );
      await tester.tap(find.text('Unlock with password'));
    }

    testWidgets('shows the inline message on a failed password unlock', (
      tester,
    ) async {
      final repo = repositoryFor([
        jsonResponse(
          errorBody(
            'identity.invalid_credentials',
            'Identifier or password is incorrect.',
          ),
          401,
        ),
      ], InMemoryCredentialStore());
      final auth = AuthController(repository: repo);
      await tester.pumpWidget(
        wrap(
          LockScreen(
            auth: auth,
            biometric: FakeBiometricUnlock(),
            store: InMemoryCredentialStore(),
          ),
        ),
      );
      await submitUnlock(tester);
      await tester.pumpAndSettle();
      expect(auth.status, AuthStatus.failure);
      expect(find.text('Identifier or password is incorrect.'), findsOneWidget);
    });

    testWidgets('shows the submit spinner while unlocking, then the message', (
      tester,
    ) async {
      final gated = GatedHttpClient();
      final repo = authRepoWithClient(apiWithClient(gated));
      final auth = AuthController(repository: repo);
      await tester.pumpWidget(
        wrap(
          LockScreen(
            auth: auth,
            biometric: FakeBiometricUnlock(),
            store: InMemoryCredentialStore(),
          ),
        ),
      );
      await submitUnlock(tester);
      await tester.pump();
      expect(find.byType(CircularProgressIndicator), findsOneWidget);
      gated.release(
        jsonResponse(
          errorBody(
            'identity.invalid_credentials',
            'Identifier or password is incorrect.',
          ),
          401,
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Identifier or password is incorrect.'), findsOneWidget);
    });

    testWidgets('shows the message when the unlock request is offline', (
      tester,
    ) async {
      final repo = authRepoWithClient(offlineApi());
      final auth = AuthController(repository: repo);
      await tester.pumpWidget(
        wrap(
          LockScreen(
            auth: auth,
            biometric: FakeBiometricUnlock(),
            store: InMemoryCredentialStore(),
          ),
        ),
      );
      await submitUnlock(tester);
      await tester.pumpAndSettle();
      expect(
        find.text('Could not reach the server. Check your connection.'),
        findsOneWidget,
      );
    });

    testWidgets('shows the message when biometric unlock fails server-side', (
      tester,
    ) async {
      final store = InMemoryCredentialStore();
      await store.writeBiometricEnabled(true);
      final repo = repositoryFor([
        jsonResponse(errorBody('platform.internal', 'Something broke.'), 500),
        jsonResponse(errorBody('platform.internal', 'Something broke.'), 500),
        jsonResponse(errorBody('platform.internal', 'Something broke.'), 500),
      ], store);
      final auth = AuthController(repository: repo);
      await tester.pumpWidget(
        wrap(
          LockScreen(
            auth: auth,
            biometric: FakeBiometricUnlock(nextResult: true),
            store: store,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(auth.status, AuthStatus.failure);
      expect(find.text('Something broke.'), findsOneWidget);
    });
  });

  group(
    'screen states follow-up: per-section errors show the correlation ID',
    () {
      /// An API whose students load and every section loads empty,
      /// except [failedPath], which fails 500 carrying [correlationId]
      /// as its `x-correlation-id` header. The ApiClient echoes that
      /// header onto the ApiError, so the test asserts the exact ID
      /// the server sent — the same fake-error mechanism the
      /// page-level 500 group uses, with the server echo made
      /// deterministic instead of the client's generated UUID.
      ApiClient sectionApi({
        required String failedPath,
        required String correlationId,
      }) {
        final handlers = emptyHandlers();
        handlers['/api/v1/students'] = (_) =>
            jsonResponse(pageOf([studentJson()]), 200);
        handlers[failedPath] = (_) => jsonResponse(
          errorBody('platform.internal', 'Something broke.'),
          500,
          headers: {'x-correlation-id': correlationId},
        );
        return apiWithClient(LenientFakeClient(handlers));
      }

      /// Pumps [build] with only [failedPath] failing, opens [tab]
      /// when the section is not the default tab, and proves the
      /// section error shows the server's correlation ID with retry.
      /// [placeholder] is false for Facilities, whose section error
      /// delegates to the page-level ErrorState instead of a
      /// SectionPlaceholder.
      Future<void> checkSectionError(
        WidgetTester tester, {
        required Widget Function(ApiClient) build,
        required String failedPath,
        required String correlationId,
        required String title,
        String? tab,
        bool placeholder = true,
      }) async {
        final api = sectionApi(
          failedPath: failedPath,
          correlationId: correlationId,
        );
        await tester.pumpWidget(wrap(build(api)));
        await tester.pumpAndSettle();
        if (tab != null) {
          await tester.tap(find.text(tab));
          await tester.pumpAndSettle();
        }
        if (placeholder) {
          expect(find.byType(SectionPlaceholder), findsWidgets);
        } else {
          expect(find.byType(ErrorState), findsWidgets);
        }
        expect(find.text(title), findsOneWidget);
        expect(find.text('Reference: $correlationId'), findsOneWidget);
        expect(find.text('Retry'), findsWidgets);
      }

      // One case per section-error key. Where several guards share a
      // key, the failing endpoint is the last guard for that key: a
      // later guard's success clears the key, so failing an earlier
      // guard would not leave the error standing. Fees structure
      // (heads, plans, schedules) fails fee-schedules; library loans
      // (loans, overdue) fails overdue; hostel mess (menus,
      // meal-attendance) fails meal-attendance.
      final cases =
          <
            ({
              String name,
              Widget Function(ApiClient) build,
              String failedPath,
              String correlationId,
              String title,
              String? tab,
              bool placeholder,
            })
          >[
            (
              name: 'fees invoices',
              build: (api) => FeesPage(apiClient: api),
              failedPath: '/api/v1/finance/invoices',
              correlationId: 'corr-fees-invoices',
              title: 'Could not load invoices',
              tab: null,
              placeholder: true,
            ),
            (
              name: 'fees receipts',
              build: (api) => FeesPage(apiClient: api),
              failedPath: '/api/v1/finance/receipts',
              correlationId: 'corr-fees-receipts',
              title: 'Could not load receipts',
              tab: 'Receipts',
              placeholder: true,
            ),
            (
              name: 'fees structure',
              build: (api) => FeesPage(apiClient: api),
              failedPath: '/api/v1/finance/fee-schedules',
              correlationId: 'corr-fees-structure',
              title: 'Could not load fee structure',
              tab: 'Fee structure',
              placeholder: true,
            ),
            (
              name: 'fees payments',
              build: (api) => FeesPage(apiClient: api),
              failedPath: '/api/v1/finance/payments',
              correlationId: 'corr-fees-payments',
              title: 'Could not load payments',
              tab: 'Payments',
              placeholder: true,
            ),
            (
              name: 'hostel applications',
              build: (api) => HostelPage(apiClient: api),
              failedPath: '/api/v1/hostel/applications',
              correlationId: 'corr-hostel-applications',
              title: 'Could not load applications',
              tab: null,
              placeholder: true,
            ),
            (
              name: 'hostel room',
              build: (api) => HostelPage(apiClient: api),
              failedPath: '/api/v1/hostel/allocations',
              correlationId: 'corr-hostel-room',
              title: 'Could not load allocations',
              tab: 'My room',
              placeholder: true,
            ),
            (
              name: 'hostel out-passes',
              build: (api) => HostelPage(apiClient: api),
              failedPath: '/api/v1/hostel/out-passes',
              correlationId: 'corr-hostel-out-passes',
              title: 'Could not load out-passes',
              tab: 'Out-passes',
              placeholder: true,
            ),
            (
              name: 'hostel visitors',
              build: (api) => HostelPage(apiClient: api),
              failedPath: '/api/v1/hostel/visitors',
              correlationId: 'corr-hostel-visitors',
              title: 'Could not load visitors',
              tab: 'Visitors',
              placeholder: true,
            ),
            (
              name: 'hostel mess',
              build: (api) => HostelPage(apiClient: api),
              failedPath: '/api/v1/hostel/mess/meal-attendance',
              correlationId: 'corr-hostel-mess',
              title: 'Could not load mess menu',
              tab: 'Mess',
              placeholder: true,
            ),
            (
              name: 'library catalogue',
              build: (api) => LibraryPage(apiClient: api),
              failedPath: '/api/v1/library/catalogue',
              correlationId: 'corr-library-catalogue',
              title: 'Could not load catalogue',
              tab: null,
              placeholder: true,
            ),
            (
              name: 'library loans',
              build: (api) => LibraryPage(apiClient: api),
              failedPath: '/api/v1/library/overdue',
              correlationId: 'corr-library-loans',
              title: 'Could not load loans',
              tab: 'My loans',
              placeholder: true,
            ),
            (
              name: 'library reservations',
              build: (api) => LibraryPage(apiClient: api),
              failedPath: '/api/v1/library/reservations',
              correlationId: 'corr-library-reservations',
              title: 'Could not load reservations',
              tab: 'Reservations',
              placeholder: true,
            ),
            (
              name: 'library fines',
              build: (api) => LibraryPage(apiClient: api),
              failedPath: '/api/v1/library/fines',
              correlationId: 'corr-library-fines',
              title: 'Could not load fines',
              tab: 'Fines',
              placeholder: true,
            ),
            (
              name: 'facilities bookings',
              build: (api) => FacilitiesPage(apiClient: api),
              failedPath: '/api/v1/facilities/bookings',
              correlationId: 'corr-facilities-bookings',
              title: 'Could not load bookings',
              tab: null,
              placeholder: false,
            ),
          ];
      for (final c in cases) {
        testWidgets('${c.name} section error shows its correlation ID', (
          tester,
        ) async {
          await checkSectionError(
            tester,
            build: c.build,
            failedPath: c.failedPath,
            correlationId: c.correlationId,
            title: c.title,
            tab: c.tab,
            placeholder: c.placeholder,
          );
        });
      }
    },
  );
}
