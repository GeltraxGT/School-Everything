import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'motion.dart';
import 'sky.dart';

/// Profile row height (phoneUI §1, Me): 56pt, airy.
const double kCapsRowHeight = SchoolSpacing.xxxl + SchoolSpacing.sm;

/// One row in a [CapsList]: an uppercase label, whether it carries
/// a "NEW" tag, and whether it is a destructive row ([isDanger]),
/// drawn in [SchoolColors.statusDanger] with the label as text.
class CapsListItem {
  const CapsListItem({
    required this.label,
    this.isNew = false,
    this.isDanger = false,
  });

  final String label;
  final bool isNew;
  final bool isDanger;
}

/// Uppercase category list (CHANGES.md §2.2, §3.2, ref 6).
///
/// Long uppercase rows in [SchoolType.label] with a divider in
/// [SchoolColors.surfaceDivider] between them. A fresh row carries
/// a "NEW" tag: caps text on
/// [SchoolColors.brandPrimaryContainer] in
/// [SchoolColors.brandPrimary]. Rows are tappable when [onTap] is
/// set and press with [Pressable] (0.97 scale, 0.85 opacity; no
/// scale under reduced motion). [rowHeight] defaults to
/// [kCapsRowHeight] and never drops below the touch minimum.
///
/// States: default (uppercase rows, NEW tag where set);
/// pressed (row scales and dims when [onTap] is set); focused
/// (each row is focusable when [onTap] is set); disabled
/// ([enabled] false renders rows muted and ignores taps); loading
/// (not applicable; a list that is loading is the caller's
/// skeleton); empty (an empty [items] list renders nothing);
/// error (not applicable; errors are reported by the screen).
class CapsList extends StatelessWidget {
  const CapsList({
    super.key,
    required this.items,
    this.onTap,
    this.enabled = true,
    this.rowHeight,
  });

  final List<CapsListItem> items;
  final ValueChanged<int>? onTap;
  final bool enabled;
  final double? rowHeight;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    final wanted = rowHeight ?? kCapsRowHeight;
    final minHeight = wanted < minTarget ? minTarget : wanted;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colors.surfaceSurface,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        border: skyEdge(context),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (var i = 0; i < items.length; i++) ...[
              Pressable(
                onTap: enabled && onTap != null ? () => onTap!(i) : null,
                semanticsLabel: items[i].label,
                child: ConstrainedBox(
                  constraints: BoxConstraints(minHeight: minHeight),
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          items[i].label,
                          style: SchoolType.body.copyWith(
                            fontSize: 16,
                            fontWeight: FontWeight.w500,
                            color: !enabled
                                ? colors.textTextMuted
                                : items[i].isDanger
                                ? colors.statusDanger
                                : colors.textTextPrimary,
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      if (items[i].isNew) ...[
                        SizedBox(width: SchoolSpacing.sm),
                        Container(
                          padding: EdgeInsets.symmetric(
                            horizontal: SchoolSpacing.sm,
                            vertical: SchoolSpacing.xs,
                          ),
                          decoration: BoxDecoration(
                            color: colors.brandPrimaryContainer,
                            borderRadius: BorderRadius.circular(
                              SchoolRadius.pill,
                            ),
                          ),
                          child: Text(
                            'New',
                            style: SchoolType.label.copyWith(
                              color: colors.brandPrimary,
                            ),
                          ),
                        ),
                      ],
                      if (onTap != null) ...[
                        SizedBox(width: SchoolSpacing.sm),
                        Icon(
                          CupertinoIcons.chevron_right,
                          size: 18,
                          color: enabled
                              ? colors.textTextMuted
                              : colors.surfaceBorder,
                        ),
                      ],
                    ],
                  ),
                ),
              ),
              if (i < items.length - 1)
                Divider(height: 1, color: colors.surfaceDivider),
            ],
          ],
        ),
      ),
    );
  }
}
