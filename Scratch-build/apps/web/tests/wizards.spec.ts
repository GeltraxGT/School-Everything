// Create wizards proof (restyle-U10, CHANGES §4.2).
//
// The centred WizardSheet with a VerticalStepper: Admit student
// (People › Admissions) and Create fee plan (Finance › Fee plans).
// Every test logs in through the UI as the admin smoke user,
// exactly as a user does. The fee-plan wizard needs a fee head to
// pick, and the seed creates none, so the spec creates one through
// the API first (login via API for the CSRF token, then POST the
// head; a head with the same code is reused across runs).
import { expect, test, type APIRequestContext } from '@playwright/test';
import { loginAs, SMOKE_PASSWORD, USERS } from './helpers';

const BACKEND = 'http://127.0.0.1:8080';
const FEE_HEAD_CODE = 'wizard-test-head';

// The seed creates no fee heads, so the fee-plan wizard needs one
// to pick. Log in through the API for the CSRF token (the
// browser's UI login owns a different session), then reuse a head
// with the same code across runs instead of creating duplicates.
async function ensureFeeHead(request: APIRequestContext): Promise<string> {
  const login = await request.post(`${BACKEND}/api/v1/identity/auth/login`, {
    data: { identifier: USERS.admin, password: SMOKE_PASSWORD },
  });
  expect(login.ok()).toBeTruthy();
  const { csrf_token } = (await login.json()) as { csrf_token: string };
  const list = await request.get(`${BACKEND}/api/v1/finance/fee-heads?page=1&page_size=50`);
  expect(list.ok()).toBeTruthy();
  const heads = ((await list.json()) as { data: { id: string; code: string; name: string }[] }).data;
  const existing = heads.find((h) => h.code === FEE_HEAD_CODE);
  if (existing) return existing.id;
  const created = await request.post(`${BACKEND}/api/v1/finance/fee-heads`, {
    headers: { 'X-CSRF-Token': csrf_token },
    data: { code: FEE_HEAD_CODE, name: 'Wizard test head', category: 'tuition', is_active: true },
  });
  expect(created.ok()).toBeTruthy();
  const head = (await created.json()) as { id: string };
  return head.id;
}

test.describe('create wizards', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
  });

  test('admit student wizard opens, steps advance, review renders, submit creates', async ({ page }) => {
    // Client-side navigation only: page.goto reloads the document
    // and drops the in-memory CSRF token the login set, so the
    // wizard's POST would 403 (identity.csrf_invalid). A user
    // clicks through the shell; the spec clicks too.
    await page.getByTestId('new-action').click();
    await expect(page).toHaveURL(/\/people\/admissions$/);
    await expect(page.getByRole('heading', { name: 'Admissions' })).toBeVisible();
    await page.getByTestId('new-action').click();
    await expect(page).toHaveURL(/\/people\/admissions\/new$/);

    const wizard = page.getByTestId('admit-student-wizard');
    await expect(wizard).toBeVisible();
    await expect(page.getByTestId('wizard-title')).toContainText('Admit student');
    await expect(page.getByTestId('wizard-vertical-stepper')).toContainText('Applicant');
    await expect(page.getByTestId('wizard-vertical-stepper')).toContainText('Applying for');
    await expect(page.getByTestId('wizard-vertical-stepper')).toContainText('Review');
    await expect(page.getByTestId('wizard-continue')).toBeDisabled();

    await page.getByTestId('wizard-first-name').fill('WizardFirst');
    await page.getByTestId('wizard-last-name').fill('WizardLast');
    await page.getByTestId('wizard-dob').fill('2020-06-15');
    await expect(page.getByTestId('wizard-continue')).toBeEnabled();
    await page.getByTestId('wizard-continue').click();

    await expect(page.getByTestId('wizard-loading')).toBeHidden({ timeout: 15000 });
    await expect(page.locator('[data-testid^="wizard-structure-"]').first()).toBeVisible();
    await expect(page.getByTestId('wizard-continue')).toBeDisabled();
    await page.locator('[data-testid^="wizard-structure-"]').first().click();
    // The year usually follows from the grade; pick it explicitly
    // so the step does not depend on that coupling.
    await page.locator('[data-testid^="wizard-year-"]').first().click();
    await expect(page.getByTestId('wizard-continue')).toBeEnabled();
    await page.getByTestId('wizard-continue').click();

    await expect(page.getByText('WizardFirst WizardLast')).toBeVisible();
    await expect(page.getByTestId('wizard-continue')).toContainText('Submit application');
    await page.getByTestId('wizard-continue').click();
    await expect(page.getByTestId('wizard-success')).toBeVisible();
    await expect(page.getByTestId('wizard-success')).toContainText('WizardFirst WizardLast');

    await page.getByTestId('wizard-done').click();
    await expect(page).toHaveURL(/\/people\/admissions$/);
    await expect(page.getByRole('heading', { name: 'Admissions' })).toBeVisible();
    await expect(page.getByText('WizardFirst WizardLast')).toBeVisible();
  });

  test('fee plan wizard opens, steps advance, review renders, submit creates', async ({ page, request }) => {
    await ensureFeeHead(request);
    // Client-side navigation only, for the CSRF reason above.
    await page.getByRole('button', { name: 'Explore ▾' }).click();
    await page.getByTestId('nav-fee-plans').click();
    await expect(page).toHaveURL(/\/finance\/fee-plans$/);
    await expect(page.getByRole('heading', { name: 'Fee plans' })).toBeVisible();
    await page.getByTestId('new-action').click();
    await expect(page).toHaveURL(/\/finance\/fee-plans\/new$/);

    const wizard = page.getByTestId('create-fee-plan-wizard');
    await expect(wizard).toBeVisible();
    await expect(page.getByTestId('wizard-title')).toContainText('Create fee plan');
    await expect(page.getByTestId('wizard-continue')).toBeDisabled();

    await page.getByTestId('wizard-plan-name').fill('Wizard plan 2026');
    await page.getByTestId('wizard-plan-amount').fill('8500');
    await page.getByTestId('wizard-plan-currency').fill('INR');
    await page.getByTestId('wizard-plan-instalments').fill('2');
    await expect(page.getByTestId('wizard-continue')).toBeEnabled();
    await page.getByTestId('wizard-continue').click();

    await expect(page.getByTestId('wizard-loading')).toBeHidden({ timeout: 15000 });
    await expect(page.locator('[data-testid^="wizard-fee-head-"]').first()).toBeVisible();
    await expect(page.getByTestId('wizard-continue')).toBeDisabled();
    await page.locator('[data-testid^="wizard-fee-head-"]').first().click();
    await page.locator('[data-testid^="wizard-year-"]').first().click();
    await expect(page.getByTestId('wizard-continue')).toBeEnabled();
    await page.getByTestId('wizard-continue').click();

    await expect(page.getByText('Wizard plan 2026')).toBeVisible();
    await expect(page.getByTestId('wizard-continue')).toContainText('Create fee plan');
    await page.getByTestId('wizard-continue').click();
    await expect(page.getByTestId('wizard-success')).toBeVisible();
    await expect(page.getByTestId('wizard-success')).toContainText('Wizard plan 2026');

    await page.getByTestId('wizard-done').click();
    await expect(page).toHaveURL(/\/finance\/fee-plans$/);
    await expect(page.getByRole('heading', { name: 'Fee plans' })).toBeVisible();
    await expect(page.getByText('Wizard plan 2026')).toBeVisible();
  });

  test('wizard Cancel on step one returns to the list', async ({ page }) => {
    await page.goto('/people/admissions/new');
    await expect(page.getByTestId('admit-student-wizard')).toBeVisible();
    await expect(page.getByTestId('wizard-back')).toContainText('Cancel');
    await page.getByTestId('wizard-back').click();
    await expect(page).toHaveURL(/\/people\/admissions$/);
  });

  test('wizard routes refuse roles without the create permission', async ({ page }) => {
    await page.getByTestId('account-menu-button').click();
    await page.getByTestId('sign-out').click();
    await expect(page).toHaveURL(/\/login$/);
    await loginAs(page, 'teacher');
    await page.goto('/finance/fee-plans/new');
    await expect(page.getByTestId('no-permission')).toBeVisible();
    await page.goto('/people/admissions/new');
    await expect(page.getByTestId('no-permission')).toBeVisible();
  });
});
