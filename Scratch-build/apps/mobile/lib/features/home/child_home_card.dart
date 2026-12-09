import 'package:flutter/material.dart';

import '../../core/ui/illustrations.dart';
import '../../core/ui/initials_avatar.dart';
import '../../core/ui/object_card.dart';
import '../../theme/app_theme.dart';
import 'child_health.dart';
import 'health_bars.dart';
import 'home_models.dart';

/// One "My Children" card (CHANGES.md §3.2, ref 1).
///
/// An [ObjectCard]: the child's name, the structure subtitle
/// when known ("Grade 8 (8-A)"), the initials avatar on the
/// right (children are never photographed in UI chrome), and
/// the four health bars in the status slot. Tapping the card
/// opens the child detail; tapping a bar opens that bar's
/// screen filtered to the child. Bars with no data render as
/// "Not yet" and the card still renders (§3.3 fix 1).
///
/// [primary] marks the scoped child's card: only it carries the
/// plain bar keys (`attendance`, `results`, `fees`) the gate
/// tests tap; later cards suffix the child id so keys stay
/// unique on a multi-child Home.
class ChildHomeCard extends StatelessWidget {
  const ChildHomeCard({
    super.key,
    required this.health,
    required this.onNavigate,
    this.onOpenChild,
    this.primary = false,
  });

  final ChildHealth health;
  final ValueChanged<String> onNavigate;
  /// Opens the child detail. Null on the detail page itself,
  /// where the card is already showing that child.
  final VoidCallback? onOpenChild;
  final bool primary;

  String _key(String name) =>
      primary ? name : '$name-${health.child.id}';

  String _percent(double? value) =>
      value == null ? 'Not yet' : '${value.toStringAsFixed(1)}%';

  @override
  Widget build(BuildContext context) {
    final child = health.child;
    final childQuery =
        'child=${Uri.encodeComponent(child.id)}';
    final termQuery = health.termName == null
        ? ''
        : '&term=${Uri.encodeComponent(health.termName!)}';
    final feeInvoice = health.feeInvoice;
    final feeOverdue = feeInvoice != null &&
        isFeeOverdue(
          status: feeInvoice.status,
          dueDate: feeInvoice.dueDate,
          outstandingMinorUnits: feeInvoice.outstanding.minorUnits,
        );
    final bars = [
      HealthBarData(
        kind: HealthKind.attendance,
        label: 'Attendance',
        percent: health.attendancePercent,
        valueText: _percent(health.attendancePercent),
        destination: '/learning/attendance?$childQuery$termQuery',
        keyName: _key('attendance'),
      ),
      const HealthBarData(
        kind: HealthKind.homework,
        label: 'Homework',
        valueText: 'Not yet',
        keyName: 'homework',
      ),
      HealthBarData(
        kind: HealthKind.results,
        label: 'Results',
        percent: health.resultsPercent,
        valueText: health.resultsLabel ?? 'Not yet',
        destination: health.termId == null
            ? '/learning/results?$childQuery'
            : '/learning/results/${health.termId}?$childQuery$termQuery',
        keyName: _key('results'),
      ),
      HealthBarData(
        kind: HealthKind.fees,
        label: 'Fees',
        percent: health.feePercent,
        valueText: health.feePercent == null
            ? 'Not yet'
            : feeOverdue
                ? 'Overdue'
                : '${health.feePercent!.toStringAsFixed(0)}% paid',
        destination: feeInvoice == null
            ? '/fees?$childQuery'
            : '/fees/invoices/${feeInvoice.id}',
        keyName: _key('fees'),
      ),
    ];
    return ObjectCard(
      title: child.name,
      linkSubtitle: health.subtitle,
      trailingImage: InitialsAvatar(
        name: child.name,
        image: SchoolIllustrations.avatarImage(child.id),
        size: SchoolSpacing.xxxl + SchoolSpacing.xl,
      ),
      status: HealthBars(bars: bars, onNavigate: onNavigate),
      onTap: onOpenChild,
      semanticsLabel: '${child.name}, child card',
    );
  }
}
