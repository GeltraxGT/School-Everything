// Web screenshot helper for UI explorations.
// Usage:
//   PLAYWRIGHT_CORE=/path/to/playwright-core node screenshot-web.cjs <html-file> <out-dir>
// Defaults: PLAYWRIGHT_CORE=/home/hatch/workspace/checked/sunbreak-downhill-3D-game/node_modules/playwright-core
// Produces: web-desktop-light.png (1440x900), web-desktop-dark.png,
// web-desktop-full.png (full page), web-mobile-light.png (390x844).
// Requires the cached headless shell at ~/.cache/ms-playwright/
// chromium_headless_shell-1248 (see SCREENSHOT_PIPELINE.md).
const fs = require('fs');
const path = require('path');

const pwCorePath = process.env.PLAYWRIGHT_CORE ||
  '/home/hatch/workspace/checked/sunbreak-downhill-3D-game/node_modules/playwright-core';
const { chromium } = require(pwCorePath);

const htmlFile = process.argv[2];
const outDir = process.argv[3];
if (!htmlFile || !outDir) {
  console.error('usage: node screenshot-web.cjs <html-file> <out-dir>');
  process.exit(1);
}
fs.mkdirSync(outDir, { recursive: true });
const url = 'file://' + path.resolve(htmlFile);
const shell = '/home/hatch/.cache/ms-playwright/chromium_headless_shell-1248/chrome-headless-shell-linux64/chrome-headless-shell';

(async () => {
  const browser = await chromium.launch({ executablePath: shell });
  const desktop = await browser.newPage({ viewport: { width: 1440, height: 900 } });
  await desktop.goto(url, { waitUntil: 'load' });
  await desktop.waitForTimeout(400);
  await desktop.screenshot({ path: path.join(outDir, 'web-desktop-light.png') });
  await desktop.click('#theme-toggle');
  await desktop.waitForTimeout(200);
  await desktop.screenshot({ path: path.join(outDir, 'web-desktop-dark.png') });
  await desktop.click('#theme-toggle');
  await desktop.screenshot({ path: path.join(outDir, 'web-desktop-full.png'), fullPage: true });
  const mobile = await browser.newPage({ viewport: { width: 390, height: 844 } });
  await mobile.goto(url, { waitUntil: 'load' });
  await mobile.waitForTimeout(400);
  await mobile.screenshot({ path: path.join(outDir, 'web-mobile-light.png') });
  await browser.close();
  console.log('screenshots written to ' + outDir);
})().catch((e) => { console.error(e); process.exit(1); });
