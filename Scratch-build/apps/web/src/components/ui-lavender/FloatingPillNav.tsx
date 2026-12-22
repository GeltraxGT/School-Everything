// FloatingPillNav: the floating pill that replaces the bottom bar
// (ref 1 and 3). Three or four icon-only items, no labels; the
// active item is an accent circle. This is the one floating element
// allowed a shadow, per the elevation rule.
// States: default floats at the bottom centre. Hover tints an item,
// pressed scales it, focused shows the token outline. Disabled
// does not apply (nav items are never disabled; hide what the role
// cannot use). Loading, empty and error do not apply; the nav is
// static per role.
import type { NavItem } from './types';

export function FloatingPillNav({
  items,
  onSelect,
  floating = true,
  testId,
}: {
  items: NavItem[];
  onSelect?: (id: string) => void;
  /** False renders the pill in flow (e.g. inside a preview). */
  floating?: boolean;
  testId?: string;
}) {
  return (
    <nav
      data-testid={testId ?? 'floating-pill-nav'}
      aria-label="Primary"
      style={{
        display: 'inline-flex',
        gap: 'var(--spacing-xs)',
        alignItems: 'center',
        background: 'var(--color-surfaceSurface)',
        borderRadius: 'var(--radius-pill)',
        padding: 'var(--spacing-sm)',
        boxShadow: 'var(--shadow)',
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
        const inner = (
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
            {item.icon ?? item.label[0]}
          </span>
        );
        const common = {
          'aria-label': item.label,
          'aria-current': active ? ('page' as const) : undefined,
          title: item.label,
          'data-testid': `pill-nav-${item.id}`,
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
