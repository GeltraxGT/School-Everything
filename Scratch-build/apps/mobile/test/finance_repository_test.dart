import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/errors/api_error.dart';
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/finance/finance_repository.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';

import 'test_client.dart';

ApiClient apiWithFake(FakeHttpClient fake) {
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: fake,
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return api;
}

Map<String, dynamic> pageOf(List<Map<String, dynamic>> items) {
  return {
    'data': items,
    'pagination': {
      'page': 1,
      'page_size': 50,
      'total_items': items.length,
      'total_pages': 1,
    },
  };
}

const _now = '2026-12-06T10:00:00Z';

Map<String, dynamic> feeHeadJson({String id = 'head-1'}) {
  return {
    'id': id,
    'code': 'tuition',
    'name': 'Tuition',
    'category': 'tuition',
    'is_active': true,
    'tenant_id': 'tenant-1',
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> feePlanJson({String id = 'plan-1'}) {
  return {
    'id': id,
    'fee_head_id': 'head-1',
    'academic_year_id': 'year-1',
    'name': 'Grade 8 Tuition 2026-27',
    'amount': 85000,
    'currency': 'INR',
    'instalment_count': 4,
    'is_active': true,
    'tenant_id': 'tenant-1',
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> feeScheduleJson({String id = 'sched-1'}) {
  return {
    'id': id,
    'fee_plan_id': 'plan-1',
    'name': 'Term 1',
    'amount': 21250,
    'currency': 'INR',
    'due_date': '2026-07-01',
    'sequence': 1,
    'is_active': true,
    'tenant_id': 'tenant-1',
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> invoiceJson({
  String id = 'inv-1',
  String status = 'issued',
  num total = 10000,
  num paid = 4000,
  num outstanding = 6000,
}) {
  return {
    'id': id,
    'student_id': 'student-1',
    'academic_year_id': 'year-1',
    'invoice_number': 'INV-001',
    'status': status,
    'total_amount': total,
    'paid_amount': paid,
    'outstanding_amount': outstanding,
    'currency': 'INR',
    'due_date': '2026-12-20',
    'lines': [
      {
        'description': 'Tuition Term 1',
        'source_type': 'fee_plan',
        'amount': 10000,
        'currency': 'INR',
      },
    ],
    'tenant_id': 'tenant-1',
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> paymentJson({String id = 'pay-1'}) {
  return {
    'id': id,
    'invoice_id': 'inv-1',
    'student_id': 'student-1',
    'amount': 4000,
    'currency': 'INR',
    'method': 'upi',
    'status': 'recorded',
    'paid_at': _now,
    'receipt_id': 'rcpt-1',
    'tenant_id': 'tenant-1',
    'created_at': _now,
    'updated_at': _now,
  };
}

Map<String, dynamic> receiptJson({String id = 'rcpt-1'}) {
  return {
    'id': id,
    'receipt_number': 'R-0001',
    'payment_id': 'pay-1',
    'invoice_id': 'inv-1',
    'student_id': 'student-1',
    'amount': 4000,
    'currency': 'INR',
    'issued_at': _now,
    'tenant_id': 'tenant-1',
    'created_at': _now,
  };
}

Map<String, dynamic> balanceJson() {
  return {
    'student_id': 'student-1',
    'currency': 'INR',
    'total_outstanding': 6000,
    'overdue_amount': 0,
    'invoice_count': 1,
    'updated_at': _now,
  };
}

Map<String, dynamic> enrollmentJson() {
  return {
    'total_students': 420,
    'new_enrolments': 35,
    'withdrawals': 4,
    'transfers_in': 6,
    'transfers_out': 2,
    'as_of': _now,
    'tenant_id': 'tenant-1',
  };
}

Map<String, dynamic> financeDashboardJson() {
  return {
    'total_invoiced': 100000,
    'total_collected': 75000,
    'total_outstanding': 25000,
    'total_overdue': 5000,
    'collection_rate': 0.75,
    'currency': 'INR',
    'as_of': _now,
    'tenant_id': 'tenant-1',
  };
}

void main() {
  group('Money', () {
    test('contract major units become integer minor units', () {
      expect(
        Money.fromMajor(8500.5, 'INR'),
        const Money(850050, 'INR'),
      );
      expect(Money.fromMajor(10000, 'INR').minorUnits, 1000000);
      // The classic float trap: 0.1 + 0.2 is not 0.3 in binary,
      // but the boundary round still lands on 30 minor units.
      expect(Money.fromMajor(0.1 + 0.2, 'INR').minorUnits, 30);
    });

    test('display groups the integer, never a float', () {
      expect(
        const Money(850050, 'INR').display,
        'INR 8,500.50',
      );
      expect(const Money(10000000, 'INR').display, 'INR 100,000.00');
      expect(const Money(-250, 'INR').display, '-INR 2.50');
    });

    test('wire amount is a whole number when there are no minor units', () {
      expect(const Money(850000, 'INR').toJsonAmount, 8500);
      expect(const Money(850050, 'INR').toJsonAmount, 8500.5);
    });

    test('parseMoney reads typed text as integer minor units', () {
      expect(parseMoney('8500.50', 'INR'), const Money(850050, 'INR'));
      expect(parseMoney('8500.5', 'INR'), const Money(850050, 'INR'));
      expect(parseMoney('1,000', 'INR'), const Money(100000, 'INR'));
      expect(parseMoney('12.345', 'INR'), isNull);
      expect(parseMoney('abc', 'INR'), isNull);
      expect(parseMoney('0', 'INR'), isNull);
      expect(parseMoney('-5', 'INR'), isNull);
      expect(parseMoney('', 'INR'), isNull);
    });
  });

  group('FinanceRepository', () {
    test('fee structure parses heads, plans, and schedules', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([feeHeadJson()]), 200),
        jsonResponse(pageOf([feePlanJson()]), 200),
        jsonResponse(pageOf([feeScheduleJson()]), 200),
      ]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      final heads = await repo.fetchFeeHeads();
      expect(heads.single.name, 'Tuition');
      expect(heads.single.category, 'tuition');
      final plans = await repo.fetchFeePlans();
      expect(plans.single.amount, const Money(8500000, 'INR'));
      expect(plans.single.instalmentCount, 4);
      final schedules = await repo.fetchFeeSchedules();
      expect(schedules.single.amount, const Money(2125000, 'INR'));
      expect(schedules.single.dueDate, '2026-07-01');
      expect(schedules.single.sequence, 1);
    });

    test('invoices parse lines and paid versus outstanding', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([invoiceJson()]), 200),
        jsonResponse(invoiceJson(), 200),
      ]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      final invoices = await repo.fetchInvoices(studentId: 'student-1');
      final invoice = invoices.single;
      expect(invoice.invoiceNumber, 'INV-001');
      expect(invoice.total, const Money(1000000, 'INR'));
      expect(invoice.paid, const Money(400000, 'INR'));
      expect(invoice.outstanding, const Money(600000, 'INR'));
      expect(invoice.lines.single.description, 'Tuition Term 1');
      expect(invoice.isPayable, isTrue);
      final fresh = await repo.fetchInvoice('inv-1');
      expect(fresh.invoiceNumber, 'INV-001');
      expect(
        fake.requests[1].url.path,
        '/api/v1/finance/invoices/inv-1',
      );
    });

    test('payments and receipts parse, with status', () async {
      final fake = FakeHttpClient([
        jsonResponse(pageOf([paymentJson()]), 200),
        jsonResponse(pageOf([receiptJson()]), 200),
        jsonResponse(receiptJson(), 200),
      ]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      final payments = await repo.fetchPayments(studentId: 'student-1');
      expect(payments.single.status, 'recorded');
      expect(payments.single.method, 'upi');
      expect(payments.single.receiptId, 'rcpt-1');
      final receipts = await repo.fetchReceipts(studentId: 'student-1');
      expect(receipts.single.receiptNumber, 'R-0001');
      expect(receipts.single.amount, const Money(400000, 'INR'));
      final receipt = await repo.fetchReceipt('rcpt-1');
      expect(receipt.receiptNumber, 'R-0001');
    });

    test('recordPayment sends an Idempotency-Key and reuses it on retry',
        () async {
      final fake = FakeHttpClient([
        jsonResponse(paymentJson(), 201),
        jsonResponse(paymentJson(id: 'pay-1'), 201),
      ]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      const key = 'idem-key-1';
      await repo.recordPayment(
        invoiceId: 'inv-1',
        studentId: 'student-1',
        amount: const Money(400000, 'INR'),
        method: 'upi',
        idempotencyKey: key,
      );
      // A retry of the same payment reuses the same key.
      await repo.recordPayment(
        invoiceId: 'inv-1',
        studentId: 'student-1',
        amount: const Money(400000, 'INR'),
        method: 'upi',
        idempotencyKey: key,
      );
      expect(fake.requests, hasLength(2));
      for (final request in fake.requests) {
        expect(request.headers['Idempotency-Key'], key);
        expect(request.url.path, '/api/v1/finance/payments');
      }
      expect(fake.requestBodies[0], contains('"amount":4000'));
      expect(fake.requestBodies[0], contains('"method":"upi"'));
      expect(fake.requestBodies[0], contains('"currency":"INR"'));
    });

    test('recordPayment generates a key when the caller passes none',
        () async {
      final fake = FakeHttpClient([jsonResponse(paymentJson(), 201)]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      await repo.recordPayment(
        invoiceId: 'inv-1',
        studentId: 'student-1',
        amount: const Money(400000, 'INR'),
        method: 'cash',
      );
      final key = fake.requests.single.headers['Idempotency-Key'];
      expect(key, isNotNull);
      expect(key, isNotEmpty);
    });

    test('a 403 is rethrown unchanged for the page to render', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission finance.invoice.read is required.',
          ),
          403,
        ),
      ]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      expect(
        () => repo.fetchInvoices(),
        throwsA(
          isA<ApiError>().having(
            (e) => e.message,
            'message',
            contains('finance.invoice.read'),
          ),
        ),
      );
    });

    test('balance 404 is null, not an error; 403 still throws', () async {
      final fake = FakeHttpClient([
        jsonResponse(
          errorBody('finance.not_found', 'Outstanding balance was not found.'),
          404,
        ),
        jsonResponse(
          errorBody(
            'identity.forbidden',
            'Permission finance.ledger.read is required.',
          ),
          403,
        ),
      ]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      expect(await repo.fetchBalance('student-1'), isNull);
      expect(
        () => repo.fetchBalance('student-1'),
        throwsA(isA<ApiError>()),
      );
    });

    test('balance parses outstanding and overdue in minor units', () async {
      final fake = FakeHttpClient([jsonResponse(balanceJson(), 200)]);
      final repo = FinanceRepository(apiClient: apiWithFake(fake));
      final balance = await repo.fetchBalance('student-1');
      expect(balance!.totalOutstanding, const Money(600000, 'INR'));
      expect(balance.overdue, const Money(0, 'INR'));
      expect(balance.invoiceCount, 1);
    });
  });

  group('AnalyticsRepository', () {
    test('dashboard summaries parse', () async {
      final fake = FakeHttpClient([
        jsonResponse(enrollmentJson(), 200),
        jsonResponse({
          'present': 380,
          'absent': 25,
          'late': 15,
          'attendance_rate': 0.9,
          'sessions': 120,
          'as_of': _now,
          'tenant_id': 'tenant-1',
        }, 200),
        jsonResponse({
          'assessments': 12,
          'published_results': 10,
          'pass_rate': 0.82,
          'average_score': 71.5,
          'absent_marks': 3,
          'as_of': _now,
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
          'as_of': _now,
          'tenant_id': 'tenant-1',
        }, 200),
      ]);
      final repo = AnalyticsRepository(apiClient: apiWithFake(fake));
      final enrollment = await repo.fetchEnrollment();
      expect(enrollment.totalStudents, 420);
      expect(enrollment.newEnrolments, 35);
      final attendance = await repo.fetchAttendance();
      expect(attendance.attendanceRate, 0.9);
      expect(attendance.present, 380);
      final academic = await repo.fetchAcademic();
      expect(academic.passRate, 0.82);
      expect(academic.averageScore, 71.5);
      expect(academic.absentMarks, 3);
      final finance = await repo.fetchFinance();
      expect(finance.totalInvoiced, const Money(10000000, 'INR'));
      expect(finance.totalCollected, const Money(7500000, 'INR'));
      expect(finance.collectionRate, 0.75);
      final hostel = await repo.fetchHostel();
      expect(hostel.occupiedBeds, 150);
      expect(hostel.occupancyRate, 0.75);
    });
  });
}
