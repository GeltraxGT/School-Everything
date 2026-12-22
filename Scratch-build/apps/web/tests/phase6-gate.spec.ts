import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_TOTAL,
  SEEDED_STUDENT_NAME,
  SEEDED_INVOICE_NUMBER,
  expectNavHidden,
  expectNavVisible,
  loginAs,
  seeded,
} from './helpers';

// Phase 6 gate tests for brief section 9, web side. Each test
// names the checklist item it checks. Items the product does not
// yet meet are recorded PARTIAL or OPEN in docs/qa/PHASE6_GATE.md
// with the evidence; a fixme test below is the record for one of
// them, and it is skipped, not run.

test.describe('gate 9.4: SideNav shows only permitted items', () => {
  test('parent sees family items only, no Campus, no Admin', async ({ page }) => {
    await loginAs(page, 'parent');
    for (const item of [
      'nav-dashboard',
      'nav-students',
      'nav-guardians',
      'nav-attendance',
      'nav-results',
      'nav-invoices',
      'nav-payments',
      'nav-concessions',
      'nav-announcements',
      'nav-messages',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
      'nav-notification-rules',
      'nav-staff',
      'nav-admissions',
      'nav-classes',
      'nav-timetable',
      'nav-assessments',
      'nav-fee-plans',
      'nav-refunds',
      'nav-finance-reports',
      'nav-hostel',
      'nav-transport',
      'nav-library',
      'nav-facilities',
      'nav-analytics',
      'nav-exports',
      'nav-settings',
      'nav-roles',
      'nav-audit',
      'nav-logs',
    ]) {
      await expectNavHidden(page, item);
    }
  });

  test('accountant sees Finance and its own lists, no Campus, no messages', async ({ page }) => {
    await loginAs(page, 'accountant');
    for (const item of [
      'nav-dashboard',
      'nav-students',
      'nav-guardians',
      'nav-fee-plans',
      'nav-invoices',
      'nav-payments',
      'nav-concessions',
      'nav-refunds',
      'nav-finance-reports',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
      'nav-results',
      'nav-attendance',
      'nav-staff',
      'nav-admissions',
      'nav-classes',
      'nav-timetable',
      'nav-assessments',
      'nav-hostel',
      'nav-transport',
      'nav-library',
      'nav-facilities',
      'nav-announcements',
      'nav-messages',
      'nav-notification-rules',
      'nav-analytics',
      'nav-exports',
      'nav-settings',
      'nav-roles',
      'nav-audit',
      'nav-logs',
    ]) {
      await expectNavHidden(page, item);
    }
  });

  test('teacher sees teaching items, no Finance, no Campus, no Admin', async ({ page }) => {
    await loginAs(page, 'teacher');
    for (const item of [
      'nav-dashboard',
      'nav-students',
      'nav-guardians',
      'nav-classes',
      'nav-timetable',
      'nav-attendance',
      'nav-assessments',
      'nav-results',
      'nav-announcements',
      'nav-messages',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
      'nav-notification-rules',
      'nav-staff',
      'nav-admissions',
      'nav-fee-plans',
      'nav-invoices',
      'nav-payments',
      'nav-concessions',
      'nav-refunds',
      'nav-finance-reports',
      'nav-hostel',
      'nav-transport',
      'nav-library',
      'nav-facilities',
      'nav-analytics',
      'nav-exports',
      'nav-settings',
      'nav-roles',
      'nav-audit',
      'nav-logs',
    ]) {
      await expectNavHidden(page, item);
    }
  });

  test('warden sees hostel work and messages, nothing else', async ({ page }) => {
    await loginAs(page, 'warden');
    for (const item of [
      'nav-hostel',
      'nav-dashboard',
      'nav-students',
      'nav-announcements',
      'nav-messages',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
      'nav-notification-rules',
      'nav-results',
      'nav-attendance',
      'nav-guardians',
      'nav-staff',
      'nav-admissions',
      'nav-classes',
      'nav-timetable',
      'nav-assessments',
      'nav-fee-plans',
      'nav-invoices',
      'nav-payments',
      'nav-concessions',
      'nav-refunds',
      'nav-finance-reports',
      'nav-transport',
      'nav-library',
      'nav-facilities',
      'nav-analytics',
      'nav-exports',
      'nav-settings',
      'nav-roles',
      'nav-audit',
      'nav-logs',
    ]) {
      await expectNavHidden(page, item);
    }
  });

  test('preset admin sees every school screen but marks entry', async ({ page }) => {
    await loginAs(page, 'presetAdmin');
    for (const item of [
      'nav-facilities',
      'nav-library',
      'nav-transport',
      'nav-hostel',
      'nav-concessions',
      'nav-invoices',
      'nav-results',
      'nav-staff',
      'nav-dashboard',
      'nav-students',
      'nav-guardians',
      'nav-admissions',
      'nav-classes',
      'nav-timetable',
      'nav-attendance',
      'nav-fee-plans',
      'nav-payments',
      'nav-refunds',
      'nav-finance-reports',
      'nav-announcements',
      'nav-messages',
      'nav-notification-rules',
      'nav-analytics',
      'nav-exports',
      'nav-settings',
      'nav-roles',
      'nav-audit',
      'nav-logs',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
      'nav-assessments',
    ]) {
      await expectNavHidden(page, item);
    }
  });

  test('admin sees the Campus group', async ({ page }) => {
    await loginAs(page, 'admin');
    for (const item of [
      'nav-hostel',
      'nav-transport',
      'nav-library',
      'nav-facilities',
    ]) {
      await expectNavVisible(page, item);
    }
  });
});

test.describe('gate 9.7: the invoice deep link opens the same invoice', () => {
  test('direct /finance/invoices/:id renders the same detail as the drawer', async ({ page }) => {
    await loginAs(page, 'accountant');
    const { invoiceId } = await seeded(page);
    await page.goto(`/finance/invoices/${invoiceId}`);
    await expect(page.getByTestId('invoice-detail')).toBeVisible();
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_TOTAL);
  });

  test(
    'the mobile-noun link /fees/invoices/:id keeps the id into the detail page',
    async ({ page }) => {
      // Gate item 9.7 (web half, fixed by the invoice deep-link
      // fix-up): App.tsx now redirects /fees/invoices/:id to
      // /finance/invoices/:id with the id preserved.
      await loginAs(page, 'accountant');
      const { invoiceId } = await seeded(page);
      await page.goto(`/fees/invoices/${invoiceId}`);
      await expect(page).toHaveURL(new RegExp(`/finance/invoices/${invoiceId}$`));
      await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
    },
  );
});

test.describe('gate 9.10: the teacher dashboard renders its KPI row (gap 10 fixed)', () => {
  test('teacher dashboard shows the KPI row, timetable and heatmap, not an error state', async ({ page }) => {
    await loginAs(page, 'teacher');
    await expect(page.getByTestId('error-state')).toHaveCount(0);
    await expect(page.getByTestId('kpi-row')).toBeVisible();
    await expect(page.getByTestId('kpi-my-classes-today')).toBeVisible();
    await expect(page.getByTestId('kpi-attendance-unmarked')).toBeVisible();
    await expect(page.getByTestId('kpi-marks-due')).toBeVisible();
    await expect(page.getByTestId('kpi-messages')).toBeVisible();
    // Gap 3 fixed: the timetable read accepts
    // academics.structure.read, so the KPI shows the live count
    // instead of the missing-permission copy.
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('My classes today');
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText(/\d/);
    await expect(page.getByTestId('kpi-my-classes-today')).not.toContainText('academics.timetable.manage');
    await expect(page.getByTestId('today-timetable')).toBeVisible();
    await expect(page.getByTestId('attendance-heatmap')).toBeVisible();
    // One row per class, one cell for each of the last five days.
    const row = page.getByTestId('attendance-heatmap').getByTestId('table-row').filter({ hasText: 'Grade 7-A' });
    await expect(row.locator('td')).toHaveCount(6);
    await expect(row).toContainText('Marked');
  });
});

test.describe('gate 9.5: a parent session never renders school-wide figures', () => {
  test('parent students list shows only the linked children', async ({ page }) => {
    await loginAs(page, 'parent');
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('students-table')).toContainText(SEEDED_STUDENT_NAME);
    await expect(page.getByTestId('table-row')).toHaveCount(2); // both children
    await expect(page.locator('body')).not.toContainText('School-wide totals');
  });
});
