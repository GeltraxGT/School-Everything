import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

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

/// Action dock (CHANGES.md §2.2, §3.2, ref 4).
///
/// A white card at the token card radius ([SchoolRadius.card])
/// holding up to four round outline actions in a row: a circle
/// outlined in [SchoolColors.surfaceBorder] with an icon in
/// [SchoolColors.textTextPrimary], and a caption label underneath.
/// Each action meets [SchoolTouch.minTarget]. The dock is for the
/// capture-review actions (Submit, Share, Save PDF, Send to
/// teacher); it is not a navigation bar.
///
/// States: default (four round labelled actions); pressed/hover
/// (ink inside each circle); focused (each action is focusable in
/// order); disabled (an item with [ActionDockItem.enabled] false
/// or a null [ActionDockItem.onTap] renders its icon and label
/// muted and ignores taps); loading (not applicable; an action in
/// progress is disabled until it finishes); empty (an empty
/// [items] list renders nothing); error (not applicable; a failed
/// action is reported by the screen, not the dock).
class ActionDock extends StatelessWidget {
  const ActionDock({super.key, required this.items});

  final List<ActionDockItem> items;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    return Material(
      color: colors.surfaceSurface,
      elevation: SchoolElevation.row,
      borderRadius: BorderRadius.circular(SchoolRadius.card),
      child: Padding(
        padding: EdgeInsets.all(SchoolSpacing.lg),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceEvenly,
          children: [
            for (final item in items)
              Expanded(
                child: _DockAction(item: item, minTarget: minTarget),
              ),
          ],
        ),
      ),
    );
  }
}

class _DockAction extends StatelessWidget {
  const _DockAction({required this.item, required this.minTarget});

  final ActionDockItem item;
  final double minTarget;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final enabled = item.enabled && item.onTap != null;
    final foreground = enabled
        ? colors.textTextPrimary
        : colors.textTextMuted;
    return Semantics(
      label: item.label,
      button: true,
      enabled: enabled,
      child: InkWell(
        onTap: enabled ? item.onTap : null,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: minTarget,
              height: minTarget,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                border: Border.all(color: colors.surfaceBorder),
                color: colors.surfaceSurface,
              ),
              child: Icon(item.icon, size: SchoolSpacing.xl, color: foreground),
            ),
            SizedBox(height: SchoolSpacing.sm),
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
    );
  }
}
