import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// A bento tile: a large figure, a label, and a detail line, all
/// tappable. States: default, pressed (ink), disabled (muted, no
/// tap), loading (skeleton content). The tile never shows a mock
/// label: [title] names the module and [value] is the real figure.
///
/// A tile is a link, not a button that does work in place: [onTap]
/// fires the destination callback supplied by the shell.
class StatTile extends StatelessWidget {
  const StatTile({
    super.key,
    required this.title,
    required this.value,
    this.detail,
    this.icon,
    this.status,
    this.badgeCount,
    this.onTap,
    this.enabled = true,
    this.loading = false,
    this.semanticsLabel,
  });

  final String title;
  final String value;
  final String? detail;
  final IconData? icon;
  final Widget? status;
  final int? badgeCount;
  final VoidCallback? onTap;
  final bool enabled;
  final bool loading;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    final content = Padding(
      padding: EdgeInsets.all(SchoolSpacing.lg),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              if (icon != null) ...[
                Icon(
                  icon,
                  size: SchoolSpacing.xl,
                  color: enabled
                      ? colors.brandPrimary
                      : colors.textTextMuted,
                ),
                SizedBox(width: SchoolSpacing.sm),
              ],
              Expanded(
                child: Text(
                  title,
                  style: SchoolType.label.copyWith(
                    color: enabled
                        ? colors.textTextSecondary
                        : colors.textTextMuted,
                  ),
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              if (badgeCount != null && badgeCount! > 0)
                Container(
                  padding: EdgeInsets.symmetric(
                    horizontal: SchoolSpacing.sm,
                    vertical: SchoolSpacing.xs,
                  ),
                  decoration: BoxDecoration(
                    color: colors.statusDanger,
                    shape: BoxShape.circle,
                  ),
                  child: Text(
                    '$badgeCount',
                    style: SchoolType.caption.copyWith(
                      color: colors.surfaceSurface,
                    ),
                  ),
                ),
            ],
          ),
          SizedBox(height: SchoolSpacing.sm),
          if (loading)
            const _TileSkeleton()
          else ...[
            Text(
              value,
              style: SchoolType.display.copyWith(
                color: enabled
                    ? colors.textTextPrimary
                    : colors.textTextMuted,
              ),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
            ),
            if (detail != null) ...[
              SizedBox(height: SchoolSpacing.xs),
              Text(
                detail!,
                style: SchoolType.caption.copyWith(
                  color: colors.textTextSecondary,
                ),
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            ],
            if (status != null) ...[
              SizedBox(height: SchoolSpacing.sm),
              status!,
            ],
          ],
        ],
      ),
    );
    final tile = Material(
      color: colors.surfaceSurface,
      elevation: schoolModeOf(context) == SchoolThemeMode.highContrast
          ? SchoolElevation.row
          : SchoolElevation.tile,
      borderRadius: BorderRadius.circular(SchoolRadius.tile),
      child: Container(
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(SchoolRadius.tile),
          border: Border.all(color: colors.surfaceBorder),
        ),
        child: content,
      ),
    );
    if (onTap == null || !enabled || loading) {
      return Semantics(
        label: semanticsLabel ?? '$title: $value',
        button: false,
        child: tile,
      );
    }
    return Semantics(
      label: semanticsLabel ?? '$title: $value',
      button: true,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(SchoolRadius.tile),
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: minTarget),
          child: tile,
        ),
      ),
    );
  }
}

class _TileSkeleton extends StatelessWidget {
  const _TileSkeleton();

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Container(
          width: SchoolSpacing.xxxl,
          height: SchoolSpacing.xl,
          color: colors.surfaceSurfaceRaised,
        ),
        SizedBox(height: SchoolSpacing.sm),
        Container(
          width: SchoolSpacing.xxl + SchoolSpacing.xl,
          height: SchoolSpacing.md,
          color: colors.surfaceSurfaceRaised,
        ),
      ],
    );
  }
}

/// Bento grid: two columns on phones, three on wide screens. Tiles
/// are sized by width only and grow in height with their content,
/// so a long detail line or 200% text scale grows the tile instead
/// of clipping it. A fixed-aspect grid would clip at large text
/// scales, so this grid deliberately does not use one.
class BentoGrid extends StatelessWidget {
  const BentoGrid({super.key, required this.children, this.columns});

  final List<Widget> children;
  final int? columns;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth;
        final crossAxisCount = columns ?? (width >= 700 ? 3 : 2);
        final totalSpacing =
            SchoolSpacing.lg * 2 +
            SchoolSpacing.md * (crossAxisCount - 1);
        final tileWidth = (width - totalSpacing) / crossAxisCount;
        return Padding(
          padding: EdgeInsets.all(SchoolSpacing.lg),
          child: Wrap(
            spacing: SchoolSpacing.md,
            runSpacing: SchoolSpacing.md,
            children: [
              for (final child in children)
                SizedBox(width: tileWidth, child: child),
            ],
          ),
        );
      },
    );
  }
}
