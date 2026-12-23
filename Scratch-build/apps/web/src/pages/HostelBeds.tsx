import { useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ActionButton, FormError } from '../components/Actions';
import { DataCard, Facts, Quiet, RowList, StatusPill } from '../components/Data';
import { DetailDrawer, GroupCountTabs, matchesSearch } from '../components/ListChrome';
import { useStudentNames } from '../components/lookups';
import { EmptyState, ErrorState, PageHeader, Skeleton, useApiQuery } from '../components/ui';
import { api } from '../lib/api';
import { useAuth } from '../lib/auth';
import { formatDate, formatDateTime, todayIso } from '../lib/format';
import { hasPermission } from '../lib/permissions';
import { studentName, type HostelBedMap, type HostelBedPlace, type HostelFamily, type HostelRollCall, type ListResponse, type RollStatus, type Student } from '../lib/types';
import { HOSTEL_TYPES, useHostels } from './Hostel';

const useBedMap = (enabled = true) => useApiQuery<HostelBedMap>(['hostel', 'beds'], '/api/v1/hostel/beds', {}, enabled);
function groupBy<T>(rows: T[], key: (row: T) => string): Map<string, T[]> {
  const groups = new Map<string, T[]>();
  for (const row of rows) groups.set(key(row), [...(groups.get(key(row)) ?? []), row]);
  return groups;
}
const typeLabel = (type: string) => HOSTEL_TYPES.find((t) => t.value === type)?.label ?? type;

/** Accepted, but nowhere to sleep yet. Hidden when nobody is waiting. */
export function NeedBedCard() {
  const may = hasPermission(useAuth().me, 'hostel.allocation.manage');
  const { data } = useBedMap(may);
  if (!data || data.waiting.length === 0) return null;
  return (
    <DataCard testId="need-bed" area="bento-full" title="Accepted, waiting for a bed" to="/campus/hostel/beds" linkLabel="Open the bed plan">
      <RowList
        empty=""
        rows={data.waiting.slice(0, 5).map((w) => ({
          id: w.student_id,
          title: w.student_name,
          sub: `${w.class_name ? `${w.class_name}. ` : ''}Accepted on ${formatDate(w.accepted_at)}`,
          trailing: <span className="actions"><Link className="btn btn-ink" to={`/campus/hostel/beds?student=${w.student_id}`}>Choose bed</Link></span>,
        }))}
      />
    </DataCard>
  );
}

/** Who is being given a bed: from the waiting list, from the student
 *  list (the office only), or from the bed they already have. */
interface Placing { studentId: string; name: string; yearId?: string; direct?: boolean; allocationId?: string }

export function HostelBedsPage() {
  const { me } = useAuth();
  const qc = useQueryClient();
  const [params, setParams] = useSearchParams();
  const map = useBedMap();
  const hostels = useHostels();
  const [hostelId, setHostelId] = useState('');
  const [picked, setPicked] = useState<Placing | null>(null);
  const [openBed, setOpenBed] = useState<HostelBedPlace | null>(null);
  const [done, setDone] = useState('');
  const may = hasPermission(me, 'hostel.allocation.manage');

  const place = useMutation({
    mutationFn: ({ who, bed }: { who: Placing; bed: HostelBedPlace }) => who.allocationId
      ? api.post(`/api/v1/hostel/allocations/${who.allocationId}/transfer`, { to_bed_id: bed.bed_id })
      : api.post('/api/v1/hostel/allocations', { student_id: who.studentId, bed_id: bed.bed_id, academic_year_id: who.yearId, direct: who.direct }),
    onSuccess: (_, { who, bed }) => { setDone(`${who.name} now has bed ${bed.bed_number} in room ${bed.room_number}.`); stop(); setOpenBed(null); },
    // After a refusal too: someone else may have taken the bed first.
    onSettled: () => qc.invalidateQueries(),
  });
  const stop = () => { setPicked(null); setParams({}, { replace: true }); };

  if (map.isPending || hostels.isPending) return <Skeleton testId="loading-skeleton" lines={6} />;
  if (map.isError || hostels.isError) return <ErrorState error={map.error ?? hostels.error} onRetry={() => { void map.refetch(); void hostels.refetch(); }} />;

  const { beds, waiting } = map.data;
  const open = hostels.data.data.filter((h) => h.status !== 'inactive');
  // A link from "Choose bed" names the student in the address.
  const linked = waiting.find((w) => w.student_id === params.get('student'));
  const placing = picked ?? (linked ? { studentId: linked.student_id, name: linked.student_name, yearId: linked.academic_year_id } : null);
  const current = open.find((h) => h.building_id === (hostelId || linked?.building_id)) ?? open[0];
  const here = beds.filter((b) => b.building_id === current?.building_id);
  const rooms = [...groupBy(here, (b) => b.room_id).values()];
  const floors = [...groupBy(rooms, (r) => `${r[0].block_name}, floor ${r[0].floor_number}`)];
  const waitingHere = waiting.filter((w) => !w.building_id || w.building_id === current?.building_id);
  const start = (who: Placing) => { setDone(''); place.reset(); setPicked(who); setOpenBed(null); };
  const press = (bed: HostelBedPlace) => {
    if (placing && !bed.student_id) place.mutate({ who: placing, bed });
    else { setDone(''); place.reset(); setOpenBed(bed); }
  };
  const free = here.filter((b) => b.status === 'available').length;

  return (
    <div>
      <PageHeader title="Beds" breadcrumb="Campus › Hostel › Beds" />
      <GroupCountTabs activeTo="/campus/hostel/beds" />
      {!current ? <EmptyState title="No hostel yet" body="Beds appear here once an administrator adds a hostel and assigns you to it." /> : (
        <>
          {open.length > 1 ? (
            <div className="toggles" role="group" aria-label="Hostel" style={{ marginBottom: 'var(--spacing-lg)' }}>
              {open.map((h) => <button key={h.building_id} type="button" className="toggle" aria-pressed={h === current} onClick={() => setHostelId(h.building_id)}>{h.name}</button>)}
            </div>
          ) : null}
          <div role="status" data-testid="bed-status">
            {placing ? (
              <div className="bed-bar">
                <span><strong>{placing.name}</strong>: {free > 0 ? 'choose a free bed below.' : 'no free bed here. Choose another hostel.'}</span>
                <button type="button" className="btn" onClick={stop}>Cancel</button>
              </div>
            ) : done ? <div className="bed-bar">{done}</div> : null}
          </div>
          {openBed ? null : <FormError error={place.error} />}
          <div className={waitingHere.length > 0 ? 'planner' : undefined}>
            {waitingHere.length > 0 ? (
              <DataCard title="Waiting for a bed" testId="bed-waiting">
                <RowList
                  empty=""
                  rows={waitingHere.map((w) => ({
                    id: w.student_id,
                    title: w.student_name,
                    sub: [w.class_name, w.preferred_room_type ? `asked for a ${w.preferred_room_type} room` : ''].filter(Boolean).join(', '),
                    trailing: may ? <span className="actions"><button type="button" className={placing?.studentId === w.student_id ? 'btn btn-ink' : 'btn'} aria-pressed={placing?.studentId === w.student_id} onClick={() => start({ studentId: w.student_id, name: w.student_name, yearId: w.academic_year_id })}>Choose bed</button></span> : null,
                  }))}
                />
              </DataCard>
            ) : null}
            <DataCard title={current.name} testId="bed-plan">
              <p className="bed-key">
                <span>{typeLabel(current.building_type)}</span>
                <span className="tabular">{here.filter((b) => b.student_id).length} of {here.length} beds filled</span>
                <span className="tabular">{free} free</span>
              </p>
              {here.length === 0 ? <Quiet>This hostel has no rooms yet.</Quiet> : floors.map(([floor, list]) => (
                <section key={floor} className="bed-floor">
                  <h3>{floor}</h3>
                  <ul>
                    {list.map((room) => (
                      <li key={room[0].room_id} className="bed-room">
                        <span className="bed-room-no tabular">{room[0].room_number}</span>
                        {room.map((b) => {
                          const isFree = b.status === 'available';
                          const taken = b.student_id !== null;
                          return (
                            <button
                              key={b.bed_id}
                              type="button"
                              className="bed"
                              data-testid={taken ? 'bed-taken' : isFree ? 'bed-free' : 'bed-closed'}
                              data-state={taken ? 'taken' : isFree ? 'free' : 'closed'}
                              data-target={isFree && placing ? '' : undefined}
                              disabled={place.isPending || (!taken && (!isFree || !may)) || (taken && placing !== null)}
                              onClick={() => press(b)}
                              aria-label={`Room ${b.room_number}, bed ${b.bed_number}: ${b.student_name ?? (isFree ? 'free' : 'under repair')}`}
                            >
                              <span className="bed-no">{b.bed_number}</span>
                              <span className="bed-who">{b.student_name ?? (isFree ? (placing ? 'Give this bed' : 'Free') : 'Under repair')}</span>
                            </button>
                          );
                        })}
                      </li>
                    ))}
                  </ul>
                </section>
              ))}
            </DataCard>
          </div>
        </>
      )}
      <DetailDrawer open={openBed !== null} onClose={() => setOpenBed(null)} title={openBed ? `Room ${openBed.room_number}, bed ${openBed.bed_number}` : ''} testId="bed-drawer">
        {openBed?.student_id ? (
          <div className="form-stack">
            <Facts items={[{ label: 'Student', value: <Link to={`/students/${openBed.student_id}`}>{openBed.student_name}</Link> }, { label: 'Class', value: openBed.class_name ?? '—' }, { label: 'In this bed since', value: formatDate(openBed.since) }, { label: 'Room', value: `${openBed.room_type[0].toUpperCase()}${openBed.room_type.slice(1)}` }]} />
            {may ? (
              <div className="actions">
                <button type="button" className="btn btn-ink" data-testid="bed-move" onClick={() => start({ studentId: openBed.student_id!, name: openBed.student_name ?? 'Student', allocationId: openBed.allocation_id! })}>Move to another bed</button>
                <ActionButton label="Leaves the hostel" confirm="Yes, free this bed" testId="bed-leave" path={`/api/v1/hostel/allocations/${openBed.allocation_id}/vacate`} onDone={() => { setDone(`${openBed.student_name} has left. Bed ${openBed.bed_number} in room ${openBed.room_number} is free.`); setOpenBed(null); }} />
              </div>
            ) : null}
          </div>
        ) : openBed ? (
          <PickStudent map={map.data} hostelId={openBed.building_id} busy={place.isPending} error={place.error} onPick={(who) => place.mutate({ who, bed: openBed })} />
        ) : null}
      </DetailDrawer>
    </div>
  );
}

/** Who gets this free bed: accepted students first; the office can
 *  also give it to any student who has no bed. */
function PickStudent({ map, hostelId, busy, error, onPick }: { map: HostelBedMap; hostelId: string; busy: boolean; error: unknown; onPick: (who: Placing) => void }) {
  const office = hasPermission(useAuth().me, 'hostel.application.create');
  const [q, setQ] = useState('');
  // ponytail: searches the first 100 students; needs a server search past that.
  const students = useApiQuery<ListResponse<Student>>(['students', 'names'], '/api/v1/students', { page_size: '100' }, office);
  const waiting = map.waiting.filter((w) => !w.building_id || w.building_id === hostelId);
  const known = new Set([...map.beds.map((b) => b.student_id), ...waiting.map((w) => w.student_id)]);
  const others = (students.data?.data ?? []).filter((s) => !known.has(s.id) && s.enrollment_status === 'enrolled' && matchesSearch(`${studentName(s)} ${s.admission_number}`, q.trim())).slice(0, 8);
  const give = (who: Placing) => <span className="actions"><button type="button" className="btn" disabled={busy} data-testid="bed-give" onClick={() => onPick(who)}>Give bed</button></span>;
  return (
    <div className="form-stack">
      <FormError error={error} />
      {waiting.length > 0 || !office ? (
        <section>
          <h3 className="drawer-heading">Accepted</h3>
          <RowList empty="Nobody is waiting for a bed. Accept a request on the Hostel page first." rows={waiting.map((w) => ({ id: w.student_id, title: w.student_name, sub: w.class_name ?? '', trailing: give({ studentId: w.student_id, name: w.student_name, yearId: w.academic_year_id }) }))} />
        </section>
      ) : null}
      {office ? (
        <section>
          <label className="form-field">Any student without a bed
            <input className="field" type="search" value={q} onChange={(e) => setQ(e.target.value)} placeholder="Name or admission number" data-testid="bed-search" />
          </label>
          {students.isPending ? <Skeleton lines={3} /> : students.isError ? <ErrorState error={students.error} onRetry={() => students.refetch()} /> : (
            <RowList empty="No student matches." rows={others.map((s) => ({ id: s.id, title: studentName(s), sub: s.admission_number, trailing: give({ studentId: s.id, name: studentName(s), yearId: s.academic_year_id, direct: true }) }))} />
          )}
        </section>
      ) : null}
    </div>
  );
}

// ---------------------------------------------------------------------------
// Roll call: everyone starts as "In", so the warden taps the exceptions.
// ---------------------------------------------------------------------------

const SESSIONS = [{ value: 'morning', label: 'Morning' }, { value: 'evening', label: 'Evening' }, { value: 'night', label: 'Night' }];
const MARKS: { value: RollStatus; label: string }[] = [{ value: 'present', label: 'In' }, { value: 'absent', label: 'Absent' }, { value: 'on_leave', label: 'On leave' }];
const sessionNow = () => { const h = new Date().getHours(); return h < 12 ? 'morning' : h < 19 ? 'evening' : 'night'; };

export function RollCallPage() {
  const { me } = useAuth();
  const qc = useQueryClient();
  const hostels = useHostels();
  const residents = useApiQuery<{ data: { student_id: string; name: string; room_number: string; building_id: string }[] }>(['hostel', 'residents'], '/api/v1/hostel/residents');
  const presence = useApiQuery<{ out: { student_id: string; overdue: boolean }[] }>(['hostel', 'presence'], '/api/v1/hostel/presence');
  const rolls = useApiQuery<ListResponse<HostelRollCall>>(['hostel', 'roll-calls'], '/api/v1/hostel/roll-calls', { page_size: '50' });
  const [hostelId, setHostelId] = useState('');
  const [session, setSession] = useState(sessionNow);
  const [marks, setMarks] = useState<Record<string, RollStatus>>({});
  const save = useMutation({
    mutationFn: (body: unknown) => api.post('/api/v1/hostel/roll-calls', body),
    onSuccess: () => setMarks({}),
    onSettled: () => qc.invalidateQueries({ queryKey: ['hostel'] }),
  });
  const queries = [hostels, residents, presence, rolls];
  const failed = queries.find((q) => q.isError);
  const past = (rolls.data?.data ?? []);
  const name = useStudentNames(past.flatMap((r) => r.records.filter((x) => x.status === 'absent').map((x) => x.student_id)));
  if (failed) return <ErrorState error={failed.error} onRetry={() => queries.forEach((q) => void q.refetch())} />;
  if (!hostels.data || !residents.data || !presence.data || !rolls.data) return <Skeleton testId="loading-skeleton" lines={6} />;

  const open = hostels.data.data.filter((h) => h.status !== 'inactive');
  const current = open.find((h) => h.building_id === hostelId) ?? open[0];
  const people = residents.data.data.filter((r) => r.building_id === current?.building_id).sort((a, b) => a.room_number.localeCompare(b.room_number, undefined, { numeric: true }));
  const out = new Map(presence.data.out.map((p) => [p.student_id, p.overdue]));
  // Signed out at the gate: on leave, or absent once past the return time.
  const markOf = (id: string): RollStatus => marks[id] ?? (out.has(id) ? (out.get(id) ? 'absent' : 'on_leave') : 'present');
  const count = (s: RollStatus) => people.filter((p) => markOf(p.student_id) === s).length;
  const today = todayIso();
  const mine = past.filter((r) => r.building_id === current?.building_id);
  const taken = mine.find((r) => r.roll_call_date.slice(0, 10) === today && r.session === session);
  const absentNames = (r: HostelRollCall) => r.records.filter((x) => x.status === 'absent').map((x) => name(x.student_id)).join(', ');
  const change = (fn: () => void) => { setMarks({}); save.reset(); fn(); };

  return (
    <div>
      <PageHeader title="Roll call" breadcrumb="Campus › Hostel › Roll call" />
      <GroupCountTabs activeTo="/campus/hostel/roll-call" />
      {!current ? <EmptyState title="No hostel yet" body="Roll call starts once a hostel is assigned to you." /> : (
        <>
          <div className="actions" style={{ marginBottom: 'var(--spacing-lg)', gap: 'var(--spacing-lg)' }}>
            {open.length > 1 ? <div className="toggles" role="group" aria-label="Hostel">{open.map((h) => <button key={h.building_id} type="button" className="toggle" aria-pressed={h === current} onClick={() => change(() => setHostelId(h.building_id))}>{h.name}</button>)}</div> : null}
            <div className="toggles" role="group" aria-label="Time of day">{SESSIONS.map((s) => <button key={s.value} type="button" className="toggle" aria-pressed={session === s.value} onClick={() => change(() => setSession(s.value))}>{s.label}</button>)}</div>
          </div>
          <div className="bento">
            <DataCard area="bento-wide" title={`${current.name}, ${formatDate(today)}`} testId="roll-form">
              {taken ? (
                <div className="form-stack" data-testid="roll-taken">
                  <Facts items={[{ label: 'In', value: taken.present_count }, { label: 'Absent', value: taken.absent_count }, { label: 'On leave', value: taken.records.length - taken.present_count - taken.absent_count }, { label: 'Taken', value: formatDateTime(taken.created_at) }]} />
                  <Quiet>{taken.absent_count > 0 ? `Absent: ${absentNames(taken)}.` : 'Nobody was absent.'}</Quiet>
                </div>
              ) : !hasPermission(me, 'attendance.mark') ? <Quiet>Not taken yet.</Quiet> : people.length === 0 ? <Quiet>Nobody lives in this hostel yet.</Quiet> : (
                <form onSubmit={(e) => { e.preventDefault(); save.mutate({ building_id: current.building_id, roll_call_date: today, session, records: people.map((p) => ({ student_id: p.student_id, status: markOf(p.student_id) })) }); }}>
                  <RowList
                    empty=""
                    rows={people.map((p) => ({
                      id: p.student_id,
                      title: p.name,
                      sub: `Room ${p.room_number}${out.has(p.student_id) ? (out.get(p.student_id) ? '. Out, late to return' : '. Signed out at the gate') : ''}`,
                      trailing: (
                        <span className="toggles" role="group" aria-label={p.name}>
                          {MARKS.map((m) => <button key={m.value} type="button" className="toggle" data-mark={m.value} aria-pressed={markOf(p.student_id) === m.value} onClick={() => setMarks({ ...marks, [p.student_id]: m.value })}>{m.label}</button>)}
                        </span>
                      ),
                    }))}
                  />
                  <div className="roll-save">
                    <span className="tabular" role="status">{count('present')} in, {count('absent')} absent, {count('on_leave')} on leave</span>
                    <button type="submit" className="btn btn-ink" disabled={save.isPending} data-testid="roll-save">{save.isPending ? 'Saving…' : 'Save roll call'}</button>
                    <FormError error={save.error} />
                  </div>
                </form>
              )}
            </DataCard>
            <DataCard area="bento-side" title="Earlier roll calls" testId="roll-history">
              <RowList empty="None yet." rows={mine.filter((r) => r !== taken).slice(0, 8).map((r) => ({ id: r.id, title: `${formatDate(r.roll_call_date)}, ${r.session}`, sub: r.absent_count > 0 ? `Absent: ${absentNames(r)}` : 'Nobody absent', trailing: `${r.present_count} in` }))} />
            </DataCard>
          </div>
        </>
      )}
    </div>
  );
}

// ---------------------------------------------------------------------------
// A family asks for a place and follows it to the bed.
// ---------------------------------------------------------------------------

type Child = HostelFamily['children'][number];
function progress(c: Child): string {
  const at = c.hostel_name ? ` in ${c.hostel_name}` : '';
  if (c.room_number) return `${c.hostel_name}, room ${c.room_number}, bed ${c.bed_number}`;
  switch (c.application_status) {
    case 'submitted': case 'under_review': return `Asked for a place${at}. The hostel will decide.`;
    case 'approved': return `Accepted${at}. The bed is being chosen.`;
    case 'waitlisted': return `On the waiting list${at}.`;
    case 'rejected': return `The request${at} was not accepted. You can ask again.`;
    default: return 'Lives at home';
  }
}

export function FamilyHostelCard() {
  const may = hasPermission(useAuth().me, 'hostel.application.create');
  const qc = useQueryClient();
  const family = useApiQuery<HostelFamily>(['hostel', 'family'], '/api/v1/hostel/family', {}, may);
  const [asking, setAsking] = useState<Child | null>(null);
  const [hostel, setHostel] = useState('');
  const ask = useMutation({
    mutationFn: (c: Child) => api.post('/api/v1/hostel/applications', { student_id: c.student_id, academic_year_id: c.academic_year_id, building_id: hostel }),
    onSuccess: () => setAsking(null),
    onSettled: () => qc.invalidateQueries({ queryKey: ['hostel'] }),
  });
  if (!may || (family.data && family.data.hostels.length === 0 && family.data.children.every((c) => !c.application_id && !c.room_number))) return null;
  const trailing = (c: Child) => {
    if (c.room_number) return <StatusPill status="allotted" />;
    if (['submitted', 'under_review', 'waitlisted'].includes(c.application_status ?? '')) return <span className="actions"><ActionButton label="Withdraw" confirm="Yes, withdraw" testId="hostel-withdraw" path={`/api/v1/hostel/applications/${c.application_id}/withdraw`} /></span>;
    if (c.application_status === 'approved') return <StatusPill status={c.application_status} />;
    return <span className="actions"><button type="button" className="btn" data-testid="hostel-ask" onClick={() => { ask.reset(); setHostel(''); setAsking(c); }}>Ask for a place</button></span>;
  };
  return (
    <DataCard title="Hostel" area="bento-full" testId="family-hostel">
      {family.isPending ? <Skeleton lines={2} /> : family.isError ? <ErrorState error={family.error} onRetry={() => family.refetch()} /> : (
        <RowList empty="No student is linked to you yet." rows={family.data.children.map((c) => ({ id: c.student_id, title: c.name, sub: progress(c), trailing: trailing(c) }))} />
      )}
      <DetailDrawer open={asking !== null} onClose={() => setAsking(null)} title={`A hostel place for ${asking?.name ?? ''}`} testId="hostel-ask-form">
        <form className="form-stack" onSubmit={(e) => { e.preventDefault(); if (asking) ask.mutate(asking); }}>
          <div className="choices" role="group" aria-label="Hostel">
            {(family.data?.hostels ?? []).map((h) => (
              <button key={h.building_id} type="button" className="choice" aria-pressed={hostel === h.building_id} onClick={() => setHostel(h.building_id)}>
                <span className="row-title">{h.name}</span>
                <span className="row-sub">{typeLabel(h.building_type)}, {h.free_beds === 0 ? 'full now' : h.free_beds === 1 ? '1 free bed' : `${h.free_beds} free beds`}</span>
              </button>
            ))}
          </div>
          <Quiet>The hostel decides, then chooses the room and bed. You will see it here.</Quiet>
          <FormError error={ask.error} />
          <button type="submit" className="btn btn-ink" disabled={!hostel || ask.isPending} data-testid="hostel-ask-send">{ask.isPending ? 'Sending…' : 'Send request'}</button>
        </form>
      </DetailDrawer>
    </DataCard>
  );
}
