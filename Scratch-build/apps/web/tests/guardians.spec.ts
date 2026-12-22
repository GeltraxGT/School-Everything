import { expect, test } from '@playwright/test';
import { loginAs, seeded } from './helpers';

// Student-detail Guardians section (post-gate fix, 2026-12-09).
// GET /api/v1/students/{studentId}/guardians embeds the guardian's
// first_name, last_name, email, and phone in the same response, so
// the section renders the names with no per-guardian fetch. The
// seeded link is guardian Priya Sharma (parent@smoke.test,
// 9876500001) on student Aarav Sharma (SMK-0001).

test.describe('student-detail guardians embed (admin)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
    const { studentId } = await seeded(page);
    await page.goto(`/students/${studentId}`);
    await expect(page.getByTestId('student-profile')).toBeVisible();
  });

  test('Guardians section renders the linked guardian name and contact', async ({ page }) => {
    const section = page.getByTestId('student-guardians');
    await expect(section).toBeVisible();
    await expect(section).toContainText('Priya Sharma');
    await expect(section).toContainText('parent@smoke.test');
    await expect(section).toContainText('9876500001');
  });

  test('Guardians section makes no per-guardian fetch', async ({ page }) => {
    const { studentId } = await seeded(page);
    const guardianRequests: string[] = [];
    page.on('request', (req) => {
      if (/\/api\/v1\/guardians(\/|$)/.test(req.url())) guardianRequests.push(req.url());
    });
    await page.goto(`/students/${studentId}`);
    const section = page.getByTestId('student-guardians');
    await expect(section).toContainText('Priya Sharma');
    expect(guardianRequests).toEqual([]);
  });
});
