import '../../core/format/dates.dart';
import 'dart:async';

import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/components/list_row.dart';
import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/preview_with_sheet.dart';
import '../../core/ui/settings_row.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'finance_repository.dart';

/// Parses a typed amount into integer minor units without float
/// arithmetic: the text before the point is whole units, the
/// text after it (at most two digits) is minor units. Returns
/// null for anything that is not a positive amount with at most
/// two decimal places.
Money? parseMoney(String text, String currency) {
  final cleaned = text.trim().replaceAll(',', '');
  if (cleaned.isEmpty) return null;
  final parts = cleaned.split('.');
  if (parts.length > 2) return null;
  final whole = int.tryParse(parts[0]);
  if (whole == null || whole < 0) return null;
  var minor = whole * 100;
  if (parts.length == 2) {
    final fraction = parts[1];
    if (fraction.isEmpty || fraction.length > 2) return null;
    final fractionValue = int.tryParse(fraction);
    if (fractionValue == null) return null;
    minor += fractionValue * (fraction.length == 1 ? 10 : 1);
  }
  if (minor <= 0) return null;
  return Money(minor, currency);
}

/// Payment methods the pay screen records, in the order the
/// picker offers them. The method travels with the Pay button as
/// a query parameter; the pay screen still lets the payer change
/// it before anything is recorded.
const _methods = [
  'upi',
  'cash',
  'bank_transfer',
  'cheque',
  'card',
  'gateway',
];

String _methodLabel(String method) => switch (method) {
  'upi' => 'UPI',
  'cash' => 'Cash',
  'bank_transfer' => 'Bank transfer',
  'cheque' => 'Cheque',
  'card' => 'Card',
  'gateway' => 'Gateway',
  _ => method,
};

/// Invoice preview with its bottom sheet (CHANGES.md §3.2, ref 5):
/// the invoice as a paper card on the tint, with a draggable white
/// sheet of settings rows (Student, Instalment stepper, Pay with,
/// Receipt email) and the full-width Pay button. The button opens
/// the pay screen with the chosen method and the instalment
/// amount prefilled; the pay screen is still the one place a
/// payment is recorded, with its idempotency key. No card data is
/// ever collected; a gateway payment carries only its reference.
///
/// The student name and the instalment count are best-effort
/// enrichment on the same reads the Fees page already makes: a
/// failed read leaves the row without a name, or the stepper at
/// one instalment, instead of failing the preview. The receipt
/// email is the signed-in user's address, display only: no
/// endpoint changes where a receipt goes.
class InvoiceDetailPage extends StatefulWidget {
  const InvoiceDetailPage({
    super.key,
    required this.apiClient,
    required this.invoice,
    this.receiptEmail,
  });

  final ApiClient apiClient;
  final Invoice invoice;

  /// The payer's email, shown on the Receipt email row. Null
  /// renders the row without a value.
  final String? receiptEmail;

  @override
  State<InvoiceDetailPage> createState() => _InvoiceDetailPageState();
}

class _InvoiceDetailPageState extends State<InvoiceDetailPage> {
  late final FinanceRepository _repo;
  late final AcademicRepository _academics;
  late Invoice _invoice;
  bool _loading = true;
  ApiError? _error;
  String? _studentName;
  int? _instalmentCount;
  int _instalment = 1;
  String _method = 'upi';

  @override
  void initState() {
    super.initState();
    _repo = FinanceRepository(apiClient: widget.apiClient);
    _academics = AcademicRepository(apiClient: widget.apiClient);
    _invoice = widget.invoice;
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final fresh = await _repo.fetchInvoice(widget.invoice.id);
      if (!mounted) return;
      setState(() {
        _invoice = fresh;
        _loading = false;
      });
      unawaited(_loadEnrichment());
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  /// Student name and instalment count, best-effort. A 403 (the
  /// parent preset holds no `finance.fee.read`, so the plans read
  /// fails for a parent) or any other failure leaves the field
  /// unset instead of failing the preview.
  Future<void> _loadEnrichment() async {
    try {
      final students = await _academics.fetchMyStudents();
      final match = students
          .where((s) => s.id == _invoice.studentId)
          .firstOrNull;
      if (mounted && match != null) {
        setState(() => _studentName = match.displayName);
      }
    } catch (_) {
      // No name: the Student row renders without one.
    }
    try {
      final planId = _invoice.feePlanId;
      if (planId != null) {
        final plans = await _repo.fetchFeePlans();
        final plan = plans.where((p) => p.id == planId).firstOrNull;
        if (mounted && plan != null) {
          setState(() => _instalmentCount = plan.instalmentCount);
        }
      }
    } catch (_) {
      // No plan: the stepper stays at one instalment.
    }
  }

  /// The amount the Pay button prefills: the outstanding split
  /// across the plan's instalments, one share per selected
  /// instalment, capped at the outstanding. With no plan known,
  /// the whole outstanding. The pay screen still lets the payer
  /// edit the amount before anything is recorded.
  int _payAmountMinor() {
    final outstanding = _invoice.outstanding.minorUnits;
    final count = _instalmentCount;
    if (count == null || count <= 1 || _instalment <= 1) {
      return outstanding;
    }
    final share = (outstanding * _instalment / count).round();
    return share.clamp(1, outstanding);
  }

  Future<void> _pickMethod() async {
    final colors = schoolColorsOf(context);
    final picked = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: colors.surfaceSurface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(
          top: Radius.circular(SchoolRadius.sheet),
        ),
      ),
      builder: (sheetContext) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SizedBox(height: SchoolSpacing.sm),
            Center(
              child: Container(
                width: SchoolSpacing.xxxl,
                height: SchoolSpacing.xs,
                decoration: BoxDecoration(
                  color: colors.surfaceChip,
                  borderRadius: BorderRadius.circular(SchoolRadius.pill),
                ),
              ),
            ),
            Padding(
              padding: EdgeInsets.fromLTRB(
                SchoolSpacing.lg,
                SchoolSpacing.sm,
                SchoolSpacing.lg,
                SchoolSpacing.sm,
              ),
              child: Text('Pay with', style: SchoolType.title),
            ),
            for (final method in _methods)
              ListTile(
                title: Text(_methodLabel(method)),
                trailing: method == _method
                    ? Icon(CupertinoIcons.checkmark, color: colors.brandPrimary)
                    : null,
                onTap: () => Navigator.of(sheetContext).pop(method),
              ),
            SizedBox(height: SchoolSpacing.sm),
          ],
        ),
      ),
    );
    if (picked != null && mounted) {
      setState(() => _method = picked);
    }
  }

  void _pay() {
    context.go(
      '/fees/invoices/${_invoice.id}/pay'
      '?method=$_method&amount_minor=${_payAmountMinor()}',
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return Scaffold(
        appBar: AppBar(title: Text('Invoice ${_invoice.invoiceNumber}')),
        body: ScreenStates.loading(),
      );
    }
    if (_error != null) {
      return Scaffold(
        appBar: AppBar(title: Text('Invoice ${_invoice.invoiceNumber}')),
        body: ScreenStates.error(
          _error!,
          title: 'Could not load invoice',
          onRetry: _load,
        ),
      );
    }
    final colors = schoolColorsOf(context);
    final count = _instalmentCount;
    return Scaffold(
      backgroundColor: colors.surfaceBg,
      body: PreviewWithSheet(
        preview: ListView(
          // Clear the safe area plus the floating back / Done row.
          padding: EdgeInsets.fromLTRB(
            SchoolSpacing.lg,
            MediaQuery.paddingOf(context).top +
                SchoolSpacing.xxxl +
                SchoolSpacing.xl,
            SchoolSpacing.lg,
            SchoolSpacing.xxxl * 3,
          ),
          children: [_paperInvoice(context)],
        ),
        title: 'Invoice ${_invoice.invoiceNumber}',
        primaryLabel:
            'Pay ${formatIndianRupees(_payAmountMinor())}',
        onPrimary: _invoice.isPayable ? _pay : null,
        onBack: () => context.pop(),
        onDone: () => context.pop(),
        sheetContent: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SettingsRow(
              label: 'Student',
              value: _studentName,
              onTap: _studentName == null
                  ? null
                  : () => context.push('/students/${_invoice.studentId}'),
            ),
            SettingsRow(
              label: 'Amount',
              value: formatIndianRupees(_payAmountMinor()),
            ),
            SettingsRow(
              label: 'Instalment',
              stepperValue: _instalment,
              onDecrement: _instalment > 1
                  ? () => setState(() => _instalment -= 1)
                  : null,
              onIncrement:
                  count != null && _instalment < count
                  ? () => setState(() => _instalment += 1)
                  : null,
            ),
            SettingsRow(
              label: 'Pay with',
              value: _methodLabel(_method),
              onTap: _pickMethod,
            ),
            SettingsRow(
              label: 'Receipt email',
              value: widget.receiptEmail,
            ),
            if (!_invoice.isPayable) ...[
              SizedBox(height: SchoolSpacing.md),
              Text(
                'This invoice is ${_invoice.status} and cannot take '
                'a payment.',
                style: SchoolType.body.copyWith(
                  color: colors.textTextSecondary,
                ),
              ),
            ],
            SizedBox(height: SchoolSpacing.md),
            TextButton.icon(
              onPressed: () => context.go(
                '/fees/invoices/${_invoice.id}/receipt',
              ),
              icon: const Icon(CupertinoIcons.doc_text),
              label: const Text('View receipts'),
            ),
          ],
        ),
      ),
    );
  }

  /// The invoice as a paper card: number and status, lines, then
  /// total, paid, outstanding, and due date.
  Widget _paperInvoice(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Material(
      color: colors.surfaceSurface,
      elevation: SchoolElevation.row,
      borderRadius: BorderRadius.circular(SchoolRadius.card),
      child: Padding(
        padding: EdgeInsets.all(SchoolSpacing.lg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    'Invoice ${_invoice.invoiceNumber}',
                    style: SchoolType.title.copyWith(
                      color: colors.textTextPrimary,
                    ),
                  ),
                ),
                StatusChip(
                  label: _invoice.status,
                  tone: toneForStatus(_invoice.status),
                ),
              ],
            ),
            SizedBox(height: SchoolSpacing.md),
            if (_invoice.lines.isEmpty)
              Text(
                'This invoice has no lines.',
                style: SchoolType.body.copyWith(
                  color: colors.textTextSecondary,
                ),
              )
            else
              for (final line in _invoice.lines)
                Padding(
                  padding: EdgeInsets.only(bottom: SchoolSpacing.sm),
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          line.description,
                          style: SchoolType.body.copyWith(
                            color: colors.textTextPrimary,
                          ),
                        ),
                      ),
                      Text(
                        line.amount.display,
                        style: SchoolType.body.copyWith(
                          color: colors.textTextPrimary,
                        ),
                      ),
                    ],
                  ),
                ),
            SizedBox(height: SchoolSpacing.sm),
            Divider(color: colors.surfaceDivider),
            DetailRow(label: 'Total', value: _invoice.total.display),
            DetailRow(label: 'Paid', value: _invoice.paid.display),
            DetailRow(
              label: 'Outstanding',
              value: _invoice.outstanding.display,
            ),
            DetailRow(label: 'Due date', value: formatIsoDate(_invoice.dueDate)),
            if (_invoice.issuedAt != null)
              DetailRow(
                label: 'Issued',
                value: shortDate(_invoice.issuedAt!),
              ),
          ],
        ),
      ),
    );
  }
}
