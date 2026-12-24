import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/format/dates.dart';
import '../../core/models/finance_models.dart';
import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'finance_repository.dart' show RupeeMoney;

const payToday = 'Pay today at the school fees department.';

/// What a family owes, in words. Late money is demanded, and only the
/// late part; money not due yet gets its date. Null when nothing is owed.
///
/// Fees are paid in person: the app never takes the money.
({bool late, String title, String amount, String when, String body})? feeDemand(
  OutstandingBalance balance, {
  DateTime? now,
}) {
  if (balance.totalOutstanding.minorUnits <= 0) return null;
  final due = DateTime.tryParse(balance.oldestDueDate ?? '');
  if (balance.overdue.minorUnits <= 0 || due == null) {
    return (
      late: false,
      title: 'Fees due',
      amount: balance.totalOutstanding.rupees,
      when: due == null ? '' : 'Due ${formatDate(due)}',
      body:
          'Pay at the school fees department'
          '${due == null ? '' : ' by ${formatDate(due)}'}.',
    );
  }
  // Whole days, on the UTC day [OutstandingBalance.fromInvoices] uses.
  final today = (now ?? DateTime.now()).toUtc();
  final days = DateTime.utc(
    today.year,
    today.month,
    today.day,
  ).difference(DateTime.utc(due.year, due.month, due.day)).inDays;
  final when =
      '$days ${days == 1 ? 'day' : 'days'} late, due ${formatDate(due)}';
  return (
    late: true,
    title: 'Fees not paid',
    amount: balance.overdue.rupees,
    when: when,
    body: '$when. $payToday',
  );
}

/// [feeDemand] as a card: solid red once the money is late, a plain card
/// before that. Nothing when nothing is owed.
class FeeNotice extends StatelessWidget {
  const FeeNotice({super.key, required this.balance, this.onTap});

  final OutstandingBalance balance;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final demand = feeDemand(balance);
    if (demand == null) return const SizedBox.shrink();
    final c = schoolColorsOf(context);
    final late = demand.late;
    final ink = late ? c.surfaceSurface : c.textTextPrimary;
    return HomeCard(
      onTap: onTap,
      color: late ? c.statusDanger : null,
      semanticsLabel: '${demand.title}: ${demand.amount}. ${demand.body}',
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  spacing: SchoolSpacing.sm,
                  children: [
                    Icon(
                      late
                          ? CupertinoIcons.exclamationmark_circle_fill
                          : CupertinoIcons.creditcard,
                      size: 20,
                      color: late ? ink : c.brandPrimary,
                    ),
                    Expanded(
                      child: Text(
                        demand.title,
                        style: SchoolType.body.copyWith(
                          fontWeight: FontWeight.w600,
                          color: ink,
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: SchoolSpacing.xs),
                Text(
                  demand.amount,
                  style: SchoolType.display.copyWith(color: ink),
                ),
                const SizedBox(height: SchoolSpacing.xs),
                Text(demand.body, style: SchoolType.body.copyWith(color: ink)),
              ],
            ),
          ),
          if (onTap != null) ...[
            const SizedBox(width: SchoolSpacing.sm),
            Icon(CupertinoIcons.chevron_right, size: 16, color: ink),
          ],
        ],
      ),
    );
  }
}
