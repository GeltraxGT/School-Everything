// CountTabs: tabs that carry counts (ref 7). "Students 1,240" and
// friends; counts come from the list endpoints.
// States: default is a label plus count, active bold in brand with
// a brand underline. Hover tints a tab, pressed scales slightly,
// focused shows the token outline. Disabled does not apply (hide a
// tab the role cannot use). Loading, empty and error do not apply;
// counts of zero still render as "0", and the parent owns load and
// error states for the counts.
import type { TabItem } from './types';

export function formatCount(count: string | number): string {
  return typeof count === 'number' ? count.toLocaleString('en-IN') : count;
}

export function CountTabs({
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
      data-testid={testId ?? 'count-tabs'}
      role="tablist"
      aria-label="Categories"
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
            data-testid={`count-tab-${tab.id}`}
            className="lv-interactive"
            style={{
              border: 'none',
              background: 'transparent',
              cursor: 'pointer',
              padding: 'var(--spacing-md) var(--spacing-xs)',
              fontSize: 'var(--text-body-size)',
              fontWeight: active ? 700 : 400,
              color: active ? 'var(--color-brandPrimary)' : 'var(--color-textTextSecondary)',
              borderBottom: active ? 'var(--focus-width) solid var(--color-brandPrimary)' : 'var(--focus-width) solid transparent',
              marginBottom: 'calc(var(--focus-width) * -1)',
              whiteSpace: 'nowrap',
            }}
          >
            {tab.label}{' '}
            {tab.count !== undefined ? (
              <span className="tnum" style={{ color: active ? 'var(--color-brandPrimary)' : 'var(--color-textTextMuted)', fontWeight: 600 }}>
                {formatCount(tab.count)}
              </span>
            ) : null}
          </button>
        );
      })}
    </div>
  );
}
