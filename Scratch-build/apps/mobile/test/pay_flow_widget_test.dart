import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/academics/fees_page.dart';
import 'package:school_platform/features/finance/fee_notice.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';
import 'package:school_platform/features/home/upload_document_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient;
import 'finance_pages_widget_test.dart' show studentJson;
import 'finance_repository_test.dart' show apiWithFake, invoiceJson, pageOf;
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
            {...invoiceJson(), 'due_date': '2099-01-10'},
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
      expect(find.text('Fees not paid'), findsOneWidget);
      expect(find.text('₹2,000'), findsOneWidget);
      expect(find.text('₹8,000 owed in all · 2 open invoices'), findsOneWidget);
      expect(find.text('Balance is not available'), findsNothing);
      expect(find.text('Invoice INV-001'), findsOneWidget);
      expect(find.text('Invoice INV-002'), findsOneWidget);
    });
  });

  group('feeDemand', () {
    ({bool late, String title, String amount, String when, String body})?
    demand(List<Invoice> invoices) {
      final now = DateTime.utc(2026, 12, 24, 12);
      return feeDemand(
        OutstandingBalance.fromInvoices(
          studentId: 's',
          invoices: invoices,
          now: now,
        ),
        now: now,
      );
    }

    Invoice owes(int rupees, String due, {String status = 'issued'}) =>
        Invoice.fromJson({
          ...invoiceJson(status: status, outstanding: rupees),
          'due_date': due,
        });

    test('demands only the late money, and says how late', () {
      final d = demand([owes(3200, '2026-11-10'), owes(12500, '2027-01-24')])!;
      expect(d.late, isTrue);
      expect(d.title, 'Fees not paid');
      expect(d.amount, '₹3,200');
      expect(
        d.body,
        '44 days late, due 10 Nov 2026. '
        'Pay today at the school fees department.',
      );
    });

    test('one day late is singular; the due day itself is not late', () {
      expect(demand([owes(1, '2026-12-23')])!.body, contains('1 day late'));
      expect(demand([owes(1, '2026-12-24')])!.late, isFalse);
    });

    test('money not due yet gets its date, and paid asks nothing', () {
      final d = demand([owes(12500, '2027-01-24')])!;
      expect(d.title, 'Fees due');
      expect(d.body, 'Pay at the school fees department by 24 Jan 2027.');
      expect(demand([owes(0, '2026-11-10', status: 'paid')]), isNull);
      expect(demand(const []), isNull);
    });
  });

  group('Invoice sheet', () {
    Future<void> open(WidgetTester tester, Map<String, dynamic> invoice) async {
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient({
          '/api/v1/finance/invoices/inv-1': (_) => jsonResponse(invoice, 200),
          '/api/v1/students': (_) => jsonResponse(pageOf([studentJson()]), 200),
        }),
        maxAttempts: 1,
      );
      await tester.pumpWidget(
        MaterialApp(
          home: InvoiceDetailPage(apiClient: api, invoice: _invoice()),
        ),
      );
      await tester.pumpAndSettle();
    }

    testWidgets('says to pay at the fees department, with no pay button', (
      tester,
    ) async {
      await open(tester, invoiceJson());
      expect(find.text('Riya Singh'), findsOneWidget);
      expect(find.bySemanticsLabel('Drag handle'), findsOneWidget);
      expect(find.textContaining('school fees department.'), findsOneWidget);
      expect(find.text('Pay with'), findsNothing);
      expect(find.byType(FilledButton), findsNothing);
    });

    testWidgets('a paid invoice asks for nothing', (tester) async {
      await open(tester, {...invoiceJson(), 'status': 'paid'});
      expect(find.textContaining('fees department'), findsNothing);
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
      expect(find.textContaining('Upload is not ready yet'), findsOneWidget);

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
