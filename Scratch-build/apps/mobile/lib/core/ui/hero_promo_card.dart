import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../components/states.dart';
import 'motion.dart';

/// Hero promo card (CHANGES.md §2.2, §3.2, ref 3).
///
/// The token hero gradient ([gradientHeroFor] for the mode in
/// effect) at the token card radius ([SchoolRadius.card]): an
/// eyebrow in caps ([SchoolType.label]), a headline in
/// the display step at 26/600 (phoneUI §2.3), an accent link label in
/// [SchoolColors.brandOnPrimary] (for example "Explore now"), and
/// an optional trailing image overlapping the card edge (a §6 hero
/// illustration supplied by the caller, via SchoolIllustrations). Text uses
/// [SchoolColors.brandOnPrimary], the token colour for text on the
/// brand gradient.
///
/// States: default (eyebrow, headline, link, image);
/// pressed/hover (ink inside the card radius when [onTap] is set);
/// focused (the card is focusable when [onTap] is set); disabled
/// ([onTap] null or [enabled] false renders text muted with no tap
/// affordance); loading ([loading] true renders [Skeleton] rows in
/// place of the text); empty (not applicable; a promo with nothing
/// to promote is not rendered); error (not applicable; errors are
/// reported by the screen).
/// Hero headline size: the display scale step (phoneUI §2.3, 26/600).
const double _kHeroHeadlineSize = 26;

class HeroPromoCard extends StatelessWidget {
  const HeroPromoCard({
    super.key,
    this.eyebrow,
    required this.headline,
    this.linkLabel,
    this.trailingImage,
    this.onTap,
    this.enabled = true,
    this.loading = false,
    this.semanticsLabel,
  });

  final String? eyebrow;
  final String headline;
  final String? linkLabel;
  final Widget? trailingImage;
  final VoidCallback? onTap;
  final bool enabled;
  final bool loading;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final mode = schoolModeOf(context);
    final minTarget = schoolMinTarget(context);
    final onGradient = enabled ? colors.brandOnPrimary : colors.textTextMuted;
    final imageSize = SchoolSpacing.xxxl + SchoolSpacing.xxl;
    final content = Container(
      decoration: BoxDecoration(
        gradient: gradientHeroFor(mode),
        borderRadius: BorderRadius.circular(SchoolRadius.card),
      ),
      padding: EdgeInsets.all(SchoolSpacing.lg),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: loading
                ? const Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Skeleton(width: SchoolSpacing.xxxl * 2),
                      SizedBox(height: SchoolSpacing.sm),
                      Skeleton(width: SchoolSpacing.xxxl * 3),
                    ],
                  )
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      if (eyebrow != null)
                        Text(
                          eyebrow!.toUpperCase(),
                          style: SchoolType.label.copyWith(color: onGradient),
                        ),
                      if (eyebrow != null) SizedBox(height: SchoolSpacing.sm),
                      Text(
                        headline,
                        style: SchoolType.display.copyWith(
                          color: onGradient,
                          fontSize: _kHeroHeadlineSize,
                          fontWeight: FontWeight.w600,
                        ),
                        maxLines: 3,
                        overflow: TextOverflow.ellipsis,
                      ),
                      if (linkLabel != null) ...[
                        SizedBox(height: SchoolSpacing.sm),
                        Text(
                          linkLabel!,
                          style: SchoolType.body.copyWith(
                            color: onGradient,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ],
                    ],
                  ),
          ),
          if (trailingImage != null) ...[
            SizedBox(width: SchoolSpacing.md),
            SizedBox(width: imageSize, height: imageSize, child: trailingImage),
          ],
        ],
      ),
    );
    if (onTap == null || !enabled || loading) {
      return Semantics(
        label: semanticsLabel ?? headline,
        button: false,
        child: content,
      );
    }
    return Pressable(
      onTap: onTap,
      semanticsLabel: semanticsLabel ?? headline,
      child: ConstrainedBox(
        constraints: BoxConstraints(minHeight: minTarget),
        child: content,
      ),
    );
  }
}
