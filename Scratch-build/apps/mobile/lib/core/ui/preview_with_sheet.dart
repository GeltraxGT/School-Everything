import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter/physics.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'motion.dart';
import 'round_icon_button.dart';

/// Preview plus draggable settings sheet (CHANGES.md §2.2, §3.2,
/// ref 5).
///
/// The [preview] fills the tinted canvas; a white sheet at the
/// token sheet radius ([SchoolRadius.sheet]) floats over its lower
/// part and snaps between two detents, peek ([initialSheetSize],
/// 40%) and full ([maxSheetSize], 90%). It enters from the bottom
/// with [kSheetSpring] (a 0ms jump under reduced motion). The sheet
/// has a 36x5 grabber (`Semantics('Drag handle')`), an optional
/// title, the scrolling [sheetContent], and an optional full-width
/// primary pill ([primaryLabel] and [onPrimary]) pinned at its foot,
/// disabled in chip colour when [onPrimary] is null. A round back button sits
/// top-left over the preview and a "Done" pill top-right when
/// [onBack] or [onDone] is supplied. The sheet is a layout, not a
/// route: callers that need a modal use the shared
/// `showSchoolSheet` helper instead.
///
/// States: default (preview above, sheet below, handle visible);
/// pressed/hover (the handle drags; back, Done and primary press
/// with ink); focused (back, Done and primary are focusable in
/// order); disabled (a null [onPrimary] renders the primary button
/// disabled; a null [onBack]/[onDone] hides that control);
/// loading (caller shows a [Skeleton] as [preview] or inside
/// [sheetContent]); empty (an empty [sheetContent] renders the
/// sheet with title and handle only); error (caller shows an
/// [ErrorState] as [preview] or inside [sheetContent]).
class PreviewWithSheet extends StatefulWidget {
  const PreviewWithSheet({
    super.key,
    required this.preview,
    required this.sheetContent,
    this.title,
    this.primaryLabel,
    this.onPrimary,
    this.onBack,
    this.onDone,
    this.initialSheetSize = 0.4,
    this.minSheetSize = 0.4,
    this.maxSheetSize = 0.9,
  });

  final Widget preview;
  final Widget sheetContent;
  final String? title;
  final String? primaryLabel;
  final VoidCallback? onPrimary;
  final VoidCallback? onBack;
  final VoidCallback? onDone;
  final double initialSheetSize;
  final double minSheetSize;
  final double maxSheetSize;

  @override
  State<PreviewWithSheet> createState() => _PreviewWithSheetState();
}

class _PreviewWithSheetState extends State<PreviewWithSheet>
    with SingleTickerProviderStateMixin {
  late final AnimationController _enter = AnimationController.unbounded(
    vsync: this,
    value: 0,
  );
  bool _started = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_started) return;
    _started = true;
    if (reduceMotion(context)) {
      _enter.value = 1;
    } else {
      _enter.animateWith(SpringSimulation(kSheetSpring, 0, 1, 0));
    }
  }

  @override
  void dispose() {
    _enter.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final bottomInset = MediaQuery.paddingOf(context).bottom;
    final snapSizes = <double>{
      widget.minSheetSize,
      widget.initialSheetSize,
      widget.maxSheetSize,
    }.toList()..sort();
    // Floating controls clear the status bar / Dynamic Island.
    final topInset = MediaQuery.paddingOf(context).top + SchoolSpacing.sm;
    return Stack(
      children: [
        Positioned.fill(child: widget.preview),
        if (widget.onBack != null)
          Positioned(
            top: topInset,
            left: SchoolSpacing.lg,
            child: RoundIconButton(
              icon: CupertinoIcons.chevron_back,
              onPressed: widget.onBack,
              tooltip: 'Back',
            ),
          ),
        if (widget.onDone != null)
          Positioned(
            top: topInset,
            right: SchoolSpacing.lg,
            child: _DonePill(onDone: widget.onDone!),
          ),
        AnimatedBuilder(
          animation: _enter,
          builder: (context, child) => FractionalTranslation(
            translation: Offset(0, 1 - _enter.value.clamp(0.0, 1.5)),
            child: child,
          ),
          child: DraggableScrollableSheet(
            initialChildSize: widget.initialSheetSize,
            minChildSize: widget.minSheetSize,
            maxChildSize: widget.maxSheetSize,
            snap: true,
            snapSizes: snapSizes,
            snapAnimationDuration: motionDur(context, SchoolMotion.push),
            builder: (context, scrollController) {
              return DecoratedBox(
                decoration: BoxDecoration(
                  color: colors.surfaceSurface,
                  borderRadius: BorderRadius.vertical(
                    top: Radius.circular(SchoolRadius.sheet),
                  ),
                  boxShadow: [
                    BoxShadow(
                      color: colors.textTextPrimary.withValues(alpha: 0.12),
                      offset: Offset(0, -SchoolSpacing.xs),
                      blurRadius: SchoolSpacing.xl,
                    ),
                  ],
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Expanded(
                      child: SingleChildScrollView(
                        controller: scrollController,
                        padding: EdgeInsets.fromLTRB(
                          SchoolSpacing.lg,
                          SchoolSpacing.sm,
                          SchoolSpacing.lg,
                          SchoolSpacing.lg,
                        ),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Center(
                              child: Semantics(
                                label: 'Drag handle',
                                child: SizedBox(
                                  width: SchoolSpacing.xxl + SchoolSpacing.xs,
                                  height: SchoolSpacing.xs + 1,
                                  child: DecoratedBox(
                                    decoration: BoxDecoration(
                                      color: colors.surfaceChip,
                                      borderRadius: BorderRadius.circular(
                                        SchoolRadius.pill,
                                      ),
                                    ),
                                  ),
                                ),
                              ),
                            ),
                            if (widget.title != null) ...[
                              SizedBox(height: SchoolSpacing.md),
                              Text(
                                widget.title!,
                                style: SchoolType.title.copyWith(
                                  color: colors.textTextPrimary,
                                ),
                              ),
                            ],
                            SizedBox(height: SchoolSpacing.md),
                            widget.sheetContent,
                          ],
                        ),
                      ),
                    ),
                    if (widget.primaryLabel != null)
                      Padding(
                        padding: EdgeInsets.fromLTRB(
                          SchoolSpacing.lg,
                          SchoolSpacing.sm,
                          SchoolSpacing.lg,
                          SchoolSpacing.lg + bottomInset,
                        ),
                        child: SizedBox(
                          height: SchoolSpacing.xxxl + SchoolSpacing.xs,
                          child: FilledButton(
                            onPressed: widget.onPrimary,
                            style: FilledButton.styleFrom(
                              backgroundColor: colors.brandPrimary,
                              foregroundColor: colors.brandOnPrimary,
                              disabledBackgroundColor: colors.surfaceChip,
                              disabledForegroundColor: colors.textTextMuted,
                              textStyle: SchoolType.body.copyWith(
                                fontWeight: FontWeight.w600,
                              ),
                              shape: RoundedRectangleBorder(
                                borderRadius: BorderRadius.circular(
                                  SchoolRadius.button,
                                ),
                              ),
                            ),
                            child: Text(widget.primaryLabel!),
                          ),
                        ),
                      ),
                  ],
                ),
              );
            },
          ),
        ),
      ],
    );
  }
}

class _DonePill extends StatelessWidget {
  const _DonePill({required this.onDone});

  final VoidCallback onDone;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Pressable(
      onTap: onDone,
      semanticsLabel: 'Done',
      child: ConstrainedBox(
        constraints: BoxConstraints(minHeight: schoolMinTarget(context)),
        child: DecoratedBox(
          decoration: ShapeDecoration(
            color: colors.surfaceChip,
            shape: const StadiumBorder(),
          ),
          child: Padding(
            padding: EdgeInsets.symmetric(horizontal: SchoolSpacing.lg),
            child: Center(
              widthFactor: 1,
              child: Text(
                'Done',
                style: SchoolType.body.copyWith(
                  color: colors.textTextPrimary,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
