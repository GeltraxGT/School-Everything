import 'package:flutter/material.dart';

import '../../theme/app_theme.dart';
import '../../theme/theme_mode.dart';
import 'glass.dart';
import 'tint_scaffold.dart';
import 'vertical_stepper.dart';

/// Shared chrome for the guided stepper flows (phoneUI §1, ref 9;
/// CHANGES.md §3.2): onboarding, link child, admission, out-pass request,
/// and apply leave.
///
/// Lavender canvas with a round back button and one white sheet
/// (radius `sheet`) holding a centred title, then one step at a time: a line-illustration (§6.2)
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
    this.scrollAll = false,
    this.embedded = false,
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

  /// True when the whole sheet content (title, illustration,
  /// stepper and body) scrolls as one, for long bodies such as an
  /// attendance roster. The Back / Continue pills stay pinned.
  final bool scrollAll;

  /// True when the flow is a tab body inside a shell that already
  /// owns the Scaffold, app bar and bottom nav. The sheet then
  /// renders without a second Scaffold and clears the nav inset.
  final bool embedded;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final minTarget = schoolMinTarget(context);
    final pillHeight = SchoolSpacing.xxxl + SchoolSpacing.xs;
    final pill = pillHeight < minTarget ? minTarget : pillHeight;
    final header = <Widget>[
      // A tab body has no app bar of its own, so its title stays here.
      if (embedded && title.isNotEmpty) ...[
        Semantics(
          header: true,
          child: Text(
            title,
            style: SchoolType.title.copyWith(
              color: colors.textTextPrimary,
              fontWeight: FontWeight.w600,
            ),
          ),
        ),
        const SizedBox(height: SchoolSpacing.lg),
      ],
      _StepProgress(steps: steps),
      const SizedBox(height: SchoolSpacing.sm),
      Text(
        instruction,
        style: SchoolType.body.copyWith(color: colors.textTextSecondary),
      ),
      const SizedBox(height: SchoolSpacing.xl),
    ];
    final Widget content;
    if (scrollAll) {
      content = Expanded(
        child: SingleChildScrollView(
          // Each step starts at its top.
          key: ValueKey(
            steps.indexWhere((s) => s.state == VerticalStepState.active),
          ),
          padding: EdgeInsets.only(bottom: SchoolSpacing.md),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [...header, stepBody],
          ),
        ),
      );
    } else {
      content = Expanded(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ...header,
            Expanded(
              child: scrollStepBody
                  ? SingleChildScrollView(
                      padding: EdgeInsets.only(bottom: SchoolSpacing.md),
                      child: stepBody,
                    )
                  : stepBody,
            ),
          ],
        ),
      );
    }
    // A Material (not a decorated box) so ListTiles in step bodies
    // paint their ink on the sheet.
    final sheet = Material(
      color: colors.surfaceSurface,
      elevation: 0,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(SchoolRadius.card),
        side: schoolModeOf(context) == SchoolThemeMode.highContrast
            ? BorderSide(color: colors.surfaceBorder)
            : BorderSide.none,
      ),
      child: Padding(
        padding: EdgeInsets.all(SchoolSpacing.lg),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            content,
            Padding(
              padding: EdgeInsets.only(top: SchoolSpacing.sm),
              child: Row(
                children: [
                  // Back hugs its label; a long Continue label gets the rest.
                  OutlinedButton(
                    onPressed: onBack,
                    style: OutlinedButton.styleFrom(
                      minimumSize: Size(96, pill),
                    ),
                    child: const Text('Back'),
                  ),
                  SizedBox(width: SchoolSpacing.md),
                  Expanded(
                    child: FilledButton(
                      onPressed: canContinue && !isSubmitting
                          ? onContinue
                          : null,
                      style: FilledButton.styleFrom(
                        minimumSize: Size.fromHeight(pill),
                        padding: const EdgeInsets.symmetric(
                          horizontal: SchoolSpacing.lg,
                          vertical: SchoolSpacing.sm,
                        ),
                      ),
                      child: isSubmitting
                          ? SizedBox(
                              width: SchoolSpacing.lg,
                              height: SchoolSpacing.lg,
                              child: CircularProgressIndicator(
                                strokeWidth: 2,
                                color: colors.brandOnPrimary,
                              ),
                            )
                          : Text(
                              continueLabel,
                              maxLines: 2,
                              textAlign: TextAlign.center,
                            ),
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
    if (embedded) {
      return Padding(
        padding: EdgeInsets.fromLTRB(
          SchoolSpacing.lg,
          SchoolSpacing.lg,
          SchoolSpacing.lg,
          MediaQuery.paddingOf(context).bottom + SchoolSpacing.lg,
        ),
        child: sheet,
      );
    }
    return TintScaffold(
      title: title,
      onBack: onBack,
      body: Padding(
        padding: const EdgeInsets.symmetric(vertical: SchoolSpacing.lg),
        child: sheet,
      ),
    );
  }
}

/// One review row: a [SettingsRow]-style label on the left and its
/// value on the right, without a chevron. Used by every flow's
/// review step so the summary reads the same everywhere.
class StepperReviewRow extends StatelessWidget {
  const StepperReviewRow({super.key, required this.label, required this.value});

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
              style: SchoolType.body.copyWith(color: colors.textTextSecondary),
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

/// "Step 1 of 3 · Pick period" over one bar per step.
class _StepProgress extends StatelessWidget {
  const _StepProgress({required this.steps});

  final List<VerticalStep> steps;

  @override
  Widget build(BuildContext context) {
    final colors = schoolColorsOf(context);
    final found = steps.indexWhere((s) => s.state == VerticalStepState.active);
    final current = found < 0 ? steps.length - 1 : found;
    if (steps.isEmpty) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExcludeSemantics(
          child: Row(
            children: [
              for (var i = 0; i < steps.length; i++) ...[
                if (i > 0) const SizedBox(width: SchoolSpacing.xs),
                Expanded(
                  child: Container(
                    height: 4,
                    decoration: ShapeDecoration(
                      color: i <= current
                          ? colors.brandPrimary
                          : schoolTrack(colors),
                      shape: const StadiumBorder(),
                    ),
                  ),
                ),
              ],
            ],
          ),
        ),
        const SizedBox(height: SchoolSpacing.md),
        Text(
          'Step ${current + 1} of ${steps.length} · ${steps[current].title}',
          style: SchoolType.caption.copyWith(
            fontWeight: FontWeight.w600,
            color: colors.textTextPrimary,
          ),
        ),
      ],
    );
  }
}
