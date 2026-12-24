import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/academics/fees_page.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';
import 'package:school_platform/features/finance/pay_page.dart';
import 'package:school_platform/features/home/upload_document_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient;
import 'finance_pages_widget_test.dart' show studentJson;
import 'finance_repository_test.dart'
    show apiWithFake, feePlanJson, invoiceJson, pageOf;
import 'test_client.dart';

Invoice _invoice({
  String id = 'inv-1',
  String number = 'INV-001',
  String status = 'issued',
  int total = 1000000,
  int paid = 400000,
  int outstanding = 600000,
  String dueDate = '2026-12-20',
}) {
  return Invoice(
    id: id,
    studentId: 'student-1',
    invoiceNumber: number,
    status: status,
    total: Money(total, 'INR'),
    paid: Money(paid, 'INR'),
    outstanding: Money(outstanding, 'INR'),
    currency: 'INR',
    dueDate: dueDate,
    lines: const [],
    createdAt: DateTime.utc(2026, 12, 1),
  );
}

Widget _wrap(Widget child) {
  return MaterialApp(
    theme: schoolThemeDataFor(SchoolThemeMode.lavender),
    home: Scaffold(body: child),
  );
}

/// The invoice preview sheet and the pay screen it opens, as a
/// minimal router: the detail route carries the sheet, the pay
/// route carries the prefilled amount and method from the sheet.
GoRouter _payFlowRouter(ApiClient api) {
  return GoRouter(
    initialLocation: '/fees/invoices/inv-1',
    routes: [
      GoRoute(
        path: '/fees/invoices/:invoiceId',
        builder: (context, state) => InvoiceDetailPage(
          apiClient: api,
          invoice: _invoice(),
          receiptEmail: 'riya@example.school',
        ),
        routes: [
          GoRoute(
            path: 'pay',
            builder: (context, state) {
              final method = state.uri.queryParameters['method'];
              final amountMinor = int.tryParse(
                state.uri.queryParameters['amount_minor'] ?? '',
              );
              return PayPage(
                apiClient: api,
                invoiceId: state.pathParameters['invoiceId']!,
                initialMethod: method,
                initialAmount: amountMinor == null
                    ? null
                    : Money(amountMinor, 'INR'),
              );
            },
          ),
        ],
      ),
    ],
  );
}

Map<String, dynamic> _invoiceWithPlanJson() {
  final json = invoiceJson();
  json['fee_plan_id'] = 'plan-1';
  return json;
}

void main() {
  group('OutstandingBalance.fromInvoices (§3.3 fix 4)', () {
    test('sums the outstanding on open invoices, overdue by due date', () {
      final balance = OutstandingBalance.fromInvoices(
        studentId: 'student-1',
        invoices: [
          _invoice(),
          _invoice(
            id: 'inv-2',
            number: 'INV-002',
            status: 'overdue',
            total: 500000,
            paid: 300000,
            outstanding: 200000,
            dueDate: '2026-06-15',
          ),
        ],
        now: DateTime.utc(2026, 12, 9),
      );
      expect(balance.totalOutstanding.minorUnits, 800000);
      expect(balance.overdue.minorUnits, 200000);
      expect(balance.invoiceCount, 2);
      expect(balance.oldestDueDate, '2026-06-15');
      expect(balance.currency, 'INR');
    });

    test('void, paid, and fully paid invoices do not count', () {
      final balance = OutstandingBalance.fromInvoices(
        studentId: 'student-1',
        invoices: [
          _invoice(),
          _invoice(
            id: 'inv-paid',
            number: 'INV-003',
            status: 'paid',
            total: 500000,
            paid: 500000,
            outstanding: 0,
          ),
          _invoice(
            id: 'inv-void',
            number: 'INV-004',
            status: 'void',
            total: 900000,
            paid: 0,
            outstanding: 900000,
          ),
        ],
        now: DateTime.utc(2026, 12, 9),
      );
      expect(balance.totalOutstanding.minorUnits, 600000);
      expect(balance.overdue.minorUnits, 0);
      expect(balance.invoiceCount, 1);
      expect(balance.oldestDueDate, '2026-12-20');
    });

    test('a future due date is due, not overdue, until it passes', () {
      final due = OutstandingBalance.fromInvoices(
        studentId: 'student-1',
        invoices: [_invoice()],
        now: DateTime.utc(2026, 12, 9),
      );
      expect(due.overdue.minorUnits, 0);
      final late = OutstandingBalance.fromInvoices(
        studentId: 'student-1',
        invoices: [_invoice()],
        now: DateTime.utc(2026, 12, 21),
      );
      expect(late.overdue.minorUnits, 600000);
    });

    test('no open invoices is a zero balance, not an error', () {
      final balance = OutstandingBalance.fromInvoices(
        studentId: 'student-1',
        invoices: [_invoice(status: 'paid', paid: 1000000, outstanding: 0)],
        now: DateTime.utc(2026, 12, 9),
      );
      expect(balance.totalOutstanding.minorUnits, 0);
      expect(balance.overdue.minorUnits, 0);
      expect(balance.invoiceCount, 0);
      expect(balance.oldestDueDate, isNull);
    });
  });

  group('FeesPage balance (§3.3 fix 4)', () {
    testWidgets('the balance comes from the invoices, never the ledger', (
      tester,
    ) async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([studentJson()]), 200),
        jsonResponse(
          pageOf([
            invoiceJson(),
            {
              ...invoiceJson(
                id: 'inv-2',
                status: 'overdue',
                total: 5000,
                paid: 3000,
                outstanding: 2000,
              ),
              'invoice_number': 'INV-002',
              'due_date': '2026-06-15',
            },
          ]),
          200,
        ),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
        jsonResponse(pageOf([]), 200),
      ]);
      await tester.pumpWidget(_wrap(FeesPage(apiClient: apiWithFake(fake))));
      await tester.pumpAndSettle();
      expect(
        fake.requests.any(
          (r) => r.url.path.startsWith('/api/v1/finance/balances'),
        ),
        isFalse,
        reason: 'no ledger balance call is made',
      );
      expect(find.text('Fees due'), findsOneWidget);
      expect(find.text('₹8,000'), findsOneWidget);
      expect(find.text('Overdue'), findsWidgets);
      expect(
        find.text('2 open invoices · oldest due 15 Jun 2026'),
        findsOneWidget,
      );
      expect(find.text('Balance is not available'), findsNothing);
      expect(find.text('Invoice INV-001'), findsOneWidget);
      expect(find.text('Invoice INV-002'), findsOneWidget);
    });
  });

  group('Pay flow: feed card to preview sheet to Pay (§3.2)', () {
    testWidgets('the sheet rows lead to a prefilled pay screen', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final handlers = <String, http.Response Function(Uri)>{
        '/api/v1/finance/invoices/inv-1': (_) =>
            jsonResponse(invoiceJson(), 200),
        '/api/v1/students': (_) => jsonResponse(pageOf([studentJson()]), 200),
        '/api/v1/finance/fee-plans': (_) => jsonResponse(pageOf([]), 200),
      };
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient(handlers),
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final router = _payFlowRouter(api);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      expect(find.text('Invoice INV-001'), findsWidgets);
      expect(find.text('Student'), findsOneWidget);
      expect(find.text('Riya Singh'), findsOneWidget);
      expect(find.text('Instalment'), findsOneWidget);
      expect(find.text('Pay with'), findsOneWidget);
      expect(find.text('UPI'), findsOneWidget);
      expect(find.text('Pay ₹6,000'), findsOneWidget);

      await tester.tap(find.text('Pay with'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Cash'));
      await tester.pumpAndSettle();
      expect(find.text('Cash'), findsOneWidget);

      await tester.tap(find.text('Pay ₹6,000'));
      await tester.pumpAndSettle();
      expect(find.byType(PayPage), findsOneWidget);
      final amountField = tester.widget<TextField>(
        find.byType(TextField).first,
      );
      expect(amountField.controller?.text, '6000.00');
      expect(find.text('cash'), findsOneWidget);
    });

    testWidgets('the instalment stepper splits the prefilled amount', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(800, 1400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final handlers = <String, http.Response Function(Uri)>{
        '/api/v1/finance/invoices/inv-1': (_) =>
            jsonResponse(_invoiceWithPlanJson(), 200),
        '/api/v1/students': (_) => jsonResponse(pageOf([studentJson()]), 200),
        '/api/v1/finance/fee-plans': (_) =>
            jsonResponse(pageOf([feePlanJson()]), 200),
      };
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient(handlers),
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      final router = _payFlowRouter(api);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      expect(find.text('Pay ₹6,000'), findsOneWidget);
      expect(find.bySemanticsLabel('Drag handle'), findsOneWidget);
      expect(find.text('₹6,000'), findsOneWidget);
      await tester.tap(find.byIcon(CupertinoIcons.add));
      await tester.pump();
      expect(find.text('Pay ₹3,000'), findsOneWidget);
      expect(find.text('₹3,000'), findsOneWidget);
      await tester.tap(find.byIcon(CupertinoIcons.add));
      await tester.pump();
      expect(find.text('Pay ₹4,500'), findsOneWidget);
      await tester.tap(find.byIcon(CupertinoIcons.minus));
      await tester.pump();
      expect(find.text('Pay ₹3,000'), findsOneWidget);
    });
  });

  group('Upload document (§3.2)', () {
    testWidgets('capture review: add, rotate, crop, delete', (tester) async {
      await tester.pumpWidget(_wrap(const UploadDocumentPage()));
      await tester.pumpAndSettle();
      expect(find.text('No pages yet'), findsOneWidget);
      expect(find.text('Crop'), findsOneWidget);
      expect(find.text('Retake'), findsOneWidget);
      expect(find.text('Rename'), findsOneWidget);
      expect(find.text('Upload'), findsOneWidget);
      expect(find.textContaining('no document endpoint'), findsOneWidget);

      await tester.tap(find.text('+ Add page'));
      await tester.pumpAndSettle();
      expect(find.text('Page 1'), findsOneWidget);
      expect(find.text('No pages yet'), findsNothing);

      await tester.tap(find.text('Rotate'));
      await tester.pump();
      expect(
        tester.widget<RotatedBox>(find.byType(RotatedBox)).quarterTurns,
        1,
      );

      await tester.tap(find.text('Crop'));
      await tester.pump();
      expect(find.byKey(const ValueKey('crop-frame')), findsOneWidget);
      await tester.tap(find.text('Crop'));
      await tester.pump();
      expect(find.byKey(const ValueKey('crop-frame')), findsNothing);

      await tester.tap(find.text('+ Add page'));
      await tester.pumpAndSettle();
      expect(find.text('Page 2 of 2'), findsOneWidget);

      await tester.tap(find.byTooltip('More actions'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Delete this page'));
      await tester.pumpAndSettle();
      expect(find.text('Page 2 of 2'), findsNothing);
      expect(find.text('Page 1'), findsOneWidget);

      await tester.tap(find.byTooltip('More actions'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Start over'));
      await tester.pumpAndSettle();
      expect(find.text('No pages yet'), findsOneWidget);
    });
  });
}
