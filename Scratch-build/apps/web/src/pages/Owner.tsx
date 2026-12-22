import { Fragment, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '../lib/api';
import { ErrorState, PageHeader, QueryState, buttonStyle, useApiQuery } from '../components/ui';
import { cardStyle, fieldStyle, prettyFilterValue, tableCellStyle, tableHeadStyle } from '../components/ListChrome';
import { Select } from '../components/Select';

// Owner / developer console (APP.md §5.1): schools, feature switches,
// plans (rate-limit multiplier), blocks, live usage and the audit trail.

type TenantSummary = { id: string; legal_name: string; short_name?: string; type: string; status: string; plan: string; disabled_modules: string[] };
type Entitlements = { tenant_id: string; modules: Record<string, boolean> };
type Plan = { tenant_id: string; plan: string; max_students?: number | null; max_staff?: number | null; notes?: string; rate_multiplier: number };
type Block = { id: string; kind: string; value: string; reason: string; expires_at?: string | null; created_at: string; revoked_at?: string | null };
type Usage = { tenant_id: string; requests: number; rate_limited: number; blocked: number };
type Audit = { id: string; actor_user_id: string; action: string; target: string; created_at: string };
type MyEntitlements = { tenant_id: string; plan: string; modules: Record<string, boolean> };

const PLANS = ['free', 'standard', 'premium', 'enterprise'];
const cell = tableCellStyle;
const ghost: React.CSSProperties = { ...buttonStyle, background: 'transparent', color: 'var(--color-brandPrimary)', border: '1px solid var(--color-surfaceBorder)' };

/** Modules the active institution may use; null while unknown (show everything). */
export function useEntitlements(): { modules: Record<string, boolean> | null } {
  const q = useQuery({
    queryKey: ['platform', 'entitlements', 'me'],
    queryFn: async () => (await api.get<MyEntitlements>('/api/v1/platform/entitlements/me')).data,
    staleTime: 60_000,
    retry: false,
  });
  return { modules: q.data?.modules ?? null };
}

export default function OwnerConsole() {
  const [tab, setTab] = useState<'schools' | 'blocks' | 'usage' | 'audit'>('schools');
  return (
    <div>
      <PageHeader title="Owner console" breadcrumb="Platform" />
      <div role="tablist" style={{ display: 'flex', gap: 'var(--spacing-sm)', marginBottom: 'var(--spacing-lg)' }}>
        {(['schools', 'blocks', 'usage', 'audit'] as const).map((t) => (
          <button key={t} role="tab" aria-selected={tab === t} data-testid={`owner-tab-${t}`} onClick={() => setTab(t)} style={tab === t ? buttonStyle : ghost}>
            {t[0].toUpperCase() + t.slice(1)}
          </button>
        ))}
      </div>
      {tab === 'schools' && <Schools />}
      {tab === 'blocks' && <Blocks />}
      {tab === 'usage' && <UsageTab />}
      {tab === 'audit' && <AuditTab />}
    </div>
  );
}

function Schools() {
  const q = useApiQuery<{ data: TenantSummary[] }>(['platform', 'tenants'], '/api/v1/platform/tenants');
  const [open, setOpen] = useState<string | null>(null);
  return (
    <QueryState query={q} emptyTitle="No institutions" emptyBody="Create a tenant first.">
      {(d) => (
        <div style={cardStyle}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr><th style={tableHeadStyle}>Institution</th><th style={tableHeadStyle}>Type</th><th style={tableHeadStyle}>Status</th><th style={tableHeadStyle}>Plan</th><th style={tableHeadStyle}>Switched off</th><th style={tableHeadStyle} /></tr></thead>
            <tbody>
              {d.data.map((t) => (
                <Fragment key={t.id}>
                  <tr data-testid={`tenant-row-${t.id}`}>
                    <td style={cell}>{t.legal_name}</td>
                    <td style={cell}>{t.type}</td>
                    <td style={cell}>{t.status}</td>
                    <td style={cell}>{t.plan}</td>
                    <td style={cell}>{t.disabled_modules.length ? t.disabled_modules.join(', ') : '—'}</td>
                    <td style={cell}><button style={ghost} onClick={() => setOpen(open === t.id ? null : t.id)}>{open === t.id ? 'Close' : 'Manage'}</button></td>
                  </tr>
                  {open === t.id && (
                    <tr><td colSpan={6} style={cell}><TenantEditor tenantId={t.id} /></td></tr>
                  )}
                </Fragment>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </QueryState>
  );
}

function TenantEditor({ tenantId }: { tenantId: string }) {
  const qc = useQueryClient();
  const ent = useApiQuery<Entitlements>(['platform', 'ent', tenantId], `/api/v1/platform/tenants/${tenantId}/entitlements`);
  const plan = useApiQuery<Plan>(['platform', 'plan', tenantId], `/api/v1/platform/tenants/${tenantId}/plan`);
  const refresh = () => qc.invalidateQueries({ queryKey: ['platform'] });
  const toggle = useMutation({
    mutationFn: (m: Record<string, boolean>) => api.put(`/api/v1/platform/tenants/${tenantId}/entitlements`, { modules: m }),
    onSuccess: refresh,
  });
  const setPlan = useMutation({
    mutationFn: (p: string) => api.put(`/api/v1/platform/tenants/${tenantId}/plan`, { plan: p }),
    onSuccess: refresh,
  });
  if (ent.error || plan.error) return <ErrorState error={ent.error ?? plan.error} onRetry={() => { ent.refetch(); plan.refetch(); }} />;
  if (!ent.data || !plan.data) return <p>Loading…</p>;
  return (
    <div style={{ display: 'grid', gap: 'var(--spacing-md)' }}>
      <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 'var(--spacing-sm)' }}>
        <span>Plan</span>
        <span style={{ width: 200 }}>
          <Select label="Plan" testId="plan-select" value={plan.data.plan} disabled={setPlan.isPending} onChange={(p) => setPlan.mutate(p)} options={PLANS.map((p) => ({ value: p, label: prettyFilterValue(p) }))} />
        </span>
        <small>rate limits ×{plan.data.rate_multiplier}</small>
      </div>
      <fieldset style={{ display: 'flex', flexWrap: 'wrap', gap: 'var(--spacing-md)', border: 'none', padding: 0 }}>
        <legend>Features</legend>
        {Object.entries(ent.data.modules).sort().map(([m, on]) => (
          <label key={m} style={{ display: 'flex', gap: 'var(--spacing-xs)', alignItems: 'center' }}>
            <input type="checkbox" checked={on} disabled={toggle.isPending} onChange={() => toggle.mutate({ [m]: !on })} data-testid={`module-${m}`} />
            {m}
          </label>
        ))}
      </fieldset>
      {(toggle.error || setPlan.error) && <ErrorState error={toggle.error ?? setPlan.error} />}
    </div>
  );
}

function Blocks() {
  const qc = useQueryClient();
  const q = useApiQuery<{ data: Block[] }>(['platform', 'blocks'], '/api/v1/platform/blocks', { active: 'true' });
  const [form, setForm] = useState({ kind: 'ip', value: '', reason: '', hours: '' });
  const create = useMutation({
    mutationFn: () => api.post('/api/v1/platform/blocks', {
      kind: form.kind, value: form.value, reason: form.reason,
      expires_at: form.hours ? new Date(Date.now() + Number(form.hours) * 3_600_000).toISOString() : undefined,
    }),
    onSuccess: () => { setForm({ ...form, value: '', reason: '' }); qc.invalidateQueries({ queryKey: ['platform', 'blocks'] }); },
  });
  const revoke = useMutation({
    mutationFn: (id: string) => api.delete(`/api/v1/platform/blocks/${id}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['platform', 'blocks'] }),
  });
  return (
    <div style={{ display: 'grid', gap: 'var(--spacing-lg)' }}>
      <form style={{ ...cardStyle, display: 'flex', gap: 'var(--spacing-sm)', flexWrap: 'wrap', alignItems: 'end' }} onSubmit={(e) => { e.preventDefault(); create.mutate(); }}>
        <div>Kind <Select label="Kind" value={form.kind} onChange={(kind) => setForm({ ...form, kind })} options={[{ value: 'ip', label: 'IP' }, { value: 'user', label: 'User ID' }, { value: 'tenant', label: 'Tenant ID' }]} /></div>
        <label>Value <input required style={fieldStyle} value={form.value} onChange={(e) => setForm({ ...form, value: e.target.value })} data-testid="block-value" /></label>
        <label>Reason <input style={fieldStyle} value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} /></label>
        <label>Hours (blank = until lifted) <input type="number" min="1" style={fieldStyle} value={form.hours} onChange={(e) => setForm({ ...form, hours: e.target.value })} /></label>
        <button style={buttonStyle} disabled={create.isPending}>Block</button>
        {create.error && <ErrorState error={create.error} />}
      </form>
      <QueryState query={q} emptyTitle="No active blocks" emptyBody="Nothing is blocked right now.">
        {(d) => (
          <table style={{ ...cardStyle, padding: 0, width: '100%', borderCollapse: 'separate', borderSpacing: 0 }}>
            <tbody>
              {d.data.map((b) => (
                <tr key={b.id}>
                  <td style={cell}>{b.kind}</td><td style={cell}><code>{b.value}</code></td><td style={cell}>{b.reason || '—'}</td>
                  <td style={cell}>{b.expires_at ? `until ${new Date(b.expires_at).toLocaleString()}` : 'until lifted'}</td>
                  <td style={cell}><button style={ghost} disabled={revoke.isPending} onClick={() => revoke.mutate(b.id)}>Lift</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </QueryState>
    </div>
  );
}

function UsageTab() {
  const q = useQuery({
    queryKey: ['platform', 'usage'],
    queryFn: async () => (await api.get<{ since: string; data: Usage[] }>('/api/v1/platform/usage')).data,
    refetchInterval: 15_000,
  });
  const names = useApiQuery<{ data: TenantSummary[] }>(['platform', 'tenants'], '/api/v1/platform/tenants');
  const nameOf = (id: string) => (id ? names.data?.data.find((t) => t.id === id)?.legal_name ?? id : 'Anonymous');
  return (
    <QueryState query={q} emptyTitle="No traffic yet" emptyBody="Counters reset when the server restarts.">
      {(d) => (
        <div style={cardStyle}>
          <p>Since {new Date(d.since).toLocaleString()} (this server process)</p>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead><tr><th style={tableHeadStyle}>Institution</th><th style={tableHeadStyle}>Requests</th><th style={tableHeadStyle}>Rate-limited</th><th style={tableHeadStyle}>Blocked</th></tr></thead>
            <tbody>{d.data.map((u) => <tr key={u.tenant_id || 'anon'}><td style={cell}>{nameOf(u.tenant_id)}</td><td style={cell}>{u.requests}</td><td style={cell}>{u.rate_limited}</td><td style={cell}>{u.blocked}</td></tr>)}</tbody>
          </table>
        </div>
      )}
    </QueryState>
  );
}

function AuditTab() {
  const q = useApiQuery<{ data: Audit[] }>(['platform', 'audit'], '/api/v1/platform/audit');
  return (
    <QueryState query={q} emptyTitle="No operator actions yet" emptyBody="Changes made here are recorded.">
      {(d) => (
        <table style={{ ...cardStyle, padding: 0, width: '100%', borderCollapse: 'separate', borderSpacing: 0 }}>
          <tbody>{d.data.map((a) => <tr key={a.id}><td style={cell}>{new Date(a.created_at).toLocaleString()}</td><td style={cell}>{a.action}</td><td style={cell}><code>{a.target}</code></td></tr>)}</tbody>
        </table>
      )}
    </QueryState>
  );
}
