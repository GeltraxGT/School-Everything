import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_ID,
  SEEDED_INVOICE_NUMBER,
  SEEDED_STUDENT_ID,
  loginAs,
} from './helpers';

// Invoice row -> drawer -> student profile -> back out. Every link
// in the chain is a real route, and the drawer and the full page
// show the same invoice detail.

test.describe('invoice drawer and profile round trip (admin)', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/finance/invoices');
    await expect(page.getByTestId('invoices-table')).toBeVisible();
  });

  test('invoice row opens the detail drawer with the invoice number', async ({ page }) => {
    await page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER }).getByTestId('row-link').click();
    await expect(page.getByTestId('invoice-drawer')).toBeVisible();
    await expect(page.getByTestId('invoice-detail')).toBeVisible();
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
    await expect(page.getByTestId('invoice-detail')).toContainText('₹8,500');
    await expect(page).toHaveURL(/\/finance\/invoices$/);
  });

  test('drawer closes and the list is still there', async ({ page }) => {
    await page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER }).getByTestId('row-link').click();
    await expect(page.getByTestId('invoice-drawer')).toBeVisible();
    await page.getByTestId('drawer-close').click();
    await expect(page.getByTestId('invoice-drawer')).toHaveCount(0);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
  });

  test('drawer links to the full invoice page at /finance/invoices/:id', async ({ page }) => {
    await page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER }).getByTestId('row-link').click();
    await expect(page.getByTestId('invoice-drawer')).toBeVisible();
    await page.getByRole('link', { name: 'Open as a full page' }).click();
    await expect(page).toHaveURL(new RegExp(`/finance/invoices/${SEEDED_INVOICE_ID}$`));
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
  });

  test('drawer links to the student profile', async ({ page }) => {
    await page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER }).getByTestId('row-link').click();
    await expect(page.getByTestId('invoice-drawer')).toBeVisible();
    await page.getByRole('link', { name: 'Open student profile' }).click();
    await expect(page).toHaveURL(new RegExp(`/students/${SEEDED_STUDENT_ID}$`));
    await expect(page.getByTestId('student-profile')).toBeVisible();
    await expect(page.getByTestId('student-profile')).toContainText('Asha Smoke');
  });

  test('profile links go back to attendance, results, messages and invoices', async ({ page }) => {
    await page.goto(`/students/${SEEDED_STUDENT_ID}`);
    await expect(page.getByTestId('student-profile')).toBeVisible();

    await page.getByTestId('student-profile').getByRole('link', { name: 'Attendance' }).click();
    await expect(page).toHaveURL(new RegExp(`/academics/attendance\\?student_id=${SEEDED_STUDENT_ID}$`));
    await expect(page.getByTestId('attendance-summary')).toBeVisible();

    await page.goto(`/students/${SEEDED_STUDENT_ID}`);
    await page.getByTestId('student-profile').getByRole('link', { name: 'Results' }).click();
    await expect(page).toHaveURL(/\/academics\/results$/);
    await expect(page.getByTestId('page-title')).toHaveText('Results');

    await page.goto(`/students/${SEEDED_STUDENT_ID}`);
    await page.getByTestId('student-profile').getByRole('link', { name: 'Messages' }).click();
    await expect(page).toHaveURL(/\/messages$/);
    await expect(page.getByTestId('page-title')).toHaveText('Conversations');

    await page.goto(`/students/${SEEDED_STUDENT_ID}`);
    await page.getByTestId('student-profile').getByRole('link', { name: 'Invoices' }).click();
    await expect(page).toHaveURL(new RegExp(`/finance/invoices\\?student_id=${SEEDED_STUDENT_ID}$`));
    await expect(page.getByTestId('invoices-table')).toContainText(SEEDED_INVOICE_NUMBER);
  });

  test('direct deep link to /finance/invoices/:id renders the same detail', async ({ page }) => {
    await page.goto(`/finance/invoices/${SEEDED_INVOICE_ID}`);
    await expect(page.getByTestId('invoice-detail')).toBeVisible();
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
  });
});
