import { Link } from 'react-router-dom';
import { ListPage } from '../components/ListPage';
import { useApiQuery } from '../components/ui';
import { prettyFilterValue } from '../components/ListChrome';
import { StatusPill } from '../components/Data';
import { useStudentNames } from '../components/lookups';
import { illustrationSrc, illustrations } from '../components/ui-lavender';
import { dueLabel, formatDate } from '../lib/format';
import type { ListResponse } from '../lib/types';

interface TransportRoute { id: string; name: string; code: string; start_point: string; end_point: string; status: string }
interface LibraryItem { id: string; title: string; author?: string; category: string; total_copies: number; available_copies: number }
interface LibraryLoan { id: string; student_id: string; status: string; due_at: string }
interface Facility { id: string; name: string; facility_type: string; capacity: number; status: string }

export function TransportPage() {
  return (
    <ListPage<TransportRoute>
      title="Transport" breadcrumb="Campus › Transport" endpoint="/api/v1/transport/routes" queryKey={['transport-routes']}
      detailBase={null} emptyTitle="No transport routes" emptyBody="Routes appear here once transport is set up." testId="transport-table"
      gridCard={(r) => ({ title: r.name, subtitle: `${r.code}, ${r.start_point} to ${r.end_point}`, status: <StatusPill status={r.status} />, imageSrc: illustrationSrc(illustrations.transport) })}
      columns={[
        { header: 'Route', render: (r) => r.name },
        { header: 'Code', render: (r) => r.code },
        { header: 'From', render: (r) => r.start_point },
        { header: 'To', render: (r) => r.end_point },
        { header: 'Status', render: (r) => <StatusPill status={r.status} /> },
      ]}
    />
  );
}

export function LibraryPage() {
  return (
    <ListPage<LibraryItem>
      title="Library" breadcrumb="Campus › Library" endpoint="/api/v1/library/catalogue" queryKey={['library-catalogue']}
      detailBase={null} statusOptions={['active', 'archived']}
      emptyTitle="No catalogue items" emptyBody="Catalogue items appear here once the library is catalogued." testId="library-table"
      gridCard={(i) => ({ title: i.title, subtitle: `${i.author ?? 'Unknown author'}, ${i.available_copies} of ${i.total_copies} free`, imageSrc: illustrationSrc(illustrations.library) })}
      columns={[
        { header: 'Title', render: (i) => i.title },
        { header: 'Author', render: (i) => i.author ?? '—' },
        { header: 'Category', render: (i) => prettyFilterValue(i.category) },
        { header: 'Copies free', render: (i) => <span className="tabular">{`${i.available_copies} of ${i.total_copies}`}</span> },
      ]}
    />
  );
}

function LoanList({ title, crumb, endpoint, testId, emptyTitle, emptyBody }: { title: string; crumb: string; endpoint: string; testId: string; emptyTitle: string; emptyBody: string }) {
  // The first page of loans, already cached for the table: names only.
  const loans = useApiQuery<ListResponse<LibraryLoan>>([testId, '', 1], endpoint, { page: '1', page_size: '20' });
  const name = useStudentNames((loans.data?.data ?? []).map((l) => l.student_id));
  return (
    <ListPage<LibraryLoan>
      title={title} breadcrumb={`Campus › Library › ${crumb}`} endpoint={endpoint} queryKey={[testId]}
      detailBase={null} emptyTitle={emptyTitle} emptyBody={emptyBody} testId={testId}
      gridCard={(l) => ({ title: name(l.student_id), subtitle: `${prettyFilterValue(l.status)}, ${dueLabel(l.due_at)}` })}
      columns={[
        { header: 'Student', render: (l) => <Link to={`/students/${l.student_id}`}>{name(l.student_id)}</Link> },
        { header: 'Status', render: (l) => <StatusPill status={l.status} /> },
        { header: 'Due', render: (l) => formatDate(l.due_at) },
      ]}
    />
  );
}

export const LibraryLoansPage = () => (
  <LoanList title="Library loans" crumb="Loans" endpoint="/api/v1/library/loans" testId="library-loans-table" emptyTitle="No loans" emptyBody="Issued books appear here." />
);

export const LibraryOverduePage = () => (
  <LoanList title="Overdue library loans" crumb="Overdue" endpoint="/api/v1/library/overdue" testId="library-overdue-table" emptyTitle="Nothing overdue" emptyBody="No loans are overdue right now." />
);

export function FacilitiesPage() {
  return (
    <ListPage<Facility>
      title="Facilities" breadcrumb="Campus › Facilities" endpoint="/api/v1/facilities" queryKey={['facilities']}
      detailBase={null} emptyTitle="No facilities" emptyBody="Facilities appear here once they are registered." testId="facilities-table"
      gridCard={(f) => ({ title: f.name, subtitle: `${prettyFilterValue(f.facility_type)}, ${f.capacity} people`, status: <StatusPill status={f.status} />, imageSrc: illustrationSrc(illustrations.facilities) })}
      columns={[
        { header: 'Facility', render: (f) => f.name },
        { header: 'Type', render: (f) => prettyFilterValue(f.facility_type) },
        { header: 'Capacity', render: (f) => String(f.capacity) },
        { header: 'Status', render: (f) => <StatusPill status={f.status} /> },
      ]}
    />
  );
}
