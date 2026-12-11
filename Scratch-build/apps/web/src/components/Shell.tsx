import { createContext, useContext, useEffect, useMemo, useRef, useState } from 'react';
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useAuth, activeMembership } from '../lib/auth';
import { sessionRoleNames } from '../lib/permissions';
import { visibleNavGroups, type NavItem } from './nav';
import { useEntitlements } from '../pages/Owner';
import { useApiQuery } from './ui';
import { InitialsAvatar, RoundIconButton, SearchScope } from './ui-lavender';
import type { ListResponse, NotificationItem } from '../lib/types';

// Search-first shell (CHANGES §4.1, ref 7). The letter sidebar is
// gone: logo, SearchScope (scope dropdown + input + ⌘K palette),
// Explore mega menu built from nav.ts groups, bell, initials
// avatar (account menu), and a context-aware "+ New" pill. Content
// is 1280px max, centred, 32px gutters. Below 1024px the search
// collapses to an icon and Explore becomes a full-screen sheet.
// Roles, permissions and guards are unchanged: the menu renders
// exactly the role-filtered groups visibleNavGroups returns, and
// the server still enforces every permission.

export type ThemeMode = 'lavender' | 'lavender-dark' | 'light' | 'dark' | 'high-contrast';

function themeFromStored(): ThemeMode {
  const stored = localStorage.getItem('school-theme');
  return stored === 'dark' ||
    stored === 'high-contrast' ||
    stored === 'light' ||
    stored === 'lavender-dark'
    ? stored
    : 'lavender';
}

export const RoleOverrideContext = createContext<{ role: string | null; setRole: (r: string | null) => void }>({
  role: null,
  setRole: () => undefined,
});
export function useRoleOverride() {
  return useContext(RoleOverrideContext);
}

// One-line description per nav item, for the Explore mega menu.
// The label, destination and visibility still come from nav.ts.
const ITEM_DESCRIPTIONS: Record<string, string> = {
  'nav-dashboard': 'Your day at a glance',
  'nav-students': 'Enrolled students and profiles',
  'nav-staff': 'Teachers and school staff',
  'nav-guardians': 'Parents and guardians',
  'nav-admissions': 'Applications and enquiries',
  'nav-classes': 'Classes and sections',
  'nav-timetable': 'Weekly class timetable',
  'nav-attendance': 'Sessions and summaries',
  'nav-assessments': 'Assessments and marks entry',
  'nav-results': 'Report cards and results',
  'nav-fee-plans': 'Fee structures and plans',
  'nav-invoices': 'Bills, due and overdue',
  'nav-payments': 'Payments received',
  'nav-concessions': 'Concessions and waivers',
  'nav-refunds': 'Refund requests',
  'nav-finance-reports': 'Reconciliation and reports',
  'nav-hostel': 'Beds, rooms and out-passes',
  'nav-transport': 'Routes, vehicles and trips',
  'nav-library': 'Catalogue and loans',
  'nav-facilities': 'Rooms and bookings',
  'nav-announcements': 'School-wide announcements',
  'nav-messages': 'Conversations with families',
  'nav-notification-rules': 'Alert rules and templates',
  'nav-analytics': 'Dashboards and trends',
  'nav-exports': 'Report exports',
  'nav-settings': 'Institution settings',
  'nav-roles': 'Roles and permissions',
  'nav-audit': 'Audit trail',
  'nav-logs': 'System logs',
};

// One outline icon per nav group (1.5px stroke, currentColor).
function GroupIcon({ group }: { group: string }) {
  const common = { width: 18, height: 18, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 1.5, strokeLinecap: 'round' as const, strokeLinejoin: 'round' as const, 'aria-hidden': true };
  switch (group) {
    case 'People':
      return (
        <svg {...common}>
          <circle cx="9" cy="8" r="3.5" />
          <path d="M3.5 19c.8-3 3-4.5 5.5-4.5S13.7 16 14.5 19" />
          <circle cx="17" cy="9" r="2.5" />
          <path d="M16 14.7c2.3.2 3.9 1.6 4.5 4.3" />
        </svg>
      );
    case 'Academics':
      return (
        <svg {...common}>
          <path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H20v15H6.5A2.5 2.5 0 0 0 4 20.5Z" />
          <path d="M4 20.5V5.5" />
          <path d="M20 18v3H6.5" />
        </svg>
      );
    case 'Finance':
      return (
        <svg {...common}>
          <rect x="3" y="6" width="18" height="12" rx="2" />
          <circle cx="12" cy="12" r="3" />
          <path d="M6.5 9.5h.01M17.5 14.5h.01" />
        </svg>
      );
    case 'Campus':
      return (
        <svg {...common}>
          <path d="M4 20V5a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v15" />
          <path d="M16 9h3a1 1 0 0 1 1 1v10" />
          <path d="M3 20h18" />
          <path d="M8 7h2M8 11h2M8 15h2M12 7h0M12 11h0" />
        </svg>
      );
    case 'Communication':
      return (
        <svg {...common}>
          <path d="M4 6a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H9l-5 4Z" />
        </svg>
      );
    case 'Insights':
      return (
        <svg {...common}>
          <path d="M4 20V10M10 20V4M16 20v-7M21 20H3" />
        </svg>
      );
    case 'Admin':
      return (
        <svg {...common}>
          <circle cx="12" cy="12" r="3" />
          <path d="M12 2.5v3M12 18.5v3M2.5 12h3M18.5 12h3M5 5l2.1 2.1M16.9 16.9 19 19M19 5l-2.1 2.1M7.1 16.9 5 19" />
        </svg>
      );
    default:
      return (
        <svg {...common}>
          <rect x="4" y="4" width="7" height="7" rx="1.5" />
          <rect x="13" y="4" width="7" height="7" rx="1.5" />
          <rect x="4" y="13" width="7" height="7" rx="1.5" />
          <rect x="13" y="13" width="7" height="7" rx="1.5" />
        </svg>
      );
  }
}

const SEARCH_SCOPES = ['Everything', 'Students', 'Staff', 'Invoices', 'Messages', 'Audit'] as const;

// Where a scope search lands. Students and Staff filter through
// ListPage's ?q=; the other lists have no query filter, so the
// search lands on the list itself.
function destinationForScope(scope: string, query: string): string {
  const q = query.trim();
  const qs = q ? `?q=${encodeURIComponent(q)}` : '';
  switch (scope) {
    case 'Staff':
      return `/people/staff${qs}`;
    case 'Invoices':
      return '/finance/invoices';
    case 'Messages':
      return '/messages';
    case 'Audit':
      return '/admin/audit';
    case 'Students':
    case 'Everything':
    default:
      return `/students${qs}`;
  }
}

// Context-aware "+ New". Where a create wizard exists, the pill
// opens it: the fee-plan wizard on fee plans, the admit-student
// wizard on admissions. Otherwise the pill deep-links to the
// intake or list page for the current domain: the invoices list
// for a new invoice, announcements for a new notice.
function newActionForPath(pathname: string): { label: string; to: string } {
  if (pathname.startsWith('/finance/fee-plans')) return { label: 'New fee plan', to: '/finance/fee-plans/new' };
  if (pathname.startsWith('/people/admissions')) return { label: 'New student', to: '/people/admissions/new' };
  if (pathname.startsWith('/finance')) return { label: 'New invoice', to: '/finance/invoices' };
  if (pathname.startsWith('/communication') || pathname.startsWith('/messages')) return { label: 'New notice', to: '/communication/announcements' };
  return { label: 'New student', to: '/people/admissions' };
}

const bellIcon = (
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d="M18 9a6 6 0 1 0-12 0c0 6-2.5 7-2.5 7h17S18 15 18 9" />
    <path d="M10 20a2.2 2.2 0 0 0 4 0" />
  </svg>
);

const searchIcon = (
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" aria-hidden="true">
    <circle cx="11" cy="11" r="7" />
    <line x1="16.5" y1="16.5" x2="21" y2="21" />
  </svg>
);

export function Shell() {
  const { me, logout, selectTenant } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [theme, setTheme] = useState<ThemeMode>(themeFromStored);
  const [exploreOpen, setExploreOpen] = useState(false);
  const [accountOpen, setAccountOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [paletteQuery, setPaletteQuery] = useState('');
  const [paletteIndex, setPaletteIndex] = useState(0);
  const [roleOverride, setRoleOverride] = useState<string | null>(null);
  const [search, setSearch] = useState('');
  const [scope, setScope] = useState<string>('Everything');
  const [narrow, setNarrow] = useState(() => window.innerWidth < 1024);
  const paletteInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const onResize = () => setNarrow(window.innerWidth < 1024);
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  useEffect(() => {
    if (theme === 'light') document.documentElement.removeAttribute('data-theme');
    else document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('school-theme', theme);
  }, [theme]);

  // ⌘K / Ctrl+K opens the command palette; Esc closes any overlay.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setExploreOpen(false);
        setAccountOpen(false);
        setPaletteQuery('');
        setPaletteIndex(0);
        setPaletteOpen(true);
      } else if (e.key === 'Escape') {
        setExploreOpen(false);
        setAccountOpen(false);
        setPaletteOpen(false);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  useEffect(() => {
    if (paletteOpen) paletteInputRef.current?.focus();
  }, [paletteOpen]);

  // Overlays close on navigation.
  useEffect(() => {
    setExploreOpen(false);
    setAccountOpen(false);
    setPaletteOpen(false);
  }, [location.pathname, location.search]);

  const { modules } = useEntitlements();
  const groups = useMemo(() => visibleNavGroups(me, modules), [me, modules]);
  const roles = sessionRoleNames(me);
  const membership = activeMembership(me);
  // The live /me response carries no tenant_name on its
  // memberships (verified: the field is absent, not empty), so a
  // missing name must render nothing, never the word "undefined".
  // See CHANGES §4.3 item 2.
  const tenantName = membership && typeof membership.tenant_name === 'string' && membership.tenant_name.trim() !== '' ? membership.tenant_name : '';
  const unread = useApiQuery<ListResponse<NotificationItem>>(
    ['notifications', 'unread'],
    '/api/v1/notifications/inbox',
    { unread_only: 'true', page_size: '1' },
  );
  const unreadCount = unread.data?.pagination.total_items ?? 0;

  const allItems: NavItem[] = useMemo(() => groups.flatMap((g) => g.items), [groups]);
  const paletteMatches = useMemo(() => {
    const needle = paletteQuery.trim().toLowerCase();
    if (!needle) return allItems;
    return allItems.filter(
      (item) => item.label.toLowerCase().includes(needle) || (ITEM_DESCRIPTIONS[item.testId] ?? '').toLowerCase().includes(needle),
    );
  }, [allItems, paletteQuery]);
  const paletteSelection = paletteMatches[Math.min(paletteIndex, Math.max(paletteMatches.length - 1, 0))];

  const newAction = newActionForPath(location.pathname);
  const displayName = me?.user.display_name ?? '';

  const explorePanel = (sheet: boolean) => (
    <div
      data-testid={sheet ? 'explore-sheet' : 'explore-menu'}
      role="menu"
      aria-label="Explore"
      style={
        sheet
          ? { position: 'fixed', inset: 0, zIndex: 50, background: 'var(--color-surfaceBg)', overflowY: 'auto', padding: 'var(--spacing-lg)' }
          : {
              position: 'absolute',
              top: 'calc(100% + var(--spacing-sm))',
              left: 'var(--spacing-md)',
              right: 'var(--spacing-md)',
              zIndex: 50,
              background: 'var(--color-surfaceSurface)',
              border: '1px solid var(--color-surfaceBorder)',
              borderRadius: 'var(--radius-card)',
              boxShadow: 'var(--shadow)',
              padding: 'var(--spacing-lg)',
              maxHeight: '70vh',
              overflowY: 'auto',
            }
      }
    >
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 'var(--spacing-md)' }}>
        <span style={{ fontSize: 'var(--text-label-size)', fontWeight: 600, color: 'var(--color-textSecondary)', textTransform: 'uppercase', letterSpacing: '0.1em' }}>
          Explore
        </span>
        <button
          type="button"
          data-testid={sheet ? 'explore-sheet-close' : 'explore-menu-close'}
          onClick={() => setExploreOpen(false)}
          aria-label="Close menu"
          style={{ background: 'none', border: '1px solid var(--color-surfaceBorder)', borderRadius: 'var(--radius-control)', padding: 'var(--spacing-xs) var(--spacing-sm)', cursor: 'pointer', color: 'inherit' }}
        >
          Close
        </button>
      </div>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 'var(--spacing-lg)' }}>
        {groups.map((g) => (
          <div key={g.label}>
            <div style={{ fontSize: 'var(--text-caption-size)', fontWeight: 600, color: 'var(--color-textMuted)', textTransform: 'uppercase', letterSpacing: '0.1em', marginBottom: 'var(--spacing-sm)' }}>
              {g.label}
            </div>
            {g.items.map((item) => {
              const active = location.pathname === item.to || (item.to !== '/home' && location.pathname.startsWith(item.to));
              return (
                <Link
                  key={item.testId}
                  to={item.to}
                  data-testid={item.testId}
                  role="menuitem"
                  aria-current={active ? 'page' : undefined}
                  onClick={() => setExploreOpen(false)}
                  style={{
                    display: 'flex',
                    gap: 'var(--spacing-sm)',
                    alignItems: 'flex-start',
                    padding: 'var(--spacing-sm)',
                    borderRadius: 'var(--radius-control)',
                    textDecoration: 'none',
                    color: active ? 'var(--color-brandPrimary)' : 'var(--color-textTextPrimary)',
                    background: active ? 'var(--color-brandPrimaryContainer)' : 'transparent',
                    minHeight: 'var(--touch-min-target)',
                  }}
                >
                  <span style={{ flexShrink: 0, marginTop: '2px', color: 'var(--color-textSecondary)' }}>
                    <GroupIcon group={g.label} />
                  </span>
                  <span style={{ minWidth: 0 }}>
                    <span style={{ display: 'block', fontWeight: active ? 600 : 500 }}>{item.label}</span>
                    <span style={{ display: 'block', fontSize: 'var(--text-caption-size)', color: 'var(--color-textSecondary)' }}>
                      {ITEM_DESCRIPTIONS[item.testId] ?? ''}
                    </span>
                  </span>
                </Link>
              );
            })}
          </div>
        ))}
      </div>
    </div>
  );

  const accountMenu = (
    <div
      data-testid="account-menu"
      style={{
        position: 'absolute',
        top: 'calc(100% + var(--spacing-sm))',
        right: 0,
        zIndex: 50,
        background: 'var(--color-surfaceSurface)',
        border: '1px solid var(--color-surfaceBorder)',
        borderRadius: 'var(--radius-card)',
        boxShadow: 'var(--shadow)',
        padding: 'var(--spacing-md)',
        width: '280px',
      }}
    >
      <div style={{ padding: 'var(--spacing-xs) var(--spacing-sm) var(--spacing-sm)', fontWeight: 600 }}>{displayName}</div>
      <label style={{ display: 'flex', gap: 'var(--spacing-xs)', alignItems: 'center', fontSize: 'var(--text-caption-size)', padding: 'var(--spacing-xs) var(--spacing-sm)' }}>
        Campus
        <select
          data-testid="campus-switcher"
          value={me?.active_tenant_id ?? ''}
          onChange={(e) => {
            const m = me?.memberships.find((x) => x.tenant_id === e.target.value);
            if (m) void selectTenant(m.id);
          }}
          aria-label="Switch campus"
          style={{ padding: 'var(--spacing-xs)', borderRadius: 'var(--radius-control)', background: 'var(--color-surfaceBg)', color: 'inherit', flex: 1, minWidth: 0 }}
        >
          {(me?.memberships ?? []).map((m) => (
            <option key={m.id} value={m.tenant_id}>
              {m.tenant_name || 'Campus'}
            </option>
          ))}
        </select>
      </label>
      {roles.length > 1 ? (
        <label style={{ display: 'flex', gap: 'var(--spacing-xs)', alignItems: 'center', fontSize: 'var(--text-caption-size)', padding: 'var(--spacing-xs) var(--spacing-sm)' }}>
          Role
          <select
            data-testid="role-switcher"
            value={roleOverride ?? ''}
            onChange={(e) => setRoleOverride(e.target.value || null)}
            aria-label="Switch role view"
            style={{ padding: 'var(--spacing-xs)', borderRadius: 'var(--radius-control)', background: 'var(--color-surfaceBg)', color: 'inherit', flex: 1, minWidth: 0 }}
          >
            <option value="">All my roles</option>
            {roles.map((r) => (
              <option key={r} value={r}>
                {r}
              </option>
            ))}
          </select>
        </label>
      ) : null}
      <label style={{ display: 'flex', gap: 'var(--spacing-xs)', alignItems: 'center', fontSize: 'var(--text-caption-size)', padding: 'var(--spacing-xs) var(--spacing-sm)' }}>
        Theme
        <select
          data-testid="theme-switcher"
          value={theme}
          onChange={(e) => setTheme(e.target.value as ThemeMode)}
          aria-label="Colour theme"
          style={{ padding: 'var(--spacing-xs)', borderRadius: 'var(--radius-control)', background: 'var(--color-surfaceBg)', color: 'inherit', flex: 1, minWidth: 0 }}
        >
          <option value="lavender">Lavender</option>
          <option value="lavender-dark">Lavender dark</option>
          <option value="light">Light</option>
          <option value="dark">Dark</option>
          <option value="high-contrast">High contrast</option>
        </select>
      </label>
      <button
        type="button"
        data-testid="sign-out"
        onClick={() => void logout().then(() => navigate('/login'))}
        style={{ width: '100%', marginTop: 'var(--spacing-sm)', background: 'none', border: '1px solid var(--color-surfaceBorder)', borderRadius: 'var(--radius-control)', padding: 'var(--spacing-xs) var(--spacing-sm)', cursor: 'pointer', color: 'inherit' }}
      >
        Sign out
      </button>
    </div>
  );

  return (
    <RoleOverrideContext.Provider value={{ role: roleOverride, setRole: setRoleOverride }}>
      <div style={{ minHeight: '100%', display: 'flex', flexDirection: 'column', background: 'var(--color-surfaceBg)' }}>
        <header
          data-testid="app-header"
          style={{
            background: 'var(--color-surfaceSurface)',
            borderBottom: '1px solid var(--color-surfaceDivider)',
            position: 'sticky',
            top: 0,
            zIndex: 10,
          }}
        >
          <div
            style={{
              maxWidth: '1280px',
              margin: '0 auto',
              padding: 'var(--spacing-sm) var(--spacing-lg)',
              display: 'flex',
              gap: 'var(--spacing-md)',
              alignItems: 'center',
              position: 'relative',
            }}
          >
            <Link
              to="/home"
              data-testid="shell-logo"
              style={{ textDecoration: 'none', color: 'inherit', display: 'flex', alignItems: 'center', gap: 'var(--spacing-xs)', fontFamily: 'var(--font-display)', fontWeight: 700, fontSize: 'var(--text-title-size)', flexShrink: 0 }}
            >
              <span aria-hidden="true" style={{ color: 'var(--color-brandPrimary)' }}>◉</span> {tenantName || 'School Platform'}
            </Link>
            {narrow ? (
              <RoundIconButton icon={searchIcon} label="Search" testId="search-icon-button" onClick={() => { setPaletteQuery(''); setPaletteIndex(0); setPaletteOpen(true); }} />
            ) : (
              <div style={{ flex: 1, minWidth: 0 }}>
                <SearchScope
                  scopes={[...SEARCH_SCOPES]}
                  scope={scope}
                  onScopeChange={setScope}
                  value={search}
                  onChange={setSearch}
                  placeholder="Search students, invoices, staff…"
                  onSubmit={() => navigate(destinationForScope(scope, search))}
                />
              </div>
            )}
            <button
              type="button"
              data-testid="explore-menu-button"
              aria-expanded={exploreOpen}
              aria-haspopup="menu"
              onClick={() => { setExploreOpen((v) => !v); setAccountOpen(false); }}
              style={{
                background: exploreOpen ? 'var(--color-brandPrimaryContainer)' : 'none',
                border: '1px solid var(--color-surfaceBorder)',
                borderRadius: 'var(--radius-pill)',
                padding: 'var(--spacing-xs) var(--spacing-md)',
                cursor: 'pointer',
                color: 'inherit',
                fontWeight: 600,
                minHeight: 'var(--touch-min-target)',
                flexShrink: 0,
              }}
            >
              Explore ▾
            </button>
            <span style={{ position: 'relative', flexShrink: 0 }}>
              <RoundIconButton
                icon={bellIcon}
                label={`Notifications, ${unreadCount} unread`}
                testId="notifications-bell"
                onClick={() => navigate('/messages/alerts')}
              />
              {unreadCount > 0 ? (
                <span
                  aria-hidden="true"
                  style={{
                    position: 'absolute',
                    top: '-4px',
                    right: '-4px',
                    minWidth: '20px',
                    height: '20px',
                    borderRadius: 'var(--radius-pill)',
                    background: 'var(--color-statusDanger)',
                    color: 'var(--color-surfaceSurface)',
                    fontSize: 'var(--text-caption-size)',
                    fontWeight: 700,
                    display: 'inline-flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    padding: '0 var(--spacing-xs)',
                    pointerEvents: 'none',
                  }}
                >
                  {unreadCount > 99 ? '99+' : unreadCount}
                </span>
              ) : null}
            </span>
            <span style={{ position: 'relative', flexShrink: 0 }}>
              <button
                type="button"
                data-testid="account-menu-button"
                aria-label={`Account: ${displayName}`}
                aria-expanded={accountOpen}
                onClick={() => { setAccountOpen((v) => !v); setExploreOpen(false); }}
                style={{ background: 'none', border: 'none', padding: 0, cursor: 'pointer', borderRadius: 'var(--radius-pill)' }}
              >
                <InitialsAvatar name={displayName || '?'} testId="user-avatar" />
              </button>
              {accountOpen ? accountMenu : null}
            </span>
            <Link
              to={newAction.to}
              data-testid="new-action"
              style={{
                background: 'var(--color-textTextPrimary)',
                color: 'var(--color-surfaceSurface)',
                borderRadius: 'var(--radius-pill)',
                padding: 'var(--spacing-xs) var(--spacing-md)',
                textDecoration: 'none',
                fontWeight: 600,
                minHeight: 'var(--touch-min-target)',
                display: 'inline-flex',
                alignItems: 'center',
                flexShrink: 0,
              }}
            >
              + {newAction.label}
            </Link>
            {!narrow && exploreOpen ? explorePanel(false) : null}
          </div>
        </header>
        {narrow && exploreOpen ? explorePanel(true) : null}
        <main style={{ flex: 1, width: '100%', maxWidth: '1280px', margin: '0 auto', padding: 'var(--spacing-lg) var(--spacing-xl)' }}>
          <Outlet />
        </main>
        {tenantName ? (
          <footer style={{ padding: 'var(--spacing-md) var(--spacing-lg)', color: 'var(--color-textMuted)', fontSize: 'var(--text-caption-size)', textAlign: 'center' }}>
            {tenantName} · School Platform web dashboard
          </footer>
        ) : null}
        {paletteOpen ? (
          <div
            data-testid="command-palette"
            role="dialog"
            aria-label="Search"
            style={{ position: 'fixed', inset: 0, zIndex: 60, background: 'color-mix(in srgb, var(--color-textTextPrimary) 40%, transparent)', display: 'flex', alignItems: 'flex-start', justifyContent: 'center', padding: '12vh var(--spacing-md) 0' }}
            onClick={() => setPaletteOpen(false)}
          >
            <div
              style={{ background: 'var(--color-surfaceSurface)', borderRadius: 'var(--radius-card)', boxShadow: 'var(--shadow)', width: '100%', maxWidth: '560px', padding: 'var(--spacing-md)', maxHeight: '60vh', overflowY: 'auto' }}
              onClick={(e) => e.stopPropagation()}
            >
              <input
                ref={paletteInputRef}
                data-testid="command-palette-input"
                value={paletteQuery}
                onChange={(e) => { setPaletteQuery(e.target.value); setPaletteIndex(0); }}
                onKeyDown={(e) => {
                  if (e.key === 'ArrowDown') { e.preventDefault(); setPaletteIndex((i) => Math.min(i + 1, paletteMatches.length - 1)); }
                  else if (e.key === 'ArrowUp') { e.preventDefault(); setPaletteIndex((i) => Math.max(i - 1, 0)); }
                  else if (e.key === 'Enter' && paletteSelection) { setPaletteOpen(false); navigate(paletteSelection.to); }
                }}
                placeholder="Search pages, students, invoices…"
                aria-label="Search pages"
                style={{ width: '100%', padding: 'var(--spacing-sm)', borderRadius: 'var(--radius-control)', border: '1px solid var(--color-surfaceBorder)', background: 'var(--color-surfaceBg)', color: 'inherit', fontSize: 'var(--text-body-size)' }}
              />
              <div role="listbox" aria-label="Pages" style={{ marginTop: 'var(--spacing-sm)' }}>
                {paletteMatches.length === 0 ? (
                  <p style={{ color: 'var(--color-textSecondary)', padding: 'var(--spacing-sm)' }}>No pages match that search.</p>
                ) : (
                  paletteMatches.map((item, i) => (
                    <Link
                      key={item.testId}
                      to={item.to}
                      data-testid={`palette-${item.testId}`}
                      role="option"
                      aria-selected={i === paletteIndex}
                      onClick={() => setPaletteOpen(false)}
                      onMouseEnter={() => setPaletteIndex(i)}
                      style={{
                        display: 'block',
                        padding: 'var(--spacing-sm)',
                        borderRadius: 'var(--radius-control)',
                        textDecoration: 'none',
                        color: 'inherit',
                        background: i === paletteIndex ? 'var(--color-brandPrimaryContainer)' : 'transparent',
                      }}
                    >
                      <span style={{ fontWeight: 600 }}>{item.label}</span>
                      <span style={{ color: 'var(--color-textSecondary)', fontSize: 'var(--text-caption-size)' }}> — {ITEM_DESCRIPTIONS[item.testId] ?? ''}</span>
                    </Link>
                  ))
                )}
              </div>
              <p style={{ color: 'var(--color-textMuted)', fontSize: 'var(--text-caption-size)', padding: 'var(--spacing-xs) var(--spacing-sm) 0' }}>
                ⌘K to open · Esc to close · Enter to go to the selected page
              </p>
            </div>
          </div>
        ) : null}
      </div>
    </RoleOverrideContext.Provider>
  );
}
