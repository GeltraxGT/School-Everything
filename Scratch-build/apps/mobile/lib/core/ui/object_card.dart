import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../components/states.dart' show Skeleton;
import 'glass.dart';
import 'motion.dart';

/// Media square of an [ObjectCard] (phoneUI §2.4): 88pt.
const double kObjectCardMediaSize =
    SchoolSpacing.xxxl + SchoolSpacing.xl + SchoolSpacing.lg;

/// Minimum card height (phoneUI §2.4): 132pt.
const double kObjectCardMinHeight = 132;

/// Owned-object card (CHANGES.md §2.2, §3.2, ref 1).
///
/// Flat white card at the token card radius ([SchoolRadius.card]),
/// token card padding ([SchoolSpacing.lg]): title in
/// [SchoolType.headline], a link subtitle in
/// [SchoolColors.textLink] (for example "Grade 8 · Section A"), a
/// trailing image on the right (a §6 cut-out object render supplied
/// by the caller, via SchoolIllustrations), and an optional [status]
/// slot underneath for live status such as the four health bars on a
/// child card. Cards are
/// flat: elevation [SchoolElevation.row].
///
/// States: default (title, link subtitle, image); pressed/hover
/// ([Pressable] scale 0.97 when [onTap] is set); focused (the
/// card is focusable when [onTap] is set); disabled ([onTap] null
/// or [enabled] false renders title and subtitle muted with no tap
/// affordance); loading ([loading] true renders an [ObjectCardSkeleton]
/// shimmer shaped like the card); empty (not applicable; a card always names
/// its object, and a missing object is the caller's empty state);
/// error (not applicable; errors are reported by the screen).
class ObjectCard extends StatelessWidget {
  const ObjectCard({
    super.key,
    required this.title,
    this.linkSubtitle,
    this.trailingImage,
    this.status,
    this.onTap,
    this.enabled = true,
    this.loading = false,
    this.semanticsLabel,
  });

  final String title;
  final String? linkSubtitle;
  final Widget? trailingImage;
  final Widget? status;
  final VoidCallback? onTap;
  final bool enabled;
  final bool loading;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    if (loading) return const ObjectCardSkeleton();
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    final content = Padding(
      padding: EdgeInsets.all(SchoolSpacing.lg),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      title,
                      style: SchoolType.title.copyWith(
                        fontWeight: FontWeight.w600,
                        color: enabled
                            ? colors.textTextPrimary
                            : colors.textTextMuted,
                      ),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                    ),
                    if (linkSubtitle != null) ...[
                      SizedBox(height: SchoolSpacing.xs),
                      Text(
                        linkSubtitle!,
                        style: SchoolType.body.copyWith(
                          fontWeight: FontWeight.w500,
                          color: enabled
                              ? colors.textLink
                              : colors.textTextMuted,
                        ),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ],
                  ],
                ),
              ),
              if (trailingImage != null) ...[
                SizedBox(width: SchoolSpacing.md),
                SizedBox(
                  width: kObjectCardMediaSize,
                  height: kObjectCardMediaSize,
                  child: ClipRRect(
                    borderRadius: BorderRadius.circular(SchoolRadius.tile),
                    child: trailingImage,
                  ),
                ),
              ],
            ],
          ),
          if (status != null) ...[SizedBox(height: SchoolSpacing.sm), status!],
        ],
      ),
    );
    final card = DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        boxShadow: cardShadow(context),
      ),
      child: Material(
        color: colors.surfaceSurface,
        elevation: SchoolElevation.row,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: trailingImage == null || kObjectCardMinHeight < minTarget
                ? minTarget
                : kObjectCardMinHeight,
          ),
          child: content,
        ),
      ),
    );
    if (onTap == null || !enabled) {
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

/// Shimmer placeholder shaped like an [ObjectCard]: a title line, a
/// subtitle line, three bars and the media square (phoneUI §3
/// Loading). Static under reduced motion.
class ObjectCardSkeleton extends StatelessWidget {
  const ObjectCardSkeleton({super.key});

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    Widget block(double? width, double height, [double? radius]) =>
        Skeleton(width: width, height: height, borderRadius: radius);
    return Semantics(
      label: 'Loading',
      excludeSemantics: true,
      child: Material(
        color: colors.surfaceSurface,
        elevation: SchoolElevation.row,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: kObjectCardMinHeight),
          child: Padding(
            padding: EdgeInsets.all(SchoolSpacing.lg),
            child: Shimmer(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        block(SchoolSpacing.xxxl * 3, SchoolSpacing.xl),
                        SizedBox(height: SchoolSpacing.sm),
                        block(SchoolSpacing.xxxl * 2, SchoolSpacing.lg),
                        SizedBox(height: SchoolSpacing.md),
                        for (var i = 0; i < 3; i++) ...[
                          block(null, SchoolSpacing.sm - 2),
                          SizedBox(height: SchoolSpacing.md),
                        ],
                      ],
                    ),
                  ),
                  SizedBox(width: SchoolSpacing.md),
                  block(
                    kObjectCardMediaSize,
                    kObjectCardMediaSize,
                    SchoolRadius.tile,
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
