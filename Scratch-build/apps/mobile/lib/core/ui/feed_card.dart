import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../components/states.dart';
import 'motion.dart';
import 'sky.dart';

/// Feed card (CHANGES.md §2.2, §3.2, ref 3).
///
/// Flat white card at the token card radius ([SchoolRadius.card]):
/// title in [SchoolType.headline], subtitle in
/// [SchoolColors.textTextSecondary], an accent link label in
/// [SchoolColors.textLink] (for example "Pay now"), and a trailing
/// image on the right (a §6 cut-out object render supplied by the
/// caller, via SchoolIllustrations). Cards are flat: elevation [SchoolElevation.row].
///
/// States: default (title, subtitle, link, image); pressed/hover
/// (ink inside the card radius when [onTap] is set); focused (the
/// card is focusable when [onTap] is set); disabled ([onTap] null
/// or [enabled] false renders text muted with no tap affordance);
/// loading ([loading] true renders [Skeleton] rows in place of the
/// text); empty (not applicable; a feed with no items is the
/// caller's empty state); error (not applicable; errors are
/// reported by the screen).
class FeedCard extends StatelessWidget {
  const FeedCard({
    super.key,
    required this.title,
    this.subtitle,
    this.linkLabel,
    this.trailingImage,
    this.onTap,
    this.enabled = true,
    this.loading = false,
    this.semanticsLabel,
  });

  final String title;
  final String? subtitle;
  final String? linkLabel;
  final Widget? trailingImage;
  final VoidCallback? onTap;
  final bool enabled;
  final bool loading;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    final imageSize = SchoolSpacing.xxxl + SchoolSpacing.md;
    final content = Padding(
      padding: EdgeInsets.all(SchoolSpacing.lg),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: loading
                ? const Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Skeleton(width: SchoolSpacing.xxxl * 3),
                      SizedBox(height: SchoolSpacing.sm),
                      Skeleton(width: SchoolSpacing.xxxl * 2),
                    ],
                  )
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        title,
                        style: SchoolType.headline.copyWith(
                          fontSize: 17,
                          fontWeight: FontWeight.w600,
                          color: enabled
                              ? colors.textTextPrimary
                              : colors.textTextMuted,
                        ),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                      if (subtitle != null) ...[
                        SizedBox(height: SchoolSpacing.xs),
                        Text(
                          subtitle!,
                          style: SchoolType.body.copyWith(
                            color: enabled
                                ? colors.textTextSecondary
                                : colors.textTextMuted,
                          ),
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ],
                      if (linkLabel != null) ...[
                        SizedBox(height: SchoolSpacing.sm),
                        Text(
                          linkLabel!,
                          style: SchoolType.body.copyWith(
                            color: enabled
                                ? colors.textLink
                                : colors.textTextMuted,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                    ],
                  ),
          ),
          if (trailingImage != null) ...[
            SizedBox(width: SchoolSpacing.md),
            SizedBox(
              width: imageSize,
              height: imageSize,
              child: ClipRRect(
                borderRadius: BorderRadius.circular(SchoolRadius.tile),
                child: trailingImage,
              ),
            ),
          ],
        ],
      ),
    );
    final card = ConstrainedBox(
      constraints: BoxConstraints(minHeight: minTarget),
      child: DecoratedBox(
        position: DecorationPosition.foreground,
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(SchoolRadius.card),
          border: skyEdge(context),
        ),
        child: Material(
          color: colors.surfaceSurface,
          elevation: SchoolElevation.row,
          borderRadius: BorderRadius.circular(SchoolRadius.card),
          child: content,
        ),
      ),
    );
    if (onTap == null || !enabled || loading) {
      return Semantics(
        label: semanticsLabel ?? title,
        button: false,
        child: card,
      );
    }
    return Pressable(
      onTap: onTap,
      semanticsLabel: semanticsLabel ?? title,
      child: card,
    );
  }
}
