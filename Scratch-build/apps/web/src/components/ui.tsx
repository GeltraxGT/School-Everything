import { useQuery, type UseQueryResult } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import type { ReactNode } from 'react';
import { ApiError, api } from '../lib/api';

// Shared screen states (brief section 7). Every screen uses these,
// so loading is a skeleton (never a bare spinner), empty explains
// itself and names the next action, and error shows a plain message,
// a retry, and the correlation ID the server echoed.

export function useApiQuery<T>(key: (string | number | undefined)[], path: string, query: Record<string, string | undefined> = {}, enabled = true) {
  return useQuery({
    queryKey: key,
    queryFn: async () => (await api.get<T>(path, query)).data,
    enabled,
  });
}

export function Skeleton({ testId, lines = 3 }: { testId?: string; lines?: number }) {
  return (
    <div data-testid={testId ?? 'skeleton'} aria-busy="true" aria-label="Loading">
      {Array.from({ length: lines }).map((_, i) => (
        <div
          key={i}
          className="skeleton-line"
          style={{
            height: 'var(--text-body-size)',
            marginBottom: 'var(--spacing-sm)',
            borderRadius: 'var(--radius-control)',
            background: 'var(--color-surfaceBorder)',
            opacity: 0.5,
            width: `${100 - i * 12}%`,
          }}
        />
      ))}
    </div>
  );
}

export function ErrorState({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  const correlationId = error instanceof ApiError ? error.correlationId : undefined;
  const message =
    error instanceof ApiError
      ? error.status === 403
        ? 'You do not have permission to see this. If you think this is wrong, ask an administrator.'
        : error.message
      : 'Something went wrong loading this page.';
  // A transport failure (status 0: the server could not be
  // reached) gets the §6.2 offline line; a 403 gets the
  // no-permission line instead of a generic error icon.
  const illustrationSrc =
    error instanceof ApiError && error.status === 0
      ? '/illustrations/small/offline.webp'
      : error instanceof ApiError && error.status === 403
        ? '/illustrations/small/no-permission.webp'
        : undefined;
  return (
    <div data-testid="error-state" role="alert" style={panelStyle}>
      {illustrationSrc ? (
        <img src={illustrationSrc} alt="" style={{ height: 120, width: 'auto', maxWidth: '100%', objectFit: 'contain', display: 'block', marginBottom: 'var(--spacing-md)' }} />
      ) : null}
      <p style={{ margin: 0, fontWeight: 600 }}>Could not load this page</p>
      <p style={{ color: 'var(--color-textTextSecondary)', margin: 'var(--spacing-sm) 0' }}>{message}</p>
      {correlationId ? (
        <p style={{ color: 'var(--color-textTextMuted)', fontSize: 'var(--text-caption-size)' }}>
          Reference: <span className="tnum">{correlationId}</span>
        </p>
      ) : null}
      {onRetry ? (
        <button type="button" data-testid="error-retry" onClick={onRetry} style={buttonStyle}>
          Try again
        </button>
      ) : null}
    </div>
  );
}

export function EmptyState({ title, body, action, illustrationSrc }: { title: string; body: string; action?: ReactNode; illustrationSrc?: string }) {
  return (
    <div data-testid="empty-state" style={panelStyle}>
      {illustrationSrc ? (
        <img src={illustrationSrc} alt="" style={{ height: 120, width: 'auto', maxWidth: '100%', objectFit: 'contain', display: 'block', marginBottom: 'var(--spacing-md)' }} />
      ) : null}
      <p style={{ margin: 0, fontWeight: 600 }}>{title}</p>
      <p style={{ color: 'var(--color-textTextSecondary)', margin: 'var(--spacing-sm) 0' }}>{body}</p>
      {action}
    </div>
  );
}

export function NoPermission() {
  return (
    <div data-testid="no-permission" style={panelStyle}>
      <img src="/illustrations/small/no-permission.webp" alt="" style={{ filter: 'grayscale(1)', height: 120, width: 'auto', maxWidth: '100%', objectFit: 'contain', display: 'block', marginBottom: 'var(--spacing-md)' }} />
      <p style={{ margin: 0, fontWeight: 600 }}>Not available for your role</p>
      <p style={{ color: 'var(--color-textTextSecondary)', margin: 'var(--spacing-sm) 0' }}>
        This section is not part of your role. The items you can use are in the Explore menu.
      </p>
      <Link to="/home">Back to dashboard</Link>
    </div>
  );
}

/** Renders one query's four states. `children` receives the data. */
export function QueryState<T>({
  query,
  emptyTitle,
  emptyBody,
  emptyAction,
  children,
}: {
  query: UseQueryResult<T>;
  emptyTitle: string;
  emptyBody: string;
  emptyAction?: ReactNode;
  children: (data: T) => ReactNode;
}) {
  if (query.isPending) return <Skeleton testId="loading-skeleton" />;
  if (query.isError) return <ErrorState error={query.error} onRetry={() => query.refetch()} />;
  if (query.data === null || query.data === undefined) {
    return <EmptyState title={emptyTitle} body={emptyBody} action={emptyAction} />;
  }
  return <>{children(query.data)}</>;
}

export const panelStyle: React.CSSProperties = {
  background: 'var(--color-surfaceSurface)',
  border: '1px solid var(--color-surfaceBorder)',
  borderRadius: 'var(--radius-card)',
  padding: 'var(--spacing-xl)',
  boxShadow: 'var(--shadow)',
};

export const buttonStyle: React.CSSProperties = {
  background: 'var(--color-brandPrimary)',
  color: 'var(--color-brandOnPrimary)',
  border: 'none',
  borderRadius: 'var(--radius-button)',
  padding: 'var(--spacing-sm) var(--spacing-lg)',
  minHeight: 'var(--touch-min-target)',
  cursor: 'pointer',
  fontWeight: 600,
};

export function PageHeader({ title, breadcrumb, action }: { title: string; breadcrumb: string; action?: ReactNode }) {
  return (
    <header style={{ marginBottom: 'var(--spacing-xl)' }}>
      <nav aria-label="Breadcrumb" style={{ color: 'var(--color-textTextMuted)', fontSize: 'var(--text-caption-size)' }}>
        {breadcrumb}
      </nav>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 'var(--spacing-md)', flexWrap: 'wrap' }}>
        <h1 data-testid="page-title" style={{ fontSize: 'var(--text-display-size)', lineHeight: 'var(--text-display-line-height)', fontWeight: 'var(--text-display-weight)', letterSpacing: '-0.01em', margin: 'var(--spacing-xs) 0 0' }}>
          {title}
        </h1>
        {action}
      </div>
    </header>
  );
}
