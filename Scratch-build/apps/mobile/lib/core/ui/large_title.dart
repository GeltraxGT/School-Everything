import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'motion.dart';

/// Scroll distance after which a tab root's large title counts as
/// collapsed and a small title takes its place in the top bar
/// (phoneUI §2.1).
const double kLargeTitleCollapseOffset = 40;

/// Listens to the vertical scrolling of whatever page sits below it
/// and reports whether the page's large title has scrolled away.
///
/// The shell wraps the tab pages in one of these, so every tab root
/// (Home, Pay, Learning, Messages, Me) collapses its large title
/// without each page wiring a scroll controller. Horizontal lists
/// and nested scrollables are ignored.
class LargeTitleCollapseListener extends StatelessWidget {
  const LargeTitleCollapseListener({
    super.key,
    required this.onCollapsedChanged,
    required this.child,
  });

  final ValueChanged<bool> onCollapsedChanged;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return NotificationListener<ScrollNotification>(
      onNotification: (n) {
        if (n.depth == 0 && n.metrics.axis == Axis.vertical) {
          onCollapsedChanged(n.metrics.pixels > kLargeTitleCollapseOffset);
        }
        return false;
      },
      child: child,
    );
  }
}

/// Small top-bar title that fades in once the large title has
/// collapsed. Under reduced motion it swaps with no animation.
class CollapsedBarTitle extends StatelessWidget {
  const CollapsedBarTitle({
    super.key,
    required this.title,
    required this.collapsed,
  });

  final String title;
  final bool collapsed;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return AnimatedOpacity(
      opacity: collapsed ? 1 : 0,
      duration: motionDur(context, const Duration(milliseconds: 150)),
      child: Text(
        title,
        style: SchoolType.title.copyWith(color: colors.textTextPrimary),
      ),
    );
  }
}

/// The large page title a tab root shows at the top of its body
/// ("My Children", "Pay", "Messages"), in the display style.
class PageLargeTitle extends StatelessWidget {
  const PageLargeTitle(this.title, {super.key});

  final String title;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Padding(
      padding: EdgeInsets.fromLTRB(
        SchoolSpacing.lg,
        SchoolSpacing.sm,
        SchoolSpacing.lg,
        SchoolSpacing.xs,
      ),
      child: Align(
        alignment: Alignment.centerLeft,
        child: Text(
          title,
          style: SchoolType.display.copyWith(color: colors.textTextPrimary),
        ),
      ),
    );
  }
}
