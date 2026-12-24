import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// Present when the shell's top bar already shows the page title, so
/// the page below does not repeat it.
class ShellTitleScope extends InheritedWidget {
  const ShellTitleScope({super.key, required super.child});

  static bool of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<ShellTitleScope>() != null;

  @override
  bool updateShouldNotify(ShellTitleScope oldWidget) => false;
}

/// "Good morning" before noon, "Good afternoon" before five.
String greetingFor(DateTime now) => now.hour < 12
    ? 'Good morning'
    : now.hour < 17
    ? 'Good afternoon'
    : 'Good evening';

/// Title at the left of the shell's top bar, level with the round
/// buttons: the tab name, or on Home a greeting over the first name.
class ShellTitle extends StatelessWidget {
  const ShellTitle(this.title, {super.key, this.eyebrow, this.color});

  final String title;
  final String? eyebrow;

  /// White on the sky; null keeps the page's text colours.
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (eyebrow != null)
          Text(
            eyebrow!,
            style: SchoolType.caption.copyWith(
              color: color ?? colors.textTextSecondary,
              fontWeight: FontWeight.w500,
            ),
            textScaler: MediaQuery.textScalerOf(
              context,
            ).clamp(maxScaleFactor: 1.2),
          ),
        Text(
          title,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: SchoolType.display.copyWith(
            fontSize: 26,
            height: 1.15,
            fontWeight: FontWeight.w500,
            letterSpacing: -0.6,
            color: color ?? colors.textTextPrimary,
          ),
          textScaler: MediaQuery.textScalerOf(
            context,
          ).clamp(maxScaleFactor: 1.2),
        ),
      ],
    );
  }
}

/// The large page title a tab root shows at the top of its body. Hidden
/// inside the shell, whose top bar carries the same title.
class PageLargeTitle extends StatelessWidget {
  const PageLargeTitle(this.title, {super.key});

  final String title;

  @override
  Widget build(BuildContext context) {
    if (ShellTitleScope.of(context)) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.fromLTRB(
        SchoolSpacing.lg,
        SchoolSpacing.sm,
        SchoolSpacing.lg,
        SchoolSpacing.xs,
      ),
      child: Align(alignment: Alignment.centerLeft, child: ShellTitle(title)),
    );
  }
}
