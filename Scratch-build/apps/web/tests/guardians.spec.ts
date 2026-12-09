import { expect, test } from '@playwright/test';
import { SEEDED_STUDENT_ID, loginAs } from './helpers';

// Student-detail Guardians section (post-gate fix, 2026-12-09).
// GET /api/v1/students/{studentId}/guardians embeds the guardian's
// first_name, last_name, email, and phone in the same response, so
// the section renders the names with no per-guardian fetch. The
// seeded link is guardian Smoke Parent (parent@smoke.test,
// 9876500001) on student Asha Smoke (SMK-0001).

test.describe('student-detail guardians embed (admin)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto(`/students/${SEEDED_STUDENT_ID}`);
    await expect(page.getByTestId('student-profile')).toBeVisible();
  });

  test('Guardians section renders the linked guardian name and contact', async ({ page }) => {
    const section = page.getByTestId('student-guardians');
    await expect(section).toBeVisible();
    await expect(section).toContainText('Smoke Parent');
    await expect(section).toContainText('parent@smoke.test');
    await expect(section).toContainText('9876500001');
  });

  test('Guardians section makes no per-guardian fetch', async ({ page }) => {
    const guardianRequests: string[] = [];
    page.on('request', (req) => {
      if (/\/api\/v1\/guardians(\/|$)/.test(req.url())) guardianRequests.push(req.url());
    });
    await page.goto(`/students/${SEEDED_STUDENT_ID}`);
    const section = page.getByTestId('student-guardians');
    await expect(section).toContainText('Smoke Parent');
    expect(guardianRequests).toEqual([]);
  });
});
