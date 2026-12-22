import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_NUMBER,
  clickKpi,
  expectNavVisible,
  loginAs,
} from './helpers';

// Principal / admin dashboard. admin@smoke.test carries explicit
// permissions for every domain, so all four KPIs land on working
// pages. preset-admin@smoke.test is the same preset WITHOUT explicit
// permissions and opens the same screens.

test.describe('principal KPIs (admin, explicit permissions)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('Attendance today KPI lands on /academics/attendance', async ({ page }) => {
    await clickKpi(page, 'kpi-attendance-today', /\/academics\/attendance$/);
    await expect(page.getByTestId('page-title').first()).toHaveText('Attendance');
  });

  test('Fee collected KPI lands on /finance/invoices with rows', async ({ page }) => {
    await clickKpi(page, 'kpi-fee-collected', /\/finance\/invoices$/);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await expect(page.getByTestId('invoices-table')).toContainText(SEEDED_INVOICE_NUMBER);
  });

  test('Open approvals KPI lands on /people/admissions', async ({ page }) => {
    await clickKpi(page, 'kpi-open-approvals', /\/people\/admissions$/);
    await expect(page.getByTestId('page-title')).toHaveText('Admissions');
    await expect(page.getByTestId('admissions-table')).toBeVisible();
  });

  test('Active alerts KPI lands on /messages/alerts', async ({ page }) => {
    await clickKpi(page, 'kpi-active-alerts', /\/messages\/alerts$/);
    await expect(page.getByTestId('page-title')).toHaveText('Alerts');
    await expect(page.getByTestId('alerts-table')).toBeVisible();
  });

  test('admin SideNav shows every group, including Campus', async ({ page }) => {
    for (const item of [
      'nav-students',
      'nav-invoices',
      'nav-hostel',
      'nav-transport',
      'nav-library',
      'nav-analytics',
      'nav-audit',
    ]) {
      await expectNavVisible(page, item);
    }
  });
});

test.describe('principal KPIs (preset admin)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'presetAdmin');
  });

  test('Fee collected opens the invoices list', async ({ page }) => {
    await clickKpi(page, 'kpi-fee-collected', /\/finance\/invoices$/);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
  });

  test('preset admin sees the same screens without extra permissions', async ({ page }) => {
    for (const item of ['nav-invoices', 'nav-hostel', 'nav-staff', 'nav-students', 'nav-admissions']) await expectNavVisible(page, item);
  });

  test('preset admin can open the students list', async ({ page }) => {
    await page.goto('/students');
    await expect(page.getByTestId('table-row').first()).toBeVisible();
  });
});
