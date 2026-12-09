import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Round icon button (CHANGES.md §2.1, ref 1 top-right controls).
///
/// A [SchoolTouch.minTarget] circle on the token chip surface
/// ([SchoolColors.surfaceChip]), icon in the token primary text
/// colour. The accent variant fills with [SchoolColors.brandPrimary]
/// and tints the icon [SchoolColors.brandOnPrimary]; it is for the
/// single primary round action on a screen, not for every button.
///
/// States: default (chip circle); pressed/hover (ink splash inside
/// the circle, via [InkWell]); focused (focus ring from the
/// [InkWell] focus node); disabled ([onPressed] null renders the
/// icon in [SchoolColors.textTextMuted] and ignores taps); loading
/// (no spinner state; a loading action keeps its icon and is
/// disabled until the work finishes); empty (not applicable; a
/// button always has an icon); error (not applicable; errors are
/// reported by the screen, not the button).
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
    final background = accent ? colors.brandPrimary : colors.surfaceChip;
    final foreground = accent
        ? colors.brandOnPrimary
        : enabled
            ? colors.textTextPrimary
            : colors.textTextMuted;
    final button = Material(
      color: background,
      shape: const CircleBorder(),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onPressed,
        customBorder: const CircleBorder(),
        child: SizedBox(
          width: diameter,
          height: diameter,
          child: Icon(icon, size: SchoolSpacing.xl, color: foreground),
        ),
      ),
    );
    return Semantics(
      label: semanticsLabel ?? tooltip ?? 'Action',
      button: true,
      enabled: enabled,
      child: Tooltip(
        message: tooltip ?? '',
        child: button,
      ),
    );
  }
}
