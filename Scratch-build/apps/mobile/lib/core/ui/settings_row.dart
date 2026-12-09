import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../components/list_row.dart';
import 'round_icon_button.dart';

/// Settings row (CHANGES.md §2.2, §3.2, ref 5).
///
/// A label on the left and a value on the right, composed on the
/// shared [ListRow] instead of duplicating its flexible value
/// column: `label · value · chevron` when [onTap] is set, or
/// `label · stepper` when [stepperValue] is set. The stepper is a
/// minus button, the current value, and a plus button; it is for
/// counts such as instalments, never for free text. The value uses
/// [SchoolColors.textTextPrimary] and the label
/// [SchoolColors.textTextSecondary].
///
/// States: default (label, value, chevron or stepper);
/// pressed/hover (ink across the row when [onTap] is set; the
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

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final trailing = stepperValue == null
        ? Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (value != null)
                Flexible(
                  child: Text(
                    value!,
                    style: SchoolType.body.copyWith(
                      color: enabled
                          ? colors.textTextPrimary
                          : colors.textTextMuted,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),
              if (onTap != null) ...[
                SizedBox(width: SchoolSpacing.sm),
                Icon(
                  Icons.chevron_right,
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
                icon: Icons.remove,
                size: SchoolSpacing.xxl,
                onPressed: enabled ? onDecrement : null,
                tooltip: 'Decrease $label',
              ),
              SizedBox(width: SchoolSpacing.sm),
              Text(
                '$stepperValue',
                style: SchoolType.body.copyWith(
                  color: enabled
                      ? colors.textTextPrimary
                      : colors.textTextMuted,
                  fontWeight: FontWeight.w600,
                ),
              ),
              SizedBox(width: SchoolSpacing.sm),
              RoundIconButton(
                icon: Icons.add,
                size: SchoolSpacing.xxl,
                onPressed: enabled ? onIncrement : null,
                tooltip: 'Increase $label',
              ),
            ],
          );
    return ListRow(
      label: label,
      valueWidget: trailing,
      onTap: onTap,
      enabled: enabled,
    );
  }
}
