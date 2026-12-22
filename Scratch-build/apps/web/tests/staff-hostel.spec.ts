import { expect, test } from '@playwright/test';
import { loginAs } from './helpers';

// The whole path an administrator takes: add a hostel, add its warden
// by email, the warden joins from the link and sees that hostel only,
// then loses access.
test('admin adds a hostel and a warden, who sees only that hostel', async ({ page, browser }) => {
  test.setTimeout(90_000);
  const tag = Date.now().toString(36);
  const hostel = `Test House ${tag}`;
  const email = `warden-${tag}@example.test`;
  const password = `pw-${crypto.randomUUID()}`;
  await loginAs(page, 'admin');

  await page.goto('/campus/hostel/buildings');
  await page.getByTestId('new-action').click();
  await page.getByTestId('hostel-name').fill(hostel);
  await page.getByRole('button', { name: 'Girls', exact: true }).click();
  await expect(page.getByTestId('hostel-form')).toContainText('Creates 40 beds');
  await page.getByTestId('hostel-save').click();
  const card = page.getByTestId('hostel-card').filter({ hasText: hostel });
  await expect(card).toContainText('0 of 40 beds filled');

  await card.getByRole('link', { name: 'Add warden' }).click();
  await page.getByTestId('staff-name').fill('Test Warden');
  await page.getByTestId('staff-email').fill(email);
  await expect(page.getByRole('button', { name: hostel })).toHaveAttribute('aria-pressed', 'true');
  await page.getByTestId('staff-save').click();
  const link = await page.getByTestId('invite-link').inputValue();
  await page.getByTestId('drawer-close').click();
  await expect(page.getByTestId('invitations')).toContainText('Test Warden');

  const other = await browser.newContext();
  const warden = await other.newPage();
  await warden.goto(link);
  await warden.getByTestId('invite-password').fill(password);
  await warden.getByTestId('invite-accept').click();
  await expect(warden.getByTestId('page-title')).toContainText('Test Warden');
  await expect(warden.getByTestId('kpi-occupancy')).toContainText(hostel);
  await expect(warden.getByTestId('kpi-occupancy')).toContainText('0 of 40 beds');
  await expect(warden.getByTestId('waiting')).toContainText('Nothing is waiting for a decision.');

  await page.goto(`/people/staff?q=${encodeURIComponent(email)}`);
  await page.getByTestId('staff-remove').click();
  await page.getByTestId('staff-remove-confirm').click();
  await expect(page.getByTestId('staff-restore')).toBeVisible();
  await warden.goto('/home');
  await expect(warden).toHaveURL(/\/(login|tenant)$/);
  await other.close();

  await page.goto('/campus/hostel/buildings');
  await card.getByTestId('hostel-close').click();
  await card.getByTestId('hostel-close-confirm').click();
  await expect(card.getByRole('button', { name: 'Reopen' })).toBeVisible();
});

test('a warden decides an out-pass from the dashboard; reject asks twice', async ({ page }) => {
  const decided: string[] = [];
  await page.route('**/api/v1/hostel/out-passes/*/*', (route) => {
    decided.push(new URL(route.request().url()).pathname.split('/').pop()!);
    return route.fulfill({ json: {} });
  });
  await page.route('**/api/v1/hostel/out-passes?*', (route) => route.fulfill({ json: {
    data: decided.length ? [] : [{ id: 'p1', student_id: 's1', status: 'requested', reason: 'Home', leave_at: '2030-01-01T10:00:00Z', expected_return_at: '2030-01-02T10:00:00Z', created_at: '2029-12-31T10:00:00Z' }],
    pagination: { page: 1, page_size: 50, total_items: decided.length ? 0 : 1, total_pages: 1 },
  } }));
  await loginAs(page, 'warden');
  const row = page.getByTestId('waiting').locator('li').filter({ hasText: 'Home' });
  await row.getByTestId('reject').click();
  expect(decided).toEqual([]);
  await row.getByTestId('reject-confirm').click();
  await expect(row).toHaveCount(0);
  expect(decided).toEqual(['reject']);
});
