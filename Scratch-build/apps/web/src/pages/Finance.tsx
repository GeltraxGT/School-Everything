import { useState } from 'react';
import { Link, useParams, useSearchParams } from 'react-router-dom';
import { ListPage, DetailQuery } from '../components/ListPage';
import { cardStyle, DetailDrawer, GroupCountTabs, MiniBars, prettyFilterValue, StatusChipRail, tableCellStyle, tableHeadStyle, ViewToggle, useListView, Pager, matchesSearch, useListQuery } from '../components/ListChrome';
import { MasonryGrid, ObjectCard, illustrationSrc, illustrations, IllustrationImg } from '../components/ui-lavender';
import { PageHeader, useApiQuery, EmptyState, ErrorState, Skeleton } from '../components/ui';
import { DataCard, Facts, FolderRow, Person, Quiet, StatusPill, TickBar, statusTone, toneFill, type Segment } from '../components/Data';
import { useInvoiceNumbers, useStudentNames } from '../components/lookups';
import { useAuth } from '../lib/auth';
import { hasAnyPermission, hasPermission } from '../lib/permissions';
import { Decide } from '../components/Actions';
import { dueLabel, formatDate, formatMoney } from '../lib/format';
import type { Concession, FeePlan, Invoice, ListResponse, Payment, Refund, Waiver } from '../lib/types';

interface Reconciliation { total_collected: number; total_invoiced: number; total_outstanding: number; total_overdue: number; currency: string }
const useReconciliation = (enabled = true) => useApiQuery<Reconciliation>(['finance', 'reconciliation'], '/api/v1/finance/reconciliation', {}, enabled);

const moneyParts = (r: Reconciliation): Segment[] => [
  { label: 'Collected', value: r.total_collected, tone: 'money', text: formatMoney(r.total_collected, r.currency) },
  { label: 'Overdue', value: r.total_overdue, tone: 'alert', text: formatMoney(r.total_overdue, r.currency) },
  { label: 'Not due yet', value: Math.max(r.total_invoiced - r.total_collected - r.total_overdue, 0), tone: 'rest', text: formatMoney(Math.max(r.total_invoiced - r.total_collected - r.total_overdue, 0), r.currency) },
];

/** School-wide money above a finance list. Families never see it,
 *  and it stays out of the way if the total cannot be read. */
function MoneySummary() {
  const { me } = useAuth();
  const recon = useReconciliation(hasAnyPermission(me, ['finance.ledger.read', 'analytics.reports.read']));
  if (!recon.data) return null;
  return (
    <DataCard title={`${formatMoney(recon.data.total_invoiced, recon.data.currency)} invoiced`} testId="money-summary">
      <TickBar segments={moneyParts(recon.data)} />
    </DataCard>
  );
}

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
      <Facts
        items={[
          { label: 'Status', value: <StatusPill status={invoice.status} /> },
          { label: 'Total', value: formatMoney(invoice.total_amount, invoice.currency) },
          { label: 'Paid', value: formatMoney(invoice.paid_amount, invoice.currency) },
          { label: 'Still due', value: formatMoney(invoice.outstanding_amount, invoice.currency) },
          { label: 'Due date', value: invoice.outstanding_amount > 0 ? `${formatDate(invoice.due_date)} (${dueLabel(invoice.due_date).toLowerCase()})` : formatDate(invoice.due_date) },
        ]}
      />
      <h3 style={{ fontWeight: 600, marginTop: 'var(--spacing-xl)' }}>What it is for</h3>
      {invoice.lines.length === 0 ? (
        <Quiet>No lines on this invoice.</Quiet>
      ) : (
        <Facts items={invoice.lines.map((l) => ({ label: l.description ?? 'Fee', value: formatMoney(l.amount, invoice.currency) }))} />
      )}
      <p style={{ marginTop: 'var(--spacing-lg)' }}>
        <Link to={`/students/${invoice.student_id}`}>Open student profile ›</Link>
      </p>
    </div>
  );
}

export function InvoiceDetailPage() {
  const { id } = useParams();
  const query = useApiQuery<Invoice>(['invoice', id], `/api/v1/finance/invoices/${id}`);
  return (
    <div>
      <PageHeader title="Invoice" breadcrumb="Finance › Invoices › Detail" />
      <div style={cardStyle}>
        <DetailQuery query={query} emptyTitle="Invoice not found" emptyBody="The invoice may have been voided, or the link is stale.">
          {(inv) => <InvoiceDetailContent invoice={inv} />}
        </DetailQuery>
      </div>
    </div>
  );
}

export function InvoicesPage() {
  const [params, setParams] = useSearchParams();
  const status = params.get('status') ?? '';
  const q = params.get('q') ?? '';
  const [page, setPage] = useState(1);
  const studentId = params.get('student_id') ?? '';
  const [drawerId, setDrawerId] = useState<string | null>(null);
  const [view, setView] = useListView('/finance/invoices');
  const query = useListQuery<Invoice>(['invoices', status, studentId], '/api/v1/finance/invoices', { status: status || undefined, student_id: studentId || undefined }, page, q);
  const drawerQuery = useApiQuery<Invoice>(['invoice', drawerId ?? undefined], `/api/v1/finance/invoices/${drawerId ?? ''}`, {}, drawerId !== null);
  const loaded = query.data?.data ?? [];
  const studentLabel = useStudentNames(loaded.map((inv) => inv.student_id));
  const invoices = q ? loaded.filter((inv) => matchesSearch(`${inv.invoice_number} ${studentLabel(inv.student_id)}`, q)) : loaded;
  return (
    <div>
      <PageHeader title="Invoices" breadcrumb="Finance › Invoices" />
      <GroupCountTabs activeTo="/finance/invoices" />
      {studentId ? null : <div style={{ marginBottom: 'var(--spacing-xl)' }}><MoneySummary /></div>}
      <StatusChipRail endpoint="/api/v1/finance/invoices" param="status" options={['draft', 'issued', 'partially_paid', 'paid', 'overdue', 'void']} onFilterChange={() => setPage(1)} />
      <div style={{ display: 'flex', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-lg)', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between' }}>
        <p style={{ color: 'var(--color-textTextSecondary)', margin: 0 }}>
          {status ? <>Filtered: status = {status}. </> : null}
          {studentId ? <>Filtered: one student. </> : null}
          {status || studentId ? <Link to="/finance/invoices" onClick={() => setPage(1)}>Show all ›</Link> : null}
          {q ? <span data-testid="search-filter">Filtered by “{q}” <button type="button" className="btn" onClick={() => { const n = new URLSearchParams(params); n.delete('q'); setParams(n); }}>Clear</button></span> : null}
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
              linkSubtitle={`${studentLabel(inv.student_id)}, ${inv.outstanding_amount > 0 ? `${formatMoney(inv.outstanding_amount, inv.currency)} due, ${dueLabel(inv.due_date).toLowerCase()}` : 'nothing to pay'}`}
              status={
                <MiniBars
                  bars={[
                    {
                      label: 'Paid',
                      value: inv.total_amount > 0 ? inv.paid_amount / inv.total_amount : null,
                      color: toneFill(statusTone(inv.status)),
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
        <div className="table-scroll" style={{ ...cardStyle, maxHeight: '70vh', overflowY: 'auto', padding: 0 }}>
          <table data-testid="invoices-table" style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr>
                {['Invoice', 'Student', 'Total', 'Still due', 'Due', 'Status'].map((h) => (
                  <th
                    key={h}
                    scope="col"
                    style={{ ...tableHeadStyle, position: 'sticky', top: 0, zIndex: 1, textAlign: h === 'Total' || h === 'Still due' ? 'right' : 'left', background: 'var(--color-surfaceSurface)' }}
                  >
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {invoices.map((inv) => (
                <tr key={inv.id} data-testid="table-row">
                  <td style={tableCellStyle}>
                    <button
                      type="button"
                      data-testid="row-link"
                      onClick={() => setDrawerId(inv.id)}
                      style={{ background: 'none', border: 'none', padding: 0, cursor: 'pointer', color: 'var(--color-brandPrimary)', fontWeight: 600 }}
                    >
                      {inv.invoice_number}
                    </button>
                  </td>
                  <td style={tableCellStyle} data-testid="invoice-student-name">
                    <Link to={`/students/${inv.student_id}`} style={{ color: 'inherit', textDecoration: 'none' }}><Person name={studentLabel(inv.student_id)} /></Link>
                  </td>
                  <td className="tnum" style={{ ...tableCellStyle, textAlign: 'right' }}>{formatMoney(inv.total_amount, inv.currency)}</td>
                  <td className="tnum" style={{ ...tableCellStyle, textAlign: 'right' }}>{formatMoney(inv.outstanding_amount, inv.currency)}</td>
                  <td style={{ ...tableCellStyle, whiteSpace: 'nowrap' }}>
                    {formatDate(inv.due_date)}
                    {inv.outstanding_amount > 0 ? <span className="row-sub">{dueLabel(inv.due_date)}</span> : null}
                  </td>
                  <td style={tableCellStyle}><StatusPill status={inv.status} testId="invoice-status-chip" /></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {invoices.length > 0 ? <Pager meta={q ? undefined : query.data?.pagination} shown={invoices.length} page={page} setPage={setPage} /> : null}
      <DetailDrawer testId="invoice-drawer" open={drawerId !== null} onClose={() => setDrawerId(null)} title="Invoice detail" fullPageHref={`/finance/invoices/${drawerId ?? ''}`}>
        {drawerId ? (
          <DetailQuery query={drawerQuery} emptyTitle="Invoice not found" emptyBody="The invoice may have been voided.">
            {(inv) => <InvoiceDetailContent invoice={inv} />}
          </DetailQuery>
        ) : null}
      </DetailDrawer>
    </div>
  );
}

export function FeePlansPage() {
  return (
    <ListPage<FeePlan>
      title="Fee plans" breadcrumb="Finance › Fee plans" endpoint="/api/v1/finance/fee-plans" queryKey={['fee-plans']}
      detailBase={null} emptyTitle="No fee plans" emptyBody="Create a fee plan from a fee head and schedule; plans appear here once saved." testId="fee-plans-table"
      gridCard={(p) => ({ title: p.name, subtitle: `${formatMoney(p.amount, p.currency)} in ${p.instalment_count} ${p.instalment_count === 1 ? 'payment' : 'instalments'}`, status: <StatusPill status={p.is_active ? 'active' : 'inactive'} /> })}
      columns={[
        { header: 'Plan', render: (p) => p.name },
        { header: 'Amount', render: (p) => <span className="tnum">{formatMoney(p.amount, p.currency)}</span> },
        { header: 'Instalments', render: (p) => String(p.instalment_count) },
        { header: 'Status', render: (p) => <StatusPill status={p.is_active ? 'active' : 'inactive'} /> },
      ]}
    />
  );
}

const METHODS: Record<string, string> = { upi: 'UPI' };
const methodName = (m: string) => METHODS[m] ?? prettyFilterValue(m);

function StudentLink({ id }: { id: string }) {
  const name = useStudentNames([id]);
  return <Link to={`/students/${id}`} style={{ color: 'inherit', textDecoration: 'none' }}><Person name={name(id)} /></Link>;
}

export function PaymentsPage() {
  const invoiceNumber = useInvoiceNumbers();
  return (
    <ListPage<Payment>
      title="Payments" breadcrumb="Finance › Payments" endpoint="/api/v1/finance/payments" queryKey={['payments']}
      detailBase={null} statusOptions={['recorded', 'reconciled', 'reversed']} summary={<MoneySummary />}
      emptyTitle="No payments" emptyBody="Payments recorded against invoices appear here." testId="payments-table"
      gridCard={(p) => ({ title: formatMoney(p.amount, p.currency), subtitle: `${invoiceNumber(p.invoice_id)}, ${methodName(p.method)}, ${formatDate(p.paid_at)}`, status: <StatusPill status={p.status} /> })}
      columns={[
        { header: 'Student', render: (p) => <StudentLink id={p.student_id} /> },
        { header: 'Amount', render: (p) => <span className="tabular" style={{ fontWeight: 500 }}>{formatMoney(p.amount, p.currency)}</span> },
        { header: 'Invoice', render: (p) => <Link to={`/finance/invoices/${p.invoice_id}`}>{invoiceNumber(p.invoice_id)}</Link> },
        { header: 'Method', render: (p) => methodName(p.method) },
        { header: 'Paid on', render: (p) => formatDate(p.paid_at) },
        { header: 'Status', render: (p) => <StatusPill status={p.status} /> },
      ]}
    />
  );
}

const concessionValue = (c: Concession) => (c.value_type.includes('percent') ? `${c.value}%` : formatMoney(c.value));

export function ConcessionsPage() {
  return (
    <ListPage<Concession>
      title="Concessions & Waivers" breadcrumb="Finance › Concessions & Waivers" endpoint="/api/v1/finance/concessions" queryKey={['concessions']}
      detailBase={null} emptyTitle="No concessions" emptyBody="Approved concessions and waivers appear here." testId="concessions-table"
      gridCard={(c) => ({ title: `${prettyFilterValue(c.type)}, ${concessionValue(c)}`, subtitle: c.reason, status: <StatusPill status={c.status} /> })}
      columns={[
        { header: 'Student', render: (c) => <StudentLink id={c.student_id} /> },
        { header: 'Type', render: (c) => prettyFilterValue(c.type) },
        { header: 'Value', render: (c) => <span className="tabular">{concessionValue(c)}</span> },
        { header: 'Status', render: (c) => <StatusPill status={c.status} /> },
      ]}
    />
  );
}

export function WaiversPage() {
  const invoiceNumber = useInvoiceNumbers();
  const may = hasPermission(useAuth().me, 'finance.payment.refund');
  return (
    <ListPage<Waiver>
      title="Waivers" breadcrumb="Finance › Concessions & Waivers › Waivers" endpoint="/api/v1/finance/waivers" queryKey={['waivers']}
      detailBase={null} emptyTitle="No waivers" emptyBody="Waivers requested against invoices appear here." testId="waivers-table"
      gridCard={(w) => ({ title: formatMoney(w.amount, w.currency), subtitle: `${invoiceNumber(w.invoice_id)}, ${w.reason}`, status: <StatusPill status={w.status} /> })}
      columns={[
        { header: 'Invoice', render: (w) => <Link to={`/finance/invoices/${w.invoice_id}`}>{invoiceNumber(w.invoice_id)}</Link> },
        { header: 'Amount', render: (w) => <span className="tabular">{formatMoney(w.amount, w.currency)}</span> },
        { header: 'Reason', render: (w) => w.reason },
        { header: 'Status', render: (w) => <StatusPill status={w.status} /> },
        ...(may ? [{ header: 'Decision', render: (w: Waiver) => <Decide queue="waiver" row={w} /> }] : []),
      ]}
    />
  );
}

export function RefundsPage() {
  const invoiceNumber = useInvoiceNumbers();
  const may = hasPermission(useAuth().me, 'finance.payment.refund');
  return (
    <ListPage<Refund>
      title="Refunds" breadcrumb="Finance › Refunds" endpoint="/api/v1/finance/refunds" queryKey={['refunds']}
      detailBase={null} statusOptions={['requested', 'approved', 'rejected']}
      emptyTitle="No refunds" emptyBody="Refund requests appear here; requesting one does not move money until it is approved." testId="refunds-table"
      gridCard={(r) => ({ title: formatMoney(r.amount, r.currency), subtitle: `${invoiceNumber(r.invoice_id)}, ${r.reason}`, status: <StatusPill status={r.status} /> })}
      columns={[
        { header: 'Invoice', render: (r) => <Link to={`/finance/invoices/${r.invoice_id}`}>{invoiceNumber(r.invoice_id)}</Link> },
        { header: 'Amount', render: (r) => <span className="tabular">{formatMoney(r.amount, r.currency)}</span> },
        { header: 'Reason', render: (r) => r.reason },
        { header: 'Status', render: (r) => <StatusPill status={r.status} /> },
        ...(may ? [{ header: 'Decision', render: (r: Refund) => <Decide queue="refund" row={r} /> }] : []),
      ]}
    />
  );
}

export function FinanceReportsPage() {
  const mayReport = hasPermission(useAuth().me, 'analytics.reports.read');
  const recon = useReconciliation();
  const reports = useApiQuery<ListResponse<{ id: string; name: string; scope: string }>>(['analytics', 'reports'], '/api/v1/analytics/reports', { page_size: '10' }, mayReport);
  return (
    <div>
      <PageHeader title="Finance reports" breadcrumb="Finance › Reports" />
      <GroupCountTabs activeTo="/finance/reports" />
      {recon.data ? (
        <FolderRow
          testId="finance-folders"
          folders={moneyParts(recon.data).map((p, i) => ({
            label: p.label,
            value: p.text ?? '',
            sub: ['Open payments', 'Open overdue invoices', 'Open issued invoices'][i],
            tone: p.tone,
            to: ['/finance/payments', '/finance/invoices?status=overdue', '/finance/invoices?status=issued'][i],
          }))}
        />
      ) : null}
      <div className="bento">
        <DataCard testId="reconciliation" title="Reconciliation" area="bento-full">
          {recon.isPending ? <Skeleton lines={3} /> : recon.isError ? <ErrorState error={recon.error} onRetry={() => recon.refetch()} /> : (
            <>
              <p style={{ marginBottom: 'var(--spacing-lg)' }}>
                Collected <strong className="tabular">{formatMoney(recon.data.total_collected, recon.data.currency)}</strong> of{' '}
                <span className="tabular">{formatMoney(recon.data.total_invoiced, recon.data.currency)}</span> invoiced
              </p>
              <TickBar segments={moneyParts(recon.data)} legend={false} />
            </>
          )}
        </DataCard>
        {mayReport ? <DataCard title="Saved reports" area="bento-full">
          {reports.isPending ? <Skeleton lines={2} /> : reports.isError ? (
            <ErrorState error={reports.error} onRetry={() => reports.refetch()} />
          ) : reports.data.data.length === 0 ? (
            <div data-testid="reports-grid"><Quiet>No saved reports yet.</Quiet></div>
          ) : (
            <MasonryGrid columns={3} testId="reports-grid">
              {reports.data.data.map((r) => (
                <ObjectCard key={r.id} title={r.name} linkSubtitle={prettyFilterValue(r.scope)} testId="report-card" />
              ))}
            </MasonryGrid>
          )}
        </DataCard> : null}
      </div>
    </div>
  );
}
