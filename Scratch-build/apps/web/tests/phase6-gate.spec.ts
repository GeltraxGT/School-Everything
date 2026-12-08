import { expect, test } from '@playwright/test';
import {
  SEEDED_INVOICE_ID,
  SEEDED_INVOICE_NUMBER,
  expectNavHidden,
  expectNavVisible,
  loginAs,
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
      'nav-notification-rules',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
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
      'nav-attendance',
      'nav-results',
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
      'nav-notification-rules',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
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

  test('warden sees people and attendance only; Campus hides for every preset (gap 1)', async ({ page }) => {
    await loginAs(page, 'warden');
    for (const item of [
      'nav-dashboard',
      'nav-students',
      'nav-guardians',
      'nav-attendance',
      'nav-results',
      'nav-announcements',
      'nav-messages',
      'nav-notification-rules',
    ]) {
      await expectNavVisible(page, item);
    }
    for (const item of [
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

  test('preset admin sees admin items but not the read-only finance and results items (gap 2)', async ({ page }) => {
    await loginAs(page, 'presetAdmin');
    for (const item of [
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
      'nav-staff',
      'nav-assessments',
      'nav-results',
      'nav-invoices',
      'nav-concessions',
      'nav-hostel',
      'nav-transport',
      'nav-library',
      'nav-facilities',
    ]) {
      await expectNavHidden(page, item);
    }
  });

  test('admin with explicit permissions sees the Campus group the presets cannot', async ({ page }) => {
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
    await page.goto(`/finance/invoices/${SEEDED_INVOICE_ID}`);
    await expect(page.getByTestId('invoice-detail')).toBeVisible();
    await expect(page.getByTestId('invoice-detail')).toContainText(SEEDED_INVOICE_NUMBER);
    await expect(page.getByTestId('invoice-detail')).toContainText('₹8,500');
  });

  test(
    'the mobile-noun link /fees/invoices/:id keeps the id into the detail page',
    async ({ page }) => {
      // Gate item 9.7 (web half, fixed by the invoice deep-link
      // fix-up): App.tsx now redirects /fees/invoices/:id to
      // /finance/invoices/:id with the id preserved.
      await loginAs(page, 'accountant');
      await page.goto(`/fees/invoices/${SEEDED_INVOICE_ID}`);
      await expect(page).toHaveURL(new RegExp(`/finance/invoices/${SEEDED_INVOICE_ID}$`));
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
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('0');
    await expect(page.getByTestId('kpi-my-classes-today')).toContainText('Timetable for today');
    await expect(page.getByTestId('kpi-my-classes-today')).not.toContainText('academics.timetable.manage');
    await expect(page.getByTestId('today-timetable')).toBeVisible();
    await expect(page.getByTestId('attendance-heatmap')).toBeVisible();
    // Heatmap table path, proven against the sessions seeded by
    // tests/seed-smoke-data.mjs: the Grade 8 row renders one cell
    // per day of the last five, and the two seeded sessions read
    // exactly one "Marked" (yesterday, closed through the HTTP
    // close endpoint) and one "Not marked" (the day before, left
    // scheduled). The cell text is matched exactly: "Not marked"
    // contains "Marked" as a substring, so the Marked count uses
    // an anchored match.
    const heatmap = page.getByTestId('attendance-heatmap');
    await expect(heatmap.getByTestId('empty-state')).toHaveCount(0);
    const grade8Row = heatmap.locator('tr', { hasText: 'Grade 8' });
    await expect(grade8Row).toBeVisible();
    await expect(grade8Row.locator('td', { hasText: /^Marked$/ })).toHaveCount(1);
    await expect(grade8Row.locator('td', { hasText: /^Not marked$/ })).toHaveCount(1);
  });
});

test.describe('gate 9.5: a parent session never renders school-wide figures', () => {
  test('parent students list shows exactly the one linked child', async ({ page }) => {
    await loginAs(page, 'parent');
    await page.goto('/students');
    await expect(page.getByTestId('students-table')).toBeVisible();
    await expect(page.getByTestId('students-table')).toContainText('Asha Smoke');
    await expect(page.getByTestId('table-row')).toHaveCount(1);
    await expect(page.locator('body')).not.toContainText('School-wide totals');
  });
});
