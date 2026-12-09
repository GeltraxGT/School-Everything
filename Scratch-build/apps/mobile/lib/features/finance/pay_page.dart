import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:uuid/uuid.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'finance_repository.dart';
import 'invoice_detail_page.dart';

/// Dedicated pay screen for `/fees/invoices/:invoiceId/pay`:
/// invoice summary, amount and method, then record the payment.
/// The flow is invoice detail, pay, receipt, end to end.
///
/// The invoice preview sheet may prefill the amount and the
/// method ([initialAmount], [initialMethod]); both stay editable
/// here, and nothing is recorded until the payer taps Pay.
/// Idempotency: one key is generated for the attempt and kept in
/// state, so a retry after a failure reuses the same key and the
/// server returns the original payment instead of recording a
/// second one. A failed attempt records nothing, and an offline
/// attempt is an honest error: money writes are never queued.
/// No card data is ever collected; a gateway payment carries only
/// its reference.
class PayPage extends StatefulWidget {
  const PayPage({
    super.key,
    required this.apiClient,
    required this.invoiceId,
    this.initialAmount,
    this.initialMethod,
  });

  final ApiClient apiClient;
  final String invoiceId;

  /// Amount the preview sheet prefilled, in integer minor units.
  /// Null leaves the field empty.
  final Money? initialAmount;

  /// Method the preview sheet preselected. Unknown values fall
  /// back to the default method.
  final String? initialMethod;

  @override
  State<PayPage> createState() => _PayPageState();
}

class _PayPageState extends State<PayPage> {
  late final FinanceRepository _repo;
  Invoice? _invoice;
  ApiError? _error;
  bool _loading = true;
  bool _submitting = false;
  String? _paymentError;
  String? _paymentIdempotencyKey;
  Payment? _payment;

  final _amountController = TextEditingController();
  final _referenceController = TextEditingController();
  String _method = 'cash';

  static const _methods = [
    'cash',
    'bank_transfer',
    'upi',
    'cheque',
    'card',
    'gateway',
  ];

  @override
  void initState() {
    super.initState();
    _repo = FinanceRepository(apiClient: widget.apiClient);
    if (widget.initialMethod != null &&
        _methods.contains(widget.initialMethod)) {
      _method = widget.initialMethod!;
    }
    final prefill = widget.initialAmount;
    if (prefill != null && prefill.minorUnits > 0) {
      _amountController.text =
          '${prefill.minorUnits ~/ 100}.${(prefill.minorUnits % 100).toString().padLeft(2, '0')}';
    }
    _load();
  }

  @override
  void dispose() {
    _amountController.dispose();
    _referenceController.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final invoice = await _repo.fetchInvoice(widget.invoiceId);
      if (!mounted) return;
      setState(() {
        _invoice = invoice;
        _loading = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _error = toApiError(e);
        _loading = false;
      });
    }
  }

  Future<void> _pay() async {
    final invoice = _invoice;
    if (invoice == null || _submitting) return;
    final amount = parseMoney(_amountController.text, invoice.currency);
    if (amount == null) {
      setState(
        () => _paymentError =
            'Enter a positive amount with at most two decimal places.',
      );
      return;
    }
    if (amount.minorUnits > invoice.outstanding.minorUnits) {
      setState(
        () => _paymentError =
            'The payment is larger than the outstanding amount.',
      );
      return;
    }
    _paymentIdempotencyKey ??= const Uuid().v4();
    setState(() {
      _submitting = true;
      _paymentError = null;
    });
    try {
      final payment = await _repo.recordPayment(
        invoiceId: invoice.id,
        studentId: invoice.studentId,
        amount: amount,
        method: _method,
        gatewayReference: _referenceController.text.trim().isEmpty
            ? null
            : _referenceController.text.trim(),
        idempotencyKey: _paymentIdempotencyKey,
      );
      _paymentIdempotencyKey = null;
      if (!mounted) return;
      setState(() {
        _payment = payment;
        _submitting = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _paymentError = toApiError(e).message;
        _submitting = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final invoice = _invoice;
    return Scaffold(
      appBar: AppBar(title: const Text('Pay invoice')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : invoice == null
                  ? ScreenStates.empty(
                      title: 'Invoice not found',
                      body: 'This invoice is not available.',
                    )
                  : _payment != null
                      ? _success(context)
                      : ListView(
                          padding: const EdgeInsets.all(16),
                          children: [
                            Card(
                              child: Padding(
                                padding: const EdgeInsets.all(16),
                                child: Column(
                                  crossAxisAlignment:
                                      CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      'Invoice ${invoice.invoiceNumber}',
                                      style: Theme.of(
                                        context,
                                      ).textTheme.titleMedium,
                                    ),
                                    const SizedBox(height: 8),
                                    DetailRow(
                                      label: 'Outstanding',
                                      value: invoice.outstanding.display,
                                    ),
                                    DetailRow(
                                      label: 'Total',
                                      value: invoice.total.display,
                                    ),
                                    DetailRow(
                                      label: 'Due date',
                                      value: invoice.dueDate,
                                    ),
                                  ],
                                ),
                              ),
                            ),
                            const SizedBox(height: 16),
                            if (!invoice.isPayable)
                              Text(
                                'This invoice is ${invoice.status} and cannot take a payment.',
                              )
                            else ...[
                              TextField(
                                controller: _amountController,
                                decoration: InputDecoration(
                                  labelText:
                                      'Amount (${invoice.currency})',
                                  helperText:
                                      'For example 8500.50. No card details here.',
                                  border: const OutlineInputBorder(),
                                ),
                                keyboardType:
                                    const TextInputType.numberWithOptions(
                                  decimal: true,
                                ),
                              ),
                              const SizedBox(height: 12),
                              DropdownButtonFormField<String>(
                                initialValue: _method,
                                decoration: const InputDecoration(
                                  labelText: 'Method',
                                  border: OutlineInputBorder(),
                                ),
                                items: [
                                  for (final m in _methods)
                                    DropdownMenuItem(
                                      value: m,
                                      child: Text(m),
                                    ),
                                ],
                                onChanged: (v) {
                                  if (v != null) {
                                    setState(() => _method = v);
                                  }
                                },
                              ),
                              if (_method == 'gateway') ...[
                                const SizedBox(height: 12),
                                TextField(
                                  controller: _referenceController,
                                  decoration: const InputDecoration(
                                    labelText:
                                        'Gateway reference (optional)',
                                    helperText:
                                        'A gateway reference only, never card data.',
                                    border: OutlineInputBorder(),
                                  ),
                                ),
                              ],
                              if (_paymentError != null) ...[
                                const SizedBox(height: 12),
                                Text(
                                  _paymentError!,
                                  style: TextStyle(
                                    color: Theme.of(
                                      context,
                                    ).colorScheme.error,
                                  ),
                                ),
                              ],
                              const SizedBox(height: 16),
                              FilledButton.icon(
                                onPressed:
                                    _submitting ? null : _pay,
                                icon: const Icon(
                                  Icons.payments_outlined,
                                ),
                                label: Text(
                                  _submitting
                                      ? 'Recording payment…'
                                      : 'Pay ${invoice.outstanding.display}',
                                ),
                              ),
                            ],
                          ],
                        ),
    );
  }

  Widget _success(BuildContext context) {
    final payment = _payment!;
    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Payment recorded',
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: 8),
                DetailRow(
                  label: 'Amount',
                  value: payment.amount.display,
                ),
                DetailRow(label: 'Method', value: payment.method),
                if (payment.receiptId != null)
                  DetailRow(
                    label: 'Receipt',
                    value: payment.receiptId!,
                  ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 16),
        FilledButton(
          onPressed: () => context.go(
            '/fees/invoices/${widget.invoiceId}/receipt',
          ),
          child: const Text('View receipt'),
        ),
        const SizedBox(height: 8),
        TextButton(
          onPressed: () => context.go('/fees'),
          child: const Text('Back to fees'),
        ),
      ],
    );
  }
}
