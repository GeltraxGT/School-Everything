import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// One icon-only item in a [FloatingPillNav]. [label] is the
/// accessibility label; it is never rendered as visible text.
class FloatingPillNavItem {
  const FloatingPillNavItem({
    required this.icon,
    required this.label,
    this.badgeCount,
  });

  final IconData icon;
  final String label;
  final int? badgeCount;
}

/// Floating pill navigation (CHANGES.md §3.1, refs 1 and 3).
///
/// Three or four icon-only items in a pill on the token surface,
/// floating with the token floating shadow. The active item is an
/// accent circle ([SchoolColors.brandPrimary] with a
/// [SchoolColors.brandOnPrimary] icon); inactive icons use
/// [SchoolColors.textTextSecondary]. The pill positions nothing
/// itself: the caller places it (for example as the
/// [TintScaffold.bottomNav] with `extendBody: true`, 24 px bottom
/// inset, which is [SchoolSpacing.xl]).
///
/// The floating shadow is the `elevation.shadow` value from
/// tokens.json (`0 8 24 rgba(30,30,80,.12)` in lavender). The
/// generated Dart tokens carry no shadow colour, so the colour is
/// derived from the token text colour at the token alpha and the
/// geometry from the token spacing scale; no colour literal is
/// hard-coded here.
///
/// States: default (inactive icons, active accent circle);
/// pressed/hover (ink inside the active circle or the inactive
/// hit area); focused (each item is focusable in order); disabled
/// ([onTap] null or [enabled] false renders all icons muted and
/// ignores taps); loading (not applicable; navigation never
/// loads); empty (an empty [items] list renders nothing); error
/// (not applicable; a bad [activeIndex] is clamped to the list).
class FloatingPillNav extends StatelessWidget {
  const FloatingPillNav({
    super.key,
    required this.items,
    required this.activeIndex,
    required this.onTap,
    this.enabled = true,
  });

  final List<FloatingPillNavItem> items;
  final int activeIndex;
  final ValueChanged<int> onTap;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final active = activeIndex.clamp(0, items.length - 1);
    final minTarget = schoolMinTarget(context);
    return Semantics(
      label: 'Navigation',
      child: Container(
        decoration: BoxDecoration(
          color: colors.surfaceSurface,
          borderRadius: BorderRadius.circular(SchoolRadius.pill),
          boxShadow: [
            BoxShadow(
              color: colors.textTextPrimary.withValues(alpha: 0.12),
              offset: Offset(0, SchoolSpacing.sm),
              blurRadius: SchoolSpacing.xl,
            ),
          ],
        ),
        padding: EdgeInsets.symmetric(
          horizontal: SchoolSpacing.sm,
          vertical: SchoolSpacing.sm,
        ),
        child: Row(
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
        ),
      ),
    );
  }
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

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final iconColor = active
        ? colors.brandOnPrimary
        : enabled
            ? colors.textTextSecondary
            : colors.textTextMuted;
    final circle = Container(
      width: minTarget,
      height: minTarget,
      decoration: BoxDecoration(
        color: active ? colors.brandPrimary : colors.surfaceSurface,
        shape: BoxShape.circle,
      ),
      child: Stack(
        alignment: Alignment.center,
        children: [
          Icon(item.icon, size: SchoolSpacing.xl, color: iconColor),
          if (item.badgeCount != null && item.badgeCount! > 0)
            Positioned(
              top: SchoolSpacing.xs,
              right: SchoolSpacing.xs,
              child: Container(
                padding: EdgeInsets.all(SchoolSpacing.xs),
                decoration: BoxDecoration(
                  color: colors.statusDanger,
                  shape: BoxShape.circle,
                ),
              ),
            ),
        ],
      ),
    );
    return Semantics(
      label: item.label,
      selected: active,
      button: true,
      enabled: enabled,
      child: Material(
        color: colors.surfaceSurface,
        shape: const CircleBorder(),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: enabled ? onTap : null,
          customBorder: const CircleBorder(),
          child: circle,
        ),
      ),
    );
  }
}
