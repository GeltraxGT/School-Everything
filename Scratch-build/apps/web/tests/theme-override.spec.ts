// Theme override proof (restyle-U1c).
//
// The Tailwind v4 @theme fragment used to pin the lavender-light colour
// values at :root,:host AFTER the [data-theme] blocks in the built CSS,
// so with equal specificity the light values won for every theme. This
// spec proves tokens.css owns colours per theme: set data-theme on
// <html> via page.evaluate on the login page (no auth, no new route)
// and read the computed custom properties.
//
// No-attribute expectation is the light :root values (tokens.css and
// the tokens README both document "no attribute means light"); the
// authenticated shell defaults to lavender and always sets the
// attribute, so the un-attributed state only occurs on the login page.
//
// getComputedStyle returns an unregistered custom property verbatim
// (hex exactly as authored in tokens.css), so expectations below are
// hex strings, not rgb().
import { expect, test, type Page } from '@playwright/test';

async function computedColors(page: Page, theme: string | null) {
  return page.evaluate((t) => {
    const root = document.documentElement;
    if (t === null) root.removeAttribute('data-theme');
    else root.setAttribute('data-theme', t);
    const style = getComputedStyle(root);
    return {
      attribute: root.getAttribute('data-theme'),
      surfaceBg: style.getPropertyValue('--color-surfaceBg').trim(),
      surfaceSurface: style.getPropertyValue('--color-surfaceSurface').trim(),
      textPrimary: style.getPropertyValue('--color-textTextPrimary').trim(),
    };
  }, theme);
}

test.describe('theme override (tokens.css owns colours)', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/login');
    await expect(page.getByTestId('login-form')).toBeVisible();
  });

  test('lavender-dark resolves to the dark lavender surfaces', async ({ page }) => {
    const colors = await computedColors(page, 'lavender-dark');
    expect(colors.attribute).toBe('lavender-dark');
    expect(colors.surfaceBg).toBe('#14131F');
    expect(colors.surfaceSurface).toBe('#1E1D2C');
  });

  test('high-contrast resolves to white surfaces and black text', async ({ page }) => {
    const colors = await computedColors(page, 'high-contrast');
    expect(colors.attribute).toBe('high-contrast');
    expect(colors.surfaceBg).toBe('#ffffff');
    expect(colors.textPrimary).toBe('#000000');
  });

  test('lavender resolves to the lavender surfaces', async ({ page }) => {
    const colors = await computedColors(page, 'lavender');
    expect(colors.attribute).toBe('lavender');
    expect(colors.surfaceBg).toBe('#DCDBF0');
    expect(colors.surfaceSurface).toBe('#FFFFFF');
  });

  test('dark resolves to the legacy dark surfaces', async ({ page }) => {
    const colors = await computedColors(page, 'dark');
    expect(colors.attribute).toBe('dark');
    expect(colors.surfaceBg).toBe('#181510');
    expect(colors.surfaceSurface).toBe('#221e17');
  });

  test('no data-theme attribute resolves to the light :root values', async ({ page }) => {
    const colors = await computedColors(page, null);
    expect(colors.attribute).toBeNull();
    expect(colors.surfaceBg).toBe('#fbf8f1');
    expect(colors.surfaceSurface).toBe('#fffdf8');
  });
});
