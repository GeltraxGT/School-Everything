import { Link } from 'react-router-dom';
import { ListPage } from '../components/ListPage';
import { PageHeader, useApiQuery, Skeleton, ErrorState, EmptyState } from '../components/ui';
import { prettyFilterValue } from '../components/ListChrome';
import { DataCard, Facts, Person, Quiet, StatusPill } from '../components/Data';
import { formatDate } from '../lib/format';
import { useAuth } from '../lib/auth';
import { Decide } from '../components/Actions';
import { visibleNavGroups } from '../components/nav';
import { STAFF_ROLES, hasPermission } from '../lib/permissions';
import type { Guardian, MeResponse } from '../lib/types';

interface Application { id: string; applicant_first_name: string; applicant_last_name: string; status: string; created_at: string }
interface Enquiry { id: string; enquirer_name: string; enquirer_phone: string; status: string }

export function GuardiansPage() {
  return (
    <ListPage<Guardian>
      title="Guardians" breadcrumb="People › Guardians" endpoint="/api/v1/guardians" queryKey={['guardians']}
      detailBase={null} emptyTitle="No guardians" emptyBody="Guardians appear here once they are linked to a student." testId="guardians-table"
      gridCard={(g) => ({
        title: `${g.first_name} ${g.last_name}`,
        subtitle: [g.email, g.phone].filter(Boolean).join(', '),
        avatarName: `${g.first_name} ${g.last_name}`,
      })}
      columns={[
        { header: 'Guardian', render: (g) => <Person name={`${g.first_name} ${g.last_name}`} /> },
        { header: 'Email', render: (g) => g.email || '—' },
        { header: 'Phone', render: (g) => g.phone || '—' },
      ]}
    />
  );
}

export function AdmissionsPage() {
  const may = hasPermission(useAuth().me, 'admissions.application.review');
  return (
    <ListPage<Application>
      title="Admissions" breadcrumb="People › Admissions" endpoint="/api/v1/admissions/applications" queryKey={['applications']}
      detailBase={null} statusOptions={['submitted', 'under_review', 'accepted', 'rejected', 'enrolled', 'withdrawn']}
      emptyTitle="No applications" emptyBody="Applications appear here once an enquiry converts or a family applies." testId="admissions-table"
      gridCard={(a) => ({
        title: `${a.applicant_first_name} ${a.applicant_last_name}`,
        subtitle: `Applied ${formatDate(a.created_at)}`, status: <StatusPill status={a.status} />,
        avatarName: `${a.applicant_first_name} ${a.applicant_last_name}`,
      })}
      columns={[
        { header: 'Applicant', render: (a) => <Person name={`${a.applicant_first_name} ${a.applicant_last_name}`} /> },
        { header: 'Status', render: (a) => <StatusPill status={a.status} /> },
        { header: 'Applied', render: (a) => formatDate(a.created_at) },
        ...(may ? [{ header: 'Decision', render: (a: Application) => <Decide queue="admission" row={a} /> }] : []),
      ]}
    />
  );
}

export function EnquiriesPage() {
  return (
    <ListPage<Enquiry>
      title="Admission enquiries" breadcrumb="People › Admissions › Enquiries" endpoint="/api/v1/admissions/enquiries" queryKey={['enquiries']}
      detailBase={null} statusOptions={['open', 'converted', 'closed']}
      emptyTitle="No enquiries" emptyBody="Enquiries from prospective families appear here." testId="enquiries-table"
      gridCard={(e) => ({
        title: e.enquirer_name,
        subtitle: e.enquirer_phone, status: <StatusPill status={e.status} />,
        avatarName: e.enquirer_name,
      })}
      columns={[
        { header: 'Enquirer', render: (e) => <Person name={e.enquirer_name} /> },
        { header: 'Phone', render: (e) => e.enquirer_phone },
        { header: 'Status', render: (e) => <StatusPill status={e.status} /> },
      ]}
    />
  );
}

export function RolesPage() {
  const { me } = useAuth();
  return (
    <div>
      <PageHeader title="Roles & permissions" breadcrumb="Admin › Roles & permissions" />
      <DataCard testId="my-roles" title="Your roles in this campus">
        {(me?.roles_in_active_tenant.length ?? 0) === 0 ? (
          <Quiet>No roles in the active campus. Pick a campus in the top bar.</Quiet>
        ) : (
          me!.roles_in_active_tenant.map((r, i) => (
            <div key={i} style={{ marginTop: i > 0 ? 'var(--spacing-xl)' : 0 }}>
              <h3 style={{ fontWeight: 600, marginBottom: 'var(--spacing-sm)' }}>{prettyFilterValue(r.role)}</h3>
              {(r.permissions ?? []).length === 0 ? <Quiet>Standard permissions for this role, set by the school.</Quiet> : <Facts items={permissionAreas(r.permissions ?? [])} />}
            </div>
          ))
        )}
      </DataCard>
      <h2 style={{ fontSize: 'var(--text-title-size)', fontWeight: 500, margin: 'var(--spacing-xl) 0 var(--spacing-xs)' }}>What each role can open</h2>
      <p className="row-sub" style={{ marginBottom: 'var(--spacing-lg)' }}>Give or change a role on the <Link to="/people/staff">Staff page</Link>.</p>
      <div className="bento" data-testid="role-screens">
        {STAFF_ROLES.map((r) => (
          <DataCard key={r.value} title={r.label} area="bento-half">
            <p style={{ marginBottom: 'var(--spacing-md)' }}>{r.does}</p>
            {/* The menu's own rule, asked for this role. */}
            <Facts items={visibleNavGroups(asRole(r.value)).filter((g) => g.label !== 'Overview').map((g) => ({ label: g.label, value: g.items.map((i) => i.label).join(', ') }))} />
          </DataCard>
        ))}
      </div>
    </div>
  );
}

const asRole = (role: string): MeResponse => ({ user: { id: '', email: '', display_name: '', status: 'active' }, active_tenant_id: null, memberships: [], roles_in_active_tenant: [{ role, scope_type: 'tenant', scope_id: null }] });

/** "finance.invoice.read" and friends, read as one line per area. */
function permissionAreas(permissions: string[]) {
  const areas = new Map<string, Set<string>>();
  for (const p of permissions) {
    const [area, ...rest] = p.split('.');
    areas.set(area, (areas.get(area) ?? new Set()).add(rest[0] ?? area));
  }
  return [...areas].map(([area, items]) => ({ label: prettyFilterValue(area), value: [...items].map((x) => x.replace(/_/g, ' ')).join(', ') }));
}

export function InstitutionSettingsPage() {
  const config = useApiQuery<Record<string, unknown>>(['institution', 'config'], '/api/v1/institution/config');
  return (
    <div>
      <PageHeader title="Institution settings" breadcrumb="Admin › Institution settings" />
      {config.isPending ? <Skeleton testId="loading-skeleton" lines={4} /> : config.isError ? (
        <ErrorState error={config.error} onRetry={() => config.refetch()} />
      ) : config.data ? (
        <DataCard testId="institution-config" title="Setup">
          <Facts
            items={[
              { label: 'Config version:', value: String(config.data.config_version ?? '—') },
              { label: 'Last changed', value: formatDate(config.data.updated_at as string | undefined) },
              ...(Array.isArray(config.data.modules_enabled) ? [{ label: 'Modules on', value: (config.data.modules_enabled as string[]).map(prettyFilterValue).join(', ') }] : []),
            ]}
          />
          <p style={{ color: 'var(--color-textTextSecondary)', marginTop: 'var(--spacing-lg)' }}>Settings can be viewed here but not edited yet.</p>
        </DataCard>
      ) : (
        <EmptyState title="No institution config" body="The institution has no saved configuration yet." />
      )}
    </div>
  );
}
