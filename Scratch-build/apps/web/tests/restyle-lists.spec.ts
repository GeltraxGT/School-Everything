import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_NUMBER,
  SEEDED_OVERDUE_INVOICE_NUMBER,
  loginAs,
} from './helpers';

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
    // Live counts from the list endpoints: 2 students, 1 guardian,
    // 0 applications. Staff has no count: its endpoint 404s.
    await expect(page.getByTestId('count-tab-students')).toContainText('2');
    await expect(page.getByTestId('count-tab-guardians')).toContainText('1');
    await expect(page.getByTestId('count-tab-admissions')).toContainText('0');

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

  test('Finance tabs: Invoices 2, Payments 0, Reports 0', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await expect(page.getByTestId('count-tab-invoices')).toContainText('2');
    await expect(page.getByTestId('count-tab-payments')).toContainText('0');
    await expect(page.getByTestId('count-tab-finance-reports')).toContainText('0');

    await page.getByTestId('count-tab-payments').click();
    await expect(page).toHaveURL(/\/finance\/payments$/);
    await expect(page.getByTestId('page-title')).toHaveText('Payments');

    await page.getByTestId('count-tab-invoices').click();
    await expect(page).toHaveURL(/\/finance\/invoices$/);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
  });

  test('Academics tabs: Classes 1, Attendance 2, Assessments 3', async ({ page }) => {
    await page.goto('/academics/classes');
    await expect(page.getByTestId('classes-table')).toBeVisible();
    await expect(page.getByTestId('count-tab-classes')).toContainText('1');
    await expect(page.getByTestId('count-tab-attendance')).toContainText('2');
    await expect(page.getByTestId('count-tab-assessments')).toContainText('3');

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

  test('Students: Enrolled chip keeps both students, Withdrawn empties the list', async ({ page }) => {
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('chip-rail')).toBeVisible();
    await expect(page.getByTestId('chip-rail-enrolled')).toContainText('2');

    await page.getByTestId('chip-rail-enrolled').click();
    await expect(page).toHaveURL(/enrollment_status=enrolled/);
    await expect(page.getByTestId('table-row')).toHaveCount(2);

    await page.getByTestId('chip-rail-withdrawn').click();
    await expect(page).toHaveURL(/enrollment_status=withdrawn/);
    await expect(page.getByTestId('empty-state')).toBeVisible();
    await expect(page.getByTestId('empty-state')).toContainText('No students yet');

    await page.getByTestId('chip-rail-all').click();
    await expect(page).toHaveURL(/\/students$/);
    await expect(page.getByTestId('table-row')).toHaveCount(2);
  });

  test('Invoices: Overdue chip shows only the overdue invoice', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await expect(page.getByTestId('chip-rail-overdue')).toContainText('1');
    await expect(page.getByTestId('chip-rail-issued')).toContainText('1');

    await page.getByTestId('chip-rail-overdue').click();
    await expect(page).toHaveURL(/\/finance\/invoices\?status=overdue$/);
    await expect(page.getByTestId('table-row')).toHaveCount(1);
    await expect(page.getByTestId('invoices-table')).toContainText(SEEDED_OVERDUE_INVOICE_NUMBER);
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

    await page.getByTestId('view-toggle-grid').click();
    await expect(page.getByTestId('students-table-grid')).toBeVisible();
    await expect(page.getByTestId('students-table')).toHaveCount(0);
    await expect(page.getByTestId('grid-card')).toHaveCount(2);
    await expect(page.getByTestId('grid-card').first()).toContainText('Asha Smoke');
    await expect(page.getByTestId('grid-card').first()).toContainText('Grade 8');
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
    await expect(page.getByTestId('grid-card')).toHaveCount(2);
  });

  test('Invoices grid cards carry a Paid bar', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await page.getByTestId('view-toggle-grid').click();
    await expect(page.getByTestId('invoices-grid')).toBeVisible();
    await expect(page.getByTestId('grid-card')).toHaveCount(2);
    await expect(page.getByTestId('grid-card').first()).toContainText(SEEDED_OVERDUE_INVOICE_NUMBER);
    await expect(page.getByTestId('mini-health-bars').first()).toContainText('Paid');
  });
});

test.describe('480px detail drawer', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('student row opens the 480px drawer and closes back to the list', async ({ page }) => {
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await page.getByTestId('table-row').filter({ hasText: 'Asha Smoke' }).getByTestId('row-link').click();
    const drawer = page.getByTestId('detail-drawer');
    await expect(drawer).toBeVisible();
    const box = await drawer.boundingBox();
    expect(box?.width).toBe(480);
    await expect(drawer.getByTestId('student-profile')).toContainText('Asha Smoke');
    await expect(page).toHaveURL(/\/students$/);

    await page.getByTestId('drawer-close').click();
    await expect(page.getByTestId('detail-drawer')).toHaveCount(0);
    await expect(page.getByTestId('students-table')).toBeVisible();

    // The drawer links to the same detail as a full page.
    await page.getByTestId('table-row').filter({ hasText: 'Asha Smoke' }).getByTestId('row-link').click();
    await expect(page.getByTestId('detail-drawer')).toBeVisible();
    await page.getByRole('link', { name: 'Open as a full page' }).click();
    await expect(page).toHaveURL(/\/students\/[0-9a-f-]+$/);
    await expect(page.getByTestId('student-profile')).toContainText('Asha Smoke');
  });

  test('student grid card opens the same drawer', async ({ page }) => {
    await page.goto('/students');
    await page.getByTestId('view-toggle-grid').click();
    await expect(page.getByTestId('grid-card').first()).toBeVisible();
    await page.getByTestId('grid-card').filter({ hasText: 'Asha Smoke' }).click();
    await expect(page.getByTestId('detail-drawer')).toBeVisible();
    await expect(page.getByTestId('detail-drawer').getByTestId('student-profile')).toContainText('Asha Smoke');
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
    // No saved reports are seeded, so the live state is the empty
    // state inside the masonry grid.
    await expect(page.getByTestId('reports-grid')).toContainText('No saved reports yet.');
    await expect(page.getByTestId('reconciliation')).toContainText('Collected');
  });

  test('Exports grid view renders as a masonry grid', async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/insights/exports');
    await expect(page.getByTestId('count-tabs')).toBeVisible();
    await page.getByTestId('view-toggle-grid').click();
    // No exports are seeded, so the live state is the empty state
    // rather than masonry items; the toggle itself must switch.
    await expect(page.getByTestId('exports-table')).toHaveCount(0);
    await expect(page.getByTestId('empty-state')).toBeVisible();
    await expect(page.getByTestId('empty-state')).toContainText('No exports');
  });
});
