// HeroPromoCard: the gradient hero (ref 3). Caps eyebrow, large
// headline, one call to action, illustration overlapping the edge.
// States: default is the token hero gradient with on-primary text.
// Hover tints the action label; pressed scales slightly when the
// card has an href or onClick. Focused shows the token outline on
// the action. Disabled does not apply (a promo is never disabled;
// hide it instead). Loading, empty and error do not apply; the
// parent decides whether a promo exists at all.
import type { ReactNode } from 'react';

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
  /** Illustration rendered overlapping the right edge. */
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
        style={{ color: 'var(--color-brandOnPrimary)', fontWeight: 600, textDecoration: 'underline', textUnderlineOffset: 'var(--spacing-xs)' }}
      >
        {ctaLabel} →
      </a>
    ) : (
      <span style={{ color: 'var(--color-brandOnPrimary)', fontWeight: 600 }}>{ctaLabel}</span>
    );
  return (
    <section
      data-testid={testId ?? 'hero-promo-card'}
      style={{
        background: 'var(--gradient-hero)',
        color: 'var(--color-brandOnPrimary)',
        borderRadius: 'var(--radius-card)',
        padding: 'calc(var(--spacing-lg) + var(--spacing-xs))',
        display: 'flex',
        gap: 'var(--spacing-lg)',
        alignItems: 'center',
        overflow: 'hidden',
      }}
    >
      <div style={{ flex: 1, minWidth: 0 }}>
        <div
          style={{
            fontSize: 'var(--text-label-size)',
            fontWeight: 'var(--text-label-weight)',
            letterSpacing: '0.1em',
            textTransform: 'uppercase',
          }}
        >
          {eyebrow}
        </div>
        <h2 style={{ fontSize: 'var(--text-display-size)', lineHeight: 'var(--text-display-line-height)', fontWeight: 'var(--text-display-weight)', margin: 'var(--spacing-sm) 0' }}>
          {title}
        </h2>
        {cta}
      </div>
      {illustration ? <div style={{ flexShrink: 0, display: 'flex', alignItems: 'center' }}>{illustration}</div> : null}
    </section>
  );
}
