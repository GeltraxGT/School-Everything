import { Link, useParams } from 'react-router-dom';
import { ListPage, DetailQuery } from '../components/ListPage';
import { PageHeader, useApiQuery, panelStyle, Skeleton, ErrorState, EmptyState } from '../components/ui';
import { illustrationSrc, illustrations } from '../components/ui-lavender';
import type { AuditEvent, Conversation, ListResponse, NotificationItem } from '../lib/types';

// Communication: announcements are conversations of type
// announcement; threads are /messages/:threadId, the same noun the
// mobile go_router table uses. Notification rules are the user's
// notification preferences plus the templates the server exposes.

export function AnnouncementsPage() {
  return (
    <ListPage<Conversation>
      title="Announcements" breadcrumb="Communication › Announcements" endpoint="/api/v1/communication/conversations" queryKey={['announcements']}
      detailBase="/messages" emptyTitle="No announcements" emptyBody="Announcements to the school appear here." testId="announcements-table"
      gridCard={(c) => ({ title: c.title ?? c.id.slice(0, 8), subtitle: `${c.member_count} members · ${c.last_message_at?.slice(0, 10) ?? '—'}` })}
      columns={[
        { header: 'Announcement', render: (c) => c.title ?? c.id.slice(0, 8) },
        { header: 'Members', render: (c) => String(c.member_count) },
        { header: 'Last activity', render: (c) => c.last_message_at?.slice(0, 10) ?? '—' },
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
      gridCard={(c) => ({ title: c.title ?? c.id.slice(0, 8), subtitle: `${c.type} · ${c.unread_count} unread · ${c.last_message_preview ?? '—'}`, imageSrc: illustrationSrc(illustrations.messages) })}
      columns={[
        { header: 'Conversation', render: (c) => c.title ?? c.id.slice(0, 8) },
        { header: 'Type', render: (c) => c.type },
        { header: 'Unread', render: (c) => String(c.unread_count) },
        { header: 'Last message', render: (c) => c.last_message_preview ?? '—' },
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
          <section data-testid="message-thread" style={panelStyle}>
            <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>{c.title ?? 'Conversation'}</h2>
            {messages.isPending ? <Skeleton lines={3} /> : messages.isError ? (
              <ErrorState error={messages.error} onRetry={() => messages.refetch()} />
            ) : (messages.data?.data.length ?? 0) === 0 ? (
              <p style={{ color: 'var(--color-textSecondary)' }}>No messages yet. Sending a message from the web is a follow-up: the contract supports it, this build is read-only for messages.</p>
            ) : (
              <ul>
                {messages.data!.data.map((m) => (
                  <li key={m.id}>
                    <span style={{ color: 'var(--color-textMuted)', fontSize: 'var(--text-caption-size)' }}>{m.created_at}</span> — {m.body}
                  </li>
                ))}
              </ul>
            )}
          </section>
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
      gridCard={(n) => ({ title: n.title, subtitle: `${n.category} · ${n.is_read ? 'Read' : 'Unread'} · ${n.created_at.slice(0, 10)}` })}
      columns={[
        { header: 'Notification', render: (n) => n.title },
        { header: 'Category', render: (n) => n.category },
        { header: 'Read', render: (n) => (n.is_read ? 'Yes' : 'No') },
        { header: 'Received', render: (n) => n.created_at.slice(0, 10) },
      ]}
    />
  );
}

export function NotificationRulesPage() {
  const prefs = useApiQuery<Record<string, unknown>>(['notification', 'preferences'], '/api/v1/notifications/preferences');
  const templates = useApiQuery<ListResponse<{ id: string; name: string; channel?: string }>>(['notification', 'templates'], '/api/v1/notifications/templates', { page_size: '20' });
  return (
    <div>
      <PageHeader title="Notification rules" breadcrumb="Communication › Notification rules" />
      <section data-testid="notification-preferences" style={panelStyle}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Your preferences</h2>
        {prefs.isPending ? <Skeleton lines={3} /> : prefs.isError ? (
          <ErrorState error={prefs.error} onRetry={() => prefs.refetch()} />
        ) : prefs.data ? (
          <ul>
            <li>Push: {String(prefs.data.push_enabled ?? '—')}</li>
            <li>Email: {String(prefs.data.email_enabled ?? '—')}</li>
            <li>SMS: {String(prefs.data.sms_enabled ?? '—')}</li>
            <li>Quiet hours: {String(prefs.data.quiet_hours_start ?? '—')} – {String(prefs.data.quiet_hours_end ?? '—')} ({String(prefs.data.quiet_hours_timezone ?? '')})</li>
          </ul>
        ) : null}
        <p style={{ color: 'var(--color-textSecondary)' }}>Preferences are read-only in this build; editing is a follow-up.</p>
      </section>
      <section style={{ ...panelStyle, marginTop: 'var(--spacing-lg)' }}>
        <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>Templates</h2>
        {templates.isPending ? <Skeleton lines={2} /> : templates.isError ? (
          <ErrorState error={templates.error} onRetry={() => templates.refetch()} />
        ) : (templates.data?.data.length ?? 0) === 0 ? (
          <p style={{ color: 'var(--color-textSecondary)' }}>No notification templates.</p>
        ) : (
          <ul>{templates.data!.data.map((t) => <li key={t.id}>{t.name}</li>)}</ul>
        )}
      </section>
    </div>
  );
}

export function AuditPage() {
  return (
    <ListPage<AuditEvent>
      title="Audit log" breadcrumb="Admin › Audit log" endpoint="/api/v1/audit/events" queryKey={['audit-events']}
      detailBase={null} emptyTitle="No audit events" emptyBody="Audit events appear here as actions happen in the school." testId="audit-table"
      gridCard={(e) => ({ title: e.action, subtitle: `${e.domain} · ${e.resource_type} ${e.resource_id.slice(0, 8)} · ${e.occurred_at}` })}
      columns={[
        { header: 'When', render: (e) => e.occurred_at },
        { header: 'Action', render: (e) => e.action },
        { header: 'Domain', render: (e) => e.domain },
        { header: 'Resource', render: (e) => `${e.resource_type} ${e.resource_id.slice(0, 8)}` },
      ]}
    />
  );
}

export function SystemLogsPage() {
  interface LogEntry { id: string; level: string; message: string; occurred_at?: string; correlation_id?: string }
  return (
    <ListPage<LogEntry>
      title="System logs" breadcrumb="Admin › System logs" endpoint="/api/v1/audit/logs" queryKey={['audit-logs']}
      detailBase={null} emptyTitle="No log entries" emptyBody="Application log entries appear here." testId="logs-table"
      gridCard={(l) => ({ title: l.message, subtitle: `${l.level} · ${l.correlation_id ?? '—'}` })}
      columns={[
        { header: 'Level', render: (l) => l.level },
        { header: 'Message', render: (l) => l.message },
        { header: 'Correlation', render: (l) => l.correlation_id ?? '—' },
      ]}
    />
  );
}

export function AnalyticsPage() {
  const finance = useApiQuery<Record<string, unknown>>(['dashboard', 'finance'], '/api/v1/analytics/dashboard/finance');
  const attendance = useApiQuery<Record<string, unknown>>(['dashboard', 'attendance'], '/api/v1/analytics/dashboard/attendance');
  const academic = useApiQuery<Record<string, unknown>>(['dashboard', 'academic'], '/api/v1/analytics/dashboard/academic');
  const enrollment = useApiQuery<Record<string, unknown>>(['dashboard', 'enrollment'], '/api/v1/analytics/dashboard/enrollment');
  const hostel = useApiQuery<Record<string, unknown>>(['dashboard', 'hostel'], '/api/v1/analytics/dashboard/hostel');
  const dashboards = [
    { name: 'Finance', query: finance, to: '/finance/reports' },
    { name: 'Attendance', query: attendance, to: '/academics/attendance' },
    { name: 'Academic', query: academic, to: '/academics/results' },
    { name: 'Enrollment', query: enrollment, to: '/people/admissions' },
    { name: 'Hostel', query: hostel, to: '/campus/hostel' },
  ];
  return (
    <div>
      <PageHeader title="Analytics" breadcrumb="Insights › Analytics" />
      {dashboards.map((d) => (
        <section key={d.name} data-testid={`analytics-${d.name.toLowerCase()}`} style={{ ...panelStyle, marginBottom: 'var(--spacing-lg)' }}>
          <h2 style={{ fontSize: 'var(--text-headline-size)', marginTop: 0 }}>{d.name} dashboard</h2>
          {d.query.isPending ? <Skeleton lines={2} /> : d.query.isError ? (
            <ErrorState error={d.query.error} onRetry={() => d.query.refetch()} />
          ) : d.query.data ? (
            <p>
              As of {String(d.query.data.as_of ?? '—')}.{' '}
              <Link to={d.to}>Open the {d.name.toLowerCase()} section ›</Link>
            </p>
          ) : (
            <EmptyState title="No data" body="This dashboard has no data for the current period." />
          )}
        </section>
      ))}
    </div>
  );
}

export function ExportsPage() {
  interface ExportJob { id: string; status: string; created_at: string; format?: string }
  return (
    <ListPage<ExportJob>
      title="Exports" breadcrumb="Insights › Exports" endpoint="/api/v1/analytics/exports" queryKey={['exports']}
      detailBase={null} statusOptions={['queued', 'running', 'succeeded', 'failed']}
      emptyTitle="No exports" emptyBody="CSV exports you request appear here with a download link once ready." testId="exports-table" masonry
      gridCard={(e) => ({ title: `Export ${e.id.slice(0, 8)}`, subtitle: `${e.status} · ${e.created_at.slice(0, 10)}` })}
      columns={[
        { header: 'Export', render: (e) => e.id.slice(0, 8) },
        { header: 'Status', render: (e) => e.status },
        { header: 'Created', render: (e) => e.created_at.slice(0, 10) },
      ]}
    />
  );
}
