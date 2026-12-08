import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/components/states.dart';
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/realtime/chat_socket.dart';
import 'package:school_platform/core/storage/outbox.dart';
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
import 'package:school_platform/features/chat/conversations_page.dart';
import 'package:school_platform/features/chat/message_thread_page.dart';
import 'package:school_platform/features/finance/analytics_dashboard_page.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';
import 'package:school_platform/features/finance/invoice_receipt_page.dart';
import 'package:school_platform/features/finance/pay_page.dart';
import 'package:school_platform/features/finance/receipt_detail_page.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/features/notifications/inbox_page.dart';
import 'package:school_platform/features/staff/approvals_page.dart';
import 'package:school_platform/features/staff/attendance_marking_page.dart';
import 'package:school_platform/features/staff/marks_entry_page.dart';
import 'package:school_platform/features/staff/staff_dashboard_page.dart';

import 'academic_repository_test.dart' show studentJson;
import 'app_router_test.dart' show LenientFakeClient;
import 'campus_pages_widget_test.dart' show wrap;
import 'campus_repository_test.dart' show pageOf;
import 'chat_controller_test.dart' show offlineApi;
import 'chat_repository_test.dart' show conversationJson;
import 'finance_repository_test.dart'
    show invoiceJson, receiptJson;
import 'test_client.dart';

/// Per-screen proof for gate item 10 (exhaustive part): every data
/// screen renders loading as a skeleton, error with a retry and a
/// correlation ID, and offline with the banner, through the shared
/// [ScreenStates] components; empty states are proven per screen in
/// the second group below. Headless widget tests only: no
/// real-device or live-network claim is made here.
///
/// Screens with no async load (splash, login, lock, role picker,
/// tenant select, profile, campus hub) have no such state to prove
/// and are recorded in the inventory in the handoff, not here.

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
    final body = jsonEncode(
      errorBody('platform.internal', 'Something broke.'),
    );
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
  handlers['/api/v1/communication/unread'] = (_) => jsonResponse(
    {'total_unread': 0, 'by_conversation': {}},
    200,
  );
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

Receipt _placeholderReceipt() =>
    Receipt.fromJson(receiptJson(id: 'rcpt-1'));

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
  'Route detail': (api) =>
      RouteDetailPage(apiClient: api, routeId: 'route-1'),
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
  'Attendance marking': (api) => AttendanceMarkingPage(
    apiClient: api,
    biometric: FakeBiometricUnlock(),
  ),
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
        expect(find.byType(Skeleton), findsWidgets, reason: entry.key);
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

    testWidgets('timetable shows No timetable slots', (tester) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(TimetablePage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No timetable slots'), findsOneWidget);
    });

    testWidgets('result detail shows No published results yet', (
      tester,
    ) async {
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

    testWidgets('attendance marking shows No classes assigned', (
      tester,
    ) async {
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

    testWidgets('marks entry shows No assessments for this class', (
      tester,
    ) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(MarksEntryPage(apiClient: api, classId: 'class-1')),
      );
      await tester.pumpAndSettle();
      expect(find.byType(EmptyState), findsWidgets);
      expect(find.text('No assessments for this class'), findsOneWidget);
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

    testWidgets('invoice with no lines names the empty lines', (
      tester,
    ) async {
      final api = emptyApi(
        extraHandlers: {
          '/api/v1/finance/invoices/INV-2026-0114': (_) => jsonResponse(
            {...invoiceJson(), 'lines': <Map<String, dynamic>>[]},
            200,
          ),
        },
      );
      await tester.pumpWidget(
        wrap(
          InvoiceDetailPage(apiClient: api, invoice: _placeholderInvoice()),
        ),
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

    testWidgets('staff home shows its three section empties', (
      tester,
    ) async {
      final api = emptyApi();
      await tester.pumpWidget(wrap(StaffDashboardPage(apiClient: api)));
      await tester.pumpAndSettle();
      expect(find.text('No sessions scheduled for today.'), findsOneWidget);
      expect(
        find.text('No corrections awaiting a decision.'),
        findsOneWidget,
      );
      expect(find.text('No notices yet.'), findsOneWidget);
    });

    testWidgets('approvals show their four section empties', (
      tester,
    ) async {
      final api = emptyApi();
      await tester.pumpWidget(
        wrap(
          ApprovalsPage(apiClient: api, biometric: FakeBiometricUnlock()),
        ),
      );
      await tester.pumpAndSettle();
      expect(
        find.text('No corrections awaiting a decision.'),
        findsOneWidget,
      );
      expect(
        find.text('No substitutions awaiting a decision.'),
        findsOneWidget,
      );
      expect(
        find.text('No moderated assessments awaiting approval.'),
        findsOneWidget,
      );
      expect(
        find.text('No applications awaiting a decision.'),
        findsOneWidget,
      );
    });
  });
}
