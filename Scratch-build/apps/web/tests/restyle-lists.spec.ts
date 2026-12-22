import { expect, test, type Page } from '@playwright/test';
import {
  PAGE_SIZE,
  SEEDED_STUDENT_NAME,
  SEEDED_INVOICE_NUMBER,
  loginAs,
} from './helpers';

// Live counts, read from the API at test time, in the logged-in
// page's context (the API is cookie-authenticated, so fetch carries
// the session). The shared scratch_web DB legitimately holds rows
// created by other units' verification — U10's wizard applications
// made the old hard-coded Admissions 0 fail — so no count in this
// spec is hard-coded: every expected count comes from the same list
// endpoint (same filter, page_size=1, pagination.total_items) the
// tab or chip itself reads. What stays hard-coded is only the
// seeded fixture's own identity (Aarav Sharma, INV-000001),
// which exists regardless of extra rows.
async function liveCount(
  page: Page,
  endpoint: string,
  query: Record<string, string> = {},
): Promise<number> {
  const params = new URLSearchParams({ ...query, page_size: '1' }).toString();
  return page.evaluate(async (url) => {
    const res = await fetch(url, { credentials: 'include' });
    if (!res.ok) throw new Error(`live count ${url} -> ${res.status}`);
    const body = (await res.json()) as { pagination: { total_items: number } };
    return body.pagination.total_items;
  }, `${endpoint}?${params}`);
}

/** Assert a count tab / chip shows its live API count. The label is
 *  exact (no substring match, so 12 never passes as 2); the count is
 *  formatted the same way the component formats it. Returns the
 *  live count for the caller to reuse against the destination list.
 *  `separator` mirrors how the component joins label and count:
 *  CountTabs renders "Label 1" (space), ChipRail renders "Label1"
 *  (no space), so chip calls pass ''. */
async function expectLiveCount(
  page: Page,
  testId: string,
  label: string,
  endpoint: string,
  query: Record<string, string> = {},
  separator = ' ',
): Promise<number> {
  const live = await liveCount(page, endpoint, query);
  await expect(page.getByTestId(testId)).toHaveText(
    `${label}${separator}${live.toLocaleString('en-IN')}`,
  );
  return live;
}

// Lavender list pages (CHANGES §4.2, restyle-U9): CountTabs,
// ChipRail and the grid/table toggle on every list page, the 480px
// detail drawer, and the Reports masonry grid. Admin carries
// explicit permissions for every domain, so every tab renders.

test.describe('count tabs land on their filtered destination', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('People tabs: Students, Guardians, Admissions with live counts', async ({ page }) => {
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('count-tabs')).toBeVisible();
    // Live counts from the list endpoints, read at test time: the
    // shared DB holds applications created by other units'
    // verification, so the Admissions tab correctly shows a live
    // count instead of the seed's 0. Staff has no count: its
    // endpoint 404s.
    await expectLiveCount(page, 'count-tab-students', 'Students', '/api/v1/students');
    await expectLiveCount(page, 'count-tab-guardians', 'Guardians', '/api/v1/guardians');
    await expectLiveCount(page, 'count-tab-admissions', 'Admissions', '/api/v1/admissions/applications');

    await page.getByTestId('count-tab-guardians').click();
    await expect(page).toHaveURL(/\/people\/guardians$/);
    await expect(page.getByTestId('page-title')).toHaveText('Guardians');
    await expect(page.getByTestId('guardians-table')).toBeVisible();

    await page.getByTestId('count-tab-admissions').click();
    await expect(page).toHaveURL(/\/people\/admissions$/);
    await expect(page.getByTestId('page-title')).toHaveText('Admissions');

    await page.getByTestId('count-tab-students').click();
    await expect(page).toHaveURL(/\/students$/);
    await expect(page.getByTestId('students-table')).toBeVisible();
  });

  test('Finance tabs: Invoices, Payments, Reports with live counts', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await expectLiveCount(page, 'count-tab-invoices', 'Invoices', '/api/v1/finance/invoices');
    await expectLiveCount(page, 'count-tab-payments', 'Payments', '/api/v1/finance/payments');
    await expect(page.getByTestId('count-tab-finance-reports')).toHaveText(/^Reports\s*$/);

    await page.getByTestId('count-tab-payments').click();
    await expect(page).toHaveURL(/\/finance\/payments$/);
    await expect(page.getByTestId('page-title')).toHaveText('Payments');

    await page.getByTestId('count-tab-invoices').click();
    await expect(page).toHaveURL(/\/finance\/invoices$/);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
  });

  test('Academics tabs: Classes, Attendance, Assessments with live counts', async ({ page }) => {
    await page.goto('/academics/classes');
    await expect(page.getByTestId('classes-table')).toBeVisible();
    await expectLiveCount(page, 'count-tab-classes', 'Classes & Sections', '/api/v1/academics/structures');
    await expectLiveCount(page, 'count-tab-attendance', 'Attendance', '/api/v1/attendance/sessions');
    await expectLiveCount(page, 'count-tab-assessments', 'Assessments', '/api/v1/assessment/assessments');

    await page.getByTestId('count-tab-assessments').click();
    await expect(page).toHaveURL(/\/academics\/assessments$/);
    await expect(page.getByTestId('page-title')).toHaveText('Assessments');

    await page.getByTestId('count-tab-results').click();
    await expect(page).toHaveURL(/\/academics\/results$/);
    await expect(page.getByTestId('page-title')).toHaveText('Results');
  });

  test('Campus tabs: Library and Facilities from the Hostel buildings page', async ({ page }) => {
    await page.goto('/campus/hostel/buildings');
    await expect(page.getByTestId('count-tab-hostel-buildings')).toBeVisible();
    await page.getByTestId('count-tab-library').click();
    await expect(page).toHaveURL(/\/campus\/library$/);
    await expect(page.getByTestId('page-title')).toHaveText('Library');
    await page.getByTestId('count-tab-facilities').click();
    await expect(page).toHaveURL(/\/campus\/facilities$/);
    await expect(page.getByTestId('page-title')).toHaveText('Facilities');
  });
});

test.describe('chip rail filters the list', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('Students: Enrolled chip keeps the enrolled students, Withdrawn filters to the withdrawn ones', async ({ page }) => {
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('chip-rail')).toBeVisible();
    const enrolled = await expectLiveCount(page, 'chip-rail-enrolled', 'Enrolled', '/api/v1/students', {
      enrollment_status: 'enrolled',
    }, '');
    const withdrawn = await expectLiveCount(page, 'chip-rail-withdrawn', 'Withdrawn', '/api/v1/students', {
      enrollment_status: 'withdrawn',
    }, '');

    await page.getByTestId('chip-rail-enrolled').click();
    await expect(page).toHaveURL(/enrollment_status=enrolled/);
    await expect(page.getByTestId('table-row')).toHaveCount(Math.min(enrolled, PAGE_SIZE));

    await page.getByTestId('chip-rail-withdrawn').click();
    await expect(page).toHaveURL(/enrollment_status=withdrawn/);
    await expect(page.getByTestId('table-row')).toHaveCount(Math.min(withdrawn, PAGE_SIZE));
    // The empty state only renders when no student is withdrawn;
    // when the live count is non-zero the rows above are the proof.
    if (withdrawn === 0) {
      await expect(page.getByTestId('empty-state')).toBeVisible();
      await expect(page.getByTestId('empty-state')).toContainText('No students yet');
    }

    await page.getByTestId('chip-rail-all').click();
    await expect(page).toHaveURL(/\/students$/);
    await expect(page.getByTestId('table-row')).toHaveCount(Math.min(await liveCount(page, '/api/v1/students'), PAGE_SIZE));
  });

  test('Invoices: Overdue chip shows only the overdue invoices', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    const overdue = await expectLiveCount(page, 'chip-rail-overdue', 'Overdue', '/api/v1/finance/invoices', {
      status: 'overdue',
    }, '');
    await expectLiveCount(page, 'chip-rail-issued', 'Issued', '/api/v1/finance/invoices', { status: 'issued' }, '');

    await page.getByTestId('chip-rail-overdue').click();
    await expect(page).toHaveURL(/\/finance\/invoices\?status=overdue$/);
    await expect(page.getByTestId('table-row')).toHaveCount(Math.min(overdue, PAGE_SIZE));
    await expect(page.getByTestId('table-row').filter({ hasNotText: /overdue/i })).toHaveCount(0);
    await expect(page.getByTestId('invoices-table')).not.toContainText(SEEDED_INVOICE_NUMBER);
  });
});

test.describe('grid/table toggle', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('Students switch to grid cards with 4 health bars, back to table, choice remembered', async ({ page }) => {
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    const total = await liveCount(page, '/api/v1/students');

    await page.getByTestId('view-toggle-grid').click();
    await expect(page.getByTestId('students-table-grid')).toBeVisible();
    await expect(page.getByTestId('students-table')).toHaveCount(0);
    await expect(page.getByTestId('grid-card')).toHaveCount(Math.min(total, PAGE_SIZE));
    await expect(page.getByTestId('grid-card').first()).toContainText(/Grade \d+/);
    // The four health bars: Attendance has a value, Homework and
    // Results have no endpoint and read "Not yet".
    await expect(page.getByTestId('mini-health-bars').first()).toBeVisible();
    await expect(page.getByTestId('mini-health-bars').first()).toContainText('Attendance');
    await expect(page.getByTestId('mini-health-bars').first()).toContainText('Homework');
    await expect(page.getByTestId('mini-health-bars').first()).toContainText('Not yet');

    await page.getByTestId('view-toggle-table').click();
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('grid-card')).toHaveCount(0);

    // The choice is remembered per page across a reload.
    await page.getByTestId('view-toggle-grid').click();
    await expect(page.getByTestId('students-table-grid')).toBeVisible();
    await page.reload();
    await expect(page.getByTestId('students-table-grid')).toBeVisible();
    await expect(page.getByTestId('grid-card')).toHaveCount(Math.min(total, PAGE_SIZE));
  });

  test('Invoices grid cards carry a Paid bar', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    const total = await liveCount(page, '/api/v1/finance/invoices');
    await page.getByTestId('view-toggle-grid').click();
    await expect(page.getByTestId('invoices-grid')).toBeVisible();
    await expect(page.getByTestId('grid-card')).toHaveCount(Math.min(total, PAGE_SIZE));
    await expect(page.getByTestId('grid-card').first()).toContainText(/INV-\d+/);
    await expect(page.getByTestId('mini-health-bars').first()).toContainText('Paid');
  });
});

test.describe('480px detail drawer', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('student row opens the 480px drawer and closes back to the list', async ({ page }) => {
    await page.goto('/students?q=Aarav');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await page.getByTestId('table-row').filter({ hasText: SEEDED_STUDENT_NAME }).getByTestId('row-link').click();
    const drawer = page.getByTestId('detail-drawer');
    await expect(drawer).toBeVisible();
    const box = await drawer.boundingBox();
    expect(box?.width).toBe(480);
    await expect(drawer.getByTestId('student-profile')).toContainText(SEEDED_STUDENT_NAME);
    await expect(page).toHaveURL(/\/students\?q=Aarav$/);

    await page.getByTestId('drawer-close').click();
    await expect(page.getByTestId('detail-drawer')).toHaveCount(0);
    await expect(page.getByTestId('students-table')).toBeVisible();

    // The drawer links to the same detail as a full page.
    await page.getByTestId('table-row').filter({ hasText: SEEDED_STUDENT_NAME }).getByTestId('row-link').click();
    await expect(page.getByTestId('detail-drawer')).toBeVisible();
    await page.getByRole('link', { name: 'Open as a full page' }).click();
    await expect(page).toHaveURL(/\/students\/[0-9a-f-]+$/);
    await expect(page.getByTestId('student-profile')).toContainText(SEEDED_STUDENT_NAME);
  });

  test('student grid card opens the same drawer', async ({ page }) => {
    await page.goto('/students?q=Aarav');
    await page.getByTestId('view-toggle-grid').click();
    await expect(page.getByTestId('grid-card').first()).toBeVisible();
    await page.getByTestId('grid-card').filter({ hasText: SEEDED_STUDENT_NAME }).click();
    await expect(page.getByTestId('detail-drawer')).toBeVisible();
    await expect(page.getByTestId('detail-drawer').getByTestId('student-profile')).toContainText(SEEDED_STUDENT_NAME);
    await page.getByTestId('drawer-close').click();
    await expect(page.getByTestId('students-table-grid')).toBeVisible();
  });

  test('invoice drawer is 480px wide', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER }).getByTestId('row-link').click();
    const drawer = page.getByTestId('invoice-drawer');
    await expect(drawer).toBeVisible();
    const box = await drawer.boundingBox();
    expect(box?.width).toBe(480);
  });
});

test.describe('Reports masonry grid', () => {
  test('Finance reports renders the masonry grid', async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/finance/reports');
    await expect(page.getByTestId('reports-grid')).toBeVisible();
    // The live report count decides which state the grid is in: the
    // empty state when nothing is saved, one card per saved report
    // otherwise. Nothing about the saved-report count is seeded.
    const reports = await liveCount(page, '/api/v1/analytics/reports');
    if (reports === 0) {
      await expect(page.getByTestId('reports-grid')).toContainText('No saved reports yet.');
    } else {
      await expect(page.getByTestId('report-card')).toHaveCount(reports);
    }
    await expect(page.getByTestId('reconciliation')).toContainText('Collected');
  });

  test('Exports grid view renders as a masonry grid', async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/insights/exports');
    await expect(page.getByTestId('count-tabs')).toBeVisible();
    // The live export count decides which state renders: the empty
    // state when nothing is exported, one grid card per export
    // otherwise.
    const exportsCount = await liveCount(page, '/api/v1/analytics/exports');
    if (exportsCount === 0) {
      await expect(page.getByTestId('exports-table')).toHaveCount(0);
      await expect(page.getByTestId('empty-state')).toBeVisible();
      await expect(page.getByTestId('empty-state')).toContainText('No exports');
    } else {
      // An empty list has no view to switch, so no toggle either.
      await page.getByTestId('view-toggle-grid').click();
      await expect(page.getByTestId('grid-card')).toHaveCount(exportsCount);
    }
  });
});
