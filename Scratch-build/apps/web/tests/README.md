# Web dashboard drill-down tests (Playwright)

Every KPI click, every role, against the live Go backend. Tests log
in through the UI per role. No mocks, no cookie injection.

## Run

```sh
# 1. Backend on :8080, against scratch_web (U6 left the role
#    `web_smoke` and database `scratch_web` on local PostgreSQL).
cd Scratch-build
DATABASE_URL='postgres://web_smoke:<password>@127.0.0.1:5432/scratch_web?sslmode=disable' \
  ADDR=:8080 go run ./cmd/server

# 2. Seed the drill-down data (idempotent; exits 0 if present).
node apps/web/tests/seed-smoke-data.mjs

# 3. Run the suite (starts the Vite dev server on :5173 itself).
cd apps/web
npx playwright test
```

## Test accounts

Local test-only users in `scratch_web`, seeded by U6, all with
password `smoke-test-only` (reset 2026-12-07; the original U6
passwords were not recorded anywhere). `admin@smoke.test` carries
explicit permissions for every domain; the other five are plain
preset roles (`institution_administrator`, `accountant`, `teacher`,
`hostel_warden`, `parent`). Test-only credentials for a local
test database only; never reuse them anywhere else.

If the database is re-provisioned and the logins fail, regenerate
the Argon2id hash with the repo's own function and update the six
rows (run from `Scratch-build`, then delete the temp command):

```sh
mkdir -p cmd/hashpw-tmp
# main.go: call identity.HashPassword("smoke-test-only") and print it
go run ./cmd/hashpw-tmp
rm -rf cmd/hashpw-tmp
psql -d scratch_web -c "update users set password_hash = '<hash>' where email like '%@smoke.test';"
```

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

Academic year 2026-27, Grade 8, student Asha Smoke (`SMK-0001`,
`0136bb41-dcce-55f2-f12a-285f47c0a1a2`), guardian Smoke Parent
linked to `parent@smoke.test`, invoices `INV-000001` (issued, due
2027-01-15, `35d9a21e-896f-4263-a4e5-c884c69490d1`) and `INV-000002`
(due 2026-06-15; stored status flips to `overdue` when the
`/finance/overdue` endpoint runs, which the accountant dashboard
calls on load — see the overdue test's comment).

## Gaps these tests assert as live behaviour

- **Gap 1** (README): no preset grants `hostel.*`, so every
  warden KPI lands on `/campus/hostel` and the guard refuses it.
- **Gap 2**: the preset admin lacks `finance.invoice.read`, so
  its Fee-collected KPI lands on the no-permission guard.
- **Gap 3**: teachers (and parents) cannot read the timetable
  (`academics.timetable.manage`), so those KPI destinations show
  the no-permission guard.
- **Gap 10 (fixed 2026-12-08, fix-up U5)**: the teacher dashboard
  used to call the academic analytics dashboard, which 403s for
  teachers (no `analytics.dashboard.read`), so the whole dashboard
  was an error state and its KPI tiles never rendered. It now
  builds its KPI row from teacher-readable endpoints only
  (attendance sessions, `marks_open` assessments, inbox) with
  today's timetable and a heatmap below; the error state is
  load-failure-only. Remaining, backend-owned: **gap 3** still
  blocks the timetable list for teachers, so My classes today
  renders a dash naming the missing permission and the timetable
  section shows the permission error. The heatmap table path
  (Marked / Not marked cells) is still unproven against real
  session data — the seeded database holds zero sessions.
