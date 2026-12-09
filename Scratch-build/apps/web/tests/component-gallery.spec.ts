// Render proof for the lavender component library (restyle-U3).
//
// The gallery page this spec visits is a TEMPORARY harness: it is
// added by the worker, screenshotted here, then deleted before the
// commit lands. This spec therefore never names the gallery route:
// set COMPONENT_GALLERY_URL to a gallery page URL to run the proof,
// otherwise every test in this file skips with the reason below.
// Re-add a temporary gallery harness page to re-run the proof.
import { expect, test, type Page } from '@playwright/test';
import { loginAs } from './helpers';

const GALLERY_URL = process.env.COMPONENT_GALLERY_URL;

const COMPONENTS = [
  { testId: 'component-gallery', name: 'tint-scaffold' },
  { testId: 'gallery-object-card', name: 'object-card' },
  { testId: 'gallery-hero-promo-card', name: 'hero-promo-card' },
  { testId: 'gallery-feed-card', name: 'feed-card' },
  { testId: 'gallery-round-icon-button', name: 'round-icon-button' },
  { testId: 'gallery-initials-avatar', name: 'initials-avatar' },
  { testId: 'gallery-floating-pill-nav', name: 'floating-pill-nav' },
  { testId: 'gallery-glass-pill-nav', name: 'glass-pill-nav' },
  { testId: 'gallery-vertical-stepper', name: 'vertical-stepper' },
  { testId: 'gallery-preview-with-sheet', name: 'preview-with-sheet' },
  { testId: 'gallery-action-dock', name: 'action-dock' },
  { testId: 'gallery-settings-row', name: 'settings-row' },
  { testId: 'gallery-editorial-tabs', name: 'editorial-tabs' },
  { testId: 'gallery-caps-list', name: 'caps-list' },
  { testId: 'gallery-count-tabs', name: 'count-tabs' },
  { testId: 'gallery-chip-rail', name: 'chip-rail' },
  { testId: 'gallery-masonry-grid', name: 'masonry-grid' },
  { testId: 'gallery-search-scope', name: 'search-scope' },
  { testId: 'gallery-floating-pill-nav-fixed', name: 'floating-pill-nav-fixed' },
] as const;

async function openGallery(page: Page, theme: 'lavender' | 'lavender-dark') {
  await page.addInitScript((t) => localStorage.setItem('school-theme', t), theme);
  await loginAs(page, 'admin');
  await page.goto(GALLERY_URL!);
  await expect(page.getByTestId('component-gallery')).toBeVisible();
  await expect(page.evaluate(() => document.documentElement.getAttribute('data-theme'))).resolves.toBe(theme);
}

for (const theme of ['lavender', 'lavender-dark'] as const) {
  test.describe(`component gallery (${theme})`, () => {
    test.beforeEach(() => {
      test.skip(!GALLERY_URL, 'component gallery harness not present; set COMPONENT_GALLERY_URL to run render proof');
    });

    test('every lavender component renders', async ({ page }) => {
      await openGallery(page, theme);
      for (const c of COMPONENTS) {
        await expect(page.getByTestId(c.testId)).toBeVisible();
      }
    });

    test('screenshots every component', async ({ page }) => {
      await openGallery(page, theme);
      for (const c of COMPONENTS) {
        const locator = page.getByTestId(c.testId);
        await locator.scrollIntoViewIfNeeded();
        await locator.screenshot({ path: `test-results/gallery/${theme}/${c.name}.png` });
      }
    });

    test('tabs and stepper respond to clicks', async ({ page }) => {
      await openGallery(page, theme);
      await page.getByTestId('editorial-tab-results').click();
      await expect(page.getByTestId('editorial-tab-results')).toHaveAttribute('aria-selected', 'true');
      await page.getByTestId('count-tab-staff').click();
      await expect(page.getByTestId('count-tab-staff')).toHaveAttribute('aria-selected', 'true');
      await expect(page.getByTestId('preview-sheet')).toBeVisible();
      await page.getByTestId('settings-stepper-increment').click();
      await expect(page.getByTestId('settings-stepper-value')).toContainText('2');
      await page.getByTestId('search-scope-input').fill('asha');
      await expect(page.getByTestId('search-scope-input')).toHaveValue('asha');
    });
  });
}
