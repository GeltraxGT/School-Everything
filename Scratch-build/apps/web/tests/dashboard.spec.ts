import { expect, test } from '@playwright/test';
import { loginAs } from './helpers';

// CHANGES-ui-polish §2 (Unit R): admin dashboard honesty and the
// on-brand login. Runs against the seeded scratch_web database.

test.describe('admin dashboard honesty', () => {
  test('attendance KPI never reads 0.0% when no sessions are marked', async ({ page }) => {
    await loginAs(page, 'admin');
    const kpi = page.getByTestId('kpi-attendance-today');
    await expect(kpi).toBeVisible();
    const text = (await kpi.innerText()).replace(/\s+/g, ' ');
    if (/Not marked yet/.test(text)) {
      expect(text).toMatch(/0 of \d+ sessions marked/);
      await expect(page.locator('body')).not.toContainText('0.0%');
    } else {
      expect(text).toMatch(/\d+ of \d+ sessions marked ›/);
    }
  });
});

test.describe('login on brand', () => {
  test('/login has no element with the old cream background', async ({ page }) => {
    await page.goto('/login');
    await expect(page.getByTestId('login-form')).toBeVisible();
    const creamCount = await page.evaluate(() =>
      Array.from(document.querySelectorAll('*')).filter(
        (el) => getComputedStyle(el).backgroundColor === 'rgb(251, 248, 241)',
      ).length,
    );
    expect(creamCount).toBe(0);
  });

  test('/login renders the Display title and a primary pill button', async ({ page }) => {
    await page.goto('/login');
    const title = page.getByRole('heading', { name: 'School Platform', level: 1 });
    await expect(title).toBeVisible();
    const fontSize = await title.evaluate((el) => parseFloat(getComputedStyle(el).fontSize));
    expect(fontSize).toBeGreaterThanOrEqual(30);
    const radius = await page.getByTestId('login-submit').evaluate((el) => getComputedStyle(el).borderRadius);
    expect(radius).toBe('26px');
  });
});
