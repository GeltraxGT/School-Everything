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
