import { expect, test } from '@playwright/test';
import { loginAs } from './helpers';

// Weak and broken internet: nobody is signed out by it, nothing is
// saved twice, and the app says what is going on.

test('internet drops: the app says so, refuses to save, and recovers by itself', async ({ page, context }) => {
  await loginAs(page, 'warden');
  const fix = page.getByRole('button', { name: 'Mark fixed' }).first();
  await expect(fix).toBeVisible();
  const before = await page.getByRole('button', { name: 'Mark fixed' }).count();

  await context.setOffline(true);
  await expect(page.getByTestId('offline-note')).toBeVisible();
  await fix.click();
  await expect(page.getByText('Could not reach the server').first()).toBeVisible();
  await expect(page.getByRole('button', { name: 'Mark fixed' })).toHaveCount(before);

  await context.setOffline(false);
  await expect(page.getByTestId('offline-note')).toHaveCount(0);

  // Reloading while the server cannot answer must not look like signing out.
  await page.route('**/api/v1/identity/auth/me', (r) => r.abort('failed'));
  await page.goto('/home');
  await expect(page.getByTestId('unreachable')).toBeVisible();
  await page.unroute('**/api/v1/identity/auth/me');
  await page.getByRole('button', { name: 'Try now' }).click();
  await expect(page.getByTestId('page-title')).toBeVisible();

  // One lost request while loading a page is retried without a word.
  let dropped = 0;
  await page.route('**/api/v1/hostel/gate-movements*', (r) => (dropped++ === 0 ? r.abort('failed') : r.continue()));
  await page.getByRole('button', { name: /Explore/ }).click();
  await page.getByTestId('nav-hostel-gate').click();
  await expect.poll(() => dropped).toBeGreaterThan(1);
  await expect(page.getByTestId('error-state')).toHaveCount(0);
  expect(dropped).toBeGreaterThan(1);

  // A save whose answer is lost is sent once, never repeated.
  let sent = 0;
  await page.route('**/api/v1/hostel/roll-calls', (r) => {
    if (r.request().method() !== 'POST') return r.continue();
    sent += 1;
    return r.abort('failed');
  });
  await page.getByRole('button', { name: /Explore/ }).click();
  await page.getByTestId('nav-hostel-roll').click();
  await page.getByTestId('roll-save').click();
  await expect(page.getByText('Check if it was saved').first()).toBeVisible();
  await page.waitForTimeout(3500);
  expect(sent).toBe(1);
});
