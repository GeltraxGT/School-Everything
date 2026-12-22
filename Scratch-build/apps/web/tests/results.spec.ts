import { expect, test, type Page } from '@playwright/test';
import { SEEDED_STUDENT_ADMISSION, SEEDED_STUDENT_NAME, apiGet, loginAs, pickOption } from './helpers';

// Results page: the student picker starts on the first visible
// student, the term picker on the active term (Term 2), and report
// cards load with student_id + term_id. The demo marks are random, so
// the expected percentage comes from the same report card.

const OTHER = { name: 'Ishaan Verma', admission: 'SMK-0002' };
const label = (name: string, admission: string) => `${name} (${admission})`;
const AARAV = label(SEEDED_STUDENT_NAME, SEEDED_STUDENT_ADMISSION);

/** The row the page must show for a student in a term. */
async function overall(page: Page, admission: string, term: string): Promise<string> {
  const students = await apiGet<{ data: { id: string; admission_number: string; academic_year_id: string }[] }>(page, '/api/v1/students?page_size=100');
  const student = students.data.find((s) => s.admission_number === admission)!;
  const terms = await apiGet<{ data: { id: string; name: string }[] }>(page, `/api/v1/institution/academic-years/${student.academic_year_id}/terms`);
  const termId = terms.data.find((t) => t.name === term)!.id;
  const cards = await apiGet<{ data: { overall_percentage: number }[] }>(page, `/api/v1/assessment/report-cards?student_id=${student.id}&term_id=${termId}`);
  return `${cards.data[0].overall_percentage}%`;
}

const row = (page: Page) => page.getByTestId('results-table').getByTestId('table-row');

test.describe('results page', () => {
  test('admin sees one result with both pickers pre-filled', async ({ page }) => {
    await loginAs(page, 'admin');
    await page.goto('/academics/results');
    await expect(row(page)).toHaveCount(1);
    await expect(page.getByTestId('student-picker')).toHaveText(/\(SMK-\d+\)$/);
    await expect(page.getByTestId('term-picker')).toHaveText('Term 2');
  });

  test('changing the term picker re-filters the list', async ({ page }) => {
    await loginAs(page, 'admin');
    const [term1, term2] = [await overall(page, SEEDED_STUDENT_ADMISSION, 'Term 1'), await overall(page, SEEDED_STUDENT_ADMISSION, 'Term 2')];
    await page.goto('/academics/results');
    await pickOption(page, 'student-picker', AARAV);
    await expect(row(page)).toContainText(term2);
    await pickOption(page, 'term-picker', 'Term 1');
    await expect(row(page)).toContainText(term1);
    await pickOption(page, 'term-picker', 'Term 2');
    await expect(row(page)).toContainText(term2);
  });

  test('changing the student picker re-filters the list', async ({ page }) => {
    await loginAs(page, 'admin');
    const [first, other] = [await overall(page, SEEDED_STUDENT_ADMISSION, 'Term 2'), await overall(page, OTHER.admission, 'Term 2')];
    await page.goto('/academics/results');
    await pickOption(page, 'student-picker', label(OTHER.name, OTHER.admission));
    await expect(row(page)).toContainText(OTHER.name);
    await expect(row(page)).toContainText(other);
    await pickOption(page, 'student-picker', AARAV);
    await expect(row(page)).toContainText(SEEDED_STUDENT_NAME);
    await expect(row(page)).toContainText(first);
  });

  test('parent sees only their own children, with results', async ({ page }) => {
    await loginAs(page, 'parent');
    const expected = await overall(page, SEEDED_STUDENT_ADMISSION, 'Term 2');
    await page.goto('/academics/results');
    const picker = page.getByTestId('student-picker');
    await picker.click();
    await expect(page.getByRole('option')).toHaveCount(2);
    await page.keyboard.press('Escape');
    await pickOption(page, 'student-picker', AARAV);
    await expect(page.getByTestId('terms-error')).toHaveCount(0);
    await expect(row(page)).toContainText(expected);
  });
});
