import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';

/// One step in a [VerticalStepper]. [state] is the step's own
/// state; the stepper never infers it from position alone.
enum VerticalStepState { complete, active, upcoming }

/// One step: a title, an optional sub-status line, and its state.
class VerticalStep {
  const VerticalStep({
    required this.title,
    this.subtitle,
    this.state = VerticalStepState.upcoming,
  });

  final String title;
  final String? subtitle;
  final VerticalStepState state;
}

/// Guided vertical stepper (CHANGES.md §2.2, §3.2, ref 2).
///
/// Numbered circles joined by a connector line in
/// [SchoolColors.surfaceDivider]. The active step is an accent
/// circle ([SchoolColors.brandPrimary] with a
/// [SchoolColors.brandOnPrimary] number) with its sub-status in
/// [SchoolColors.textTextSecondary]; a complete step shows a check
/// in the token success colour; upcoming steps are muted circles.
/// The caller owns progression: a step becomes active only when
/// the caller marks it so, and the Continue button stays disabled
/// until the active step completes.
///
/// States: default (complete, active, upcoming steps as above);
/// pressed/hover (steps are not tappable; only the caller's
/// Continue button presses); focused (steps are not focusable);
/// disabled (a step marked [VerticalStepState.upcoming] with no
/// title renders muted; the whole stepper has no disabled variant
/// of its own); loading (not applicable; a step in progress is the
/// active state); empty (an empty [steps] list renders nothing);
/// error (a failed step is reported by the caller as the active
/// step's subtitle in [SchoolColors.statusDanger]).
class VerticalStepper extends StatelessWidget {
  const VerticalStepper({super.key, required this.steps});

  final List<VerticalStep> steps;

  @override
  Widget build(BuildContext context) {
    if (steps.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < steps.length; i++)
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Column(
                children: [
                  _StepCircle(step: steps[i], index: i),
                  if (i < steps.length - 1)
                    Container(
                      width: SchoolSpacing.xs / 2,
                      height: SchoolSpacing.xl,
                      color: colors.surfaceDivider,
                    ),
                ],
              ),
              SizedBox(width: SchoolSpacing.md),
              Expanded(
                child: Padding(
                  padding: EdgeInsets.only(top: SchoolSpacing.sm),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        steps[i].title,
                        style: SchoolType.body.copyWith(
                          color: steps[i].state ==
                                  VerticalStepState.upcoming
                              ? colors.textTextMuted
                              : colors.textTextPrimary,
                          fontWeight: steps[i].state ==
                                  VerticalStepState.active
                              ? FontWeight.w600
                              : FontWeight.w400,
                        ),
                      ),
                      if (steps[i].subtitle != null) ...[
                        SizedBox(height: SchoolSpacing.xs),
                        Text(
                          steps[i].subtitle!,
                          style: SchoolType.caption.copyWith(
                            color: colors.textTextSecondary,
                          ),
                        ),
                      ],
                      SizedBox(height: SchoolSpacing.lg),
                    ],
                  ),
                ),
              ),
            ],
          ),
      ],
    );
  }
}

class _StepCircle extends StatelessWidget {
  const _StepCircle({required this.step, required this.index});

  final VerticalStep step;
  final int index;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final size = SchoolSpacing.xxl;
    return switch (step.state) {
      VerticalStepState.complete => Container(
          width: size,
          height: size,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: colors.statusSuccess,
            shape: BoxShape.circle,
          ),
          child: Icon(
            Icons.check,
            size: SchoolSpacing.lg,
            color: colors.surfaceSurface,
          ),
        ),
      VerticalStepState.active => Container(
          width: size,
          height: size,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: colors.brandPrimary,
            shape: BoxShape.circle,
          ),
          child: Text(
            '${index + 1}',
            style: SchoolType.body.copyWith(
              color: colors.brandOnPrimary,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
      VerticalStepState.upcoming => Container(
          width: size,
          height: size,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: colors.surfaceSurfaceRaised,
            shape: BoxShape.circle,
            border: Border.all(color: colors.surfaceBorder),
          ),
          child: Text(
            '${index + 1}',
            style: SchoolType.body.copyWith(color: colors.textTextMuted),
          ),
        ),
    };
  }
}
