import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'motion.dart';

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

/// Guided vertical stepper (phoneUI §2.6, ref 9).
///
/// 28pt circles joined by a 2pt connector. A complete step is a
/// filled [SchoolColors.brandPrimary] circle with a check; the
/// active step is a 2pt primary ring with its number in primary
/// (and `Semantics(selected: true)`); an upcoming step is a 1pt
/// [SchoolColors.surfaceBorder] ring with a muted number. The
/// connector below a complete step is primary and below any other
/// step is [SchoolColors.surfaceDivider]; the primary fill grows
/// top to bottom over 250ms and the active ring scales 0.8 to 1
/// over 150ms, both through [motionDur] so reduced motion is
/// instant. The caller owns progression.
///
/// States: default (complete, active, upcoming steps as above);
/// pressed/hover (steps are not tappable; only the caller's
/// Continue pill presses); focused (steps are not focusable);
/// disabled (the stepper has no disabled variant); loading (not
/// applicable; a step in progress is the active state); empty (an
/// empty [steps] list renders nothing); error (a failed step is
/// reported by the caller as the active step's subtitle in
/// [SchoolColors.statusDanger]).
class VerticalStepper extends StatelessWidget {
  const VerticalStepper({super.key, required this.steps});

  final List<VerticalStep> steps;

  /// Circle diameter (phoneUI §2.6).
  static const double circleSize = 28;

  @override
  Widget build(BuildContext context) {
    if (steps.isEmpty) return const SizedBox.shrink();
    final colors = schoolColorsOf(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (var i = 0; i < steps.length; i++)
          Semantics(
            container: true,
            selected: steps[i].state == VerticalStepState.active,
            child: Stack(
              children: [
                if (i < steps.length - 1)
                  Positioned(
                    left: (circleSize - SchoolSpacing.xs / 2) / 2,
                    top: circleSize,
                    bottom: 0,
                    width: SchoolSpacing.xs / 2,
                    child: _Connector(
                      filled: steps[i].state == VerticalStepState.complete,
                    ),
                  ),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SizedBox(
                      width: circleSize,
                      child: _StepCircle(step: steps[i], index: i),
                    ),
                    SizedBox(width: SchoolSpacing.md),
                    Expanded(
                      child: Padding(
                        padding: EdgeInsets.only(top: SchoolSpacing.xs),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Text(
                              steps[i].title,
                              style: SchoolType.body.copyWith(
                                color:
                                    steps[i].state == VerticalStepState.upcoming
                                    ? colors.textTextMuted
                                    : colors.textTextPrimary,
                                fontWeight:
                                    steps[i].state == VerticalStepState.active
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
                            SizedBox(height: SchoolSpacing.xl),
                          ],
                        ),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// 2pt connector: divider track with a primary fill that grows
/// from the top when [filled].
class _Connector extends StatelessWidget {
  const _Connector({required this.filled});

  final bool filled;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return SizedBox(
      width: SchoolSpacing.xs / 2,
      child: Stack(
        fit: StackFit.expand,
        children: [
          ColoredBox(color: colors.surfaceDivider),
          TweenAnimationBuilder<double>(
            tween: Tween(end: filled ? 1.0 : 0.0),
            duration: motionDur(context, SchoolMotion.push),
            curve: kMotionEasing,
            builder: (context, t, _) => FractionallySizedBox(
              heightFactor: t.clamp(0.0, 1.0),
              alignment: Alignment.topCenter,
              child: ColoredBox(color: colors.brandPrimary),
            ),
          ),
        ],
      ),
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
    const size = VerticalStepper.circleSize;
    return switch (step.state) {
      VerticalStepState.complete => Container(
        width: size,
        height: size,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: colors.brandPrimary,
          shape: BoxShape.circle,
        ),
        child: Icon(
          CupertinoIcons.checkmark,
          size: SchoolSpacing.lg,
          color: colors.brandOnPrimary,
        ),
      ),
      VerticalStepState.active => TweenAnimationBuilder<double>(
        key: const ValueKey('active-ring'),
        tween: Tween(begin: 0.8, end: 1.0),
        duration: motionDur(context, SchoolMotion.press),
        curve: kMotionEasing,
        builder: (context, scale, child) =>
            Transform.scale(scale: scale, child: child),
        child: Container(
          width: size,
          height: size,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: colors.surfaceSurface,
            shape: BoxShape.circle,
            border: Border.all(color: colors.brandPrimary, width: 2),
          ),
          child: Text(
            '${index + 1}',
            style: SchoolType.body.copyWith(
              color: colors.brandPrimary,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
      ),
      VerticalStepState.upcoming => Container(
        width: size,
        height: size,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: colors.surfaceSurface,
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
