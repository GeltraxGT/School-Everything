// HeroPromoCard: a flat card like every other panel. Muted
// eyebrow, large headline, one call to action as a solid pill on
// the right (wraps under the text when narrow).
// States: hover and press come from lv-interactive; focus shows the
// token outline on the action. Disabled, loading, empty and error
// do not apply; the parent decides whether a promo exists at all.
import type { ReactNode } from 'react';
import { panelStyle } from '../ui';

export function HeroPromoCard({
  eyebrow,
  title,
  ctaLabel,
  href,
  onCtaClick,
  illustration,
  testId,
}: {
  eyebrow: string;
  title: string;
  ctaLabel: string;
  href?: string;
  onCtaClick?: () => void;
  /** Optional illustration rendered after the action. */
  illustration?: ReactNode;
  testId?: string;
}) {
  const cta =
    href || onCtaClick ? (
      <a
        href={href ?? '#'}
        onClick={(e) => {
          if (onCtaClick) {
            e.preventDefault();
            onCtaClick();
          }
        }}
        data-testid="hero-promo-cta"
        className="lv-interactive"
        style={{
          display: 'inline-flex',
          alignItems: 'center',
          flexShrink: 0,
          minHeight: 'var(--touch-min-target)',
          padding: '0 var(--spacing-xl)',
          borderRadius: 'var(--radius-pill)',
          background: 'var(--color-textTextPrimary)',
          color: 'var(--color-surfaceSurface)',
          fontWeight: 600,
          textDecoration: 'none',
        }}
      >
        {ctaLabel} →
      </a>
    ) : (
      <span style={{ color: 'var(--color-textTextSecondary)', fontWeight: 600 }}>{ctaLabel}</span>
    );
  return (
    <section
      data-testid={testId ?? 'hero-promo-card'}
      style={{
        ...panelStyle,
        display: 'flex',
        flexWrap: 'wrap',
        gap: 'var(--spacing-lg)',
        alignItems: 'center',
      }}
    >
      <div style={{ flex: '1 1 240px', minWidth: 0 }}>
        <div
          style={{
            fontSize: 'var(--text-label-size)',
            fontWeight: 'var(--text-label-weight)',
            letterSpacing: '0.1em',
            textTransform: 'uppercase',
            color: 'var(--color-textTextMuted)',
          }}
        >
          {eyebrow}
        </div>
        <h2 style={{ fontSize: 'var(--text-display-size)', lineHeight: 'var(--text-display-line-height)', fontWeight: 'var(--text-display-weight)', color: 'var(--color-textTextPrimary)', margin: 'var(--spacing-sm) 0 0' }}>
          {title}
        </h2>
      </div>
      {cta}
      {illustration ? <div style={{ flexShrink: 0, display: 'flex', alignItems: 'center' }}>{illustration}</div> : null}
    </section>
  );
}
