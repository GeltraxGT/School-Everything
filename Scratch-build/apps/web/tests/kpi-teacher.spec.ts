import { expect, test } from '@playwright/test';
import { expectNavHidden, expectNoPermission, loginAs } from './helpers';

// Teacher dashboard. NEW BACKEND GAP (gap 10, found by these
// tests): the teacher dashboard calls the academic analytics
// dashboard, which 403s for teachers because the teacher preset
// holds no analytics.dashboard.read (the same missing permission
// as gap 4, but here it hard-fails the whole dashboard instead of
// being routed around as the accountant dashboard was). The KPI
// tiles therefore never render. This spec asserts that actual
// behaviour, then proves each KPI destination directly, so the
// drill-downs are still verified end to end.
//
// Gap 3 also applies: the timetable KPI destination 403s for
// teachers because ListSlots requires academics.timetable.manage.

test.describe('teacher KPIs (gap 10: dashboard hard-fails on analytics.dashboard.read)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'teacher');
  });

  test('dashboard shows the error state with no KPI row (gap 10)', async ({ page }) => {
    // The error state shows the generic 403 text, not the missing
    // permission name: the UI does not name analytics.dashboard.read.
    // The gap is named in this test title and in tests/README.md.
    await expect(page.getByTestId('error-state')).toBeVisible();
    await expect(page.getByTestId('error-state')).toContainText('You do not have permission to see this');
    await expect(page.getByTestId('kpi-row')).toHaveCount(0);
  });

  test('My classes today destination /academics/timetable shows no-permission (gap 3)', async ({ page }) => {
    await page.goto('/academics/timetable');
    await expect(page).toHaveURL(/\/academics\/timetable$/);
    await expectNoPermission(page);
  });

  test('Attendance unmarked destination /academics/attendance loads', async ({ page }) => {
    await page.goto('/academics/attendance');
    await expect(page.getByTestId('page-title').first()).toHaveText('Attendance');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('Marks due destination /academics/assessments loads', async ({ page }) => {
    await page.goto('/academics/assessments');
    await expect(page.getByTestId('page-title')).toHaveText('Assessments');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('Messages destination /messages loads', async ({ page }) => {
    await page.goto('/messages');
    await expect(page.getByTestId('page-title')).toHaveText('Conversations');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('teacher SideNav hides Timetable (gap 3) and Campus (gap 1)', async ({ page }) => {
    await expectNavHidden(page, 'nav-timetable');
    await expectNavHidden(page, 'nav-hostel');
    await expectNavHidden(page, 'nav-invoices');
  });
});
