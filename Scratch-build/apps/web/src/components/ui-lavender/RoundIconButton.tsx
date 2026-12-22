// RoundIconButton: a round icon-only button (ref 1, top-right + and
// bell). The icon is caller-supplied SVG or text; `label` is the
// accessible name.
// States: default is the chip surface; `primary` is the brand colour
// with on-primary icon. Hover tints the surface, pressed scales
// slightly, focused shows the token outline. Disabled dims to 45%
// opacity and blocks clicks. Loading, empty and error do not apply
// (a button has no content to load).
import type { ReactNode } from 'react';

export function RoundIconButton({
  icon,
  label,
  onClick,
  disabled,
  variant = 'default',
  size = 'md',
  testId,
}: {
  icon: ReactNode;
  /** Accessible name, e.g. "Notifications". */
  label: string;
  onClick?: () => void;
  disabled?: boolean;
  variant?: 'default' | 'primary';
  size?: 'md' | 'sm';
  testId?: string;
}) {
  const dimension = size === 'sm' ? 'calc(var(--spacing-lg) * 2)' : 'var(--touch-min-target)';
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      onClick={onClick}
      disabled={disabled}
      data-testid={testId ?? 'round-icon-button'}
      className="lv-interactive lv-hoverable"
      style={{
        width: dimension,
        height: dimension,
        borderRadius: 'var(--radius-pill)',
        border: variant === 'primary' ? 'none' : '1px solid var(--color-surfaceBorder)',
        display: 'inline-flex',
        alignItems: 'center',
        justifyContent: 'center',
        cursor: disabled ? 'not-allowed' : 'pointer',
        background: variant === 'primary' ? 'var(--color-brandPrimary)' : 'var(--color-surfaceSurface)',
        color: variant === 'primary' ? 'var(--color-brandOnPrimary)' : 'var(--color-textTextPrimary)',
        fontSize: 'var(--text-body-size)',
        flexShrink: 0,
      }}
    >
      {icon}
    </button>
  );
}
