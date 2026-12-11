import 'dart:ui';

import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'motion.dart';

/// One icon-only item in a [FloatingPillNav]. [label] is the
/// accessibility label; it is shown as visible text only on the
/// selected item.
class FloatingPillNavItem {
  const FloatingPillNavItem({
    required this.icon,
    required this.label,
    this.activeIcon,
    this.badgeCount,
  });

  final IconData icon;

  /// Filled variant shown when selected; falls back to [icon].
  final IconData? activeIcon;
  final String label;
  final int? badgeCount;
}

/// Glass fill opacity over `surface` (phoneUI §2.5).
const double _kGlassAlpha = 0.72;

/// Glass blur sigma (phoneUI §2.5).
const double _kGlassBlur = 20;

/// Pill height (phoneUI §2.5).
const double _kPillHeight = 52;

/// Floating pill navigation (phoneUI §2.5, refs 8 and 13).
///
/// A compact glass pill, as wide as its content and at most five
/// items. Items are icon-only [SchoolTouch.minTarget] squares. The
/// selected item morphs into a `primaryContainer` capsule that shows
/// its icon and a 13/600 label in `primary`. The capsule width and
/// label fade run over [SchoolMotion.push] with [kMotionEasing];
/// reduced motion switches them at once.
///
/// The background is `surface` at 72% behind a 20 sigma blur. It
/// becomes a solid `surfaceRaised` in highContrast, or when reduced
/// motion is requested, and the highContrast pill has no shadow. The
/// caller positions the pill (the bottom inset is `safe area + 12`).
///
/// Every item is a button with `selected` semantics. The badge is an
/// 8pt `statusDanger` dot; its count is announced only in semantics.
///
/// States: default (inactive icons, selected capsule); pressed/hover
/// (ink inside the item's hit area); focused (each item is focusable
/// in order); disabled ([enabled] false renders icons muted and
/// ignores taps); loading (not applicable; navigation never loads);
/// empty (an empty [items] list renders nothing); error (not
/// applicable; a bad [activeIndex] is clamped to the list).
class FloatingPillNav extends StatelessWidget {
  const FloatingPillNav({
    super.key,
    required this.items,
    required this.activeIndex,
    required this.onTap,
    this.enabled = true,
  }) : assert(items.length <= 5, 'FloatingPillNav takes at most 5 items');

  final List<FloatingPillNavItem> items;
  final int activeIndex;
  final ValueChanged<int> onTap;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final mode = schoolModeOf(context);
    final active = activeIndex.clamp(0, items.length - 1);
    final minTarget = schoolMinTarget(context);
    final solid =
        mode == SchoolThemeMode.highContrast ||
        MediaQuery.disableAnimationsOf(context);
    final radius = BorderRadius.circular(SchoolRadius.pill);

    final row = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < items.length; i++)
          _PillItem(
            item: items[i],
            active: i == active,
            enabled: enabled,
            minTarget: minTarget,
            onTap: () => onTap(i),
          ),
      ],
    );

    final glass = solid
        ? ColoredBox(color: colors.surfaceSurfaceRaised, child: _padded(row))
        : BackdropFilter(
            filter: ImageFilter.blur(sigmaX: _kGlassBlur, sigmaY: _kGlassBlur),
            child: ColoredBox(
              color: colors.surfaceSurface.withValues(alpha: _kGlassAlpha),
              child: _padded(row),
            ),
          );

    return Semantics(
      label: 'Navigation',
      child: DecoratedBox(
        decoration: BoxDecoration(
          borderRadius: radius,
          boxShadow: mode == SchoolThemeMode.highContrast
              ? const []
              : [
                  BoxShadow(
                    color: colors.textTextPrimary.withValues(alpha: 0.12),
                    offset: Offset(0, SchoolSpacing.sm),
                    blurRadius: SchoolSpacing.xl,
                  ),
                ],
        ),
        child: ClipRRect(borderRadius: radius, child: glass),
      ),
    );
  }

  Widget _padded(Widget child) => SizedBox(
    height: _kPillHeight,
    child: Padding(
      padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.sm),
      child: Center(widthFactor: 1, child: child),
    ),
  );
}

class _PillItem extends StatelessWidget {
  const _PillItem({
    required this.item,
    required this.active,
    required this.enabled,
    required this.minTarget,
    required this.onTap,
  });

  final FloatingPillNavItem item;
  final bool active;
  final bool enabled;
  final double minTarget;
  final VoidCallback onTap;

  // Icon-only: the label lives in semantics and the long-press
  // tooltip, never as visible text.
  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final duration = motionDur(context, SchoolMotion.push);
    final color = active
        ? colors.brandPrimary
        : enabled
        ? colors.textTextSecondary
        : colors.textTextMuted;
    final badge = item.badgeCount;
    final hasBadge = badge != null && badge > 0;
    final semanticsLabel = hasBadge ? '${item.label}, $badge new' : item.label;

    return Semantics(
      label: semanticsLabel,
      selected: active,
      button: true,
      enabled: enabled,
      child: Tooltip(
        message: item.label,
        triggerMode: TooltipTriggerMode.longPress,
        excludeFromSemantics: true,
        child: Pressable(
          onTap: enabled ? onTap : null,
          child: SizedBox(
            width: minTarget + 6,
            height: minTarget,
            child: Stack(
              alignment: Alignment.center,
              children: [
                AnimatedContainer(
                  duration: duration,
                  curve: kMotionEasing,
                  width: active ? 40 : 0,
                  height: active ? 40 : 0,
                  decoration: BoxDecoration(
                    color: colors.brandPrimaryContainer,
                    shape: BoxShape.circle,
                  ),
                ),
                AnimatedSwitcher(
                  duration: duration,
                  switchInCurve: kMotionEasing,
                  transitionBuilder: (child, a) => ScaleTransition(
                    scale: Tween(begin: 0.7, end: 1.0).animate(a),
                    child: FadeTransition(opacity: a, child: child),
                  ),
                  child: Icon(
                    active ? (item.activeIcon ?? item.icon) : item.icon,
                    key: ValueKey(active),
                    size: 23,
                    color: color,
                  ),
                ),
                if (hasBadge)
                  Positioned(
                    top: 10,
                    right: 12,
                    child: Container(
                      width: SchoolSpacing.sm,
                      height: SchoolSpacing.sm,
                      decoration: BoxDecoration(
                        color: colors.statusDanger,
                        shape: BoxShape.circle,
                        border: Border.all(color: colors.surfaceSurface, width: 1.5),
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
