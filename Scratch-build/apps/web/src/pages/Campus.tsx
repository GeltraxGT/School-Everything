import { Link } from 'react-router-dom';
import { ListPage } from '../components/ListPage';
import { PageHeader, useApiQuery, panelStyle, Skeleton, ErrorState } from '../components/ui';
import { illustrationSrc, illustrations } from '../components/ui-lavender';
import { formatPercent, formatCount } from '../lib/format';
import type { HostelDashboard, HostelOutPass, HostelRollCall, HostelVisitor } from '../lib/types';

interface HostelBuilding { id: string; name: string; building_type: string; status: string }
interface TransportRoute { id: string; name: string; code: string; start_point: string; end_point: string; status: string }
interface LibraryItem { id: string; title: string; author?: string; isbn?: string }
interface LibraryLoan { id: string; student_id: string; status: string; due_at: string }
interface Facility { id: string; name: string; facility_type: string; capacity: number; status: string }

export function HostelPage() {
  const dashboard = useApiQuery<HostelDashboard>(['dashboard', 'hostel'], '/api/v1/analytics/dashboard/hostel');
  const outpasses = useApiQuery<{ data: HostelOutPass[]; pagination: { total_items: number } }>(['outpasses'], '/api/v1/hostel/out-passes', { page_size: '10' });
  const rollcalls = useApiQuery<{ data: HostelRollCall[]; pagination: { total_items: number } }>(['rollcalls'], '/api/v1/hostel/roll-calls', { page_size: '5' });
  const visitors = useApiQuery<{ data: HostelVisitor[]; pagination: { total_items: number } }>(['visitors'], '/api/v1/hostel/visitors', { page_size: '10' });
  return (
    <div>
      <PageHeader title="Hostel" breadcrumb="Campus › Hostel" />
      {dashboard.isPending ? <Skeleton testId="loading-skeleton" lines={3} /> : dashboard.isError ? (
        <ErrorState error={dashboard.error} onRetry={() => dashboard.refetch()} />
      ) : dashboard.data ? (
        <p data-testid="hostel-occupancy">
          Occupancy {formatPercent(dashboard.data.occupancy_rate)} — {formatCount(dashboard.data.occupied_beds)} of{' '}
          {formatCount(dashboard.data.total_beds)} beds · {formatCount(dashboard.data.active_outpasses)} out-passes active ·{' '}
          {formatCount(dashboard.data.open_tickets)} open tickets · {formatCount(dashboard.data.pending_applications)} applications pending
        </p>
      ) : null}
      <section data-testid="outpass-queue" style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Out-passes</h2>
        {outpasses.isPending ? <Skeleton lines={2} /> : outpasses.isError ? (
          <ErrorState error={outpasses.error} onRetry={() => outpasses.refetch()} />
        ) : (outpasses.data?.data.length ?? 0) === 0 ? <p style={{ color: 'var(--color-textSecondary)' }}>No out-passes.</p> : (
          <ul>{outpasses.data!.data.map((o) => <li key={o.id}>{o.id.slice(0, 8)} — {o.status}</li>)}</ul>
        )}
      </section>
      <section data-testid="rollcall-status" style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Night roll calls</h2>
        {rollcalls.isPending ? <Skeleton lines={2} /> : rollcalls.isError ? (
          <ErrorState error={rollcalls.error} onRetry={() => rollcalls.refetch()} />
        ) : (rollcalls.data?.data.length ?? 0) === 0 ? <p style={{ color: 'var(--color-textSecondary)' }}>No roll calls recorded yet.</p> : (
          <ul>{rollcalls.data!.data.map((r) => <li key={r.id}>{r.created_at.slice(0, 10)} — {r.absent_count} absent</li>)}</ul>
        )}
      </section>
      <section data-testid="visitor-log" style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Visitor log</h2>
        {visitors.isPending ? <Skeleton lines={2} /> : visitors.isError ? (
          <ErrorState error={visitors.error} onRetry={() => visitors.refetch()} />
        ) : (visitors.data?.data.length ?? 0) === 0 ? <p style={{ color: 'var(--color-textSecondary)' }}>No visitors logged.</p> : (
          <ul>{visitors.data!.data.map((v) => <li key={v.id}>{v.purpose} — checked in {v.checked_in_at ?? '—'}</li>)}</ul>
        )}
      </section>
      <p style={{ color: 'var(--color-textSecondary)', marginTop: 'var(--spacing-md)' }}>
        Buildings: <Link to="/campus/hostel/buildings">/campus/hostel/buildings</Link> · Gate in/out: <Link to="/campus/hostel/gate">/campus/hostel/gate</Link>
      </p>
    </div>
  );
}

export function HostelBuildingsPage() {
  return (
    <ListPage<HostelBuilding>
      title="Hostel buildings" breadcrumb="Campus › Hostel › Buildings" endpoint="/api/v1/hostel/buildings" queryKey={['hostel-buildings']}
      detailBase={null} emptyTitle="No hostel buildings" emptyBody="Buildings appear here once the hostel is set up." testId="hostel-buildings-table"
      gridCard={(b) => ({ title: b.name, subtitle: `${b.building_type} · ${b.status}`, imageSrc: illustrationSrc(illustrations.hostel) })}
      columns={[
        { header: 'Building', render: (b) => b.name },
        { header: 'Type', render: (b) => b.building_type },
        { header: 'Status', render: (b) => b.status },
      ]}
    />
  );
}

export function TransportPage() {
  return (
    <ListPage<TransportRoute>
      title="Transport" breadcrumb="Campus › Transport" endpoint="/api/v1/transport/routes" queryKey={['transport-routes']}
      detailBase={null} emptyTitle="No transport routes" emptyBody="Routes appear here once transport is set up." testId="transport-table"
      gridCard={(r) => ({ title: r.name, subtitle: `${r.code} · ${r.start_point} → ${r.end_point} · ${r.status}`, imageSrc: illustrationSrc(illustrations.transport) })}
      columns={[
        { header: 'Route', render: (r) => r.name },
        { header: 'Code', render: (r) => r.code },
        { header: 'From', render: (r) => r.start_point },
        { header: 'To', render: (r) => r.end_point },
        { header: 'Status', render: (r) => r.status },
      ]}
    />
  );
}

export function LibraryPage() {
  return (
    <div>
      <ListPage<LibraryItem>
        title="Library" breadcrumb="Campus › Library" endpoint="/api/v1/library/catalogue" queryKey={['library-catalogue']}
        detailBase={null} statusOptions={['active', 'archived']}
        emptyTitle="No catalogue items" emptyBody="Catalogue items appear here once the library is catalogued." testId="library-table"
        gridCard={(i) => ({ title: i.title, subtitle: i.author ?? '—', imageSrc: illustrationSrc(illustrations.library) })}
        columns={[
          { header: 'Title', render: (i) => i.title },
          { header: 'Author', render: (i) => i.author ?? '—' },
        ]}
      />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Loans: <Link to="/campus/library/loans">/campus/library/loans</Link> · Overdue: <Link to="/campus/library/overdue">/campus/library/overdue</Link>
      </p>
    </div>
  );
}

export function LibraryLoansPage() {
  return (
    <ListPage<LibraryLoan>
      title="Library loans" breadcrumb="Campus › Library › Loans" endpoint="/api/v1/library/loans" queryKey={['library-loans']}
      detailBase={null} emptyTitle="No loans" emptyBody="Issued books appear here." testId="library-loans-table"
      gridCard={(l) => ({ title: `Student ${l.student_id.slice(0, 8)}`, subtitle: `${l.status} · Due ${l.due_at.slice(0, 10)}` })}
      columns={[
        { header: 'Student', render: (l) => <Link to={`/students/${l.student_id}`}>{l.student_id.slice(0, 8)}…</Link> },
        { header: 'Status', render: (l) => l.status },
        { header: 'Due', render: (l) => l.due_at.slice(0, 10) },
      ]}
    />
  );
}

export function LibraryOverduePage() {
  return (
    <ListPage<LibraryLoan>
      title="Overdue library loans" breadcrumb="Campus › Library › Overdue" endpoint="/api/v1/library/overdue" queryKey={['library-overdue']}
      detailBase={null} emptyTitle="Nothing overdue" emptyBody="No loans are overdue right now." testId="library-overdue-table"
      gridCard={(l) => ({ title: `Student ${l.student_id.slice(0, 8)}`, subtitle: `${l.status} · Due ${l.due_at.slice(0, 10)}` })}
      columns={[
        { header: 'Student', render: (l) => <Link to={`/students/${l.student_id}`}>{l.student_id.slice(0, 8)}…</Link> },
        { header: 'Status', render: (l) => l.status },
        { header: 'Due', render: (l) => l.due_at.slice(0, 10) },
      ]}
    />
  );
}

export function FacilitiesPage() {
  return (
    <ListPage<Facility>
      title="Facilities" breadcrumb="Campus › Facilities" endpoint="/api/v1/facilities" queryKey={['facilities']}
      detailBase={null} emptyTitle="No facilities" emptyBody="Facilities appear here once they are registered." testId="facilities-table"
      gridCard={(f) => ({ title: f.name, subtitle: `${f.facility_type} · Capacity ${f.capacity} · ${f.status}`, imageSrc: illustrationSrc(illustrations.facilities) })}
      columns={[
        { header: 'Facility', render: (f) => f.name },
        { header: 'Type', render: (f) => f.facility_type },
        { header: 'Capacity', render: (f) => String(f.capacity) },
        { header: 'Status', render: (f) => f.status },
      ]}
    />
  );
}
