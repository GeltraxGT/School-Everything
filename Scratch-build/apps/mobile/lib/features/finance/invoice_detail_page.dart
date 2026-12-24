import '../../core/format/dates.dart';
import 'dart:async';

import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/preview_with_sheet.dart';
import '../../core/ui/settings_row.dart';
import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'fee_notice.dart';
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

/// Invoice preview with its bottom sheet (CHANGES.md §3.2, ref 5):
/// the invoice as a paper card on the tint, with a draggable white
/// sheet saying where to pay the rest. Fees are paid at the school,
/// so nothing here takes money.
///
/// The student name is best-effort: a failed read leaves the row
/// without a name instead of failing the preview. The receipt email
/// is the signed-in user's address, display only.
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

  /// Student name, best-effort.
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
  }

  // The number is on the paper invoice below.
  PreferredSizeWidget _appBar() => AppBar(
    leading: BackButton(onPressed: () => context.pop()),
    title: const Text('Invoice'),
  );

  @override
  Widget build(BuildContext context) {
    if (_loading) {
      return Scaffold(appBar: _appBar(), body: ScreenStates.loading());
    }
    if (_error != null) {
      return Scaffold(
        appBar: _appBar(),
        body: ScreenStates.error(
          _error!,
          title: 'Could not load invoice',
          onRetry: _load,
        ),
      );
    }
    final colors = schoolColorsOf(context);
    return Scaffold(
      backgroundColor: colors.skyCanvas,
      appBar: _appBar(),
      body: PreviewWithSheet(
        preview: ListView(
          padding: const EdgeInsets.fromLTRB(
            SchoolSpacing.lg,
            SchoolSpacing.lg,
            SchoolSpacing.lg,
            SchoolSpacing.xxxl * 3,
          ),
          children: [_paperInvoice(context)],
        ),
        sheetContent: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (_invoice.isPayable) ...[
              FeeNotice(
                balance: OutstandingBalance.fromInvoices(
                  studentId: _invoice.studentId,
                  invoices: [_invoice],
                ),
              ),
              SizedBox(height: SchoolSpacing.md),
            ],
            SettingsRow(
              label: 'Student',
              value: _studentName,
              onTap: _studentName == null
                  ? null
                  : () => context.push('/students/${_invoice.studentId}'),
            ),
            SettingsRow(label: 'Receipt email', value: widget.receiptEmail),
            if (!_invoice.isPayable) ...[
              SizedBox(height: SchoolSpacing.md),
              Text(
                'This invoice is ${humanizeStatus(_invoice.status).toLowerCase()} and cannot take '
                'a payment.',
                style: SchoolType.body.copyWith(
                  color: colors.textTextSecondary,
                ),
              ),
            ],
            SizedBox(height: SchoolSpacing.md),
            TextButton.icon(
              onPressed: () =>
                  context.push('/fees/invoices/${_invoice.id}/receipt'),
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
    return Container(
      decoration: BoxDecoration(
        color: colors.surfaceSurface,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        border: skyEdge(context),
      ),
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
                        line.amount.rupees,
                        style: SchoolType.body.copyWith(
                          color: colors.textTextPrimary,
                        ),
                      ),
                    ],
                  ),
                ),
            SizedBox(height: SchoolSpacing.sm),
            Divider(color: colors.surfaceDivider),
            DetailRow(label: 'Total', value: _invoice.total.rupees),
            DetailRow(label: 'Paid', value: _invoice.paid.rupees),
            DetailRow(label: 'Outstanding', value: _invoice.outstanding.rupees),
            DetailRow(
              label: 'Due date',
              value: formatIsoDate(_invoice.dueDate),
            ),
            if (_invoice.issuedAt != null)
              DetailRow(label: 'Issued', value: shortDate(_invoice.issuedAt!)),
          ],
        ),
      ),
    );
  }
}
