# School-Everything

Umbrella workspace for everything school-related, and home of
**Scratch-build** — a multi-tenant education platform for schools,
colleges, universities, and institutions with hostels, built from
scratch (Go backend, Flutter app, 15 design directions to choose from).

Repo: [`GeltraxGT/School-Everything`](https://github.com/GeltraxGT/School-Everything)
— everything below is written from that repo, so you can clone it and
run every command as written.

```sh
git clone https://github.com/GeltraxGT/School-Everything.git
cd School-Everything
```

**Status (2026-12-07):** Phases 0–5 all gate MET and pushed. Phase 6
part 1 is done — all 15 UI design directions are built and compared —
and part 2 (production design system + hardening) starts when the
direction is picked. Nothing is locked in until that pick happens.

## Existing school projects (NOT in this repo)

These live outside this repo, where they already were. Nothing was
moved or copied here.

| Project | Location | What it is |
|---|---|---|
| School_App_UI | `~/workspace/App_UIs/apps/School_App_UI/` | Flutter parent + teacher app, all 31 Figma frames built, mock login, 118/118 tests green. Pushed to `GeltraxGT/App_UI`. |
| school_BAckend | `~/workspace/school_BAckend/` | Express + JWT backend, port 5001, in-memory seed store (Greenwood High, Riya Singh 8-A, Ms. Sharma, ₹8,500 fees). 3 critical QA fixes applied 2026-12-03. |
| Simpedu_AppW | `~/workspace/work/Simpedu_AppW/` | Earlier Simpedu parent + teacher app with real backend. |
| School_App | `~/workspace/App_UIs/apps/School_App/` | Empty placeholder (README only) in App_UIs. |
| Simpedu website | `~/workspace/new_Company/` | Simpedu marketing / new-company site redesign work. |

## Repo layout

```text
School-Everything/
├── README.md                          # this file
├── scripts/push-to-github.py          # push script (GitHub API, GeltraxGT)
├── apps/                              # frontend apps that live here
├── backend/                           # backend services that live here
├── docs/                              # notes, decisions, QA reports
├── specs/                             # specs for new work
├── Scratch-build/                     # the from-scratch platform (the real work)
│   ├── master-project-prompt-education-platform-v2.md
│   ├── TRACK.md                       # running record of the build
│   ├── go.mod                         # Go 1.24, module geltraxgt/school-everything
│   ├── cmd/server/                    # backend entrypoint
│   ├── internal/domains/              # 18 modules (identity, finance, hostel, ...)
│   ├── migrations/                    # 19 PostgreSQL migrations
│   ├── api/openapi/openapi.json       # API contract, v0.5.0-phase5
│   ├── api/events/                    # event schemas
│   ├── apps/mobile/                   # production Flutter app (talks to the backend)
│   ├── apps/ui-explorations/          # Flutter app with all 15 designs (mock data)
│   ├── docs/database/POSTGRES_SETUP.md
│   ├── docs/qa/PHASE5_GATE.md        # latest gate evidence
│   └── docs/ui-explorations/          # the 15 design directions
└── all old-repos/                     # old Geltrax69 clones — LOCAL ONLY, NOT on GitHub
```

## Scratch-build — what it is

A multi-tenant platform: one institution = one tenant, users can belong
to several tenants. 18 modules: identity, institution, students,
admissions, academics, timetable, attendance, assessment, hostel,
library, transport, facilities, finance, analytics, audit (log
analyzer), communication, notifications, websocket.

Phases, all gate-verified with real tests against real PostgreSQL:

| Phase | What landed | Gate |
|---|---|---|
| 0–1 | Foundation, identity, tenancy, OpenAPI, outbox | MET, 46 Go tests |
| 2 | Academic core (institution, academics, people, timetable, attendance, assessment) | MET, 126 Go tests |
| 3 | Communication + mobile (chat, notifications, WebSocket gateway, Flutter app) | MET, 209 Go tests |
| 4 | Hostel / campus ops (hostel, library, transport, facilities) | MET, 286 Go tests |
| 5 | Finance + analytics (fees, invoices, payments, receipts, ledger, dashboards, reports, log analyzer) | MET, 364 Go tests |
| 6 | UI selection + hardening | Part 1 done (15 directions); part 2 waits on the direction pick |

Full per-phase evidence: [`Scratch-build/docs/qa/`](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/qa)
(`PHASE5_GATE.md` is the latest). Running record:
[`Scratch-build/TRACK.md`](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/TRACK.md).
Build spec:
[`Scratch-build/master-project-prompt-education-platform-v2.md`](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/master-project-prompt-education-platform-v2.md)
(1,430 lines).

## The 15 design directions — how to view them

> **Archived 2026-12-07:** the 15 directions are superseded by the single connected product (tokens in `Scratch-build/packages/design-tokens/`, Flutter `apps/mobile`, web `apps/web`) and kept for reference only — no new work. See the [archive note](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/README.md).

Phase 6 built 15 complete design directions for the platform. Each one
has a **web prototype** (8 screens + 6 states, light/dark, responsive
at 1440/820/390, reduced motion) and a **Flutter representation**
(9 flows: login, home, timetable, attendance, results, fees,
notifications, chat, profile), plus 6 screenshots. All 15 are kept —
no winner is picked until you choose one.

**Start here:**
[`Scratch-build/docs/ui-explorations/COMPARISON.md`](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/COMPARISON.md)
(519 lines) — every direction scored on the same 8-criterion rubric
(max 40), with trade-offs, a recommended shortlist, and honest limits
(scores are self-scored, contrast ratios unmeasured, no real-device
check yet).

| # | Direction | Score /40 | In one line |
|---|---|---|---|
| 01 | Institutional Swiss Grid | 36 | Strict typographic order, hairline rules, one red accent |
| 02 | Modern Academic Editorial | **37** | A school read like a good journal: serif headlines, whitespace |
| 03 | Neo-Brutalist Campus | 34 | Loud borders, big type, flat colour blocks |
| 04 | Soft Spatial / Glass | 32 | Translucent panels over a calm gradient |
| 05 | Warm Human-Centered | 35 | Cream neutrals, terracotta, plain friendly words |
| 06 | Data Command Center | 35 | Operations console: live status bar, alert queue, keyboard-first |
| 07 | Minimal Native Productivity | 34 | Parent phone first: one task per screen |
| 08 | Color-Coded Academic Atlas | 35 | One colour per entity, used identically everywhere |
| 09 | Modern Financial Operations | 36 | Money is the hierarchy: reconciliation strip on every page |
| 10 | Campus Wayfinding System | 33 | Place first: campus map and room on every screen |
| 11 | Cardless Information Architecture | 36 | No cards: grids, ruled rows, typography |
| 12 | Modular Bento Workspace | 36 | Role-based workspaces: same data rearranged per role |
| 13 | Accessible High-Contrast Utility | 34 | Access is the design: 17px type, 48px targets, text + symbol status |
| 14 | Playful Student Companion | 33 | Encouraging without childish: streaks, progress rings, badges |
| 15 | Premium Institutional Suite | 36 | Quiet luxury: ivory paper, deep navy, one restrained gold |

Recommended shortlist (top total + no rubric criterion below 4):
**D02, D09, D12** — but any of the 15 is a legitimate pick.

### Where each screen lives (web) — dashboard, fees, and all

Every web prototype is one page with the same 9 sections. The
**dashboard is `Overview`** (`#s-overview`). To jump straight to one
screen, add its `#…` anchor to the prototype URL — e.g.
`…/web/index.html#s-fees` opens the Fees screen directly:

| Screen (what you see) | Anchor | What it shows |
|---|---|---|
| Login | `#s-login` | Sign-in, forgot password, single sign-on |
| Dashboard / Admin overview | `#s-overview` | The dashboard: totals, alerts, today's picture |
| Students | `#s-students` | Student directory (find Riya Singh, 8-A) |
| Attendance | `#s-attendance` | Mark attendance for a class |
| Timetable | `#s-timetable` | Periods, rooms, teachers |
| Fees | `#s-fees` | Fee balance, invoices, receipts, instalments |
| Analytics | `#s-analytics` | Dashboards, reports, exports |
| Audit / Health | `#s-audit` | Audit log, system health, outbox |
| States | `#s-states` | Empty, loading, error, permission-denied, offline, success |

The same 9 anchors work in **all 15** directions — only the folder
in the path changes. The masthead nav on each page links to the same
sections (I Login, II Admin overview, III Students, IV Attendance,
V Timetable, VI Fees, VII Analytics, VIII Audit / Health, IX States).

### Each direction, individually — all the paths

Base for every link below:
`https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/`
— click a link to see that file on GitHub. To **run** a web prototype,
clone the repo and open the file in a browser (GitHub's file view shows
source, it doesn't render the page) — see the commands underneath the
table.

| # | Direction | Web prototype | Screenshots | Flutter file |
|---|---|---|---|---|
| 01 | Institutional Swiss Grid | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/01-institutional-swiss-grid/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/01-institutional-swiss-grid/screenshots) | [d01_swiss_grid.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d01_swiss_grid.dart) |
| 02 | Modern Academic Editorial | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/02-modern-academic-editorial/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/02-modern-academic-editorial/screenshots) | [d02_editorial.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d02_editorial.dart) |
| 03 | Neo-Brutalist Campus | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/03-neo-brutalist-campus/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/03-neo-brutalist-campus/screenshots) | [d03_brutalist.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d03_brutalist.dart) |
| 04 | Soft Spatial / Glass | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/04-soft-spatial-glass/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/04-soft-spatial-glass/screenshots) | [d04_glass.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d04_glass.dart) |
| 05 | Warm Human-Centered | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/05-warm-human-centered/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/05-warm-human-centered/screenshots) | [d05_warm.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d05_warm.dart) |
| 06 | Data Command Center | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/06-data-command-center/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/06-data-command-center/screenshots) | [d06_command.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d06_command.dart) |
| 07 | Minimal Native Productivity | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/07-minimal-native-productivity/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/07-minimal-native-productivity/screenshots) | [d07_minimal.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d07_minimal.dart) |
| 08 | Color-Coded Academic Atlas | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/08-color-coded-academic-atlas/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/08-color-coded-academic-atlas/screenshots) | [d08_atlas.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d08_atlas.dart) |
| 09 | Modern Financial Operations | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/09-modern-financial-operations/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/09-modern-financial-operations/screenshots) | [d09_finance.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d09_finance.dart) |
| 10 | Campus Wayfinding System | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/10-campus-wayfinding-system/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/10-campus-wayfinding-system/screenshots) | [d10_wayfinding.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d10_wayfinding.dart) |
| 11 | Cardless Information Architecture | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/11-cardless-information-architecture/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/11-cardless-information-architecture/screenshots) | [d11_cardless.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d11_cardless.dart) |
| 12 | Modular Bento Workspace | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/12-modular-bento-workspace/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/12-modular-bento-workspace/screenshots) | [d12_bento.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d12_bento.dart) |
| 13 | Accessible High-Contrast Utility | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/13-accessible-high-contrast-utility/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/13-accessible-high-contrast-utility/screenshots) | [d13_accessible.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d13_accessible.dart) |
| 14 | Playful Student Companion | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/14-playful-student-companion/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/14-playful-student-companion/screenshots) | [d14_companion.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d14_companion.dart) |
| 15 | Premium Institutional Suite | [web/index.html](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/ui-explorations/15-premium-institutional-suite/web/index.html) | [screenshots/](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/docs/ui-explorations/15-premium-institutional-suite/screenshots) | [d15_premium.dart](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/apps/ui-explorations/lib/directions/d15_premium.dart) |

### View a direction on the web — direct commands

Clone once, then open the file in your browser (macOS `open`,
Windows `start`, Linux `xdg-open`). No server, no network, system
fonts only. Use the dark-mode toggle and the reduce-motion checkbox in
the masthead. All 8 screens plus the states section are on the one
page; add `#s-fees` (or any anchor from the table above) to jump to
one screen.

```sh
git clone https://github.com/GeltraxGT/School-Everything.git
cd School-Everything

# D02, Fees screen directly (macOS — use `start` on Windows, `xdg-open` on Linux)
open Scratch-build/docs/ui-explorations/02-modern-academic-editorial/web/index.html#s-fees

# D09, dashboard directly
open Scratch-build/docs/ui-explorations/09-modern-financial-operations/web/index.html#s-overview

# D12, analytics directly
open Scratch-build/docs/ui-explorations/12-modular-bento-workspace/web/index.html#s-analytics
```

### View a direction in Flutter — direct commands

```sh
cd School-Everything/Scratch-build/apps/ui-explorations
flutter run          # pick a direction, then a flow
flutter test         # golden tests: 121/121
```

The app opens an index of all 15 directions. Tap one, then pick a
flow — the 9 flows in every direction are login, home, timetable,
attendance, results, fees, notifications, chat, and profile. Each
direction owns one file under `lib/directions/` (see the table above).
Goldens live in `test/goldens/` (4 per direction: login, home,
timetable, fees).

### Screenshots

Every direction's `screenshots/` folder holds 6 PNGs (click the
`screenshots/` link in the table above to see them on GitHub):
`web-desktop-light.png`, `web-desktop-dark.png`,
`web-desktop-full.png` (all 8 screens in one image),
`web-mobile-light.png`, `flutter-home.png`, `flutter-fees.png`.

## Backend — what it's built with

| Piece | Choice |
|---|---|
| Language | **Go 1.24** (`github.com/geltraxgt/school-everything/scratch-build`) |
| Shape | One process, **modular monolith**: each domain owns its handlers, logic, repositories, models, DTOs, validation, tests, and events; modules talk only through explicit contracts |
| Database | **PostgreSQL 16.15**, `pgx/v5`, 19 migrations, row-level security policies, transactional outbox (no Redis / Kafka / RabbitMQ / Elasticsearch — the target is 0.5 CPU / 512 MB RAM) |
| Realtime | `gorilla/websocket` — `/api/v1/ws`, per-action authorization, reconnect replay |
| Passwords | Argon2id (`golang.org/x/crypto`), refresh-token rotation + family revocation |
| API contract | OpenAPI 3.1, [`Scratch-build/api/openapi/openapi.json`](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/api/openapi/openapi.json) — v0.5.0-phase5, 274 paths, 400 operations; event schemas in [`Scratch-build/api/events/`](https://github.com/GeltraxGT/School-Everything/tree/main/Scratch-build/api/events) |
| Health | `GET /health/live`, `/health/ready`, `/health/startup` |
| Tests | Go **364 pass / 0 fail / 0 skip** (real DB, under both Asia/Kolkata and UTC); Flutter app 149 pass / 4 skipped; explorations app 121/121 |

Known limits, stated plainly: RLS is inert on the owner connection
(domain code must use tenant-scoped transactions); some rules are
service-level, not DB constraints; no MFA; in-memory login rate limit;
APK/web builds blocked in this sandbox; real-device behaviour
(biometric, push, deep links) is UNVERIFIED. Payments run through a
fake adapter only — no real gateway credentials anywhere in the repo.

### Run the backend — direct commands

Needs Go 1.24+ and PostgreSQL 16. (On this dev VM, Go lives at
`~/go-dist/go/bin/go` and Flutter at `~/flutter-sdk/bin/flutter` —
add them to `PATH` instead of installing.)

```sh
cd School-Everything/Scratch-build

# Needs PostgreSQL + DATABASE_URL. The server auto-runs migrations on
# start. Run it from this directory (or a subdirectory of it) — it
# walks up to find migrations/, otherwise it exits with
# server.database_unavailable.
go build -o /tmp/server ./cmd/server
DATABASE_URL='postgres://<user>:<password>@127.0.0.1:5432/<db>' /tmp/server
# Listens on :8080 by default (override with ADDR=:18080)

curl http://127.0.0.1:8080/health/ready
# {"status":"ok","db":"ready","modules":["identity","institution", ... "finance","analytics","audit", ...]}
```

Local PostgreSQL setup (provisioning, test role/database, and the
re-provision steps after a VM replacement wipes the cluster) is in
[`Scratch-build/docs/database/POSTGRES_SETUP.md`](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/docs/database/POSTGRES_SETUP.md).
Tests:

```sh
cd School-Everything/Scratch-build
export TEST_DATABASE_URL='postgres://scratch_test:scratch-test-only@127.0.0.1:5432/scratch_test'
go test -count=1 -p 1 ./...   # full suite; DB tests skip BLOCKED without the DSN
```

## How the pieces connect

There are two kinds of frontend here — only one of them talks to the
backend:

```text
15 design prototypes (web HTML + Flutter explorations app)
  └─ mock / sample data only (Greenwood High, Riya Singh 8-A)
  └─ NO backend connection — design references for picking a direction

Production Flutter app (Scratch-build/apps/mobile)
  └─ REST + WebSocket ──► Go backend (:8080)
        └─ PostgreSQL (state, outbox, queues)
```

**The prototypes do not connect to the backend.** The web prototypes
are static HTML and the explorations Flutter app has no HTTP code at
all — both run on fixed sample data so the designs can be judged on
their own. When a direction is selected, its tokens and patterns get
consolidated into the production design system; the unselected
directions stay in `docs/ui-explorations/` as a pattern library.

**The production app connects like this — direct commands:**

1. Start the backend (above) and check `/health/ready` — it must say
   `db: ready` with 18 modules.
2. Run the app with the backend URL. Default is
   `http://localhost:8080`; pass another host with a dart-define
   (release builds refuse plain HTTP — they require `https`):
   ```sh
   cd School-Everything/Scratch-build/apps/mobile
   flutter run --dart-define=API_BASE_URL=http://localhost:8080
   ```
3. Log in: `POST /api/v1/identity/auth/login` returns an access token
   (sent as `Authorization: Bearer …`) plus `HttpOnly` `session_id`
   and `refresh_token` cookies (ADR-015). The client keeps the cookies
   in memory, refreshes automatically on a 401, and sends a CSRF token
   on unsafe requests.
4. Everything the app shows comes from the OpenAPI contract
   ([`api/openapi/openapi.json`](https://github.com/GeltraxGT/School-Everything/blob/main/Scratch-build/api/openapi/openapi.json)):
   students, attendance, timetable, fees and invoices, hostel, library,
   transport, chat, notifications. Realtime updates arrive over
   `/api/v1/ws` with per-action authorization and reconnect replay.
5. Verify the round trip with curl, e.g. an unauthenticated call must
   be rejected, not 404:
   ```sh
   curl -s -o /dev/null -w "%{http_code}\n" http://127.0.0.1:8080/api/v1/finance/invoices
   # 401
   ```

## Old repos (cloned 2026-12-06 — NOT on GitHub)

In `all old-repos/`, cloned from `Geltrax69` with your logged-in GitHub
account (plain https clone failed — 4 of the 5 are private). They are
**reference only for feature discovery** — the scratch build copies no
implementation, data model, `.env`, Firebase file, key, upload, or
production data from them. `school-backend` and `school_app` contain
committed credential files; never copy, log, or push them. That folder
is local-only and is excluded from every push (see Push rule).

| Repo | Latest commit | Size |
|---|---|---|
| school-backend | `b880a050` 2026-12-02 — Add Jelly_Reports: QA reports for new clean school_BAckend | 73M |
| school-management | `a71b2be` 2026-09-22 — Add Test Marks performance analytics | 9.8M |
| school_app | `303fe00` 2026-05-10 — test | 250M |
| school_admin | `e058a1d` 2026-02-22 — Wire school logo upload in onboarding and update API types | 2.9M |
| Logs_Analyzer | `43fdd93` 2026-10-08 — docs: add UI screenshot to README | 1.2M |

Note: `school-backend` and `school_app` also exist as older copies under
`~/workspace/work/` — the copies in `all old-repos/` are the fresh clones.

## Push rule

Everything in this workspace pushes to
[`GeltraxGT/School-Everything`](https://github.com/GeltraxGT/School-Everything)
**except `all old-repos/`** — that folder is local-only and never pushed.
It holds the old Geltrax69 clones, including committed credential files.
Enforced by `.gitignore` and by `scripts/push-to-github.py`, which pushes
via the GitHub API with GeltraxGT (plain `git push` does not work for
GT repos). Remote SHAs differ from local ones (GitHub normalises dates
to UTC) — trees/content are identical; never "fix" that by force-pushing.

## Open questions

- Is this an umbrella that just links the projects above, or should the
  projects themselves move in here? (Scratch-build is already the new,
  single school app built from scratch — the umbrella question is still
  open for the older projects.)
- Which of the 15 design directions becomes the production design
  system? Pick one and Phase 6 part 2 starts from it.
