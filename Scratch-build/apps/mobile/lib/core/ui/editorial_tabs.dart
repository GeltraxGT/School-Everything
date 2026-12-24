import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'glass.dart';
import 'motion.dart';

/// Segmented tabs: a white capsule track with a brand-coloured thumb
/// that slides to the selected segment. Reduced motion moves it at once.
///
/// [enabled] false mutes the labels and ignores taps; an empty [tabs]
/// list renders nothing.
class EditorialTabs extends StatelessWidget {
  const EditorialTabs({
    super.key,
    required this.tabs,
    required this.selectedIndex,
    required this.onSelected,
    this.enabled = true,
  });

  final List<String> tabs;
  final int selectedIndex;
  final ValueChanged<int> onSelected;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    if (tabs.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    final n = tabs.length;
    final selected = selectedIndex.clamp(0, n - 1);
    final minTarget = schoolMinTarget(context);
    return DecoratedBox(
      decoration: ShapeDecoration(
        color: colors.surfaceSurface,
        shape: StadiumBorder(
          side: schoolModeOf(context) == SchoolThemeMode.highContrast
              ? BorderSide(color: colors.surfaceBorder)
              : BorderSide.none,
        ),
        shadows: cardShadow(context),
      ),
      child: Padding(
        padding: const EdgeInsets.all(SchoolSpacing.xs),
        child: Stack(
          children: [
            Positioned.fill(
              child: AnimatedAlign(
                alignment: Alignment(
                  n == 1 ? 0 : -1 + 2 * selected / (n - 1),
                  0,
                ),
                duration: motionDur(context, SchoolMotion.push),
                curve: kMotionEasing,
                child: FractionallySizedBox(
                  widthFactor: 1 / n,
                  heightFactor: 1,
                  child: DecoratedBox(
                    decoration: ShapeDecoration(
                      color: enabled
                          ? colors.brandPrimary
                          : schoolTrack(colors),
                      shape: const StadiumBorder(),
                    ),
                  ),
                ),
              ),
            ),
            Row(
              children: [
                for (var i = 0; i < n; i++)
                  Expanded(
                    child: Semantics(
                      selected: i == selected,
                      child: Pressable(
                        onTap: enabled ? () => onSelected(i) : null,
                        semanticsLabel: tabs[i],
                        child: ConstrainedBox(
                          constraints: BoxConstraints(minHeight: minTarget - 4),
                          child: Center(
                            heightFactor: 1,
                            child: ExcludeSemantics(
                              child: Text(
                                tabs[i],
                                style: SchoolType.caption.copyWith(
                                  fontSize: 14,
                                  fontWeight: FontWeight.w600,
                                  color: !enabled
                                      ? colors.textTextMuted
                                      : i == selected
                                      ? colors.brandOnPrimary
                                      : colors.textTextSecondary,
                                ),
                                textAlign: TextAlign.center,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
