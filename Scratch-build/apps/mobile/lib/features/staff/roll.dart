import 'package:flutter/material.dart';

import '../../core/models/models.dart';
import '../../core/ui/motion.dart';
import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../academics/academic_repository.dart';

/// What the class lists of attendance and marks entry share: roll number
/// order, the roll number column and the round one-letter button.

/// The roll number, or null when the school has not given one.
String? rollOf(StudentRecord? student) {
  final roll = student?.rollNumber?.trim() ?? '';
  return roll.isEmpty ? null : roll;
}

/// True when every roll number fits [RollCell]. Longer ones
/// ("2026-7A-001") go under the name instead.
bool rollsFitColumn(Iterable<StudentRecord> students) =>
    students.every((s) => (rollOf(s) ?? '').length <= 4);

/// Roll number order (2 before 10), then students without one by name.
List<RosterEntry> byRoll(
  Iterable<RosterEntry> roster,
  Map<String, StudentRecord> students,
) {
  String name(RosterEntry e) =>
      students[e.studentId]?.displayName ?? unnamedStudent(e.studentId);
  return roster.toList()..sort((a, b) {
    final ra = rollOf(students[a.studentId]);
    final rb = rollOf(students[b.studentId]);
    if ((ra == null) != (rb == null)) return ra == null ? 1 : -1;
    if (ra != null && rb != null && ra != rb) {
      final (na, nb) = (int.tryParse(ra), int.tryParse(rb));
      if (na != null && nb != null && na != nb) return na.compareTo(nb);
      if ((na == null) != (nb == null)) return na == null ? 1 : -1;
      return ra.compareTo(rb);
    }
    return name(a).compareTo(name(b));
  });
}

/// The roll number column, wide enough for four digits.
class RollCell extends StatelessWidget {
  const RollCell(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: MediaQuery.textScalerOf(context).scale(36),
      child: Text(
        text,
        maxLines: 1,
        style: SchoolType.caption.copyWith(
          color: schoolColorsOf(context).textTextSecondary,
          fontFeatures: const [FontFeature.tabularFigures()],
        ),
      ),
    );
  }
}

/// A round button with one letter, filled with [color] when [selected].
class MarkButton extends StatelessWidget {
  const MarkButton({
    super.key,
    required this.code,
    required this.label,
    required this.color,
    required this.selected,
    required this.onTap,
    this.delay = Duration.zero,
  });

  final String code;

  /// What a screen reader says: "Meera Iyer Absent".
  final String label;
  final Color color;
  final bool selected;
  final VoidCallback onTap;

  /// Waits this long before filling, for a wave down the list.
  final Duration delay;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final size = schoolMinTarget(context);
    final total = delay + SchoolMotion.press;
    return Semantics(
      container: true, // Its own button, not part of the row's text.
      button: true,
      selected: selected,
      label: label,
      excludeSemantics: true,
      child: Pressable(
        onTap: onTap,
        child: AnimatedContainer(
          duration: motionDur(context, total),
          curve: Interval(
            delay.inMilliseconds / total.inMilliseconds,
            1,
            curve: kMotionEasing,
          ),
          width: size,
          height: size,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: selected ? color : colors.skyRow,
            borderRadius: BorderRadius.circular(SchoolRadius.pill),
            border: Border.all(
              color: selected ? Colors.transparent : colors.surfaceBorder,
            ),
          ),
          child: Text(
            code,
            style: SchoolType.body.copyWith(
              fontWeight: FontWeight.w600,
              color: selected
                  ? colors.brandOnPrimary
                  : colors.textTextSecondary,
            ),
          ),
        ),
      ),
    );
  }
}
