// EditorialTabs: uppercase letter-spaced text tabs (ref 6). The
// active tab is bold in the brand colour with a brand underline.
// States: default is caps text, active bold and underlined. Hover
// tints a tab, pressed scales slightly, focused shows the token
// outline. Disabled does not apply (hide a tab the role cannot
// use; never land a tab on a lock screen). Loading, empty and error
// do not apply; the tabs are static for the screen.
import type { TabItem } from './types';

export function EditorialTabs({
  tabs,
  activeId,
  onSelect,
  testId,
}: {
  tabs: TabItem[];
  activeId: string;
  onSelect?: (id: string) => void;
  testId?: string;
}) {
  return (
    <div
      data-testid={testId ?? 'editorial-tabs'}
      role="tablist"
      aria-label="Sections"
      style={{ display: 'flex', gap: 'var(--spacing-lg)', overflowX: 'auto', borderBottom: '1px solid var(--color-surfaceDivider)' }}
    >
      {tabs.map((tab) => {
        const active = tab.id === activeId;
        return (
          <button
            key={tab.id}
            type="button"
            role="tab"
            aria-selected={active}
            onClick={() => onSelect?.(tab.id)}
            data-testid={`editorial-tab-${tab.id}`}
            className="lv-interactive"
            style={{
              border: 'none',
              background: 'transparent',
              cursor: 'pointer',
              padding: 'var(--spacing-md) var(--spacing-xs)',
              fontSize: 'var(--text-label-size)',
              fontWeight: active ? 700 : 'var(--text-label-weight)',
              letterSpacing: '0.1em',
              textTransform: 'uppercase',
              color: active ? 'var(--color-brandPrimary)' : 'var(--color-textTextSecondary)',
              borderBottom: active ? 'var(--focus-width) solid var(--color-brandPrimary)' : 'var(--focus-width) solid transparent',
              marginBottom: 'calc(var(--focus-width) * -1)',
              whiteSpace: 'nowrap',
            }}
          >
            {tab.label}
          </button>
        );
      })}
    </div>
  );
}
