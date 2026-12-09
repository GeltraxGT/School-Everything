import { useMemo, useState, type ReactNode } from 'react';
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom';
import { EmptyState, ErrorState, PageHeader, QueryState, Skeleton, useApiQuery } from './ui';
import { panelStyle } from './ui';
import { DetailDrawer, GroupCountTabs, StatusChipRail, ViewToggle, useListView, type ListView } from './ListChrome';
import { MasonryGrid, ObjectCard, InitialsAvatar, avatarSrcForId, IllustrationImg } from './ui-lavender';
import type { ListResponse } from '../lib/types';

// Generic list screen, lavender restyle (CHANGES §4.2): Title ->
// CountTabs (sibling lists in the nav group, live counts) ->
// ChipRail (server-validated filter values, live counts) ->
// grid/table toggle -> the rows. The table keeps the exact
// testids, states and links it always had; the grid renders the
// same rows as ObjectCards. No mock rows anywhere: an empty page
// from the server renders the empty state.
export interface Column<T> {
  header: string;
  testId?: string;
  render: (row: T) => React.ReactNode;
}

export interface GridCardData {
  title: string;
  subtitle: string;
  /** Name for the initials avatar; omit the avatar when absent. */
  avatarName?: string;
  /** §6 object render on the right of the card, e.g. obj-library. */
  imageSrc?: string;
  /** Status slot under the text, e.g. the 4 mini health bars. */
  status?: ReactNode;
}

export function ListPage<T extends { id?: string }>({
  title,
  breadcrumb,
  endpoint,
  queryKey,
  columns,
  detailBase,
  statusOptions,
  statusParam = 'status',
  emptyTitle,
  emptyBody,
  emptyIllustrationSrc,
  primaryAction,
  testId,
  rowKey,
  gridCard,
  renderDetail,
  detailTitle,
  masonry,
  countTabs = true,
}: {
  title: string;
  breadcrumb: string;
  endpoint: string;
  queryKey: (string | number | undefined)[];
  columns: Column<T>[];
  detailBase: string | null;
  statusOptions?: string[];
  /** URL param name for the status filter; students use
   *  `enrollment_status`, everyone else uses `status`. */
  statusParam?: string;
  emptyTitle: string;
  emptyBody: string;
  /** §6.2 line illustration for the empty state, e.g. empty messages. */
  emptyIllustrationSrc?: string;
  primaryAction?: React.ReactNode;
  testId: string;
  rowKey?: (row: T) => string;
  /** Grid card per row; when absent there is no grid view. */
  gridCard?: (row: T) => GridCardData;
  /** Detail content per row; when present, a row opens the 480px
   *  drawer instead of navigating to the full page. */
  renderDetail?: (row: T) => ReactNode;
  detailTitle?: (row: T) => string;
  /** Grid view renders a MasonryGrid instead of a plain grid. */
  masonry?: boolean;
  countTabs?: boolean;
}) {
  const [params, setParams] = useSearchParams();
  const location = useLocation();
  const navigate = useNavigate();
  const status = params.get(statusParam) ?? '';
  const q = params.get('q') ?? '';
  const [page, setPage] = useState(1);
  const [view, setView] = useListView(location.pathname);
  const [drawerRow, setDrawerRow] = useState<T | null>(null);
  const query = useApiQuery<ListResponse<T>>([...queryKey, status, page], endpoint, {
    page: String(page),
    page_size: '20',
    ...(status ? { [statusParam]: status } : {}),
  });
  const rows = useMemo(() => {
    const all = query.data?.data ?? [];
    if (!q.trim()) return all;
    const needle = q.toLowerCase();
    return all.filter((row) => JSON.stringify(row).toLowerCase().includes(needle));
  }, [query.data, q]);

  const openRow = (row: T) => {
    if (renderDetail) {
      setDrawerRow(row);
    } else if (detailBase && row.id) {
      navigate(`${detailBase}/${row.id}`);
    }
  };

  const grid = (view: ListView) => {
    if (view !== 'grid' || !gridCard) return null;
    const cards = rows.map((row) => {
      const card = gridCard(row);
      const key = rowKey ? rowKey(row) : (row as { id: string }).id;
      return (
        <ObjectCard
          key={key}
          title={card.title}
          linkSubtitle={card.subtitle}
          trailing={
            card.avatarName ? (
              <InitialsAvatar name={card.avatarName} imageSrc={key ? avatarSrcForId(key) : undefined} />
            ) : card.imageSrc ? (
              <IllustrationImg src={card.imageSrc} alt="" height={72} />
            ) : undefined
          }
          status={card.status}
          onClick={renderDetail || detailBase ? () => openRow(row) : undefined}
          testId="grid-card"
        />
      );
    });
    if (masonry) {
      return (
        <MasonryGrid columns={3} testId={`${testId}-grid`}>
          {cards}
        </MasonryGrid>
      );
    }
    return (
      <div
        data-testid={`${testId}-grid`}
        style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 'var(--spacing-lg)' }}
      >
        {cards}
      </div>
    );
  };

  const table = (view: ListView) => {
    if (view !== 'table') return null;
    return (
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
                      renderDetail ? (
                        <button
                          type="button"
                          data-testid="row-link"
                          onClick={() => openRow(row)}
                          style={{ background: 'none', border: 'none', padding: 0, cursor: 'pointer', color: 'var(--color-brandPrimary)', fontWeight: 600, font: 'inherit', textAlign: 'left' }}
                        >
                          {c.render(row)}
                        </button>
                      ) : (
                        <Link to={`${detailBase}/${row.id}`} data-testid="row-link">
                          {c.render(row)}
                        </Link>
                      )
                    ) : (
                      c.render(row)
                    )}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  };

  const pagination = (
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
  );

  return (
    <div>
      <PageHeader title={title} breadcrumb={breadcrumb} action={primaryAction} />
      {countTabs ? <GroupCountTabs activeTo={location.pathname} /> : null}
      {statusOptions ? (
        <StatusChipRail endpoint={endpoint} param={statusParam} options={statusOptions} onFilterChange={() => setPage(1)} />
      ) : null}
      <div style={{ display: 'flex', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-lg)', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between' }}>
        <div style={{ display: 'flex', gap: 'var(--spacing-md)', flexWrap: 'wrap', alignItems: 'center' }}>
          {statusOptions ? (
            <label style={{ fontSize: 'var(--text-label-size)' }}>
              Status{' '}
              <select
                data-testid="status-filter"
                value={status}
                onChange={(e) => {
                  const next = new URLSearchParams(params);
                  if (e.target.value) next.set(statusParam, e.target.value);
                  else next.delete(statusParam);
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
        {gridCard ? <ViewToggle view={view} onChange={setView} /> : null}
      </div>
      {query.isPending ? (
        <Skeleton testId="loading-skeleton" lines={6} />
      ) : query.isError ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : rows.length === 0 ? (
        <EmptyState title={emptyTitle} body={emptyBody} illustrationSrc={emptyIllustrationSrc} />
      ) : (
        <>
          {table(view)}
          {grid(view)}
          {pagination}
        </>
      )}
      {renderDetail && drawerRow ? (
        <DetailDrawer
          open={drawerRow !== null}
          onClose={() => setDrawerRow(null)}
          title={detailTitle ? detailTitle(drawerRow) : title}
          fullPageHref={detailBase && drawerRow.id ? `${detailBase}/${drawerRow.id}` : undefined}
        >
          {renderDetail(drawerRow)}
        </DetailDrawer>
      ) : null}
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
