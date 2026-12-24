import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'sky.dart';
import 'motion.dart';

/// One labelled action in an [ActionDock].
class ActionDockItem {
  const ActionDockItem({
    required this.icon,
    required this.label,
    required this.onTap,
    this.enabled = true,
  });

  final IconData icon;
  final String label;
  final VoidCallback? onTap;
  final bool enabled;
}

/// Action dock (phoneUI §2.6, ref 11).
///
/// A white bar with token top radius ([SchoolRadius.card]) holding
/// equal-width columns, each a 48pt circle outlined in
/// [SchoolColors.surfaceBorder] with a 22pt icon in
/// [SchoolColors.textTextPrimary] and a caption label underneath.
/// Every column is a [Pressable] at least [SchoolTouch.minTarget]
/// wide and tall. The bar pads for the bottom safe area itself.
///
/// States: default (equal labelled actions); pressed/hover (scale
/// and opacity via [Pressable]); focused (each action is focusable
/// in order); disabled (an item with [ActionDockItem.enabled]
/// false or a null [ActionDockItem.onTap] renders its icon and
/// label muted and ignores taps); loading (not applicable; an
/// action in progress is disabled until it finishes); empty (an
/// empty [items] list renders nothing); error (not applicable; a
/// failed action is reported by the screen, not the dock).
class ActionDock extends StatelessWidget {
  const ActionDock({super.key, required this.items});

  final List<ActionDockItem> items;

  /// Circle diameter (phoneUI §2.6).
  static const double circleSize = 48;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    final diameter = circleSize < minTarget ? minTarget : circleSize;
    return Material(
      color: colors.surfaceSurface,
      elevation: SchoolElevation.row,
      borderRadius: BorderRadius.vertical(
        top: Radius.circular(SchoolRadius.card),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: EdgeInsets.fromLTRB(
            SchoolSpacing.sm,
            SchoolSpacing.md,
            SchoolSpacing.sm,
            SchoolSpacing.md,
          ),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (final item in items)
                Expanded(
                  child: _DockAction(item: item, diameter: diameter),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _DockAction extends StatelessWidget {
  const _DockAction({required this.item, required this.diameter});

  final ActionDockItem item;
  final double diameter;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final enabled = item.enabled && item.onTap != null;
    final foreground = enabled ? colors.textTextPrimary : colors.textTextMuted;
    return Semantics(
      label: item.label,
      button: true,
      enabled: enabled,
      excludeSemantics: true,
      onTap: enabled ? item.onTap : null,
      child: Pressable(
        onTap: enabled ? item.onTap : null,
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: diameter),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              DecoratedBox(
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: colors.skyRow,
                  border: skyEdge(context),
                ),
                child: SizedBox.square(
                  dimension: diameter,
                  child: Icon(item.icon, size: 21, color: foreground),
                ),
              ),
              SizedBox(height: SchoolSpacing.xs),
              Text(
                item.label,
                style: SchoolType.caption.copyWith(color: foreground),
                textAlign: TextAlign.center,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
