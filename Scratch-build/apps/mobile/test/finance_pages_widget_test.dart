import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/features/academics/fees_page.dart';
import 'package:school_platform/features/finance/analytics_dashboard_page.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';

import 'finance_repository_test.dart'
    show
        apiWithFake,
        balanceJson,
        enrollmentJson,
        feeHeadJson,
        feePlanJson,
        feeScheduleJson,
        financeDashboardJson,
        invoiceJson,
        pageOf,
        paymentJson,
        receiptJson;
import 'package:http/http.dart' as http;

import 'test_client.dart';

Invoice _invoiceFromJson() => Invoice.fromJson(invoiceJson());

Map<String, dynamic> studentJson() {
  return {
    'id': 'student-1',
    'first_name': 'Riya',
    'last_name': 'Singh',
    'enrollment_status': 'active',
  };
}

/// The seven section responses FeesPage loads, in the order its
/// guards issue them: balance, invoices, receipts, payments,
/// heads, plans, schedules.
List<http.Response> feesSectionResponses() {
  return [
    jsonResponse(balanceJson(), 200),
    jsonResponse(pageOf([invoiceJson()]), 200),
    jsonResponse(pageOf([receiptJson()]), 200),
    jsonResponse(pageOf([paymentJson()]), 200),
    jsonResponse(pageOf([feeHeadJson()]), 200),
    jsonResponse(pageOf([feePlanJson()]), 200),
    jsonResponse(pageOf([feeScheduleJson()]), 200),
  ];
}

Widget wrap(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

void main() {
  group('FeesPage widget', () {
    testWidgets('shows invoices, balance, receipts, structure, payments',
        (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentJson()]), 200),
        ...feesSectionResponses(),
      ]);
      await tester.pumpWidget(
        wrap(FeesPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.text('Invoice INV-001'), findsOneWidget);
      expect(find.textContaining('INR 10,000.00'), findsWidgets);
      expect(find.textContaining('INR 6,000.00'), findsWidgets);
      expect(find.textContaining('Outstanding'), findsWidgets);

      await tester.tap(find.text('Receipts'));
      await tester.pumpAndSettle();
      expect(find.text('Receipt R-0001'), findsOneWidget);
      expect(find.textContaining('INR 4,000.00'), findsWidgets);

      await tester.tap(find.text('Fee structure'));
      await tester.pumpAndSettle();
      expect(find.text('Tuition'), findsOneWidget);
      expect(find.text('Grade 8 Tuition 2026-27'), findsOneWidget);
      expect(find.text('Term 1'), findsOneWidget);

      await tester.tap(find.text('Payments'));
      await tester.pumpAndSettle();
      expect(find.text('INR 4,000.00'), findsOneWidget);
      expect(find.text('recorded'), findsOneWidget);
    });

    testWidgets('a 403 on invoices renders the permission reason',
        (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentJson()]), 200),
        jsonResponse(balanceJson(), 200),
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission finance.invoice.read is required.',
          ),
          403,
        ),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
      ]);
      await tester.pumpWidget(
        wrap(FeesPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.text('Not allowed: invoices'), findsOneWidget);
      expect(
        find.textContaining('finance.invoice.read'),
        findsOneWidget,
      );
    });

    testWidgets('empty lists render an empty state, never blank',
        (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentJson()]), 200),
        jsonResponse(balanceJson(), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
      ]);
      await tester.pumpWidget(
        wrap(FeesPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.text('No invoices'), findsOneWidget);
    });
  });

  group('InvoiceDetailPage widget', () {
    testWidgets('shows lines, paid versus outstanding, and records a payment',
        (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(invoiceJson(), 200),
        jsonResponse(paymentJson(), 201),
        jsonResponse(invoiceJson(status: 'partially_paid', paid: 8000, outstanding: 2000), 200),
      ]);
      await tester.pumpWidget(
        wrap(
          InvoiceDetailPage(
            apiClient: apiWithFake(fake),
            invoice: _invoiceFromJson(),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Tuition Term 1'), findsOneWidget);
      // Total and the single line share the amount, so both show it.
      expect(find.text('INR 10,000.00'), findsWidgets);
      expect(find.text('INR 4,000.00'), findsOneWidget);
      expect(find.text('INR 6,000.00'), findsOneWidget);

      await tester.tap(find.text('Record a payment'));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField).first, '4000');
      await tester.tap(find.text('Record payment').last);
      await tester.pumpAndSettle();
      expect(
        find.textContaining('Payment recorded: INR 4,000.00'),
        findsOneWidget,
      );
      final post = fake.requests
          .where((r) => r.url.path == '/api/v1/finance/payments')
          .single;
      expect(post.headers['Idempotency-Key'], isNotNull);
      expect(post.headers['Idempotency-Key'], isNotEmpty);
      expect(find.text('INR 2,000.00'), findsOneWidget);
    });
  });

  group('AnalyticsDashboardPage widget', () {
    testWidgets('renders all five summaries', (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(enrollmentJson(), 200),
        jsonResponse({
          'present': 380,
          'absent': 25,
          'late': 15,
          'attendance_rate': 0.9,
          'sessions': 120,
          'as_of': '2026-12-06T10:00:00Z',
          'tenant_id': 'tenant-1',
        }, 200),
        jsonResponse({
          'assessments': 12,
          'published_results': 10,
          'pass_rate': 0.82,
          'average_score': 71.5,
          'absent_marks': 3,
          'as_of': '2026-12-06T10:00:00Z',
          'tenant_id': 'tenant-1',
        }, 200),
        jsonResponse(financeDashboardJson(), 200),
        jsonResponse({
          'total_beds': 200,
          'occupied_beds': 150,
          'occupancy_rate': 0.75,
          'open_tickets': 5,
          'pending_applications': 8,
          'active_outpasses': 12,
          'as_of': '2026-12-06T10:00:00Z',
          'tenant_id': 'tenant-1',
        }, 200),
      ]);
      await tester.pumpWidget(
        wrap(AnalyticsDashboardPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.text('Enrollment'), findsOneWidget);
      expect(find.text('420'), findsOneWidget);
      expect(find.text('Attendance'), findsOneWidget);
      expect(find.text('90.0%'), findsOneWidget);
      expect(find.text('Academic'), findsOneWidget);
      expect(find.text('82.0%'), findsOneWidget);
      await tester.scrollUntilVisible(find.text('Finance'), 200);
      await tester.pumpAndSettle();
      expect(find.text('Finance'), findsOneWidget);
      expect(find.text('INR 100,000.00'), findsOneWidget);
      expect(find.text('INR 75,000.00'), findsOneWidget);
      await tester.scrollUntilVisible(find.text('Hostel'), 200);
      await tester.pumpAndSettle();
      expect(find.text('Hostel'), findsOneWidget);
      expect(find.text('150 of 200'), findsOneWidget);
    });

    testWidgets('a 403 on one card renders its reason, not a blank page',
        (tester) async {
      final fake = FakeHttpClient([
        jsonResponse(enrollmentJson(), 200),
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission analytics.dashboard.read is required.',
          ),
          403,
        ),
        jsonResponse({
          'assessments': 12,
          'published_results': 10,
          'pass_rate': 0.82,
          'as_of': '2026-12-06T10:00:00Z',
          'tenant_id': 'tenant-1',
        }, 200),
        jsonResponse(financeDashboardJson(), 200),
        jsonResponse({
          'total_beds': 200,
          'occupied_beds': 150,
          'occupancy_rate': 0.75,
          'as_of': '2026-12-06T10:00:00Z',
          'tenant_id': 'tenant-1',
        }, 200),
      ]);
      await tester.pumpWidget(
        wrap(AnalyticsDashboardPage(apiClient: apiWithFake(fake))),
      );
      await tester.pumpAndSettle();
      expect(find.text('Enrollment'), findsOneWidget);
      expect(
        find.textContaining('analytics.dashboard.read'),
        findsOneWidget,
      );
      await tester.scrollUntilVisible(find.text('Finance'), 200);
      await tester.pumpAndSettle();
      expect(find.text('Finance'), findsOneWidget);
    });
  });
}
