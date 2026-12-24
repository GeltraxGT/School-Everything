import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'motion.dart';
import 'sky.dart';

/// Round icon button (phoneUI §1 Parent Home, ref 8 top-right
/// controls).
///
/// A [SchoolTouch.minTarget] circle: solid [SchoolColors.skyRow] with an
/// ink icon, or, with [onSky], a clear white-tinted circle with a
/// [SchoolColors.skyOn] icon. The accent variant is solid
/// [SchoolColors.brandPrimary] with [SchoolColors.brandOnPrimary]; it is for the
/// single primary round action on a screen, not for every button.
/// Presses use [Pressable] (scale 0.97, or opacity only under
/// reduced motion).
///
/// States: default (chip circle); pressed (scale and opacity via
/// [Pressable]); focused (keyboard focus activates with Enter or
/// Space); disabled ([onPressed] null renders the icon in
/// [SchoolColors.textTextMuted] and ignores taps); loading (no
/// spinner state; a loading action keeps its icon and is disabled
/// until the work finishes); empty (not applicable; a button always
/// has an icon); error (not applicable; errors are reported by the
/// screen, not the button).
class RoundIconButton extends StatelessWidget {
  const RoundIconButton({
    super.key,
    required this.icon,
    required this.onPressed,
    this.tooltip,
    this.accent = false,
    this.onSky = false,
    this.size,
    this.semanticsLabel,
  });

  final IconData icon;
  final VoidCallback? onPressed;
  final String? tooltip;
  final bool accent;

  /// Sits on the sky: clear circle, white icon.
  final bool onSky;
  final double? size;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final diameter = size ?? schoolMinTarget(context);
    final enabled = onPressed != null;
    final foreground = accent
        ? colors.brandOnPrimary
        : onSky
        ? colors.skyOn
        : enabled
        ? colors.textTextPrimary
        : colors.textTextMuted;
    final face = SizedBox(
      width: diameter,
      height: diameter,
      child: Icon(icon, size: 20, color: foreground),
    );
    final highContrast = schoolModeOf(context) == SchoolThemeMode.highContrast;
    return Tooltip(
      message: tooltip ?? '',
      child: Pressable(
        onTap: onPressed,
        semanticsLabel: semanticsLabel ?? tooltip ?? 'Action',
        child: onSky && !accent
            ? DecoratedBox(
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: highContrast
                      ? colors.skyTop
                      : colors.skyOn.withValues(alpha: 0.16),
                  border: Border.all(
                    color: highContrast
                        ? colors.skyOn
                        : colors.skyOn.withValues(alpha: 0.28),
                  ),
                ),
                child: face,
              )
            : DecoratedBox(
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: accent ? colors.brandPrimary : colors.skyRow,
                  border: skyEdge(context),
                ),
                child: face,
              ),
      ),
    );
  }
}
