import { expect, test, type Page } from '@playwright/test';
import { loginAs } from './helpers';

// A hostel place from the family's request to the bed, through a move,
// to leaving. It ends as it began: the student at home, the beds free.
test('a parent asks, the warden accepts and gives a bed, moves it, frees it', async ({ page, browser }) => {
  test.setTimeout(90_000);
  await loginAs(page, 'parent');
  const mine = page.getByTestId('family-hostel');
  const row = mine.getByRole('listitem').filter({ hasText: 'Aarav' });
  await row.getByTestId('hostel-ask').click();
  await page.getByTestId('hostel-ask-form').getByRole('button', { name: /Nilgiri House/ }).click();
  await page.getByTestId('hostel-ask-send').click();
  await expect(row).toContainText('Asked for a place in Nilgiri House');

  const warden = await (await browser.newContext()).newPage();
  await loginAs(warden, 'warden');
  await warden.goto('/campus/hostel');
  const request = warden.getByRole('listitem').filter({ hasText: 'Aarav' });
  await request.getByTestId('accept').click();
  const need = warden.getByTestId('need-bed').getByRole('listitem').filter({ hasText: 'Aarav' });
  await need.getByRole('link', { name: 'Choose bed' }).click();
  const status = warden.getByTestId('bed-status');
  await expect(status).toContainText('choose a free bed below');
  const free = warden.getByTestId('bed-free');
  const before = await free.count();
  await free.first().click();
  await expect(status).toContainText('now has bed');
  await expect(free).toHaveCount(before - 1);

  await page.reload();
  await expect(row).toContainText('Nilgiri House, room');

  const bed = warden.getByTestId('bed-taken').filter({ hasText: 'Aarav' });
  await bed.click();
  await warden.getByTestId('bed-move').click();
  await expect(status).toContainText('choose a free bed below');
  await free.last().click();
  await expect(status).toContainText('now has bed');
  await bed.click();
  await warden.getByTestId('bed-leave').click();
  await warden.getByTestId('bed-leave-confirm').click();
  await expect(status).toContainText('has left');
  await expect(free).toHaveCount(before);
  await page.reload();
  await expect(row.getByTestId('hostel-ask')).toBeVisible();
});

const stubRoll = async (page: Page) => {
  const sent: { records: { status: string }[] }[] = [];
  await page.route('**/api/v1/hostel/roll-calls*', async (route) => {
    if (route.request().method() !== 'POST') return route.fulfill({ json: { data: [], pagination: { page: 1, page_size: 50, total_items: 0, total_pages: 0 } } });
    sent.push(route.request().postDataJSON());
    return route.fulfill({ status: 201, json: {} });
  });
  return sent;
};

test('roll call: everyone starts in, the warden marks the exception', async ({ page }) => {
  const sent = await stubRoll(page);
  await loginAs(page, 'warden');
  await page.goto('/campus/hostel/roll-call');
  const form = page.getByTestId('roll-form');
  const rows = form.getByRole('listitem');
  await expect(rows.first()).toBeVisible();
  const total = await rows.count();
  const first = rows.filter({ has: page.locator('[data-mark="present"][aria-pressed="true"]') }).first();
  await first.getByRole('button', { name: 'Absent' }).click();
  await page.getByTestId('roll-save').click();
  await expect.poll(() => sent.length).toBe(1);
  expect(sent[0].records).toHaveLength(total);
  expect(sent[0].records.some((r) => r.status === 'absent')).toBe(true);
});

test('a warden sees only the students and beds of their own hostel', async ({ page }) => {
  await loginAs(page, 'warden');
  await page.goto('/campus/hostel/beds');
  await expect(page.getByTestId('bed-plan')).toContainText('Nilgiri House');
  await expect(page.getByRole('main')).not.toContainText('Kaveri House');
  const living = await page.getByTestId('bed-taken').count();
  const seen = await page.evaluate(async () => (await (await fetch('/api/v1/students?residency=hosteller&page_size=100', { credentials: 'include' })).json()).data.length);
  expect(seen).toBe(living);
});
