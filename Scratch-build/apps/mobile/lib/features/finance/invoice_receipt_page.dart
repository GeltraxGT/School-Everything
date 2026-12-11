import 'package:flutter/material.dart';

import '../../core/errors/api_error.dart';
import '../../core/models/finance_models.dart';
import '../../core/network/api_client.dart';
import '../../core/ui/object_card.dart';
import '../../theme/app_theme.dart';
import '../home/screen_states.dart';
import 'finance_repository.dart';
import 'receipt_detail_page.dart';

/// Receipt lookup by invoice for
/// `/fees/invoices/:invoiceId/receipt`: the receipts recorded
/// against the invoice, newest first. An invoice has no single
/// receipt id, so the lookup lists what exists instead of
/// guessing one. Empty means no payment has been recorded yet.
class InvoiceReceiptPage extends StatefulWidget {
  const InvoiceReceiptPage({
    super.key,
    required this.apiClient,
    required this.invoiceId,
  });

  final ApiClient apiClient;
  final String invoiceId;

  @override
  State<InvoiceReceiptPage> createState() => _InvoiceReceiptPageState();
}

class _InvoiceReceiptPageState extends State<InvoiceReceiptPage> {
  late final FinanceRepository _repo;
  List<Receipt> _receipts = const [];
  ApiError? _error;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _repo = FinanceRepository(apiClient: widget.apiClient);
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final receipts = await _repo.fetchReceipts(
        invoiceId: widget.invoiceId,
      );
      if (!mounted) return;
      setState(() {
        _receipts = receipts;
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

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Receipts for invoice')),
      body: _loading
          ? ScreenStates.loading()
          : _error != null
              ? ScreenStates.error(_error!, onRetry: _load)
              : _receipts.isEmpty
                  ? ScreenStates.empty(
                      title: 'No receipt yet',
                      body:
                          'No payment has been recorded against this invoice yet, so there is no receipt to show.',
                      actionLabel: 'Retry',
                      onAction: _load,
                    )
                  : RefreshIndicator(
                      onRefresh: _load,
                      child: ListView.separated(
                        padding: EdgeInsets.all(SchoolSpacing.lg),
                        itemCount: _receipts.length,
                        separatorBuilder: (_, _) =>
                            SizedBox(height: SchoolSpacing.md),
                        itemBuilder: (context, index) {
                          final receipt = _receipts[index];
                          return ObjectCard(
                            title: 'Receipt ${receipt.receiptNumber}',
                            linkSubtitle: receipt.amount.display,
                            onTap: () => Navigator.of(context).push(
                              MaterialPageRoute(
                                builder: (context) => ReceiptDetailPage(
                                  apiClient: widget.apiClient,
                                  receipt: receipt,
                                ),
                              ),
                            ),
                          );
                        },
                      ),
                    ),
    );
  }
}
