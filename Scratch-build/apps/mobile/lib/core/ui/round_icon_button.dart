import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'glass.dart';
import 'motion.dart';

/// Round icon button (phoneUI §1 Parent Home, ref 8 top-right
/// controls).
///
/// A [SchoolTouch.minTarget] [Glass] circle, icon in the token primary
/// text colour. The accent variant tints the glass with [SchoolColors.brandPrimary]
/// and tints the icon [SchoolColors.brandOnPrimary]; it is for the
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
    this.size,
    this.semanticsLabel,
  });

  final IconData icon;
  final VoidCallback? onPressed;
  final String? tooltip;
  final bool accent;
  final double? size;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final diameter = size ?? schoolMinTarget(context);
    final enabled = onPressed != null;
    final foreground = accent
        ? colors.brandOnPrimary
        : enabled
        ? colors.textTextPrimary
        : colors.textTextMuted;
    return Tooltip(
      message: tooltip ?? '',
      child: Pressable(
        onTap: onPressed,
        semanticsLabel: semanticsLabel ?? tooltip ?? 'Action',
        child: Glass(
          shape: const CircleBorder(),
          tint: accent ? colors.brandPrimary : null,
          child: SizedBox(
            width: diameter,
            height: diameter,
            child: Icon(icon, size: 20, color: foreground),
          ),
        ),
      ),
    );
  }
}
