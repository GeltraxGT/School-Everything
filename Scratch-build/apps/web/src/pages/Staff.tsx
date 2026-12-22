import { useEffect, useState, type FormEvent } from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router-dom';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { ActionButton, FormError } from '../components/Actions';
import { DataCard, Person, Quiet, RowList, StatusChip } from '../components/Data';
import { DetailDrawer, prettyFilterValue } from '../components/ListChrome';
import { ListPage } from '../components/ListPage';
import { Select } from '../components/Select';
import { panelStyle, useApiQuery } from '../components/ui';
import { api, setCsrfToken } from '../lib/api';
import { useAuth } from '../lib/auth';
import { formatDate } from '../lib/format';
import { STAFF_ROLES, hasPermission, normalizeRole } from '../lib/permissions';
import type { Invitation, ListResponse, LoginResponse, RoleAssignment, StaffMember } from '../lib/types';
import { useHostels } from './Hostel';

// Staff: who works here, what each person does, and who may sign in.

const WARDEN = 'hostel_warden';
const roleLabel = (role: string) => STAFF_ROLES.find((r) => r.value === normalizeRole(role))?.label ?? prettyFilterValue(role);
const jobs = (roles: RoleAssignment[]) => [...new Set(roles.map((r) => normalizeRole(r.role)))];

function useJobText() {
  const { me } = useAuth();
  const hostels = useHostels(hasPermission(me, 'hostel.structure.read'));
  const name = (id: string | null) => hostels.data?.data.find((h) => h.building_id === id)?.name;
  return {
    job: (roles: RoleAssignment[]) => jobs(roles).map(roleLabel).join(', '),
    hostels: (roles: RoleAssignment[]) => {
      const mine = roles.filter((r) => normalizeRole(r.role) === WARDEN);
      if (mine.length === 0) return '';
      if (mine.some((r) => r.scope_type !== 'hostel_building')) return 'All hostels';
      return mine.map((r) => name(r.scope_id) ?? '…').join(', ');
    },
  };
}

export function StaffPage() {
  const { me } = useAuth();
  const [params, setParams] = useSearchParams();
  const [editing, setEditing] = useState<StaffMember | null>(null);
  const text = useJobText();
  const mayInvite = hasPermission(me, 'identity.user.invite') && hasPermission(me, 'identity.role.assign');
  const mayManage = hasPermission(me, 'identity.user.manage');
  const close = () => setParams((p) => { for (const k of ['add', 'role', 'hostel']) p.delete(k); return p; }, { replace: true });
  return (
    <>
      <ListPage<StaffMember>
        title="Staff" breadcrumb="People › Staff" endpoint="/api/v1/identity/users" queryKey={['staff']}
        detailBase={null} statusOptions={['active', 'suspended']} statusLabels={{ active: 'Working here', suspended: 'Access removed' }}
        emptyTitle="No staff here" emptyBody="Use Add staff to give someone a login." testId="staff-table"
        summary={mayInvite ? <PendingInvitations /> : undefined}
        columns={[
          { header: 'Name', render: (s) => <><Person name={s.display_name || s.email} /><span className="row-sub">{s.email}</span></> },
          { header: 'Role', render: (s) => <>{text.job(s.roles)}<span className="row-sub">{text.hostels(s.roles)}</span></> },
          { header: 'Access', render: (s) => <StatusChip tone={s.status === 'active' ? 'good' : 'rest'}>{s.status === 'active' ? 'Can sign in' : 'Removed'}</StatusChip> },
          ...(mayManage ? [{
            header: 'Actions',
            render: (s: StaffMember) => s.id === me?.user.id ? <Quiet>This is you</Quiet> : (
              <span className="actions" style={{ flexWrap: 'nowrap' }}>
                {s.status === 'active' ? (
                  <>
                    {/* A person with several jobs keeps them: this form sets one. */}
                    {jobs(s.roles).length === 1 ? <button type="button" className="btn" onClick={() => setEditing(s)} data-testid="staff-change">Change role</button> : null}
                    <ActionButton label="Remove" confirm="Yes, remove access" method="patch" path={`/api/v1/identity/users/${s.id}`} body={{ status: 'suspended' }} testId="staff-remove" />
                  </>
                ) : <ActionButton label="Restore" method="patch" path={`/api/v1/identity/users/${s.id}`} body={{ status: 'active' }} testId="staff-restore" />}
              </span>
            ),
          }] : []),
        ]}
      />
      <DetailDrawer open={mayInvite && params.has('add')} onClose={close} title="Add staff" testId="staff-form">
        <InviteForm role={params.get('role') ?? ''} hostel={params.get('hostel')} />
      </DetailDrawer>
      <DetailDrawer open={editing !== null} onClose={() => setEditing(null)} title={editing?.display_name || 'Change role'} testId="staff-form">
        {editing ? <ChangeRoleForm key={editing.id} person={editing} onDone={() => setEditing(null)} /> : null}
      </DetailDrawer>
    </>
  );
}

function PendingInvitations() {
  const { me } = useAuth();
  const text = useJobText();
  const query = useApiQuery<ListResponse<Invitation>>(['invitations'], '/api/v1/identity/invitations', { page_size: '100' }, hasPermission(me, 'identity.user.read'));
  const waiting = (query.data?.data ?? []).filter((i) => i.status === 'pending' && Date.parse(i.expires_at) > Date.now());
  if (waiting.length === 0) return null;
  return (
    <DataCard title="Invited, not joined yet" testId="invitations">
      <RowList
        empty=""
        rows={waiting.map((i) => ({
          id: i.id,
          title: i.display_name || i.email,
          sub: [i.display_name ? i.email : '', text.job(i.roles), text.hostels(i.roles), `link works until ${formatDate(i.expires_at)}`].filter(Boolean).join(', '),
          trailing: <span className="actions"><ActionButton label="Cancel invitation" confirm="Yes, cancel it" path={`/api/v1/identity/invitations/${i.id}/cancel`} /></span>,
        }))}
      />
    </DataCard>
  );
}

/** Role, plus hostels for a warden. Reports null until it is complete. */
function RoleFields({ initial, onChange }: { initial: RoleAssignment[]; onChange: (roles: RoleAssignment[] | null) => void }) {
  const { me } = useAuth();
  const tenant = me?.active_tenant_id ?? null;
  const [role, setRole] = useState(initial[0] ? normalizeRole(initial[0].role) : '');
  const [all, setAll] = useState(initial.some((r) => normalizeRole(r.role) === WARDEN && r.scope_type === 'tenant'));
  const [picked, setPicked] = useState(initial.flatMap((r) => (r.scope_type === 'hostel_building' && r.scope_id ? [r.scope_id] : [])));
  const hostels = useHostels(role === WARDEN);
  const report = (nextRole: string, nextAll: boolean, ids: string[]) => {
    setRole(nextRole); setAll(nextAll); setPicked(ids);
    if (nextRole === WARDEN && !nextAll) onChange(ids.length ? ids.map((id) => ({ role: WARDEN, scope_type: 'hostel_building', scope_id: id })) : null);
    else onChange(nextRole ? [{ role: nextRole, scope_type: 'tenant', scope_id: tenant }] : null);
  };
  const chosen = STAFF_ROLES.find((r) => r.value === role);
  return (
    <>
      <div className="form-field">
        <span>Role</span>
        <Select label="Role" testId="staff-role" value={role} onChange={(r) => report(r, all, picked)} options={STAFF_ROLES.map(({ value, label }) => ({ value, label }))} />
        {chosen ? <span className="row-sub">{chosen.does}</span> : null}
      </div>
      {role === WARDEN ? (
        <div className="form-field">
          <span id="warden-hostels">Hostels they look after</span>
          <div className="toggles" role="group" aria-labelledby="warden-hostels">
            {(hostels.data?.data ?? []).filter((h) => h.status !== 'inactive' || picked.includes(h.building_id)).map((h) => {
              const on = !all && picked.includes(h.building_id);
              return <button key={h.building_id} type="button" className="toggle" aria-pressed={on} onClick={() => report(role, false, on ? picked.filter((x) => x !== h.building_id) : [...picked, h.building_id])}>{h.name}</button>;
            })}
            <button type="button" className="toggle" aria-pressed={all} onClick={() => report(role, !all, [])}>All hostels</button>
          </div>
          {hostels.isError ? <FormError error={hostels.error} /> : <span className="row-sub">A warden sees only the students, passes and visitors of these hostels.</span>}
        </div>
      ) : null}
    </>
  );
}

function InviteForm({ role, hostel }: { role: string; hostel: string | null }) {
  const { me } = useAuth();
  const qc = useQueryClient();
  const start: RoleAssignment[] = !role ? [] : hostel ? [{ role, scope_type: 'hostel_building', scope_id: hostel }] : [{ role, scope_type: 'tenant', scope_id: me?.active_tenant_id ?? null }];
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [roles, setRoles] = useState<RoleAssignment[] | null>(start.length ? start : null);
  const [copied, setCopied] = useState('');
  const invite = useMutation({
    mutationFn: async () => (await api.post<Invitation & { accept_token: string }>('/api/v1/identity/invitations', { email: email.trim(), display_name: name.trim(), roles })).data,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['invitations'] }),
  });
  if (invite.data) {
    // After the #, so the token never reaches a server log or referrer.
    const link = `${window.location.origin}/invite#${invite.data.accept_token}`;
    const mail = `mailto:${encodeURIComponent(invite.data.email)}?subject=${encodeURIComponent('Your school login')}&body=${encodeURIComponent(`Open this link to choose your password and sign in:\n\n${link}\n\nIt works until ${formatDate(invite.data.expires_at)}.`)}`;
    const copy = () => navigator.clipboard.writeText(link).then(() => setCopied('Link copied.'), () => setCopied('Copy did not work. Select the link and copy it.'));
    return (
      <div className="form-stack">
        <p>Send this link to {invite.data.email}. They choose a password and are signed in. It works once, until {formatDate(invite.data.expires_at)}.</p>
        <label className="form-field">Link
          <input className="field" readOnly value={link} onFocus={(e) => e.target.select()} data-testid="invite-link" />
        </label>
        <div className="actions">
          <button type="button" className="btn btn-ink" onClick={() => void copy()}>Copy link</button>
          <a className="btn" href={mail}>Email the link</a>
          <button type="button" className="btn" onClick={() => { invite.reset(); setName(''); setEmail(''); setCopied(''); }}>Add another</button>
        </div>
        <p role="status" className="row-sub">{copied || 'The link is shown only now. If it is lost, cancel the invitation and add them again.'}</p>
      </div>
    );
  }
  return (
    <form className="form-stack" onSubmit={(e: FormEvent) => { e.preventDefault(); invite.mutate(); }}>
      <label className="form-field">Name
        <input className="field" value={name} onChange={(e) => setName(e.target.value)} required maxLength={128} data-testid="staff-name" />
      </label>
      <label className="form-field">Email
        <input className="field" type="email" value={email} onChange={(e) => setEmail(e.target.value)} required data-testid="staff-email" />
      </label>
      <RoleFields initial={start} onChange={setRoles} />
      <FormError error={invite.error} />
      <button type="submit" className="btn btn-ink" disabled={!roles || invite.isPending} data-testid="staff-save">{invite.isPending ? 'Creating…' : 'Create login link'}</button>
    </form>
  );
}

function ChangeRoleForm({ person, onDone }: { person: StaffMember; onDone: () => void }) {
  const qc = useQueryClient();
  const [roles, setRoles] = useState<RoleAssignment[] | null>(null);
  const save = useMutation({
    mutationFn: () => api.patch(`/api/v1/identity/users/${person.id}`, { roles }),
    onSuccess: async () => { await qc.invalidateQueries(); onDone(); },
  });
  return (
    <form className="form-stack" onSubmit={(e: FormEvent) => { e.preventDefault(); save.mutate(); }}>
      <Quiet>{person.email}</Quiet>
      <RoleFields initial={person.roles} onChange={setRoles} />
      <FormError error={save.error} />
      <button type="submit" className="btn btn-ink" disabled={!roles || save.isPending} data-testid="staff-save">{save.isPending ? 'Saving…' : 'Save role'}</button>
    </form>
  );
}

/** Where a login link lands: choose a password and go in. */
export function InvitePage() {
  const { me, refreshMe } = useAuth();
  const token = useLocation().hash.slice(1);
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [password, setPassword] = useState('');
  const join = useMutation({
    mutationFn: async () => (await api.post<LoginResponse>(`/api/v1/identity/invitations/${encodeURIComponent(token)}/accept`, { password })).data,
    onSuccess: async (data) => {
      if (data.csrf_token) setCsrfToken(data.csrf_token);
      qc.clear();
      await refreshMe();
      navigate('/home', { replace: true });
    },
  });
  useEffect(() => {
    const root = document.documentElement;
    const previous = root.getAttribute('data-theme');
    root.setAttribute('data-theme', 'lavender');
    return () => { if (previous === null) root.removeAttribute('data-theme'); else root.setAttribute('data-theme', previous); };
  }, []);
  return (
    <main style={{ minHeight: '100vh', display: 'grid', placeItems: 'center', padding: 'var(--spacing-lg)' }}>
      <form className="form-stack" data-testid="invite-form" onSubmit={(e) => { e.preventDefault(); join.mutate(); }} style={{ ...panelStyle, width: '100%', maxWidth: '420px' }}>
        <h1 style={{ fontSize: 'var(--text-title-size)', margin: 0 }}>{token ? 'Choose your password' : 'This link is not complete'}</h1>
        {token ? (
          <>
            <Quiet>Use at least 8 characters. If you already have an account with this email, enter its current password.</Quiet>
            {me ? <Quiet>{`You are signed in as ${me.user.email}. Continuing signs this browser in as the invited person instead.`}</Quiet> : null}
            <label className="form-field">Password
              <input className="field" type="password" autoComplete="new-password" minLength={8} required value={password} onChange={(e) => setPassword(e.target.value)} data-testid="invite-password" />
            </label>
            <FormError error={join.error} />
            <button type="submit" className="btn btn-ink" disabled={join.isPending} data-testid="invite-accept">{join.isPending ? 'Signing in…' : 'Sign in'}</button>
          </>
        ) : <Quiet>Open the whole link you were sent, or ask your school for a new one.</Quiet>}
      </form>
    </main>
  );
}
