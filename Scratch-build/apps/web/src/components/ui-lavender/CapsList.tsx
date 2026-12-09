// CapsList: long uppercase category rows (ref 6) with an optional
// "NEW" tag on fresh items. Reuses the shared EmptyState instead of
// inventing a second one.
// States: default is uppercase rows with a divider. Hover tints a
// linked row, pressed scales slightly, focused shows the token
// outline. Disabled does not apply (hide the row instead). Loading
// renders the shared Skeleton. Empty renders the shared EmptyState
// with the caller's title and body. Error does not apply; the parent
// renders ErrorState around the list.
import { EmptyState, Skeleton } from '../ui';

export interface CapsListRow {
  id: string;
  label: string;
  isNew?: boolean;
  href?: string;
  onClick?: () => void;
}

export function CapsList({
  rows,
  loading,
  emptyTitle,
  emptyBody,
  testId,
}: {
  rows: CapsListRow[];
  loading?: boolean;
  emptyTitle?: string;
  emptyBody?: string;
  testId?: string;
}) {
  if (loading) {
    return (
      <div data-testid={testId ?? 'caps-list'}>
        <Skeleton lines={4} />
      </div>
    );
  }
  if (rows.length === 0) {
    return (
      <div data-testid={testId ?? 'caps-list'}>
        <EmptyState title={emptyTitle ?? 'Nothing here yet'} body={emptyBody ?? 'There are no items in this list.'} />
      </div>
    );
  }
  return (
    <ul
      data-testid={testId ?? 'caps-list'}
      style={{ listStyle: 'none', margin: 0, padding: 0, background: 'var(--color-surfaceSurface)', borderRadius: 'var(--radius-card)' }}
    >
      {rows.map((row, i) => {
        const content = (
          <>
            <span
              style={{
                fontSize: 'var(--text-label-size)',
                fontWeight: 'var(--text-label-weight)',
                letterSpacing: '0.1em',
                textTransform: 'uppercase',
                color: 'var(--color-textTextPrimary)',
              }}
            >
              {row.label}
            </span>
            {row.isNew ? (
              <span
                data-testid={`caps-list-new-${row.id}`}
                style={{
                  background: 'var(--color-brandPrimaryContainer)',
                  color: 'var(--color-brandPrimary)',
                  borderRadius: 'var(--radius-pill)',
                  padding: 'var(--spacing-xs) var(--spacing-sm)',
                  fontSize: 'var(--text-label-size)',
                  fontWeight: 700,
                  letterSpacing: '0.1em',
                }}
              >
                NEW
              </span>
            ) : null}
          </>
        );
        const rowStyle: React.CSSProperties = {
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          gap: 'var(--spacing-md)',
          padding: 'var(--spacing-lg) calc(var(--spacing-lg) + var(--spacing-xs))',
          borderBottom: i === rows.length - 1 ? 'none' : '1px solid var(--color-surfaceDivider)',
        };
        if (row.href) {
          return (
            <li key={row.id}>
              <a href={row.href} onClick={row.onClick} data-testid={`caps-list-${row.id}`} className="lv-interactive lv-hoverable" style={{ ...rowStyle, textDecoration: 'none', display: 'flex' }}>
                {content}
              </a>
            </li>
          );
        }
        if (row.onClick) {
          return (
            <li key={row.id}>
              <button type="button" onClick={row.onClick} data-testid={`caps-list-${row.id}`} className="lv-interactive lv-hoverable" style={{ ...rowStyle, border: 'none', background: 'transparent', cursor: 'pointer', width: '100%', textAlign: 'left' }}>
                {content}
              </button>
            </li>
          );
        }
        return (
          <li key={row.id} data-testid={`caps-list-${row.id}`} style={rowStyle}>
            {content}
          </li>
        );
      })}
    </ul>
  );
}
