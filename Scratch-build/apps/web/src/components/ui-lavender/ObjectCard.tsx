// ObjectCard: one owned object (ref 1). Title, one coloured link
// subtitle, a large trailing visual on the right, and an optional
// status slot (e.g. the four health bars on a child card).
// States: default is a flat white card. Hover tints the surface and
// pressed scales slightly, only when the card is a link or has
// onClick. Focused shows the token outline on the interactive
// wrapper. Disabled does not apply (a card is never disabled; hide
// it instead). Loading renders the shared Skeleton. Empty and error
// do not apply; the parent renders those states around the card.
import type { ReactNode } from 'react';
import { Skeleton } from '../ui';

const cardPadding = 'var(--spacing-xl)';

export function ObjectCard({
  title,
  linkSubtitle,
  linkHref,
  trailing,
  status,
  onClick,
  loading,
  testId,
}: {
  title: string;
  linkSubtitle: string;
  linkHref?: string;
  /** Trailing visual: an illustration, avatar or image. */
  trailing?: ReactNode;
  /** Optional status slot rendered under the text, e.g. health bars. */
  status?: ReactNode;
  onClick?: () => void;
  loading?: boolean;
  testId?: string;
}) {
  if (loading) {
    return (
      <div data-testid={testId ?? 'object-card'} style={cardStyle}>
        <Skeleton lines={3} />
      </div>
    );
  }
  const interactive = Boolean(linkHref ?? onClick);
  const body = (
    <>
      <div style={{ flex: 1, minWidth: 0 }}>
        <div style={{ fontSize: 'var(--text-headline-size)', fontWeight: 'var(--text-headline-weight)', color: 'var(--color-textTextPrimary)' }}>
          {title}
        </div>
        {linkHref ? (
          <a href={linkHref} style={{ color: 'var(--color-textLink)', fontSize: 'var(--text-body-size)', textDecoration: 'none' }}>
            {linkSubtitle}
          </a>
        ) : (
          <span style={{ color: 'var(--color-textLink)', fontSize: 'var(--text-body-size)' }}>{linkSubtitle}</span>
        )}
        {status ? <div style={{ marginTop: 'var(--spacing-md)' }}>{status}</div> : null}
      </div>
      {trailing ? <div style={{ flexShrink: 0, display: 'flex', alignItems: 'center' }}>{trailing}</div> : null}
    </>
  );
  const inner = (
    <div style={{ display: 'flex', gap: 'var(--spacing-lg)', alignItems: 'flex-start' }}>{body}</div>
  );
  if (linkHref) {
    return (
      <a
        href={linkHref}
        onClick={onClick}
        data-testid={testId ?? 'object-card'}
        aria-label={`${title}. ${linkSubtitle}`}
        className="lv-interactive lv-card-btn"
        style={{ ...cardStyle, textDecoration: 'none', color: 'inherit', display: 'block' }}
      >
        {inner}
      </a>
    );
  }
  if (onClick) {
    return (
      <div
        role="button"
        tabIndex={0}
        onClick={onClick}
        onKeyDown={(e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            onClick();
          }
        }}
        data-testid={testId ?? 'object-card'}
        aria-label={`${title}. ${linkSubtitle}`}
        className="lv-interactive lv-card-btn"
        style={cardStyle}
      >
        {inner}
      </div>
    );
  }
  return (
    <div data-testid={testId ?? 'object-card'} style={cardStyle} className={interactive ? 'lv-interactive lv-card-btn' : undefined}>
      {inner}
    </div>
  );
}

const cardStyle: React.CSSProperties = {
  background: 'var(--color-surfaceSurface)',
  border: '1px solid var(--color-surfaceBorder)',
  boxShadow: 'var(--shadow)',
  borderRadius: 'var(--radius-card)',
  padding: cardPadding,
};
