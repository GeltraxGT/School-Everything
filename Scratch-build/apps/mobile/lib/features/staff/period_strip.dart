import 'package:flutter/material.dart';

import '../../core/components/components.dart';
import '../../core/ui/illustrations.dart';
import '../../core/ui/motion.dart';
import '../../core/ui/object_card.dart';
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

/// Horizontal snap list of today's periods (phoneUI §1 Teacher
/// Home, ref 8). Each period is a 280pt [ObjectCard]: "P3 · Maths",
/// a link subtitle with the class, the timetable object on the
/// right, and one attendance bar. The current period comes first
/// and carries a 2pt primary ring; with no current period the
/// timetable order is kept. Scrolling snaps card by card.
///
/// The bar is honest to the data we have: the timetable and the
/// attendance sessions say whether a register is closed, not how
/// many students were marked, so the bar is full (success) when
/// the register is marked and an empty track when it is pending.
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

  static const double cardWidth = 280;
  static const double cardHeight = 232;

  /// Current period first, the rest in timetable order. The
  /// "P3" label keeps the timetable position, not the list one.
  static List<(int, PeriodItem)> ordered(
    List<PeriodItem> periods,
    DateTime now,
  ) {
    final all = [for (var i = 0; i < periods.length; i++) (i + 1, periods[i])];
    final cur = all.indexWhere((e) => e.$2.isCurrent(now));
    if (cur <= 0) return all;
    return [all[cur], ...all.take(cur), ...all.skip(cur + 1)];
  }

  /// Placeholder shown while the timetable loads: shimmer blocks
  /// shaped like the real card (title, subtitle, bar, media).
  static Widget skeleton() {
    return Builder(
      builder: (context) {
        final colors = schoolColorsOf(context);
        Widget block(double w, double h, [double r = SchoolRadius.control]) =>
            Container(
              width: w,
              height: h,
              decoration: BoxDecoration(
                color: colors.surfaceChip,
                borderRadius: BorderRadius.circular(r),
              ),
            );
        return SizedBox(
          height: _heightFor(context),
          child: ListView.separated(
            scrollDirection: Axis.horizontal,
            physics: const NeverScrollableScrollPhysics(),
            padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
            itemCount: 2,
            separatorBuilder: (_, _) => SizedBox(width: SchoolSpacing.md),
            itemBuilder: (_, _) => Shimmer(
              child: Container(
                width: cardWidth,
                padding: EdgeInsets.all(SchoolSpacing.lg),
                decoration: BoxDecoration(
                  color: colors.surfaceChip,
                  borderRadius: BorderRadius.circular(SchoolRadius.card),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          block(120, SchoolSpacing.xl),
                          SizedBox(height: SchoolSpacing.sm),
                          block(80, SchoolSpacing.lg),
                          SizedBox(height: SchoolSpacing.xl),
                          block(double.infinity, 6, SchoolRadius.pill),
                        ],
                      ),
                    ),
                    SizedBox(width: SchoolSpacing.md),
                    block(88, 88, SchoolRadius.tile),
                  ],
                ),
              ),
            ),
          ),
        );
      },
    );
  }

  static double _heightFor(BuildContext context) =>
      MediaQuery.textScalerOf(context).scale(cardHeight);

  @override
  Widget build(BuildContext context) {
    final items = ordered(periods, now);
    // Sized to its content: no fixed height, so no dead space and
    // no clipping at large text scales.
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      physics: const _SnapPhysics(extent: cardWidth + SchoolSpacing.md),
      padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (var i = 0; i < items.length; i++) ...[
            if (i > 0) SizedBox(width: SchoolSpacing.md),
            _PeriodCard(
              key: ValueKey('period-card-${items[i].$2.slotId}'),
              number: items[i].$1,
              period: items[i].$2,
              current: items[i].$2.isCurrent(now),
              onTap: () => onOpen(items[i].$2),
            ),
          ],
        ],
      ),
    );
  }
}

/// Snaps a horizontal list to multiples of [extent] (card width
/// plus gap), so each fling settles with a card at the gutter.
class _SnapPhysics extends ScrollPhysics {
  const _SnapPhysics({required this.extent, super.parent});

  final double extent;

  @override
  _SnapPhysics applyTo(ScrollPhysics? ancestor) =>
      _SnapPhysics(extent: extent, parent: buildParent(ancestor));

  double _target(ScrollMetrics position, double velocity) {
    var page = position.pixels / extent;
    if (velocity < -toleranceFor(position).velocity) {
      page = page.floorToDouble();
    } else if (velocity > toleranceFor(position).velocity) {
      page = page.ceilToDouble();
    } else {
      page = page.roundToDouble();
    }
    return (page * extent).clamp(
      position.minScrollExtent,
      position.maxScrollExtent,
    );
  }

  @override
  Simulation? createBallisticSimulation(
    ScrollMetrics position,
    double velocity,
  ) {
    if ((velocity <= 0 && position.pixels <= position.minScrollExtent) ||
        (velocity >= 0 && position.pixels >= position.maxScrollExtent)) {
      return super.createBallisticSimulation(position, velocity);
    }
    final target = _target(position, velocity);
    if ((target - position.pixels).abs() < toleranceFor(position).distance) {
      return null;
    }
    return ScrollSpringSimulation(
      spring,
      position.pixels,
      target,
      velocity,
      tolerance: toleranceFor(position),
    );
  }

  @override
  bool get allowImplicitScrolling => false;
}

class _PeriodCard extends StatelessWidget {
  const _PeriodCard({
    super.key,
    required this.number,
    required this.period,
    required this.current,
    required this.onTap,
  });

  final int number;
  final PeriodItem period;
  final bool current;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final Widget chip;
    if (current) {
      chip = const _NowChip(label: 'Now');
    } else if (period.done) {
      chip = const StatusPill(label: 'Done', kind: PillKind.success);
    } else {
      chip = const StatusPill(label: 'Pending');
    }
    final status = current
        ? (period.done ? 'now, done' : 'now, pending')
        : (period.done ? 'done' : 'pending');
    final subject = period.subjectName;
    final card = ObjectCard(
      title: 'P$number · $subject',
      linkSubtitle: period.classLabel.isEmpty ? null : period.classLabel,
      trailingImage: SchoolIllustrations.image(
        SchoolIllustrations.timetable,
        semanticsLabel: 'Timetable illustration',
      ),
      onTap: onTap,
      semanticsLabel:
          '${period.startsAt}, ${period.classLabel} $subject, $status',
      status: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  '${period.startsAt} – ${period.endsAt}',
                  style: SchoolType.caption.copyWith(
                    color: colors.textTextSecondary,
                  ),
                ),
              ),
              chip,
            ],
          ),
          SizedBox(height: SchoolSpacing.sm),
          Row(
            children: [
              Expanded(
                child: Text(
                  'Attendance',
                  style: SchoolType.caption.copyWith(
                    color: colors.textTextSecondary,
                  ),
                ),
              ),
              Text(
                period.done ? 'Marked' : 'Not marked',
                style: SchoolType.caption.copyWith(
                  color: colors.textTextSecondary,
                ),
              ),
            ],
          ),
          SizedBox(height: SchoolSpacing.xs),
          ClipRRect(
            borderRadius: BorderRadius.circular(SchoolRadius.pill),
            child: SizedBox(
              height: 6,
              child: Stack(
                fit: StackFit.expand,
                children: [
                  ColoredBox(color: colors.surfaceChip),
                  if (period.done) ColoredBox(color: colors.statusSuccess),
                ],
              ),
            ),
          ),
        ],
      ),
    );
    return SizedBox(
      width: PeriodStrip.cardWidth,
      child: Container(
        foregroundDecoration: current
            ? BoxDecoration(
                borderRadius: BorderRadius.circular(SchoolRadius.card),
                border: Border.all(color: colors.brandPrimary, width: 2),
              )
            : null,
        child: card,
      ),
    );
  }
}

class _NowChip extends StatelessWidget {
  const _NowChip({required this.label});

  final String label;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: SchoolSpacing.sm,
        vertical: SchoolSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: colors.brandPrimary,
        borderRadius: BorderRadius.circular(SchoolRadius.pill),
      ),
      child: Text(
        label,
        style: SchoolType.caption.copyWith(
          color: colors.brandOnPrimary,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}
