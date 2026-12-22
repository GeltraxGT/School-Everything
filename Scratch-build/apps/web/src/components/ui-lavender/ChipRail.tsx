// ChipRail: a horizontal filter-chip rail (ref 7). Each chip has a
// thumbnail, a label and a count; the selected chip is the primary
// container tint. Reuses the shared EmptyState instead of inventing
// a second one.
// States: default is unselected chips on the chip surface. Hover
// tints a chip, pressed scales slightly, focused shows the token
// outline. Disabled does not apply (hide a chip with no items
// instead of disabling it). Loading renders the shared Skeleton.
// Empty renders the shared EmptyState. Error does not apply; the
// parent renders ErrorState around the rail.
import { EmptyState, Skeleton } from '../ui';
import { formatCount } from './CountTabs';
import type { ChipItem } from './types';

export function ChipRail({
  chips,
  selectedId,
  onSelect,
  loading,
  emptyTitle,
  emptyBody,
  testId,
}: {
  chips: ChipItem[];
  selectedId?: string;
  onSelect?: (id: string) => void;
  loading?: boolean;
  emptyTitle?: string;
  emptyBody?: string;
  testId?: string;
}) {
  if (loading) {
    return (
      <div data-testid={testId ?? 'chip-rail'}>
        <Skeleton lines={1} />
      </div>
    );
  }
  if (chips.length === 0) {
    return (
      <div data-testid={testId ?? 'chip-rail'}>
        <EmptyState title={emptyTitle ?? 'No filters'} body={emptyBody ?? 'There are no filter chips for this list.'} />
      </div>
    );
  }
  return (
    <div
      data-testid={testId ?? 'chip-rail'}
      role="listbox"
      aria-label="Filters"
      style={{ display: 'flex', gap: 'var(--spacing-sm)', overflowX: 'auto', paddingBottom: 'var(--spacing-xs)' }}
    >
      {chips.map((chip) => {
        const selected = chip.id === selectedId;
        return (
          <button
            key={chip.id}
            type="button"
            role="option"
            aria-selected={selected}
            onClick={() => onSelect?.(chip.id)}
            data-testid={`chip-rail-${chip.id}`}
            className={`lv-interactive lv-hoverable${selected ? ' lv-selected' : ''}`}
            style={{
              // Selected is the black pill; the border is the same black
              // so selected and unselected chips keep the same size.
              border: `1px solid ${selected ? 'var(--color-textTextPrimary)' : 'var(--color-surfaceBorder)'}`,
              cursor: 'pointer',
              display: 'inline-flex',
              alignItems: 'center',
              gap: 'var(--spacing-sm)',
              padding: 'var(--spacing-sm) var(--spacing-lg)',
              borderRadius: 'var(--radius-pill)',
              background: selected ? 'var(--color-textTextPrimary)' : 'var(--color-surfaceSurface)',
              color: selected ? 'var(--color-surfaceSurface)' : 'var(--color-textTextPrimary)',
              fontSize: 'var(--text-body-size)',
              fontWeight: selected ? 600 : 400,
              whiteSpace: 'nowrap',
              flexShrink: 0,
              minHeight: 'var(--touch-min-target)',
            }}
          >
            {chip.thumb}
            {chip.label}
            {chip.count !== undefined ? (
              <span className="tnum" style={{ color: selected ? 'var(--color-surfaceSurface)' : 'var(--color-textTextMuted)', fontSize: 'var(--text-caption-size)' }}>
                {formatCount(chip.count)}
              </span>
            ) : null}
          </button>
        );
      })}
    </div>
  );
}
