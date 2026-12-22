// GlassPillNav: the floating frosted-glass pill nav (ref 6). Four
// icons and a centre text item (e.g. "MENU"). The glass is the
// surface token at partial opacity over a token blur; the shadow is
// the token floating shadow.
// States: default is the frosted pill. Hover tints an item, pressed
// scales it, focused shows the token outline. Disabled does not
// apply (hide what the role cannot use). Loading, empty and error do
// not apply; the nav is static per role.
import type { NavItem } from './types';

export type GlassPillNavItem = NavItem | { id: string; label: string; kind: 'text'; href?: string; active?: boolean };

export function GlassPillNav({
  items,
  onSelect,
  floating = true,
  testId,
}: {
  items: GlassPillNavItem[];
  onSelect?: (id: string) => void;
  /** False renders the pill in flow (e.g. inside a preview). */
  floating?: boolean;
  testId?: string;
}) {
  return (
    <nav
      data-testid={testId ?? 'glass-pill-nav'}
      aria-label="Primary"
      style={{
        display: 'inline-flex',
        gap: 'var(--spacing-xs)',
        alignItems: 'center',
        background: 'color-mix(in srgb, var(--color-surfaceSurface) 72%, transparent)',
        backdropFilter: 'blur(var(--spacing-md))',
        WebkitBackdropFilter: 'blur(var(--spacing-md))',
        borderRadius: 'var(--radius-pill)',
        padding: 'var(--spacing-sm)',
        boxShadow: 'var(--shadow)',
        border: '1px solid var(--color-surfaceBorder)',
        ...(floating
          ? {
              position: 'fixed',
              bottom: 'var(--spacing-xl)',
              left: '50%',
              transform: 'translateX(-50%)',
              zIndex: 10,
            }
          : {}),
      }}
    >
      {items.map((item) => {
        const active = item.active ?? false;
        const isText = 'kind' in item && item.kind === 'text';
        const inner = isText ? (
          <span
            style={{
              height: 'var(--touch-min-target)',
              padding: '0 var(--spacing-lg)',
              borderRadius: 'var(--radius-pill)',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              background: active ? 'var(--color-textTextPrimary)' : 'transparent',
              color: active ? 'var(--color-surfaceSurface)' : 'var(--color-textTextPrimary)',
              fontSize: 'var(--text-label-size)',
              fontWeight: 600,
              letterSpacing: '0.1em',
              textTransform: 'uppercase',
            }}
          >
            {item.label}
          </span>
        ) : (
          <span
            style={{
              width: 'var(--touch-min-target)',
              height: 'var(--touch-min-target)',
              borderRadius: 'var(--radius-pill)',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              background: active ? 'var(--color-textTextPrimary)' : 'transparent',
              color: active ? 'var(--color-surfaceSurface)' : 'var(--color-textTextSecondary)',
              fontSize: 'var(--text-body-size)',
            }}
          >
            {(item as NavItem).icon ?? item.label[0]}
          </span>
        );
        const common = {
          'aria-label': item.label,
          'aria-current': active ? ('page' as const) : undefined,
          title: item.label,
          'data-testid': `glass-nav-${item.id}`,
          className: 'lv-interactive lv-hoverable',
          style: { border: 'none', background: 'transparent', padding: 0, cursor: 'pointer', borderRadius: 'var(--radius-pill)' },
        };
        return item.href ? (
          <a key={item.id} href={item.href} onClick={() => onSelect?.(item.id)} {...common}>
            {inner}
          </a>
        ) : (
          <button key={item.id} type="button" onClick={() => onSelect?.(item.id)} {...common}>
            {inner}
          </button>
        );
      })}
    </nav>
  );
}
