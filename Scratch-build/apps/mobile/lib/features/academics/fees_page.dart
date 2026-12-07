import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../academics/academic_repository.dart';
import '../academics/student_picker.dart';
import '../campus/campus_widgets.dart';
import '../home/section_placeholder.dart';
import '../finance/finance_repository.dart';
import '../finance/invoice_detail_page.dart';
import '../finance/receipt_detail_page.dart';

/// Fees (openapi v0.5.0-phase5): fee structure, invoices, receipts,
/// and payments on the single fee ledger, plus the selected
/// student's outstanding balance.
///
/// Each section loads independently: a 403 on one section renders
/// the server's reason in that section and never blanks the
/// others. A transport failure renders the offline state, never
/// an empty list. Money is shown from integer minor units (see
/// [Money]); no float ever formats an amount here.
class FeesPage extends StatefulWidget {
  const FeesPage({super.key, required this.apiClient});

  final ApiClient apiClient;

  @override
  State<FeesPage> createState() => _FeesPageState();
}

class _FeesPageState extends State<FeesPage>
    with SingleTickerProviderStateMixin {
  late final FinanceRepository _repo;
  late final AcademicRepository _academics;
  late final TabController _tabs;

  List<StudentRecord> _students = const [];
  String? _selectedStudentId;
  OutstandingBalance? _balance;
  List<FeeHead> _heads = const [];
  List<FeePlan> _plans = const [];
  List<FeeSchedule> _schedules = const [];
  List<Invoice> _invoices = const [];
  List<Receipt> _receipts = const [];
  List<Payment> _payments = const [];

  final Map<String, ApiError> _sectionErrors = {};
  bool _loading = true;

  static const _sections = ['Invoices', 'Receipts', 'Fee structure', 'Payments'];

  @override
  void initState() {
    super.initState();
    _repo = FinanceRepository(apiClient: widget.apiClient);
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _tabs = TabController(length: _sections.length, vsync: this);
    _load();
  }

  @override
  void dispose() {
    _tabs.dispose();
    super.dispose();
  }

  String? get _studentId => _selectedStudentId;

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _sectionErrors.clear();
    });
    try {
      final students = await _academics.fetchMyStudents();
      final selectedId = students.isEmpty
          ? null
          : (_selectedStudentId != null &&
                      students.any((s) => s.id == _selectedStudentId)
                  ? _selectedStudentId
                  : students.first.id);
      if (!mounted) return;
      setState(() {
        _students = students;
        _selectedStudentId = selectedId;
      });
      await _loadSections();
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _sectionErrors['students'] = e;
        _loading = false;
      });
      return;
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _sectionErrors['students'] = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
        _loading = false;
      });
      return;
    }
    if (!mounted) return;
    setState(() => _loading = false);
  }

  Future<void> _loadSections() async {
    final studentId = _studentId;
    await Future.wait([
      _guard('balance', () async {
        _balance = studentId == null
            ? null
            : await _repo.fetchBalance(studentId);
      }),
      _guard('invoices', () async {
        _invoices = await _repo.fetchInvoices(studentId: studentId);
      }),
      _guard('receipts', () async {
        _receipts = await _repo.fetchReceipts(studentId: studentId);
      }),
      _guard('payments', () async {
        _payments = await _repo.fetchPayments(studentId: studentId);
      }),
      _guard('structure', () async {
        _heads = await _repo.fetchFeeHeads();
      }),
      _guard('structure', () async {
        _plans = await _repo.fetchFeePlans();
      }),
      _guard('structure', () async {
        _schedules = await _repo.fetchFeeSchedules();
      }),
    ]);
    if (mounted) setState(() {});
  }

  Future<void> _guard(String key, Future<void> Function() run) async {
    try {
      await run();
      _sectionErrors.remove(key);
    } on ApiError catch (e) {
      _sectionErrors[key] = e;
    } on TransportException catch (e) {
      _sectionErrors[key] = ApiError(
        code: 'platform.offline',
        module: 'platform',
        message: e.message,
      );
    }
  }

  Future<void> _selectStudent(String? studentId) async {
    if (studentId == null) return;
    setState(() {
      _selectedStudentId = studentId;
      _balance = null;
      _loading = true;
    });
    await _loadSections();
    if (mounted) setState(() => _loading = false);
  }

  @override
  Widget build(BuildContext context) {
    if (_loading && _students.isEmpty) {
      return const Center(child: CircularProgressIndicator());
    }
    final studentError = _sectionErrors['students'];
    if (studentError != null && _students.isEmpty) {
      return SectionPlaceholder(
        title: 'Could not load fees',
        body: studentError.message,
        state: studentError.code == 'platform.offline'
            ? SectionState.offline
            : SectionState.error,
        onRetry: _load,
      );
    }
    if (_students.isEmpty) {
      return const SectionPlaceholder(
        title: 'No students linked',
        body: 'No student record is visible to this account yet. '
            'Ask your institution to link a student to this account.',
        state: SectionState.empty,
      );
    }
    return Column(
      children: [
        StudentPicker(
          students: _students,
          selectedId: _selectedStudentId,
          onSelected: _selectStudent,
        ),
        _balanceCard(),
        TabBar(
          controller: _tabs,
          isScrollable: true,
          tabs: [for (final s in _sections) Tab(text: s)],
        ),
        Expanded(
          child: TabBarView(
            controller: _tabs,
            children: [
              _invoicesSection(),
              _receiptsSection(),
              _structureSection(),
              _paymentsSection(),
            ],
          ),
        ),
      ],
    );
  }

  Widget _balanceCard() {
    final error = _sectionErrors['balance'];
    if (error != null) {
      final denied = error.statusCode == 403 || error.isForbidden;
      return Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
        child: Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Text(
              denied
                  ? 'Balance is not available for your role: ${error.message}'
                  : 'Could not load the outstanding balance: ${error.message}',
            ),
          ),
        ),
      );
    }
    final balance = _balance;
    if (balance == null) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'Outstanding balance',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 8),
              DetailRow(
                label: 'Outstanding',
                value: balance.totalOutstanding.display,
              ),
              DetailRow(
                label: 'Overdue',
                value: balance.overdue.display,
              ),
              DetailRow(
                label: 'Open invoices',
                value: '${balance.invoiceCount}',
              ),
              if (balance.oldestDueDate != null)
                DetailRow(
                  label: 'Oldest due',
                  value: balance.oldestDueDate!,
                ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _sectionError(String key, String title) {
    final error = _sectionErrors[key];
    if (error == null) return const SizedBox.shrink();
    final denied = error.statusCode == 403 || error.isForbidden;
    return SectionPlaceholder(
      title: denied ? 'Not allowed: $title' : 'Could not load $title',
      body: error.message,
      state: error.code == 'platform.offline'
          ? SectionState.offline
          : SectionState.error,
      onRetry: _load,
    );
  }

  Widget _openInvoice(Invoice invoice) {
    return Card(
      child: ListTile(
        title: Text('Invoice ${invoice.invoiceNumber}'),
        subtitle: Text(
          'Due ${invoice.dueDate} · Total ${invoice.total.display} · '
          'Paid ${invoice.paid.display}',
        ),
        trailing: StatusChip(
          label: invoice.status,
          tone: toneForStatus(invoice.status),
        ),
        onTap: () async {
          await Navigator.of(context).push(
            MaterialPageRoute(
              builder: (context) => InvoiceDetailPage(
                apiClient: widget.apiClient,
                invoice: invoice,
              ),
            ),
          );
          await _loadSections();
        },
      ),
    );
  }

  Widget _invoicesSection() {
    if (_sectionErrors.containsKey('invoices')) {
      return _sectionError('invoices', 'invoices');
    }
    final items = _invoices
        .where((i) => _studentId == null || i.studentId == _studentId)
        .toList(growable: false);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No invoices',
              body: 'No invoice has been raised for this student yet.',
              state: SectionState.empty,
            )
          else
            for (final invoice in items) _openInvoice(invoice),
        ],
      ),
    );
  }

  Widget _receiptsSection() {
    if (_sectionErrors.containsKey('receipts')) {
      return _sectionError('receipts', 'receipts');
    }
    final items = _receipts
        .where((r) => _studentId == null || r.studentId == _studentId)
        .toList(growable: false);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No receipts',
              body: 'No receipt has been issued for this student yet. '
                  'A receipt is issued when a payment is recorded.',
              state: SectionState.empty,
            )
          else
            for (final receipt in items)
              Card(
                child: ListTile(
                  title: Text('Receipt ${receipt.receiptNumber}'),
                  subtitle: Text(
                    'Issued ${shortDate(receipt.issuedAt)} · '
                    '${receipt.amount.display}',
                  ),
                  onTap: () => Navigator.of(context).push(
                    MaterialPageRoute(
                      builder: (context) => ReceiptDetailPage(
                        apiClient: widget.apiClient,
                        receipt: receipt,
                      ),
                    ),
                  ),
                ),
              ),
        ],
      ),
    );
  }

  Widget _structureSection() {
    if (_sectionErrors.containsKey('structure')) {
      return _sectionError('structure', 'fee structure');
    }
    if (_heads.isEmpty && _plans.isEmpty && _schedules.isEmpty) {
      return const SectionPlaceholder(
        title: 'No fee structure',
        body: 'No fee heads, plans, or schedules have been configured yet.',
        state: SectionState.empty,
      );
    }
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          Text('Fee heads', style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          if (_heads.isEmpty)
            const Text('No fee heads configured.')
          else
            for (final head in _heads)
              Card(
                child: ListTile(
                  title: Text(head.name),
                  subtitle: Text(
                    '${head.category} · ${head.code}'
                    '${head.isActive ? '' : ' · inactive'}',
                  ),
                ),
              ),
          const SizedBox(height: 16),
          Text('Fee plans', style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 8),
          if (_plans.isEmpty)
            const Text('No fee plans configured.')
          else
            for (final plan in _plans)
              Card(
                child: ListTile(
                  title: Text(plan.name),
                  subtitle: Text(
                    '${plan.amount.display} · up to '
                    '${plan.instalmentCount} instalment(s)'
                    '${plan.isActive ? '' : ' · inactive'}',
                  ),
                ),
              ),
          const SizedBox(height: 16),
          Text(
            'Fee schedules',
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: 8),
          if (_schedules.isEmpty)
            const Text('No fee schedules configured.')
          else
            for (final schedule in _schedules)
              Card(
                child: ListTile(
                  title: Text(schedule.name),
                  subtitle: Text(
                    '${schedule.amount.display} · due ${schedule.dueDate} · '
                    'step ${schedule.sequence}'
                    '${schedule.isActive ? '' : ' · inactive'}',
                  ),
                ),
              ),
        ],
      ),
    );
  }

  Widget _paymentsSection() {
    if (_sectionErrors.containsKey('payments')) {
      return _sectionError('payments', 'payments');
    }
    final items = _payments
        .where((p) => _studentId == null || p.studentId == _studentId)
        .toList(growable: false);
    return RefreshIndicator(
      onRefresh: _load,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          if (items.isEmpty)
            const SectionPlaceholder(
              title: 'No payments',
              body: 'No payment has been recorded for this student yet. '
                  'Payments appear here once they are recorded '
                  'against an invoice.',
              state: SectionState.empty,
            )
          else
            for (final payment in items)
              Card(
                child: ListTile(
                  title: Text(payment.amount.display),
                  subtitle: Text(
                    '${payment.method} · ${shortDate(payment.paidAt)}'
                    '${payment.gatewayReference == null ? '' : ' · ref ${payment.gatewayReference!}'}',
                  ),
                  trailing: StatusChip(
                    label: payment.status,
                    tone: toneForStatus(payment.status),
                  ),
                ),
              ),
        ],
      ),
    );
  }
}
