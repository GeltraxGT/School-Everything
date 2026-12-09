import { expect, test } from '@playwright/test';
import { USERS, loginAs } from './helpers';

test.describe('auth flow', () => {
  test('unauthenticated visit to /home redirects to /login', async ({ page }) => {
    await page.goto('/home');
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByTestId('login-form')).toBeVisible();
  });

  test('unauthenticated visit to a deep route redirects to /login', async ({ page }) => {
    await page.goto('/finance/invoices');
    await expect(page).toHaveURL(/\/login$/);
  });

  test('wrong password shows the login error and stays on /login', async ({ page }) => {
    await page.goto('/login');
    await page.getByTestId('login-email').fill(USERS.admin);
    await page.getByTestId('login-password').fill('not-the-password');
    await page.getByTestId('login-submit').click();
    await expect(page.getByTestId('login-error')).toBeVisible();
    await expect(page).toHaveURL(/\/login$/);
  });

  test('login lands on the dashboard, sign out returns to /login', async ({ page }) => {
    await loginAs(page, 'admin');
    await expect(page.getByTestId('app-header')).toBeVisible();
    await expect(page.getByTestId('search-scope')).toBeVisible();
    await page.getByTestId('account-menu-button').click();
    await expect(page.getByTestId('sign-out')).toBeVisible();
    await page.getByTestId('sign-out').click();
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByTestId('login-form')).toBeVisible();
    // The session is gone: going back to /home redirects to login again.
    await page.goto('/home');
    await expect(page).toHaveURL(/\/login$/);
  });

  test('a second role can log in after sign out', async ({ page }) => {
    await loginAs(page, 'accountant');
    await page.getByTestId('account-menu-button').click();
    await page.getByTestId('sign-out').click();
    await expect(page).toHaveURL(/\/login$/);
    await loginAs(page, 'parent');
    await expect(page.getByTestId('page-title')).toContainText('Good day, Smoke Parent');
  });

  test('password field masks input', async ({ page }) => {
    await page.goto('/login');
    await expect(page.getByTestId('login-password')).toHaveAttribute('type', 'password');
    await expect(page.getByTestId('login-email')).toHaveAttribute('type', 'email');
  });
});
