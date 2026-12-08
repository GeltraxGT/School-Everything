import { expect, test } from '@playwright/test';
import { clickKpi, expectNavHidden, expectNavVisible, loginAs } from './helpers';

// Teacher dashboard (brief section 5.3, fix-up item 4). The
// dashboard no longer calls the academic analytics dashboard,
// which 403s for teachers (no analytics.dashboard.read), so the
// page renders its KPI row instead of a generic error state. Each
// KPI is sourced only from endpoints the teacher preset can read.
// My classes today reads the timetable list, which accepts either
// academics.timetable.manage or academics.structure.read (gap 3
// fixed), so the teacher preset reads it and the tile shows the
// live count, not a dash.

test.describe('teacher dashboard (fixed: KPI row, timetable, heatmap)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'teacher');
  });

  test('dashboard renders the KPI row with all four KPIs', async ({ page }) => {
    await expect(page.getByTestId('kpi-row')).toBeVisible();
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('My classes today');
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('0');
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('Timetable for today');
    await expect(page.getByTestId('kpi-my-classes-today')).not.toContainText('academics.timetable.manage');
    await expect(page.getByTestId('kpi-attendance-unmarked')).toContainText('Attendance unmarked');
    await expect(page.getByTestId('kpi-attendance-unmarked')).toContainText('0');
    await expect(page.getByTestId('kpi-marks-due')).toContainText('Marks due');
    await expect(page.getByTestId('kpi-marks-due')).toContainText('0');
    await expect(page.getByTestId('kpi-messages')).toContainText('Messages');
    await expect(page.getByTestId('kpi-messages')).toContainText('0');
    await expect(page.getByTestId('error-state')).toHaveCount(0);
  });

  test('My classes today drills down to the rendered timetable page (gap 3 fixed)', async ({ page }) => {
    await clickKpi(page, 'kpi-my-classes-today', /\/academics\/timetable$/);
    await expect(page.getByTestId('no-permission')).toHaveCount(0);
    await expect(page.getByTestId('page-title').first()).toHaveText('Timetable');
    await expect(page.getByTestId('empty-state')).toBeVisible();
    await expect(page.getByTestId('empty-state')).toContainText('No timetable slots');
  });

  test('Attendance unmarked drills down to /academics/attendance', async ({ page }) => {
    await clickKpi(page, 'kpi-attendance-unmarked', /\/academics\/attendance$/);
    await expect(page.getByTestId('page-title').first()).toHaveText('Attendance');
    // Sessions are seeded (see tests/seed-smoke-data.mjs), so the
    // drill-down renders the sessions table, not the empty state:
    // one closed session and one scheduled session.
    await expect(page.getByTestId('attendance-table')).toBeVisible();
    await expect(page.getByTestId('attendance-table').getByTestId('table-row')).toHaveCount(2);
    await expect(page.getByTestId('attendance-table')).toContainText('closed');
    await expect(page.getByTestId('attendance-table')).toContainText('scheduled');
    await expect(page.getByTestId('empty-state')).toHaveCount(0);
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

  test('today timetable section shows the live empty state (gap 3 fixed)', async ({ page }) => {
    await expect(page.getByTestId('today-timetable')).toBeVisible();
    await expect(page.getByTestId('today-timetable')).toContainText("Today's timetable");
    await expect(page.getByTestId('today-timetable')).toContainText('No classes scheduled for today.');
    await expect(page.getByTestId('today-timetable')).not.toContainText('academics.timetable.manage');
    await expect(page.getByTestId('timetable-retry')).toHaveCount(0);
  });

  test('class attendance heatmap section is present', async ({ page }) => {
    await expect(page.getByTestId('attendance-heatmap')).toBeVisible();
    await expect(page.getByTestId('attendance-heatmap')).toContainText('Class attendance heatmap');
    // Sessions are seeded (see tests/seed-smoke-data.mjs), so the
    // heatmap renders its table, not the empty state: the Grade 8
    // row has one "Marked" cell (yesterday's session, closed
    // through the HTTP close endpoint) and one "Not marked" cell
    // (the day before, left scheduled). The cell text is matched
    // exactly: "Not marked" contains "Marked" as a substring, so
    // the Marked count uses an anchored match.
    await expect(page.getByTestId('attendance-heatmap').getByTestId('empty-state')).toHaveCount(0);
    const grade8Row = page.getByTestId('attendance-heatmap').locator('tr', { hasText: 'Grade 8' });
    await expect(grade8Row).toBeVisible();
    await expect(grade8Row.locator('td', { hasText: /^Marked$/ })).toHaveCount(1);
    await expect(grade8Row.locator('td', { hasText: /^Not marked$/ })).toHaveCount(1);
  });

  test('teacher SideNav shows Timetable (gap 3 fixed) and hides Campus (gap 1)', async ({ page }) => {
    await expectNavVisible(page, 'nav-timetable');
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
