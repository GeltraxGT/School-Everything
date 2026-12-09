// ActionDock: the white action dock of four round outline icons
// with labels (ref 4). Print, Share, Save, Send: one primary
// action per screen, four at most.
// States: default is a flat white card of round labelled actions.
// Hover tints an action, pressed scales it, focused shows the token
// outline. Disabled dims one action to 45% and blocks its click.
// Loading, empty and error do not apply; the dock is static for the
// preview it serves.
import type { ActionItem } from './types';

export function ActionDock({ actions, testId }: { actions: ActionItem[]; testId?: string }) {
  return (
    <div
      data-testid={testId ?? 'action-dock'}
      style={{
        background: 'var(--color-surfaceSurface)',
        borderRadius: 'var(--radius-card)',
        padding: 'calc(var(--spacing-lg) + var(--spacing-xs))',
        display: 'grid',
        gridTemplateColumns: `repeat(${actions.length}, 1fr)`,
        gap: 'var(--spacing-md)',
      }}
    >
      {actions.map((action) => (
        <button
          key={action.id}
          type="button"
          onClick={action.onClick}
          disabled={action.disabled}
          data-testid={`action-dock-${action.id}`}
          className="lv-interactive"
          style={{
            border: 'none',
            background: 'transparent',
            cursor: action.disabled ? 'not-allowed' : 'pointer',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            gap: 'var(--spacing-sm)',
            padding: 0,
            color: 'var(--color-textTextPrimary)',
          }}
        >
          <span
            className="lv-hoverable"
            style={{
              width: 'var(--touch-min-target)',
              height: 'var(--touch-min-target)',
              borderRadius: 'var(--radius-pill)',
              border: '1px solid var(--color-surfaceBorder)',
              background: 'var(--color-surfaceSurface)',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontSize: 'var(--text-body-size)',
            }}
          >
            {action.icon}
          </span>
          <span style={{ fontSize: 'var(--text-caption-size)', color: 'var(--color-textTextSecondary)' }}>{action.label}</span>
        </button>
      ))}
    </div>
  );
}
