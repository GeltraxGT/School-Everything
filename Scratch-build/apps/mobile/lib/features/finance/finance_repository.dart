import '../../core/components/list_row.dart' show formatIndianRupees;
import 'package:uuid/uuid.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';

/// Screen text for money: `₹6,000`, or `₹8,500.50` when there
/// are paise. Another currency keeps [Money.display].
extension RupeeMoney on Money {
  String get rupees {
    if (currency != 'INR') return display;
    final paise = minorUnits.abs() % 100;
    final whole = formatIndianRupees(minorUnits);
    return paise == 0 ? whole : '$whole.${paise.toString().padLeft(2, '0')}';
  }
}

/// The one set of names for payment methods.
String paymentMethodLabel(String method) => switch (method) {
  'upi' => 'UPI',
  'cash' => 'Cash',
  'bank_transfer' => 'Bank transfer',
  'cheque' => 'Cheque',
  'card' => 'Card',
  'gateway' => 'Gateway',
  _ => method,
};

/// Finance flows, backed by the Phase 5 endpoints (openapi
/// v0.5.0-phase5): fee heads, plans, and schedules; invoices on
/// the single fee ledger; payments and receipts; outstanding
/// balances.
///
/// The app never invents a student id: list endpoints take the
/// selected student from `GET /api/v1/students` (parents see only
/// linked children), and the server scopes every read to the
/// session tenant (ADR-011).
///
/// Permission reality, surfaced honestly by the pages: reads are
/// permission-gated server-side (`finance.invoice.read`,
/// `finance.fee.read`, `finance.payment.read`,
/// `finance.ledger.read`). A 403 from any call here is a
/// permission-denied state in the UI, never an empty list and
/// never fabricated data. The repository rethrows [ApiError]
/// unchanged so pages can render the server's reason.
///
/// Money writes and idempotency: `recordPayment` is one of the
/// three money writes where the contract requires an
/// `Idempotency-Key` (invoice create, payment record, refund
/// request). The caller owns the key: pass one to reuse it across
/// retries of the same payment, and the server returns the
/// original payment instead of recording a second one. When no
/// key is passed, a fresh UUID is generated for that one call.
/// The ApiClient also reuses the same key across its own
/// transport retries (429 / 5xx), so a retried payment is never
/// recorded twice.
///
/// No payment-gateway SDK and no card data: a payment records
/// how it was made (cash, bank transfer, UPI, cheque, card,
/// gateway) and, for gateway payments, only the gateway
/// reference. The app never asks for or handles card details.
class FinanceRepository {
  FinanceRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  List<T> _list<T>(Object? body, T Function(Map<String, dynamic> json) parse) {
    if (body is! Map<String, dynamic>) return const [];
    final data = body['data'];
    if (data is! List) return const [];
    return data
        .whereType<Map<String, dynamic>>()
        .map(parse)
        .toList(growable: false);
  }

  T _single<T>(Object? body, T Function(Map<String, dynamic> json) parse) {
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected response body');
    }
    return parse(body);
  }

  // ---- fee structure ----

  Future<List<FeeHead>> fetchFeeHeads() async {
    final response = await _api.get(
      '/api/v1/finance/fee-heads',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, FeeHead.fromJson);
  }

  Future<List<FeePlan>> fetchFeePlans() async {
    final response = await _api.get(
      '/api/v1/finance/fee-plans',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, FeePlan.fromJson);
  }

  Future<List<FeeSchedule>> fetchFeeSchedules() async {
    final response = await _api.get(
      '/api/v1/finance/fee-schedules',
      query: {'page': '1', 'page_size': '100'},
    );
    return _list(response.body, FeeSchedule.fromJson);
  }

  // ---- invoices ----

  Future<List<Invoice>> fetchInvoices({
    String? studentId,
    String? status,
  }) async {
    final response = await _api.get(
      '/api/v1/finance/invoices',
      query: {
        'student_id': ?studentId,
        'status': ?status,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, Invoice.fromJson);
  }

  Future<Invoice> fetchInvoice(String invoiceId) async {
    final response = await _api.get('/api/v1/finance/invoices/$invoiceId');
    return _single(response.body, Invoice.fromJson);
  }

  // ---- payments and receipts ----

  Future<List<Payment>> fetchPayments({
    String? studentId,
    String? invoiceId,
  }) async {
    final response = await _api.get(
      '/api/v1/finance/payments',
      query: {
        'student_id': ?studentId,
        'invoice_id': ?invoiceId,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, Payment.fromJson);
  }

  Future<Payment> fetchPayment(String paymentId) async {
    final response = await _api.get('/api/v1/finance/payments/$paymentId');
    return _single(response.body, Payment.fromJson);
  }

  /// Records a payment against an invoice. The amount is a
  /// [Money] in integer minor units; the wire amount is derived
  /// from that integer, never from float arithmetic. Recording
  /// issues the receipt from the monotonic per-tenant counter.
  /// A failed call (including an offline transport failure)
  /// records nothing: the caller retries with the same
  /// [idempotencyKey] and the server returns the original
  /// payment instead of a second one. Money writes are never
  /// queued offline: an offline attempt is an honest error, not
  /// a payment the user cannot see.
  Future<Payment> recordPayment({
    required String invoiceId,
    required String studentId,
    required Money amount,
    required String method,
    String? gatewayReference,
    String? instalmentId,
    String? idempotencyKey,
  }) async {
    final response = await _api.post(
      '/api/v1/finance/payments',
      jsonBody: {
        'invoice_id': invoiceId,
        'student_id': studentId,
        'amount': amount.toJsonAmount,
        'currency': amount.currency,
        'method': method,
        'paid_at': DateTime.now().toUtc().toIso8601String(),
        'gateway_reference': ?gatewayReference,
        'instalment_id': ?instalmentId,
      },
      idempotencyKey: idempotencyKey ?? const Uuid().v4(),
    );
    return _single(response.body, Payment.fromJson);
  }

  Future<List<Receipt>> fetchReceipts({
    String? studentId,
    String? invoiceId,
  }) async {
    final response = await _api.get(
      '/api/v1/finance/receipts',
      query: {
        'student_id': ?studentId,
        'invoice_id': ?invoiceId,
        'page': '1',
        'page_size': '50',
      },
    );
    return _list(response.body, Receipt.fromJson);
  }

  Future<Receipt> fetchReceipt(String receiptId) async {
    final response = await _api.get('/api/v1/finance/receipts/$receiptId');
    return _single(response.body, Receipt.fromJson);
  }

  // ---- balances ----

  /// Outstanding balance for one student, from the ledger
  /// (`finance.ledger.read`). Returns null when the server
  /// answers 404 (no balance record for the student), which is
  /// not an error: the student simply owes nothing yet. The Fees
  /// page does not call this: the parent preset holds no
  /// `finance.ledger.read`, so the page derives the balance from
  /// the parent's own invoices instead
  /// ([OutstandingBalance.fromInvoices], CHANGES.md §3.3 fix 4).
  /// This stays for staff and ledger views that do hold the read.
  Future<OutstandingBalance?> fetchBalance(String studentId) async {
    Object? body;
    try {
      final response = await _api.get('/api/v1/finance/balances/$studentId');
      body = response.body;
    } on ApiError catch (e) {
      if (e.statusCode == 404) return null;
      rethrow;
    }
    return _single(body, OutstandingBalance.fromJson);
  }
}

/// Analytics dashboard summaries, backed by the Phase 5
/// endpoints (openapi v0.5.0-phase5). Summaries are derived by
/// the server from domain events and reporting views; the app
/// displays them and never recomputes them. All five need
/// `analytics.dashboard.read`; a 403 renders the server's
/// reason on the affected card, never an empty dashboard.
class AnalyticsRepository {
  AnalyticsRepository({required ApiClient apiClient}) : _api = apiClient;

  final ApiClient _api;

  T _single<T>(Object? body, T Function(Map<String, dynamic> json) parse) {
    if (body is! Map<String, dynamic>) {
      throw const FormatException('Unexpected response body');
    }
    return parse(body);
  }

  Future<EnrollmentDashboard> fetchEnrollment() async {
    final response = await _api.get('/api/v1/analytics/dashboard/enrollment');
    return _single(response.body, EnrollmentDashboard.fromJson);
  }

  Future<AttendanceDashboard> fetchAttendance() async {
    final response = await _api.get('/api/v1/analytics/dashboard/attendance');
    return _single(response.body, AttendanceDashboard.fromJson);
  }

  Future<AcademicDashboard> fetchAcademic() async {
    final response = await _api.get('/api/v1/analytics/dashboard/academic');
    return _single(response.body, AcademicDashboard.fromJson);
  }

  Future<FinanceDashboard> fetchFinance() async {
    final response = await _api.get('/api/v1/analytics/dashboard/finance');
    return _single(response.body, FinanceDashboard.fromJson);
  }

  Future<HostelDashboard> fetchHostel() async {
    final response = await _api.get('/api/v1/analytics/dashboard/hostel');
    return _single(response.body, HostelDashboard.fromJson);
  }
}
