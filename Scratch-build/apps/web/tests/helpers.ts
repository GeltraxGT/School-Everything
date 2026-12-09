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
export const SEEDED_STUDENT_ID = '023008a1-be3c-fa25-bb84-6b49d4a101f3';
export const SEEDED_INVOICE_ID = 'fb141a50-2191-47d7-b427-3ab2597ad5d2';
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

/** Open the Explore mega menu (no-op when already open). The nav
 *  items live inside it now that the letter sidebar is gone, so
 *  every nav visibility assertion opens it first. */
export async function openExploreMenu(page: Page) {
  const menu = page.getByTestId('explore-menu');
  const sheet = page.getByTestId('explore-sheet');
  if ((await menu.count()) > 0 || (await sheet.count()) > 0) return;
  await page.getByTestId('explore-menu-button').click();
  await expect(menu.or(sheet)).toBeVisible();
}

/** Assert a nav item is hidden (not greyed out), per the role rule. */
export async function expectNavHidden(page: Page, testId: string) {
  await openExploreMenu(page);
  await expect(page.getByTestId(testId)).toHaveCount(0);
}

export async function expectNavVisible(page: Page, testId: string) {
  await openExploreMenu(page);
  await expect(page.getByTestId(testId)).toBeVisible();
}
