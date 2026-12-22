// WizardSheet: a centred white sheet with a VerticalStepper on the
// left and the step form on the right (CHANGES.md §4.2, ref 2).
// Continue is pinned at the bottom and stays disabled until the
// active step is valid; the caller owns validation, progression,
// and submission. Steps are not clickable: the flow moves only
// with Back / Continue, like the mobile stepper flows.
// States: default (stepper + form + footer); loading / error /
// empty are the caller's step bodies (Skeleton, ErrorState,
// EmptyState in the new style); the sheet itself has no loading
// variant. The overlay closes only via the caller's onClose (the
// X or a Done action), never by backdrop click, so a half-filled
// form is not lost by a stray click.
import type { ReactNode } from 'react';
import { VerticalStepper } from './VerticalStepper';
import type { StepperStep } from './types';

export function WizardSheet({
  title,
  subtitle,
  steps,
  currentStep,
  canContinue,
  continueLabel = 'Continue',
  submitting = false,
  illustrationSrc,
  onBack,
  onContinue,
  onClose,
  children,
  testId,
}: {
  title: string;
  subtitle?: string;
  steps: StepperStep[];
  currentStep: number;
  canContinue: boolean;
  continueLabel?: string;
  submitting?: boolean;
  /** §6.2 line illustration above the stepper, e.g. onboarding. */
  illustrationSrc?: string;
  onBack: () => void;
  onContinue: () => void;
  onClose: () => void;
  children: ReactNode;
  testId?: string;
}) {
  return (
    <div
      data-testid={testId ?? 'wizard-sheet'}
      role="dialog"
      aria-modal="true"
      aria-label={title}
      style={{
        position: 'fixed',
        inset: 0,
        zIndex: 50,
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: 'var(--spacing-lg)',
        background: 'color-mix(in srgb, var(--color-textTextPrimary) 40%, transparent)',
      }}
    >
      <div
        style={{
          background: 'var(--color-surfaceSurface)',
          borderRadius: 'var(--radius-sheet)',
          boxShadow: 'var(--shadow)',
          width: 'min(960px, 100%)',
          maxHeight: 'calc(100vh - var(--spacing-xxl))',
          display: 'flex',
          flexDirection: 'column',
          overflow: 'hidden',
        }}
      >
        <div
          style={{
            display: 'flex',
            alignItems: 'flex-start',
            justifyContent: 'space-between',
            gap: 'var(--spacing-md)',
            padding: 'var(--spacing-xl)',
            borderBottom: '1px solid var(--color-surfaceDivider)',
          }}
        >
          <div>
            <h2
              data-testid="wizard-title"
              style={{
                margin: 0,
                fontSize: 'var(--text-title-size)',
                lineHeight: 'var(--text-title-line-height)',
                fontWeight: 600,
              }}
            >
              {title}
            </h2>
            {subtitle ? (
              <p
                style={{
                  margin: 'var(--spacing-xs) 0 0',
                  color: 'var(--color-textTextSecondary)',
                  fontSize: 'var(--text-caption-size)',
                }}
              >
                {subtitle}
              </p>
            ) : null}
          </div>
          <button
            type="button"
            aria-label="Close wizard"
            data-testid="wizard-close"
            onClick={onClose}
            className="lv-interactive"
            style={{
              border: '1px solid var(--color-surfaceBorder)',
              background: 'var(--color-surfaceSurface)',
              color: 'var(--color-textTextPrimary)',
              borderRadius: 'var(--radius-pill)',
              width: 'var(--touch-min-target)',
              height: 'var(--touch-min-target)',
              fontSize: 'var(--text-body-size)',
              cursor: 'pointer',
              flexShrink: 0,
            }}
          >
            ✕
          </button>
        </div>
        <div
          style={{
            display: 'flex',
            gap: 'var(--spacing-xl)',
            padding: 'var(--spacing-xl)',
            overflowY: 'auto',
            flex: 1,
          }}
        >
          <div style={{ flexShrink: 0, width: '240px' }} data-testid="wizard-stepper">
            {illustrationSrc ? (
              <img src={illustrationSrc} alt="" style={{ filter: 'grayscale(1)', mixBlendMode: 'multiply', height: 120, width: 'auto', maxWidth: '100%', objectFit: 'contain', display: 'block', marginBottom: 'var(--spacing-md)' }} />
            ) : null}
            <VerticalStepper steps={steps} testId="wizard-vertical-stepper" />
          </div>
          <div style={{ flex: 1, minWidth: 0 }} data-testid="wizard-step-body">
            {children}
          </div>
        </div>
        <div
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            gap: 'var(--spacing-md)',
            padding: 'var(--spacing-xl)',
            borderTop: '1px solid var(--color-surfaceDivider)',
          }}
        >
          <button
            type="button"
            data-testid="wizard-back"
            onClick={onBack}
            className="lv-interactive"
            style={{
              border: '1px solid var(--color-surfaceBorder)',
              background: 'var(--color-surfaceSurface)',
              color: 'var(--color-textTextPrimary)',
              borderRadius: 'var(--radius-button)',
              padding: 'var(--spacing-sm) var(--spacing-lg)',
              minHeight: 'var(--touch-min-target)',
              cursor: 'pointer',
            }}
          >
            {currentStep === 0 ? 'Cancel' : 'Back'}
          </button>
          <button
            type="button"
            data-testid="wizard-continue"
            onClick={onContinue}
            disabled={!canContinue || submitting}
            className="lv-interactive"
            style={{
              border: 'none',
              background: 'var(--color-brandPrimary)',
              color: 'var(--color-brandOnPrimary)',
              borderRadius: 'var(--radius-button)',
              padding: 'var(--spacing-sm) var(--spacing-lg)',
              minHeight: 'var(--touch-min-target)',
              fontWeight: 600,
              cursor: canContinue && !submitting ? 'pointer' : 'not-allowed',
            }}
          >
            {submitting ? 'Saving…' : continueLabel}
          </button>
        </div>
      </div>
    </div>
  );
}
