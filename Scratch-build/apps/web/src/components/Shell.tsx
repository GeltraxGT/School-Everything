import { createContext, useContext, useEffect, useMemo, useState } from 'react';
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useAuth, activeMembership } from '../lib/auth';
import { sessionRoleNames } from '../lib/permissions';
import { visibleNavGroups } from './nav';
import { useApiQuery } from './ui';
import type { ListResponse, NotificationItem } from '../lib/types';

// Shell: grouped SideNav left, TopBar, breadcrumb, content.
// Responsive: SideNav collapses to icons under 1280px, becomes a
// drawer under 768px. Theme (lavender / lavender-dark / light / dark /
// high-contrast) comes from the tokens via data-theme on <html>; the
// choice is a UI preference stored locally, never a credential.
// Lavender is the default when nothing is stored.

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

export function Shell() {
  const { me, logout, selectTenant } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const [theme, setTheme] = useState<ThemeMode>(themeFromStored);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [roleOverride, setRoleOverride] = useState<string | null>(null);
  const [search, setSearch] = useState('');
  const [narrow, setNarrow] = useState(() => window.innerWidth < 768);
  const [iconsOnly, setIconsOnly] = useState(() => window.innerWidth < 1280 && window.innerWidth >= 768);

  useEffect(() => {
    const onResize = () => {
      setNarrow(window.innerWidth < 768);
      setIconsOnly(window.innerWidth < 1280 && window.innerWidth >= 768);
    };
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  useEffect(() => {
    if (theme === 'light') document.documentElement.removeAttribute('data-theme');
    else document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('school-theme', theme);
  }, [theme]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        document.getElementById('topbar-search')?.focus();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const groups = useMemo(() => visibleNavGroups(me), [me]);
  const roles = sessionRoleNames(me);
  const membership = activeMembership(me);
  const unread = useApiQuery<ListResponse<NotificationItem>>(
    ['notifications', 'unread'],
    '/api/v1/notifications/inbox',
    { unread_only: 'true', page_size: '1' },
  );
  const unreadCount = unread.data?.pagination.total_items ?? 0;

  const submitSearch = (e: React.FormEvent) => {
    e.preventDefault();
    if (search.trim()) navigate(`/students?q=${encodeURIComponent(search.trim())}`);
  };

  const nav = (
    <nav data-testid="sidenav" aria-label="Main" style={{ padding: 'var(--spacing-md)' }}>
      <Link to="/home" style={{ textDecoration: 'none', color: 'inherit', display: 'block', padding: 'var(--spacing-sm)', fontFamily: 'var(--font-display)', fontWeight: 700, fontSize: 'var(--text-title-size)' }}>
        {iconsOnly && !narrow ? 'S' : 'School Platform'}
      </Link>
      {groups.map((g) => (
        <div key={g.label} style={{ marginTop: 'var(--spacing-lg)' }}>
          {iconsOnly && !narrow ? null : (
            <div style={{ fontSize: 'var(--text-caption-size)', fontWeight: 600, color: 'var(--color-textMuted)', padding: '0 var(--spacing-sm) var(--spacing-xs)' }}>
              {g.label}
            </div>
          )}
          {g.items.map((item) => {
            const active = location.pathname === item.to || (item.to !== '/home' && location.pathname.startsWith(item.to));
            return (
              <Link
                key={item.testId}
                to={item.to}
                data-testid={item.testId}
                aria-current={active ? 'page' : undefined}
                onClick={() => setDrawerOpen(false)}
                title={item.label}
                style={{
                  display: 'block',
                  padding: 'var(--spacing-sm)',
                  borderRadius: 'var(--radius-control)',
                  textDecoration: 'none',
                  color: active ? 'var(--color-brandPrimary)' : 'var(--color-textTextPrimary)',
                  background: active ? 'var(--color-brandPrimaryContainer)' : 'transparent',
                  fontWeight: active ? 600 : 400,
                  minHeight: 'var(--touch-min-target)',
                }}
              >
                {iconsOnly && !narrow ? item.label.slice(0, 1) : item.label}
              </Link>
            );
          })}
        </div>
      ))}
    </nav>
  );

  return (
    <RoleOverrideContext.Provider value={{ role: roleOverride, setRole: setRoleOverride }}>
      <div style={{ display: 'flex', minHeight: '100%' }}>
        {narrow ? (
          drawerOpen ? (
            <div
              data-testid="sidenav-drawer"
              style={{ position: 'fixed', inset: 0, zIndex: 50, background: 'var(--color-surfaceBg)', overflowY: 'auto' }}
            >
              <button type="button" onClick={() => setDrawerOpen(false)} style={{ margin: 'var(--spacing-md)' }}>
                Close menu
              </button>
              {nav}
            </div>
          ) : null
        ) : (
          <aside
            style={{
              width: iconsOnly ? '64px' : '248px',
              flexShrink: 0,
              borderRight: '1px solid var(--color-surfaceBorder)',
              background: 'var(--color-surfaceSurface)',
              position: 'sticky',
              top: 0,
              height: '100vh',
              overflowY: 'auto',
            }}
          >
            {nav}
          </aside>
        )}
        <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column' }}>
          <header
            style={{
              display: 'flex',
              gap: 'var(--spacing-md)',
              alignItems: 'center',
              padding: 'var(--spacing-sm) var(--spacing-lg)',
              borderBottom: '1px solid var(--color-surfaceDivider)',
              background: 'var(--color-surfaceSurface)',
              position: 'sticky',
              top: 0,
              zIndex: 10,
              flexWrap: 'wrap',
            }}
          >
            {narrow ? (
              <button type="button" data-testid="menu-button" onClick={() => setDrawerOpen(true)} aria-label="Open menu">
                Menu
              </button>
            ) : null}
            <form onSubmit={submitSearch} role="search" style={{ flex: 1, minWidth: '160px' }}>
              <input
                id="topbar-search"
                data-testid="topbar-search"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Search students…  (⌘K)"
                aria-label="Search students"
                style={{ width: '100%', padding: 'var(--spacing-sm)', borderRadius: 'var(--radius-control)', border: '1px solid var(--color-surfaceBorder)', background: 'var(--color-surfaceBg)', color: 'inherit' }}
              />
            </form>
            <label style={{ display: 'flex', gap: 'var(--spacing-xs)', alignItems: 'center', fontSize: 'var(--text-caption-size)' }}>
              Campus
              <select
                data-testid="campus-switcher"
                value={me?.active_tenant_id ?? ''}
                onChange={(e) => {
                  const m = me?.memberships.find((x) => x.tenant_id === e.target.value);
                  if (m) void selectTenant(m.id);
                }}
                aria-label="Switch campus"
                style={{ padding: 'var(--spacing-xs)', borderRadius: 'var(--radius-control)', background: 'var(--color-surfaceBg)', color: 'inherit' }}
              >
                {(me?.memberships ?? []).map((m) => (
                  <option key={m.id} value={m.tenant_id}>
                    {m.tenant_name}
                  </option>
                ))}
              </select>
            </label>
            {roles.length > 1 ? (
              <label style={{ display: 'flex', gap: 'var(--spacing-xs)', alignItems: 'center', fontSize: 'var(--text-caption-size)' }}>
                Role
                <select
                  data-testid="role-switcher"
                  value={roleOverride ?? ''}
                  onChange={(e) => setRoleOverride(e.target.value || null)}
                  aria-label="Switch role view"
                  style={{ padding: 'var(--spacing-xs)', borderRadius: 'var(--radius-control)', background: 'var(--color-surfaceBg)', color: 'inherit' }}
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
            <label style={{ display: 'flex', gap: 'var(--spacing-xs)', alignItems: 'center', fontSize: 'var(--text-caption-size)' }}>
              Theme
              <select
                data-testid="theme-switcher"
                value={theme}
                onChange={(e) => setTheme(e.target.value as ThemeMode)}
                aria-label="Colour theme"
                style={{ padding: 'var(--spacing-xs)', borderRadius: 'var(--radius-control)', background: 'var(--color-surfaceBg)', color: 'inherit' }}
              >
                <option value="lavender">Lavender</option>
                <option value="lavender-dark">Lavender dark</option>
                <option value="light">Light</option>
                <option value="dark">Dark</option>
                <option value="high-contrast">High contrast</option>
              </select>
            </label>
            <Link to="/messages/alerts" data-testid="notifications-bell" aria-label={`Notifications, ${unreadCount} unread`} style={{ textDecoration: 'none', color: 'inherit' }}>
              🔔 {unreadCount > 0 ? `(${unreadCount})` : ''}
            </Link>
            <span data-testid="user-avatar" title={me?.user.display_name ?? ''} style={{ width: 'var(--touch-min-target)', height: 'var(--touch-min-target)', borderRadius: '50%', background: 'var(--color-brandPrimaryContainer)', color: 'var(--color-brandPrimary)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center', fontWeight: 700 }}>
              {(me?.user.display_name ?? '?').slice(0, 1).toUpperCase()}
            </span>
            <button
              type="button"
              data-testid="sign-out"
              onClick={() => void logout().then(() => navigate('/login'))}
              style={{ background: 'none', border: '1px solid var(--color-surfaceBorder)', borderRadius: 'var(--radius-control)', padding: 'var(--spacing-xs) var(--spacing-sm)', cursor: 'pointer', color: 'inherit' }}
            >
              Sign out
            </button>
          </header>
          <main style={{ padding: 'var(--spacing-lg)', maxWidth: '1200px', width: '100%', margin: '0 auto' }}>
            <Outlet />
          </main>
          <footer style={{ padding: 'var(--spacing-md) var(--spacing-lg)', color: 'var(--color-textMuted)', fontSize: 'var(--text-caption-size)' }}>
            {membership ? `${membership.tenant_name} · ` : ''}School Platform web dashboard
          </footer>
        </div>
      </div>
    </RoleOverrideContext.Provider>
  );
}
