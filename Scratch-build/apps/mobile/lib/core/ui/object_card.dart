import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import '../components/states.dart';

/// Owned-object card (CHANGES.md §2.2, §3.2, ref 1).
///
/// Flat white card at the token card radius ([SchoolRadius.card]),
/// token card padding ([SchoolSpacing.lg]): title in
/// [SchoolType.headline], a link subtitle in
/// [SchoolColors.textLink] (for example "Grade 8 · Section A"), a
/// trailing image on the right (a §6 cut-out object render supplied
/// by the caller; a plain coloured placeholder box until the images
/// unit lands), and an optional [status] slot underneath for live
/// status such as the four health bars on a child card. Cards are
/// flat: elevation [SchoolElevation.row].
///
/// States: default (title, link subtitle, image); pressed/hover
/// (ink inside the card radius when [onTap] is set); focused (the
/// card is focusable when [onTap] is set); disabled ([onTap] null
/// or [enabled] false renders title and subtitle muted with no tap
/// affordance); loading ([loading] true renders [Skeleton] rows in
/// place of the text); empty (not applicable; a card always names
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
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    final imageSize = SchoolSpacing.xxxl + SchoolSpacing.xl;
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
                  width: imageSize,
                  height: imageSize,
                  child: trailingImage,
                ),
              ],
            ],
          ),
          if (status != null) ...[
            SizedBox(height: SchoolSpacing.md),
            status!,
          ],
        ],
      ),
    );
    final card = Material(
      color: colors.surfaceSurface,
      elevation: SchoolElevation.row,
      borderRadius: BorderRadius.circular(SchoolRadius.card),
      child: content,
    );
    if (onTap == null || !enabled || loading) {
      return Semantics(
        label: semanticsLabel ?? title,
        button: false,
        child: card,
      );
    }
    return Semantics(
      label: semanticsLabel ?? title,
      button: true,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: minTarget),
          child: card,
        ),
      ),
    );
  }
}
