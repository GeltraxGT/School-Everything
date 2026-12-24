import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Money state, carried by text as well as colour (D13): a due
/// amount is never distinguishable by colour alone.
enum MoneyState { neutral, due, overdue, paid }

/// Formats an amount in paise with Indian digit grouping, for
/// example 10000000 paise renders as ₹1,00,00,000. No intl
/// dependency: the grouping rule is fixed by the product, so it
/// lives here and is covered by a unit test.
String formatIndianRupees(int paise) {
  final negative = paise < 0;
  final rupees = (paise.abs() / 100).floor();
  final digits = rupees.toString();
  final tail = digits.length > 3 ? digits.substring(digits.length - 3) : digits;
  var head = digits.length > 3 ? digits.substring(0, digits.length - 3) : '';
  final groups = <String>[];
  while (head.length > 2) {
    groups.insert(0, head.substring(head.length - 2));
    head = head.substring(0, head.length - 2);
  }
  if (head.isNotEmpty) groups.insert(0, head);
  groups.add(tail);
  return '${negative ? '-' : ''}₹${groups.join(',')}';
}

/// A money figure: tabular numerals, right-aligned per D09, with
/// the state in words. States: default, due, overdue, paid.
class MoneyAmount extends StatelessWidget {
  const MoneyAmount({
    super.key,
    required this.paise,
    this.state = MoneyState.neutral,
    this.style,
    this.showStateLabel = false,
  });

  final int paise;
  final MoneyState state;
  final TextStyle? style;
  final bool showStateLabel;

  Color _color(SchoolColors colors) {
    return switch (state) {
      MoneyState.neutral => colors.textTextPrimary,
      MoneyState.due => colors.statusWarning,
      MoneyState.overdue => colors.statusDanger,
      MoneyState.paid => colors.statusSuccess,
    };
  }

  String get _stateLabel => switch (state) {
    MoneyState.neutral => '',
    MoneyState.due => 'Due',
    MoneyState.overdue => 'Overdue',
    MoneyState.paid => 'Paid',
  };

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final text = formatIndianRupees(paise);
    final amount = Text(
      text,
      textAlign: TextAlign.end,
      style: (style ?? SchoolType.headline).copyWith(color: _color(colors)),
    );
    if (!showStateLabel || _stateLabel.isEmpty) return amount;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.end,
      mainAxisSize: MainAxisSize.min,
      children: [
        amount,
        Text(
          _stateLabel,
          style: SchoolType.caption.copyWith(color: _color(colors)),
        ),
      ],
    );
  }
}

/// Status carried by text plus colour. States: default, success,
/// warning, danger, info. The label is always visible; colour is
/// never the only signal.
enum PillKind { neutral, success, warning, danger, info }

class StatusPill extends StatelessWidget {
  const StatusPill({
    super.key,
    required this.label,
    this.kind = PillKind.neutral,
  });

  final String label;
  final PillKind kind;

  Color _color(SchoolColors colors) {
    return switch (kind) {
      PillKind.neutral => colors.textTextSecondary,
      PillKind.success => colors.statusSuccess,
      PillKind.warning => colors.statusWarning,
      PillKind.danger => colors.statusDanger,
      PillKind.info => colors.statusInfo,
    };
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final color = _color(colors);
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: SchoolSpacing.md - 2,
        vertical: SchoolSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.10),
        borderRadius: BorderRadius.circular(SchoolRadius.pill),
        border: schoolModeOf(context) == SchoolThemeMode.highContrast
            ? Border.all(color: color)
            : null,
      ),
      child: Text(
        label,
        style: SchoolType.caption.copyWith(
          color: color,
          fontWeight: FontWeight.w600,
        ),
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
      ),
    );
  }
}

/// Subject identity chip. The hue is an accent only and the subject
/// name is always printed next to it, so the chip works in high
/// contrast and without colour vision.
enum Subject { maths, english, science, social, hindi, cs, pe, art }

class SubjectChip extends StatelessWidget {
  const SubjectChip({super.key, required this.subject, required this.label});

  final Subject subject;
  final String label;

  Color _color(SchoolColors colors) {
    return switch (subject) {
      Subject.maths => colors.subjectsMaths,
      Subject.english => colors.subjectsEnglish,
      Subject.science => colors.subjectsScience,
      Subject.social => colors.subjectsSocial,
      Subject.hindi => colors.subjectsHindi,
      Subject.cs => colors.subjectsCs,
      Subject.pe => colors.subjectsPe,
      Subject.art => colors.subjectsArt,
    };
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final color = _color(colors);
    return Container(
      padding: EdgeInsets.symmetric(
        horizontal: SchoolSpacing.sm,
        vertical: SchoolSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: colors.surfaceSurface,
        borderRadius: BorderRadius.circular(SchoolRadius.control),
        border: Border.all(color: color),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            width: SchoolSpacing.sm,
            height: SchoolSpacing.sm,
            decoration: BoxDecoration(color: color, shape: BoxShape.circle),
          ),
          SizedBox(width: SchoolSpacing.xs),
          Text(
            label,
            style: SchoolType.caption.copyWith(color: colors.textTextPrimary),
          ),
        ],
      ),
    );
  }
}

/// Avatar: initials on a token surface, or a photo when one is
/// supplied. Falls back to initials when the photo fails to load.
class Avatar extends StatelessWidget {
  const Avatar({
    super.key,
    required this.name,
    this.photoUrl,
    this.size = SchoolSpacing.xxxl,
  });

  final String name;
  final String? photoUrl;
  final double size;

  String get _initials {
    final parts = name.trim().split(RegExp(r'\s+'));
    if (parts.isEmpty || parts.first.isEmpty) return '?';
    if (parts.length == 1) return parts.first.characters.first.toUpperCase();
    return (parts.first.characters.first + parts.last.characters.first)
        .toUpperCase();
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final fallback = Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: colors.brandPrimaryContainer,
        shape: BoxShape.circle,
      ),
      child: Text(
        _initials,
        style: SchoolType.headline.copyWith(
          color: colors.brandPrimary,
          fontSize: size * 0.36,
          height: 1,
          fontWeight: FontWeight.w600,
        ),
      ),
    );
    if (photoUrl == null) return fallback;
    return ClipOval(
      child: Image.network(
        photoUrl!,
        width: size,
        height: size,
        fit: BoxFit.cover,
        errorBuilder: (context, _, _) => fallback,
      ),
    );
  }
}

/// One label-plus-value row. The value column is FLEXIBLE, not a
/// fixed width: a long value such as "Present · all 6 periods" or a
/// 40-plus-character name wraps inside its own column instead of
/// clipping or pushing the label off screen. This fixes the brief
/// section 0 problem where fixed columns wrapped that value onto
/// two lines in the wrong place.
class ListRow extends StatelessWidget {
  const ListRow({
    super.key,
    required this.label,
    this.value = '',
    this.valueWidget,
    this.onTap,
    this.enabled = true,
  });

  final String label;
  final String value;
  final Widget? valueWidget;
  final VoidCallback? onTap;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final row = Padding(
      padding: EdgeInsets.symmetric(
        horizontal: SchoolSpacing.lg,
        vertical: SchoolSpacing.md,
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            flex: 2,
            child: Text(
              label,
              style: SchoolType.body.copyWith(
                color: enabled
                    ? colors.textTextSecondary
                    : colors.textTextMuted,
              ),
            ),
          ),
          SizedBox(width: SchoolSpacing.md),
          Expanded(
            flex: 3,
            child: Align(
              alignment: AlignmentDirectional.centerEnd,
              child:
                  valueWidget ??
                  Text(
                    value,
                    textAlign: TextAlign.end,
                    style: SchoolType.body.copyWith(
                      color: enabled
                          ? colors.textTextPrimary
                          : colors.textTextMuted,
                    ),
                  ),
            ),
          ),
        ],
      ),
    );
    // 56 high at least, with the content centred.
    final sized = ConstrainedBox(
      constraints: const BoxConstraints(
        minHeight: SchoolSpacing.xxxl + SchoolSpacing.sm,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        mainAxisAlignment: MainAxisAlignment.center,
        children: [row],
      ),
    );
    if (onTap == null) return sized;
    return InkWell(onTap: enabled ? onTap : null, child: sized);
  }
}
