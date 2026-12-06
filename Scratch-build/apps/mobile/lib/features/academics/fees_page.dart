import 'package:flutter/material.dart';

import '../home/section_placeholder.dart';

/// Fees status — NOT WIRED.
///
/// There is no working fees endpoint to build against:
/// `GET /api/v1/finance/invoices` exists in openapi v0.3.0-phase3
/// only as a planned stub that returns 501
/// `platform.not_implemented` (ADR-013). The finance domain —
/// invoices and payments on the single fee ledger — has not landed
/// server-side yet. This screen says so instead of showing
/// invented balances, and it must be replaced with a real list the
/// moment the finance endpoints land.
class FeesPage extends StatelessWidget {
  const FeesPage({super.key});

  @override
  Widget build(BuildContext context) {
    return const SectionPlaceholder(
      title: 'Fees are not available yet',
      body: 'Fee status needs the finance endpoints '
          '(GET /api/v1/finance/invoices), which the server reports '
          'as planned but not implemented (501 platform.not_implemented). '
          'No balance shown here is real — this screen will be wired '
          'once the finance domain lands.',
      state: SectionState.notImplemented,
    );
  }
}
