import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Which health bar this is. The fill colour comes from the
/// token subject hues (CHANGES.md §2.1): one hue per bar, never a
/// hard-coded colour.
enum HealthKind { attendance, homework, results, fees }

/// One vertical health bar on a child card: a label, a vertical
/// fill, and a value. [percent] is null when the read has no
/// data yet; the bar renders empty with "Not yet" instead of
/// hiding. [destination] is null when the bar has nowhere to go
/// (homework has no screen yet), and then the bar is not tappable.
class HealthBarData {
  const HealthBarData({
    required this.kind,
    required this.label,
    this.percent,
    required this.valueText,
    this.destination,
    this.keyName,
  });

  final HealthKind kind;
  final String label;
  final double? percent;
  final String valueText;
  final String? destination;
  final String? keyName;
}

/// The four vertical health bars of a child card (CHANGES.md
/// §3.2, ref 1 supply bars): Attendance · Homework · Results ·
/// Fees, each filled to its % in its subject colour, label under
/// it, and the "Estimated for this term" caption below the row.
/// A tappable bar fires [onNavigate] with its destination; a bar
/// with no destination is inert but still renders.
class HealthBars extends StatelessWidget {
  const HealthBars({
    super.key,
    required this.bars,
    required this.onNavigate,
    this.caption = 'Estimated for this term',
  });

  final List<HealthBarData> bars;
  final ValueChanged<String> onNavigate;
  final String? caption;

  Color _fillFor(SchoolColors colors, HealthKind kind) {
    return switch (kind) {
      HealthKind.attendance => colors.subjectsMaths,
      HealthKind.homework => colors.subjectsEnglish,
      HealthKind.results => colors.subjectsScience,
      HealthKind.fees => colors.subjectsPe,
    };
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            for (final bar in bars)
              Expanded(child: _bar(context, colors, bar)),
          ],
        ),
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
    final hasData = bar.percent != null;
    final fill = (bar.percent ?? 0).clamp(0, 100).toDouble() / 100;
    final column = Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          bar.valueText,
          style: SchoolType.body.copyWith(
            color: hasData
                ? colors.textTextPrimary
                : colors.textTextMuted,
            fontWeight: FontWeight.w600,
          ),
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
        ),
        SizedBox(height: SchoolSpacing.sm),
        SizedBox(
          width: SchoolSpacing.sm,
          height: SchoolSpacing.xxxl + SchoolSpacing.lg,
          child: DecoratedBox(
            decoration: BoxDecoration(
              color: colors.surfaceChip,
              borderRadius: BorderRadius.circular(SchoolRadius.pill),
            ),
            child: Align(
              alignment: Alignment.bottomCenter,
              child: FractionallySizedBox(
                widthFactor: 1.0,
                heightFactor: fill,
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    color: hasData
                        ? _fillFor(colors, bar.kind)
                        : colors.surfaceChip,
                    borderRadius: BorderRadius.circular(SchoolRadius.pill),
                  ),
                ),
              ),
            ),
          ),
        ),
        SizedBox(height: SchoolSpacing.sm),
        Text(
          bar.label,
          style: SchoolType.caption.copyWith(
            color: colors.textTextSecondary,
          ),
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
        ),
      ],
    );
    final destination = bar.destination;
    if (destination == null) {
      return Semantics(
        label: '${bar.label}: ${bar.valueText}',
        child: column,
      );
    }
    return Semantics(
      label: '${bar.label}: ${bar.valueText}',
      button: true,
      child: InkWell(
        key: bar.keyName == null ? null : ValueKey(bar.keyName!),
        onTap: () => onNavigate(destination),
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        child: column,
      ),
    );
  }
}
