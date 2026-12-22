// MasonryGrid: a masonry grid (ref 7) for report thumbnails and
// card grids. CSS columns do the masonry; each child is kept whole
// with break-inside avoid. Reuses the shared EmptyState instead of
// inventing a second one.
// States: default is the column layout. Hover, pressed, focused and
// disabled belong to the children, not the grid. Loading renders
// the shared Skeleton. Empty renders the shared EmptyState. Error
// does not apply; the parent renders ErrorState around the grid.
import type { ReactNode } from 'react';
import { EmptyState, Skeleton } from '../ui';

export function MasonryGrid({
  children,
  columns = 3,
  loading,
  emptyTitle,
  emptyBody,
  testId,
}: {
  children: ReactNode;
  columns?: number;
  loading?: boolean;
  emptyTitle?: string;
  emptyBody?: string;
  testId?: string;
}) {
  if (loading) {
    return (
      <div data-testid={testId ?? 'masonry-grid'}>
        <Skeleton lines={5} />
      </div>
    );
  }
  const items = Array.isArray(children) ? children : [children];
  if (items.length === 0) {
    return (
      <div data-testid={testId ?? 'masonry-grid'}>
        <EmptyState title={emptyTitle ?? 'Nothing here yet'} body={emptyBody ?? 'There are no cards in this grid.'} />
      </div>
    );
  }
  return (
    <div
      data-testid={testId ?? 'masonry-grid'}
      style={{ columnCount: columns, columnWidth: 200, columnGap: 'var(--spacing-lg)' }}
    >
      {items.map((child, i) => (
        <div key={i} data-testid="masonry-grid-item" style={{ breakInside: 'avoid', marginBottom: 'var(--spacing-lg)' }}>
          {child}
        </div>
      ))}
    </div>
  );
}
