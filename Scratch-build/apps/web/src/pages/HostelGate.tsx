import { useCallback, useEffect, useMemo, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../lib/api';
import { ErrorState, PageHeader, QueryState, buttonStyle, panelStyle, useApiQuery } from '../components/ui';

// Hostel gate IN/OUT (APP.md §5.2). Every scan carries a client id, so a
// scan that fails on flaky Wi-Fi is queued here and replayed through the
// batch endpoint later; the server de-duplicates replays.

type Student = { id: string; first_name: string; last_name: string; admission_number: string; residency?: string };
type Movement = { id: string; student_id: string; direction: 'in' | 'out'; recorded_at: string; late: boolean; out_pass_id?: string };
type Presence = { student_id: string; since: string; expected_return_at?: string; overdue: boolean };
type Scan = { student_id: string; direction: 'in' | 'out'; client_movement_id: string; client_recorded_at: string; override_reason?: string };

const QUEUE_KEY = 'gate.queue.v1';
const readQueue = (): Scan[] => { try { return JSON.parse(localStorage.getItem(QUEUE_KEY) ?? '[]'); } catch { return []; } };
const writeQueue = (q: Scan[]) => localStorage.setItem(QUEUE_KEY, JSON.stringify(q));
const cell: React.CSSProperties = { padding: 'var(--spacing-sm)', borderBottom: '1px solid var(--color-surfaceBorder)', textAlign: 'left' };

export default function HostelGatePage() {
  const qc = useQueryClient();
  // ponytail: one page of 100 students for names; a search endpoint is the upgrade for big campuses.
  const students = useApiQuery<{ data: Student[] }>(['students', 'gate'], '/api/v1/students', { page_size: '100' });
  const presence = useApiQuery<{ out: Presence[] }>(['hostel', 'presence'], '/api/v1/hostel/presence');
  const recent = useApiQuery<{ data: Movement[] }>(['hostel', 'gate'], '/api/v1/hostel/gate-movements', { page_size: '20' });
  const byId = useMemo(() => new Map((students.data?.data ?? []).map((s) => [s.id, s])), [students.data]);
  const name = (id: string) => { const s = byId.get(id); return s ? `${s.first_name} ${s.last_name}` : id.slice(0, 8); };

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

  async function record(direction: 'in' | 'out') {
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
        <p role="status" data-testid="gate-queue" style={{ ...panelStyle, marginBottom: 'var(--spacing-md)' }}>
          {queued} scan{queued === 1 ? '' : 's'} waiting to sync. <button style={buttonStyle} onClick={() => void flush()}>Sync now</button>
        </p>
      )}
      <section style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)', display: 'grid', gap: 'var(--spacing-sm)' }}>
        <label>
          Student{' '}
          <select value={studentId} onChange={(e) => setStudentId(e.target.value)} data-testid="gate-student">
            <option value="">Choose…</option>
            {(students.data?.data ?? []).map((s) => (
              <option key={s.id} value={s.id}>{s.first_name} {s.last_name} · {s.admission_number} · {s.residency === 'hosteller' ? 'hosteller' : 'day scholar'}</option>
            ))}
          </select>
        </label>
        <label>Override reason (only when policy must be bypassed) <input value={override} onChange={(e) => setOverride(e.target.value)} maxLength={500} /></label>
        <div style={{ display: 'flex', gap: 'var(--spacing-sm)' }}>
          <button style={buttonStyle} disabled={!studentId || busy} onClick={() => void record('out')} data-testid="gate-out">Mark OUT</button>
          <button style={buttonStyle} disabled={!studentId || busy} onClick={() => void record('in')} data-testid="gate-in">Mark IN</button>
        </div>
        {message && <p role="status" style={{ color: message.ok ? 'inherit' : 'var(--color-statusDanger, crimson)' }}>{message.text}</p>}
      </section>

      <section style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Currently out</h2>
        <QueryState query={presence} emptyTitle="Everyone is in" emptyBody="">
          {(d) => d.out.length === 0 ? <p>Everyone is in.</p> : (
            <table style={{ width: '100%', borderCollapse: 'collapse' }} data-testid="gate-presence">
              <thead><tr><th style={cell}>Student</th><th style={cell}>Out since</th><th style={cell}>Due back</th></tr></thead>
              <tbody>{d.out.map((p) => (
                <tr key={p.student_id}>
                  <td style={cell}>{name(p.student_id)}</td>
                  <td style={cell}>{new Date(p.since).toLocaleString()}</td>
                  <td style={cell}>{p.expected_return_at ? new Date(p.expected_return_at).toLocaleString() : '—'}{p.overdue && <strong> · OVERDUE</strong>}</td>
                </tr>
              ))}</tbody>
            </table>
          )}
        </QueryState>
      </section>

      <section style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Recent movements</h2>
        {recent.isError ? <ErrorState error={recent.error} onRetry={() => recent.refetch()} /> : (
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <tbody>{(recent.data?.data ?? []).map((m) => (
              <tr key={m.id}>
                <td style={cell}>{new Date(m.recorded_at).toLocaleString()}</td>
                <td style={cell}>{name(m.student_id)}</td>
                <td style={cell}>{m.direction.toUpperCase()}{m.late && ' · late'}</td>
                <td style={cell}>{m.out_pass_id ? 'on out-pass' : ''}</td>
              </tr>
            ))}</tbody>
          </table>
        )}
      </section>
    </div>
  );
}
