import { expect, test } from '@playwright/test';
import { clickKpi, expectNavHidden, expectNoPermission, loginAs } from './helpers';

// Warden dashboard. Backend gap 1: no preset grants any hostel.*
// permission, so the hostel analytics dashboard 403s for the
// warden. The dashboard degrades to dashes with the reason named
// instead of failing, so all four KPI tiles DO render, and every
// one of them points at /campus/hostel, which the route guard then
// refuses with the no-permission state.

test.describe('warden KPIs (gap 1: no hostel.* permission on any preset)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'warden');
  });

  test('Occupancy KPI lands on /campus/hostel, refused by the guard (gap 1)', async ({ page }) => {
    await clickKpi(page, 'kpi-occupancy', /\/campus\/hostel$/);
    await expectNoPermission(page);
  });

  test('Out-passes active KPI lands on /campus/hostel, refused by the guard (gap 1)', async ({ page }) => {
    await clickKpi(page, 'kpi-outpass-pending', /\/campus\/hostel$/);
    await expectNoPermission(page);
  });

  test('Night roll KPI lands on /campus/hostel, refused by the guard (gap 1)', async ({ page }) => {
    await clickKpi(page, 'kpi-night-roll', /\/campus\/hostel$/);
    await expectNoPermission(page);
  });

  test('Open complaints KPI lands on /campus/hostel, refused by the guard (gap 1)', async ({ page }) => {
    await clickKpi(page, 'kpi-complaints', /\/campus\/hostel$/);
    await expectNoPermission(page);
  });

  test('warden dashboard degrades to dashes and names the missing permission', async ({ page }) => {
    await expect(page.getByTestId('kpi-occupancy')).toContainText('—');
    await expect(page.getByTestId('kpi-occupancy')).toContainText('No hostel permission on your role');
  });

  test('warden SideNav hides the whole Campus group (gap 1)', async ({ page }) => {
    await expectNavHidden(page, 'nav-hostel');
    await expectNavHidden(page, 'nav-transport');
    await expectNavHidden(page, 'nav-library');
    await expectNavHidden(page, 'nav-facilities');
  });
});
