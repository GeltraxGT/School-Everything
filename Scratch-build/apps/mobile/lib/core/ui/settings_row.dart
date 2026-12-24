import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'motion.dart';
import 'round_icon_button.dart';

/// Settings row (CHANGES.md §2.2, §3.2, ref 5).
///
/// A label on the left and a value on the right, a 56pt hairline-divided row (phoneUI §2.6):
/// `label · value · chevron` when [onTap] is set, or
/// `label · stepper` when [stepperValue] is set. The stepper is a
/// minus button, the current value, and a plus button; it is for
/// counts such as instalments, never for free text. The value uses
/// [SchoolColors.textTextPrimary] and the label
/// [SchoolColors.textTextSecondary].
///
/// States: default (label, value, chevron or stepper);
/// pressed/hover ([Pressable] scale 0.97 across the row when [onTap] is set; the
/// stepper buttons press individually); focused (the row is
/// focusable when [onTap] is set; stepper buttons are focusable);
/// disabled ([enabled] false renders label and value muted and
/// ignores taps and stepper presses); loading (not applicable; a
/// row never loads on its own); empty (a null [value] renders the
/// label alone); error (not applicable; errors are reported by the
/// screen).
class SettingsRow extends StatelessWidget {
  const SettingsRow({
    super.key,
    required this.label,
    this.value,
    this.onTap,
    this.stepperValue,
    this.onDecrement,
    this.onIncrement,
    this.enabled = true,
  }) : assert(
         value == null || stepperValue == null,
         'A settings row shows a value or a stepper, not both.',
       );

  final String label;
  final String? value;
  final VoidCallback? onTap;
  final int? stepperValue;
  final VoidCallback? onDecrement;
  final VoidCallback? onIncrement;
  final bool enabled;

  /// Row height (phoneUI §2.6): airy 56pt.
  static const double rowHeight = 56;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final minHeight = rowHeight < schoolMinTarget(context)
        ? schoolMinTarget(context)
        : rowHeight;
    final valueStyle = SchoolType.body.copyWith(
      color: enabled ? colors.textTextPrimary : colors.textTextMuted,
    );
    final trailing = stepperValue == null
        ? Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (value != null)
                Flexible(
                  child: Text(
                    value!,
                    style: valueStyle,
                    maxLines: 3, // Room for a long student name.
                    overflow: TextOverflow.ellipsis,
                    textAlign: TextAlign.end,
                  ),
                ),
              if (onTap != null) ...[
                SizedBox(width: SchoolSpacing.sm),
                Icon(
                  CupertinoIcons.chevron_right,
                  size: SchoolSpacing.xl,
                  color: enabled
                      ? colors.textTextSecondary
                      : colors.textTextMuted,
                ),
              ],
            ],
          )
        : Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              RoundIconButton(
                icon: CupertinoIcons.minus,
                onPressed: enabled ? onDecrement : null,
                tooltip: 'Decrease $label',
              ),
              SizedBox(width: SchoolSpacing.sm),
              Text(
                '$stepperValue',
                style: valueStyle.copyWith(fontWeight: FontWeight.w600),
              ),
              SizedBox(width: SchoolSpacing.sm),
              RoundIconButton(
                icon: CupertinoIcons.add,
                onPressed: enabled ? onIncrement : null,
                tooltip: 'Increase $label',
              ),
            ],
          );
    final row = DecoratedBox(
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: colors.surfaceDivider)),
      ),
      child: ConstrainedBox(
        constraints: BoxConstraints(minHeight: minHeight),
        child: Row(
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
                child: trailing,
              ),
            ),
          ],
        ),
      ),
    );
    if (onTap == null || !enabled) return row;
    return Pressable(
      onTap: onTap,
      semanticsLabel: value == null ? label : '$label, $value',
      child: row,
    );
  }
}
