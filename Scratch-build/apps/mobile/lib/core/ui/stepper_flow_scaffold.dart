import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'tint_scaffold.dart';
import 'vertical_stepper.dart';

/// Shared chrome for the guided stepper flows (CHANGES.md §3.2,
/// ref 2): onboarding, link child, admission, out-pass request,
/// and apply leave.
///
/// One screen, one step at a time: a line-illustration (§6.2)
/// supplied by the caller through [illustration], or a plain
/// token-surface box when the flow has no matching §6.2 line
/// (apply leave has none); one instruction sentence, the
/// [VerticalStepper] with the caller's step states, the current
/// step's body, and a Back / Continue bar pinned at the bottom. Continue stays disabled
/// until the active step is valid ([canContinue] false); the caller
/// owns validation, progression, and submission. The scaffold owns
/// no flow state beyond what the caller passes in, so each flow is
/// a small state machine (step index + per-step validity + review +
/// submit) rather than scattered booleans.
///
/// States: loading / error / empty are the caller's step bodies
/// (skeleton, [ScreenStates] error with retry, or empty state in
/// the new style); the scaffold itself only renders the chrome.
/// Offline is the shell banner, as on every other screen.
///
/// [scrollStepBody] is false when the step body is a [ScreenStates]
/// state: its loading skeleton is a ListView, which needs a bounded
/// height and would throw inside this scroll view. The caller
/// passes false exactly when the body is such a state, so the
/// skeleton scrolls on its own instead of nesting viewports.
class StepperFlowScaffold extends StatelessWidget {
  const StepperFlowScaffold({
    super.key,
    required this.title,
    required this.subtitle,
    required this.instruction,
    required this.steps,
    required this.stepBody,
    required this.canContinue,
    required this.onBack,
    required this.onContinue,
    this.illustration,
    this.continueLabel = 'Continue',
    this.isSubmitting = false,
    this.scrollStepBody = true,
  });

  final String title;
  final String subtitle;
  final String instruction;
  final List<VerticalStep> steps;
  final Widget stepBody;
  final bool canContinue;
  final VoidCallback onBack;
  final VoidCallback onContinue;
  final Widget? illustration;
  final String continueLabel;
  final bool isSubmitting;
  final bool scrollStepBody;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return TintScaffold(
      title: title,
      subtitle: subtitle,
      onBack: onBack,
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(height: SchoolSpacing.md),
          if (illustration != null)
            SizedBox(height: 120, child: illustration)
          else
            Container(
              height: 120,
              decoration: BoxDecoration(
                color: colors.surfaceSurfaceRaised,
                borderRadius: BorderRadius.circular(SchoolRadius.card),
              ),
            ),
          SizedBox(height: SchoolSpacing.md),
          Text(
            instruction,
            style: SchoolType.body.copyWith(
              color: colors.textTextSecondary,
            ),
          ),
          SizedBox(height: SchoolSpacing.lg),
          VerticalStepper(steps: steps),
          Expanded(
            child: scrollStepBody
                ? SingleChildScrollView(
                    padding: EdgeInsets.only(bottom: SchoolSpacing.md),
                    child: stepBody,
                  )
                : stepBody,
          ),
          SafeArea(
            top: false,
            child: Padding(
              padding: EdgeInsets.only(top: SchoolSpacing.sm),
              child: Row(
                children: [
                  Expanded(
                    child: OutlinedButton(
                      onPressed: onBack,
                      child: const Text('Back'),
                    ),
                  ),
                  SizedBox(width: SchoolSpacing.md),
                  Expanded(
                    child: FilledButton(
                      onPressed: canContinue && !isSubmitting
                          ? onContinue
                          : null,
                      child: isSubmitting
                          ? SizedBox(
                              width: SchoolSpacing.lg,
                              height: SchoolSpacing.lg,
                              child: CircularProgressIndicator(
                                strokeWidth: 2,
                                color: colors.brandOnPrimary,
                              ),
                            )
                          : Text(continueLabel),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// One review row: a [SettingsRow]-style label on the left and its
/// value on the right, without a chevron. Used by every flow's
/// review step so the summary reads the same everywhere.
class StepperReviewRow extends StatelessWidget {
  const StepperReviewRow({
    super.key,
    required this.label,
    required this.value,
  });

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    return Padding(
      padding: EdgeInsets.symmetric(vertical: SchoolSpacing.sm),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            flex: 2,
            child: Text(
              label,
              style: SchoolType.body.copyWith(
                color: colors.textTextSecondary,
              ),
            ),
          ),
          SizedBox(width: SchoolSpacing.md),
          Expanded(
            flex: 3,
            child: Text(
              value,
              textAlign: TextAlign.right,
              style: SchoolType.body.copyWith(
                color: colors.textTextPrimary,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
