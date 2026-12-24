import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'glass.dart';

/// Named field radius (phoneUI §2.2): token `control` + 4. Only
/// filled input fields use it; every other radius is a token.
const double kFieldRadius = SchoolRadius.control + SchoolSpacing.xs;

/// Lavender tinted scaffold (CHANGES.md §2, §3.1).
///
/// Canvas is the token tint [SchoolColors.surfaceBg]; content sits
/// at the token canvas padding ([SchoolSpacing.lg] sides, [SchoolSpacing.lg]
/// gap between sections). An optional [FloatingPillNav] (or any
/// floating widget) passed as [bottomNav] floats over the body with
/// [Scaffold.extendBody]; the scaffold never positions it itself.
///
/// States: default (tinted canvas, title, body); pressed/hover (only
/// on the [actions] and [bottomNav] children, which own their own
/// pressed state); focused (the back button and actions are focusable
/// in traversal order); disabled (no disabled state of its own; a
/// disabled action renders muted inside [actions]); loading (caller
/// shows a [Skeleton] as [body]); empty (caller shows an
/// [EmptyState] as [body]); error (caller shows an [ErrorState] as
/// [body], with its correlation ID).
class TintScaffold extends StatelessWidget {
  const TintScaffold({
    super.key,
    this.title,
    this.subtitle,
    this.actions = const [],
    this.onBack,
    required this.body,
    this.bottomNav,
  });

  final String? title;
  final String? subtitle;
  final List<Widget> actions;
  final VoidCallback? onBack;
  final Widget body;
  final Widget? bottomNav;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Scaffold(
      backgroundColor: colors.surfaceBg,
      extendBody: bottomNav != null,
      appBar: title == null && actions.isEmpty && onBack == null
          ? null
          : AppBar(
              backgroundColor: colors.surfaceBg,
              foregroundColor: colors.textTextPrimary,
              elevation: SchoolElevation.row,
              scrolledUnderElevation: SchoolElevation.row,
              leading: onBack == null
                  ? null
                  : IconButton(
                      icon: const GlassBackIcon(),
                      onPressed: onBack,
                      tooltip: 'Back',
                    ),
              title: title == null
                  ? null
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(
                          title!,
                          style: SchoolType.display.copyWith(
                            color: colors.textTextPrimary,
                          ),
                        ),
                        if (subtitle != null)
                          Text(
                            subtitle!,
                            style: SchoolType.caption.copyWith(
                              color: colors.textTextSecondary,
                            ),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                      ],
                    ),
              actions: actions,
            ),
      body: SafeArea(
        child: Padding(
          padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
          child: body,
        ),
      ),
      bottomNavigationBar: bottomNav == null
          ? null
          : SafeArea(
              child: Padding(
                padding: EdgeInsets.fromLTRB(
                  SchoolSpacing.lg,
                  SchoolSpacing.sm,
                  SchoolSpacing.lg,
                  SchoolSpacing.md,
                ),
                child: Center(heightFactor: 1, child: bottomNav),
              ),
            ),
    );
  }
}
