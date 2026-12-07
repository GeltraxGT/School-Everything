import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_NUMBER,
  SEEDED_STUDENT_ID,
  clickKpi,
  expectNavHidden,
  expectNavVisible,
  expectNoPermission,
  loginAs,
} from './helpers';

// Parent / family dashboard, scoped to the signed-in parent's own
// children (Asha Smoke, linked via the guardian relationship). A
// parent never sees school-wide figures: the dashboard shows no
// school-wide totals, and the students list returns only the
// linked child.
//
// The Timetable KPI points at /academics/timetable, which the
// guard refuses for parents (same root cause as gap 3: the route
// requires academics.timetable.manage, which no family role
// holds). That is asserted as live behaviour, not skipped.

test.describe('parent KPIs (family scope)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'parent');
  });

  test('Attendance KPI lands on /academics/attendance?student_id=<own child>', async ({ page }) => {
    await clickKpi(page, 'kpi-my-attendance', new RegExp(`/academics/attendance\\?student_id=${SEEDED_STUDENT_ID}$`));
    await expect(page.getByTestId('attendance-summary')).toBeVisible();
    await expect(page.getByTestId('attendance-summary')).toContainText('Student profile');
  });

  test('Fees KPI lands on /finance/invoices?student_id=<own child> with the child invoices', async ({ page }) => {
    await clickKpi(page, 'kpi-my-fees', new RegExp(`/finance/invoices\\?student_id=${SEEDED_STUDENT_ID}$`));
    await expect(page.getByText('Filtered: one student.')).toBeVisible();
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await expect(page.getByTestId('invoices-table')).toContainText(SEEDED_INVOICE_NUMBER);
  });

  test('Timetable KPI lands on /academics/timetable, refused by the guard (gap 3 root cause)', async ({ page }) => {
    await clickKpi(page, 'kpi-my-timetable', /\/academics\/timetable$/);
    await expectNoPermission(page);
  });

  test('Messages KPI lands on /messages', async ({ page }) => {
    await clickKpi(page, 'kpi-my-messages', /\/messages$/);
    await expect(page.getByTestId('page-title')).toHaveText('Conversations');
  });

  test('parent never sees school-wide figures or other families', async ({ page }) => {
    await expect(page.locator('body')).not.toContainText('School-wide totals are hidden');
    await expect(page.locator('body')).not.toContainText('School-wide totals');
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('students-table')).toContainText('Asha Smoke');
    await expect(page.getByTestId('table-row')).toHaveCount(1);
  });

  test('parent SideNav shows only family items', async ({ page }) => {
    await expectNavVisible(page, 'nav-students');
    await expectNavVisible(page, 'nav-invoices');
    await expectNavVisible(page, 'nav-messages');
    await expectNavHidden(page, 'nav-hostel');
    await expectNavHidden(page, 'nav-timetable');
    await expectNavHidden(page, 'nav-audit');
    await expectNavHidden(page, 'nav-roles');
  });
});
