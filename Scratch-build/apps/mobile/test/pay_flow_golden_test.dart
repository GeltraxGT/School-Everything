import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/models/finance_models.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/ui/preview_with_sheet.dart';
import 'package:school_platform/features/finance/invoice_detail_page.dart';
import 'package:school_platform/features/home/upload_document_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient;
import 'finance_pages_widget_test.dart' show studentJson;
import 'finance_repository_test.dart' show invoiceJson, pageOf;
import 'test_client.dart';

/// Goldens for the Pay invoice-preview sheet and the Upload
/// capture-review screen, in lavender and lavenderDark. They
/// assert the rendered layout in each mode; they are not a check
/// of how a screen feels on a real device. Trailing images are
/// plain coloured placeholder boxes until the §6 images unit
/// lands the real renders.

Future<void> _pump(
  WidgetTester tester,
  Widget child,
  SchoolThemeMode mode,
) async {
  tester.view.physicalSize = const Size(780, 1688);
  tester.view.devicePixelRatio = 2.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(theme: schoolThemeDataFor(mode), home: child),
  );
  await tester.pumpAndSettle();
}

String _modeName(SchoolThemeMode mode) =>
    mode == SchoolThemeMode.lavender ? 'lavender' : 'lavender_dark';

void main() {
  group('Pay and Upload goldens', () {
    for (final mode in [
      SchoolThemeMode.lavender,
      SchoolThemeMode.lavenderDark,
    ]) {
      final suffix = _modeName(mode);
      testWidgets('invoice preview sheet, $suffix', (tester) async {
        final handlers = <String, http.Response Function(Uri)>{
          '/api/v1/finance/invoices/inv-1': (_) =>
              jsonResponse({...invoiceJson(), 'due_date': '2099-01-10'}, 200),
          '/api/v1/students': (_) => jsonResponse(pageOf([studentJson()]), 200),
          '/api/v1/finance/fee-plans': (_) => jsonResponse(pageOf([]), 200),
        };
        final api = ApiClient(
          baseUrl: Uri.parse('http://localhost:8080'),
          httpClient: LenientFakeClient(handlers),
          maxAttempts: 1,
        );
        api.csrfToken = 'csrf-1';
        await _pump(
          tester,
          InvoiceDetailPage(
            apiClient: api,
            invoice: Invoice.fromJson(invoiceJson()),
            receiptEmail: 'riya@example.school',
          ),
          mode,
        );
        await expectLater(
          find.byType(PreviewWithSheet),
          matchesGoldenFile('goldens/pay_invoice_preview_$suffix.png'),
        );
      });

      testWidgets('upload capture review, $suffix', (tester) async {
        await _pump(tester, const UploadDocumentPage(), mode);
        await tester.tap(find.text('+ Add page'));
        await tester.pumpAndSettle();
        await expectLater(
          find.byType(UploadDocumentPage),
          matchesGoldenFile('goldens/upload_capture_review_$suffix.png'),
        );
      });
    }
  });
}
