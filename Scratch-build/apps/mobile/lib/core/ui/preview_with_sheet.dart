import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'round_icon_button.dart';

/// Preview plus draggable settings sheet (CHANGES.md §2.2, §3.2,
/// ref 5).
///
/// The [preview] fills the tinted canvas; a white sheet at the
/// token sheet radius ([SchoolRadius.sheet]) floats over its lower
/// part and drags between [minSheetSize] and [maxSheetSize] of the
/// available height, starting at [initialSheetSize]. The sheet has
/// a drag handle, an optional title, the [sheetContent], and an
/// optional full-width primary action ([primaryLabel] and
/// [onPrimary]) pinned at its foot. A round back button sits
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
class PreviewWithSheet extends StatelessWidget {
  const PreviewWithSheet({
    super.key,
    required this.preview,
    required this.sheetContent,
    this.title,
    this.primaryLabel,
    this.onPrimary,
    this.onBack,
    this.onDone,
    this.initialSheetSize = 0.5,
    this.minSheetSize = 0.3,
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
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Stack(
      children: [
        Positioned.fill(child: preview),
        if (onBack != null)
          Positioned(
            top: SchoolSpacing.lg,
            left: SchoolSpacing.lg,
            child: RoundIconButton(
              icon: Icons.arrow_back,
              onPressed: onBack,
              tooltip: 'Back',
            ),
          ),
        if (onDone != null)
          Positioned(
            top: SchoolSpacing.lg,
            right: SchoolSpacing.lg,
            child: _DonePill(onDone: onDone!),
          ),
        DraggableScrollableSheet(
          initialChildSize: initialSheetSize,
          minChildSize: minSheetSize,
          maxChildSize: maxSheetSize,
          builder: (context, scrollController) {
            return Container(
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
              child: SingleChildScrollView(
                controller: scrollController,
                child: Padding(
                  padding: EdgeInsets.all(SchoolSpacing.lg),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Center(
                        child: Container(
                          width: SchoolSpacing.xxxl,
                          height: SchoolSpacing.xs,
                          decoration: BoxDecoration(
                            color: colors.surfaceBorder,
                            borderRadius: BorderRadius.circular(
                              SchoolRadius.control,
                            ),
                          ),
                        ),
                      ),
                      if (title != null) ...[
                        SizedBox(height: SchoolSpacing.md),
                        Text(
                          title!,
                          style: SchoolType.title.copyWith(
                            color: colors.textTextPrimary,
                          ),
                        ),
                      ],
                      SizedBox(height: SchoolSpacing.md),
                      sheetContent,
                      if (primaryLabel != null) ...[
                        SizedBox(height: SchoolSpacing.lg),
                        SizedBox(
                          width: double.infinity,
                          height: SchoolSpacing.xxxl + SchoolSpacing.xs,
                          child: FilledButton(
                            onPressed: onPrimary,
                            style: FilledButton.styleFrom(
                              backgroundColor: colors.brandPrimary,
                              foregroundColor: colors.brandOnPrimary,
                              shape: RoundedRectangleBorder(
                                borderRadius: BorderRadius.circular(
                                  SchoolRadius.button,
                                ),
                              ),
                            ),
                            child: Text(primaryLabel!),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            );
          },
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
    return Material(
      color: colors.surfaceSurface,
      borderRadius: BorderRadius.circular(SchoolRadius.pill),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onDone,
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: schoolMinTarget(context)),
          child: Padding(
            padding: EdgeInsets.symmetric(
              horizontal: SchoolSpacing.lg,
              vertical: SchoolSpacing.sm,
            ),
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
    );
  }
}
