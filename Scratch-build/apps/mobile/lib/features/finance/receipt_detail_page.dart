import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/object_card.dart';
import '../../theme/app_theme.dart';
import '../campus/campus_widgets.dart';
import '../home/screen_states.dart';
import 'finance_repository.dart';
import 'invoice_detail_page.dart';

/// Receipt detail (openapi v0.5.0-phase5): the receipt number from
/// the monotonic per-tenant counter, the amount, the payment it
/// covers, and the invoice it settles. The invoice opens in its
/// own detail page, which shows lines and payment status.
class ReceiptDetailPage extends StatefulWidget {
  const ReceiptDetailPage({
    super.key,
    required this.apiClient,
    required this.receipt,
  });

  final ApiClient apiClient;
  final Receipt receipt;

  @override
  State<ReceiptDetailPage> createState() => _ReceiptDetailPageState();
}

class _ReceiptDetailPageState extends State<ReceiptDetailPage> {
  late final FinanceRepository _repo;
  late Receipt _receipt;
  Invoice? _invoice;
  bool _loading = true;
  ApiError? _error;

  @override
  void initState() {
    super.initState();
    _repo = FinanceRepository(apiClient: widget.apiClient);
    _receipt = widget.receipt;
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final fresh = await _repo.fetchReceipt(widget.receipt.id);
      Invoice? invoice;
      try {
        invoice = await _repo.fetchInvoice(fresh.invoiceId);
      } on ApiError {
        invoice = null;
      } on TransportException {
        invoice = null;
      }
      if (!mounted) return;
      setState(() {
        _receipt = fresh;
        _invoice = invoice;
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

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('Receipt ${_receipt.receiptNumber}')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(
                  _error!,
                  title: 'Could not load receipt',
                  onRetry: _load,
                )
              : RefreshIndicator(
                  onRefresh: _load,
                  child: ListView(
                    padding: EdgeInsets.all(SchoolSpacing.lg),
                    children: [
                      ObjectCard(
                        title: 'Receipt ${_receipt.receiptNumber}',
                        status: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            DetailRow(
                              label: 'Amount',
                              value: _receipt.amount.display,
                            ),
                            DetailRow(
                              label: 'Issued',
                              value: shortDateTime(_receipt.issuedAt),
                            ),
                            DetailRow(
                              label: 'Payment',
                              value: _receipt.paymentId,
                            ),
                            DetailRow(
                              label: 'Invoice',
                              value: _invoice == null
                                  ? _receipt.invoiceId
                                  : 'Invoice ${_invoice!.invoiceNumber}',
                            ),
                          ],
                        ),
                      ),
                      if (_invoice != null) ...[
                        SizedBox(height: SchoolSpacing.lg),
                        FilledButton(
                          style: FilledButton.styleFrom(
                            minimumSize: Size.fromHeight(
                              SchoolSpacing.xxxl + SchoolSpacing.xs,
                            ),
                            shape: const StadiumBorder(),
                          ),
                          onPressed: () => Navigator.of(context).push(
                            MaterialPageRoute(
                              builder: (context) => InvoiceDetailPage(
                                apiClient: widget.apiClient,
                                invoice: _invoice!,
                              ),
                            ),
                          ),
                          child: const Text('Open invoice'),
                        ),
                      ],
                    ],
                  ),
                ),
    );
  }
}
