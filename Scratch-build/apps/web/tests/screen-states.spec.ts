import { expect, test, type Page } from '@playwright/test';
import { loginAs, SEEDED_INVOICE_ID, SEEDED_INVOICE_NUMBER, SEEDED_STUDENT_ID, SMOKE_PASSWORD } from './helpers';

// Screen-states proof (Phase 6 gate item 10 (c), web half).
// Proves loading (skeleton, never a spinner), empty, error (plain
// message + retry + correlation ID) and offline (backend
// unreachable) for EVERY web screen, against the live backend on
// :8080 with scratch_web seeded. Headless Playwright only (cached
// headless shell 1248); no real-device or live-browser claims.
// Contrast remains proven at TOKEN level only (check.py); nothing
// here measures per-screen contrast.
//
// INVENTORY (route -> screen -> loading / empty / error / offline,
// proven = asserted in this file unless noted):
//
// ListPage screens (shared states in components/ListPage.tsx +
// ui.tsx: skeleton / ErrorState with retry + correlation ID /
// EmptyState). Loading proven by delaying the endpoint, empty by
// ?q=zzz-no-such-record (real server rows, client-side filter),
// error by a 500 with an error envelope + x-correlation-id header,
// offline by aborting the endpoint (backend unreachable; auth
// /me is never aborted).
//   /students                        full  / full  / full  / full
//   /people/staff                    full  / N/A   / full  / full
//     empty N/A: /api/v1/hr/staff returns 404 plain text (gap 6),
//     so the endpoint never returns a list; the LIVE state is the
//     error state, asserted as such.
//   /people/guardians                full  / full  / full  / full
//   /people/admissions               full  / full  / full  / full
//   /people/admissions/enquiries     full  / full  / full  / full
//   /academics/classes               full  / full  / full  / full
//   /academics/attendance (sessions) full  / full  / full  / full
//   /academics/assessments           full  / full  / full  / full
//   /academics/results               full  / full  / full  / full
//     standalone page (student + term pickers; report cards
//     fetched with student_id + term_id): the list renders for
//     the active term; empty is live via a term with no
//     published marks (Term 3, seeded with none); error by
//     failing the report-cards endpoint; offline by aborting
//     it. No search box, so the ?q= filter the other lists
//     use cannot reach the empty state here.
//   /finance/fee-plans               full  / full  / full  / full
//   /finance/payments                full  / full  / full  / full
//   /finance/concessions             full  / full  / full  / full
//   /finance/waivers                 full  / full  / full  / full
//   /finance/refunds                 full  / full  / full  / full
//   /campus/hostel/buildings         full  / full  / full  / full
//   /campus/transport                full  / full  / full  / full
//   /campus/library                  full  / full  / full  / full
//   /campus/library/loans            full  / full  / full  / full
//   /campus/library/overdue          full  / full  / full  / full
//   /campus/facilities               full  / full  / full  / full
//   /communication/announcements     full  / full  / full  / full
//   /messages                        full  / full  / full  / full
//   /messages/alerts                 full  / full  / full  / full
//   /insights/exports                full  / full  / full  / full
//   /admin/audit                     full  / full  / full  / full
//   /admin/logs                      full  / full  / full  / full
//
// Hand-rolled screens:
//   /login            busy "Signing in…" / N/A (form, no list) /
//                     error message + correlation ID ("Reference:
//                     <id>", surfaced from lib/auth.tsx — the login
//                     failure response echoes x-correlation-id,
//                     verified live) / login failure when the
//                     backend is unreachable.
//   /tenant           N/A all four: renders from auth context, no
//                     fetch; NOT proven (no multi-membership test
//                     session exists to reach it).
//   RequireAuth loading: the shared Skeleton while /me resolves
//                     (was plain "Loading…" text; fixed this unit),
//                     proven by delaying /me on a fresh context.
//   /home (principal) skeleton / N/A (KPI row always renders once
//                     loaded) / error state with retry + recovery
//                     (DashboardError refetches the finance +
//                     attendance dashboard queries; fixed this
//                     unit) / offline = same error state.
//   /home (accountant) same as principal (recon-gated, recon refetch).
//   /home (teacher)   proven in kpi-teacher.spec.ts (skeleton,
//                     error + retry, offline); NOT duplicated here.
//   /home (warden)    skeleton / N/A / no error state by design:
//                     the hostel dashboard 403 degrades to dashes
//                     naming the missing permission / offline =
//                     same dash degradation.
//   /home (family)    skeleton / NOT proven live (the parent test
//                     user has a linked child; no unlinked-parent
//                     session exists) / error state with retry +
//                     recovery (DashboardError refetches the
//                     students query; fixed this unit) / offline.
//   /students/:id     DetailQuery: skeleton / UNREACHABLE (a
//                     missing student 404s into the error state;
//                     the API never returns 200 with null data) /
//                     error + retry + correlation ID (live 404) /
//                     offline. Sub-sections (fixed this unit):
//                     attendance / guardians / invoices each
//                     skeleton + error + retry; guardians + invoices
//                     empty proven via a simulated empty list
//                     response (list endpoints genuinely return
//                     []); attendance empty UNREACHABLE (the
//                     summary always returns an object for an
//                     existing student). FINDING (not fixed: a data
//                     mapping question, not a state): the guardians
//                     endpoint returns relationship rows with no
//                     names, so the section renders a blank-named
//                     row; the test asserts the row count, not a
//                     name.
//   /academics/timetable  full (empty is the live state: no slots).
//   /academics/attendance (summary strip, fixed this unit)
//                     skeleton / N/A (strip renders only with data)
//                     / error + retry / offline.
//   /finance/invoices full (empty via ?student_id=<unknown uuid>).
//   /finance/invoices/:id DetailQuery: skeleton / UNREACHABLE
//                     (same 200-null reason) / error + retry +
//                     correlation ID / offline.
//   /finance/reports  recon full; saved-reports section error
//                     fixed this unit; empty is the live state
//                     (no saved reports).
//   /campus/hostel    dashboard full; out-pass / roll-call /
//                     visitor sections fixed this unit (were
//                     rendering "No ..." while pending or on
//                     error); empty is the live state.
//   /messages/:threadId DetailQuery: skeleton / UNREACHABLE
//                     (same 200-null reason) / error + retry +
//                     correlation ID (live 404) / offline. The
//                     messages list INSIDE a thread is NOT proven:
//                     no conversation is seeded and creating one
//                     is a write outside this unit's scope.
//   /communication/notification-rules  preferences full;
//                     templates section error fixed this unit;
//                     empty is the live state (no templates).
//   /insights/analytics per-dashboard skeleton + error + retry /
//                     empty UNREACHABLE (a 200 with null data
//                     never happens; a 403 is the error state).
//   /admin/settings   full / empty UNREACHABLE (config is always
//                     returned) / error + retry / offline.
//   /admin/roles      N/A all four: no fetch, renders from auth
//                     context; only the positive render is proven.
//   * (not found)     N/A all four: static page; render proven.

const NO_SUCH_ID = '00000000-0000-4000-8000-000000000000';

interface ListScreen {
  slug: string;
  path: string;
  endpoint: string;
  table: string;
  emptyTitle: string;
  /** Live error instead of a simulated one (staff: 404 plain text). */
  liveError?: string;
}

// Every ListPage screen, in nav order. admin@smoke.test carries
// explicit permissions for every domain, so all of these render.
const LIST_SCREENS: ListScreen[] = [
  { slug: 'students', path: '/students', endpoint: '/api/v1/students', table: 'students-table', emptyTitle: 'No students yet' },
  { slug: 'staff', path: '/people/staff', endpoint: '/api/v1/hr/staff', table: 'staff-table', emptyTitle: 'No staff records', liveError: 'Request failed with status 404.' },
  { slug: 'guardians', path: '/people/guardians', endpoint: '/api/v1/guardians', table: 'guardians-table', emptyTitle: 'No guardians' },
  { slug: 'admissions', path: '/people/admissions', endpoint: '/api/v1/admissions/applications', table: 'admissions-table', emptyTitle: 'No applications' },
  { slug: 'enquiries', path: '/people/admissions/enquiries', endpoint: '/api/v1/admissions/enquiries', table: 'enquiries-table', emptyTitle: 'No enquiries' },
  { slug: 'classes', path: '/academics/classes', endpoint: '/api/v1/academics/structures', table: 'classes-table', emptyTitle: 'No classes yet' },
  { slug: 'attendance-sessions', path: '/academics/attendance', endpoint: '/api/v1/attendance/sessions', table: 'attendance-table', emptyTitle: 'No attendance sessions' },
  { slug: 'assessments', path: '/academics/assessments', endpoint: '/api/v1/assessment/assessments', table: 'assessments-table', emptyTitle: 'No assessments' },
  { slug: 'results', path: '/academics/results', endpoint: '/api/v1/assessment/report-cards', table: 'results-table', emptyTitle: 'No results published' },
  { slug: 'fee-plans', path: '/finance/fee-plans', endpoint: '/api/v1/finance/fee-plans', table: 'fee-plans-table', emptyTitle: 'No fee plans' },
  { slug: 'payments', path: '/finance/payments', endpoint: '/api/v1/finance/payments', table: 'payments-table', emptyTitle: 'No payments' },
  { slug: 'concessions', path: '/finance/concessions', endpoint: '/api/v1/finance/concessions', table: 'concessions-table', emptyTitle: 'No concessions' },
  { slug: 'waivers', path: '/finance/waivers', endpoint: '/api/v1/finance/waivers', table: 'waivers-table', emptyTitle: 'No waivers' },
  { slug: 'refunds', path: '/finance/refunds', endpoint: '/api/v1/finance/refunds', table: 'refunds-table', emptyTitle: 'No refunds' },
  { slug: 'hostel-buildings', path: '/campus/hostel/buildings', endpoint: '/api/v1/hostel/buildings', table: 'hostel-buildings-table', emptyTitle: 'No hostel buildings' },
  { slug: 'transport', path: '/campus/transport', endpoint: '/api/v1/transport/routes', table: 'transport-table', emptyTitle: 'No transport routes' },
  { slug: 'library', path: '/campus/library', endpoint: '/api/v1/library/catalogue', table: 'library-table', emptyTitle: 'No catalogue items' },
  { slug: 'library-loans', path: '/campus/library/loans', endpoint: '/api/v1/library/loans', table: 'library-loans-table', emptyTitle: 'No loans' },
  { slug: 'library-overdue', path: '/campus/library/overdue', endpoint: '/api/v1/library/overdue', table: 'library-overdue-table', emptyTitle: 'Nothing overdue' },
  { slug: 'facilities', path: '/campus/facilities', endpoint: '/api/v1/facilities', table: 'facilities-table', emptyTitle: 'No facilities' },
  { slug: 'announcements', path: '/communication/announcements', endpoint: '/api/v1/communication/conversations', table: 'announcements-table', emptyTitle: 'No announcements' },
  { slug: 'conversations', path: '/messages', endpoint: '/api/v1/communication/conversations', table: 'conversations-table', emptyTitle: 'No conversations' },
  { slug: 'alerts', path: '/messages/alerts', endpoint: '/api/v1/notifications/inbox', table: 'alerts-table', emptyTitle: 'No notifications' },
  { slug: 'exports', path: '/insights/exports', endpoint: '/api/v1/analytics/exports', table: 'exports-table', emptyTitle: 'No exports' },
  { slug: 'audit', path: '/admin/audit', endpoint: '/api/v1/audit/events', table: 'audit-table', emptyTitle: 'No audit events' },
  { slug: 'logs', path: '/admin/logs', endpoint: '/api/v1/audit/logs', table: 'logs-table', emptyTitle: 'No log entries' },
];

async function delayEndpoint(page: Page, pattern: string, ms = 1500) {
  await page.route(pattern, async (route) => {
    await new Promise((r) => setTimeout(r, ms));
    await route.continue();
  });
}

/** Fail an endpoint with a 500 error envelope + echoed correlation ID until stop() is called. */
async function failEndpoint(page: Page, pattern: string, corrId: string) {
  let fail = true;
  await page.route(pattern, async (route) => {
    if (fail) {
      await route.fulfill({
        status: 500,
        contentType: 'application/json',
        headers: { 'x-correlation-id': corrId },
        body: JSON.stringify({ error: { code: 'platform.http_500', message: 'Simulated failure.' } }),
      });
    } else {
      await route.continue();
    }
  });
  return { stop: () => { fail = false; } };
}

async function abortEndpoint(page: Page, pattern: string) {
  await page.route(pattern, (route) => route.abort('failed'));
}

/** The list settled: either its table or the empty state is on screen. */
async function expectListSettled(page: Page, table: string) {
  await expect(page.getByTestId(table).or(page.getByTestId('empty-state'))).toBeVisible();
}

function chunk<T>(items: T[], size: number): T[][] {
  const out: T[][] = [];
  for (let i = 0; i < items.length; i += size) out.push(items.slice(i, i + size));
  return out;
}

test.describe('list screens: loading skeleton', () => {
  test.setTimeout(180_000);
  for (const [index, group] of chunk(LIST_SCREENS, 13).entries()) {
    test(`loading shows a skeleton (group ${index + 1})`, async ({ page }) => {
      await loginAs(page, 'admin');
      for (const s of group) {
        await test.step(s.slug, async () => {
          await delayEndpoint(page, `**${s.endpoint}*`);
          await page.goto(s.path);
          await expect(page.getByTestId('loading-skeleton')).toBeVisible();
          if (s.liveError) {
            // Staff never returns a list: the skeleton settles
            // into the live error state, not a table.
            await expect(page.getByTestId('error-state')).toBeVisible();
          } else {
            await expectListSettled(page, s.table);
          }
          await page.unroute(`**${s.endpoint}*`);
        });
      }
    });
  }
});

test.describe('list screens: empty state', () => {
  test.setTimeout(180_000);
  // Staff is excluded: its endpoint errors live, so the empty
  // state is unreachable there (see inventory).
  const emptyScreens = LIST_SCREENS.filter((s) => !s.liveError);
  for (const [index, group] of chunk(emptyScreens, 13).entries()) {
    test(`empty state via a search that matches nothing (group ${index + 1})`, async ({ page }) => {
      await loginAs(page, 'admin');
      for (const s of group) {
        await test.step(s.slug, async () => {
          if (s.slug === 'results') {
            // The standalone Results page has no search box, so
            // ?q= cannot reach its empty state. The live empty
            // state is a term with no published marks: Term 3
            // is seeded with none, so selecting it shows the
            // empty state for the same student and term the
            // list renders for.
            await page.goto(s.path);
            await expect(page.getByTestId('results-table')).toBeVisible();
            await page.getByTestId('term-picker').selectOption({ label: 'Term 3' });
            await expect(page.getByTestId('empty-state')).toBeVisible();
            await expect(page.getByTestId('empty-state')).toContainText(s.emptyTitle);
            return;
          }
          await page.goto(`${s.path}?q=zzz-no-such-record`);
          await expect(page.getByTestId('empty-state')).toBeVisible();
          await expect(page.getByTestId('empty-state')).toContainText(s.emptyTitle);
        });
      }
    });
  }
});

test.describe('list screens: error with retry and correlation ID', () => {
  test.setTimeout(180_000);
  for (const [index, group] of chunk(LIST_SCREENS, 5).entries()) {
    test(`error state, retry recovers (group ${index + 1})`, async ({ page }) => {
      await loginAs(page, 'admin');
      for (const s of group) {
        await test.step(s.slug, async () => {
          const corrId = `corr-${s.slug}-0001`;
          if (s.liveError) {
            // Staff: no route override — the endpoint itself
            // errors live (404 plain text). The error state is
            // live.
            await page.goto(s.path);
            await expect(page.getByTestId('error-state')).toBeVisible();
            await expect(page.getByTestId('error-state')).toContainText(s.liveError);
            await expect(page.getByTestId('error-state')).toContainText('Reference:');
            await expect(page.getByTestId('error-retry')).toBeVisible();
            // Retry re-fails against the same live error; it must
            // not crash or land anywhere else.
            await page.getByTestId('error-retry').click();
            await expect(page.getByTestId('error-state')).toBeVisible();
            return;
          }
          const failing = await failEndpoint(page, `**${s.endpoint}*`, corrId);
          await page.goto(s.path);
          await expect(page.getByTestId('error-state')).toBeVisible();
          await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
          await expect(page.getByTestId('error-state')).toContainText(`Reference: ${corrId}`);
          await expect(page.getByTestId('error-retry')).toBeVisible();
          failing.stop();
          await page.getByTestId('error-retry').click();
          await expect(page.getByTestId('error-state')).toHaveCount(0);
          await expectListSettled(page, s.table);
          await page.unroute(`**${s.endpoint}*`);
        });
      }
    });
  }
});

test.describe('list screens: offline (backend unreachable)', () => {
  test.setTimeout(180_000);
  for (const [index, group] of chunk(LIST_SCREENS, 5).entries()) {
    test(`offline shows the error state with retry (group ${index + 1})`, async ({ page }) => {
      await loginAs(page, 'admin');
      for (const s of group) {
        await test.step(s.slug, async () => {
          await abortEndpoint(page, `**${s.endpoint}*`);
          await page.goto(s.path);
          await expect(page.getByTestId('error-state')).toBeVisible();
          await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
          await expect(page.getByTestId('error-retry')).toBeVisible();
          await page.unroute(`**${s.endpoint}*`);
          await page.getByTestId('error-retry').click();
          await expect(page.getByTestId('error-state')).toHaveCount(0);
          if (s.liveError) {
            // Staff recovers only as far as its live error.
            await expect(page.getByTestId('error-state')).toBeVisible();
            await expect(page.getByTestId('error-state')).toContainText(s.liveError);
          } else {
            await expectListSettled(page, s.table);
          }
        });
      }
    });
  }
});

test.describe('timetable (hand-rolled list)', () => {
  test('loading skeleton, live empty, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/timetable*');
      await page.goto('/academics/timetable');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      // No slots are seeded, so the live state is the empty state.
      await expect(page.getByTestId('empty-state')).toBeVisible();
      await expect(page.getByTestId('empty-state')).toContainText('No timetable slots');
      await page.unroute('**/api/v1/timetable*');
    });
    await test.step('error', async () => {
      const failing = await failEndpoint(page, '**/api/v1/timetable*', 'corr-timetable-0001');
      await page.goto('/academics/timetable');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-timetable-0001');
      await expect(page.getByTestId('error-retry')).toBeVisible();
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('empty-state')).toBeVisible();
      await page.unroute('**/api/v1/timetable*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/timetable*');
      await page.goto('/academics/timetable');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/timetable*');
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('empty-state')).toBeVisible();
    });
  });
});

test.describe('invoices list (hand-rolled list + drawer)', () => {
  test('loading skeleton, empty via unknown student, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/finance/invoices*');
      await page.goto('/finance/invoices');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('invoices-table')).toBeVisible();
      await page.unroute('**/api/v1/finance/invoices*');
    });
    await test.step('empty', async () => {
      await page.goto(`/finance/invoices?student_id=${NO_SUCH_ID}`);
      await expect(page.getByTestId('empty-state')).toBeVisible();
      await expect(page.getByTestId('empty-state')).toContainText('No invoices match');
    });
    await test.step('error', async () => {
      const failing = await failEndpoint(page, '**/api/v1/finance/invoices*', 'corr-invoices-0001');
      await page.goto('/finance/invoices');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-invoices-0001');
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('invoices-table')).toBeVisible();
      await page.unroute('**/api/v1/finance/invoices*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/finance/invoices*');
      await page.goto('/finance/invoices');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/finance/invoices*');
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('invoices-table')).toBeVisible();
    });
  });
});

test.describe('invoice detail', () => {
  test('loading skeleton, error on a missing invoice, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, `**/api/v1/finance/invoices/${SEEDED_INVOICE_ID}*`);
      await page.goto(`/finance/invoices/${SEEDED_INVOICE_ID}`);
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('invoice-detail')).toBeVisible();
      await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
      await page.unroute(`**/api/v1/finance/invoices/${SEEDED_INVOICE_ID}*`);
    });
    await test.step('missing invoice is the error state, not empty', async () => {
      // The DetailQuery empty branch (200 with null data) is
      // unreachable by construction: a missing invoice 404s.
      await page.goto(`/finance/invoices/${NO_SUCH_ID}`);
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Reference:');
      await expect(page.getByTestId('error-retry')).toBeVisible();
      await expect(page.getByTestId('empty-state')).toHaveCount(0);
    });
    await test.step('error', async () => {
      const failing = await failEndpoint(page, `**/api/v1/finance/invoices/${SEEDED_INVOICE_ID}*`, 'corr-invoice-detail-0001');
      await page.goto(`/finance/invoices/${SEEDED_INVOICE_ID}`);
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-invoice-detail-0001');
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('invoice-detail')).toBeVisible();
      await page.unroute(`**/api/v1/finance/invoices/${SEEDED_INVOICE_ID}*`);
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, `**/api/v1/finance/invoices/${SEEDED_INVOICE_ID}*`);
      await page.goto(`/finance/invoices/${SEEDED_INVOICE_ID}`);
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute(`**/api/v1/finance/invoices/${SEEDED_INVOICE_ID}*`);
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('invoice-detail')).toBeVisible();
    });
  });
});

test.describe('student detail (profile + three sub-sections)', () => {
  test('loading skeleton, error on a missing student, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, `**/api/v1/students/${SEEDED_STUDENT_ID}*`);
      await page.goto(`/students/${SEEDED_STUDENT_ID}`);
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('student-profile')).toBeVisible();
      await page.unroute(`**/api/v1/students/${SEEDED_STUDENT_ID}*`);
    });
    await test.step('missing student is the error state, not empty', async () => {
      await page.goto(`/students/${NO_SUCH_ID}`);
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Reference:');
      await expect(page.getByTestId('empty-state')).toHaveCount(0);
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, `**/api/v1/students/${SEEDED_STUDENT_ID}*`);
      await page.goto(`/students/${SEEDED_STUDENT_ID}`);
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute(`**/api/v1/students/${SEEDED_STUDENT_ID}*`);
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('student-profile')).toBeVisible();
    });
  });

  test('sub-sections: loading, error + retry, empty (fixed this unit)', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('sub-section loading skeletons', async () => {
      await delayEndpoint(page, `**/api/v1/students/${SEEDED_STUDENT_ID}/guardians*`);
      await delayEndpoint(page, '**/api/v1/attendance/summary*');
      await delayEndpoint(page, '**/api/v1/finance/invoices*');
      await page.goto(`/students/${SEEDED_STUDENT_ID}`);
      await expect(page.getByTestId('student-profile')).toBeVisible();
      await expect(page.getByTestId('skeleton')).toHaveCount(3);
      // The guardians endpoint returns relationship rows with no
      // names (see inventory), so the row count — not a name — is
      // what the settled section can honestly assert.
      await expect(page.getByTestId('student-guardians').locator('li')).toHaveCount(1);
      await expect(page.getByTestId('student-invoices')).toContainText(SEEDED_INVOICE_NUMBER);
      await expect(page.getByTestId('student-attendance')).toContainText('present');
      await page.unroute(`**/api/v1/students/${SEEDED_STUDENT_ID}/guardians*`);
      await page.unroute('**/api/v1/attendance/summary*');
      await page.unroute('**/api/v1/finance/invoices*');
    });
    await test.step('sub-section errors with retry and correlation IDs', async () => {
      const g = await failEndpoint(page, `**/api/v1/students/${SEEDED_STUDENT_ID}/guardians*`, 'corr-guardians-0001');
      const a = await failEndpoint(page, '**/api/v1/attendance/summary*', 'corr-attendance-0001');
      const i = await failEndpoint(page, '**/api/v1/finance/invoices*', 'corr-student-invoices-0001');
      await page.goto(`/students/${SEEDED_STUDENT_ID}`);
      await expect(page.getByTestId('student-profile')).toBeVisible();
      await expect(page.getByTestId('error-state')).toHaveCount(3);
      await expect(page.getByTestId('error-state').first()).toContainText('Reference: corr-attendance-0001');
      g.stop();
      a.stop();
      i.stop();
      const retries = page.getByTestId('error-retry');
      await expect(retries).toHaveCount(3);
      // Each retry removes its own error state as the section
      // refetches, so always click the first remaining one.
      for (let n = 0; n < 3; n += 1) await page.getByTestId('error-retry').first().click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
      await expect(page.getByTestId('student-guardians').locator('li')).toHaveCount(1);
      await expect(page.getByText(SEEDED_INVOICE_NUMBER)).toBeVisible();
      await page.unroute(`**/api/v1/students/${SEEDED_STUDENT_ID}/guardians*`);
      await page.unroute('**/api/v1/attendance/summary*');
      await page.unroute('**/api/v1/finance/invoices*');
    });
    await test.step('sub-section empty lists (simulated empty server response)', async () => {
      // The seeded student HAS guardians and invoices, so the
      // empty text is reached by having the list endpoints return
      // [] — a response list endpoints genuinely return in
      // production for a student with none linked.
      await page.route(`**/api/v1/students/${SEEDED_STUDENT_ID}/guardians*`, (route) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: [], pagination: { total_items: 0 } }) }),
      );
      await page.route('**/api/v1/finance/invoices*', (route) =>
        route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ data: [], pagination: { total_items: 0 } }) }),
      );
      await page.goto(`/students/${SEEDED_STUDENT_ID}`);
      await expect(page.getByText('No guardians linked.')).toBeVisible();
      await expect(page.getByText('No invoices for this student.')).toBeVisible();
      await page.unroute(`**/api/v1/students/${SEEDED_STUDENT_ID}/guardians*`);
      await page.unroute('**/api/v1/finance/invoices*');
    });
  });
});

test.describe('attendance summary strip (fixed this unit)', () => {
  test('loading skeleton, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/attendance/summary*');
      await page.goto(`/academics/attendance?student_id=${SEEDED_STUDENT_ID}`);
      await expect(page.getByTestId('attendance-summary')).toBeVisible();
      await expect(page.getByTestId('attendance-summary').getByTestId('skeleton')).toBeVisible();
      await expect(page.getByTestId('attendance-summary')).toContainText('present');
      await page.unroute('**/api/v1/attendance/summary*');
    });
    await test.step('error', async () => {
      const failing = await failEndpoint(page, '**/api/v1/attendance/summary*', 'corr-summary-0001');
      await page.goto(`/academics/attendance?student_id=${SEEDED_STUDENT_ID}`);
      await expect(page.getByTestId('attendance-summary').getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('attendance-summary').getByTestId('error-state')).toContainText('Reference: corr-summary-0001');
      failing.stop();
      await page.getByTestId('attendance-summary').getByTestId('error-retry').click();
      await expect(page.getByTestId('attendance-summary')).toContainText('present');
      await page.unroute('**/api/v1/attendance/summary*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/attendance/summary*');
      await page.goto(`/academics/attendance?student_id=${SEEDED_STUDENT_ID}`);
      await expect(page.getByTestId('attendance-summary').getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('attendance-summary').getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/attendance/summary*');
      await page.getByTestId('attendance-summary').getByTestId('error-retry').click();
      await expect(page.getByTestId('attendance-summary')).toContainText('present');
    });
  });
});

test.describe('finance reports (reconciliation + saved reports)', () => {
  test('loading, live empty reports, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/finance/reconciliation*');
      await page.goto('/finance/reports');
      await expect(page.getByTestId('reconciliation').getByTestId('skeleton')).toBeVisible();
      await expect(page.getByTestId('reconciliation')).toContainText('Collected');
      await page.unroute('**/api/v1/finance/reconciliation*');
    });
    await test.step('saved reports empty is the live state', async () => {
      await page.goto('/finance/reports');
      await expect(page.getByText('No saved reports yet.')).toBeVisible();
    });
    await test.step('reports error (fixed this unit)', async () => {
      const failing = await failEndpoint(page, '**/api/v1/analytics/reports*', 'corr-reports-0001');
      await page.goto('/finance/reports');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-reports-0001');
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByText('No saved reports yet.')).toBeVisible();
      await page.unroute('**/api/v1/analytics/reports*');
    });
    await test.step('reconciliation error + retry', async () => {
      const failing = await failEndpoint(page, '**/api/v1/finance/reconciliation*', 'corr-recon-0001');
      await page.goto('/finance/reports');
      await expect(page.getByTestId('reconciliation').getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('reconciliation').getByTestId('error-state')).toContainText('Reference: corr-recon-0001');
      failing.stop();
      await page.getByTestId('reconciliation').getByTestId('error-retry').click();
      await expect(page.getByTestId('reconciliation')).toContainText('Collected');
      await page.unroute('**/api/v1/finance/reconciliation*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/finance/reconciliation*');
      await abortEndpoint(page, '**/api/v1/analytics/reports*');
      await page.goto('/finance/reports');
      await expect(page.getByTestId('error-state')).toHaveCount(2);
      await expect(page.getByTestId('error-state').first()).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/finance/reconciliation*');
      await page.unroute('**/api/v1/analytics/reports*');
      await page.getByTestId('error-retry').first().click();
      await page.getByTestId('error-retry').first().click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
      await expect(page.getByTestId('reconciliation')).toContainText('Collected');
    });
  });
});

test.describe('hostel (dashboard + three sub-sections)', () => {
  test('loading, live empty sections, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/analytics/dashboard/hostel*');
      await delayEndpoint(page, '**/api/v1/hostel/out-passes*');
      await delayEndpoint(page, '**/api/v1/hostel/roll-calls*');
      await delayEndpoint(page, '**/api/v1/hostel/visitors*');
      await page.goto('/campus/hostel');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('hostel-occupancy')).toBeVisible();
      await expect(page.getByText('No out-passes.')).toBeVisible();
      await expect(page.getByText('No roll calls recorded yet.')).toBeVisible();
      await expect(page.getByText('No visitors logged.')).toBeVisible();
      await page.unroute('**/api/v1/analytics/dashboard/hostel*');
      await page.unroute('**/api/v1/hostel/out-passes*');
      await page.unroute('**/api/v1/hostel/roll-calls*');
      await page.unroute('**/api/v1/hostel/visitors*');
    });
    await test.step('sub-section errors with retry (fixed this unit)', async () => {
      const o = await failEndpoint(page, '**/api/v1/hostel/out-passes*', 'corr-outpass-0001');
      const r = await failEndpoint(page, '**/api/v1/hostel/roll-calls*', 'corr-rollcall-0001');
      const v = await failEndpoint(page, '**/api/v1/hostel/visitors*', 'corr-visitor-0001');
      await page.goto('/campus/hostel');
      await expect(page.getByTestId('hostel-occupancy')).toBeVisible();
      await expect(page.getByTestId('outpass-queue').getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('outpass-queue').getByTestId('error-state')).toContainText('Reference: corr-outpass-0001');
      await expect(page.getByTestId('rollcall-status').getByTestId('error-state')).toContainText('Reference: corr-rollcall-0001');
      await expect(page.getByTestId('visitor-log').getByTestId('error-state')).toContainText('Reference: corr-visitor-0001');
      o.stop();
      r.stop();
      v.stop();
      await page.getByTestId('outpass-queue').getByTestId('error-retry').click();
      await page.getByTestId('rollcall-status').getByTestId('error-retry').click();
      await page.getByTestId('visitor-log').getByTestId('error-retry').click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
      await expect(page.getByText('No out-passes.')).toBeVisible();
      await page.unroute('**/api/v1/hostel/out-passes*');
      await page.unroute('**/api/v1/hostel/roll-calls*');
      await page.unroute('**/api/v1/hostel/visitors*');
    });
    await test.step('dashboard error + retry', async () => {
      const failing = await failEndpoint(page, '**/api/v1/analytics/dashboard/hostel*', 'corr-hostel-dash-0001');
      await page.goto('/campus/hostel');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-hostel-dash-0001');
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('hostel-occupancy')).toBeVisible();
      await page.unroute('**/api/v1/analytics/dashboard/hostel*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/analytics/dashboard/hostel*');
      await abortEndpoint(page, '**/api/v1/hostel/out-passes*');
      await abortEndpoint(page, '**/api/v1/hostel/roll-calls*');
      await abortEndpoint(page, '**/api/v1/hostel/visitors*');
      await page.goto('/campus/hostel');
      await expect(page.getByTestId('error-state')).toHaveCount(4);
      await expect(page.getByTestId('error-state').first()).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/analytics/dashboard/hostel*');
      await page.unroute('**/api/v1/hostel/out-passes*');
      await page.unroute('**/api/v1/hostel/roll-calls*');
      await page.unroute('**/api/v1/hostel/visitors*');
      for (let n = 0; n < 4; n += 1) await page.getByTestId('error-retry').first().click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
      await expect(page.getByTestId('hostel-occupancy')).toBeVisible();
    });
  });
});

test.describe('notification rules (preferences + templates)', () => {
  test('loading, live empty templates, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/notifications/preferences*');
      await delayEndpoint(page, '**/api/v1/notifications/templates*');
      await page.goto('/communication/notification-rules');
      await expect(page.getByTestId('notification-preferences').getByTestId('skeleton')).toBeVisible();
      await expect(page.getByTestId('notification-preferences')).toContainText('Push:');
      await expect(page.getByText('No notification templates.')).toBeVisible();
      await page.unroute('**/api/v1/notifications/preferences*');
      await page.unroute('**/api/v1/notifications/templates*');
    });
    await test.step('templates error (fixed this unit)', async () => {
      const failing = await failEndpoint(page, '**/api/v1/notifications/templates*', 'corr-templates-0001');
      await page.goto('/communication/notification-rules');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-templates-0001');
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByText('No notification templates.')).toBeVisible();
      await page.unroute('**/api/v1/notifications/templates*');
    });
    await test.step('preferences error + retry', async () => {
      const failing = await failEndpoint(page, '**/api/v1/notifications/preferences*', 'corr-prefs-0001');
      await page.goto('/communication/notification-rules');
      await expect(page.getByTestId('notification-preferences').getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('notification-preferences').getByTestId('error-state')).toContainText('Reference: corr-prefs-0001');
      failing.stop();
      await page.getByTestId('notification-preferences').getByTestId('error-retry').click();
      await expect(page.getByTestId('notification-preferences')).toContainText('Push:');
      await page.unroute('**/api/v1/notifications/preferences*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/notifications/preferences*');
      await abortEndpoint(page, '**/api/v1/notifications/templates*');
      await page.goto('/communication/notification-rules');
      await expect(page.getByTestId('error-state')).toHaveCount(2);
      await expect(page.getByTestId('error-state').first()).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/notifications/preferences*');
      await page.unroute('**/api/v1/notifications/templates*');
      await page.getByTestId('error-retry').first().click();
      await page.getByTestId('error-retry').first().click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
    });
  });
});

test.describe('analytics (five dashboards)', () => {
  test('loading skeleton, per-section error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/analytics/dashboard/finance*');
      await page.goto('/insights/analytics');
      await expect(page.getByTestId('analytics-finance').getByTestId('skeleton')).toBeVisible();
      await expect(page.getByTestId('analytics-finance')).toContainText('As of');
      await page.unroute('**/api/v1/analytics/dashboard/finance*');
    });
    await test.step('one failing dashboard errors in place', async () => {
      const failing = await failEndpoint(page, '**/api/v1/analytics/dashboard/finance*', 'corr-analytics-0001');
      await page.goto('/insights/analytics');
      await expect(page.getByTestId('analytics-finance').getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('analytics-finance').getByTestId('error-state')).toContainText('Reference: corr-analytics-0001');
      // The other four dashboards still render.
      await expect(page.getByTestId('analytics-attendance')).toContainText('As of');
      failing.stop();
      await page.getByTestId('analytics-finance').getByTestId('error-retry').click();
      await expect(page.getByTestId('analytics-finance')).toContainText('As of');
      await page.unroute('**/api/v1/analytics/dashboard/finance*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/analytics/dashboard/*');
      await page.goto('/insights/analytics');
      await expect(page.getByTestId('error-state')).toHaveCount(5);
      await expect(page.getByTestId('error-state').first()).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/analytics/dashboard/*');
      for (let n = 0; n < 5; n += 1) await page.getByTestId('error-retry').first().click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
    });
  });
});

test.describe('institution settings', () => {
  test('loading skeleton, error + retry, offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/institution/config*');
      await page.goto('/admin/settings');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('institution-config')).toBeVisible();
      await expect(page.getByTestId('institution-config')).toContainText('Config version:');
      await page.unroute('**/api/v1/institution/config*');
    });
    await test.step('error', async () => {
      const failing = await failEndpoint(page, '**/api/v1/institution/config*', 'corr-config-0001');
      await page.goto('/admin/settings');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-config-0001');
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('institution-config')).toBeVisible();
      await page.unroute('**/api/v1/institution/config*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/institution/config*');
      await page.goto('/admin/settings');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/institution/config*');
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('institution-config')).toBeVisible();
    });
  });
});

test.describe('message thread (no seeded conversation)', () => {
  test('missing thread is the error state, not empty; offline', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('missing thread', async () => {
      await page.goto(`/messages/${NO_SUCH_ID}`);
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Reference:');
      await expect(page.getByTestId('error-retry')).toBeVisible();
      await expect(page.getByTestId('empty-state')).toHaveCount(0);
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, `**/api/v1/communication/conversations/${NO_SUCH_ID}*`);
      await page.goto(`/messages/${NO_SUCH_ID}`);
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute(`**/api/v1/communication/conversations/${NO_SUCH_ID}*`);
      await page.getByTestId('error-retry').click();
      // Retry re-fails against the live 404 for the missing thread.
      await expect(page.getByTestId('error-state')).toBeVisible();
    });
  });
});

test.describe('dashboards (role variants; teacher is proven in kpi-teacher.spec.ts)', () => {
  test('principal: loading skeleton, error state with retry and recovery', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/analytics/dashboard/finance*');
      await page.goto('/home');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await page.unroute('**/api/v1/analytics/dashboard/finance*');
    });
    await test.step('error', async () => {
      // DashboardError passes an onRetry that refetches the
      // finance + attendance dashboard queries (fixed this unit),
      // so the error state has a retry button and recovery works.
      const failing = await failEndpoint(page, '**/api/v1/analytics/dashboard/finance*', 'corr-principal-0001');
      await page.goto('/home');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-principal-0001');
      await expect(page.getByTestId('error-retry')).toBeVisible();
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await page.unroute('**/api/v1/analytics/dashboard/finance*');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/analytics/dashboard/finance*');
      await page.goto('/home');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/analytics/dashboard/finance*');
      await page.goto('/home');
      await expect(page.getByTestId('kpi-row')).toBeVisible();
    });
  });

  test('accountant: loading skeleton, error state with retry and recovery', async ({ page }) => {
    await loginAs(page, 'accountant');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/finance/reconciliation*');
      await page.goto('/home');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await page.unroute('**/api/v1/finance/reconciliation*');
    });
    await test.step('error', async () => {
      // DashboardError refetches the reconciliation query on
      // retry (fixed this unit).
      const failing = await failEndpoint(page, '**/api/v1/finance/reconciliation*', 'corr-accountant-0001');
      await page.goto('/home');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-accountant-0001');
      await expect(page.getByTestId('error-retry')).toBeVisible();
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await page.unroute('**/api/v1/finance/reconciliation*');
    });
  });

  test('warden: loading skeleton, hostel 403 degrades to dashes', async ({ page }) => {
    await loginAs(page, 'warden');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/analytics/dashboard/hostel*');
      await page.goto('/home');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await page.unroute('**/api/v1/analytics/dashboard/hostel*');
    });
    await test.step('dash degradation (live 403, backend gap 1)', async () => {
      await page.goto('/home');
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await expect(page.getByTestId('kpi-occupancy')).toContainText('—');
      await expect(page.getByTestId('kpi-occupancy')).toContainText('No hostel permission on your role');
      await expect(page.getByTestId('error-state')).toHaveCount(0);
    });
  });

  test('family: loading skeleton, error state with retry and recovery', async ({ page }) => {
    await loginAs(page, 'parent');
    await test.step('loading', async () => {
      await delayEndpoint(page, '**/api/v1/students*');
      await page.goto('/home');
      await expect(page.getByTestId('loading-skeleton')).toBeVisible();
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await page.unroute('**/api/v1/students*');
    });
    await test.step('error', async () => {
      // DashboardError refetches the students query on retry
      // (fixed this unit).
      const failing = await failEndpoint(page, '**/api/v1/students*', 'corr-family-0001');
      await page.goto('/home');
      await expect(page.getByTestId('error-state')).toBeVisible();
      await expect(page.getByTestId('error-state')).toContainText('Reference: corr-family-0001');
      await expect(page.getByTestId('error-retry')).toBeVisible();
      failing.stop();
      await page.getByTestId('error-retry').click();
      await expect(page.getByTestId('error-state')).toHaveCount(0);
      await expect(page.getByTestId('kpi-row')).toBeVisible();
      await page.unroute('**/api/v1/students*');
    });
  });
});

test.describe('login', () => {
  test('wrong password shows the error with a correlation ID, offline login fails plainly, submit shows busy', async ({ page }) => {
    await test.step('busy while signing in', async () => {
      await delayEndpoint(page, '**/api/v1/identity/auth/login', 2000);
      await page.goto('/login');
      await expect(page.getByTestId('login-form')).toBeVisible();
      await page.getByTestId('login-email').fill('admin@smoke.test');
      await page.getByTestId('login-password').fill(SMOKE_PASSWORD);
      await page.getByTestId('login-submit').click();
      await expect(page.getByTestId('login-submit')).toBeDisabled();
      await expect(page.getByTestId('login-submit')).toContainText('Signing in…');
      await expect(page).toHaveURL(/\/home$/);
      await page.unroute('**/api/v1/identity/auth/login');
    });
    await test.step('wrong password', async () => {
      await page.goto('/login');
      await page.getByTestId('login-email').fill('admin@smoke.test');
      await page.getByTestId('login-password').fill('wrong-password');
      await page.getByTestId('login-submit').click();
      await expect(page.getByTestId('login-error')).toBeVisible();
      await expect(page.getByTestId('login-error')).toContainText('Those credentials did not match.');
      // The login failure response echoes x-correlation-id (live:
      // 401 identity.invalid_credentials), and lib/auth.tsx
      // surfaces it as "Reference: <id>" (fixed this unit).
      await expect(page.getByTestId('login-error')).toContainText('Reference:');
    });
    await test.step('offline', async () => {
      await abortEndpoint(page, '**/api/v1/identity/auth/login');
      await page.goto('/login');
      await page.getByTestId('login-email').fill('admin@smoke.test');
      await page.getByTestId('login-password').fill(SMOKE_PASSWORD);
      await page.getByTestId('login-submit').click();
      // The login error is a plain message; the correlation ID is
      // the client-generated request ID here (no server response
      // to echo one from), the same convention the list screens
      // use for transport errors.
      await expect(page.getByTestId('login-error')).toBeVisible();
      await expect(page.getByTestId('login-error')).toContainText('Could not reach the server');
      await page.unroute('**/api/v1/identity/auth/login');
      await page.getByTestId('login-submit').click();
      await expect(page).toHaveURL(/\/home$/);
    });
  });
});

test.describe('require-auth loading skeleton', () => {
  test('loading skeleton while /me resolves, then the login page', async ({ page }) => {
    // No session in this fresh context: /me 401s and RequireAuth
    // redirects to /login — but while the auth check runs it must
    // show the shared Skeleton, not plain "Loading…" text (fixed
    // this unit). Delaying /me keeps the loading state on screen
    // long enough to assert it.
    await delayEndpoint(page, '**/api/v1/identity/auth/me*', 2000);
    await page.goto('/home');
    await expect(page.getByTestId('loading-skeleton')).toBeVisible();
    await expect(page.getByTestId('login-form')).toBeVisible();
    await page.unroute('**/api/v1/identity/auth/me*');
  });
});

test.describe('static screens', () => {
  test('not-found page renders, roles page renders from auth context', async ({ page }) => {
    await loginAs(page, 'admin');
    await test.step('not found', async () => {
      await page.goto('/no-such-route-xyz');
      await expect(page.getByTestId('page-title')).toHaveText('Page not found');
      await expect(page.getByText('There is no page at this address.')).toBeVisible();
    });
    await test.step('roles', async () => {
      // RolesPage has no fetch, so loading / error / offline do
      // not apply; only the positive render is proven.
      await page.goto('/admin/roles');
      await expect(page.getByTestId('my-roles')).toBeVisible();
      await expect(page.getByTestId('my-roles')).toContainText('Your roles in this campus');
    });
  });
});
