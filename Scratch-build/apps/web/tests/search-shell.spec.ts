// Search-first shell proof (restyle-U6, CHANGES §4.1-4.3).
//
// The letter sidebar is replaced by logo + SearchScope + Explore
// mega menu + bell + avatar + context-aware "+ New". Every test
// logs in through the UI as the admin smoke user, exactly as a
// user does; no mocks except the one attendance-dashboard
// interception that proves the zero-session KPI wording, where the
// live seed always has sessions.
import { expect, test } from '@playwright/test';
import { SEEDED_STUDENT_NAME, clickKpi, expectNavHidden, expectNavVisible, loginAs, openExploreMenu } from './helpers';

test.describe('search-first shell', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('SearchScope renders with scope dropdown, input and ⌘K hint', async ({ page }) => {
    await expect(page.getByTestId('search-scope')).toBeVisible();
    await expect(page.getByTestId('search-scope-select')).toBeVisible();
    await expect(page.getByTestId('search-scope-input')).toBeVisible();
    await expect(page.getByTestId('search-scope')).toContainText('⌘K');
    await expect(page.getByTestId('sidenav')).toHaveCount(0);
  });

  test('search submits to the scoped list', async ({ page }) => {
    await page.getByTestId('search-scope-input').fill('Aarav');
    await page.getByTestId('search-scope-submit').click();
    await expect(page).toHaveURL(/\/students\?q=Aarav$/);
    await expect(page.getByTestId('students-table')).toContainText(SEEDED_STUDENT_NAME);
  });

  test('search reaches every page, by full name or invoice number', async ({ page }) => {
    // The student is past the first 20 rows of both lists.
    await page.goto('/students?q=Aarav%20Sharma');
    await expect(page.getByTestId('table-row')).toHaveCount(1);
    await page.goto('/finance/invoices?q=Aarav%20Sharma');
    await expect(page.getByTestId('table-row')).toHaveCount(3);
    await page.goto('/finance/invoices?q=INV-000001');
    await expect(page.getByTestId('table-row')).toHaveCount(1);
    await expect(page.getByTestId('table-row')).toContainText(SEEDED_STUDENT_NAME);
  });

  test('the invoice list has more than one page', async ({ page }) => {
    await page.goto('/finance/invoices');
    const first = await page.getByTestId('row-link').first().innerText();
    await page.getByRole('button', { name: 'Next', exact: true }).click();
    await expect(page.getByText(/^Page 2 of/)).toBeVisible();
    await expect(page.getByTestId('row-link').first()).not.toHaveText(first);
  });

  test('Explore mega menu opens with the nav groups and descriptions', async ({ page }) => {
    await page.getByTestId('explore-menu-button').click();
    const menu = page.getByTestId('explore-menu');
    await expect(menu).toBeVisible();
    for (const group of ['People', 'Academics', 'Finance', 'Campus', 'Communication', 'Insights', 'Admin']) {
      await expect(menu).toContainText(group);
    }
    await expectNavVisible(page, 'nav-students');
    await expectNavVisible(page, 'nav-invoices');
    await expectNavVisible(page, 'nav-hostel');
    await expectNavVisible(page, 'nav-analytics');
    await expect(menu).toContainText('Bills, due and overdue');
    await page.getByTestId('nav-invoices').click();
    await expect(page).toHaveURL(/\/finance\/invoices$/);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
  });

  test('Explore hides what the role cannot access (parent)', async ({ page }) => {
    await page.getByTestId('account-menu-button').click();
    await page.getByTestId('sign-out').click();
    await expect(page).toHaveURL(/\/login$/);
    await loginAs(page, 'parent');
    await openExploreMenu(page);
    await expectNavVisible(page, 'nav-students');
    await expectNavHidden(page, 'nav-hostel');
    await expectNavHidden(page, 'nav-audit');
  });

  test('⌘K opens the command palette and Enter navigates', async ({ page }) => {
    await page.keyboard.press('Control+k');
    await expect(page.getByTestId('command-palette')).toBeVisible();
    await page.getByTestId('command-palette-input').fill('Invoices');
    await expect(page.getByTestId('palette-nav-invoices')).toBeVisible();
    await page.keyboard.press('Enter');
    await expect(page).toHaveURL(/\/finance\/invoices$/);
  });

  test('"+ New" is context-aware', async ({ page }) => {
    await expect(page.getByTestId('new-action')).toContainText('New student');
    await page.getByTestId('new-action').click();
    await expect(page).toHaveURL(/\/people\/admissions$/);
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('new-action')).toContainText('New invoice');
    await page.getByTestId('new-action').click();
    await expect(page).toHaveURL(/\/finance\/invoices$/);
  });

  test('dashboard loads for the admin smoke user with hero and KPI row', async ({ page }) => {
    await expect(page.getByTestId('page-title')).toContainText('Good day');
    await expect(page.getByTestId('dashboard-hero')).toBeVisible();
    await expect(page.getByTestId('dashboard-hero')).toContainText('overdue');
    await expect(page.getByTestId('kpi-row')).toBeVisible();
    await expect(page.getByTestId('chart-attendance')).toBeVisible();
    await expect(page.getByTestId('chart-collection')).toBeVisible();
    await expect(page.getByTestId('alert-queue')).toBeVisible();
    await expect(page.getByTestId('recent-audit')).toBeVisible();
  });

  test('KPI cards deep-link to their filtered destinations', async ({ page }) => {
    await clickKpi(page, 'kpi-fee-collected', /\/finance\/invoices$/);
    await page.goto('/home');
    await clickKpi(page, 'kpi-attendance-today', /\/academics\/attendance$/);
    await page.goto('/home');
    await clickKpi(page, 'kpi-open-approvals', /\/people\/admissions$/);
  });

  test('footer never renders "undefined" (CHANGES §4.3 item 2)', async ({ page }) => {
    await expect(page.locator('body')).not.toContainText('undefined ·');
  });

  test('zero sessions reads "Not marked yet", not 0.0% (CHANGES §4.3 item 4)', async ({ page }) => {
    await page.route('**/api/v1/analytics/dashboard/attendance*', (route) =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          as_of: '2026-12-09T00:00:00Z',
          attendance_rate: 0,
          present: 0,
          absent: 0,
          late: 0,
          sessions: 0,
          escalated_absences: 0,
          tenant_id: 'seed',
        }),
      }),
    );
    await page.goto('/home');
    await expect(page.getByTestId('kpi-attendance-today')).toContainText('Not marked yet');
    await expect(page.getByTestId('kpi-attendance-today')).not.toContainText('0.0%');
  });

  test('expired session + hard reload refreshes exactly once and renders (CHANGES §4.3 item 3)', async ({ page, context }) => {
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await page.waitForLoadState('networkidle'); // or this page's own requests refresh too
    const cookies = await context.cookies();
    const sessionCookie = cookies.find((c) => c.name.includes('session'));
    expect(sessionCookie).toBeDefined();
    let refreshPosts = 0;
    // Successful ones: a refresh the login limit turned away is retried.
    page.on('response', (r) => {
      if (r.ok() && r.url().includes('/identity/auth/refresh')) refreshPosts += 1;
    });
    await context.clearCookies({ name: sessionCookie!.name });
    await page.reload();
    await expect(page.getByTestId('invoices-table')).toBeVisible({ timeout: 20000 });
    expect(refreshPosts).toBe(1);
  });
});

test.describe('search-first shell below 1024px', () => {
  test('search collapses to an icon and Explore becomes a full-screen sheet', async ({ page }) => {
    await page.setViewportSize({ width: 800, height: 900 });
    await loginAs(page, 'admin');
    await expect(page.getByTestId('search-icon-button')).toBeVisible();
    await expect(page.getByTestId('search-scope')).toHaveCount(0);
    await page.getByTestId('explore-menu-button').click();
    const sheet = page.getByTestId('explore-sheet');
    await expect(sheet).toBeVisible();
    await expect(sheet).toContainText('Finance');
    await page.getByTestId('nav-invoices').click();
    await expect(page).toHaveURL(/\/finance\/invoices$/);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
  });
});
