// VerticalStepper: guided steps (ref 2). Numbered circles joined by
// a connector line; the active step is the accent colour with a
// sub-status; done steps show a check.
// States: default shows done / active / todo. Hover and pressed do
// not apply (steps are not clickable; the flow moves with the
// Continue button). Focused does not apply for the same reason.
// Disabled does not apply. Loading, empty and error do not apply;
// a stepper with no steps renders nothing, and the parent owns
// load and error states for the flow.
import type { StepperStep } from './types';

export function VerticalStepper({ steps, testId }: { steps: StepperStep[]; testId?: string }) {
  return (
    <ol
      data-testid={testId ?? 'vertical-stepper'}
      style={{ listStyle: 'none', margin: 0, padding: 0 }}
    >
      {steps.map((step, i) => {
        const last = i === steps.length - 1;
        const circle =
          step.status === 'done' ? (
            <span
              style={{
                width: 'var(--touch-min-target)',
                height: 'var(--touch-min-target)',
                borderRadius: 'var(--radius-pill)',
                background: 'var(--color-brandPrimary)',
                color: 'var(--color-brandOnPrimary)',
                display: 'inline-flex',
                alignItems: 'center',
                justifyContent: 'center',
                fontWeight: 600,
                flexShrink: 0,
              }}
            >
              ✓
            </span>
          ) : step.status === 'active' ? (
            <span
              style={{
                width: 'var(--touch-min-target)',
                height: 'var(--touch-min-target)',
                borderRadius: 'var(--radius-pill)',
                background: 'var(--color-brandPrimary)',
                color: 'var(--color-brandOnPrimary)',
                display: 'inline-flex',
                alignItems: 'center',
                justifyContent: 'center',
                fontWeight: 600,
                flexShrink: 0,
              }}
            >
              {i + 1}
            </span>
          ) : (
            <span
              style={{
                width: 'var(--touch-min-target)',
                height: 'var(--touch-min-target)',
                borderRadius: 'var(--radius-pill)',
                background: 'var(--color-surfaceChip)',
                color: 'var(--color-textTextMuted)',
                display: 'inline-flex',
                alignItems: 'center',
                justifyContent: 'center',
                fontWeight: 600,
                flexShrink: 0,
              }}
            >
              {i + 1}
            </span>
          );
        return (
          <li key={step.id} data-testid={`stepper-step-${step.id}`} style={{ display: 'flex', gap: 'var(--spacing-md)' }}>
            <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
              {circle}
              {last ? null : (
                <span
                  aria-hidden="true"
                  style={{
                    width: 'var(--spacing-xs)',
                    flex: 1,
                    minHeight: 'var(--spacing-xl)',
                    background: step.status === 'done' ? 'var(--color-brandPrimary)' : 'var(--color-surfaceDivider)',
                    borderRadius: 'var(--radius-pill)',
                  }}
                />
              )}
            </div>
            <div style={{ paddingTop: 'var(--spacing-md)', paddingBottom: last ? 0 : 'var(--spacing-lg)' }}>
              <div
                style={{
                  fontWeight: step.status === 'active' ? 600 : 400,
                  color: step.status === 'todo' ? 'var(--color-textTextMuted)' : 'var(--color-textTextPrimary)',
                }}
              >
                {step.label}
              </div>
              {step.substatus ? (
                <div style={{ color: 'var(--color-textTextSecondary)', fontSize: 'var(--text-caption-size)' }}>{step.substatus}</div>
              ) : null}
            </div>
          </li>
        );
      })}
    </ol>
  );
}
