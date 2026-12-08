import { expect, test } from '@playwright/test';
import { clickKpi, expectNavHidden, expectNoPermission, loginAs } from './helpers';

// Teacher dashboard (brief section 5.3, fix-up item 4). The
// dashboard no longer calls the academic analytics dashboard,
// which 403s for teachers (no analytics.dashboard.read), so the
// page renders its KPI row instead of a generic error state. Each
// KPI is sourced only from endpoints the teacher preset can read,
// except My classes today: the timetable list still 403s (gap 3,
// academics.timetable.manage), so that tile shows a dash naming
// the missing permission, the WardenDashboard pattern.

test.describe('teacher dashboard (fixed: KPI row, timetable, heatmap)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'teacher');
  });

  test('dashboard renders the KPI row with all four KPIs', async ({ page }) => {
    await expect(page.getByTestId('kpi-row')).toBeVisible();
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('My classes today');
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('—');
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('academics.timetable.manage');
    await expect(page.getByTestId('kpi-attendance-unmarked')).toContainText('Attendance unmarked');
    await expect(page.getByTestId('kpi-attendance-unmarked')).toContainText('0');
    await expect(page.getByTestId('kpi-marks-due')).toContainText('Marks due');
    await expect(page.getByTestId('kpi-marks-due')).toContainText('0');
    await expect(page.getByTestId('kpi-messages')).toContainText('Messages');
    await expect(page.getByTestId('kpi-messages')).toContainText('0');
    await expect(page.getByTestId('error-state')).toHaveCount(0);
  });

  test('My classes today drills down to the timetable (gap 3: guard refuses it)', async ({ page }) => {
    await clickKpi(page, 'kpi-my-classes-today', /\/academics\/timetable$/);
    await expectNoPermission(page);
  });

  test('Attendance unmarked drills down to /academics/attendance', async ({ page }) => {
    await clickKpi(page, 'kpi-attendance-unmarked', /\/academics\/attendance$/);
    await expect(page.getByTestId('page-title').first()).toHaveText('Attendance');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('Marks due drills down to the filtered assessments list', async ({ page }) => {
    await clickKpi(page, 'kpi-marks-due', /\/academics\/assessments\?status=marks_open$/);
    await expect(page.getByTestId('page-title')).toHaveText('Assessments');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('Messages drills down to /messages', async ({ page }) => {
    await clickKpi(page, 'kpi-messages', /\/messages$/);
    await expect(page.getByTestId('page-title')).toHaveText('Conversations');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('today timetable section names the missing permission with retry and reference', async ({ page }) => {
    await expect(page.getByTestId('today-timetable')).toBeVisible();
    await expect(page.getByTestId('today-timetable')).toContainText('academics.timetable.manage');
    await expect(page.getByTestId('timetable-retry')).toBeVisible();
    await expect(page.getByTestId('today-timetable')).toContainText('Reference:');
  });

  test('class attendance heatmap section is present', async ({ page }) => {
    await expect(page.getByTestId('attendance-heatmap')).toBeVisible();
    await expect(page.getByTestId('attendance-heatmap')).toContainText('Class attendance heatmap');
    // No sessions exist in the seeded data, so the heatmap shows
    // the shared empty state with its next action, not a table of
    // fabricated figures.
    await expect(page.getByTestId('attendance-heatmap').getByTestId('empty-state')).toBeVisible();
    await expect(page.getByTestId('attendance-heatmap').getByTestId('empty-state')).toContainText('No attendance sessions yet');
  });

  test('teacher SideNav hides Timetable (gap 3) and Campus (gap 1)', async ({ page }) => {
    await expectNavHidden(page, 'nav-timetable');
    await expectNavHidden(page, 'nav-hostel');
    await expectNavHidden(page, 'nav-invoices');
  });
});

test.describe('teacher dashboard screen states (brief section 7)', () => {
  test('loading shows the skeleton while a KPI source is slow', async ({ page }) => {
    await loginAs(page, 'teacher');
    await expect(page.getByTestId('kpi-row')).toBeVisible();
    await page.route('**/api/v1/attendance/sessions*', async (route) => {
      await new Promise((r) => setTimeout(r, 2000));
      await route.continue();
    });
    await page.reload();
    await expect(page.getByTestId('loading-skeleton')).toBeVisible();
    await expect(page.getByTestId('kpi-row')).toBeVisible();
  });

  test('a failed KPI load shows the error state with retry and recovers', async ({ page }) => {
    await loginAs(page, 'teacher');
    await expect(page.getByTestId('kpi-row')).toBeVisible();
    // Fail every assessments call (including the query client's
    // one retry) until the test flips the flag, so the error state
    // is actually reached before the retry recovers it.
    let failAssessments = true;
    await page.route('**/api/v1/assessment/assessments*', async (route) => {
      if (failAssessments) {
        await route.fulfill({
          status: 500,
          contentType: 'application/json',
          body: JSON.stringify({ error: { code: 'platform.http_500', message: 'Simulated failure.' } }),
        });
      } else {
        await route.continue();
      }
    });
    await page.reload();
    await expect(page.getByTestId('error-state')).toBeVisible();
    await expect(page.getByTestId('error-state')).toContainText('Simulated failure.');
    await expect(page.getByTestId('error-retry')).toBeVisible();
    failAssessments = false;
    await page.getByTestId('error-retry').click();
    await expect(page.getByTestId('kpi-row')).toBeVisible();
  });

  test('API offline shows the error state with retry and recovers', async ({ page }) => {
    await loginAs(page, 'teacher');
    await expect(page.getByTestId('kpi-row')).toBeVisible();
    // Aborting the dashboard's data calls simulates the backend
    // being unreachable while the app itself still loads from Vite.
    // Auth is left alone: aborting /me would bounce the app to
    // the login screen instead of the dashboard error state.
    const dataPatterns = [
      '**/api/v1/attendance/**',
      '**/api/v1/assessment/**',
      '**/api/v1/notifications/**',
      '**/api/v1/timetable*',
      '**/api/v1/academics/**',
    ];
    for (const pattern of dataPatterns) {
      await page.route(pattern, (route) => route.abort('failed'));
    }
    await page.reload();
    await expect(page.getByTestId('error-state')).toBeVisible();
    await expect(page.getByTestId('error-state')).toContainText('Could not reach the server');
    await expect(page.getByTestId('error-retry')).toBeVisible();
    for (const pattern of dataPatterns) {
      await page.unroute(pattern);
    }
    await page.getByTestId('error-retry').click();
    await expect(page.getByTestId('kpi-row')).toBeVisible();
  });
});
