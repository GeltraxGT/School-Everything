import type { ReactNode } from 'react';
import { useParams } from 'react-router-dom';
import { ListPage, DetailQuery } from '../components/ListPage';
import { PageHeader, useApiQuery, Skeleton, ErrorState } from '../components/ui';
import { prettyFilterValue } from '../components/ListChrome';
import { DataCard, Facts, Quiet, RowList, StatusChip, StatusPill, TickBar, attendanceParts, type Fact } from '../components/Data';
import { formatCount, formatDate, eventName, formatDateTime, formatMoney, formatPercent } from '../lib/format';
import { illustrationSrc, illustrations } from '../components/ui-lavender';
import type { AcademicDashboard, AttendanceDashboard, AuditEvent, Conversation, FinanceDashboard, HostelDashboard, ListResponse, NotificationItem } from '../lib/types';

// Communication: announcements are conversations of type
// announcement; threads are /messages/:threadId, the same noun the
// mobile go_router table uses. Notification rules are the user's
// notification preferences plus the templates the server exposes.

export function AnnouncementsPage() {
  return (
    <ListPage<Conversation>
      title="Announcements" breadcrumb="Communication › Announcements" endpoint="/api/v1/communication/conversations" queryKey={['announcements']} filter={{ type: 'announcement' }}
      detailBase="/messages" emptyTitle="No announcements" emptyBody="Announcements to the school appear here." testId="announcements-table"
      gridCard={(c) => ({ title: c.title ?? 'Untitled', subtitle: `${c.member_count} members, ${formatDate(c.last_message_at)}` })}
      columns={[
        { header: 'Announcement', render: (c) => c.title ?? 'Untitled' },
        { header: 'Members', render: (c) => String(c.member_count) },
        { header: 'Last activity', render: (c) => formatDate(c.last_message_at) },
      ]}
    />
  );
}

export function ConversationsPage() {
  return (
    <ListPage<Conversation>
      title="Conversations" breadcrumb="Communication › Conversations" endpoint="/api/v1/communication/conversations" queryKey={['conversations']}
      detailBase="/messages" emptyTitle="No conversations" emptyBody="Your conversations appear here. Start one from a student profile or the announcements list." testId="conversations-table"
      emptyIllustrationSrc={illustrationSrc(illustrations.emptyMessages)}
      gridCard={(c) => ({ title: c.title ?? 'Untitled', subtitle: c.last_message_preview ?? 'No messages yet', imageSrc: illustrationSrc(illustrations.messages) })}
      columns={[
        { header: 'Conversation', render: (c) => c.title ?? 'Untitled' },
        { header: 'Last message', render: (c) => <span style={{ color: 'var(--color-textTextSecondary)' }}>{c.last_message_preview ?? '—'}</span> },
        { header: 'Type', render: (c) => prettyFilterValue(c.type) },
        { header: 'Unread', render: (c) => (c.unread_count > 0 ? <StatusChip tone="money">{`${c.unread_count} new`}</StatusChip> : '—') },
      ]}
    />
  );
}

export function MessageThreadPage() {
  const { threadId } = useParams();
  const conversation = useApiQuery<Conversation>(['conversation', threadId], `/api/v1/communication/conversations/${threadId}`);
  const messages = useApiQuery<ListResponse<{ id: string; body: string; sender_user_id: string; created_at: string }>>(
    ['messages', threadId],
    `/api/v1/communication/conversations/${threadId}/messages`,
    { page_size: '50' },
  );
  return (
    <div>
      <PageHeader title="Conversation" breadcrumb="Communication › Conversations › Thread" />
      <DetailQuery query={conversation} emptyTitle="Conversation not found" emptyBody="You may not be a member of this conversation, or the link is stale.">
        {(c) => (
          <DataCard testId="message-thread" title={c.title ?? 'Conversation'}>
            {messages.isPending ? <Skeleton lines={3} /> : messages.isError ? (
              <ErrorState error={messages.error} onRetry={() => messages.refetch()} />
            ) : (
              <RowList empty="No messages yet. Messages can be read here but not sent yet." rows={messages.data.data.map((m) => ({ id: m.id, title: m.body, sub: formatDateTime(m.created_at) }))} />
            )}
          </DataCard>
        )}
      </DetailQuery>
    </div>
  );
}

export function AlertsPage() {
  return (
    <ListPage<NotificationItem>
      title="Alerts" breadcrumb="Communication › Alerts" endpoint="/api/v1/notifications/inbox" queryKey={['inbox']}
      detailBase={null} emptyTitle="No notifications" emptyBody="Notifications appear here when something needs your attention." testId="alerts-table"
      gridCard={(n) => ({ title: n.title, subtitle: `${prettyFilterValue(n.category)}, ${formatDate(n.created_at)}` })}
      columns={[
        { header: 'Notification', render: (n) => n.title },
        { header: 'Category', render: (n) => prettyFilterValue(n.category) },
        { header: 'Status', render: (n) => (n.is_read ? 'Read' : <StatusChip tone="money">Unread</StatusChip>) },
        { header: 'Received', render: (n) => formatDate(n.created_at) },
      ]}
    />
  );
}

const CHANNELS: Record<string, string> = { in_app: 'In the app', push: 'Push', email: 'Email', sms: 'SMS' };

export function NotificationRulesPage() {
  const prefs = useApiQuery<Record<string, unknown>>(['notification', 'preferences'], '/api/v1/notifications/preferences');
  const templates = useApiQuery<ListResponse<{ id: string; name: string; channels: string[] }>>(['notification', 'templates'], '/api/v1/notifications/templates', { page_size: '20' });
  return (
    <div>
      <PageHeader title="Notification rules" breadcrumb="Communication › Notification rules" />
      <div className="bento">
        <DataCard testId="notification-preferences" title="Your preferences" area="bento-half">
          {prefs.isPending ? <Skeleton lines={3} /> : prefs.isError ? (
            <ErrorState error={prefs.error} onRetry={() => prefs.refetch()} />
          ) : (
            <>
              <Facts
                items={[
                  { label: 'Push:', value: <StatusPill status={prefs.data.push_enabled ? 'On' : 'Off'} /> },
                  { label: 'Email:', value: <StatusPill status={prefs.data.email_enabled ? 'On' : 'Off'} /> },
                  { label: 'SMS:', value: <StatusPill status={prefs.data.sms_enabled ? 'On' : 'Off'} /> },
                  { label: 'Quiet hours:', value: prefs.data.quiet_hours_start ? `${String(prefs.data.quiet_hours_start)} to ${String(prefs.data.quiet_hours_end)}` : 'Not set' },
                ]}
              />
              <p style={{ color: 'var(--color-textTextSecondary)', marginTop: 'var(--spacing-lg)' }}>Preferences can be viewed here but not edited yet.</p>
            </>
          )}
        </DataCard>
        <DataCard title="Templates" area="bento-half">
          {templates.isPending ? <Skeleton lines={2} /> : templates.isError ? (
            <ErrorState error={templates.error} onRetry={() => templates.refetch()} />
          ) : (
            <RowList empty="No notification templates." rows={templates.data.data.map((t) => ({ id: t.id, title: t.name, sub: t.channels.map((c) => CHANNELS[c] ?? c).join(', ') }))} />
          )}
        </DataCard>
      </div>
    </div>
  );
}

export function AuditPage() {
  return (
    <ListPage<AuditEvent>
      title="Audit log" breadcrumb="Admin › Audit log" endpoint="/api/v1/audit/events" queryKey={['audit-events']}
      detailBase={null} emptyTitle="No audit events" emptyBody="Audit events appear here as actions happen in the school." testId="audit-table"
      gridCard={(e) => ({ title: eventName(e.action), subtitle: `${prettyFilterValue(e.domain)}, ${formatDateTime(e.occurred_at)}` })}
      columns={[
        { header: 'When', render: (e) => <span style={{ whiteSpace: 'nowrap' }}>{formatDateTime(e.occurred_at)}</span> },
        { header: 'Action', render: (e) => eventName(e.action) },
        { header: 'Domain', render: (e) => prettyFilterValue(e.domain) },
        { header: 'Resource', render: (e) => prettyFilterValue(e.resource_type) },
      ]}
    />
  );
}

export function SystemLogsPage() {
  interface LogEntry { id: string; severity: string; module: string; message: string; occurred_at?: string; correlation_id?: string }
  return (
    <ListPage<LogEntry>
      title="System logs" breadcrumb="Admin › System logs" endpoint="/api/v1/audit/logs" queryKey={['audit-logs']}
      detailBase={null} emptyTitle="No log entries" emptyBody="Application log entries appear here." testId="logs-table"
      gridCard={(l) => ({ title: l.message, subtitle: `${prettyFilterValue(l.module)}, ${formatDateTime(l.occurred_at)}`, status: <StatusPill status={l.severity} /> })}
      columns={[
        { header: 'When', render: (l) => <span style={{ whiteSpace: 'nowrap' }}>{formatDateTime(l.occurred_at)}</span> },
        { header: 'Level', render: (l) => <StatusPill status={l.severity} /> },
        { header: 'Area', render: (l) => prettyFilterValue(l.module) },
        { header: 'Message', render: (l) => l.message },
        { header: 'Reference', render: (l) => l.correlation_id ?? '—' },
      ]}
    />
  );
}

interface EnrollmentDashboard { as_of: string; total_students: number; new_enrolments: number; transfers_in: number; transfers_out: number; withdrawals: number }

/** One section of Analytics: its own loading, error and figures. */
function Section<T extends { as_of: string }>({ name, to, area, children }: { name: string; to: string; area: string; children: (data: T) => ReactNode }) {
  const slug = name.toLowerCase();
  const query = useApiQuery<T>(['dashboard', slug], `/api/v1/analytics/dashboard/${slug}`);
  return (
    <DataCard testId={`analytics-${slug}`} title={name} area={area} to={to} linkLabel={`Open ${slug}`}>
      {query.isPending ? <Skeleton lines={2} /> : query.isError ? (
        <ErrorState error={query.error} onRetry={() => query.refetch()} />
      ) : (
        <>
          {children(query.data)}
          <p style={{ marginTop: 'auto', paddingTop: 'var(--spacing-lg)', fontSize: 'var(--text-caption-size)', color: 'var(--color-textTextMuted)' }}>As of {formatDateTime(query.data.as_of)}</p>
        </>
      )}
    </DataCard>
  );
}

const Lead = ({ figure, children }: { figure: string; children: ReactNode }) => (
  <p style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'baseline', gap: 'var(--spacing-sm)', marginBottom: 'var(--spacing-lg)' }}>
    <span className="chart-figure">{figure}</span>
    <span style={{ color: 'var(--color-textTextSecondary)' }}>{children}</span>
  </p>
);

/** Figures worth a line: zeros are dropped, all zeros is one sentence. */
const NonZero = ({ items, empty }: { items: (Fact & { count: number })[]; empty: string }) => {
  const shown = items.filter((i) => i.count > 0);
  return shown.length > 0 ? <Facts items={shown} /> : <Quiet>{empty}</Quiet>;
};
const count = (label: string, n: number) => ({ label, value: formatCount(n), count: n });

export function AnalyticsPage() {
  return (
    <div>
      <PageHeader title="Analytics" breadcrumb="Insights › Analytics" />
      <div className="bento">
        <Section<FinanceDashboard> name="Finance" to="/finance/reports" area="bento-half">
          {(d) => (
            <>
              <Lead figure={formatPercent(d.collection_rate)}>of {formatMoney(d.total_invoiced, d.currency)} collected</Lead>
              <TickBar
                total={d.total_invoiced}
                segments={[
                  { label: 'Collected', value: d.total_collected, tone: 'money', text: formatMoney(d.total_collected, d.currency) },
                  { label: 'Overdue', value: d.total_overdue, tone: 'alert', text: formatMoney(d.total_overdue, d.currency) },
                ]}
              />
            </>
          )}
        </Section>
        <Section<AttendanceDashboard> name="Attendance" to="/academics/attendance" area="bento-half">
          {(d) => d.present + d.absent + d.late === 0 ? <Quiet>No attendance marked yet.</Quiet> : (
            <>
              <Lead figure={formatPercent(d.attendance_rate)}>present over {formatCount(d.sessions)} sessions</Lead>
              <TickBar segments={attendanceParts(d)} />
            </>
          )}
        </Section>
        <Section<EnrollmentDashboard> name="Enrollment" to="/students" area="bento-side">
          {(d) => (
            <>
              <Lead figure={formatCount(d.total_students)}>students</Lead>
              <NonZero empty="No joiners or leavers this year." items={[count('New', d.new_enrolments), count('Transferred in', d.transfers_in), count('Transferred out', d.transfers_out), count('Withdrawn', d.withdrawals)]} />
            </>
          )}
        </Section>
        <Section<AcademicDashboard> name="Academic" to="/academics/results" area="bento-side">
          {(d) => (
            <NonZero
              empty="No assessments yet. Scores and pass rates appear here once marks are published."
              items={[count('Assessments', d.assessments), count('Published results', d.published_results), { label: 'Pass rate', value: formatPercent(d.pass_rate), count: d.published_results }, count('Absent for a test', d.absent_marks)]}
            />
          )}
        </Section>
        <Section<HostelDashboard> name="Hostel" to="/campus/hostel" area="bento-side">
          {(d) => d.total_beds === 0 ? <Quiet>No beds are set up yet.</Quiet> : (
            <>
              <Lead figure={formatPercent(d.occupancy_rate)}>of beds occupied</Lead>
              <TickBar total={d.total_beds} segments={[{ label: 'Occupied', value: d.occupied_beds, tone: 'money' }]} />
            </>
          )}
        </Section>
      </div>
    </div>
  );
}

export function ExportsPage() {
  interface ExportJob { id: string; status: string; created_at: string; scope: string; file_size_bytes?: number }
  return (
    <ListPage<ExportJob>
      title="Exports" breadcrumb="Insights › Exports" endpoint="/api/v1/analytics/exports" queryKey={['exports']}
      detailBase={null} statusOptions={['queued', 'running', 'succeeded', 'failed']}
      emptyTitle="No exports" emptyBody="CSV exports you request appear here with a download link once ready." testId="exports-table" masonry
      gridCard={(e) => ({ title: `${prettyFilterValue(e.scope)} data`, subtitle: formatDate(e.created_at), status: <StatusPill status={e.status} /> })}
      columns={[
        { header: 'Export', render: (e) => `${prettyFilterValue(e.scope)} data` },
        { header: 'Status', render: (e) => <StatusPill status={e.status} /> },
        { header: 'Size', render: (e) => (e.file_size_bytes ? `${Math.ceil(e.file_size_bytes / 1024)} KB` : '—') },
        { header: 'Created', render: (e) => formatDate(e.created_at) },
      ]}
    />
  );
}
