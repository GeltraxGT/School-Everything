import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// One row in a [CapsList]: an uppercase label and whether it
/// carries a "NEW" tag.
class CapsListItem {
  const CapsListItem({required this.label, this.isNew = false});

  final String label;
  final bool isNew;
}

/// Uppercase category list (CHANGES.md §2.2, §3.2, ref 6).
///
/// Long uppercase rows in [SchoolType.label] with a divider in
/// [SchoolColors.surfaceDivider] between them. A fresh row carries
/// a "NEW" tag: caps text on
/// [SchoolColors.brandPrimaryContainer] in
/// [SchoolColors.brandPrimary]. Rows are tappable when [onTap] is
/// set; the tag is text as well as colour, so it reads without
/// colour vision.
///
/// States: default (uppercase rows, NEW tag where set);
/// pressed/hover (ink across the row when [onTap] is set);
/// focused (each row is focusable when [onTap] is set); disabled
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
  });

  final List<CapsListItem> items;
  final ValueChanged<int>? onTap;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < items.length; i++) ...[
          Semantics(
            label: items[i].label,
            button: onTap != null,
            enabled: enabled,
            child: InkWell(
              onTap: enabled && onTap != null ? () => onTap!(i) : null,
              child: ConstrainedBox(
                constraints: BoxConstraints(minHeight: minTarget),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        items[i].label.toUpperCase(),
                        style: SchoolType.label.copyWith(
                          color: enabled
                              ? colors.textTextPrimary
                              : colors.textTextMuted,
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
                            SchoolRadius.control,
                          ),
                        ),
                        child: Text(
                          'NEW',
                          style: SchoolType.label.copyWith(
                            color: colors.brandPrimary,
                          ),
                        ),
                      ),
                    ],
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
                ),
              ),
            ),
          ),
          if (i < items.length - 1)
            Divider(
              height: SchoolSpacing.xs,
              color: colors.surfaceDivider,
            ),
        ],
      ],
    );
  }
}
