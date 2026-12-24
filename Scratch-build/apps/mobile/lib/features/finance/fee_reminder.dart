import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../core/models/finance_models.dart';
import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'fee_notice.dart';
import 'finance_repository.dart' show RupeeMoney;

/// One child whose fees are late.
typedef LateFees = ({String childId, String name, OutstandingBalance balance});

/// Covers the app until the parent closes it or opens a child's fees.
/// Returns that child's id, or null when closed.
Future<String?> showFeeReminder(BuildContext context, List<LateFees> late) =>
    Navigator.of(context, rootNavigator: true).push<String>(
      MaterialPageRoute(
        fullscreenDialog: true,
        builder: (_) => FeeReminderPage(late: late),
      ),
    );

class FeeReminderPage extends StatelessWidget {
  const FeeReminderPage({super.key, required this.late});

  final List<LateFees> late;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final ink = c.surfaceSurface;
    final total = Money(
      late.fold(0, (sum, f) => sum + f.balance.overdue.minorUnits),
      late.first.balance.currency,
    );
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value:
          ThemeData.estimateBrightnessForColor(c.statusDanger) ==
              Brightness.dark
          ? SystemUiOverlayStyle.light
          : SystemUiOverlayStyle.dark,
      child: Scaffold(
        backgroundColor: c.statusDanger,
        body: SafeArea(
          child: Padding(
            padding: const EdgeInsets.all(SchoolSpacing.lg),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Expanded(
                  child: Center(
                    child: SingleChildScrollView(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          Icon(
                            CupertinoIcons.exclamationmark_circle_fill,
                            size: 64,
                            color: ink,
                          ),
                          const SizedBox(height: SchoolSpacing.lg),
                          Semantics(
                            header: true,
                            child: Text(
                              'Fees not paid',
                              textAlign: TextAlign.center,
                              style: SchoolType.title.copyWith(color: ink),
                            ),
                          ),
                          Text(
                            total.rupees,
                            textAlign: TextAlign.center,
                            style: SchoolType.display.copyWith(
                              fontSize: 48,
                              color: ink,
                            ),
                          ),
                          const SizedBox(height: SchoolSpacing.sm),
                          Text(
                            payToday,
                            textAlign: TextAlign.center,
                            style: SchoolType.headline.copyWith(color: ink),
                          ),
                          const SizedBox(height: SchoolSpacing.xl),
                          for (final f in late) ...[
                            _ChildFees(f),
                            const SizedBox(height: SchoolSpacing.sm),
                          ],
                        ],
                      ),
                    ),
                  ),
                ),
                const SizedBox(height: SchoolSpacing.sm),
                FilledButton(
                  style: FilledButton.styleFrom(
                    backgroundColor: ink,
                    foregroundColor: c.statusDanger,
                    minimumSize: const Size.fromHeight(52),
                  ),
                  onPressed: () => Navigator.of(context).pop(),
                  child: const Text('Close'),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _ChildFees extends StatelessWidget {
  const _ChildFees(this.fees);

  final LateFees fees;

  @override
  Widget build(BuildContext context) {
    final c = schoolColorsOf(context);
    final amount = fees.balance.overdue.rupees;
    final when = feeDemand(fees.balance)?.when ?? '';
    return HomeCard(
      onTap: () => Navigator.of(context).pop(fees.childId),
      semanticsLabel: '${fees.name}: $amount, $when. Open fees',
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  fees.name,
                  style: SchoolType.body.copyWith(
                    fontWeight: FontWeight.w600,
                    color: c.textTextPrimary,
                  ),
                ),
                Text(
                  amount,
                  style: SchoolType.headline.copyWith(
                    fontWeight: FontWeight.w600,
                    color: c.statusDanger,
                  ),
                ),
                Text(
                  when,
                  style: SchoolType.caption.copyWith(
                    color: c.textTextSecondary,
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(width: SchoolSpacing.sm),
          Icon(
            CupertinoIcons.chevron_right,
            size: 16,
            color: c.textTextSecondary,
          ),
        ],
      ),
    );
  }
}
