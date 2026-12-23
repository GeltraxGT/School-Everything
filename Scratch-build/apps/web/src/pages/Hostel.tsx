import { useState, type FormEvent, type ReactNode } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ActionButton, Decide, FormError, WaitingCard } from '../components/Actions';
import { DataCard, Facts, Quiet, RowList, StatusPill, TickBar } from '../components/Data';
import { KpiRow, type Kpi } from '../components/KpiCard';
import { DetailDrawer, GroupCountTabs } from '../components/ListChrome';
import { EmptyState, ErrorState, PageHeader, Skeleton, useApiQuery } from '../components/ui';
import { useStudentNames } from '../components/lookups';
import { api } from '../lib/api';
import { useAuth } from '../lib/auth';
import { formatCount, formatDate, formatDateTime, formatPercent } from '../lib/format';
import { hasPermission } from '../lib/permissions';
import { NeedBedCard } from './HostelBeds';
import type { HostelOutPass, HostelRollCall, HostelSummary, HostelTicket, HostelVisitor, ListResponse, StaffMember } from '../lib/types';

// The server limits every hostel list to the hostels this person looks
// after, so the same cards serve a warden of one and an administrator
// of all of them.

export const HOSTEL_TYPES = [
  { value: 'boys', label: 'Boys' },
  { value: 'girls', label: 'Girls' },
  { value: 'mixed', label: 'Mixed' },
  { value: 'staff', label: 'Staff' },
];
const typeLabel = (type: string) => HOSTEL_TYPES.find((t) => t.value === type)?.label ?? type;

export const useHostels = (enabled = true) => useApiQuery<{ data: HostelSummary[] }>(['hostel', 'summary'], '/api/v1/hostel/summary', {}, enabled);

function Loaded<T>({ query, testId, children }: { query: ReturnType<typeof useApiQuery<T>>; testId?: string; children: (data: T) => ReactNode }) {
  if (query.isPending) return <Skeleton testId={testId} lines={3} />;
  if (query.isError) return <ErrorState error={query.error} onRetry={() => query.refetch()} />;
  return children(query.data as T);
}

const beds = (h: HostelSummary) => <TickBar legend={false} segments={[{ label: 'Occupied', value: h.occupied_beds, tone: 'money' }]} total={h.total_beds} />;

function HostelsCard({ area }: { area: string }) {
  const query = useHostels();
  return (
    <DataCard testId="hostel-occupancy" area={area} title="Beds" to="/campus/hostel/beds" linkLabel="Open the bed plan">
      <Loaded query={query} testId="loading-skeleton">
        {({ data }) => data.length === 0 ? <Quiet>No hostel is assigned to you. Ask an administrator to add you to one.</Quiet> : (
          <div className="form-stack">
            {data.filter((h) => h.status !== 'inactive').map((h) => (
              <div key={h.building_id}>
                <p style={{ display: 'flex', justifyContent: 'space-between', gap: 'var(--spacing-md)', marginBottom: 'var(--spacing-sm)' }}>
                  <span><span className="row-title">{h.name}</span><span className="row-sub">{typeLabel(h.building_type)}</span></span>
                  <span className="tabular">{h.occupied_beds} of {h.total_beds} beds</span>
                </p>
                {beds(h)}
                {data.length === 1 ? <div style={{ marginTop: 'var(--spacing-lg)' }}><Facts items={[{ label: 'Free beds', value: h.total_beds - h.occupied_beds }, { label: 'Out now', value: h.out_now }, { label: 'Out-passes waiting', value: h.pending_out_passes }, { label: 'Open complaints', value: h.open_tickets }]} /></div> : null}
              </div>
            ))}
          </div>
        )}
      </Loaded>
    </DataCard>
  );
}

function OutNowCard({ area }: { area: string }) {
  const query = useApiQuery<{ out: { student_id: string; since: string; expected_return_at?: string; overdue: boolean }[] }>(['hostel', 'presence'], '/api/v1/hostel/presence');
  const student = useStudentNames((query.data?.out ?? []).map((p) => p.student_id));
  return (
    <DataCard testId="out-now" area={area} title="Out now" to="/campus/hostel/gate" linkLabel="Open the gate">
      <Loaded query={query}>
        {({ out }) => (
          <RowList
            empty="Everyone is in."
            rows={out.map((p) => ({ id: p.student_id, title: student(p.student_id), sub: p.expected_return_at ? `Due back ${formatDateTime(p.expected_return_at)}` : `Out since ${formatDateTime(p.since)}`, trailing: p.overdue ? <StatusPill status="overdue" /> : null }))}
          />
        )}
      </Loaded>
    </DataCard>
  );
}

function OutPassesCard({ area }: { area: string }) {
  const { me } = useAuth();
  const query = useApiQuery<ListResponse<HostelOutPass>>(['hostel', 'out-passes'], '/api/v1/hostel/out-passes', { page_size: '10' });
  const student = useStudentNames((query.data?.data ?? []).map((o) => o.student_id));
  const may = hasPermission(me, 'hostel.leave.approve');
  return (
    <DataCard testId="outpass-queue" area={area} title="Out-passes">
      <Loaded query={query}>
        {({ data }) => (
          <RowList
            empty="No out-passes."
            rows={data.map((o) => ({
              id: o.id,
              title: student(o.student_id),
              sub: `${o.reason}. ${formatDateTime(o.leave_at)} to ${formatDateTime(o.expected_return_at)}`,
              trailing: may && o.status === 'requested' ? <Decide queue="outpass" row={o} /> : (
                <span className="actions">
                  <StatusPill status={o.status} />
                  {may && o.status === 'approved' ? <ActionButton label="Mark returned" path={`/api/v1/hostel/out-passes/${o.id}/return`} /> : null}
                </span>
              ),
            }))}
          />
        )}
      </Loaded>
    </DataCard>
  );
}

function VisitorsCard({ area }: { area: string }) {
  const { me } = useAuth();
  const query = useApiQuery<ListResponse<HostelVisitor>>(['hostel', 'visitors'], '/api/v1/hostel/visitors', { page_size: '6' });
  const student = useStudentNames((query.data?.data ?? []).map((v) => v.student_id));
  const may = hasPermission(me, 'hostel.visitor.manage');
  const action = (v: HostelVisitor) => {
    if (may && (v.status === 'registered' || v.status === 'approved')) return <ActionButton label="Check in" ink path={`/api/v1/hostel/visitors/${v.id}/check-in`} />;
    if (may && v.status === 'checked_in') return <ActionButton label="Check out" path={`/api/v1/hostel/visitors/${v.id}/check-out`} />;
    return <StatusPill status={v.status} />;
  };
  return (
    <DataCard testId="visitor-log" area={area} title="Visitors">
      <Loaded query={query}>
        {({ data }) => (
          <RowList empty="No visitors logged." rows={data.map((v) => ({ id: v.id, title: v.visitor_name ?? v.name ?? 'Visitor', sub: `For ${student(v.student_id)}, ${formatDate(v.visit_date)}. ${v.purpose}`, trailing: <span className="actions">{action(v)}</span> }))} />
        )}
      </Loaded>
    </DataCard>
  );
}

function ComplaintsCard({ area }: { area: string }) {
  const { me } = useAuth();
  const may = hasPermission(me, 'hostel.ticket.manage');
  const query = useApiQuery<ListResponse<HostelTicket>>(['hostel', 'tickets'], '/api/v1/hostel/tickets', { page_size: '20' }, hasPermission(me, 'hostel.ticket.read'));
  const student = useStudentNames((query.data?.data ?? []).map((t) => t.student_id));
  if (!hasPermission(me, 'hostel.ticket.read')) return null;
  return (
    <DataCard testId="complaints" area={area} title="Complaints">
      <Loaded query={query}>
        {({ data }) => (
          <RowList
            empty="No open complaints."
            rows={data.filter((t) => t.status !== 'resolved' && t.status !== 'closed').map((t) => ({
              id: t.id,
              title: t.title,
              sub: `${student(t.student_id)}, ${formatDate(t.created_at)}${t.priority === 'high' || t.priority === 'urgent' ? `. ${t.priority === 'urgent' ? 'Urgent' : 'High priority'}` : ''}`,
              trailing: may ? <span className="actions"><ActionButton label="Mark fixed" path={`/api/v1/hostel/tickets/${t.id}/resolve`} /></span> : <StatusPill status={t.status} />,
            }))}
          />
        )}
      </Loaded>
    </DataCard>
  );
}

const useRollCalls = () => useApiQuery<ListResponse<HostelRollCall>>(['hostel', 'roll-calls'], '/api/v1/hostel/roll-calls', { page_size: '10' });

function RollCallsCard({ area }: { area: string }) {
  const query = useRollCalls();
  const hostels = useHostels();
  const name = (id: string) => hostels.data?.data.find((h) => h.building_id === id)?.name ?? 'Hostel';
  return (
    <DataCard testId="rollcall-status" area={area} title="Roll calls" to="/campus/hostel/roll-call" linkLabel="Take roll call">
      <Loaded query={query}>
        {({ data }) => (
          <RowList empty="No roll calls recorded yet." rows={data.slice(0, 5).map((r) => ({ id: r.id, title: name(r.building_id), sub: `${formatDate(r.roll_call_date)}, ${r.session}`, trailing: `${r.present_count} in, ${r.absent_count} absent` }))} />
        )}
      </Loaded>
    </DataCard>
  );
}

/** What needs the warden now. Everything else is on the Hostel page. */
export function WardenHome() {
  const hostels = useHostels();
  const rolls = useRollCalls();
  if (hostels.isPending) return <Skeleton testId="loading-skeleton" lines={4} />;
  if (hostels.isError) return <ErrorState error={hostels.error} onRetry={() => hostels.refetch()} />;
  const all = hostels.data.data;
  const sum = (key: 'total_beds' | 'occupied_beds' | 'out_now' | 'open_tickets') => all.reduce((n, h) => n + h[key], 0);
  // The newest roll call of each hostel: together, the last count.
  const latest = (rolls.data?.data ?? []).filter((r, i, list) => list.findIndex((x) => x.building_id === r.building_id) === i);
  const absent = latest.reduce((n, r) => n + r.absent_count, 0);
  const tickets = sum('open_tickets');
  const kpis: Kpi[] = [
    { testId: 'kpi-occupancy', label: all.length === 1 ? all[0].name : 'Beds filled', value: sum('total_beds') > 0 ? formatPercent(sum('occupied_beds') / sum('total_beds')) : '—', sub: `${formatCount(sum('occupied_beds'))} of ${formatCount(sum('total_beds'))} beds`, to: '/campus/hostel/beds' },
    { testId: 'kpi-outpass-pending', label: 'Out now', value: formatCount(sum('out_now')), sub: 'Students outside', to: '/campus/hostel/gate' },
    { testId: 'kpi-night-roll', label: 'Absent at last roll call', value: latest.length ? formatCount(absent) : '—', chip: absent > 0 ? { text: 'Check now', tone: 'alert' } : undefined, sub: latest[0] ? `${formatDate(latest[0].roll_call_date)}, ${latest[0].session}` : 'No roll call recorded yet', to: '/campus/hostel/roll-call' },
    { testId: 'kpi-complaints', label: 'Open complaints', value: formatCount(tickets), chip: tickets > 0 ? { text: 'Waiting', tone: 'wait' } : { text: 'All clear', tone: 'good' }, sub: 'From students', to: '/campus/hostel' },
  ];
  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 1fr)', gap: 'var(--spacing-lg)' }}>
      <KpiRow kpis={kpis} />
      <div className="bento">
        <WaitingCard area="bento-wide" />
        <OutNowCard area="bento-side" />
        <NeedBedCard />
        <ComplaintsCard area="bento-half" />
        <VisitorsCard area="bento-half" />
      </div>
    </div>
  );
}

export function HostelPage() {
  return (
    <div>
      <PageHeader title="Hostel" breadcrumb="Campus › Hostel" />
      <GroupCountTabs activeTo="/campus/hostel" />
      <div className="bento">
        <HostelsCard area="bento-half" />
        <RollCallsCard area="bento-half" />
        <WaitingCard only={['hostel']} title="Asking for a place" />
        <NeedBedCard />
        <OutPassesCard area="bento-full" />
        <ComplaintsCard area="bento-half" />
        <VisitorsCard area="bento-half" />
      </div>
    </div>
  );
}

// ---------------------------------------------------------------------------
// Hostels & rooms: the administrator adds, renames and closes hostels.
// ---------------------------------------------------------------------------

export function HostelBuildingsPage() {
  const { me } = useAuth();
  const [params, setParams] = useSearchParams();
  const [editing, setEditing] = useState<HostelSummary | null>(null);
  const query = useHostels();
  const staff = useApiQuery<ListResponse<StaffMember>>(['staff', 'wardens'], '/api/v1/identity/users', { status: 'active', page_size: '100' }, hasPermission(me, 'identity.user.read'));
  const wardens = (id: string) => (staff.data?.data ?? []).filter((s) => s.roles.some((r) => r.role === 'hostel_warden' && (r.scope_id === id || r.scope_type === 'tenant')));
  const open = (on: boolean) => setParams(on ? { add: '1' } : {}, { replace: true });
  return (
    <div>
      <PageHeader title="Hostels & rooms" breadcrumb="Campus › Hostel › Hostels & rooms" />
      <GroupCountTabs activeTo="/campus/hostel/buildings" />
      {query.isPending ? <Skeleton testId="loading-skeleton" lines={6} /> : query.isError ? <ErrorState error={query.error} onRetry={() => query.refetch()} /> : query.data.data.length === 0 ? (
        <EmptyState title="No hostels yet" body="Add a hostel with its rooms and beds, then choose its wardens." action={<button type="button" className="btn btn-ink" onClick={() => open(true)}>Add hostel</button>} />
      ) : (
        <div className="bento" data-testid="hostel-cards">
          {query.data.data.map((h) => (
            <DataCard key={h.building_id} testId="hostel-card" area="bento-half" title={h.name}>
              <p className="actions" style={{ marginBottom: 'var(--spacing-lg)' }}>
                <span>{typeLabel(h.building_type)}</span>
                {h.status !== 'active' ? <StatusPill status={h.status === 'inactive' ? 'closed' : h.status} /> : null}
              </p>
              <p style={{ marginBottom: 'var(--spacing-sm)' }} className="tabular">{h.occupied_beds} of {h.total_beds} beds filled</p>
              {beds(h)}
              <p style={{ margin: 'var(--spacing-lg) 0' }}>
                <span className="row-sub">{wardens(h.building_id).length === 1 ? 'Warden' : 'Wardens'}</span>
                {staff.isPending ? '…' : staff.isError ? 'Could not be loaded' : wardens(h.building_id).map((s) => s.display_name || s.email).join(', ') || 'None yet'}
              </p>
              <div className="actions" style={{ marginTop: 'auto' }}>
                <button type="button" className="btn" onClick={() => setEditing(h)} data-testid="hostel-edit">Edit</button>
                {hasPermission(me, 'identity.user.invite') && h.status !== 'inactive' ? <Link className="btn" to={`/people/staff?add=1&role=hostel_warden&hostel=${h.building_id}`}>Add warden</Link> : null}
                {h.status === 'inactive'
                  ? <ActionButton label="Reopen" method="patch" path={`/api/v1/hostel/buildings/${h.building_id}`} body={{ status: 'active' }} />
                  : <ActionButton label="Close hostel" confirm="Yes, close it" method="patch" path={`/api/v1/hostel/buildings/${h.building_id}`} body={{ status: 'inactive' }} testId="hostel-close" />}
              </div>
            </DataCard>
          ))}
        </div>
      )}
      <DetailDrawer open={params.has('add')} onClose={() => open(false)} title="Add hostel" testId="hostel-form">
        <HostelForm onDone={() => open(false)} />
      </DetailDrawer>
      <DetailDrawer open={editing !== null} onClose={() => setEditing(null)} title="Edit hostel" testId="hostel-form">
        {editing ? <HostelForm hostel={editing} onDone={() => setEditing(null)} /> : null}
      </DetailDrawer>
    </div>
  );
}

const ROOM_FIELDS = [
  { key: 'floors', label: 'Floors', max: 20 },
  { key: 'rooms_per_floor', label: 'Rooms on each floor', max: 99 },
  { key: 'beds_per_room', label: 'Beds in each room', max: 20 },
] as const;

function HostelForm({ hostel, onDone }: { hostel?: HostelSummary; onDone: () => void }) {
  const qc = useQueryClient();
  const [name, setName] = useState(hostel?.name ?? '');
  const [type, setType] = useState(hostel?.building_type ?? '');
  const [rooms, setRooms] = useState({ floors: 2, rooms_per_floor: 10, beds_per_room: 2 });
  const save = useMutation({
    mutationFn: () => {
      const body = { name: name.trim(), building_type: type };
      return hostel ? api.patch(`/api/v1/hostel/buildings/${hostel.building_id}`, body) : api.post('/api/v1/hostel/buildings', { ...body, ...rooms });
    },
    onSuccess: async () => { await qc.invalidateQueries(); onDone(); },
  });
  const submit = (e: FormEvent) => { e.preventDefault(); save.mutate(); };
  const total = rooms.floors * rooms.rooms_per_floor * rooms.beds_per_room;
  return (
    <form className="form-stack" onSubmit={submit}>
      <label className="form-field">Hostel name
        <input className="field" value={name} onChange={(e) => setName(e.target.value)} required maxLength={128} data-testid="hostel-name" />
      </label>
      <div className="form-field">
        <span id="hostel-type">Who lives here</span>
        <div className="toggles" role="group" aria-labelledby="hostel-type">
          {HOSTEL_TYPES.map((t) => <button key={t.value} type="button" className="toggle" aria-pressed={type === t.value} onClick={() => setType(t.value)}>{t.label}</button>)}
        </div>
      </div>
      {hostel ? null : (
        <>
          {ROOM_FIELDS.map((f) => (
            <label key={f.key} className="form-field">{f.label}
              <input className="field" type="number" min={1} max={f.max} required value={rooms[f.key] || ''} onChange={(e) => setRooms({ ...rooms, [f.key]: Number(e.target.value) })} />
            </label>
          ))}
          <Quiet>{total > 0 ? `Creates ${formatCount(total)} beds. Rooms are numbered 101, 102, then 201 on the next floor.` : 'Fill in all three to create the rooms.'}</Quiet>
        </>
      )}
      <FormError error={save.error} />
      <button type="submit" className="btn btn-ink" disabled={save.isPending || !type || !name.trim()} data-testid="hostel-save">{save.isPending ? 'Saving…' : hostel ? 'Save changes' : 'Add hostel'}</button>
    </form>
  );
}
