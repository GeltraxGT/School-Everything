import 'package:flutter/material.dart';

import '../../core/components/list_row.dart' show formatIndianRupees;
import '../../core/ui/illustrations.dart';
import '../../core/ui/initials_avatar.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/object_card.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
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
/// screen filtered to the child. Metrics with no data are not
/// drawn, and the card still renders (§3.3 fix 1). The card ends
/// with at most one action pill: an overdue fee first, then
/// attendance below 75%.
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

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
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
    final feeDestination = feeInvoice == null
        ? '/fees?$childQuery'
        : '/fees/invoices/${feeInvoice.id}';
    final feePercent = health.feePercent;
    final outstanding = feeInvoice == null
        ? null
        : formatIndianRupees(feeInvoice.outstanding.minorUnits);
    final attendanceDestination = '/learning/attendance?$childQuery$termQuery';
    // Only metrics with data are passed on; HealthBars drops nulls.
    final bars = [
      HealthBarData(
        kind: HealthKind.attendance,
        label: 'Attendance',
        percent: health.attendancePercent,
        valueText: health.attendancePercent == null
            ? ''
            : '${health.attendancePercent!.toStringAsFixed(1)}%',
        destination: attendanceDestination,
        keyName: _key('attendance'),
      ),
      HealthBarData(
        kind: HealthKind.results,
        label: 'Results',
        percent: health.resultsPercent,
        valueText: health.resultsLabel ?? '',
        destination: health.termId == null
            ? '/learning/results?$childQuery'
            : '/learning/results/${health.termId}?$childQuery$termQuery',
        keyName: _key('results'),
      ),
      HealthBarData(
        kind: HealthKind.fees,
        label: 'Fees',
        percent: feePercent,
        valueText: feePercent == null
            ? ''
            : feeOverdue && outstanding != null
                ? 'Overdue $outstanding'
                : feePercent >= 100
                    ? 'Paid ✓'
                    : '${feePercent.toStringAsFixed(0)}% paid',
        destination: feeDestination,
        keyName: _key('fees'),
        overdue: feeOverdue,
        paid: feePercent != null && feePercent >= 100,
      ),
    ];
    // One action per card, by priority: an overdue fee, then low
    // attendance. Otherwise the card ends with no pill.
    final String? actionLabel;
    final String? actionDestination;
    if (feeOverdue && outstanding != null) {
      actionLabel = 'Pay $outstanding';
      actionDestination = feeDestination;
    } else if (health.attendancePercent != null &&
        health.attendancePercent! < 75) {
      actionLabel = 'See attendance';
      actionDestination = attendanceDestination;
    } else {
      actionLabel = null;
      actionDestination = null;
    }
    return ObjectCard(
      title: child.name,
      linkSubtitle: health.subtitle,
      trailingImage: InitialsAvatar(
        name: child.name,
        image: SchoolIllustrations.avatarImage(child.id),
        size: kObjectCardMediaSize,
      ),
      status: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          HealthBars(bars: bars, onNavigate: onNavigate),
          if (actionLabel != null && actionDestination != null) ...[
            SizedBox(height: SchoolSpacing.md),
            Align(
              alignment: AlignmentDirectional.centerStart,
              child: Pressable(
                key: ValueKey(_key('card-action')),
                onTap: () => onNavigate(actionDestination!),
                semanticsLabel: actionLabel,
                child: ConstrainedBox(
                  constraints: BoxConstraints(
                    minHeight: schoolMinTarget(context),
                  ),
                  child: DecoratedBox(
                    decoration: ShapeDecoration(
                      color: colors.brandPrimaryContainer,
                      shape: const StadiumBorder(),
                    ),
                    child: Padding(
                      padding: EdgeInsets.symmetric(
                        horizontal: SchoolSpacing.lg,
                        vertical: SchoolSpacing.sm,
                      ),
                      child: Center(
                        widthFactor: 1,
                        child: Text(
                          actionLabel,
                          style: SchoolType.body.copyWith(
                            color: colors.textLink,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ],
        ],
      ),
      onTap: onOpenChild,
      semanticsLabel: '${child.name}, child card',
    );
  }
}
