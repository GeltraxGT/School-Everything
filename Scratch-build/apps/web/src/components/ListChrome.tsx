// List chrome for the lavender restyle (CHANGES §4.2): the pieces
// every list page shares — CountTabs for the sibling lists in the
// page's nav group (counts from the list endpoints, live), a
// ChipRail of server-validated filter values (counts per value),
// the grid/table toggle remembered per page in localStorage, the
// 480px detail drawer, and the 4 mini health bars for student
// cards. Colours, spacing, radii and type come only from the
// generated token variables; nothing here hard-codes one.
// Routes, guards and API calls are unchanged: the tabs navigate to
// the sibling pages, the chips set the same URL param the list
// query already used, and the drawer renders the same detail the
// full page shows.
import { useState, type ReactNode } from 'react';
import * as Dialog from '@radix-ui/react-dialog';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { useQueries } from '@tanstack/react-query';
import { CountTabs, ChipRail } from './ui-lavender';
import { useApiQuery } from './ui';
import { api } from '../lib/api';
import { useAuth } from '../lib/auth';
import { hasAnyPermission } from '../lib/permissions';
import { NAV_GROUPS, permsForPath } from './nav';
import type { AttendanceSummary, Invoice, ListResponse } from '../lib/types';

// ---------------------------------------------------------------------------
// Grid/table toggle, remembered per page (brief §5.2: localStorage,
// wrapped in try/catch). Default is the table, so existing screens
// and specs keep seeing the table until the user switches.
// ---------------------------------------------------------------------------

export type ListView = 'grid' | 'table';

export function useListView(pageKey: string): [ListView, (view: ListView) => void] {
  const [view, setViewState] = useState<ListView>(() => {
    try {
      return window.localStorage.getItem(`school-list-view:${pageKey}`) === 'grid' ? 'grid' : 'table';
    } catch {
      return 'table';
    }
  });
  const setView = (next: ListView) => {
    setViewState(next);
    try {
      window.localStorage.setItem(`school-list-view:${pageKey}`, next);
    } catch {
      // Storage unavailable (private mode, quota): the toggle still
      // works for this page load, it just is not remembered.
    }
  };
  return [view, setView];
}

export function ViewToggle({ view, onChange }: { view: ListView; onChange: (view: ListView) => void }) {
  const button = (id: ListView, label: string): ReactNode => (
    <button
      key={id}
      type="button"
      data-testid={`view-toggle-${id}`}
      aria-pressed={view === id}
      onClick={() => onChange(id)}
      style={{
        border: 'none',
        cursor: 'pointer',
        padding: 'var(--spacing-sm) var(--spacing-lg)',
        borderRadius: 'var(--radius-pill)',
        background: view === id ? 'var(--color-brandPrimaryContainer)' : 'transparent',
        color: view === id ? 'var(--color-brandPrimary)' : 'var(--color-textTextSecondary)',
        fontSize: 'var(--text-body-size)',
        fontWeight: view === id ? 600 : 400,
        minHeight: 'var(--touch-min-target)',
      }}
    >
      {label}
    </button>
  );
  return (
    <div
      data-testid="view-toggle"
      role="group"
      aria-label="Layout"
      style={{ display: 'inline-flex', gap: 'var(--spacing-xs)', background: 'var(--color-surfaceChip)', borderRadius: 'var(--radius-pill)', padding: 'var(--spacing-xs)' }}
    >
      {button('grid', 'Grid')}
      {button('table', 'Table')}
    </div>
  );
}

// ---------------------------------------------------------------------------
// CountTabs: the sibling list pages in the current nav group.
// Counts come from each sibling's list endpoint with page_size=1
// (pagination.total_items). A tab whose count cannot be read (the
// endpoint 404s, like HR staff, or needs params, like Results'
// report-cards) renders without a count instead of a fabricated
// one. A tab the role cannot open is hidden, never greyed out.
// Sub-pages that are lists in their own right (Enquiries, Waivers,
// Hostel buildings, Library loans/overdue, Alerts) join their
// parent's tab row when the user is on them, so the active tab
// always exists.
// ---------------------------------------------------------------------------

interface TabDef {
  slug: string;
  label: string;
  to: string;
}

const COUNT_ENDPOINTS: Record<string, string> = {
  '/students': '/api/v1/students',
  '/people/staff': '/api/v1/hr/staff',
  '/people/guardians': '/api/v1/guardians',
  '/people/admissions': '/api/v1/admissions/applications',
  '/people/admissions/enquiries': '/api/v1/admissions/enquiries',
  '/academics/classes': '/api/v1/academics/structures',
  '/academics/timetable': '/api/v1/timetable',
  '/academics/attendance': '/api/v1/attendance/sessions',
  '/academics/assessments': '/api/v1/assessment/assessments',
  '/finance/fee-plans': '/api/v1/finance/fee-plans',
  '/finance/invoices': '/api/v1/finance/invoices',
  '/finance/payments': '/api/v1/finance/payments',
  '/finance/concessions': '/api/v1/finance/concessions',
  '/finance/waivers': '/api/v1/finance/waivers',
  '/finance/refunds': '/api/v1/finance/refunds',
  '/finance/reports': '/api/v1/analytics/reports',
  '/campus/hostel/buildings': '/api/v1/hostel/buildings',
  '/campus/transport': '/api/v1/transport/routes',
  '/campus/library': '/api/v1/library/catalogue',
  '/campus/library/loans': '/api/v1/library/loans',
  '/campus/library/overdue': '/api/v1/library/overdue',
  '/campus/facilities': '/api/v1/facilities',
  '/communication/announcements': '/api/v1/communication/conversations',
  '/messages': '/api/v1/communication/conversations',
  '/messages/alerts': '/api/v1/notifications/inbox',
  '/communication/notification-rules': '/api/v1/notifications/templates',
  '/insights/exports': '/api/v1/analytics/exports',
  '/admin/audit': '/api/v1/audit/events',
  '/admin/logs': '/api/v1/audit/logs',
  // No count endpoint: /academics/results (report-cards needs
  // student_id + term_id), /campus/hostel (a dashboard, not a
  // list), /insights/analytics, /admin/settings, /admin/roles.
};

const EXTRA_TABS: Record<string, TabDef[]> = {
  '/people/admissions': [{ slug: 'enquiries', label: 'Enquiries', to: '/people/admissions/enquiries' }],
  '/finance/concessions': [{ slug: 'waivers', label: 'Waivers', to: '/finance/waivers' }],
  '/campus/hostel': [{ slug: 'hostel-buildings', label: 'Buildings', to: '/campus/hostel/buildings' }],
  '/campus/library': [
    { slug: 'library-loans', label: 'Loans', to: '/campus/library/loans' },
    { slug: 'library-overdue', label: 'Overdue', to: '/campus/library/overdue' },
  ],
  '/messages': [{ slug: 'alerts', label: 'Alerts', to: '/messages/alerts' }],
};

export function GroupCountTabs({ activeTo }: { activeTo: string }) {
  const { me } = useAuth();
  const navigate = useNavigate();
  const group = NAV_GROUPS.find((g) =>
    g.items.some((item) => activeTo === item.to || activeTo.startsWith(`${item.to}/`)),
  );
  const tabs: TabDef[] = [];
  if (group) {
    for (const item of group.items) {
      tabs.push({ slug: item.testId.replace(/^nav-/, ''), label: item.label, to: item.to });
      if (activeTo === item.to || activeTo.startsWith(`${item.to}/`)) {
        for (const extra of EXTRA_TABS[item.to] ?? []) tabs.push(extra);
      }
    }
  }
  const visible = tabs.filter(
    (t) => permsForPath(t.to).length === 0 || hasAnyPermission(me, permsForPath(t.to)),
  );
  const counts = useQueries({
    queries: visible.map((t) => {
      const endpoint = COUNT_ENDPOINTS[t.to];
      return {
        queryKey: ['count', endpoint],
        queryFn: async () =>
          (await api.get<ListResponse<unknown>>(endpoint, { page_size: '1' })).data.pagination.total_items,
        enabled: Boolean(endpoint),
        staleTime: 30_000,
      };
    }),
  });
  if (visible.length === 0) return null;
  const active = visible.find((t) => t.to === activeTo) ?? visible.find((t) => activeTo.startsWith(`${t.to}/`));
  return (
    <div style={{ marginBottom: 'var(--spacing-lg)' }}>
      <CountTabs
        tabs={visible.map((t, i) => ({
          id: t.slug,
          label: t.label,
          count: counts[i]?.data,
        }))}
        activeId={active ? active.slug : ''}
        onSelect={(id) => {
          const tab = visible.find((t) => t.slug === id);
          if (tab && tab.to !== activeTo) navigate(tab.to);
        }}
      />
    </div>
  );
}

// ---------------------------------------------------------------------------
// ChipRail: one chip per server-validated filter value, plus All.
// Each chip carries its live count from the list endpoint filtered
// to that value (page_size=1). Clicking a chip sets the same URL
// param the list query reads; the parent resets its page. The dot
// thumb is the status tone for values that have one.
// ---------------------------------------------------------------------------

const STATUS_TONE: Record<string, string> = {
  paid: 'var(--color-statusSuccess)',
  enrolled: 'var(--color-statusSuccess)',
  issued: 'var(--color-statusWarning)',
  partially_paid: 'var(--color-statusWarning)',
  overdue: 'var(--color-statusDanger)',
  withdrawn: 'var(--color-statusDanger)',
  rejected: 'var(--color-statusDanger)',
  failed: 'var(--color-statusDanger)',
  approved: 'var(--color-statusSuccess)',
  accepted: 'var(--color-statusSuccess)',
  converted: 'var(--color-statusSuccess)',
  reconciled: 'var(--color-statusSuccess)',
  published: 'var(--color-statusSuccess)',
  succeeded: 'var(--color-statusSuccess)',
  active: 'var(--color-statusSuccess)',
  open: 'var(--color-statusInfo)',
  under_review: 'var(--color-statusInfo)',
  running: 'var(--color-statusInfo)',
  queued: 'var(--color-statusInfo)',
  closed: 'var(--color-textTextMuted)',
  archived: 'var(--color-textTextMuted)',
  draft: 'var(--color-textTextMuted)',
  void: 'var(--color-textTextMuted)',
};

export function prettyFilterValue(value: string): string {
  return value
    .split('_')
    .map((w) => w.charAt(0).toUpperCase() + w.slice(1))
    .join(' ');
}

export function StatusChipRail({
  endpoint,
  param,
  options,
  labels,
  onFilterChange,
}: {
  endpoint: string;
  param: string;
  options: string[];
  /** Display label per value; defaults to the prettified value. */
  labels?: Record<string, string>;
  onFilterChange?: () => void;
}) {
  const [params, setParams] = useSearchParams();
  const current = params.get(param) ?? '';
  const counts = useQueries({
    queries: options.map((option) => ({
      queryKey: ['count', endpoint, param, option],
      queryFn: async () =>
        (await api.get<ListResponse<unknown>>(endpoint, { [param]: option, page_size: '1' })).data.pagination
          .total_items,
      staleTime: 30_000,
    })),
  });
  const select = (id: string) => {
    const next = new URLSearchParams(params);
    if (id === 'all') next.delete(param);
    else next.set(param, id);
    setParams(next);
    onFilterChange?.();
  };
  return (
    <div style={{ marginBottom: 'var(--spacing-lg)' }}>
      <ChipRail
        chips={[
          { id: 'all', label: 'All' },
          ...options.map((option, i) => ({
            id: option,
            label: labels?.[option] ?? prettyFilterValue(option),
            count: counts[i]?.data,
            thumb: STATUS_TONE[option] ? (
              <span
                aria-hidden="true"
                style={{ width: 'var(--spacing-sm)', height: 'var(--spacing-sm)', borderRadius: 'var(--radius-pill)', background: STATUS_TONE[option], flexShrink: 0 }}
              />
            ) : undefined,
          })),
        ]}
        selectedId={current === '' ? 'all' : current}
        onSelect={select}
      />
    </div>
  );
}

// ---------------------------------------------------------------------------
// Mini health bars: one labelled bar per item, filled to its
// fraction, or an empty track reading "Not yet" when the data does
// not exist. The student card uses Attendance · Homework · Results
// · Fees, the same four the mobile Home card shows.
// ---------------------------------------------------------------------------

export interface MiniBar {
  label: string;
  /** 0..1, or null when the value does not exist yet. */
  value: number | null;
  color: string;
}

export function MiniBars({ bars }: { bars: MiniBar[] }) {
  return (
    <div data-testid="mini-health-bars" style={{ display: 'grid', gap: 'var(--spacing-xs)', marginTop: 'var(--spacing-md)' }}>
      {bars.map((bar) => (
        <div key={bar.label} style={{ display: 'flex', alignItems: 'center', gap: 'var(--spacing-sm)', fontSize: 'var(--text-caption-size)' }}>
          <span style={{ width: 'calc(var(--spacing-xxxl) + var(--spacing-xl) + var(--spacing-xs))', flexShrink: 0, color: 'var(--color-textTextSecondary)' }}>{bar.label}</span>
          <span style={{ flex: 1, height: 'var(--spacing-xs)', borderRadius: 'var(--radius-pill)', background: 'var(--color-surfaceChip)', overflow: 'hidden' }}>
            <span
              style={{
                display: 'block',
                height: '100%',
                width: `${Math.round((bar.value ?? 0) * 100)}%`,
                background: bar.value === null ? 'transparent' : bar.color,
                borderRadius: 'var(--radius-pill)',
              }}
            />
          </span>
          <span className="tnum" style={{ width: 'var(--touch-min-target)', flexShrink: 0, textAlign: 'right', color: 'var(--color-textTextSecondary)' }}>
            {bar.value === null ? 'Not yet' : `${Math.round(bar.value * 100)}%`}
          </span>
        </div>
      ))}
    </div>
  );
}

/** The four student health bars. Attendance comes from the summary
 *  endpoint and Fees from the student's invoices (paid fraction);
 *  Homework has no endpoint and Results needs a term, so both read
 *  "Not yet" exactly as the mobile Home card shows them. */
export function StudentHealthBars({ studentId }: { studentId: string }) {
  const attendance = useApiQuery<AttendanceSummary>(
    ['attendance', 'summary', studentId],
    '/api/v1/attendance/summary',
    { student_id: studentId },
  );
  const invoices = useApiQuery<ListResponse<Invoice>>(
    ['student', studentId, 'invoices'],
    '/api/v1/finance/invoices',
    { student_id: studentId, page_size: '50' },
  );
  let feeValue: number | null = null;
  if (invoices.data) {
    const total = invoices.data.data.reduce((sum, inv) => sum + inv.total_amount, 0);
    const paid = invoices.data.data.reduce((sum, inv) => sum + inv.paid_amount, 0);
    feeValue = total > 0 ? paid / total : null;
  }
  return (
    <MiniBars
      bars={[
        {
          label: 'Attendance',
          value: attendance.data ? (attendance.data.attendance_percentage ?? null) / 100 : null,
          color: 'var(--color-subjectsScience)',
        },
        { label: 'Homework', value: null, color: 'var(--color-subjectsMaths)' },
        { label: 'Results', value: null, color: 'var(--color-subjectsEnglish)' },
        { label: 'Fees', value: feeValue, color: 'var(--color-subjectsArt)' },
      ]}
    />
  );
}

// ---------------------------------------------------------------------------
// Detail drawer: the 480px right drawer (CHANGES §4.2, ref 5). The
// same detail the full page shows, with a link to open it as a
// full page. Closing returns to the list underneath.
// ---------------------------------------------------------------------------

export function DetailDrawer({
  open,
  onClose,
  title,
  fullPageHref,
  children,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  fullPageHref?: string;
  children: ReactNode;
}) {
  return (
    <Dialog.Root
      open={open}
      onOpenChange={(next) => {
        if (!next) onClose();
      }}
    >
      <Dialog.Portal>
        <Dialog.Overlay
          style={{ position: 'fixed', inset: 0, background: 'color-mix(in srgb, var(--color-textTextPrimary) 40%, transparent)' }}
        />
        <Dialog.Content
          data-testid="detail-drawer"
          aria-label={title}
          style={{
            position: 'fixed',
            top: 0,
            right: 0,
            bottom: 0,
            width: 'min(480px, 100vw)',
            background: 'var(--color-surfaceSurface)',
            borderLeft: '1px solid var(--color-surfaceBorder)',
            padding: 'var(--spacing-lg)',
            overflowY: 'auto',
            boxShadow: 'var(--shadow)',
          }}
        >
          <Dialog.Title style={{ fontSize: 'var(--text-headline-size)' }}>{title}</Dialog.Title>
          {children}
          {fullPageHref ? (
            <p>
              <Link to={fullPageHref}>Open as a full page ›</Link>
            </p>
          ) : null}
          <Dialog.Close asChild>
            <button type="button" data-testid="drawer-close" style={{ marginTop: 'var(--spacing-md)' }}>
              Close
            </button>
          </Dialog.Close>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
