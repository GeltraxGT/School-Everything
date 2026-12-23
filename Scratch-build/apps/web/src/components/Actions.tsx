import { useState } from 'react';
import { useMutation, useQueries, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../lib/api';
import { useAuth } from '../lib/auth';
import { hasPermission } from '../lib/permissions';
import { formatDate, formatDateTime, formatMoney } from '../lib/format';
import type { ListResponse } from '../lib/types';
import { DataCard, Quiet, RowList } from './Data';
import { Skeleton } from './ui';
import { useStudentNames } from './lookups';

/** One button, one server action. `confirm` asks a second time in
 *  place, for anything that cannot be undone from the screen. */
export function ActionButton({ label, path, body = {}, method = 'post', confirm, ink, testId, onDone }: {
  label: string;
  path: string;
  body?: unknown;
  method?: 'post' | 'patch';
  /** The words on the second button, e.g. "Yes, reject". */
  confirm?: string;
  ink?: boolean;
  testId?: string;
  onDone?: () => void;
}) {
  const qc = useQueryClient();
  const [asking, setAsking] = useState(false);
  const run = useMutation({
    mutationFn: () => api[method](path, body),
    onSuccess: () => { setAsking(false); onDone?.(); },
    // Refresh after a refusal too: someone else may have decided first.
    onSettled: () => qc.invalidateQueries(),
  });
  const press = () => run.mutate();
  return (
    <>
      {asking ? (
        <>
          <button type="button" className="btn btn-ink" disabled={run.isPending} onClick={press} data-testid={testId ? `${testId}-confirm` : undefined}>{confirm}</button>
          <button type="button" className="btn" autoFocus disabled={run.isPending} onClick={() => setAsking(false)}>Cancel</button>
        </>
      ) : (
        <button type="button" className={ink ? 'btn btn-ink' : 'btn'} disabled={run.isPending} onClick={confirm ? () => setAsking(true) : press} data-testid={testId}>{label}</button>
      )}
      <FormError error={run.error} />
    </>
  );
}

/** The server's reason, in place, under the thing that failed. */
export function FormError({ error }: { error: unknown }) {
  if (!error) return null;
  return <span role="alert" className="action-error">{error instanceof ApiError ? error.message : 'That did not work. Try again.'}</span>;
}

// Everything a person can accept or reject, from the lists the server
// already keeps. A queue shows only for people who may decide it.
interface Pending { id: string; status: string; created_at?: string; student_id?: string; applicant_first_name?: string; applicant_last_name?: string; reason?: string; amount?: number; currency?: string; leave_at?: string; expected_return_at?: string }
interface Queue {
  label: string;
  one: string;
  perm: string;
  path: string;
  statuses: string[];
  sub: (r: Pending) => string;
  /** Moves money or changes a bill, so accepting asks twice. */
  money?: boolean;
  decide?: boolean;
}
const MONEY = (r: Pending) => `${formatMoney(r.amount ?? 0, r.currency)}. ${r.reason ?? ''}`;
export const QUEUES = {
  outpass: { label: 'Out-passes', one: 'Out-pass', perm: 'hostel.leave.approve', path: '/api/v1/hostel/out-passes', statuses: ['requested'], sub: (r) => `${r.reason}. ${formatDateTime(r.leave_at)} to ${formatDateTime(r.expected_return_at)}` },
  hostel: { label: 'Hostel places', one: 'Hostel place', perm: 'hostel.allocation.manage', path: '/api/v1/hostel/applications', statuses: ['submitted', 'under_review', 'waitlisted'], sub: (r) => `Asked on ${formatDate(r.created_at)}${r.status === 'waitlisted' ? '. On the waiting list' : ''}` },
  admission: { label: 'Admissions', one: 'Admission', perm: 'admissions.application.review', path: '/api/v1/admissions/applications', statuses: ['submitted', 'under_review'], sub: (r) => `Applied ${formatDate(r.created_at)}`, decide: true },
  refund: { label: 'Refunds', one: 'Refund', perm: 'finance.payment.refund', path: '/api/v1/finance/refunds', statuses: ['requested'], sub: MONEY, money: true },
  waiver: { label: 'Waivers', one: 'Waiver', perm: 'finance.payment.refund', path: '/api/v1/finance/waivers', statuses: ['requested'], sub: MONEY, money: true },
} satisfies Record<string, Queue>;
export type QueueKey = keyof typeof QUEUES;

/** Accept and Reject for one record; nothing once it is decided or
 *  when this person may not decide it. */
export function Decide({ queue, row, onDone }: { queue: QueueKey; row: { id: string; status: string }; onDone?: (word: string) => void }) {
  const { me } = useAuth();
  const q: Queue = QUEUES[queue];
  if (!q.statuses.includes(row.status) || !hasPermission(me, q.perm)) return null;
  const at = (verb: 'approve' | 'reject') => `${q.path}/${row.id}/${q.decide ? 'decide' : verb}`;
  return (
    <span className="actions" data-testid="decide">
      <ActionButton label="Accept" ink testId="accept" path={at('approve')} body={q.decide ? { decision: 'accepted' } : {}} confirm={q.money ? 'Yes, accept' : undefined} onDone={() => onDone?.('Accepted')} />
      <ActionButton label="Reject" testId="reject" path={at('reject')} body={q.decide ? { decision: 'rejected' } : {}} confirm="Yes, reject" onDone={() => onDone?.('Rejected')} />
    </span>
  );
}

/** The open requests this person can decide, oldest first. */
export function useWaiting(only?: QueueKey[]) {
  const { me } = useAuth();
  const wanted = (Object.keys(QUEUES) as QueueKey[]).filter((k) => (!only || only.includes(k)) && hasPermission(me, QUEUES[k].perm));
  const asks = wanted.flatMap((key) => QUEUES[key].statuses.map((status) => ({ key, status })));
  const results = useQueries({
    queries: asks.map(({ key, status }) => ({
      queryKey: ['waiting', key, status],
      // ponytail: the first 50 of each kind; the count below is the real total.
      queryFn: async () => (await api.get<ListResponse<Pending>>(QUEUES[key].path, { status, page_size: '50' })).data,
    })),
  });
  const counts = new Map<QueueKey, number>();
  asks.forEach(({ key }, i) => counts.set(key, (counts.get(key) ?? 0) + (results[i].data?.pagination.total_items ?? 0)));
  return {
    rows: asks.flatMap(({ key }, i) => (results[i].data?.data ?? []).map((row) => ({ key, row }))).sort((a, b) => (a.row.created_at ?? '').localeCompare(b.row.created_at ?? '')),
    counts: [...counts].filter(([, n]) => n > 0),
    total: [...counts.values()].reduce((n, c) => n + c, 0),
    isPending: results.some((r) => r.isPending),
    failed: results.some((r) => r.isError),
    allowed: wanted.length > 0,
  };
}

const SHOWN = 5;

/** "Waiting for you": accept or reject without leaving the page. */
export function WaitingCard({ only, area = 'bento-full', title = 'Waiting for you' }: { only?: QueueKey[]; area?: string; title?: string }) {
  const w = useWaiting(only);
  const [kind, setKind] = useState<QueueKey | null>(null);
  const [all, setAll] = useState(false);
  const [said, setSaid] = useState('');
  // A kind that has just been emptied falls back to everything.
  const active = w.counts.some(([k]) => k === kind) ? kind : null;
  const rows = w.rows.filter((r) => !active || r.key === active);
  const student = useStudentNames(w.rows.flatMap((r) => (r.row.student_id ? [r.row.student_id] : [])));
  if (!w.allowed) return null;
  const who = (r: Pending) => (r.student_id ? student(r.student_id) : `${r.applicant_first_name} ${r.applicant_last_name}`);
  return (
    <DataCard testId="waiting" area={area} title={w.total > 0 ? `${title}, ${w.total}` : title}>
      {w.counts.length > 1 ? (
        <div className="actions" role="group" aria-label="Kind of request" style={{ marginBottom: 'var(--spacing-md)' }}>
          <button type="button" className="toggle" aria-pressed={!active} onClick={() => setKind(null)}>All</button>
          {w.counts.map(([k, n]) => <button key={k} type="button" className="toggle" aria-pressed={active === k} onClick={() => setKind(k)}>{QUEUES[k].label} {n}</button>)}
        </div>
      ) : null}
      {w.isPending ? <Skeleton lines={3} /> : (
        <RowList
          empty="Nothing is waiting for a decision."
          rows={(all ? rows : rows.slice(0, SHOWN)).map(({ key, row }) => ({
            id: `${key}-${row.id}`,
            title: who(row),
            sub: `${QUEUES[key].one}. ${QUEUES[key].sub(row)}`,
            trailing: <Decide queue={key} row={row} onDone={(word) => setSaid(`${word}: ${who(row)}, ${QUEUES[key].one.toLowerCase()}.`)} />,
          }))}
        />
      )}
      {rows.length > SHOWN ? <p style={{ marginTop: 'var(--spacing-md)' }}><button type="button" className="text-btn" onClick={() => setAll(!all)}>{all ? 'Show fewer' : `Show all ${rows.length}`}</button></p> : null}
      {w.failed ? <Quiet>Some requests could not be loaded. Reload the page to try again.</Quiet> : null}
      <p role="status" className="row-sub">{said}</p>
    </DataCard>
  );
}
