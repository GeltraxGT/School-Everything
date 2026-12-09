// Typed models for the Phase 5 finance and analytics contracts
// (openapi v0.5.0-phase5): fee heads, plans, and schedules;
// invoices, payments, and receipts on the single fee ledger;
// outstanding balances; the five dashboard summaries.
//
// Parsing happens at the boundary, same as models.dart and
// campus_models.dart: JSON is validated here, and the rest of the
// app only ever sees these types. List endpoints return
// `{data, pagination}` and the repositories unwrap the `data`
// array. Single-object endpoints return the bare object.
//
// Money: the contract carries amounts as a JSON number in the
// tenant currency (for example 8500.50). The app converts that
// number to integer minor units exactly once, at this boundary,
// and every later operation — display, comparison, the payment
// request body — works on the integer. No float arithmetic ever
// runs on money past this file.
class Money {
  const Money(this.minorUnits, this.currency);

  /// Parses a contract amount: a JSON number in currency units.
  /// `8500.5` becomes 850050 minor units. The single multiply
  /// and round is the only float step, and it happens here, at
  /// the boundary, never in display or request code.
  factory Money.fromMajor(num major, String currency) {
    return Money((major * 100).round(), currency);
  }

  /// Parses a contract amount that already arrives as integer
  /// minor units, for forward compatibility. Not used by the
  /// 0.5.0-phase5 contract, which sends major units.
  factory Money.fromMinor(int minorUnits, String currency) {
    return Money(minorUnits, currency);
  }

  /// The amount in integer minor units (paisa for INR).
  final int minorUnits;

  final String currency;

  /// The amount for the wire: a whole number when there are no
  /// minor units, otherwise the exact decimal the minor units
  /// name. Built from the integer, never from float arithmetic.
  num get toJsonAmount {
    if (minorUnits % 100 == 0) return minorUnits ~/ 100;
    final whole = minorUnits ~/ 100;
    final minor = (minorUnits % 100).abs();
    return double.parse('$whole.${minor.toString().padLeft(2, '0')}');
  }

  /// Display form, for example `INR 8,500.50`. Grouping is done
  /// on the integer string, so no float ever formats money.
  String get display {
    final negative = minorUnits < 0;
    final abs = minorUnits.abs();
    final whole = (abs ~/ 100).toString();
    final minor = (abs % 100).toString().padLeft(2, '0');
    final grouped = StringBuffer();
    for (var i = 0; i < whole.length; i++) {
      if (i > 0 && (whole.length - i) % 3 == 0) grouped.write(',');
      grouped.write(whole[i]);
    }
    return '${negative ? '-' : ''}$currency $grouped.$minor';
  }

  @override
  bool operator ==(Object other) =>
      other is Money &&
      other.minorUnits == minorUnits &&
      other.currency == currency;

  @override
  int get hashCode => Object.hash(minorUnits, currency);

  @override
  String toString() => display;
}

/// A fee head: one chargeable category on the single fee ledger.
class FeeHead {
  const FeeHead({
    required this.id,
    required this.code,
    required this.name,
    required this.category,
    required this.isActive,
    this.description,
  });

  factory FeeHead.fromJson(Map<String, dynamic> json) {
    return FeeHead(
      id: _string(json, 'id'),
      code: _string(json, 'code'),
      name: _string(json, 'name'),
      category: _string(json, 'category'),
      isActive: _bool(json, 'is_active', fallback: true),
      description: _optString(json['description']),
    );
  }

  final String id;
  final String code;
  final String name;
  final String category;
  final bool isActive;
  final String? description;
}

/// A fee plan: the amount charged for one fee head in one academic
/// year, with how many instalments it may be split into.
class FeePlan {
  const FeePlan({
    required this.id,
    required this.feeHeadId,
    required this.name,
    required this.amount,
    required this.instalmentCount,
    required this.isActive,
  });

  factory FeePlan.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    return FeePlan(
      id: _string(json, 'id'),
      feeHeadId: _string(json, 'fee_head_id'),
      name: _string(json, 'name'),
      amount: Money.fromMajor(_amount(json, 'amount'), currency),
      instalmentCount: _int(json, 'instalment_count', fallback: 1),
      isActive: _bool(json, 'is_active', fallback: true),
    );
  }

  final String id;
  final String feeHeadId;
  final String name;
  final Money amount;
  final int instalmentCount;
  final bool isActive;
}

/// One dated charge inside a fee plan: an amount due on a date, in
/// sequence order.
class FeeSchedule {
  const FeeSchedule({
    required this.id,
    required this.feePlanId,
    required this.name,
    required this.amount,
    required this.dueDate,
    required this.sequence,
    required this.isActive,
  });

  factory FeeSchedule.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    return FeeSchedule(
      id: _string(json, 'id'),
      feePlanId: _string(json, 'fee_plan_id'),
      name: _string(json, 'name'),
      amount: Money.fromMajor(_amount(json, 'amount'), currency),
      dueDate: _string(json, 'due_date'),
      sequence: _int(json, 'sequence', fallback: 1),
      isActive: _bool(json, 'is_active', fallback: true),
    );
  }

  final String id;
  final String feePlanId;
  final String name;
  final Money amount;
  final String dueDate;
  final int sequence;
  final bool isActive;
}

/// One line on an invoice. The source names the record that raised
/// the charge, so library fines and hostel charges link to the
/// invoice that charges them.
class InvoiceLine {
  const InvoiceLine({
    required this.description,
    required this.sourceType,
    required this.amount,
    this.sourceId,
  });

  factory InvoiceLine.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    return InvoiceLine(
      description: _string(json, 'description'),
      sourceType: _string(json, 'source_type'),
      amount: Money.fromMajor(_amount(json, 'amount'), currency),
      sourceId: _optString(json['source_id']),
    );
  }

  final String description;
  final String sourceType;
  final Money amount;
  final String? sourceId;
}

/// An invoice on the single fee ledger. Totals are derived from
/// lines and payments, never stored as a parallel snapshot:
/// outstanding equals total minus paid minus approved waivers and
/// concessions. The app displays the server's totals and never
/// recomputes them.
class Invoice {
  const Invoice({
    required this.id,
    required this.studentId,
    required this.invoiceNumber,
    required this.status,
    required this.total,
    required this.paid,
    required this.outstanding,
    required this.currency,
    required this.dueDate,
    required this.lines,
    required this.createdAt,
    this.feePlanId,
    this.issuedAt,
  });

  factory Invoice.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    final lines = json['lines'];
    return Invoice(
      id: _string(json, 'id'),
      studentId: _string(json, 'student_id'),
      invoiceNumber: _string(json, 'invoice_number'),
      status: _string(json, 'status'),
      total: Money.fromMajor(_amount(json, 'total_amount'), currency),
      paid: Money.fromMajor(_amount(json, 'paid_amount'), currency),
      outstanding: Money.fromMajor(
        _amount(json, 'outstanding_amount'),
        currency,
      ),
      currency: currency,
      dueDate: _string(json, 'due_date'),
      lines: lines is List
          ? lines
                .whereType<Map<String, dynamic>>()
                .map(InvoiceLine.fromJson)
                .toList(growable: false)
          : const [],
      createdAt: _dateTime(json, 'created_at'),
      feePlanId: _optString(json['fee_plan_id']),
      issuedAt: _optDateTime(json['issued_at']),
    );
  }

  final String id;
  final String studentId;
  final String invoiceNumber;
  final String status;
  final Money total;
  final Money paid;
  final Money outstanding;
  final String currency;
  final String dueDate;
  final List<InvoiceLine> lines;
  final DateTime createdAt;
  final String? feePlanId;
  final DateTime? issuedAt;

  bool get isPayable =>
      status == 'issued' ||
      status == 'partially_paid' ||
      status == 'overdue';
}

/// A payment recorded against an invoice. Recording a payment
/// issues a receipt from the monotonic receipt counter. Card data
/// is never stored: gateway payments carry only the gateway
/// reference, and the app never collects card data at all.
class Payment {
  const Payment({
    required this.id,
    required this.invoiceId,
    required this.studentId,
    required this.amount,
    required this.method,
    required this.status,
    required this.paidAt,
    this.receiptId,
    this.gatewayReference,
    this.instalmentId,
  });

  factory Payment.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    return Payment(
      id: _string(json, 'id'),
      invoiceId: _string(json, 'invoice_id'),
      studentId: _string(json, 'student_id'),
      amount: Money.fromMajor(_amount(json, 'amount'), currency),
      method: _string(json, 'method'),
      status: _string(json, 'status'),
      paidAt: _dateTime(json, 'paid_at'),
      receiptId: _optString(json['receipt_id']),
      gatewayReference: _optString(json['gateway_reference']),
      instalmentId: _optString(json['instalment_id']),
    );
  }

  final String id;
  final String invoiceId;
  final String studentId;
  final Money amount;
  final String method;
  final String status;
  final DateTime paidAt;
  final String? receiptId;
  final String? gatewayReference;
  final String? instalmentId;
}

/// A receipt issued for a payment. Receipt numbers come from a
/// monotonic per-tenant counter, so no two receipts share a number
/// and a retried payment never issues a second receipt.
class Receipt {
  const Receipt({
    required this.id,
    required this.receiptNumber,
    required this.paymentId,
    required this.invoiceId,
    required this.studentId,
    required this.amount,
    required this.issuedAt,
  });

  factory Receipt.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    return Receipt(
      id: _string(json, 'id'),
      receiptNumber: _string(json, 'receipt_number'),
      paymentId: _string(json, 'payment_id'),
      invoiceId: _string(json, 'invoice_id'),
      studentId: _string(json, 'student_id'),
      amount: Money.fromMajor(_amount(json, 'amount'), currency),
      issuedAt: _dateTime(json, 'issued_at'),
    );
  }

  final String id;
  final String receiptNumber;
  final String paymentId;
  final String invoiceId;
  final String studentId;
  final Money amount;
  final DateTime issuedAt;
}

/// Outstanding fee balance for one student. The server derives
/// it from the ledger (`GetBalance`, `finance.ledger.read`), which
/// the parent preset does not hold, so the Fees page builds it
/// from the parent's own invoices instead ([fromInvoices]) —
/// the per-invoice [Invoice.outstanding] is server-derived, so
/// the sums reproduce the server total exactly. A 404 on the
/// ledger read means the student has no balance record, which
/// the page renders as no outstanding balance, not an error.
class OutstandingBalance {
  const OutstandingBalance({
    required this.studentId,
    required this.currency,
    required this.totalOutstanding,
    required this.overdue,
    required this.invoiceCount,
    this.oldestDueDate,
  });

  /// Builds the balance from the student's invoices, with the
  /// same semantics as the server's `GetBalance`: only invoices
  /// with money still outstanding count (status not `void` or
  /// `paid`, outstanding above zero); the overdue share is the
  /// outstanding on invoices past their due date (UTC today);
  /// the count is the open invoices; the oldest due date is the
  /// earliest due date among them; the currency is the first
  /// open invoice's, `INR` when there is none. Pure, so tests
  /// can pin the clock with [now].
  factory OutstandingBalance.fromInvoices({
    required String studentId,
    required List<Invoice> invoices,
    DateTime? now,
  }) {
    final today = (now ?? DateTime.now()).toUtc();
    final todayDay =
        '${today.year}-${today.month.toString().padLeft(2, '0')}-'
        '${today.day.toString().padLeft(2, '0')}';
    var totalMinor = 0;
    var overdueMinor = 0;
    var count = 0;
    String? oldest;
    var currency = 'INR';
    for (final invoice in invoices) {
      if (invoice.status == 'void' || invoice.status == 'paid') continue;
      if (invoice.outstanding.minorUnits <= 0) continue;
      totalMinor += invoice.outstanding.minorUnits;
      if (invoice.dueDate.isNotEmpty &&
          invoice.dueDate.compareTo(todayDay) < 0) {
        overdueMinor += invoice.outstanding.minorUnits;
      }
      count++;
      if (invoice.dueDate.isNotEmpty &&
          (oldest == null || invoice.dueDate.compareTo(oldest) < 0)) {
        oldest = invoice.dueDate;
      }
      currency = invoice.currency;
    }
    return OutstandingBalance(
      studentId: studentId,
      currency: currency,
      totalOutstanding: Money(totalMinor, currency),
      overdue: Money(overdueMinor, currency),
      invoiceCount: count,
      oldestDueDate: oldest,
    );
  }

  factory OutstandingBalance.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    return OutstandingBalance(
      studentId: _string(json, 'student_id'),
      currency: currency,
      totalOutstanding: Money.fromMajor(
        _amount(json, 'total_outstanding'),
        currency,
      ),
      overdue: Money.fromMajor(_amount(json, 'overdue_amount'), currency),
      invoiceCount: _int(json, 'invoice_count', fallback: 0),
      oldestDueDate: _optString(json['oldest_due_date']),
    );
  }

  final String studentId;
  final String currency;
  final Money totalOutstanding;
  final Money overdue;
  final int invoiceCount;
  final String? oldestDueDate;
}

/// Enrollment summary for the session tenant.
class EnrollmentDashboard {
  const EnrollmentDashboard({
    required this.totalStudents,
    required this.newEnrolments,
    required this.withdrawals,
    required this.asOf,
    this.transfersIn,
    this.transfersOut,
  });

  factory EnrollmentDashboard.fromJson(Map<String, dynamic> json) {
    return EnrollmentDashboard(
      totalStudents: _int(json, 'total_students', fallback: 0),
      newEnrolments: _int(json, 'new_enrolments', fallback: 0),
      withdrawals: _int(json, 'withdrawals', fallback: 0),
      asOf: _dateTime(json, 'as_of'),
      transfersIn: _optInt(json['transfers_in']),
      transfersOut: _optInt(json['transfers_out']),
    );
  }

  final int totalStudents;
  final int newEnrolments;
  final int withdrawals;
  final DateTime asOf;
  final int? transfersIn;
  final int? transfersOut;
}

/// Attendance summary for the session tenant.
class AttendanceDashboard {
  const AttendanceDashboard({
    required this.present,
    required this.absent,
    required this.late,
    required this.attendanceRate,
    required this.asOf,
    this.sessions,
    this.escalatedAbsences,
  });

  factory AttendanceDashboard.fromJson(Map<String, dynamic> json) {
    return AttendanceDashboard(
      present: _int(json, 'present', fallback: 0),
      absent: _int(json, 'absent', fallback: 0),
      late: _int(json, 'late', fallback: 0),
      attendanceRate: _rate(json, 'attendance_rate'),
      asOf: _dateTime(json, 'as_of'),
      sessions: _optInt(json['sessions']),
      escalatedAbsences: _optInt(json['escalated_absences']),
    );
  }

  final int present;
  final int absent;
  final int late;

  /// Share of present records over all marked records, 0-1. A
  /// rate, not money: display formatting only.
  final double attendanceRate;
  final DateTime asOf;
  final int? sessions;
  final int? escalatedAbsences;
}

/// Academic performance summary. Absent marks stay distinct from
/// zero: they are counted here, never averaged in as zero.
class AcademicDashboard {
  const AcademicDashboard({
    required this.assessments,
    required this.publishedResults,
    required this.passRate,
    required this.asOf,
    this.averageScore,
    this.absentMarks,
  });

  factory AcademicDashboard.fromJson(Map<String, dynamic> json) {
    return AcademicDashboard(
      assessments: _int(json, 'assessments', fallback: 0),
      publishedResults: _int(json, 'published_results', fallback: 0),
      passRate: _rate(json, 'pass_rate'),
      asOf: _dateTime(json, 'as_of'),
      averageScore: _optDouble(json, 'average_score'),
      absentMarks: _optInt(json['absent_marks']),
    );
  }

  final int assessments;
  final int publishedResults;

  /// Share of published results at or above the pass mark, 0-1.
  final double passRate;
  final DateTime asOf;
  final double? averageScore;
  final int? absentMarks;
}

/// Fee collection summary for the session tenant, derived from the
/// single fee ledger.
class FinanceDashboard {
  const FinanceDashboard({
    required this.totalInvoiced,
    required this.totalCollected,
    required this.totalOutstanding,
    required this.totalOverdue,
    required this.collectionRate,
    required this.asOf,
  });

  factory FinanceDashboard.fromJson(Map<String, dynamic> json) {
    final currency = _string(json, 'currency');
    return FinanceDashboard(
      totalInvoiced: Money.fromMajor(
        _amount(json, 'total_invoiced'),
        currency,
      ),
      totalCollected: Money.fromMajor(
        _amount(json, 'total_collected'),
        currency,
      ),
      totalOutstanding: Money.fromMajor(
        _amount(json, 'total_outstanding'),
        currency,
      ),
      totalOverdue: Money.fromMajor(
        _amount(json, 'total_overdue'),
        currency,
      ),
      collectionRate: _rate(json, 'collection_rate'),
      asOf: _dateTime(json, 'as_of'),
    );
  }

  final Money totalInvoiced;
  final Money totalCollected;
  final Money totalOutstanding;
  final Money totalOverdue;

  /// Share of invoiced amounts collected, 0-1.
  final double collectionRate;
  final DateTime asOf;
}

/// Hostel occupancy summary for the session tenant.
class HostelDashboard {
  const HostelDashboard({
    required this.totalBeds,
    required this.occupiedBeds,
    required this.occupancyRate,
    required this.asOf,
    this.openTickets,
    this.pendingApplications,
    this.activeOutpasses,
  });

  factory HostelDashboard.fromJson(Map<String, dynamic> json) {
    return HostelDashboard(
      totalBeds: _int(json, 'total_beds', fallback: 0),
      occupiedBeds: _int(json, 'occupied_beds', fallback: 0),
      occupancyRate: _rate(json, 'occupancy_rate'),
      asOf: _dateTime(json, 'as_of'),
      openTickets: _optInt(json['open_tickets']),
      pendingApplications: _optInt(json['pending_applications']),
      activeOutpasses: _optInt(json['active_outpasses']),
    );
  }

  final int totalBeds;
  final int occupiedBeds;

  /// Share of beds occupied, 0-1.
  final double occupancyRate;
  final DateTime asOf;
  final int? openTickets;
  final int? pendingApplications;
  final int? activeOutpasses;
}

/// A 0-1 share rendered as a percentage with one decimal. Rates
/// are display-only values, never money.
String percent(double rate) => '${(rate * 100).toStringAsFixed(1)}%';

String _string(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! String || value.isEmpty) {
    throw FormatException('Expected non-empty string for "$key", got: $value');
  }
  return value;
}

String? _optString(Object? value) =>
    value is String && value.isNotEmpty ? value : null;

DateTime _dateTime(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! String) {
    throw FormatException('Expected date-time string for "$key", got: $value');
  }
  final parsed = DateTime.tryParse(value);
  if (parsed == null) {
    throw FormatException('Invalid date-time for "$key": $value');
  }
  return parsed;
}

DateTime? _optDateTime(Object? value) {
  if (value is! String) return null;
  return DateTime.tryParse(value);
}

int _int(Map<String, dynamic> json, String key, {required int fallback}) {
  final value = json[key];
  if (value is int) return value;
  return fallback;
}

int? _optInt(Object? value) => value is int ? value : null;

double _rate(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is num) return value.toDouble();
  return 0;
}

double? _optDouble(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is num) return value.toDouble();
  return null;
}

/// A contract amount. Must be a JSON number; anything else is a
/// boundary error, never silently treated as zero.
num _amount(Map<String, dynamic> json, String key) {
  final value = json[key];
  if (value is! num) {
    throw FormatException('Expected numeric amount for "$key", got: $value');
  }
  return value;
}

bool _bool(Map<String, dynamic> json, String key, {bool fallback = false}) {
  final value = json[key];
  if (value is bool) return value;
  return fallback;
}
