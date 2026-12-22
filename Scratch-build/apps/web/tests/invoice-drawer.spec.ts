import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_TOTAL,
  SEEDED_STUDENT_NAME,
  SEEDED_INVOICE_NUMBER,
  loginAs,
  seeded,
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
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_TOTAL);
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
    const { invoiceId } = await seeded(page);
    await page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER }).getByTestId('row-link').click();
    await expect(page.getByTestId('invoice-drawer')).toBeVisible();
    await page.getByRole('link', { name: 'Open as a full page' }).click();
    await expect(page).toHaveURL(new RegExp(`/finance/invoices/${invoiceId}$`));
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
  });

  test('drawer links to the student profile', async ({ page }) => {
    const { studentId } = await seeded(page);
    await page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER }).getByTestId('row-link').click();
    await expect(page.getByTestId('invoice-drawer')).toBeVisible();
    await page.getByRole('link', { name: 'Open student profile' }).click();
    await expect(page).toHaveURL(new RegExp(`/students/${studentId}$`));
    await expect(page.getByTestId('student-profile')).toBeVisible();
    await expect(page.getByTestId('student-profile')).toContainText(SEEDED_STUDENT_NAME);
  });

  test('profile links go back to attendance, results, messages and invoices', async ({ page }) => {
    const { studentId } = await seeded(page);
    await page.goto(`/students/${studentId}`);
    await expect(page.getByTestId('student-profile')).toBeVisible();

    await page.getByTestId('student-profile').getByRole('link', { name: 'Attendance' }).click();
    await expect(page).toHaveURL(new RegExp(`/academics/attendance\\?student_id=${studentId}$`));
    await expect(page.getByTestId('attendance-summary')).toBeVisible();

    await page.goto(`/students/${studentId}`);
    await page.getByTestId('student-profile').getByRole('link', { name: 'Results' }).click();
    await expect(page).toHaveURL(/\/academics\/results$/);
    await expect(page.getByTestId('page-title')).toHaveText('Results');

    await page.goto(`/students/${studentId}`);
    await page.getByTestId('student-profile').getByRole('link', { name: 'Messages' }).click();
    await expect(page).toHaveURL(/\/messages$/);
    await expect(page.getByTestId('page-title')).toHaveText('Conversations');

    await page.goto(`/students/${studentId}`);
    await page.getByTestId('student-profile').getByRole('link', { name: 'Invoices' }).click();
    await expect(page).toHaveURL(new RegExp(`/finance/invoices\\?student_id=${studentId}$`));
    await expect(page.getByTestId('invoices-table')).toContainText(SEEDED_INVOICE_NUMBER);
  });

  test('direct deep link to /finance/invoices/:id renders the same detail', async ({ page }) => {
    const { invoiceId } = await seeded(page);
    await page.goto(`/finance/invoices/${invoiceId}`);
    await expect(page.getByTestId('invoice-detail')).toBeVisible();
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
  });
});

test.describe('invoice list shows the student name (admin)', () => {
  test('student column shows the name, not the student UUID', async ({ page }) => {
    await loginAs(page, 'admin');
    const { studentId } = await seeded(page);
    await page.goto('/finance/invoices');
    const row = page.getByTestId('table-row').filter({ hasText: SEEDED_INVOICE_NUMBER });
    await expect(row.getByTestId('invoice-student-name')).toContainText(SEEDED_STUDENT_NAME);
    await expect(page.getByTestId('invoices-table')).not.toContainText(studentId);
  });
});
