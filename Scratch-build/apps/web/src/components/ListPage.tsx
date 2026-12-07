import { useMemo, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { EmptyState, ErrorState, PageHeader, QueryState, Skeleton, useApiQuery } from './ui';
import { panelStyle } from './ui';
import type { ListResponse } from '../lib/types';

// Generic list screen: one query against a real list endpoint,
// status filter from the URL (?status=...), client-side text filter
// from ?q=..., skeleton / empty / error states, and rows that link
// to their detail route. No mock rows anywhere: an empty page from
// the server renders the empty state.
export interface Column<T> {
  header: string;
  testId?: string;
  render: (row: T) => React.ReactNode;
}

export function ListPage<T extends { id?: string }>({
  title,
  breadcrumb,
  endpoint,
  queryKey,
  columns,
  detailBase,
  statusOptions,
  emptyTitle,
  emptyBody,
  primaryAction,
  testId,
  rowKey,
}: {
  title: string;
  breadcrumb: string;
  endpoint: string;
  queryKey: (string | number | undefined)[];
  columns: Column<T>[];
  detailBase: string | null;
  statusOptions?: string[];
  emptyTitle: string;
  emptyBody: string;
  primaryAction?: React.ReactNode;
  testId: string;
  rowKey?: (row: T) => string;
}) {
  const [params, setParams] = useSearchParams();
  const status = params.get('status') ?? '';
  const q = params.get('q') ?? '';
  const [page, setPage] = useState(1);
  const query = useApiQuery<ListResponse<T>>([...queryKey, status, page], endpoint, {
    page: String(page),
    page_size: '20',
    ...(status ? { status } : {}),
  });
  const rows = useMemo(() => {
    const all = query.data?.data ?? [];
    if (!q.trim()) return all;
    const needle = q.toLowerCase();
    return all.filter((row) => JSON.stringify(row).toLowerCase().includes(needle));
  }, [query.data, q]);

  return (
    <div>
      <PageHeader title={title} breadcrumb={breadcrumb} action={primaryAction} />
      <div style={{ display: 'flex', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-lg)', flexWrap: 'wrap' }}>
        {statusOptions ? (
          <label style={{ fontSize: 'var(--text-label-size)' }}>
            Status{' '}
            <select
              data-testid="status-filter"
              value={status}
              onChange={(e) => {
                const next = new URLSearchParams(params);
                if (e.target.value) next.set('status', e.target.value);
                else next.delete('status');
                setParams(next);
                setPage(1);
              }}
              style={{ padding: 'var(--spacing-xs)', borderRadius: 'var(--radius-control)', background: 'var(--color-surfaceSurface)', color: 'inherit' }}
            >
              <option value="">All</option>
              {statusOptions.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>
          </label>
        ) : null}
        {q ? (
          <span data-testid="search-filter" style={{ fontSize: 'var(--text-label-size)', color: 'var(--color-textSecondary)' }}>
            Filtered by “{q}” <button type="button" onClick={() => { const n = new URLSearchParams(params); n.delete('q'); setParams(n); }}>Clear</button>
          </span>
        ) : null}
      </div>
      {query.isPending ? (
        <Skeleton testId="loading-skeleton" lines={6} />
      ) : query.isError ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : rows.length === 0 ? (
        <EmptyState title={emptyTitle} body={emptyBody} />
      ) : (
        <div className="table-scroll" style={panelStyle}>
          <table data-testid={testId} style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr>
                {columns.map((c) => (
                  <th key={c.header} style={{ textAlign: 'left', padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceDivider)', fontSize: 'var(--text-label-size)', color: 'var(--color-textSecondary)' }}>
                    {c.header}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={rowKey ? rowKey(row) : (row as { id: string }).id} data-testid="table-row" style={{ borderBottom: '1px solid var(--color-surfaceDivider)' }}>
                  {columns.map((c, i) => (
                    <td key={c.header} style={{ padding: 'var(--spacing-sm)', verticalAlign: 'top' }}>
                      {i === 0 && detailBase ? (
                        <Link to={`${detailBase}/${row.id}`} data-testid="row-link">
                          {c.render(row)}
                        </Link>
                      ) : (
                        c.render(row)
                      )}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
          <div style={{ display: 'flex', gap: 'var(--spacing-md)', marginTop: 'var(--spacing-md)', alignItems: 'center', fontSize: 'var(--text-caption-size)', color: 'var(--color-textSecondary)' }}>
            <span>
              Page {query.data?.pagination.page ?? page} of {query.data?.pagination.total_pages ?? 1} ·{' '}
              {query.data?.pagination.total_items ?? rows.length} items
            </span>
            <button type="button" disabled={page <= 1} onClick={() => setPage((p) => Math.max(1, p - 1))}>
              Previous
            </button>
            <button
              type="button"
              disabled={query.data ? page >= query.data.pagination.total_pages : true}
              onClick={() => setPage((p) => p + 1)}
            >
              Next
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

// A read-only detail view used by pages whose detail is a drawer or
// a page: shows the same skeleton / error / empty states.
export function DetailQuery<T>({
  query,
  emptyTitle,
  emptyBody,
  children,
}: {
  query: ReturnType<typeof useApiQuery<T>>;
  emptyTitle: string;
  emptyBody: string;
  children: (data: T) => React.ReactNode;
}) {
  return (
    <QueryState query={query} emptyTitle={emptyTitle} emptyBody={emptyBody}>
      {children}
    </QueryState>
  );
}
