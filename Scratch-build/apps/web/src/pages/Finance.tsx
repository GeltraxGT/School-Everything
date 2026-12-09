import { useState } from 'react';
import * as Dialog from '@radix-ui/react-dialog';
import { Link, useParams, useSearchParams } from 'react-router-dom';
import { ListPage, DetailQuery } from '../components/ListPage';
import { GroupCountTabs, MiniBars, StatusChipRail, ViewToggle, useListView } from '../components/ListChrome';
import { MasonryGrid, ObjectCard, illustrationSrc, illustrations, IllustrationImg } from '../components/ui-lavender';
import { PageHeader, useApiQuery, panelStyle, EmptyState, ErrorState, Skeleton } from '../components/ui';
import { formatDate, formatMoney } from '../lib/format';
import type { Concession, FeePlan, Invoice, ListResponse, Payment, Refund, Waiver } from '../lib/types';

// Finance. The invoice list opens a detail drawer (Radix Dialog,
// token-themed); the same detail is a full page at
// /finance/invoices/:id so deep links and refreshes work. From the
// detail, a link goes to the student profile, and from the profile
// links go back to attendance, results and messages: everything is
// reachable both ways.

export function InvoiceDetailContent({ invoice }: { invoice: Invoice }) {
  return (
    <div data-testid="invoice-detail">
      <h2 style={{ fontSize: 'var(--text-title-size)', marginTop: 0 }}>{invoice.invoice_number}</h2>
      <dl>
        <dt>Status</dt>
        <dd>{invoice.status}</dd>
        <dt>Total</dt>
        <dd className="tnum">{formatMoney(invoice.total_amount, invoice.currency)}</dd>
        <dt>Paid</dt>
        <dd className="tnum">{formatMoney(invoice.paid_amount, invoice.currency)}</dd>
        <dt>Outstanding</dt>
        <dd className="tnum">{formatMoney(invoice.outstanding_amount, invoice.currency)}</dd>
        <dt>Due</dt>
        <dd>{formatDate(invoice.due_date)}</dd>
      </dl>
      <p>
        Student: <Link to={`/students/${invoice.student_id}`}>Open student profile ›</Link>
      </p>
      <h3>Lines</h3>
      {invoice.lines.length === 0 ? (
        <p style={{ color: 'var(--color-textSecondary)' }}>No lines on this invoice.</p>
      ) : (
        <ul>
          {invoice.lines.map((l, i) => (
            <li key={i}>
              {l.description ?? l.fee_head_id ?? 'Line'} — <span className="tnum">{formatMoney(l.amount, invoice.currency)}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

export function InvoiceDetailPage() {
  const { id } = useParams();
  const query = useApiQuery<Invoice>(['invoice', id], `/api/v1/finance/invoices/${id}`);
  return (
    <div>
      <PageHeader title="Invoice" breadcrumb="Finance › Invoices › Detail" />
      <div style={panelStyle}>
        <DetailQuery query={query} emptyTitle="Invoice not found" emptyBody="The invoice may have been voided, or the link is stale.">
          {(inv) => <InvoiceDetailContent invoice={inv} />}
        </DetailQuery>
      </div>
    </div>
  );
}

export function InvoicesPage() {
  const [params] = useSearchParams();
  const status = params.get('status') ?? '';
  const studentId = params.get('student_id') ?? '';
  const [drawerId, setDrawerId] = useState<string | null>(null);
  const [view, setView] = useListView('/finance/invoices');
  const query = useApiQuery<ListResponse<Invoice>>(
    ['invoices', status, studentId],
    '/api/v1/finance/invoices',
    { status: status || undefined, student_id: studentId || undefined, page_size: '20' },
  );
  const drawerQuery = useApiQuery<Invoice>(['invoice', drawerId ?? undefined], `/api/v1/finance/invoices/${drawerId ?? ''}`, {}, drawerId !== null);
  const invoices = query.data?.data ?? [];
  return (
    <div>
      <PageHeader title="Invoices" breadcrumb="Finance › Invoices" />
      <GroupCountTabs activeTo="/finance/invoices" />
      <StatusChipRail endpoint="/api/v1/finance/invoices" param="status" options={['draft', 'issued', 'partially_paid', 'paid', 'overdue', 'void']} />
      <div style={{ display: 'flex', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-lg)', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between' }}>
        <p style={{ color: 'var(--color-textSecondary)', margin: 0 }}>
          {status ? <>Filtered: status = {status}. </> : null}
          {studentId ? <>Filtered: one student. </> : null}
          <Link to="/finance/invoices?status=overdue">Overdue only ›</Link>
        </p>
        <ViewToggle view={view} onChange={setView} />
      </div>
      {query.isPending ? <Skeleton testId="loading-skeleton" lines={6} /> : query.isError ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : invoices.length === 0 ? (
        <EmptyState title="No invoices match" body="Try clearing the status filter, or check back after the next fee schedule runs." />
      ) : view === 'grid' ? (
        <div data-testid="invoices-grid" style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 'var(--spacing-lg)' }}>
          {invoices.map((inv) => (
            <ObjectCard
              key={inv.id}
              title={inv.invoice_number}
              linkSubtitle={`${formatMoney(inv.outstanding_amount, inv.currency)} outstanding · Due ${formatDate(inv.due_date)} · ${inv.status}`}
              status={
                <MiniBars
                  bars={[
                    {
                      label: 'Paid',
                      value: inv.total_amount > 0 ? inv.paid_amount / inv.total_amount : null,
                      color: inv.status === 'overdue' ? 'var(--color-statusDanger)' : 'var(--color-subjectsScience)',
                    },
                  ]}
                />
              }
              onClick={() => setDrawerId(inv.id)}
              trailing={<IllustrationImg src={illustrationSrc(illustrations.fees)} alt="Fee invoice illustration" height={72} />}
              testId="grid-card"
            />
          ))}
        </div>
      ) : (
        <div className="table-scroll" style={panelStyle}>
          <table data-testid="invoices-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr>
                {['Invoice', 'Student', 'Total', 'Paid', 'Outstanding', 'Due', 'Status'].map((h) => (
                  <th key={h} style={{ textAlign: 'left', padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceDivider)', fontSize: 'var(--text-label-size)', color: 'var(--color-textSecondary)' }}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {invoices.map((inv) => (
                <tr key={inv.id} data-testid="table-row" style={{ borderBottom: '1px solid var(--color-surfaceDivider)' }}>
                  <td style={{ padding: 'var(--spacing-sm)' }}>
                    <button
                      type="button"
                      data-testid="row-link"
                      onClick={() => setDrawerId(inv.id)}
                      style={{ background: 'none', border: 'none', padding: 0, cursor: 'pointer', color: 'var(--color-brandPrimary)', fontWeight: 600 }}
                    >
                      {inv.invoice_number}
                    </button>
                  </td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>
                    <Link to={`/students/${inv.student_id}`}>{inv.student_id.slice(0, 8)}…</Link>
                  </td>
                  <td className="tnum" style={{ padding: 'var(--spacing-sm)' }}>{formatMoney(inv.total_amount, inv.currency)}</td>
                  <td className="tnum" style={{ padding: 'var(--spacing-sm)' }}>{formatMoney(inv.paid_amount, inv.currency)}</td>
                  <td className="tnum" style={{ padding: 'var(--spacing-sm)' }}>{formatMoney(inv.outstanding_amount, inv.currency)}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{formatDate(inv.due_date)}</td>
                  <td style={{ padding: 'var(--spacing-sm)' }}>{inv.status}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <Dialog.Root open={drawerId !== null} onOpenChange={(open) => { if (!open) setDrawerId(null); }}>
        <Dialog.Portal>
          <Dialog.Overlay style={{ position: 'fixed', inset: 0, background: 'color-mix(in srgb, var(--color-textTextPrimary) 40%, transparent)' }} />
          <Dialog.Content
            data-testid="invoice-drawer"
            aria-label="Invoice detail"
            style={{ position: 'fixed', top: 0, right: 0, bottom: 0, width: 'min(480px, 100vw)', background: 'var(--color-surfaceSurface)', borderLeft: '1px solid var(--color-surfaceBorder)', padding: 'var(--spacing-lg)', overflowY: 'auto', boxShadow: 'var(--shadow)' }}
          >
            <Dialog.Title style={{ fontSize: 'var(--text-headline-size)' }}>Invoice detail</Dialog.Title>
            {drawerId ? (
              <DetailQuery query={drawerQuery} emptyTitle="Invoice not found" emptyBody="The invoice may have been voided.">
                {(inv) => <InvoiceDetailContent invoice={inv} />}
              </DetailQuery>
            ) : null}
            <p>
              <Link to={drawerId ? `/finance/invoices/${drawerId}` : '/finance/invoices'}>Open as a full page ›</Link>
            </p>
            <Dialog.Close asChild>
              <button type="button" data-testid="drawer-close" style={{ marginTop: 'var(--spacing-md)' }}>Close</button>
            </Dialog.Close>
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    </div>
  );
}

export function FeePlansPage() {
  return (
    <ListPage<FeePlan>
      title="Fee plans" breadcrumb="Finance › Fee plans" endpoint="/api/v1/finance/fee-plans" queryKey={['fee-plans']}
      detailBase={null} emptyTitle="No fee plans" emptyBody="Create a fee plan from a fee head and schedule; plans appear here once saved." testId="fee-plans-table"
      gridCard={(p) => ({ title: p.name, subtitle: `${formatMoney(p.amount, p.currency)} · ${p.instalment_count} instalments · ${p.is_active ? 'Active' : 'Inactive'}` })}
      columns={[
        { header: 'Plan', render: (p) => p.name },
        { header: 'Amount', render: (p) => <span className="tnum">{formatMoney(p.amount, p.currency)}</span> },
        { header: 'Instalments', render: (p) => String(p.instalment_count) },
        { header: 'Active', render: (p) => (p.is_active ? 'Yes' : 'No') },
      ]}
    />
  );
}

export function PaymentsPage() {
  return (
    <ListPage<Payment>
      title="Payments" breadcrumb="Finance › Payments" endpoint="/api/v1/finance/payments" queryKey={['payments']}
      detailBase={null} statusOptions={['recorded', 'reconciled', 'reversed']}
      emptyTitle="No payments" emptyBody="Payments recorded against invoices appear here." testId="payments-table"
      gridCard={(p) => ({ title: `Payment ${p.id.slice(0, 8)}`, subtitle: `${formatMoney(p.amount, p.currency)} · ${p.method} · ${p.status}` })}
      columns={[
        { header: 'Payment', render: (p) => p.id.slice(0, 8) },
        { header: 'Invoice', render: (p) => <Link to={`/finance/invoices/${p.invoice_id}`}>{p.invoice_id.slice(0, 8)}…</Link> },
        { header: 'Amount', render: (p) => <span className="tnum">{formatMoney(p.amount, p.currency)}</span> },
        { header: 'Method', render: (p) => p.method },
        { header: 'Status', render: (p) => p.status },
        { header: 'Paid at', render: (p) => formatDate(p.paid_at) },
      ]}
    />
  );
}

export function ConcessionsPage() {
  return (
    <div>
      <ListPage<Concession>
        title="Concessions & Waivers" breadcrumb="Finance › Concessions & Waivers" endpoint="/api/v1/finance/concessions" queryKey={['concessions']}
        detailBase={null} emptyTitle="No concessions" emptyBody="Approved concessions and waivers appear here." testId="concessions-table"
        gridCard={(c) => ({ title: `Student ${c.student_id.slice(0, 8)}`, subtitle: `${c.type} · ${c.value} (${c.value_type}) · ${c.status}` })}
        columns={[
          { header: 'Student', render: (c) => <Link to={`/students/${c.student_id}`}>{c.student_id.slice(0, 8)}…</Link> },
          { header: 'Type', render: (c) => c.type },
          { header: 'Value', render: (c) => `${c.value} (${c.value_type})` },
          { header: 'Status', render: (c) => c.status },
        ]}
      />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Waivers live at <Link to="/finance/waivers">/finance/waivers</Link> (same list family, separate endpoint).
      </p>
    </div>
  );
}

export function WaiversPage() {
  return (
    <ListPage<Waiver>
      title="Waivers" breadcrumb="Finance › Concessions & Waivers › Waivers" endpoint="/api/v1/finance/waivers" queryKey={['waivers']}
      detailBase={null} emptyTitle="No waivers" emptyBody="Waivers requested against invoices appear here." testId="waivers-table"
      gridCard={(w) => ({ title: `Invoice ${w.invoice_id.slice(0, 8)}`, subtitle: `${formatMoney(w.amount, w.currency)} · ${w.reason} · ${w.status}` })}
      columns={[
        { header: 'Invoice', render: (w) => <Link to={`/finance/invoices/${w.invoice_id}`}>{w.invoice_id.slice(0, 8)}…</Link> },
        { header: 'Amount', render: (w) => <span className="tnum">{formatMoney(w.amount, w.currency)}</span> },
        { header: 'Reason', render: (w) => w.reason },
        { header: 'Status', render: (w) => w.status },
      ]}
    />
  );
}

export function RefundsPage() {
  return (
    <ListPage<Refund>
      title="Refunds" breadcrumb="Finance › Refunds" endpoint="/api/v1/finance/refunds" queryKey={['refunds']}
      detailBase={null} statusOptions={['requested', 'approved', 'rejected']}
      emptyTitle="No refunds" emptyBody="Refund requests appear here; requesting one does not move money until it is approved." testId="refunds-table"
      gridCard={(r) => ({ title: `Invoice ${r.invoice_id.slice(0, 8)}`, subtitle: `${formatMoney(r.amount, r.currency)} · ${r.reason} · ${r.status}` })}
      columns={[
        { header: 'Invoice', render: (r) => <Link to={`/finance/invoices/${r.invoice_id}`}>{r.invoice_id.slice(0, 8)}…</Link> },
        { header: 'Amount', render: (r) => <span className="tnum">{formatMoney(r.amount, r.currency)}</span> },
        { header: 'Reason', render: (r) => r.reason },
        { header: 'Status', render: (r) => r.status },
      ]}
    />
  );
}

export function FinanceReportsPage() {
  const recon = useApiQuery<{ total_collected: number; total_invoiced: number; total_outstanding: number; currency: string }>(
    ['finance', 'reconciliation'],
    '/api/v1/finance/reconciliation',
  );
  const reports = useApiQuery<ListResponse<{ id: string; name: string; status: string }>>(['analytics', 'reports'], '/api/v1/analytics/reports', { page_size: '10' });
  return (
    <div>
      <PageHeader title="Finance reports" breadcrumb="Finance › Reports" />
      <GroupCountTabs activeTo="/finance/reports" />
      <section data-testid="reconciliation" style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Reconciliation</h2>
        {recon.isPending ? <Skeleton lines={3} /> : recon.isError ? <ErrorState error={recon.error} onRetry={() => recon.refetch()} /> : recon.data ? (
          <p>
            Collected <span className="tnum">{formatMoney(recon.data.total_collected, recon.data.currency)}</span> of{' '}
            <span className="tnum">{formatMoney(recon.data.total_invoiced, recon.data.currency)}</span> invoiced;{' '}
            <span className="tnum">{formatMoney(recon.data.total_outstanding, recon.data.currency)}</span> outstanding.
          </p>
        ) : null}
      </section>
      <section style={{ ...panelStyle, marginTop: 'var(--spacing-lg)' }}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Saved reports</h2>
        {reports.isPending ? <Skeleton lines={2} /> : reports.isError ? (
          <ErrorState error={reports.error} onRetry={() => reports.refetch()} />
        ) : (
          <MasonryGrid
            columns={3}
            testId="reports-grid"
            emptyTitle="No saved reports yet."
            emptyBody="Saved reports appear here once a report run finishes."
          >
            {(reports.data?.data ?? []).map((r) => (
              <ObjectCard key={r.id} title={r.name} linkSubtitle={r.status} testId="report-card" />
            ))}
          </MasonryGrid>
        )}
      </section>
    </div>
  );
}
