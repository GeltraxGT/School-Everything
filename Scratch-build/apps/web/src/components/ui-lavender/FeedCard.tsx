// FeedCard: a small white card in a feed (ref 3). Title, subtitle,
// one accent link label, image on the right.
// States: default is a flat white card. Hover tints the surface and
// pressed scales slightly, only when the card is a link or has
// onClick. Focused shows the token outline on the interactive
// wrapper. Disabled does not apply (hide the card instead). Loading
// renders the shared Skeleton. Empty and error do not apply; the
// feed renders those states around its cards.
import type { ReactNode } from 'react';
import { Skeleton } from '../ui';

const cardPadding = 'calc(var(--spacing-lg) + var(--spacing-xs))';

export function FeedCard({
  title,
  subtitle,
  linkLabel,
  linkHref,
  image,
  onClick,
  loading,
  testId,
}: {
  title: string;
  subtitle: string;
  linkLabel: string;
  linkHref?: string;
  /** Image or illustration on the right. */
  image?: ReactNode;
  onClick?: () => void;
  loading?: boolean;
  testId?: string;
}) {
  if (loading) {
    return (
      <div data-testid={testId ?? 'feed-card'} style={cardStyle}>
        <Skeleton lines={3} />
      </div>
    );
  }
  const link = (
    <span style={{ color: 'var(--color-textLink)', fontWeight: 600, fontSize: 'var(--text-body-size)' }}>
      {linkLabel} →
    </span>
  );
  const body = (
    <div style={{ display: 'flex', gap: 'var(--spacing-lg)', alignItems: 'center' }}>
      <div style={{ flex: 1, minWidth: 0 }}>
        <div style={{ fontSize: 'var(--text-headline-size)', fontWeight: 'var(--text-headline-weight)', color: 'var(--color-textTextPrimary)' }}>
          {title}
        </div>
        <div style={{ color: 'var(--color-textTextSecondary)', fontSize: 'var(--text-body-size)' }}>{subtitle}</div>
        <div style={{ marginTop: 'var(--spacing-sm)' }}>{linkHref ? <a href={linkHref} style={{ textDecoration: 'none' }}>{link}</a> : link}</div>
      </div>
      {image ? <div style={{ flexShrink: 0, display: 'flex', alignItems: 'center' }}>{image}</div> : null}
    </div>
  );
  if (linkHref) {
    return (
      <a
        href={linkHref}
        onClick={onClick}
        data-testid={testId ?? 'feed-card'}
        aria-label={`${title}. ${subtitle}. ${linkLabel}`}
        className="lv-interactive lv-card-btn"
        style={{ ...cardStyle, textDecoration: 'none', color: 'inherit', display: 'block' }}
      >
        {body}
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
        data-testid={testId ?? 'feed-card'}
        aria-label={`${title}. ${subtitle}. ${linkLabel}`}
        className="lv-interactive lv-card-btn"
        style={cardStyle}
      >
        {body}
      </div>
    );
  }
  return (
    <div data-testid={testId ?? 'feed-card'} style={cardStyle}>
      {body}
    </div>
  );
}

const cardStyle: React.CSSProperties = {
  background: 'var(--color-surfaceSurface)',
  borderRadius: 'var(--radius-card)',
  padding: cardPadding,
};
