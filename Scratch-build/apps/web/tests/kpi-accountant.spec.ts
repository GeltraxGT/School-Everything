import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_NUMBER,
  SEEDED_OVERDUE_INVOICE_NUMBER,
  clickKpi,
  expectNavHidden,
  expectNavVisible,
  loginAs,
} from './helpers';

// Accountant dashboard. The accountant preset holds no
// analytics.dashboard.read (backend gap 4), so this dashboard is
// built on the reconciliation summary and the overdue list instead
// of the analytics finance dashboard. All four KPIs must land on
// their filtered destinations. Overdue is a stored status, not a
// derivation: the list filters on it, and it only becomes "overdue"
// when the /finance/overdue endpoint runs (ListOverdue transitions
// past-due invoices as a side effect of the GET).

test.describe('accountant KPIs', () => {
  test.beforeEach(async ({ page }) => {
    await loginAs(page, 'accountant');
  });

  test('Collected KPI lands on /finance/payments', async ({ page }) => {
    await clickKpi(page, 'kpi-collected', /\/finance\/payments$/);
    await expect(page.getByTestId('page-title')).toHaveText('Payments');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('Outstanding KPI lands on /finance/invoices with rows', async ({ page }) => {
    await clickKpi(page, 'kpi-outstanding', /\/finance\/invoices$/);
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await expect(page.getByTestId('invoices-table')).toContainText(SEEDED_INVOICE_NUMBER);
  });

  test('Overdue accounts KPI lands on /finance/invoices?status=overdue with the filter applied', async ({ page }) => {
    // The dashboard's own overdue query must have landed first:
    // ListOverdue TRANSITIONS past-due invoices to status "overdue"
    // as a side effect (a GET that mutates; see service_payments.go
    // ListOverdue), and the invoices list filters on stored status
    // only. On a fresh database the filtered list is empty until
    // that query runs, so wait for the KPI to count 1 overdue
    // invoice before clicking, then the filtered list holds exactly
    // the overdue invoice and not the issued one.
    await expect(page.getByTestId('kpi-overdue-accounts')).toContainText('1 overdue invoices');
    await clickKpi(page, 'kpi-overdue-accounts', /\/finance\/invoices\?status=overdue$/);
    await expect(page.getByText('Filtered: status = overdue.')).toBeVisible();
    await expect(page.getByTestId('invoices-table')).toBeVisible();
    await expect(page.getByTestId('invoices-table')).toContainText(SEEDED_OVERDUE_INVOICE_NUMBER);
    await expect(page.getByTestId('invoices-table')).not.toContainText(SEEDED_INVOICE_NUMBER);
    await expect(page.getByTestId('table-row')).toHaveCount(1);
  });

  test('Pending refunds KPI lands on /finance/refunds?status=requested with the filter applied', async ({ page }) => {
    await clickKpi(page, 'kpi-pending-refunds', /\/finance\/refunds\?status=requested$/);
    await expect(page.getByTestId('status-filter')).toHaveValue('requested');
    await expect(page.getByTestId('empty-state')).toBeVisible();
  });

  test('accountant SideNav hides Campus (gap 1) and shows Finance', async ({ page }) => {
    await expectNavHidden(page, 'nav-hostel');
    await expectNavHidden(page, 'nav-transport');
    await expectNavHidden(page, 'nav-library');
    await expectNavVisible(page, 'nav-invoices');
    await expectNavVisible(page, 'nav-payments');
    await expectNavVisible(page, 'nav-refunds');
  });
});
