import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_NUMBER,
  clickKpi,
  expectNavHidden,
  expectNavVisible,
  expectNoPermission,
  loginAs,
} from './helpers';

// Principal / admin dashboard. admin@smoke.test carries explicit
// permissions for every domain, so all four KPIs land on working
// pages. presetadmin@smoke.test is the same preset WITHOUT explicit
// permissions, so its KPIs land on the guard instead (backend gap 2
// in apps/web/README.md): the test asserts that actual behaviour.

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
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('Active alerts KPI lands on /messages/alerts', async ({ page }) => {
    await clickKpi(page, 'kpi-active-alerts', /\/messages\/alerts$/);
    await expect(page.getByTestId('page-title')).toHaveText('Alerts');
    await expect(page.getByTestId('empty-state')).toBeVisible();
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

test.describe('principal KPIs (preset admin, backend gap 2)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'presetAdmin');
  });

  test('KPIs render, but Fee collected lands on the no-permission guard (gap 2)', async ({ page }) => {
    await clickKpi(page, 'kpi-fee-collected', /\/finance\/invoices$/);
    await expectNoPermission(page);
  });

  test('preset admin SideNav hides Invoices (gap 2) but shows Students', async ({ page }) => {
    await expectNavHidden(page, 'nav-invoices');
    await expectNavHidden(page, 'nav-hostel');
    await expectNavVisible(page, 'nav-students');
    await expectNavVisible(page, 'nav-admissions');
  });

  test('preset admin can open the students list (students.record.manage passes)', async ({ page }) => {
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('students-table')).toContainText('Asha Smoke');
  });
});
