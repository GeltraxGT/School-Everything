import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { api, setCsrfToken, setRefreshHandler, ApiError } from './api';
import type { LoginResponse, MeResponse, Membership } from './types';

// Auth owns the session lifecycle, mirroring the Flutter
// AuthRepository: login -> CSRF token held in memory -> me ->
// memberships -> tenant select. The access token is never stored
// in JS: the session lives in HttpOnly cookies the browser carries.
// The refresh token is likewise cookie-only on web (ADR-015
// fallback); there is no localStorage credential anywhere.

interface AuthState {
  me: MeResponse | null;
  loading: boolean;
  /** The server gave no answer on load, so we do not know who this is. */
  unreachable: boolean;
  loginError: string | null;
  login: (identifier: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  selectTenant: (membershipId: string) => Promise<void>;
  refreshMe: () => Promise<void>;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<MeResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [unreachable, setUnreachable] = useState(false);
  const [loginError, setLoginError] = useState<string | null>(null);

  const refreshMe = useCallback(async () => {
    try {
      const { data } = await api.get<MeResponse>('/api/v1/identity/auth/me');
      setMe(data);
      setUnreachable(false);
    } catch (err) {
      setUnreachable(!(err instanceof ApiError) || err.status === 0 || err.status >= 500);
      throw err;
    }
  }, []);

  // Single-flight refresh (CHANGES §4.3 item 3): the refresh token
  // rotates, so two concurrent POST /refresh calls race and the
  // loser fails (observed live: 500 on the second call). Every
  // caller that 401s at the same moment shares one refresh attempt.
  const refreshInFlight = useRef<Promise<boolean> | null>(null);
  const refreshSession = useCallback(async (): Promise<boolean> => {
    if (!refreshInFlight.current) {
      refreshInFlight.current = (async () => {
        try {
          const { data } = await api.postRefresh<{ csrf_token?: string }>('/api/v1/identity/auth/refresh');
          if (data.csrf_token) setCsrfToken(data.csrf_token);
          return true;
        } catch {
          return false;
        }
      })().finally(() => {
        refreshInFlight.current = null;
      });
    }
    return refreshInFlight.current;
  }, []);

  // Single-flight bootstrap (CHANGES §4.3 item 3): React StrictMode
  // runs this effect twice in dev, so a plain refreshMe() call
  // fired two concurrent GET /me on every full page load. With an
  // expired session both 401d and both POSTed /refresh at once; the
  // refresh token rotates, so the loser failed with a 500 and its
  // retry backoff kept the app on the bootstrap skeleton for
  // seconds (reproduced live). The bootstrap now fires one /me and
  // the second effect run awaits the same promise; queries stay
  // gated behind RequireAuth until it settles, exactly as before.
  const bootstrapPromise = useRef<Promise<void> | null>(null);
  useEffect(() => {
    setRefreshHandler(refreshSession);
    let cancelled = false;
    if (!bootstrapPromise.current) {
      bootstrapPromise.current = refreshMe().catch(() => undefined);
    }
    bootstrapPromise.current.finally(() => {
      if (!cancelled) setLoading(false);
    });
    return () => {
      cancelled = true;
      setRefreshHandler(null);
    };
  }, [refreshMe, refreshSession]);

  const login = useCallback(
    async (identifier: string, password: string) => {
      setLoginError(null);
      try {
        const { data } = await api.post<LoginResponse>('/api/v1/identity/auth/login', {
          identifier,
          password,
          device_label: 'Web dashboard',
        });
        if (data.csrf_token) setCsrfToken(data.csrf_token);
        await refreshMe();
      } catch (err) {
        const message =
          err instanceof ApiError
            ? err.status === 401
              ? 'Those credentials did not match. Check your email and password and try again.'
              : err.status === 0
                ? 'Could not reach the server. Check your connection.'
                : err.message
            : 'Could not reach the server. Check your connection.';
        // The login failure response carries the correlation ID:
        // the observability middleware echoes the request's
        // X-Correlation-ID header on every response, auth failures
        // included (verified live: a wrong-password login returns
        // 401 identity.invalid_credentials with the header echoed),
        // and ApiError carries it. Surface it the same way the
        // list screens do ("Reference: <id>") so support can trace
        // the failed sign-in. loginError stays a plain string
        // because Login.tsx renders it directly.
        const reference = err instanceof ApiError && err.correlationId ? ` Reference: ${err.correlationId}` : '';
        setLoginError(message + reference);
        throw err;
      }
    },
    [refreshMe],
  );

  const logout = useCallback(async () => {
    try {
      await api.post('/api/v1/identity/auth/logout');
    } catch {
      // Logout is best-effort: a dead session is dead either way.
    }
    setCsrfToken(null);
    setMe(null);
  }, []);

  const selectTenant = useCallback(
    async (membershipId: string) => {
      await api.post('/api/v1/identity/auth/tenant/select', { membership_id: membershipId });
      await refreshMe();
    },
    [refreshMe],
  );

  const value = useMemo<AuthState>(
    () => ({ me, loading, unreachable, loginError, login, logout, selectTenant, refreshMe }),
    [me, loading, unreachable, loginError, login, logout, selectTenant, refreshMe],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth must be used inside AuthProvider');
  return ctx;
}

export function activeMembership(me: MeResponse | null): Membership | null {
  if (!me || !me.active_tenant_id) return null;
  return me.memberships.find((m) => m.tenant_id === me.active_tenant_id) ?? null;
}
