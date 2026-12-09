import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Editorial caps tabs (CHANGES.md §2.2, §3.2, ref 6).
///
/// Uppercase letter-spaced text tabs ([SchoolType.label]) across
/// the top of a screen, for example TODAY · TIMETABLE · RESULTS ·
/// HOMEWORK. The active tab is bold in
/// [SchoolColors.textTextPrimary] with an accent underline in
/// [SchoolColors.brandPrimary]; inactive tabs use
/// [SchoolColors.textTextSecondary]. Labels are uppercased by the
/// widget, so callers pass plain words.
///
/// States: default (active tab bold with accent underline);
/// pressed/hover (ink across the tab hit area); focused (each tab
/// is focusable in order); disabled ([enabled] false renders all
/// tabs muted and ignores taps); loading (not applicable; tabs
/// never load); empty (an empty [tabs] list renders nothing);
/// error (not applicable; a tab whose content fails to load is
/// reported by the screen, not the tab bar).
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
    final selected = selectedIndex.clamp(0, tabs.length - 1);
    final minTarget = schoolMinTarget(context);
    return Row(
      children: [
        for (var i = 0; i < tabs.length; i++)
          Expanded(
            child: Semantics(
              label: tabs[i],
              selected: i == selected,
              button: true,
              enabled: enabled,
              child: InkWell(
                onTap: enabled ? () => onSelected(i) : null,
                child: ConstrainedBox(
                  constraints: BoxConstraints(minHeight: minTarget),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Text(
                        tabs[i].toUpperCase(),
                        style: SchoolType.label.copyWith(
                          color: i == selected
                              ? colors.textTextPrimary
                              : enabled
                                  ? colors.textTextSecondary
                                  : colors.textTextMuted,
                          fontWeight: i == selected
                              ? FontWeight.w700
                              : FontWeight.w600,
                        ),
                        textAlign: TextAlign.center,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                      SizedBox(height: SchoolSpacing.sm),
                      Container(
                        height: SchoolSpacing.xs / 2,
                        color: i == selected
                            ? colors.brandPrimary
                            : colors.surfaceSurface,
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}
