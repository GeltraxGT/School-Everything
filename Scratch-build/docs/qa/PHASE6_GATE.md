# PHASE 6 GATE — One Connected Product UI (brief §9)

Gate document for Phase 6 part 2, unit U8 (archive + QA gate).
Branch `gate-p6`, base local main `e4ba4cc` (remote main at U8 start
`afc7ab0`, 1,156 files, no `all old-repos/`). Every verdict below
carries the command and output that supports it. Nothing here is
claimed from a proxy: a test that was not run is recorded OPEN, and
the overall gate verdict is the coordinator's, from their own
verification, not this document's.

## Verdicts

| # | Brief §9 item | Verdict | Evidence |
|---|---|---|---|
| 1 | From Home, every tile reaches its detail screen in 1 tap, and back returns to Home | PARTIAL | `flutter test test/phase6_gate_test.dart` 19 pass / 1 skipped. All 7 parent tiles reach their detail in 1 tap. Back pops to the tab's own stack (fees detail → `/fees`, attendance → `/learning`, results detail → `/learning/results`, notice → `/messages/alerts`, chat → `/messages`); Home is one bottom-bar tap away. Two measured exceptions: the bus tile detail has no back at all (see OPEN below). |
| 2 | No screen title shows a mock label | MET | Same Flutter run. Home and the invoice detail render with no text matching `mock` (case-insensitive); the invoice detail title is `Invoice INV-2026-0114` and the result detail title is `Result · Half-yearly`. A source grep finds `mock` only in comments that state no mock data lives in production widgets. |
| 3 | Mobile ≤5 tabs for every role | MET | Same Flutter run. `tabsForRole` returns exactly 5 tabs for family, teacher, warden and driver, Home first, matching the brief §4.2 table. |
| 4 | Web SideNav shows only permitted items | MET | `npx playwright test` 52 passed, 1 fixme. Six role tests (parent, accountant, teacher, warden, preset admin, admin) assert the full visible/hidden matrix derived from `nav.ts` × the `permissions.ts` preset mirror; all pass first try. Items a role cannot access are absent from the DOM, not greyed out. |
| 5 | A parent session never renders school-wide or other-class figures | PARTIAL | Flutter: Home renders only the scoped child's figures (`₹6,000` once, no `Aarav`, no `school-wide` text); web: the parent students list shows exactly the one linked child (Asha Smoke, 1 row) and no `School-wide totals` text. The U5 parent-scope tests (`wiring_p6_test.dart`, `a parent session renders no school-wide figures`) are the same claim on the dashboard. PARTIAL because the backend own-scope narrowing is still the Phase 5 known limit: a parent is scoped by tenant + permission only, with no user-to-student linkage in the service, so the guarantee holds in the UI, not at the API. |
| 6 | No value duplicated on the same screen | MET (Home) | Same Flutter run. Every Home tile headline value (`90.0%`, `A · Rank 3`, `P1`, `₹6,000`, `Pickup pending`, `PTM 12 Dec`, `2 unread`) appears exactly once. The claim is Home-scoped; no whole-app duplicate-value sweep exists. |
| 7 | Deep link `/finance/invoices/INV-2026-0114` opens the same invoice on iOS, Android and web | OPEN | Web half MET: direct navigation to `/finance/invoices/<id>` renders the same detail as the drawer (`INV-000001`, `₹8,500`), proven by `invoice-drawer.spec.ts` and again by the gate spec. Mobile half OPEN: `DeepLink.parse` has no `finance` case, so the link falls back to `/home`; the gate test asserting the desired mapping is skipped with that reason. Web mobile-noun half OPEN: `/fees/invoices/:id` redirects to `/finance/invoices` and drops the id (see OPEN below). No real iOS/Android device check exists; the mobile evidence is widget tests only. |
| 8 | Light, dark and high-contrast pass contrast checks | MET (tokens) | `python3 packages/design-tokens/scripts/check.py` PASS: worst light 5.21:1, dark 5.68:1, high-contrast 6.26:1, every text pair above its bar (4.5:1 text, 3.0:1 large numerals). The Home bento goldens render in all three modes (`home_bento_golden_test.dart`). MET is token-level: no instrumented per-screen contrast measurement exists. |
| 9 | Dynamic type at 200% doesn't clip | MET (Home) | Same Flutter run. Home pumped under `TextScaler.linear(2.0)` renders all seven tiles with no exception (`tester.takeException()` is null). The claim is Home-scoped; no other screen was pumped at 200%. |
| 10 | Every screen has loading, empty, error and offline states | PARTIAL | Same Flutter run: the shared `ScreenStates` loading (skeleton, no spinner), 403 permission state, 500 error with correlation ID and retry, offline banner + offline error, and empty state all render; the invoice detail page renders its error state on a failed load. 19 files under `apps/mobile/lib/` use `ScreenStates`, and the web uses the shared states in `src/components/ui.tsx` (loading skeleton, empty, error with retry + correlation ID, no-permission). PARTIAL because "every screen" was not exhaustively proven per screen, and the teacher dashboard is an error state with no KPI row (gap 10, see OPEN below). No live offline (airplane-mode) check on a real device exists. |

## Verification numbers (branch `gate-p6`, base `e4ba4cc`)

- Go: `gofmt -l .` clean, `go vet ./...` pass.
- Go with a real DB: **364 pass / 0 fail** under `TZ=Asia/Kolkata`,
  **364 pass / 0 fail** under `TZ=UTC`
  (`TEST_DATABASE_URL` from `docs/database/POSTGRES_SETUP.md`,
  `go test -count=1 -v ./...`). Matches the 364/364 baseline.
- Go without `TEST_DATABASE_URL`: **141 pass / 223 skip / 0 fail**
  (DB tests skip BLOCKED, never counted as passing).
- Flutter mobile: `flutter analyze` no issues;
  `flutter test` **250 pass / 5 skipped** (231 baseline + 19 new gate
  tests; 4 baseline skipped + 1 gate skipped for the OPEN 9.7 test).
- Flutter explorations (archive-marked, untouched): `flutter analyze`
  no issues; `flutter test` **121/121**.
- Web: `npm run build` green (849.84 kB JS, chunk-size warning, no code
  splitting yet).
- Playwright (headless shell 1248, live Go backend on :8080 against
  `scratch_web`): **52 passed, 1 skipped (6.4m)** — 43 U7 tests + 9
  new gate tests run, 1 fixme skipped.
- Tokens: `check.py` PASS (see item 8).

## What is honestly OPEN (carried, not fixed)

These are outside the gate scope (gate-owned paths are the two
READMEs, `apps/mobile/test/`, `apps/web/tests/` and this document)
or need a backend decision. Each names the exact evidence.

1. **Back from the bus tile detail goes nowhere (item 1).**
   The trip detail `/campus/transport/trips/:tripId` is a top-level
   route outside the shell, so after tapping the bus tile there is
   no bottom bar and `router.pop()` throws
   `GoError: There is nothing to pop`. Measured by the gate test
   (`expect(router.canPop(), isFalse)` after tapping the transport
   tile). Fix: make the trip detail a branch child or give it an
   explicit back-to-Home action (U3-owned shell change).
2. **Back from a cross-tab tile detail pops to that tab's root,
   not directly to Home (item 1).** Measured in `bento_live_test`
   and again by the gate tests: fees detail → `/fees`, attendance
   → `/learning`, results detail → `/learning/results`,
   notice → `/messages/alerts`, chat → `/messages`. Home is one
   bottom-bar tap away. Returning directly to Home needs a shell
   change (U3-owned).
3. **Mobile deep link `/finance/invoices/INV-2026-0114` falls back
   to Home (item 7).** `DeepLink.parse` has no `finance` case and
   the router has no `/finance/invoices/:id` route, so the shared
   link opens Home. The gate test asserting the desired mapping is
   skipped with this reason. Fix: add the `finance` case to the
   parser and map it to `/fees/invoices/:id` (mobile lib change).
4. **Web `/fees/invoices/:id` redirect drops the id (item 7).**
   `App.tsx` redirects to `/finance/invoices` without the id, so
   a shared mobile link lands on the unfiltered list. The gate
   spec carries this as a `test.fixme` with the desired behaviour.
   Fix: redirect to `/finance/invoices/:id` (web App change).
5. **Teacher dashboard is a generic 403 error state with no KPI
   row (gap 10, item 10).** The dashboard calls the academic
   analytics dashboard, which 403s for teachers (no
   `analytics.dashboard.read`); the error text does not name the
   missing permission. Proven by `kpi-teacher.spec.ts` and again
   by the gate spec (`error-state` visible, `kpi-row` count 0).
   The KPI destinations themselves were verified by direct
   navigation in U7.
6. **The 9 web backend gaps in `apps/web/README.md`.** (1) No
   preset grants any campus permission, so the Campus nav group
   hides for every preset role including warden. (2) Preset admin
   lacks `students.record.read`, `finance.invoice.read`,
   `attendance.mark`, `assessment.marks.enter`. (3) Teacher preset
   cannot read its own timetable. (4) Accountant cannot read
   analytics dashboards. (5) `/me` omits permissions for preset
   roles (client carries the `roles.go` mirror stopgap). (6) `GET
   /hr/staff` returns 404 plain text, not the error envelope.
   (7) No time-series endpoints for trend/aging charts. (8) `GET
   /institution/config` is OPEN to all authenticated users
   (verified live: warden and accountant both get 200). (9) No
   role-management endpoint; web write UI is missing (messages
   read-only, settings read-only, roles read-only).
7. **Missing endpoints behind Home tiles (item 1/6 detail).**
   Results tile shows no rank total (no class-size endpoint),
   timetable tile shows times not subject name (no subject-name
   endpoint), bus tile shows no delay (no live-trip/position
   endpoint). A tile is omitted, never faked, when its read fails.
8. **No real-device or live-browser claims.** All mobile evidence
   is widget tests; all web evidence is headless shell 1248.
   Dynamic type was checked on Home only; contrast was checked at
   token level, not per rendered screen; offline was checked at
   widget level, not with a real network drop.

## Archive

`apps/ui-explorations` is archive-marked, not deleted. The note at
the top of `Scratch-build/apps/ui-explorations/README.md` states
the 15 directions are superseded by the single connected product
(tokens in `packages/design-tokens/`, Flutter `apps/mobile`, web
`apps/web`), kept for reference only, with no new work; the main
`README.md` carries the same one-line note in the 15-directions
section, linking to the archive note. No file under
`apps/ui-explorations/` or `docs/ui-explorations/` was moved,
edited or deleted. Deletion still needs the user's explicit word.

## Done / In progress / Left

- Done: archive notes in both READMEs; Flutter gate tests
  (`apps/mobile/test/phase6_gate_test.dart`, 19 pass / 1 skipped);
  Playwright gate spec (`apps/web/tests/phase6-gate.spec.ts`, 9
  passed / 1 fixme skipped); this gate document; full verification
  numbers above.
- In progress: none.
- Left: the 8 OPEN items above, for the coordinator / owning units
  (shell, mobile deep links, web redirects, backend permission
  presets and endpoints); the coordinator's own verification and
  the overall gate verdict.

## Follow-up — fix-up of the 4 open items (2026-12-08)

User-approved 2026-12-08 10:29 IST ("Fix the 4 open items now").
Scope was exactly the 4 open §9 items: (1) back navigation,
(7) invoice deep link, (5) backend parent-scope narrowing,
(10) teacher dashboard. The 9 U6 backend gaps and the missing
endpoints stayed out of scope unless one blocked an item, in
which case the fix-up reports it and does not build it.

Units (all landed on main; coordinator-owned verification below,
not worker claims): U1 pilot — PostgreSQL re-provision after the
11th VM replacement + baseline re-verify (commit `8d6df74`);
U1b — `helpers.ts` seed ids after the `scratch_web` re-seed
(commit `1b33829`); U2 item 3 — backend parent scope (commit
`5898867`, merged `0d191a5`); U3 item 1 — back navigation
(commit `490e671`, merged `e607b17`); U5 item 4 — teacher
dashboard (commit `03a676f`); U4 item 2 — invoice deep link
(commit `1f9aa36`, merged `31f1563`). A 12th VM replacement
hit mid-verification (~11:41 IST, uptime 3 min); the coordinator
re-provisioned PostgreSQL directly and rebuilt `scratch_web`
again (see `docs/database/POSTGRES_SETUP.md`, 12th note), and
`helpers.ts` was updated to the new seed ids
(`0136bb41-...` / `35d9a21e-...`) as part of this gate unit.

### New verdicts

| # | Brief §9 item | Verdict | Evidence |
|---|---|---|---|
| 1 | From Home, every tile reaches its detail screen in 1 tap, and back returns to Home | MET | `flutter test` 259 pass / 4 skipped on merged main. All 7 parent tiles assert tap → detail → back → Home. Root cause was `context.go(destination)` in the tile handler, which rebuilds the stack as tab root + detail; the fix is one behavior line, `context.push(destination)`, keeping Home underneath. The trip detail keeps its top-level route and gains its back via push, not a move inside the shell. In-tab back still returns to the tab root (proven). Behavior note, not a defect: a pushed detail leaves the go_router location at `/home` (imperative pushes are not reflected in the URL); detail assertions use the page on screen. Headless widget tests only. |
| 5 | A parent session never renders school-wide or other-class figures | MET | Go 368/0/0 (both TZs). The linkage already existed (migration 0005: `guardians.user_id` + `guardian_relationships` + `students.user_id`); the fix adds the two missing enforcements: `identity.MembershipIsOwnScoped` (a membership is own-scoped only when every role normalizes to `parent` or `student`) and a published `students.VisibleStudentIDs` interface consumed via `WithStudentScope` by attendance, assessment and finance. 4 new tests pass (`TestUnlinkedParentSeesNothing`, `TestParentAttendanceSummaryNarrowing`, `TestParentReportCardsNarrowing`, `TestParentFinanceNarrowing`); cross-family reads return 404, never 403; lists return only linked children; an unlinked parent sees nothing (fail closed). Conversations/inbox were already membership/user scoped. Limits, honestly: transport assignments/routes and timetable reads were NOT own-scoped — a parent preset holds no `transport.*` / `academics.*` permission, so the API refuses those reads with 403 today, but a future custom role granting them would read tenant-wide. Finance refunds/ledger/balances/overdue likewise rely on the parent preset lacking those permissions. Custom guardian-like roles need a permission-level marker, not a role-name check. No RLS change; own-scope is service-layer. |
| 7 | Deep link `/finance/invoices/INV-2026-0114` opens the same invoice on iOS, Android and web | MET | Flutter 259/4; Playwright 58 passed / 0 skipped. `DeepLink.parse` gains an `invoiceDetail` kind for both `finance/invoices/:id` and `fees/invoices/:id` (custom scheme + https app links; id from `segments[2]`); `locationForDeepLink` maps it to `/fees/invoices/:id`. Web `/fees/invoices/:id` now redirects to `/finance/invoices/:id` preserving the id (`FeesInvoiceRedirect` + `useParams`). The skipped gate 9.7 test is un-skipped on both surfaces and green. The literal `INV-2026-0114` still has no live record; the tests use the real seeded `INV-000001` (`35d9a21e-...`). No real-device check exists; the mobile half is proven by unit/router tests only. |
| 10 | Every screen has loading, empty, error and offline states | PARTIAL | Playwright 58/0. The teacher dashboard renders its KPI row (gap 10 fixed at UI level): Attendance unmarked (attendance sessions), Marks due (`marks_open` assessments), Messages (inbox) — each with a live value and a drill-down; today's timetable and heatmap sections present; the generic error state is load-failure-only (retry + correlation ID); loading skeleton, empty and API-offline states proven in the spec. PARTIAL because: My classes today stays a dash naming the missing permission and the timetable section shows the permission error — the timetable list still 403s for teachers on backend gap 3 (`academics.timetable.manage`), which was out of scope and is NOT fixed here; the heatmap table path (Marked / Not marked cells) is unproven against real session data (zero sessions seeded); and "every screen" was not exhaustively proven — mobile `ScreenStates` were not covered in this unit and web per-screen coverage is the teacher dashboard plus the destinations' empty states. Contrast remains token-level only (`check.py` PASS: worst light 5.21:1, dark 5.68:1, high-contrast 6.26:1). |

Items 2 (no mock labels), 3 (≤5 tabs), 4 (web SideNav permitted
items), 6 (no duplicated value on Home), 8 (contrast, tokens),
9 (dynamic type 200%, Home) keep their part-2 verdicts; nothing
in the fix-up changed them, and the suites covering them are
green on merged main.

### Overall gate verdict: PARTIAL, not MET

Three of the four open items are MET (1, 5, 7). Item 10 stays
PARTIAL: the teacher dashboard is no longer a generic error
state, but My classes today + the timetable section are blocked
on backend gap 3, the heatmap table path is unproven, and
per-screen states are not exhaustively proven. For a MET gate
the remaining work is: (a) backend gap 3 — grant the teacher
preset a timetable read (a backend preset decision, out of
scope here); (b) seed attendance sessions and prove the
heatmap table path; (c) an exhaustive per-screen
loading/empty/error/offline proof (mobile `ScreenStates` +
remaining web screens).

### Coordinator verification numbers (merged main `0d191a5` + `helpers.ts` seed ids)

- Go: `gofmt -l .` clean, `go vet ./...` pass.
- Go with a real DB (fresh `scratch_verify`): **368 pass / 0
  fail / 0 skip under `TZ=Asia/Kolkata`, 368 / 0 / 0 under
  `TZ=UTC`** (`go test -count=1 -p 1 -v ./...`). The known
  `TestWSReadEventBroadcast` timing flake did not appear in
  either run.
- Go without `TEST_DATABASE_URL`: **141 pass / 227 skip /
  0 fail** (the +4 skips are U2's 4 new DB tests).
- The 4 new parent-scope tests pass by name in the IST run.
- Flutter mobile: `flutter analyze` no issues;
  `flutter test` **259 pass / 4 skipped**.
- Flutter explorations (archive-marked, untouched):
  `flutter analyze` no issues; `flutter test` **121/121**.
- Web: `npm run build` green.
- Playwright (headless shell 1248, live Go backend on :8080
  against rebuilt `scratch_web`): **58 passed, 0 skipped**.
- Tokens: `check.py` PASS.
- Live smoke on a built binary from the module root (:18099
  `/health/ready` 200, db ready, 18 modules; unauthenticated
  finance invoices 401; unauthenticated WS 401).

### Done / In progress / Left (fix-up close)

- Done: all 4 items worked; 3 MET (1, 5, 7), 1 PARTIAL (10);
  `helpers.ts` seed ids updated for the rebuilt `scratch_web`;
  `tests/README.md` gap-10 text + seed ids updated;
  `POSTGRES_SETUP.md` 12th re-provision note; this follow-up
  section; full verification numbers above.
- In progress: none. No workers running.
- Left: backend gap 3 (teacher timetable read) as the blocker
  for item 10's last KPI; heatmap table proof with seeded
  sessions; exhaustive per-screen states proof; the 9 U6
  backend gaps (incl. `/institution/config` open to all
  authenticated users) and the missing endpoints (live
  trip/position, rooms list, report-card by id) remain
  out of scope, as before.

## Follow-up — final gate work, item 10 (a)/(b)/(c) (2026-12-08)

User decision 2026-12-08 ~15:50 IST (tapped "Go — option (i),
the narrower read"). Scope was exactly: (a) backend gap 3 with
option (i) — let the timetable READ accept
`academics.structure.read`, which teachers already hold (do NOT
grant `academics.timetable.manage` — option (ii), not chosen);
(b) seed attendance sessions and prove the heatmap table path;
(c) exhaustive per-screen loading/empty/error/offline proof
(mobile `ScreenStates` + web shared states). Out of scope: the
other 8 backend gaps, the missing endpoints, option (ii), and
any teacher-dashboard redesign beyond what (a)–(c) need.

Units (all landed on main; coordinator-owned verification below,
not worker claims): U1 pilot — PostgreSQL re-provision after the
13th VM replacement + baseline re-verify (commit `edba98f`,
remote `a88446aa`); U2 gap 3 — timetable read accepts either
permission (commit `3083572`); U2b — `kpi-teacher.spec.ts` 11/0
+ nav/permissions updates (commit `afbc01a`); U2c — gate 9.10
assertion replaced, teacher nav test moved (commit `7bcd63e`);
U2d — 403 body names both permissions + new test (commit
`32c0f00`); gap-3 stack merged and pushed, remote `43ed4c03`
(gap 3 MET); U3 heatmap — seed restructured, two Grade 8
sessions, gate 9.10 asserts 2 "Not marked" cells (commit
`5fe52c7`); U3b — POST `/api/v1/attendance/sessions/{id}/close`
+ OpenAPI path (commit `404ab3a`); U3b2 — contract counts
274/400 → 275/401 (commit `96d0e67`); U3b+U3b2 merged and
pushed, remote `efe89307`; U3c — seed closes the 2026-12-07
session via HTTP, gate 9.10 asserts 1 Marked + 1 Not marked,
kpi-teacher empty-state tests updated (commit `0e61efc`,
remote `ae674662`); U4a mobile states — 109 proof tests, 20 lib
files converted (commit `c68cd6d`, remote `c9b690ee`); U4a2 —
+21 tests, SessionsPage harness, TenantSelect empty converted
(commit `857f643`, remote `fdbeb530`); U4b web states — 34
tests in a new spec + 5 missing-state fixes (commit `118f338`,
remote `18e75cca`); U4c states-fix — dashboard error retry,
login correlation ID, RequireAuth skeleton (commit `ad8c21c`,
remote `b23c694d`); U5a — PostgreSQL re-provision after the
15th VM replacement + baseline re-verify (commit `e954f40`);
U4d section-corr — correlation ID on per-section error states
(commit `4437d24`, merged main). Two more VM replacements hit
during this work (14th ~12:04 IST mid-U3c, 15th ~19:32 IST
mid-U5-verification, killing the coordinator's full Playwright
run at ~16.6 min); both were recovered from inside the units,
see `docs/database/POSTGRES_SETUP.md` 14th/15th notes. The
`web_smoke` role password was reset fresh at each
re-provision/verification (run-time use only, never recorded).

### New verdicts

| # | Brief §9 item | Verdict | Evidence |
|---|---|---|---|
| 10(a) | Backend gap 3: teacher timetable read | MET | `internal/domains/timetable/service.go`: `requireAnyPermission` helper; `ListSlots` + `GetSlot` accept `academics.timetable.manage` OR `academics.structure.read`; all 7 write paths stay manage-only. 5 new Go tests (4 in U2, 1 in U2d naming both permissions in the 403 body). Live curl: teacher list 200 (0 slots in `scratch_web`), teacher write 403 naming manage alone, parent 403 naming both permissions. Dashboard gap-3 copy + OpenAPI read descriptions + `x-required-permission` updated. Option (ii) was not built. |
| 10(b) | Heatmap table path with seeded sessions | MET | `seed-smoke-data.mjs` seeds two Grade 8 sessions (2026-12-07 09:00, marked then closed via the HTTP close endpoint; 2026-12-06 09:00, scheduled) and is idempotent (re-runs are exact no-ops). Gate 9.10 asserts exactly 1 Marked + 1 Not marked cell in the Grade 8 heatmap row; the 2 `kpi-teacher` empty-state tests now assert the seeded reality (sessions table 2 rows; heatmap 1+1). The close endpoint (U3b) is `POST /api/v1/attendance/sessions/{id}/close`, gated on `attendance.mark`, scheduled→closed and open→closed, double close 409 `attendance.session_closed`, mark after close 409, cross-tenant 404; no event emitted (none covers session close). OpenAPI 275 paths / 401 ops. |
| 10(c) | Every screen has loading, empty, error and offline states | MET | Mobile: proof file `apps/mobile/test/screen_states_proof_test.dart` now 144 tests (130 from U4a/U4a2 + 14 section-correlation-ID tests from U4d); `flutter test` 403 pass / 4 skipped. Every data screen's loading skeleton, empty, error (message + retry + correlation ID) and offline states are proven; per-section `SectionPlaceholder` errors now render `Reference: <id>` (Fees 4, Hostel 5, Library 4, Facilities 1 via existing delegation; Transport has no per-section error state — page-level only, already proven). Web: `apps/web/tests/screen-states.spec.ts` 35 tests covering all 41 routes in `App.tsx` (inventory in the spec header); every list screen proven via `?q=` empty, live 500 + envelope + echoed correlation ID, abort-offline with retry + recovery; dashboard error retry + recovery, login correlation ID (live probe: wrong-password login returns 401 with `X-Correlation-Id` header), and RequireAuth skeleton proven in U4c. Full Playwright 93 passed / 0 failed (58 pre-existing + 35 new). Contrast remains token-level only (`check.py` PASS: worst light 5.21:1, dark 5.68:1, high-contrast 6.26:1). No real-device check exists; mobile is headless widget tests, web is headless Playwright. |

Recorded limitations (carried findings, not gate-blockers — the
state system is complete; these sit outside it or are
unreachable by construction): mobile — 5 unreachable/dead empty
branches (2 from U4a2 + 3 from U4a: preferences "No
preferences", RolePicker "No role on this account", StudentDetail
/ RouteDetail / PayPage dead branches), no per-screen 403 widget
tests (403 proven at component level in the gate test),
Login/Lock loading stays the submit-button spinner (proven
mid-flight — an action indicator, not a data-loading state),
Splash/CampusPage/ProfilePage N/A (splash is itself the loading
indicator; static/sync screens), Hostel `room` sub-error
unproven (needs a seeded active allocation; same shared code
path as 8 proven keys), offline section states carry no
correlation ID by construction (no server round-trip; web
offline shows a client-generated UUID instead — noted
inconsistency), Fees balance-card and Transport inline error
texts are content-level degradation showing the plain message,
not state widgets. Web — `/tenant` and `/admin/roles` N/A (no
fetch, render-only), detail-page empty branches unreachable
(missing record 404s into the error state), message-thread inner
list unproven (no seeded conversation; creating one is a write),
analytics/admin-settings empty unreachable (200-null never
returned), dashboard offline steps recover via reload rather
than the retry button (retry present, not exercised there),
login offline `Reference:` is the client-generated request UUID.

Product/backend findings awaiting the user's decision (not
states gaps — the error states are proven): the results page can
never render a list (`GET /api/v1/assessment/report-cards`
400s without `student_id` + `term_id` UUIDs and the page has no
picker for them; needs a filter UI or endpoint default); the
student-detail Guardians section renders blank names (endpoint
returns relationship rows without names; needs endpoint embed or
page fetch). The 9 U6 backend gaps (incl.
`/institution/config` open to all authenticated users) and the
missing endpoints (live trip/position, rooms list, report-card
by id) remain out of scope, as before.

Items 1, 2, 3, 4, 5, 6, 7, 8, 9 keep their part-2 / fix-up
verdicts; nothing in this work changed them, and the suites
covering them are green on merged main.

### Overall gate verdict: MET

All three parts of item 10 are MET ((a) gap 3, (b) heatmap,
(c) per-screen states), and items 1, 5, 7 were already MET in
the fix-up. The Phase 6 part 2 gate — "One Connected Product
UI" brief §9 — is MET.

### Coordinator verification numbers (merged main `4437d24`)

- Go: `gofmt -l .` clean, `go vet ./...` pass.
- Go with a real DB (rebuilt 15th-round cluster):
  **374 pass / 0 fail / 0 skip under `TZ=Asia/Kolkata`,
  374 / 0 / 0 under `TZ=UTC`** (`go test -count=1 -p 1 -v
  ./...`). The known `TestWSReadEventBroadcast` timing flake
  appeared once in the first UTC run ("timed out waiting for
  matching event") and the full UTC re-run gives 374 / 0 / 0.
  (Run on main `e954f40`; U4d touches Flutter files only, so
  the Go tree is identical on `4437d24`.)
- Go without `TEST_DATABASE_URL`: **141 pass / 0 fail /
  233 skip** (BLOCKED skips, as expected).
- Flutter mobile: `flutter analyze` no issues;
  `flutter test` **403 pass / 4 skipped** (389 + 14 new
  section-correlation-ID tests; coordinator re-ran in the U4d
  worktree before landing: analyze clean, new tests 14/14 by
  name, full suite 403/4).
- Flutter explorations (archive-marked, untouched):
  `flutter analyze` no issues; `flutter test` **121/121**.
- Web: `npm run build` green.
- Playwright (headless shell 1248, live Go backend on :8080
  against rebuilt `scratch_web`): full suite **93 passed /
  0 failed** per the U5a worker on the rebuilt cluster (58
  pre-existing + 35 in `screen-states.spec.ts`). The
  coordinator personally re-ran 69/69 on merged main (U4c
  dashboard retry 3/3, correlation-ID grep 7/7, RequireAuth
  1/1, gate + kpi-teacher 21/21, other six specs 37/37) plus
  seed no-op and live smoke; the remaining 24 screen-states
  tests are byte-identical to the U4b 34/0 coordinator run.
  (Run on main `e954f40`; U4d touches Flutter files only, so
  the web tree is identical on `4437d24`.)
- Tokens: `check.py` PASS (worst light 5.21:1, dark 5.68:1,
  high-contrast 6.26:1).
- Live smoke on a built binary from the module root
  (`/health/ready` 200, db ready, 18 modules; unauthenticated
  finance invoices 401; unauthenticated WS 401; admin login
  200).
- OpenAPI: 275 paths / 401 ops (after the close endpoint).

### Done / In progress / Left (final gate close)

- Done: item 10 (a), (b), (c) all MET with the evidence above;
  overall Phase 6 part 2 gate MET; `POSTGRES_SETUP.md` 13th,
  14th, 15th re-provision notes; this follow-up section; full
  coordinator verification numbers above.
- In progress: none. No workers running.
- Left: the two product/backend findings awaiting the user's
  decision (results-page filter UI or endpoint default;
  guardians endpoint embed or page fetch); the 9 U6 backend
  gaps and the missing endpoints remain out of scope; no
  real-device check exists (headless only); contrast is
  proven at token level only.
## Follow-up — post-gate fix run, both findings (2026-12-09)

The user chose "Both" on 2026-12-09 ~13:46 IST. The gate stays MET
regardless; these are post-gate polish, not gate items. Units: U1
pilot (16th + 17th re-provision + re-verify), F2 Guardians embed,
F1 Results port, F3 screen-states Results entry.

### Finding 1 — Results page can never list: PARTIAL

The web Results page is now a standalone page (student picker
auto-selects the first visible student, term picker defaults to the
active term, report cards fetched with student_id + term_id), ported
from the mobile flow; no endpoint default was built. Seed gained
idempotent `seedReportCards` (Term 1 active + Term 2, SMK-MATH,
second student Ravi Smoke SMK-0002 with no guardian link, three
published assessments; Asha 85 Term 1, Ravi 60 Term 1, Asha 70
Term 2). `results.spec.ts` 4/4: list renders for staff with both
pickers pre-filled, switching either picker re-filters (85 to 70
across terms, 85 to 60 across students and back), and as parent the
student picker shows exactly 1 option, Asha Smoke (SMK-0001).
PARTIAL because of the PARENT TERMS GAP: `GET /terms` needs
`institution.profile.read`, which the institution overlay grants to
every staff role but not to parent/student, so for parents the term
picker stays disabled behind a per-section error. The gap predates
the port (the mobile flow fails at the same call). The parent can
still read a report card given a term id (verified 85 percent rank
1 by direct call). The fix is backend-side (grant family roles a
terms read or add a scoped terms read) — a permission decision for
the user, not taken here.

### Finding 2 — Guardians show blank names: MET

One inner join to `guardians` in `ListStudentGuardians` plus a new
`scanRelationshipWithGuardian`, four additive `omitempty` fields on
`GuardianRelationship` (no field renamed or removed), OpenAPI schema
+ dated note (version stays `0.5.0-phase5` because
`contract_test.go` asserts it). New Go test
`TestStudentGuardiansEmbedGuardianNames` (HTTP-level, literal
values, original link fields asserted intact) and new Playwright
spec `guardians.spec.ts` (2 passed: renders `Smoke Parent`,
`parent@smoke.test`, `9876500001`, and asserts zero requests to
`/api/v1/guardians` while the section renders). `Students.tsx` was
not changed — it already rendered the four fields. `GET
/api/v1/guardians` needs no embed: it uses the separate
`ListGuardians` path returning `Guardian`, which already carries
names.

### Screen-states Results entry (F3)

The `screen-states.spec.ts` Results entry moved from `liveError` to
the normal list coverage: loading delays the report-cards endpoint
and settles on the table; empty is live via a no-marks Term 3
seeded with none; error fails the report-cards endpoint with a 500
plus correlation ID and retry recovers; offline aborts it and retry
recovers. Full spec 35/35. Seed note from F3: `marks.student_id`
has no foreign key to `students`, so FK-based id renames miss it —
2 `marks` rows were corrected in the seed data only; any future id
rename must also cover the non-FK `student_id` columns (`marks`,
`mark_corrections`, `roster_memberships`, `attendance_records`,
`attendance_corrections`).

### Coordinator verification numbers (merged main `299dd2a`)

- Go: `gofmt -l .` clean, `go vet ./...` pass.
- Go with a real DB (recreated `scratch_test` after the 18th
  re-provision; F3 had rebuilt only `scratch_web`): **375 pass /
  0 fail / 0 skip under `TZ=Asia/Kolkata`, 375 / 0 / 0 under
  `TZ=UTC`** (`go test -count=1 -p 1 -v ./...` IST, `-p 1`
  UTC). The known `TestWSReadEventBroadcast` timing flake did not
  appear in either run.
- Go without `TEST_DATABASE_URL`: 141 pass / 0 fail / 233 skip
  (BLOCKED skips, as expected; the +1 skip over the gate-10 count
  is the new guardians test).
- Flutter mobile: `flutter analyze` no issues; `flutter test`
  **445 pass / 4 skipped** (403 at gate MET + 42 from the restyle
  program's mobile-nav work, which landed on main meanwhile).
- Flutter explorations (archive-marked, untouched): `flutter
  analyze` no issues; `flutter test` **121/121**.
- Web: `npm run build` green.
- Playwright (headless shell 1248, live Go backend on :8080
  against rebuilt `scratch_web`, seed no-op): full suite **104
  passed, 6 skipped, 0 failed** (29.1m). The 6 skips are the
  restyle program's `component-gallery.spec.ts`, skipped by design
  when `COMPONENT_GALLERY_URL` is unset. New specs in the count:
  `results.spec.ts` 4, `guardians.spec.ts` 2, `screen-states.spec.ts`
  35 (was 35 at gate MET; the Results entry is re-pointed, not
  added).
- Live smoke on a built binary from the module root (`/health/ready`
  200, db ready, 18 modules; unauthenticated finance invoices 401;
  unauthenticated WS 401; admin login 200).
- OpenAPI: 275 paths / 401 ops (unchanged count; four additive
  GuardianRelationship properties).

### Done / In progress / Left (post-gate fix close)

- Done: finding 2 MET; finding 1 ported and proven for staff
  roles, PARTIAL on the parent terms gap; screen-states Results
  entry re-pointed and green; `POSTGRES_SETUP.md` 16th re-provision
  note (17th and 18th replacements recorded in the U1/F3 reports
  and this section).
- In progress: none. No workers running.
- Left: the parent terms-read decision (grant family roles a terms
  read vs a scoped terms read) is the one open item from this run;
  the 8 other U6 backend gaps (incl. `/institution/config` open to
  all authenticated users) and the missing endpoints (live
  trip/position, rooms list, report-card by id) remain out of scope;
  no real-device check exists (headless only); contrast is proven
  at token level only.

## Follow-up — parent terms gap: broad grant STOPPED (2026-12-09 ~18:51 IST)

The user decided "grant family roles a terms read" (18:28 IST). A terms
program was spawned to add `institution.profile.read` to the parent +
student presets. It did NOT land the grant.

### Audit (coordinator's own reading, independently reproduced by pilot terms-U1)

`institution.profile.read` gates 12 reads, all tenant-scoped, all
read-only: `GetSessionTenant` (institution profile),
`ListCampuses`/`GetCampus`, `ListAcademicYears`/`GetAcademicYear`,
`ListTerms`/`GetTerm`, `ListHolidays`/`GetHoliday` (all
`internal/domains/institution/calendar.go`), assessment
`ListSchemes`/`GetScheme` (grading schemes), and `GetConfig` —
`GET /api/v1/institution/config` (`service.go:542-543`, via
`module.go:84` → `handlers.go:247`). `GetConfig` returns the full
tenant config sections blob via `sectionsIntoConfig`
(`service.go:517-538`): `academic_calendar`, `academic_structure`,
`branding`, `communication`, `finance`, `grading`, `hostel`,
`identity`, `notifications`, `plans_and_limits`, `policies`, plus
`modules_enabled`, `config_version`, `updated_by_user_id`. Sections
are free-form JSON: `UpdateConfig`'s `addSection`
(`service.go:593-603`) validates only that each section is a JSON
object — no key allowlist. `GetConfig` has no own-scope filtering;
`requireSessionTenant` (`service.go:198-206`) checks only
active-tenant membership plus the permission, and
`MembershipIsOwnScoped` is never consulted by any of the 12 reads.
Config history requires `institution.audit.read`, not `profile.read`,
and is not exposed by the grant. The parent and student presets hold
no `profile.read` in either the identity table (`roles.go`) or the
institution overlay (`service.go:100-120`, staff roles only).

### Why the grant stopped

Granting `profile.read` to parent/student would newly give every
parent and student read access to the entire tenant configuration —
staff-only administrative configuration, including the finance,
identity, communication and notifications sections — present and
future, since any admin with `config.manage` can store arbitrary JSON
there. That is the pre-existing U6 gap (8): `GET /institution/config`
is already too broadly readable, and the grant would widen it to
families. Current stored section contents are benign (seed is `{}`),
so the stop is structural, not a live leak. Two further findings:
assessment's `requirePermission` uses `identity.HasPermission` only
and never consults the overlay, so teachers cannot list grading
schemes today while the grant would unlock them for families as a
side effect; and `TestHasPermissionInstitutionPresets` asserts the
student does NOT hold `profile.read`, so the grant as described
would break that test. A silent over-grant is worse than an unlanded
fix.

### Pilot verification (terms-U1, no code changes, no push)

Baselines on current main (fresh DB `scratch_verify_terms`): Go
375/0/0 under BOTH TZ=Asia/Kolkata and TZ=UTC (no-DB 141/0/234);
Flutter mobile analyze clean, 453/4; explorations 121/121; web build
green; live smoke ready 200 (18 modules), unauth finance/WS 401,
admin login 200. Playwright BLOCKED (no number): :8080 is owned by a
restyle worker's server (restyle-web-shell, not a current-main
build). Live probe (pilot's server): parent login 200; parent GET
`/institution/config`, `/institution/tenant`,
`/assessment/grading-schemes` all 403 today. Coordinator re-read the
decisive code paths and confirms the audit; the live probe was not
re-run by the coordinator because the `web_smoke` password rotated
again under the running restyle program and resetting it would break
its servers.

### Done / In progress / Left (terms program close)

- Done: audit complete, broad grant STOPPED before landing; nothing
  pushed for this program; TRACK.md updated.
- In progress: none. No workers running.
- Left: the Results finding stays PARTIAL on the parent terms gap.
  Proposed alternative for the user: a scoped terms/calendar read
  (new permission for calendar reads only) or section-filtered
  `GetConfig` for family roles. The gate stays MET.

## Follow-up — Soft Lavender Campus restyle (CHANGES.md), post-gate direction change (2026-12-09)

The user pasted a new UI direction on 2026-12-09 ~14:04 IST ("Soft Lavender Campus", 7 reference screens; borrow patterns, never brands). The gate stays MET: this is a post-gate direction change, not a re-gate. Nothing below changes an API call, a permission, or a backend preset; the restyle units touched UI surfaces only. Work landed on main as restyle commits U1 through U12 plus U12b (tokens, widgets, navigation, Home, Pay, lists, steppers, images, final pass); the coordinator verified each landing on the rebased tree. Verification numbers for the final tree are at the end of this section.

### Per-section verdicts

| Section | Verdict | Evidence |
|---|---|---|
| Tokens | MET | `lavender` + `lavenderDark` in `tokens.json`, generator deterministic (zero diff on re-run), `check.py` PASS (worst lavender 4.80:1, lavenderDark 4.64:1), Hanken Grotesk bundled on both surfaces (no network fonts), lavender the default on both surfaces. Gradient-CSS bug found and fixed in the program (generator emits 8-digit AARRGGBB stops as `rgba()` for CSS; Dart was already correct). Tailwind-theme bug found and fixed (the `@theme` fragment no longer emits `--color-*`, so `[data-theme]` blocks win). Legacy `light` / `dark` / `highContrast` modes kept by design. |
| Navigation | MET | Mobile: `FloatingPillNav` replaces the 5-tab bar (4 icon-only items per role, Me moved to the top-right initials avatar, bell opens the Alerts sheet, `+` opens the role quick-action sheet; `StatefulShellRoute` kept). Web: search-first shell (SearchScope + scope dropdown + ⌘K palette, Explore ▾ mega menu from role-filtered `nav.ts` groups, bell + avatar + context-aware `+ New`, 1280px max width). `docs/NAV_MAP.md` was re-verified against the code in the final pass (every route in `app_router.dart`, `App.tsx` and `nav.ts` present; 9 stale rows fixed, incl. the gap-3 timetable roles, the `/fees/invoices/:id` redirect now preserving the id, and the `/me` entry point moving from tab to avatar). |
| Mobile screens | MET | Home is "My Children" (one `ObjectCard` per child, 4 health bars, hero promo, feed; every card/bar/row deep-links through `app_router.dart`). Pay is feed → invoice preview + bottom sheet → Pay (idempotency key kept). Upload document is a real route with capture review + action dock. Stepper flows (onboarding, link-child, admission with real POST, out-pass, apply leave, post notice) share one scaffold + `VerticalStepper`. `flutter analyze` clean; `flutter test` 456 pass / 4 skipped (480 at U11 minus 24 tests deleted with the dead pre-lavender bento Home in the final pass; no behaviour lost, the live Home is the lavender DashboardPage). |
| Web shell | MET | Letter sidebar removed; header is logo · SearchScope · Explore ▾ · bell + unread badge · initials avatar · `+ New` pill. Dashboard rebuilt (greeting, urgent-item hero per role, 4 KPI cards with unchanged destinations, chart cards, Approvals/Activity feed). All three §4.3 fixes landed: footer renders nothing when `tenant_name` is undefined; invoices no longer stick on skeletons after hard reload (single-flight bootstrap + refresh); "Attendance today 0.0%" with 0 sessions reads "No sessions marked yet". `npm run build` green; search-shell 12/12, theme-override 5/5. |
| Web pages | MET | Every list page rebuilt on `ListChrome` (CountTabs with live counts, ChipRail of server-validated filter values with live counts, grid/table toggle remembered per page, 480px detail drawer; student grid cards carry the 4 mini health bars). Wizards (Admit student, Create fee plan) use a centred sheet with a vertical stepper. Playwright proves every KPI and every count tab lands on its filtered destination; `restyle-lists.spec.ts` was hardened in the final pass so its count assertions read the live count from the API at test time instead of hard-coding seed values (the shared DB holds applications created by other units' verification). |
| Images | MET (with limits) | All 34 §6 images generated and wired under identical filenames on both surfaces (11 object renders, 6 line illustrations, 5 hero banners, 12 avatars, never from a real child's photo). Mobile selects heroes by notice title (`heroBannerForNotice`); web wires the fee-reminder and exam-week heroes on the dashboard. Limits, honestly: the image tool cannot output true transparency, so objects/lines sit on a plain very light lavender/white background instead of alpha; the two surfaces ship ~29 MB of unoptimized PNGs each; the annual-day and sports-day heroes have no web selector (no events endpoint, no title matcher on web). |
| Fixes (§3.3 / §4.3) | PARTIAL | Done: §3.3 fix 1 (Home renders children + feed with missing data, empty-state card never hides), fix 2 (overdue maps to `status.danger` with an "Overdue" label), fix 4 (parent balance computed from readable invoices, never the ledger), fix 5 (no serif anywhere, no teal pill, no `BottomNavigationBar`; verified by grep in the final pass), fix 6 (Firebase `try/catch` fallback kept in `main.dart`); §4.3 fixes 1–3 (above). NOT done: §3.3 fix 3, the Learning wall for a parent — see the open decisions below. |

### User decisions still open

1. **Learning wall for parents.** A parent's timetable read 403s (the parent preset holds neither `academics.timetable.manage` nor `academics.structure.read`), so Learning shows "Timetable is not available for your role". Gap 3 option (i) fixed this for teachers only. The user has not chosen: grant parents a read, add a parent-scoped timetable read, or accept the wall.
2. **Parent terms read.** The Results port is proven for staff, but for parents the term picker stays disabled (`GET /terms` needs `institution.profile.read`, staff-only). The broad grant to family roles was audited and STOPPED (2026-12-09 ~18:51 IST): that permission also gates `GET /institution/config`, which returns the full tenant config blob as free-form JSON with no section filtering. The alternatives awaiting the user are a scoped terms/calendar read, or a section-filtered `GetConfig` for family roles.

### Known limitations (carried, not blockers)

- The web CSRF token lives only in JS memory: a full page reload after login drops it, so a wizard POST 403s (`identity.csrf_invalid`) until a 401 triggers a refresh. The specs navigate client-side only, as a user does.
- Three stepper submits are deliberately submit-less: apply leave (no leave endpoint server-side — validates, reviews, copies a summary), post notice (teacher preset lacks `communication.conversation.manage`), link-child (needs `students.record.manage` plus lookup by admission number). Admission submit is real.
- The annual-day and sports-day heroes have no web selector; the two surfaces ship ~29 MB of unoptimized PNGs each; generated objects sit on a light background, not true alpha.
- No real-device check exists (mobile is headless widget tests, web is headless Playwright); contrast is proven at token level only; offline is proven at widget level, not with a real network drop.
- The 8 other U6 backend gaps (incl. `/institution/config` open to all authenticated users) and the missing endpoints (live trip/position, rooms list, report-card by id) remain out of scope, as before. The pre-lavender bento Home (`home_bento.dart`, `StatTile`/`BentoGrid`, the old `TopBar`) was deleted as dead code in the final pass; the legacy light/dark/high-contrast token modes stay by design.

### Coordinator verification numbers (final restyle tree, local main `9aaf919`)

- Go: `gofmt -l .` clean, `go vet ./...` pass.
- Go with a real DB: **375 pass / 0 fail / 0 skip under `TZ=Asia/Kolkata`, 375 / 0 / 0 under `TZ=UTC`** (`go test -count=1 -p 1 -v ./...`, re-provisioned after the 19th VM replacement).
- Flutter mobile: `flutter analyze` no issues; `flutter test` **456 pass / 4 skipped**.
- Flutter explorations (archive-marked, untouched): `flutter test` **121/121**.
- Web: `npm run build` green (922.03 kB JS, chunk-size warning, no code splitting yet).
- Playwright (headless shell 1248, live Go backend on :8080 against `scratch_web`, JSON reporter, run by the coordinator on the merged main tree): **133 passed / 6 skipped / 0 failed / 0 flaky on 139** (the 6 skips are `component-gallery.spec.ts` by design). This run closed the loop on the final tree: PG19's run 1 on the pre-fix tree was 130/6/3, the 3 failures being spec-string mismatches in the hardened `restyle-lists.spec.ts` (wrong tab label, missing space in chip text), fixed by U12b and proven 13/13 live twice before landing.
- Tokens: `check.py` PASS (worst lavender 4.80:1, lavenderDark 4.64:1).
- No API or permission changes in the restyle: the final diff touches no Go code, no preset, no `tokens.json` and no generator.

### Done / In progress / Left (restyle close)

- Done: tokens, navigation, mobile screens, web shell, web pages, images, §3.3/§4.3 fixes except the Learning wall; NAV_MAP.md re-verified against code; `restyle-lists.spec.ts` hardened to live API counts; old theme archived (dead bento Home deleted, legacy modes kept); full verification green on the final tree (above).
- In progress: none. No workers running.
- Left: the two user decisions above; the carried limitations above. Restyle units were pushed incrementally through the program per standing practice (remote main already held U1–U11 before this section was written); U12 + U12b + this section push with the close.
