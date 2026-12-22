# CHANGES-devstack: one-command local demo

Status: plan only. Nothing here is built yet.

## 1. Overview

Target command: `make dev` (wraps `scripts/dev-up.sh`).

What it does, in order:
1. `docker compose up -d --build postgres backend web`. Postgres 16 starts, the backend waits for Postgres to be healthy, then applies its embedded migrations on start (`cmd/server/main.go`, `openAndMigrate`).
2. Waits until `http://localhost:8080/health/ready` returns 200.
3. `docker compose run --rm seed`. The `cmd/seed` binary is idempotent, so running it again changes nothing.
4. Waits until `http://localhost:5173` responds. The admin dashboard is then ready.
5. On the host, not in Docker: boots the iOS simulator, then builds and launches `apps/mobile` with `API_BASE_URL=http://localhost:8080`.
6. Prints the demo accounts table (section 8).

**The iOS simulator cannot run in Docker.** It needs macOS, Xcode and the host's CoreSimulator. Postgres, the backend, the dashboard and the seed run in Docker. Flutter and the simulator run on the host Mac. The simulator shares the host network, so `localhost:8080` reaches the published backend port.

Other targets: `make dev-down` (compose down), `make dev-reset` (compose down -v, then `make dev`), `make seed` (seed only), `make mock` (after the seed: mock data for every admin screen), `make test` (Go, Flutter and web tests).

## 2. Docker

Ports: 5432 (Postgres), 8080 (backend), 5173 (web).

- **Create `deploy/docker/backend.Dockerfile`** (multi-stage):
  - Build stage: `golang:1.<go.mod version>-alpine`. Copy go.mod/go.sum, run `go mod download`, copy the source, `CGO_ENABLED=0 go build -o /out/server ./cmd/server && go build -o /out/seed ./cmd/seed`.
  - Run stage: `gcr.io/distroless/static` (or alpine with curl for the healthcheck). Contains both binaries. `ENTRYPOINT ["/server"]`, `EXPOSE 8080`.
  - The seed service reuses this image with `entrypoint: ["/seed"]`.
- **Create `deploy/docker/web.Dockerfile`**: `node:20-alpine`, `npm ci` in `apps/web`, `CMD npm run dev -- --host 0.0.0.0 --port 5173`.
- **Change `apps/web/vite.config.ts`**: the proxy target becomes `process.env.VITE_PROXY_TARGET ?? 'http://localhost:8080'`, for both `/api` and `/health`. The host default stays the same. In compose the target is `http://backend:8080`.
- **Create `docker-compose.yml`** (repo root):
  - `postgres`: `postgres:16`, env `POSTGRES_DB=school POSTGRES_USER=school POSTGRES_PASSWORD=school-dev-only`, volume `pgdata`, healthcheck `pg_isready -U school -d school` (interval 2s, retries 30), port `5432:5432`.
  - `backend`: build from backend.Dockerfile, `DATABASE_URL=postgres://school:school-dev-only@postgres:5432/school?sslmode=disable`, `ADDR=:8080`, plus any cookie or CSRF env the server needs for HTTP localhost (check README/BOOTSTRAP_ADMIN). `depends_on: postgres: condition: service_healthy`. Port `8080:8080`. Healthcheck on `/health/ready`.
  - `seed`: same image, `entrypoint: ["/seed"]`, same `DATABASE_URL`, `depends_on: backend: condition: service_healthy` (migrations must have run first). `restart: "no"`, `profiles: ["seed"]`, so it runs only through `compose run`.
  - `web`: build from web.Dockerfile, `VITE_PROXY_TARGET=http://backend:8080`, port `5173:5173`, mount `apps/web/src` for hot reload. Anonymous volume for `node_modules`.
- **Create `.dockerignore`**: `apps/mobile`, `apps/web/node_modules`, `**/build`, `.git`, `graphify-out`.

## 3. Mock data: `cmd/seed`

- **Create `cmd/seed/main.go`**: flags `--reset` (default false) and `--database-url` (default `$DATABASE_URL`). Opens `database.DB` the same way the server does, runs migrations, and builds the domain services through their constructors.
- **Create `cmd/seed/seed.go`**: `func Run(ctx, deps Deps, opts Options) (Summary, error)`. This is the testable core.
- **Create `cmd/seed/fixtures.go`**: the static fixture data (names, classes, amounts).

Rules:
- Use the service layer (`internal/domains/*/service.go`) for every entity that has one. Raw SQL is allowed only for the tenant row, if no institution service creates a tenant (today's manual run had to use SQL here). Mark each SQL use with a `// no service: <reason>` comment.
- Idempotent: look up by natural key (tenant slug, email, admission number, invoice number) and skip if it exists. No duplicates on a second run.
- `--reset` deletes only rows owned by the seed tenant (slug `smoke-demo`), in dependency order inside one transaction, then seeds again. It refuses to run unless `DATABASE_URL` points to localhost, 127.0.0.1 or `postgres`.
- Password `smoke-test-only` comes from env `SEED_PASSWORD`, with that value as the default. Test-only and local only.

Data:

| Entity | Count / detail | Service |
|---|---|---|
| Tenant + campus | 1 tenant `smoke-demo`, 1 campus | institution (tenant via SQL if no service) |
| Academic year / structure | 2026-27, Grades 7 and 8, section A each | academics |
| Users + memberships | 6 users (section 8), roles from `identity/roles.go` presets | identity.Service `CreateUser` + `CreateMembership` |
| Classes | 2 (Grade 7-A, Grade 8-A) | academics |
| Students | 10 (5 per class), admission numbers SMK-0001..0010 | students |
| Guardians | parent@smoke.test linked to 2 children (one in each class); other students get guardians without logins | students (guardian link by user lookup, never a hard-coded id) |
| Teacher assignment | teacher@smoke.test is class teacher of Grade 8-A and teaches 1 subject in 7-A | academics/timetable |
| Invoices | about 12 in total: issued (future due date), paid (payment recorded), overdue (past due date). Each of the parent's children has at least one of each | finance (`service.go`, `service_payments.go`) |
| Attendance | sessions for the last 10 school days for both classes, with mixed present/absent | attendance |
| Announcements / messages | 3 announcements (school-wide, class, fees), 2 teacher-to-parent messages | communication |
| Timetable slots | Mon-Fri, 6 periods, both classes | timetable |

- **Change `apps/web/tests/seed-smoke-data.mjs`**: replace the hard-coded guardian parent user_id `15d49bc6-...` with a lookup of parent@smoke.test, through the users list API as admin. Optional once cmd/seed exists, but the stale id breaks it today.

## 4. Unit tests (keep them small)

- `cmd/seed/seed_test.go`: runs `Run` twice against a test database (follow the existing pattern in `tests/` and skip when there is no `DATABASE_URL`). Asserts the same counts after both runs, that parent@smoke.test has exactly 2 linked students, and that `--reset` returns the same counts.
- `apps/mobile/test/main_firebase_fallback_test.dart`: when Firebase init or `RealNotificationService()` throws, the app falls back to `FakeNotificationService` and the first screen still renders. This needs the factory in `main.dart` to be injectable or extracted into a function. That small refactor belongs to Unit C.
- `internal/domains/finance/invoice_status_test.go`: an issued invoice whose due date has passed reports `overdue` (or the list and dashboard use the same derived status). A paid invoice is never overdue.
- `apps/web/src/pages/Finance.test.tsx` (or a Playwright check in `apps/web/tests/invoice-drawer.spec.ts`, whichever runner the web app already has): the invoice list shows the student's name, not the UUID.

## 5. Host script

- **Create `scripts/dev-up.sh`** (bash, `set -euo pipefail`):
  1. Preflight: `docker`, `flutter`, `xcrun simctl` exist. If any is missing, exit with a clear message. `--no-mobile` skips steps 5 and 6.
  2. Runs `docker compose up -d --build postgres backend web`, then polls `/health/ready` (timeout 120s).
  3. Runs `docker compose run --rm seed` (passes `--reset` when `RESET=1`).
  4. Polls `http://localhost:5173`.
  5. Simulator: picks `SIM_DEVICE` (default: the first available iPhone), runs `xcrun simctl boot` (ignores "already booted") and `open -a Simulator`.
  6. `cd apps/mobile && flutter run -d "$SIM_UDID" --dart-define=API_BASE_URL=http://localhost:8080`, in the foreground so logs and hot reload work. Alternative when `DETACH=1`: `flutter build ios --simulator`, then `simctl install` and `simctl launch`.
  7. Prints the URLs and the demo accounts table before step 6.
- **Create `scripts/dev-down.sh`**: `docker compose down` (`-v` with `--wipe`).
- **Create `Makefile`** (root): targets `dev`, `dev-down`, `dev-reset`, `seed`, `test` (`go test ./...`, `cd apps/mobile && flutter test`, `cd apps/web && npm test`/`npx playwright test`).

## 6. Work split (no file overlaps)

**Unit A (Sonnet): Docker, compose, host script, Makefile**
- `deploy/docker/backend.Dockerfile` (new)
- `deploy/docker/web.Dockerfile` (new)
- `docker-compose.yml` (new)
- `.dockerignore` (new)
- `apps/web/vite.config.ts` (change: env proxy target)
- `scripts/dev-up.sh`, `scripts/dev-down.sh` (new)
- `Makefile` (new)
- `README.md` (change: add a "Local demo" section only)

Depends on Unit B only for the binary path `./cmd/seed`. Until B lands, a stub `main` is acceptable.

**Unit B (Sonnet): cmd/seed and its test**
- `cmd/seed/main.go`, `cmd/seed/seed.go`, `cmd/seed/fixtures.go` (new)
- `cmd/seed/seed_test.go` (new)
- `apps/web/tests/seed-smoke-data.mjs` (change: look up the parent)
- `docs/operations/BOOTSTRAP_ADMIN.md` (change: point to `make seed` for local use)

**Unit C (Haiku): small tests and the two Invoices fixes**
- `apps/web/src/pages/Finance.tsx` (fix: show the student name; use a joined name from the API, or resolve it client-side through the students query)
- `internal/domains/finance/service.go` or the finance read model (fix: derived `overdue` status for issued invoices that are past due, so the list matches the dashboard). If the API needs to return `student_name`, the change goes in the finance handler/DTO. That is Unit C's file, not B's.
- `internal/domains/finance/invoice_status_test.go` (new)
- `apps/web/src/pages/Finance.test.tsx` (new) or `apps/web/tests/invoice-drawer.spec.ts` (change)
- `apps/mobile/lib/main.dart` (commit the existing try/catch fallback and extract an injectable factory)
- `apps/mobile/test/main_firebase_fallback_test.dart` (new)

Not in scope: parent timetable read (`docs/design-parent-timetable.md`), and filling the Home/Learning screens beyond what the richer seed provides.

## 7. Opus reviewer checklist

- [ ] No existing file is changed outside the lists in section 6.
- [ ] Seed uses services, and every raw SQL use carries a justification comment. No hard-coded UUIDs.
- [ ] A second run of the seed is a no-op. `--reset` is guarded to local hosts and the seed tenant only.
- [ ] No real secrets. `smoke-test-only` and `school-dev-only` are clearly marked dev-only. `.env` is not committed.
- [ ] Compose: healthchecks, `depends_on` conditions, and the seed runs after migrations.
- [ ] Vite proxy still defaults to localhost for non-Docker use.
- [ ] The script fails fast with clear messages, and `--no-mobile` works on machines without Xcode.
- [ ] Overdue logic is the same in the API and the dashboard. Timezone handling is explicit (school timezone or UTC, documented).
- [ ] The main.dart fallback logs the Firebase failure and does not swallow errors silently.

**Acceptance (from a clean clone, after `docker compose down -v`):**
1. `make dev` finishes without manual steps.
2. http://localhost:5173: admin@smoke.test signs in, and the dashboard shows students, invoices (issued/paid/overdue) and student names.
3. Simulator: parent@smoke.test signs in and sees 2 children. teacher@smoke.test signs in and sees Classes.
4. Running `make seed` again adds no duplicates.
5. `go test ./...`, `flutter test` (apps/mobile) and the web tests all pass.

Demo notes:
- If the simulator keyboard is in Hindi mode, typing "." produces "।" and email sign-in fails. Switch the keyboard to English (globe key), or paste the email.
- Parents cannot read the timetable yet (designed in `docs/design-parent-timetable.md`, not built).

## 8. Demo accounts (local and test-only; password for all: `smoke-test-only`)

| Email | Role | Use |
|---|---|---|
| admin@smoke.test | admin / principal | Web dashboard |
| accountant@smoke.test | accountant | Web, Finance |
| teacher@smoke.test | teacher | Mobile Teacher app (Classes) |
| warden@smoke.test | warden | Web/mobile, hostel |
| parent@smoke.test | parent (2 children) | Mobile Parent app |
| preset-admin@smoke.test | preset admin role | Role-preset checks |
