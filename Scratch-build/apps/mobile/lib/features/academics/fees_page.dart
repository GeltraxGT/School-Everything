import '../../core/format/dates.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/components/list_row.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/models/models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/feed_card.dart';
import '../../core/ui/hero_promo_card.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/large_title.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../academics/student_picker.dart';
import '../campus/campus_widgets.dart';
import '../home/home_models.dart';
import '../home/section_placeholder.dart';
import '../home/screen_states.dart';
import '../finance/finance_repository.dart';
import '../finance/receipt_detail_page.dart';

/// Fees (openapi v0.5.0-phase5): fee structure, invoices, receipts,
/// and payments on the single fee ledger, plus the selected
/// student's outstanding balance.
///
/// Pay flow (CHANGES.md §3.2): the outstanding total renders as a
/// Display number with a status chip, then one invoice [FeedCard]
/// per invoice; tapping a card pushes the invoice preview with its
/// bottom sheet, whose Pay button opens the pay screen. The
/// balance is computed from the parent's own invoices
/// ([OutstandingBalance.fromInvoices], §3.3 fix 4): the ledger
/// balance endpoint needs `finance.ledger.read`, which the parent
/// preset does not hold, so the page never calls it.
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

  /// Invoices first: the outstanding balance is derived from
  /// them (§3.3 fix 4), so the balance is only known once this
  /// read lands. The other sections load in parallel after it.
  Future<void> _loadSections() async {
    final studentId = _studentId;
    await _guard('invoices', () async {
      _invoices = await _repo.fetchInvoices(studentId: studentId);
    });
    if (_sectionErrors.containsKey('invoices')) {
      _balance = null;
    } else {
      _balance = OutstandingBalance.fromInvoices(
        studentId: studentId ?? '',
        invoices: _invoices
            .where((i) => studentId == null || i.studentId == studentId)
            .toList(growable: false),
      );
    }
    await Future.wait([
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
      return ScreenStates.loading();
    }
    final studentError = _sectionErrors['students'];
    if (studentError != null && _students.isEmpty) {
      return ScreenStates.error(
        studentError,
        title: 'Could not load fees',
        onRetry: _load,
      );
    }
    if (_students.isEmpty) {
      return ScreenStates.empty(
        title: 'No students linked',
        body: 'No student record is visible to this account yet. '
            'Ask your institution to link a student to this account.',
      );
    }
    return Column(
      children: [
        const PageLargeTitle('Pay'),
        StudentPicker(
          students: _students,
          selectedId: _selectedStudentId,
          onSelected: _selectStudent,
        ),
        _payHeader(),
        TabBar(
          controller: _tabs,
          isScrollable: true,
          tabAlignment: TabAlignment.start,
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

  /// Pay header (CHANGES.md §3.2): the outstanding total as a
  /// Display number with a status chip, from the invoices, never
  /// from the ledger. Hidden while the invoices read has failed:
  /// the balance is unknown then, and the section error below
  /// names the failure with a retry.
  Widget _payHeader() {
    final balance = _balance;
    if (balance == null) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final outstanding = balance.totalOutstanding.minorUnits;
    final overdue = balance.overdue.minorUnits > 0;
    final (label, tone) = outstanding <= 0
        ? ('Paid up', ChipTone.good)
        : overdue
            ? ('Overdue', ChipTone.bad)
            : ('Due', ChipTone.warn);
    final oldest = balance.oldestDueDate;
    final subline = Text(
      balance.invoiceCount == 0
          ? 'No open invoices'
          : '${balance.invoiceCount} open '
                '${balance.invoiceCount == 1 ? 'invoice' : 'invoices'}'
                '${oldest == null ? '' : ' · oldest due ${formatIsoDate(oldest)}'}',
      style: SchoolType.caption.copyWith(color: colors.textTextSecondary),
    );
    final padding = EdgeInsets.fromLTRB(
      SchoolSpacing.lg,
      SchoolSpacing.sm,
      SchoolSpacing.lg,
      SchoolSpacing.sm,
    );
    if (outstanding > 0) {
      // phoneUI §1 "Pay tab": a FEES DUE hero with the amount as
      // the headline and a "Pay now" link to the oldest open invoice.
      Invoice? firstOpen;
      for (final invoice in _invoices) {
        if (invoice.status == 'void' || invoice.status == 'paid') continue;
        if (firstOpen == null ||
            invoice.dueDate.compareTo(firstOpen.dueDate) < 0) {
          firstOpen = invoice;
        }
      }
      final target = firstOpen;
      return Padding(
        padding: padding,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            HeroPromoCard(
              eyebrow: 'Fees due',
              headline: formatIndianRupees(outstanding),
              linkLabel: 'Pay now',
              trailingImage: SchoolIllustrations.image(
                SchoolIllustrations.heroFeeReminder,
                semanticsLabel: 'Fee reminder illustration',
              ),
              onTap: target == null
                  ? null
                  : () => context.push('/fees/invoices/${target.id}'),
            ),
            SizedBox(height: SchoolSpacing.sm),
            Row(
              children: [
                Text(
                  'Outstanding',
                  style: SchoolType.label.copyWith(
                    color: colors.textTextSecondary,
                  ),
                ),
                SizedBox(width: SchoolSpacing.sm),
                StatusChip(label: label, tone: tone),
                SizedBox(width: SchoolSpacing.sm),
                Expanded(child: subline),
              ],
            ),
          ],
        ),
      );
    }
    return Padding(
      padding: padding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            'Outstanding',
            style: SchoolType.label.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
          SizedBox(height: SchoolSpacing.xs),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Text(
                  formatIndianRupees(outstanding),
                  style: SchoolType.display.copyWith(
                    color: colors.textTextPrimary,
                  ),
                ),
              ),
              SizedBox(width: SchoolSpacing.md),
              StatusChip(label: label, tone: tone),
            ],
          ),
          SizedBox(height: SchoolSpacing.xs),
          subline,
        ],
      ),
    );
  }

  Widget _invoiceImage() {
    return SchoolIllustrations.image(
      SchoolIllustrations.fees,
      semanticsLabel: 'Fee invoice illustration',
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
      correlationId: error.correlationId,
      onRetry: _load,
    );
  }

  /// One invoice as a feed card (§3.2): number, outstanding
  /// with the overdue/due state (§3.3 fix 2), a "Pay now" link
  /// while it can take a payment. Tapping pushes the invoice
  /// preview with its bottom sheet through the router, so back
  /// returns to this list.
  Widget _openInvoice(Invoice invoice) {
    final overdue = isFeeOverdue(
      status: invoice.status,
      dueDate: invoice.dueDate,
      outstandingMinorUnits: invoice.outstanding.minorUnits,
    );
    final paidOff =
        invoice.status == 'paid' || invoice.outstanding.minorUnits <= 0;
    final statusLabel = paidOff
        ? 'Paid'
        : overdue
            ? 'Overdue'
            : 'Due ${formatIsoDate(invoice.dueDate)}';
    return FeedCard(
      title: 'Invoice ${invoice.invoiceNumber}',
      subtitle: '${invoice.outstanding.display} · $statusLabel',
      linkLabel: invoice.isPayable ? 'Pay now' : null,
      trailingImage: _invoiceImage(),
      onTap: () async {
        await context.push('/fees/invoices/${invoice.id}');
        await _loadSections();
      },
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
            for (var i = 0; i < items.length; i++) ...[
              _openInvoice(items[i]),
              if (i < items.length - 1)
                SizedBox(height: SchoolSpacing.lg),
            ],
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
                    '${schedule.amount.display} · due ${formatIsoDate(schedule.dueDate)} · '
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
