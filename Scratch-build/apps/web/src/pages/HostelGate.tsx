import { useCallback, useEffect, useMemo, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../lib/api';
import { ErrorState, PageHeader, QueryState, Skeleton, buttonStyle, useApiQuery } from '../components/ui';
import { cardStyle, controlStyle, fieldStyle } from '../components/ListChrome';
import { Select } from '../components/Select';
import { DataCard, RowList, StatusChip, StatusPill } from '../components/Data';
import { formatDateTime } from '../lib/format';

// Hostel gate IN/OUT (APP.md §5.2). Every scan carries a client id, so a
// scan that fails on flaky Wi-Fi is queued here and replayed through the
// batch endpoint later; the server de-duplicates replays.

type Resident = { student_id: string; name: string; room_number: string; building_name: string };
type Movement = { id: string; student_id: string; direction: 'in' | 'out'; recorded_at: string; late: boolean; out_pass_id?: string };
type Presence = { student_id: string; since: string; expected_return_at?: string; overdue: boolean };
type Scan = { student_id: string; direction: 'in' | 'out'; client_movement_id: string; client_recorded_at: string; override_reason?: string };

const QUEUE_KEY = 'gate.queue.v1';
const readQueue = (): Scan[] => { try { return JSON.parse(localStorage.getItem(QUEUE_KEY) ?? '[]'); } catch { return []; } };
const writeQueue = (q: Scan[]) => localStorage.setItem(QUEUE_KEY, JSON.stringify(q));

export default function HostelGatePage() {
  const qc = useQueryClient();
  const residents = useApiQuery<{ data: Resident[] }>(['hostel', 'residents'], '/api/v1/hostel/residents');
  const presence = useApiQuery<{ out: Presence[] }>(['hostel', 'presence'], '/api/v1/hostel/presence');
  const recent = useApiQuery<{ data: Movement[] }>(['hostel', 'gate'], '/api/v1/hostel/gate-movements', { page_size: '20' });
  const byId = useMemo(() => new Map((residents.data?.data ?? []).map((s) => [s.student_id, s.name])), [residents.data]);
  const name = (id: string) => byId.get(id) ?? (residents.isPending ? '…' : 'Former resident');

  const [studentId, setStudentId] = useState('');
  const [override, setOverride] = useState('');
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null);
  const [queued, setQueued] = useState(readQueue().length);
  const [busy, setBusy] = useState(false);

  const refresh = useCallback(() => qc.invalidateQueries({ queryKey: ['hostel'] }), [qc]);

  const flush = useCallback(async () => {
    const q = readQueue();
    if (q.length === 0) return;
    try {
      await api.post('/api/v1/hostel/gate-movements/batch', { movements: q.slice(0, 200) });
      writeQueue(readQueue().slice(Math.min(q.length, 200)));
      setQueued(readQueue().length);
      refresh();
    } catch { /* still offline: keep the queue */ }
  }, [refresh]);

  useEffect(() => {
    void flush();
    window.addEventListener('online', flush);
    return () => window.removeEventListener('online', flush);
  }, [flush]);

  async function record(direction: 'in' | 'out', studentId: string) {
    if (!studentId) return;
    const scan: Scan = { student_id: studentId, direction, client_movement_id: crypto.randomUUID(), client_recorded_at: new Date().toISOString() };
    if (override.trim()) scan.override_reason = override.trim();
    setBusy(true);
    try {
      await api.post('/api/v1/hostel/gate-movements', scan);
      setMessage({ ok: true, text: `${name(studentId)} marked ${direction.toUpperCase()}.` });
      setOverride('');
      refresh();
    } catch (e) {
      if (e instanceof ApiError && e.code === 'platform.transport') {
        writeQueue([...readQueue(), scan]);
        setQueued(readQueue().length);
        setMessage({ ok: true, text: `No connection: ${name(studentId)} ${direction.toUpperCase()} saved and will sync automatically.` });
      } else {
        setMessage({ ok: false, text: e instanceof Error ? e.message : String(e) });
      }
    } finally {
      setBusy(false);
    }
  }

  return (
    <div>
      <PageHeader title="Hostel gate" breadcrumb="Campus › Hostel › Gate" />
      {queued > 0 && (
        <p role="status" data-testid="gate-queue" style={{ ...cardStyle, marginBottom: 'var(--spacing-md)' }}>
          {queued} scan{queued === 1 ? '' : 's'} waiting to sync. <button style={buttonStyle} onClick={() => void flush()}>Sync now</button>
        </p>
      )}
      <div className="bento">
      <DataCard title="Record a movement" area="bento-side">
        <div style={{ display: 'grid', gap: 'var(--spacing-lg)' }}>
        <div style={labelStyle}>
          <span>Student</span>
          <Select
            label="Student"
            testId="gate-student"
            value={studentId}
            onChange={setStudentId}
            options={(residents.data?.data ?? []).map((s) => ({ value: s.student_id, label: `${s.name}, ${s.building_name} ${s.room_number}` }))}
          />
        </div>
        <label style={labelStyle}>
          Override reason
          <input style={{ ...fieldStyle, width: '100%', borderRadius: 'var(--radius-tile)' }} value={override} onChange={(e) => setOverride(e.target.value)} maxLength={500} placeholder="Only to bypass the rules" />
        </label>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 'var(--spacing-sm)' }}>
          <button style={{ ...buttonStyle, opacity: !studentId || busy ? 0.45 : 1 }} disabled={!studentId || busy} onClick={() => void record('out', studentId)} data-testid="gate-out">Mark OUT</button>
          <button style={{ ...controlStyle, fontWeight: 600, opacity: !studentId || busy ? 0.45 : 1 }} disabled={!studentId || busy} onClick={() => void record('in', studentId)} data-testid="gate-in">Mark IN</button>
        </div>
        {message && <p role="status" style={{ color: message.ok ? 'inherit' : 'var(--color-statusDanger, crimson)' }}>{message.text}</p>}
        </div>
      </DataCard>

      <DataCard title="Currently out" area="bento-wide">
        <QueryState query={presence} emptyTitle="Everyone is in" emptyBody="">
          {(d) => (
            <div data-testid="gate-presence">
              <RowList
                empty="Everyone is in."
                rows={d.out.map((p) => ({ id: p.student_id, title: name(p.student_id), sub: `Out since ${formatDateTime(p.since)}${p.expected_return_at ? `, due back ${formatDateTime(p.expected_return_at)}` : ''}`, trailing: <span className="actions">{p.overdue ? <StatusPill status="overdue" /> : null}<button type="button" className="btn" disabled={busy} onClick={() => void record('in', p.student_id)} aria-label={`Mark ${name(p.student_id)} in`}>Mark in</button></span> }))}
              />
            </div>
          )}
        </QueryState>
      </DataCard>

      <DataCard title="Recent movements" area="bento-full">
        {recent.isPending ? <Skeleton lines={2} /> : recent.isError ? <ErrorState error={recent.error} onRetry={() => recent.refetch()} /> : (
          <RowList
            empty="No movements recorded yet."
            rows={recent.data.data.map((m) => ({ id: m.id, title: name(m.student_id), sub: `${formatDateTime(m.recorded_at)}${m.out_pass_id ? ', on out-pass' : ''}`, trailing: m.late ? <StatusChip tone="wait">{`${m.direction.toUpperCase()}, late`}</StatusChip> : m.direction.toUpperCase() }))}
          />
        )}
      </DataCard>
      </div>
    </div>
  );
}

const labelStyle: React.CSSProperties = { display: 'grid', gap: 'var(--spacing-xs)', fontSize: 'var(--text-label-size)', fontWeight: 500 };
