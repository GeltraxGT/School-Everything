import { expect, type Page } from '@playwright/test';

// Shared login helpers for the drill-down specs. Every test logs in
// through the UI, exactly as a user does: no cookie injection, no
// session seeding. The smoke accounts below are the local test-only
// users in the scratch_web database (seeded by U6, passwords reset
// to the test-only value on 2026-12-07; see tests/README.md). They
// hold no real data and must never be reused outside this database.

export const SMOKE_PASSWORD = 'smoke-test-only';

export const USERS = {
  admin: 'admin@smoke.test',
  presetAdmin: 'presetadmin@smoke.test',
  accountant: 'accountant@smoke.test',
  teacher: 'teacher@smoke.test',
  warden: 'warden@smoke.test',
  parent: 'parent@smoke.test',
} as const;

export type SmokeRole = keyof typeof USERS;

/** The one seeded student, created by tests/seed-smoke-data.mjs. */
export const SEEDED_STUDENT_ID = '5f3f9c96-a517-fa9f-3657-1b98f2e8d80b';
export const SEEDED_INVOICE_ID = '7f88991a-721e-4e85-89cf-bab73325df22';
export const SEEDED_INVOICE_NUMBER = 'INV-000001';
export const SEEDED_OVERDUE_INVOICE_NUMBER = 'INV-000002';

export async function loginAs(page: Page, role: SmokeRole) {
  await page.goto('/login');
  await expect(page.getByTestId('login-form')).toBeVisible();
  await page.getByTestId('login-email').fill(USERS[role]);
  await page.getByTestId('login-password').fill(SMOKE_PASSWORD);
  await page.getByTestId('login-submit').click();
  await expect(page).toHaveURL(/\/home$/);
  await expect(page.getByTestId('page-title')).toContainText('Good day');
}

/** Click a KPI tile and assert the browser lands on its destination. */
export async function clickKpi(page: Page, testId: string, expectedUrl: RegExp | string) {
  await expect(page.getByTestId('kpi-row')).toBeVisible();
  await page.getByTestId(testId).click();
  await expect(page).toHaveURL(expectedUrl);
}

/** The no-permission state the route guard renders. */
export async function expectNoPermission(page: Page) {
  await expect(page.getByTestId('no-permission')).toBeVisible();
  await expect(page.getByTestId('no-permission')).toContainText('Not available for your role');
}

/** Assert a SideNav item is hidden (not greyed out), per the role rule. */
export async function expectNavHidden(page: Page, testId: string) {
  await expect(page.getByTestId(testId)).toHaveCount(0);
}

export async function expectNavVisible(page: Page, testId: string) {
  await expect(page.getByTestId(testId)).toBeVisible();
}
