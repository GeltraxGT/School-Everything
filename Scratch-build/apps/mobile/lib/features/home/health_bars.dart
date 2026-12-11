import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../core/ui/motion.dart';
import '../../theme/theme_mode.dart';

/// Which health bar this is. The fill colour comes from the
/// status tokens by threshold (phoneUI §2.4), never a hard-coded
/// colour.
enum HealthKind { attendance, homework, results, fees }

/// One health metric on a child card. [percent] is null when the
/// read has no data yet; such a metric is not drawn at all (see
/// [HealthBars]). [destination] is null when the metric has
/// nowhere to go, and then it is not tappable. [overdue] marks a
/// fee that must be paid now (only read by the fees chip).
class HealthBarData {
  const HealthBarData({
    required this.kind,
    required this.label,
    this.percent,
    required this.valueText,
    this.destination,
    this.keyName,
    this.overdue = false,
    this.paid = false,
  });

  final HealthKind kind;
  final String label;
  final double? percent;
  final String valueText;
  final String? destination;
  final String? keyName;
  final bool overdue;
  final bool paid;
}

/// The health metrics of a child card (phoneUI §1 Parent Home, ref 8).
///
/// Each metric with data is a caption row (label left, value right in
/// tabular figures) over a 6pt pill bar: track `surface.chip`, fill
/// from a status token (success at 75% and up, warning at 50% and up,
/// danger below; an overdue fee is always danger and a fully paid fee
/// always success). Metrics with no data are not drawn. When no metric
/// has data, the block is replaced by one calm line ([emptyMessage]).
/// A tappable metric fires [onNavigate] with its destination and is at
/// least a minimum touch target tall.
class HealthBars extends StatelessWidget {
  const HealthBars({
    super.key,
    required this.bars,
    required this.onNavigate,
    this.caption = 'Estimated for this term',
    this.emptyMessage = 'Updates appear after the first week of term.',
  });

  final List<HealthBarData> bars;
  final ValueChanged<String> onNavigate;
  final String? caption;
  final String emptyMessage;

  /// Bar height (phoneUI §2.4).
  static const double barHeight = 6;

  Color _fillFor(SchoolColors colors, HealthBarData bar) {
    if (bar.overdue) return colors.statusDanger;
    if (bar.paid) return colors.statusSuccess;
    final percent = bar.percent ?? 0;
    if (percent >= 75) return colors.statusSuccess;
    if (percent >= 50) return colors.statusWarning;
    return colors.statusDanger;
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final drawn = [
      for (final bar in bars)
        if (bar.percent != null) bar,
    ];
    if (drawn.isEmpty) {
      return Text(
        emptyMessage,
        style: SchoolType.caption.copyWith(color: colors.textTextSecondary),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < drawn.length; i++) ...[
          if (i > 0) SizedBox(height: SchoolSpacing.sm),
          _bar(context, colors, drawn[i]),
        ],
        if (caption != null) ...[
          SizedBox(height: SchoolSpacing.sm),
          Text(
            caption!,
            style: SchoolType.caption.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
        ],
      ],
    );
  }

  Widget _bar(BuildContext context, SchoolColors colors, HealthBarData bar) {
    final fill = (bar.percent ?? 0).clamp(0, 100).toDouble() / 100;
    final valueColor = bar.overdue
        ? colors.statusDanger
        : colors.textTextPrimary;
    final body = Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                bar.label,
                style: SchoolType.caption.copyWith(
                  color: colors.textTextSecondary,
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
            SizedBox(width: SchoolSpacing.sm),
            // Tight so the value hugs the right edge (phoneUI §2.4).
            Flexible(
              fit: FlexFit.tight,
              child: Text(
                bar.valueText,
                textAlign: TextAlign.end,
                style: SchoolType.caption.copyWith(
                  color: valueColor,
                  fontWeight: FontWeight.w600,
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ],
        ),
        SizedBox(height: SchoolSpacing.xs),
        SizedBox(
          height: barHeight,
          child: DecoratedBox(
            decoration: BoxDecoration(
              color: colors.surfaceChip,
              borderRadius: BorderRadius.circular(SchoolRadius.pill),
            ),
            child: Align(
              alignment: AlignmentDirectional.centerStart,
              child: FractionallySizedBox(
                widthFactor: fill,
                heightFactor: 1,
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    color: _fillFor(colors, bar),
                    borderRadius: BorderRadius.circular(SchoolRadius.pill),
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
    final label = '${bar.label}: ${bar.valueText}';
    final destination = bar.destination;
    if (destination == null) {
      return Semantics(
        label: label,
        excludeSemantics: true,
        child: body,
      );
    }
    return Pressable(
      key: bar.keyName == null ? null : ValueKey(bar.keyName!),
      onTap: () => onNavigate(destination),
      semanticsLabel: label,
      child: ConstrainedBox(
        constraints: BoxConstraints(minHeight: schoolMinTarget(context)),
        child: Center(child: ExcludeSemantics(child: body)),
      ),
    );
  }
}
