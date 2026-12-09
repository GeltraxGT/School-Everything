// SettingsRow: one settings row (ref 5). Label left, value and
// chevron right, or a minus-plus stepper instead of the chevron.
// Reuses RoundIconButton for the stepper controls instead of
// duplicating a round button.
// States: default is a plain row. Hover tints the row when it is a
// link (onClick or chevron), pressed scales slightly, focused shows
// the token outline. Disabled dims the stepper controls when the
// stepper is disabled; a link row is never disabled. Loading, empty
// and error do not apply; a row always has a label, and the parent
// owns load and error states.
import { RoundIconButton } from './RoundIconButton';

export interface SettingsStepper {
  value: number;
  onDecrement: () => void;
  onIncrement: () => void;
  min?: number;
  max?: number;
  disabled?: boolean;
}

export function SettingsRow({
  label,
  value,
  onClick,
  chevron,
  stepper,
  testId,
}: {
  label: string;
  value?: string;
  onClick?: () => void;
  /** Show a chevron on the right (implies the row navigates). */
  chevron?: boolean;
  /** Minus-plus stepper instead of value plus chevron. */
  stepper?: SettingsStepper;
  testId?: string;
}) {
  const interactive = Boolean(onClick ?? chevron);
  const right = stepper ? (
    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 'var(--spacing-md)' }}>
      <RoundIconButton
        icon="−"
        label={`Decrease ${label}`}
        size="sm"
        disabled={stepper.disabled || (stepper.min !== undefined && stepper.value <= stepper.min)}
        onClick={stepper.onDecrement}
        testId="settings-stepper-decrement"
      />
      <span className="tnum" data-testid="settings-stepper-value" style={{ minWidth: 'var(--spacing-xl)', textAlign: 'center', fontWeight: 600 }}>
        {stepper.value}
      </span>
      <RoundIconButton
        icon="+"
        label={`Increase ${label}`}
        size="sm"
        disabled={stepper.disabled || (stepper.max !== undefined && stepper.value >= stepper.max)}
        onClick={stepper.onIncrement}
        testId="settings-stepper-increment"
      />
    </span>
  ) : (
    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 'var(--spacing-sm)', color: 'var(--color-textTextSecondary)' }}>
      {value ? <span>{value}</span> : null}
      {chevron || onClick ? <span aria-hidden="true">›</span> : null}
    </span>
  );
  const body = (
    <>
      <span style={{ color: 'var(--color-textTextPrimary)' }}>{label}</span>
      {right}
    </>
  );
  const rowStyle: React.CSSProperties = {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    gap: 'var(--spacing-md)',
    padding: 'var(--spacing-md) 0',
    width: '100%',
    fontSize: 'var(--text-body-size)',
  };
  if (onClick) {
    return (
      <button
        type="button"
        onClick={onClick}
        data-testid={testId ?? 'settings-row'}
        className="lv-interactive lv-hoverable"
        style={{ ...rowStyle, border: 'none', background: 'transparent', cursor: 'pointer', textAlign: 'left', borderRadius: 'var(--radius-control)' }}
      >
        {body}
      </button>
    );
  }
  return (
    <div data-testid={testId ?? 'settings-row'} className={interactive ? 'lv-interactive' : undefined} style={rowStyle}>
      {body}
    </div>
  );
}
