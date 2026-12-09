// TintScaffold: the lavender canvas every restyled screen sits on.
// States: default is the tinted canvas. Hover, pressed, focused and
// disabled do not apply (layout only, never interactive). Loading,
// empty and error belong to the children, not the canvas.
import type { ReactNode } from 'react';

export function TintScaffold({ children, testId }: { children: ReactNode; testId?: string }) {
  return (
    <div
      data-testid={testId ?? 'tint-scaffold'}
      style={{
        background: 'var(--color-surfaceBg)',
        color: 'var(--color-textTextPrimary)',
        minHeight: '100%',
        padding: 'var(--spacing-lg)',
      }}
    >
      {children}
    </div>
  );
}
