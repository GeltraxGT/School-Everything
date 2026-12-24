import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../core/components/components.dart';
import '../../core/ui/glass.dart';
import '../../core/ui/sky.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// One teaching period on today's timetable, joined with whether
/// its attendance register has been marked.
class PeriodItem {
  const PeriodItem({
    required this.slotId,
    required this.structureId,
    required this.startsAt,
    required this.endsAt,
    required this.classLabel,
    required this.subjectName,
    required this.done,
  });

  final String slotId;
  final String structureId;

  /// 24-hour `HH:MM`.
  final String startsAt;
  final String endsAt;

  /// Class-section, for example `8-A`.
  final String classLabel;
  final String subjectName;
  final bool done;

  static int _minutes(String hhmm) {
    final parts = hhmm.split(':');
    if (parts.length < 2) return 0;
    return (int.tryParse(parts[0]) ?? 0) * 60 + (int.tryParse(parts[1]) ?? 0);
  }

  int get startMinutes => _minutes(startsAt);
  int get endMinutes => _minutes(endsAt);

  bool isCurrent(DateTime now) {
    final m = now.hour * 60 + now.minute;
    return m >= startMinutes && m < endMinutes;
  }

  bool isPast(DateTime now) => now.hour * 60 + now.minute >= endMinutes;

  Subject? get subject {
    final n = subjectName.toLowerCase();
    if (n.contains('math')) return Subject.maths;
    if (n.contains('english')) return Subject.english;
    if (n.contains('sci') ||
        n.contains('physics') ||
        n.contains('chem') ||
        n.contains('bio')) {
      return Subject.science;
    }
    if (n.contains('social') || n.contains('history') || n.contains('geo')) {
      return Subject.social;
    }
    if (n.contains('hindi')) return Subject.hindi;
    if (n.contains('comput') || n == 'cs') return Subject.cs;
    if (n.contains('physical') || n == 'pe' || n.contains('sport')) {
      return Subject.pe;
    }
    if (n.contains('art')) return Subject.art;
    return null;
  }
}

/// Today's periods in timetable order, one card each. A tap anywhere on
/// a card opens its register.
class PeriodStrip extends StatelessWidget {
  const PeriodStrip({
    super.key,
    required this.periods,
    required this.now,
    required this.onOpen,
  });

  final List<PeriodItem> periods;
  final DateTime now;
  final void Function(PeriodItem period) onOpen;

  @override
  Widget build(BuildContext context) => Column(
    children: [
      for (final (i, p) in periods.indexed) ...[
        if (i > 0) const SizedBox(height: SchoolSpacing.sm),
        SkyStagger(
          key: ValueKey('period-card-${p.slotId}'),
          index: i + 1,
          child: _card(context, p, i + 1),
        ),
      ],
    ],
  );

  Widget _card(BuildContext context, PeriodItem p, int number) {
    final c = schoolColorsOf(context);
    final strong = SchoolType.body.copyWith(
      fontWeight: FontWeight.w600,
      color: c.textTextPrimary,
      fontFeatures: const [FontFeature.tabularFigures()],
    );
    final quiet = SchoolType.caption.copyWith(
      color: c.textTextSecondary,
      fontFeatures: const [FontFeature.tabularFigures()],
    );
    final current = p.isCurrent(now) && !p.done;
    return HomeCard(
      onTap: () => onOpen(p),
      semanticsLabel:
          '${p.startsAt}, ${p.classLabel} ${p.subjectName}, '
          '${p.isCurrent(now) ? 'now, ' : ''}${p.done ? 'done' : 'pending'}',
      child: Row(
        children: [
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(p.startsAt, style: strong),
              Text(p.endsAt, style: quiet),
            ],
          ),
          Container(
            width: 3,
            height: 32,
            margin: const EdgeInsets.symmetric(horizontal: SchoolSpacing.md),
            decoration: BoxDecoration(
              color: p.done
                  ? c.statusSuccess
                  : current
                  ? c.brandPrimary
                  : schoolTrack(c),
              borderRadius: BorderRadius.circular(SchoolRadius.pill),
            ),
          ),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  p.subjectName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: strong,
                ),
                Text(
                  [
                    if (p.classLabel.isNotEmpty) p.classLabel,
                    'Period $number',
                  ].join(' · '),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: quiet,
                ),
              ],
            ),
          ),
          const SizedBox(width: SchoolSpacing.sm),
          if (p.done) ...[
            Icon(
              CupertinoIcons.checkmark_circle_fill,
              size: 20,
              color: c.statusSuccess,
            ),
            const SizedBox(width: SchoolSpacing.xs),
            Text('Done', style: quiet),
          ] else if (current)
            const SoftPill('Now', live: true)
          else
            Text('Mark', style: strong.copyWith(color: c.brandPrimary)),
        ],
      ),
    );
  }
}
