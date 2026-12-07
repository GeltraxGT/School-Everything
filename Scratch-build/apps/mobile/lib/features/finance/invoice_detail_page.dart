import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:uuid/uuid.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import '../home/section_placeholder.dart';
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

/// Invoice detail (openapi v0.5.0-phase5): lines, paid versus
/// outstanding, status, and the payment status of the invoice.
///
/// Recording a payment is a money write: the page generates one
/// idempotency key for the attempt and keeps it in state, so a
/// retry after a failure reuses the same key and the server
/// returns the original payment instead of recording a second
/// one. A failed attempt records nothing, and an offline attempt
/// is an honest error in a SnackBar: money writes are never
/// queued where the user cannot see them. No card data is ever
/// collected; a gateway payment carries only its reference.
class InvoiceDetailPage extends StatefulWidget {
  const InvoiceDetailPage({
    super.key,
    required this.apiClient,
    required this.invoice,
  });

  final ApiClient apiClient;
  final Invoice invoice;

  @override
  State<InvoiceDetailPage> createState() => _InvoiceDetailPageState();
}

class _InvoiceDetailPageState extends State<InvoiceDetailPage> {
  late final FinanceRepository _repo;
  late Invoice _invoice;
  bool _loading = true;
  ApiError? _error;
  bool _submitting = false;

  /// The idempotency key for the in-flight payment attempt.
  /// Generated once per attempt, reused on retry, cleared on
  /// success so the next payment gets a fresh key.
  String? _paymentIdempotencyKey;

  @override
  void initState() {
    super.initState();
    _repo = FinanceRepository(apiClient: widget.apiClient);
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
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _error = e;
        _loading = false;
      });
    } on TransportException catch (e) {
      if (!mounted) return;
      setState(() {
        _error = ApiError(
          code: 'platform.offline',
          module: 'platform',
          message: e.message,
        );
        _loading = false;
      });
    }
  }

  void _showErrorSnack(Object e) {
    final message = e is ApiError ? e.message : e.toString();
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _showRecordPaymentDialog() async {
    final amountController = TextEditingController();
    String method = 'cash';
    final referenceController = TextEditingController();
    const methods = [
      'cash',
      'bank_transfer',
      'upi',
      'cheque',
      'card',
      'gateway',
    ];
    final submitted = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Record a payment'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: amountController,
                decoration: InputDecoration(
                  labelText: 'Amount (${_invoice.currency})',
                  helperText: 'For example 8500.50. No card details here.',
                ),
                keyboardType: const TextInputType.numberWithOptions(
                  decimal: true,
                ),
              ),
              DropdownButtonFormField<String>(
                initialValue: method,
                decoration: const InputDecoration(labelText: 'Method'),
                items: [
                  for (final m in methods)
                    DropdownMenuItem(value: m, child: Text(m)),
                ],
                onChanged: (v) {
                  if (v != null) setDialogState(() => method = v);
                },
              ),
              if (method == 'gateway')
                TextField(
                  controller: referenceController,
                  decoration: const InputDecoration(
                    labelText: 'Gateway reference (optional)',
                    helperText: 'A gateway reference only, never card data.',
                  ),
                ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              child: const Text('Record payment'),
            ),
          ],
        ),
      ),
    );
    if (submitted != true) return;
    final amount = parseMoney(amountController.text, _invoice.currency);
    if (amount == null) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.validation',
          module: 'platform',
          message: 'Enter a positive amount with at most two decimal places.',
        ),
      );
      return;
    }
    if (amount.minorUnits > _invoice.outstanding.minorUnits) {
      _showErrorSnack(
        const ApiError(
          code: 'platform.validation',
          module: 'platform',
          message: 'The payment is larger than the outstanding amount.',
        ),
      );
      return;
    }
    _paymentIdempotencyKey ??= const Uuid().v4();
    setState(() => _submitting = true);
    try {
      final payment = await _repo.recordPayment(
        invoiceId: _invoice.id,
        studentId: _invoice.studentId,
        amount: amount,
        method: method,
        gatewayReference: referenceController.text.trim().isEmpty
            ? null
            : referenceController.text.trim(),
        idempotencyKey: _paymentIdempotencyKey,
      );
      _paymentIdempotencyKey = null;
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            'Payment recorded: ${payment.amount.display}'
            '${payment.receiptId == null ? '' : ' — receipt issued'}.',
          ),
        ),
      );
      await _load();
    } on ApiError catch (e) {
      _showErrorSnack(e);
    } on TransportException catch (e) {
      _showErrorSnack(e);
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('Invoice ${_invoice.invoiceNumber}')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? SectionPlaceholder(
                  title: 'Could not load invoice',
                  body: _error!.message,
                  state: _error!.code == 'platform.offline'
                      ? SectionState.offline
                      : SectionState.error,
                  onRetry: _load,
                )
              : RefreshIndicator(
                  onRefresh: _load,
                  child: ListView(
                    padding: const EdgeInsets.all(16),
                    children: [
                      Card(
                        child: Padding(
                          padding: const EdgeInsets.all(16),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                children: [
                                  Expanded(
                                    child: Text(
                                      'Invoice ${_invoice.invoiceNumber}',
                                      style: Theme.of(
                                        context,
                                      ).textTheme.titleMedium,
                                    ),
                                  ),
                                  StatusChip(
                                    label: _invoice.status,
                                    tone: toneForStatus(_invoice.status),
                                  ),
                                ],
                              ),
                              const SizedBox(height: 8),
                              DetailRow(
                                label: 'Total',
                                value: _invoice.total.display,
                              ),
                              DetailRow(
                                label: 'Paid',
                                value: _invoice.paid.display,
                              ),
                              DetailRow(
                                label: 'Outstanding',
                                value: _invoice.outstanding.display,
                              ),
                              DetailRow(
                                label: 'Due date',
                                value: _invoice.dueDate,
                              ),
                              if (_invoice.issuedAt != null)
                                DetailRow(
                                  label: 'Issued',
                                  value: shortDate(_invoice.issuedAt!),
                                ),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(height: 16),
                      Text(
                        'Lines',
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: 8),
                      if (_invoice.lines.isEmpty)
                        const Text('This invoice has no lines.')
                      else
                        for (final line in _invoice.lines)
                          Card(
                            child: ListTile(
                              title: Text(line.description),
                              subtitle: Text(line.sourceType),
                              trailing: Text(line.amount.display),
                            ),
                          ),
                      const SizedBox(height: 16),
                      if (_invoice.isPayable) ...[
                        FilledButton.icon(
                          onPressed: () => context.go(
                            '/fees/invoices/${_invoice.id}/pay',
                          ),
                          icon: const Icon(Icons.payments_outlined),
                          label: const Text('Pay this invoice'),
                        ),
                        const SizedBox(height: 8),
                        OutlinedButton.icon(
                          onPressed: _submitting
                              ? null
                              : _showRecordPaymentDialog,
                          icon: const Icon(Icons.receipt_long_outlined),
                          label: const Text('Record a payment'),
                        ),
                        const SizedBox(height: 8),
                        TextButton.icon(
                          onPressed: () => context.go(
                            '/fees/invoices/${_invoice.id}/receipt',
                          ),
                          icon: const Icon(Icons.receipt_outlined),
                          label: const Text('View receipts'),
                        ),
                      ]
                      else
                        Text(
                          'This invoice is ${_invoice.status} and cannot '
                          'take a payment.',
                        ),
                    ],
                  ),
                ),
    );
  }
}
