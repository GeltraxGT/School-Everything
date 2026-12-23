import { expect, test } from '@playwright/test';
import { clickKpi, expectNavHidden, expectNavVisible, expectNoPermission, loginAs } from './helpers';

// Warden dashboard: figures of the warden's own hostels, and only the
// screens a warden works with.
test.describe('warden dashboard', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'warden');
  });

  test('every KPI opens a screen the warden may use', async ({ page }) => {
    for (const [kpi, url] of [
      ['kpi-occupancy', /\/campus\/hostel\/beds$/],
      ['kpi-outpass-pending', /\/campus\/hostel\/gate$/],
      ['kpi-night-roll', /\/campus\/hostel\/roll-call$/],
      ['kpi-complaints', /\/campus\/hostel$/],
    ] as const) {
      await page.goto('/home');
      await clickKpi(page, kpi, url);
      await expect(page.getByTestId('no-permission')).toHaveCount(0);
    }
  });

  test('the menu holds hostel work only, and other pages refuse', async ({ page }) => {
    for (const item of ['nav-dashboard', 'nav-students', 'nav-hostel', 'nav-hostel-beds', 'nav-hostel-roll', 'nav-hostel-gate']) await expectNavVisible(page, item);
    for (const item of ['nav-hostel-buildings', 'nav-staff', 'nav-guardians', 'nav-admissions', 'nav-attendance', 'nav-results', 'nav-invoices', 'nav-transport', 'nav-library', 'nav-facilities', 'nav-notification-rules']) await expectNavHidden(page, item);
    await page.goto('/academics/results');
    await expectNoPermission(page);
  });
});
