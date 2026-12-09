import { Link } from 'react-router-dom';
import { ListPage } from '../components/ListPage';
import { PageHeader, useApiQuery, panelStyle, Skeleton, ErrorState, EmptyState } from '../components/ui';
import { useAuth } from '../lib/auth';
import type { Guardian } from '../lib/types';

interface Application { id: string; applicant_first_name: string; applicant_last_name: string; status: string; created_at: string }
interface Enquiry { id: string; enquirer_name: string; enquirer_phone: string; status: string }
interface StaffMember { id: string; first_name?: string; last_name?: string; email?: string; role?: string }

export function StaffPage() {
  // HR staff is a planned stub in the contract (returns 501 until
  // its phase lands). The list renders the server's error honestly
  // with its correlation ID instead of inventing rows.
  return (
    <ListPage<StaffMember>
      title="Staff" breadcrumb="People › Staff" endpoint="/api/v1/hr/staff" queryKey={['staff']}
      detailBase={null} emptyTitle="No staff records" emptyBody="Staff records appear here once HR lands." testId="staff-table"
      gridCard={(s) => ({
        title: `${s.first_name ?? ''} ${s.last_name ?? ''}`.trim() || s.id,
        subtitle: `${s.email ?? '—'} · ${s.role ?? '—'}`,
        avatarName: `${s.first_name ?? ''} ${s.last_name ?? ''}`.trim() || undefined,
      })}
      columns={[
        { header: 'Name', render: (s) => `${s.first_name ?? ''} ${s.last_name ?? ''}`.trim() || s.id },
        { header: 'Email', render: (s) => s.email ?? '—' },
        { header: 'Role', render: (s) => s.role ?? '—' },
      ]}
    />
  );
}

export function GuardiansPage() {
  return (
    <ListPage<Guardian>
      title="Guardians" breadcrumb="People › Guardians" endpoint="/api/v1/guardians" queryKey={['guardians']}
      detailBase={null} emptyTitle="No guardians" emptyBody="Guardians appear here once they are linked to a student." testId="guardians-table"
      gridCard={(g) => ({
        title: `${g.first_name} ${g.last_name}`,
        subtitle: `${g.email} · ${g.phone}`,
        avatarName: `${g.first_name} ${g.last_name}`,
      })}
      columns={[
        { header: 'Guardian', render: (g) => `${g.first_name} ${g.last_name}` },
        { header: 'Email', render: (g) => g.email },
        { header: 'Phone', render: (g) => g.phone },
      ]}
    />
  );
}

export function AdmissionsPage() {
  return (
    <div>
      <ListPage<Application>
        title="Admissions" breadcrumb="People › Admissions" endpoint="/api/v1/admissions/applications" queryKey={['applications']}
        detailBase={null} statusOptions={['submitted', 'under_review', 'accepted', 'rejected', 'enrolled', 'withdrawn']}
        emptyTitle="No applications" emptyBody="Applications appear here once an enquiry converts or a family applies." testId="admissions-table"
        gridCard={(a) => ({
          title: `${a.applicant_first_name} ${a.applicant_last_name}`,
          subtitle: `${a.status} · Applied ${a.created_at.slice(0, 10)}`,
          avatarName: `${a.applicant_first_name} ${a.applicant_last_name}`,
        })}
        columns={[
          { header: 'Applicant', render: (a) => `${a.applicant_first_name} ${a.applicant_last_name}` },
          { header: 'Status', render: (a) => a.status },
          { header: 'Applied', render: (a) => a.created_at.slice(0, 10) },
        ]}
      />
      <p style={{ color: 'var(--color-textSecondary)' }}>
        Enquiries live at <Link to="/people/admissions/enquiries">/people/admissions/enquiries</Link>.
      </p>
    </div>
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
        subtitle: `${e.enquirer_phone} · ${e.status}`,
        avatarName: e.enquirer_name,
      })}
      columns={[
        { header: 'Enquirer', render: (e) => e.enquirer_name },
        { header: 'Phone', render: (e) => e.enquirer_phone },
        { header: 'Status', render: (e) => e.status },
      ]}
    />
  );
}

export function RolesPage() {
  const { me } = useAuth();
  return (
    <div>
      <PageHeader title="Roles & permissions" breadcrumb="Admin › Roles & permissions" />
      <section data-testid="my-roles" style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Your roles in this campus</h2>
        {(me?.roles_in_active_tenant.length ?? 0) === 0 ? (
          <p style={{ color: 'var(--color-textSecondary)' }}>No roles in the active campus. Pick a campus in the top bar.</p>
        ) : (
          <ul>
            {me!.roles_in_active_tenant.map((r, i) => (
              <li key={i}>
                <strong>{r.role}</strong> (scope: {r.scope_type})
                <br />
                <span style={{ color: 'var(--color-textSecondary)', fontSize: 'var(--text-caption-size)' }}>
                  {(r.permissions ?? []).join(', ') || 'No permissions (preset role: resolved server-side)'}
                </span>
              </li>
            ))}
          </ul>
        )}
        <p style={{ color: 'var(--color-textSecondary)' }}>
          Roles are bundles of permissions resolved server-side from your memberships. The dashboard never grants
          anything: it only hides what the server would refuse. There is no role-management endpoint in the
          contract yet, so roles cannot be edited from this screen.
        </p>
      </section>
    </div>
  );
}

export function InstitutionSettingsPage() {
  const config = useApiQuery<Record<string, unknown>>(['institution', 'config'], '/api/v1/institution/config');
  return (
    <div>
      <PageHeader title="Institution settings" breadcrumb="Admin › Institution settings" />
      {config.isPending ? <Skeleton testId="loading-skeleton" lines={4} /> : config.isError ? (
        <ErrorState error={config.error} onRetry={() => config.refetch()} />
      ) : config.data ? (
        <section data-testid="institution-config" style={panelStyle}>
          <p>Config version: {String(config.data.config_version ?? '—')}</p>
          <p style={{ color: 'var(--color-textSecondary)' }}>
            Modules enabled: {Array.isArray(config.data.modules_enabled) ? (config.data.modules_enabled as string[]).join(', ') : '—'}
          </p>
          <p style={{ color: 'var(--color-textSecondary)' }}>
            Settings are read-only in this dashboard build: the contract exposes GET and PATCH on this resource,
            and editing is a follow-up once the settings form is designed.
          </p>
        </section>
      ) : (
        <EmptyState title="No institution config" body="The institution has no saved configuration yet." />
      )}
    </div>
  );
}
