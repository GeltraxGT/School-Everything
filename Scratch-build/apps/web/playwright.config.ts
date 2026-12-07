import { defineConfig, devices } from '@playwright/test';
import { existsSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';

// Playwright for the web dashboard drill-downs (Phase 6 part 2, U7).
//
// Browser: `npx playwright install chromium` FAILS in this sandbox
// (download failure for Chrome for Testing 159 / playwright chromium
// v1255, 2026-12-07), so the config drives the cached headless shell
// documented in docs/ui-explorations/_shared/SCREENSHOT_PIPELINE.md:
// ~/.cache/ms-playwright/chromium_headless_shell-1248. That shell is
// the proven combination with playwright-core 1.63.0, so this app pins
// @playwright/test@1.63.0. If a matching `npx playwright install
// chromium` ever succeeds, delete executablePath and let Playwright
// use its own build. All runs are headless; no live-browser or
// real-device claims.
//
// The Go backend is NOT started here: start it first (see tests/
// README.md), then `npx playwright test`. The Vite dev server IS
// started here on :5173 with the /api proxy to the backend on :8080.

const cachedShell = join(
  homedir(),
  '.cache/ms-playwright/chromium_headless_shell-1248/chrome-headless-shell-linux64/chrome-headless-shell',
);

if (!process.env.PLAYWRIGHT_CHROMIUM_PATH && !existsSync(cachedShell)) {
  throw new Error(
    'Cached headless shell 1248 not found at ' +
      cachedShell +
      '. Set PLAYWRIGHT_CHROMIUM_PATH to a Chromium executable, or run `npx playwright install chromium`.',
  );
}

export default defineConfig({
  testDir: './tests',
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: 0,
  reporter: [['list'], ['html', { open: 'never' }]],
  timeout: 60_000,
  expect: { timeout: 15_000 },
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL ?? 'http://127.0.0.1:5173',
    trace: 'retain-on-failure',
    launchOptions: {
      executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH ?? cachedShell,
      args: ['--no-sandbox'],
    },
  },
  projects: [
    { name: 'chromium-headless-shell-1248', use: { ...devices['Desktop Chrome'] } },
  ],
  webServer: {
    // --host 127.0.0.1 matters: Vite binds `localhost` to ::1 in
    // this sandbox, and 127.0.0.1 then refuses connections (the
    // first webServer attempt timed out on exactly this).
    command: 'npm run dev -- --port 5173 --strictPort --host 127.0.0.1',
    url: 'http://127.0.0.1:5173/login',
    reuseExistingServer: true,
    timeout: 120_000,
  },
});
