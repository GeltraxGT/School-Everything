# Web dashboard drill-down tests (Playwright)

Every KPI click, every role, against the live Go backend. Tests log
in through the UI per role. No mocks, no cookie injection.

## Run

```sh
# 1. Backend, database and dashboard, with the demo data.
cd Scratch-build
make dev
make mock   # adds the larger demo set; safe to run again

# 2. Run the suite (uses the dashboard already on :5173).
cd apps/web
npx playwright test
```

The backend allows about 10 logins a minute from one address, and
every test logs in. Run one Playwright process at a time, or logins
start to fail.

## Test accounts

Local test-only users from `cmd/seed`; the password is
`SMOKE_PASSWORD` in `helpers.ts`. Never reuse them anywhere else.

## Browser

`npx playwright install chromium` FAILS in this sandbox (Chrome
for Testing download failure, 2026-12-07), so the config drives
the cached headless shell 1248 from
`~/.cache/ms-playwright/chromium_headless_shell-1248` (the path
documented in `docs/ui-explorations/_shared/SCREENSHOT_PIPELINE.md`)
and pins `@playwright/test@1.63.0`, the version that shell was
proven with. All runs are headless. Set `PLAYWRIGHT_CHROMIUM_PATH`
to use a different Chromium build, or delete `executablePath`
from `playwright.config.ts` once a matching `npx playwright
install chromium` succeeds.

## Seeded data

From `cmd/seed/fixtures.go` and `cmd/seed/mock.sql`. The tests rely
on student Aarav Sharma (`SMK-0001`, child of `parent@smoke.test`,
with a sister, Diya) and his invoices `INV-000001` (paid) to
`INV-000003` (overdue). Ids and marks change with every seed, so
tests read them through `seeded(page)` and `apiGet` in `helpers.ts`.
`seed-smoke-data.mjs` belongs to the older, smaller data set and is
no longer needed.
