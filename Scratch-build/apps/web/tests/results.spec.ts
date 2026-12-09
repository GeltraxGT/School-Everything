import { expect, test } from '@playwright/test';
import { SEEDED_STUDENT_ID, loginAs } from './helpers';

// Results page (port of the mobile results flow): the student
// picker auto-selects the single visible student, the term picker
// defaults to the active term, and report cards load with
// student_id + term_id. Seed data comes from
// seed-smoke-data.mjs (seedReportCards): Asha 85% in Term 1
// (active), Ravi 60% in Term 1, Asha 70% in Term 2.
//
// Live backend gap, asserted as behaviour: the parent preset
// cannot list terms (GET /terms needs institution.profile.read,
// which the institution overlay grants to every staff role but
// not to parent/student), so as parent the term picker stays
// disabled behind a per-section error and no card loads. The
// student picker still shows only the linked child.

test.describe('results page', () => {
  test('admin sees the list with both pickers pre-filled', async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/academics/results');
    await expect(page.getByTestId('results-table')).toBeVisible();
    await expect(page.getByTestId('table-row')).toHaveCount(1);
    await expect(page.getByTestId('results-table')).toContainText('Asha Smoke');
    await expect(page.getByTestId('results-table')).toContainText('85%');
    await expect(page.getByTestId('student-picker').locator('option:checked')).toHaveText(
      'Asha Smoke (SMK-0001)',
    );
    await expect(page.getByTestId('term-picker').locator('option:checked')).toHaveText('Term 1');
  });

  test('changing the term picker re-filters the list', async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/academics/results');
    await expect(page.getByTestId('results-table')).toContainText('85%');
    await page.getByTestId('term-picker').selectOption({ label: 'Term 2' });
    await expect(page.getByTestId('results-table')).toContainText('70%');
    await expect(page.getByTestId('results-table')).not.toContainText('85%');
    await page.getByTestId('term-picker').selectOption({ label: 'Term 1' });
    await expect(page.getByTestId('results-table')).toContainText('85%');
    await expect(page.getByTestId('results-table')).not.toContainText('70%');
  });

  test('changing the student picker re-filters the list', async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/academics/results');
    await expect(page.getByTestId('results-table')).toContainText('85%');
    await page.getByTestId('student-picker').selectOption({ label: 'Ravi Smoke (SMK-0002)' });
    await expect(page.getByTestId('results-table')).toContainText('Ravi Smoke');
    await expect(page.getByTestId('results-table')).toContainText('60%');
    await expect(page.getByTestId('results-table')).not.toContainText('85%');
    await page.getByTestId('student-picker').selectOption({ label: 'Asha Smoke (SMK-0001)' });
    await expect(page.getByTestId('results-table')).toContainText('85%');
  });

  test('parent sees only the linked child in the student picker', async ({ page }) => {
    await loginAs(page, 'parent');
    await page.goto('/academics/results');
    const picker = page.getByTestId('student-picker');
    await expect(picker).toBeVisible();
    await expect(picker.locator('option')).toHaveCount(1);
    await expect(picker).toHaveValue(SEEDED_STUDENT_ID);
    await expect(picker.locator('option:checked')).toHaveText('Asha Smoke (SMK-0001)');
    // Terms are not listable for the parent role (see header):
    // the term picker stays disabled and the page says so,
    // instead of failing the whole page or inventing a term.
    await expect(page.getByTestId('term-picker')).toBeDisabled();
    await expect(page.getByTestId('terms-error')).toBeVisible();
    await expect(page.getByTestId('terms-error')).toContainText(
      'Permission institution.profile.read is required.',
    );
    await expect(page.getByTestId('results-table')).toHaveCount(0);
  });
});
