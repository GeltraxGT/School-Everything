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
  presetAdmin: 'preset-admin@smoke.test',
  accountant: 'accountant@smoke.test',
  teacher: 'teacher@smoke.test',
  warden: 'warden@smoke.test',
  parent: 'parent@smoke.test',
} as const;

export type SmokeRole = keyof typeof USERS;

/** Demo data from `make seed` (cmd/seed): the first child of
 *  parent@smoke.test, with one paid, one issued and one overdue
 *  invoice. Names and numbers are fixed; ids change with every seed,
 *  so read them with `seeded(page)`. */
export const SEEDED_STUDENT_NAME = 'Aarav Sharma';
export const SEEDED_STUDENT_ADMISSION = 'SMK-0001';
export const SEEDED_INVOICE_NUMBER = 'INV-000001';
export const SEEDED_INVOICE_TOTAL = '₹12,500';
export const SEEDED_OVERDUE_INVOICE_NUMBER = 'INV-000003';
/** Rows a list page shows at most. */
export const PAGE_SIZE = 20;

/** GET as the signed-in user of the page. */
export function apiGet<T>(page: Page, url: string): Promise<T> {
  return page.evaluate(async (u) => {
    const res = await fetch(u, { credentials: 'include' });
    if (!res.ok) throw new Error(`${u} -> ${res.status}`);
    return res.json();
  }, url);
}

/** The ids of the seeded student and invoice. Needs a login that may
 *  read invoices: admin, accountant or parent. */
export async function seeded(page: Page) {
  const students = await apiGet<{ data: { id: string; admission_number: string }[] }>(page, '/api/v1/students?page_size=100');
  const studentId = students.data.find((s) => s.admission_number === SEEDED_STUDENT_ADMISSION)?.id;
  if (!studentId) throw new Error(`${SEEDED_STUDENT_ADMISSION} is missing: load the demo data (tests/README.md)`);
  const invoices = await apiGet<{ data: { id: string; invoice_number: string }[] }>(page, `/api/v1/finance/invoices?student_id=${studentId}&page_size=100`);
  const invoiceId = invoices.data.find((i) => i.invoice_number === SEEDED_INVOICE_NUMBER)?.id;
  if (!invoiceId) throw new Error(`${SEEDED_INVOICE_NUMBER} is missing: load the demo data (tests/README.md)`);
  return { studentId, invoiceId };
}

// The server allows 10 sign-in calls a minute, and opening /login spends one
// on asking for a session that is not there. Skip that one, and pace the rest.
let nextLogin = 0;

export async function loginAs(page: Page, role: SmokeRole) {
  const refresh = '**/api/v1/identity/auth/refresh';
  await page.waitForTimeout(Math.max(0, nextLogin - Date.now()));
  nextLogin = Date.now() + 6500;
  await page.route(refresh, (r) => r.fulfill({ status: 401, contentType: 'application/json', body: '{}' }));
  await page.goto('/login');
  await expect(page.getByTestId('login-form')).toBeVisible();
  await page.getByTestId('login-email').fill(USERS[role]);
  await page.getByTestId('login-password').fill(SMOKE_PASSWORD);
  await page.getByTestId('login-submit').click();
  await expect(page).toHaveURL(/\/home$/);
  await expect(page.getByTestId('page-title')).toContainText('Good day');
  await page.unroute(refresh);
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

/** Pick an option in the shared dropdown (components/Select.tsx). */
export async function pickOption(page: Page, testId: string, label: string) {
  await page.getByTestId(testId).click();
  await page.getByRole('option', { name: label, exact: true }).click();
}
