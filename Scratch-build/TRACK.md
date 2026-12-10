# TRACK — Scratch-build Education Platform

Last updated: 2026-12-07 ~14:40 IST. Lead: Jelly (orchestrator).
Repo: `GeltraxGT/School-Everything`, local `School-Everything/Scratch-build/`.
Remote main at last push: `a5d6861a` (Phase 5 + timezone fix, 561 files).
Local main: `c57fbd9` (timezone fix). Tree clean.
**Phase 5 GATE: genuinely MET (verified independently by the lead ~14:33 IST): 364/364 Go under BOTH TZ=Asia/Kolkata and TZ=UTC (362 + 2 TZ regression tests), Flutter 149/4, live smoke 200, 18 modules.**
**Phase 6 (UI selection + hardening) APPROVED 2026-12-07 ~14:21 IST — user chose "fix the timezone issue first, then start Phase 6". Timezone fix landed as `c57fbd9` (ParseConfig session timezone UTC + AfterConnect TimestamptzCodec.ScanLocation UTC), pushed + verified remote `a5d6861a`. Phase 6 coordinator spawned ~14:40 IST.**

**Phase 5 (finance + analytics) APPROVED 2026-12-07 ~10:36 IST.
VM replaced again overnight before Phase 5 start (uptime ~43 min
at 10:36 IST); PostgreSQL gone again, Go + Flutter SDK + .debs
survive. U1 pilot re-provisions PostgreSQL and re-verifies the
286/286 + Flutter 130/4 baseline before any new code. First unit
also folds in the Phase 4 contract revision (409
`hostel.bed_unavailable`, doc only). Scope: finance (fee
structures, invoices, discounts, payments via adapter + fake
only, receipts, refunds, ledger, reminders; resolves the
404-not-501 finance drift by building real routes), analytics
(dashboard summaries, reports, exports), log analyzer
(ingestion, search, audit queries), Flutter fees pages wired
(were a Phase 5 stub). No real payment-gateway credentials;
Phase 6 (UI selection + hardening) not started.**

## Current phase

**Phase 0 — discovery & planning, DONE. Phase 1 — foundation, DONE.
Phase 1 gate MET 2026-12-06 ~04:25 IST: cross-tenant isolation
tests pass against a real PostgreSQL (46/46 with DB). Phase 2
(academic core) DONE, gate MET 2026-12-06 ~10:47 IST, verified
independently by the lead: 126/126 tests with a real DB, live
smoke :18085 ready 200, 8 modules. Phase 3 (communication +
mobile) APPROVED 2026-12-06 ~11:08 IST, DONE, **gate MET
2026-12-06 ~14:00 IST, verified independently by the lead:
209/209 tests with a real DB, 7/7 gate tests, Flutter 106/106
+ 2 live checks, live smoke :18093 ready 200, 11 modules.
Gate question open: approve Phase 4 or redirect.** Phase 4
(hostel/campus ops) DONE, gate MET 2026-12-06 ~21:00 IST,
verified independently by the lead: 286/286 tests with a real
DB, Flutter 130 pass / 4 skipped, live smoke :18097 ready 200,
15 modules. Phase 5 (finance + analytics) DONE, gate MET
2026-12-07 ~13:02 IST per coordinator, **genuinely MET
~14:33 IST after the timezone fix, verified independently by
the lead: 364/364 Go under BOTH TZ=Asia/Kolkata and TZ=UTC,
Flutter 149/4, live smoke ready 200, 18 modules, remote
`a5d6861a` (561 files). Phase 6 (UI selection + hardening)
APPROVED 2026-12-07 ~14:21 IST, IN PROGRESS: part 1 is the
15 UI directions for the user to select from (HARD STOP before
any production design-system build-out); part 2 (hardening +
selected design system) starts only after the user selects.**

## Phase 6 plan (units)

- U1 PILOT: baseline re-verify (Go 364/364 under BOTH
  TZ=Asia/Kolkata and TZ=UTC, Flutter 149/4; re-provision
  PostgreSQL per POSTGRES_SETUP.md first if a VM replacement
  wiped it) + exploration scaffold (shared sample data and
  content spec so all 15 directions show the same task and
  content, rubric score sheet, screenshot pipeline: headless
  Chromium for web, Flutter golden tests for mobile) +
  direction 01 Institutional Swiss Grid end to end (web +
  Flutter + screenshots + rubric scores). Falsifies the
  template before fan-out.
- Wave 2 (7 workers, 2 directions each): 02 Modern Academic
  Editorial + 03 Neo-Brutalist Campus; 04 Soft Spatial /
  Glass + 05 Warm Human-Centered; 06 Data Command Center +
  07 Minimal Native Productivity; 08 Color-Coded Academic
  Atlas + 09 Modern Financial Operations; 10 Campus
  Wayfinding System + 11 Cardless Information Architecture;
  12 Modular Bento Workspace + 13 Accessible High-Contrast
  Utility; 14 Playful Student Companion + 15 Premium
  Institutional Suite.
- U-final SELECTION PACK: comparison doc with the rubric
  table for all 15, screenshots index, rationale and
  trade-offs, recommendation of the strongest 2-3. Then
  STOP: report to the lead for the user's choice. NO
  production design-system work in this phase until the
  user selects.
- Part 2 (hardening + selected design system) is a separate
  plan, written only after the user selects. Parked items:
  distinct already-decided error codes for refund/waiver
  double-decide (Phase 5 Finding 1), reporting-view layer
  for analytics dashboards, background worker for report
  runs/exports, parent/student own-scope narrowing,
  background job marking unreturned out-passes overdue,
  other Phase 4/5 known limits in TRACK.md and gate docs.
- Rolling window max 7 direct children. One owner per
  file/path; isolated worktrees under
  `~/workspace/work-scratch-<unit>`. TRACK.md and
  CHANGELOG.md are coordinator-owned; workers never edit
  them. Verify each unit on its own fresh DB where Go code
  changes (UI-only units: Flutter analyze + test, web
  screenshot evidence). TMPDIR=~/tmp-build if /tmp fills.
  Do NOT touch the timezone fix in
  `internal/platform/database/database.go` unless a unit
  genuinely needs to (it should not).

## Phase 6 part 2 plan (units) — "One Connected Product UI"

- USER'S PICK (2026-12-07 ~20:30 IST, supersedes "keep all 15,
  decide later"): ONE design system, not fifteen. Hybrid —
  structure D12 Modular Bento (role-based home of tiles, each
  tile navigates to its module), numbers/money D09 Financial
  (clear money hierarchy, tabular figures, due/overdue states),
  tone/typography D02 Editorial (calm, generous whitespace,
  strong headline numerals). To use a different direction,
  swap the tokens in §2 only; layout, navigation and behaviour
  stay the same. Full brief: the user's pasted spec (mobile
  app + web dashboard, both on the Go backend).
- U1 PILOT: re-provision PostgreSQL (10th VM replacement wiped
  it) + re-verify baselines (Go 364/364 under BOTH
  TZ=Asia/Kolkata and TZ=UTC, Flutter mobile 149/4,
  explorations 121/121) before any new part-2 code.
- U2 TOKENS (pilot for the design system, unblocks both
  surfaces): `packages/design-tokens/tokens.json` (D12+D09+D02
  hybrid) + generator producing the Dart ThemeData extension
  and the CSS variables / Tailwind theme from that file.
  Never hard-code a colour, size or radius in a screen.
- U3 FLUTTER SHELL: go_router route table (go_router is NOT
  yet a dependency — add it) + StatefulShellRoute, role-based
  tabs AT MOST 5 per role (Parent/Student, Teacher, Warden,
  Transport/Driver per brief §4.2), entry flow (Splash →
  Tenant select → Login → Biometric opt-in → Role picker →
  Child picker → Home; lock screen on resume returns to the
  exact screen left), child/role switcher in the top bar,
  replaces the `indexWhere(label == …)` lookups in
  `apps/mobile/lib/features/home/home_shell.dart`.
- U4 FLUTTER COMPONENTS + HOME BENTO: shared component
  library per brief §3 (same names/props as web: AppShell,
  TopBar, TabBar, RoleSwitcher, ChildSwitcher, StatTile,
  BentoGrid, ListRow with FLEXIBLE value column, StatusPill,
  MoneyAmount, SubjectChip, EmptyState, ErrorState,
  Skeleton, Sheet/Dialog, SearchField, FilterBar, Toast,
  OfflineBanner, Avatar) + Home bento grid where every tile
  opens its module already filtered to the tile's item;
  detail titles name the item (e.g. "Invoice INV-2026-0114",
  never a mock label); required states per brief §7.
- U5 FLUTTER FEATURE WIRING: Learning / Fees / Messages / Me
  flows wired to the real API (fee-to-payment incl. invoice
  detail → pay → receipt, chat threads, alerts); role
  scoping — a parent session never renders school-wide or
  other-class figures (fixes the §0 problem 3 leak); no
  duplicated values on one screen; no mock labels.
- U6 WEB APP: `apps/web` (React + TypeScript + Vite, React
  Router, TanStack Query against the Go API, shadcn/ui
  primitives themed from §2 tokens, Recharts): TopBar
  (search ⌘K · campus switcher · role switcher ·
  notifications · avatar), grouped SideNav filtered by role
  permission (items hidden, not greyed out; server still
  enforces), role dashboards with KPI drill-downs (every KPI
  opens its filtered table; rows open the detail drawer;
  profile links go both ways), responsive (icons <1280px,
  drawer <768px).
- U7 WEB TESTS + NAV MAP: Playwright tests that click every
  KPI and assert the filtered destination + `docs/NAV_MAP.md`
  (one table: every route, screen behind it, roles allowed,
  entry points — tile, row, push, deep link).
- U8 ARCHIVE + QA GATE: archive-mark `apps/ui-explorations`
  (README note in the app + main README note; stop building
  new work on it; DO NOT DELETE — deletion needs the user's
  explicit word) + QA gate tests + `docs/qa/PHASE6_GATE.md`.
  Gate = brief §9 acceptance checklist, each item checked by
  the coordinator's own verification, not worker claims.
- Parked hardening from part 1 (fold in where they fit):
  distinct already-decided error codes for refund/waiver
  double-decide, reporting-view layer for analytics,
  background worker for report runs/exports, parent/student
  own-scope narrowing, background job marking unreturned
  out-passes overdue, other Phase 4/5 known limits.
- Rolling window max 7 direct children. One owner per
  file/path; isolated worktrees under
  `~/workspace/work-scratch-<unit>`. TRACK.md and
  CHANGELOG.md are coordinator-owned; workers never edit
  them. Verify each unit on its own fresh DB where Go code
  changes (UI-only units: Flutter analyze + test, web build
  + Playwright green). TMPDIR=~/tmp-build if /tmp fills.

## Phase 6 progress

- 2026-12-10 ~11:51 IST: FIX 2 DESIGN COMPLETE, committed on branch `progA-f2design` (`3fd5d1f`, file `Scratch-build/docs/design-parent-timetable.md`, 702 lines) — presented to the lead for confirmation; NO Fix 2 build until the lead confirms. Design verdict: buildable, no STOP finding. Headline: new permission `academics.timetable.read` (three segments, following the only naming convention; scoping lives in the membership via `MembershipIsOwnScoped`, as `students.record.read` already does) on parent + student presets; only `ListSlots`/`GetSlot` accept it (added to the existing `requireAnyPermission` call; all seven manage-only methods unchanged, incl. `ListSubstitutions`); parent→child→structure resolves server-side via a new published method `VisibleStructureIDs` on `students.Service` built on the existing `visibleStudentIDs` (guardian join), consumed by timetable through a `StudentScope` interface mirroring attendance, wired with `WithStudentScope` in `cmd/server/main.go`, fail-closed when unwired; client-supplied `structure_id` is intersected, never trusted; multi-structure parents see the union in one `ANY` query; parent with no children gets 200 empty (not a wall); withdrawn/alumni children excluded, promoted/transferred included. Corrections to the brief: no enrolments table — `structure_id` is `NOT NULL` on the students row; GetSlot out-of-scope returns **404** `timetable.not_found`, not 403 (the brief's "403, not leak existence" is self-contradictory — 403 confirms existence; both precedents `GetStudent` and assessment `ReportCards` return 404 — lead to confirm). New adjacent finding R5: `ListRoster` takes `students.record.read` with NO own-scope narrowing — any parent can read any structure's roster today; Fix 2 neither widens nor fixes it (separate decision). Home subtitle stays blank (structures list stays walled; scoping it is a named follow-up). Web nav precondition: add the permission to `permissions.ts` mirrors + `nav.ts:40`. Coordinator spot-checked the load-bearing claims in code (404 precedents, `permStudentRead`, no narrowing in `ListRoster`, `structure_id NOT NULL` at migration line 70). Two things need the lead's word: the GetSlot-404 deviation and the §9 build checklist.
- 2026-12-10 ~11:45 IST: PROGRAM A PILOT LANDED (verification only, nothing tracked, nothing pushed). Pilot `progA-pilot` re-provisioned PostgreSQL after the 21st VM replacement (16.15, cluster up), rebuilt `scratch_web` + smoke users (admin 95-permission grant recomputed from code, parent id pinned, ids renamed back, 0 orphans across 43 columns), and re-verified baselines on current main `efaf33c`: Go 375/0/0 both TZs (UTC first run 374/1 on the known `TestWSReadEventBroadcast` flake, passed in isolation and on full re-run), Flutter mobile 456/4, explorations 121/121, web build green, Playwright 133/6/0 on 139 (JSON verified by the coordinator from /tmp/progA-pilot-playwright.json), live smoke ready 200, unauth finance/WS 401, admin login 200. No-DB Go now 141/234 (one more skip than the 15th round; pass/fail totals unchanged). Deviations recorded: rename must run as the `postgres` superuser; `web_smoke` password is fresh each round and not recorded — reset before any :8080 backend. Worktree pruned. Next: Fix 1 build (`progA-f1`: audit → scoped calendar read → tests → verify) and Fix 2 design (`progA-f2design`: parent-scoped timetable contract, design only) spawned in parallel ~11:45 IST. Fix 2 builds only after the lead confirms the design; Fix 1 lands as verified, not held hostage to Fix 2.
- 2026-12-10 ~10:56 IST: PROGRAM A SPAWNED — scoped permissions, closes the last two post-gate gaps (user chose option A: scoped calendar read + parent-scoped timetable read). Fix 1: new permission `institution.calendar.read` on parent + student presets; only the six calendar read handlers accept either `profile.read` OR `calendar.read`; campuses/profile/GetConfig stay on `profile.read` alone (closes Results PARTIAL → MET). Fix 2: parent-scoped timetable read — DESIGN FIRST, contract-first (parent → children via guardian links → enrolments → structures, enforced server-side, never trust a client-supplied structure id); design presented to the lead for confirmation before any Fix 2 build; if it cannot be scoped safely, Fix 2 STOPS like the terms grant did. Sequencing: pilot (re-provision after 21st VM replacement + baselines) → Fix 1 → Fix 2 design → lead confirms → Fix 2 build. Each fix lands on main as verified. No other program running; this coordinator owns main. Baselines at start: local main `efaf33c`, remote main `6608098` (1,335 entries, no old-repos), Go 375/375 both TZs, mobile 456/4, explorations 121/121, Playwright 133/6/0, live smoke ready 200.
- 2026-12-09 ~14:04 IST: User pasted CHANGES.md — new UI direction
  "Soft Lavender Campus" (7 reference screens; borrow patterns,
  never brands). Lavender + lavenderDark tokens (lavender default),
  Hanken Grotesk, flat 22-radius cards, FloatingPillNav (4 icon-only
  tabs, Me → avatar), Home as My Children ObjectCards with 4 health
  bars, Pay as feed → invoice preview + bottom sheet, steppers,
  capture review; web becomes search-first (SearchScope + ⌘K,
  Explore ▾ mega menu replacing the letter sidebar, CountTabs +
  ChipRail + MasonryGrid, 480px detail drawers). Plus §3.3/§4.3
  fixes and §6 generated images (11 object renders, 6 line
  illustrations, 5 hero banners, 12 avatars; never from a real
  child's photo). Brief saved verbatim to
  `Scratch-build/docs/CHANGES.md` (local commit `b0a79c8`,
  unpushed). Restyle coordinator spawned ~14:04 IST. Baseline at
  start: local main `b0a79c8`, remote main `ed7c9c42` (1,163 files,
  no old-repos), Go 374/374 both TZs, mobile 403/4, explorations
  121/121, Playwright 93/0. SEQUENCING: a second program is in
  flight in the same repo (post-gate fix run, coordinator
  5bdf3e83 — Results page pickers + guardians embed; its U1
  pg16 re-provision still running at spawn time). Restyle does
  NOT re-provision PostgreSQL itself, does NOT touch the web
  Results page or student-detail Guardians files until the fix
  run's merges appear on main, and starts with non-overlapping
  work per CHANGES §7 order (tokens first). Both coordinators
  share main; workers branch from latest main and rebase onto
  latest main before landing.
- 2026-12-09 ~14:46 IST: U1 TOKENS PILOT LANDED + VERIFIED.
  Worker commit `8976d91` (33 files, +1012/-161): lavender +
  lavenderDark modes in tokens.json (gradientHero as data with
  angle + stops; lavenderDark stops at 80% opacity), generate.py
  + check.py extended to the new modes, Hanken Grotesk bundled
  (4 static TTFs + OFL mobile, variable woff2 + OFL web, no
  network fonts), lavender default on both surfaces. One
  deliberate deviation: lavender status.warning darkened one
  step to #7F5200 (light's #8a5a00 measured 4.36:1 on the
  lavender canvas, below the 4.5 bar). Coordinator verified:
  generate.py deterministic (md5 zero diff on re-run), check.py
  PASS (worst lavender 4.80:1, lavenderDark 4.64:1), flutter
  analyze clean, flutter test 404 pass / 4 skipped (12 goldens
  regenerated, token-only diffs), web build green, no Go files
  touched, no Results/Guardians files touched. Merged
  fast-forward to main `8976d91`; worktree pruned. Known
  follow-up: `packages/design-tokens/README.md` is stale (three
  modes, display 34, sheet 20, old worst ratios) — assigned to
  wave 2 as a tiny unit.
- 2026-12-09 ~14:52 IST: U0 TOKENS README LANDED + VERIFIED.
  Worker commit `bf5d445` (README only, +167/-44): five modes,
  radius keys, type scale, Hanken Grotesk bundling, gradientHero
  representation, current worst ratios, warning + onPrimary
  deviations with reasons. Coordinator verified the README's
  numbers against check.py output and merged fast-forward to
  main `bf5d445`; worktree pruned. FINDING from the README
  worker (real, verified by the coordinator in tokens.css
  line 324): the lavenderDark `--gradient-hero` emits 8-digit
  hex `#CC3B3BF5`, which CSS reads as #RRGGBBAA (red-ish at
  ~96% alpha) instead of the intended 80% indigo — Dart is
  correct (AARRGGBB). Fix assigned as restyle-U1b: generator
  must emit CSS gradient stops as rgba().
- 2026-12-09 ~15:30 IST: WAVE 2 LANDED + VERIFIED (all three
  rebased onto latest main first, re-verified after each
  rebase). U1b gradient-CSS fix `f0ae840` (3 files): generator
  emits 8-digit AARRGGBB gradient stops as rgba() for CSS;
  lavenderDark gradient now rgba(59,59,245,0.8) etc.; Dart
  unchanged, tokens.json unchanged; check.py PASS, flutter
  test 404/4, web build green. U2 mobile widgets `5d6a257`
  (41 files, +2119): 13 widgets in lib/core/ui/ + barrel,
  26 goldens (lavender + lavenderDark) + 3 behaviour tests;
  flutter analyze clean, flutter test 433/4; one bug found
  and fixed by the worker (PreviewWithSheet title rendered
  red from an inherited DefaultTextStyle — now sets an
  explicit token text colour). U3 web components `210d661`
  (22 files, +1806): 18 components in src/components/
  ui-lavender/ + gallery spec (env-gated, skips without a
  harness); build green; gallery 6/6 with a temporary harness
  (deleted before commit); coordinator spot-checked the
  object-card render (Asha Smoke + 4 health bars + AS avatar,
  correct). FINDING from U3 (real, needs a generator fix as
  restyle-U1c): the Tailwind @theme fragment emits the colour
  variables at :root,:host AFTER the [data-theme] blocks in
  the built CSS, so with equal specificity the pinned
  lavender-light values win and dark/high-contrast themes do
  NOT render on web. (The red-orange dark hero U3 also saw
  was the pre-U1b gradient bug, already fixed.) BASELINE
  re-verified by restyle-U4 on 965541b before these landings:
  Go 374/374 both TZs, mobile 404/4, explorations 121/121,
  web build green, Playwright 93/0, live smoke green. NOTE:
  the fix run has now landed BOTH findings on main
  (guardians embed `0f691c5`, Results port merge `8512129`,
  docs `ce808c4`) — the Results page and Guardians files are
  no longer reserved; the restyle may touch them. Go count on
  new main is 375 (guardians test added by the fix run).
- 2026-12-09 ~23:55 IST: U12 + U12b LANDED, FINAL SUITE
  GREEN 133/6/0 — RESTYLE PROGRAM CLOSED (pending the
  user's two decisions). U12 `12145fd` (21 files,
  +116/-987) + U12b `9aaf919` (1 file, +11/-7) merged onto
  main. U12b fixed the 3 spec-string mismatches from
  PG19's run 1 (tab label "Classes & Sections"; chip text
  with no space — CountTabs renders label+space+count,
  ChipRail renders label+count with no separator);
  coordinator verified the fixed spec live 13/13 before
  merging. Final full Playwright suite run BY THE
  COORDINATOR on the merged main tree (JSON
  /tmp/u12-final-suite.json, PG19 backend :8080):
  133 passed / 6 skipped / 0 failed / 0 flaky on 139 —
  exactly the expected counts; suite exit 0. That closes
  every §5 acceptance item (see the PHASE6_GATE.md
  follow-up section, written by the coordinator from
  U12's draft with measured numbers). PHASE6_GATE.md
  follow-up section added (post-gate direction change,
  gate stays MET; per-section verdicts: tokens MET,
  navigation MET, mobile screens MET, web shell MET, web
  pages MET, images MET with limits, fixes PARTIAL on
  the Learning wall only). Verification numbers on the
  final tree: Go 375/0 both TZs, flutter mobile 456/4,
  explorations 121/121, web build green, Playwright
  133/6/0, tokens check.py PASS. No API or permission
  changes in the whole restyle. Two VM replacements hit
  this program's final stretch (18th, 19th); both
  recovered inside re-provision units. No workers
  running. Left: the two user decisions (Learning wall
  for parents; parent terms-read alternative) and the
  carried limitations recorded in the gate section.
- 2026-12-09 ~23:12 IST: PG19 FULL SUITE — 130/6/3 (run 1),
  3 FAILURES ARE SPEC-STRING BUGS, NOT REGRESSIONS.
  PG19 re-provisioned PostgreSQL after the 19th VM
  replacement, rebuilt scratch_web + smoke users (admin
  login 200, applications 0 / fee plans 0 at handover),
  backend left running on :8080 (pid 5761). Coordinator
  verified from the raw JSON (run 2) and logs: Go 375/0
  both TZs (counted in both logs), flutter mobile 456/4,
  explorations 121/121, backend ready 200. Run 1 (clean
  seed, 23.9 min): 130 passed / 6 skipped / 3 failed.
  All 3 failures are in the hardened restyle-lists.spec.ts
  on its first-ever live run, all in the expectLiveCount
  helper, live counts CORRECT in every case: (1) Academics
  tabs expected "Classes 1", got "Classes & Sections 1"
  — the test's label is wrong, the UI tab is "Classes &
  Sections"; (2) Students chip expected "Enrolled 2",
  got "Enrolled2" — chips render label+count with no
  space, the helper adds one; (3) Invoices chip expected
  "Overdue 1", got "Overdue1" — same. Targeted re-run
  10/3 byte-identical: deterministic, fix belongs in the
  spec. Run 2 (JSON): 127/6/6 — the extra 3 are cross-run
  wizard rows (wizards tests create real rows every run,
  not idempotent on a shared DB; kpi-principal Open
  approvals + 2 wizard strict-mode violations), PROVEN
  not regressions by a clean-state 12/12 re-run after
  deleting the wizard rows; handover state restored to
  0/0. Screen-states offline sub-cases all passed this
  run. U12b micro-worker spawned to fix the 3 spec
  strings (branch from the U12 commit 2c9316e, re-run the
  spec live twice, expect 13/13) against the PG19
  backend. U12 lands after U12b is green.
- 2026-12-09 ~22:05 IST: U12 FINAL PASS — VERIFIED EXCEPT
  PLAYWRIGHT, BLOCKED BY 19TH VM REPLACEMENT. Worker commit
  `2c9316e` (21 files, +116/-987, base `9912ce0`): NAV_MAP
  re-verified against code with a scripted route diff (zero
  missing routes; 9 stale rows fixed, incl. gap-3 timetable
  roles now correct for teachers, the /fees/invoices/:id
  redirect preserving the id, and /me moving from tab to
  avatar entry point); restyle-lists.spec.ts hardened so
  every seed-dependent count assertion reads the live count
  from the API at test time (exact match, en-IN
  formatting); dead pre-lavender bento Home deleted
  (home_bento.dart 192 lines, tiles.dart 221 lines, TopBar
  class 56 lines, 12 bento tests + 12 goldens); greps
  confirm no BottomNavigationBar / NavigationBar / Georgia
  / serif / teal still renders (only the sans-serif font
  fallback and one historical README sentence). Legacy
  light/dark/highContrast token modes kept by design.
  Coordinator verified: flutter analyze clean, mobile test
  456/4 (480 at U11 minus the 24 deleted bento tests),
  explorations 121/121, spec --list loads 139 tests in 16
  files, bento files gone with zero references. Full
  Playwright suite BLOCKED: the run was killed ~19 min in
  by the 19TH VM REPLACEMENT (~16:29 UTC): PostgreSQL
  wiped, PG18 backend dead, /tmp wiped. PG19 worker
  spawned to re-provision, rebuild scratch_web + smoke
  users (clean seed — zero extra applications/fee plans),
  re-verify Go 375/375 both TZs + flutter 456/4 +
  explorations 121/121, and run the full suite (JSON) on
  the U12 worktree (expect 133/6/0 on 139). U12 lands
  only after that suite is green. The hardened
  restyle-lists.spec.ts has NEVER had a live run yet —
  PG19 was briefed to treat its first failures as suspect
  and report exact assertions + live counts. U12's
  PHASE6_GATE.md follow-up draft is in hand; the
  coordinator writes it in at landing (with the measured
  Playwright numbers, and correcting the draft's "nothing
  in this program has been pushed" line — restyle commits
  U1–U11 ARE on remote main already).
- 2026-12-09 ~21:34 IST: U11 IMAGES LANDED + VERIFIED.
  Worker commit `9912ce0` (103 files, +552/-85): all 34 §6
  images generated with the §6 style blocks and wired into
  the placeholder slots — 11 object renders, 6 line
  illustrations, 5 hero banners, 12 avatars; identical
  bytes in mobile assets/illustrations/ and web
  public/illustrations/ (sha256-verified by the worker,
  spot-checked by the coordinator on 4 files; 0 zero-byte
  files; ~29 MB total). Avatar hash is djb2 mod 12,
  identical on both surfaces; InitialsAvatar stays the
  fallback where no user id exists. Coordinator verified:
  flutter analyze clean, flutter test 480/4 (476/4 + 4
  new), web build green, theme-override 5/5 +
  search-shell 12/12 = 17/17. Goldens regenerated (4,
  image-swap diff only); the worker proved pumpAndSettle
  alone does not wait for async asset decode (first
  regeneration baked blank boxes) and added precacheImage
  calls to the two golden tests. Deviations (real):
  transparency — the image tool cannot output alpha, so
  every PNG is RGB on a plain very-light background
  instead of transparent; it blends with the lavender
  canvas/cards. Sizes differ from the brief: objects
  1600×1600 (brief 1024), lines 1792×1344/1920×1280
  (brief 800×600), avatars 1600×1600 (brief 512),
  heroes 2048×1152 (16:9 honoured). Unwired by design:
  hero-annual-day + hero-sports-day shipped but no Annual
  Day / Sports Day slot exists (no hero rotation); the
  apply-leave stepper keeps its plain box (§6.2 has no
  leave line); mobile campus pages have no trailing-image
  card slot (those objects wired through web ListPage
  cards + the mobile dashboard bus card only). Left for a
  later unit: hero rotation/event feed, a leave-flow line,
  downscaling/compressing the 29 MB of PNGs. U12 final
  pass spawned (§7 item 8: NAV_MAP consistency,
  restyle-lists.spec hardening to live counts, old-theme
  archive, goldens + full Playwright re-run, PHASE6_GATE
  follow-up draft).
- 2026-12-09 ~21:16 IST: U10 STEPPERS LANDED + VERIFIED.
  Worker commit `a636652` (30 files, +4092/-17, rebased onto
  main `bc48053` first — clean, re-verified after rebase):
  mobile stepper flows on a shared StepperFlowScaffold +
  VerticalStepper — onboarding (/onboarding: account →
  school → linked children → alerts), link-child
  (/link-child), admission (/admissions/new: applicant →
  applying-for → review → real POST with idempotency key),
  out-pass (/out-pass/new, also from "+" on the list),
  apply leave (/leave/apply), post notice (validated
  bottom-sheet form); all quick actions now open real
  screens/sheets, notBuiltYet helper removed; web
  WizardSheet (centred sheet + vertical stepper) — Admit
  student (/people/admissions/new) + Create fee plan
  (/finance/fee-plans/new), both guarded in SUBPAGE_PERMS
  and mapped from Shell "+ New"; NAV_MAP.md updated with
  all 7 new routes. Coordinator verified: flutter analyze
  clean, flutter test 476/4 (465/4 + 11 new), web build
  green, wizards.spec 4/4 + theme-override 5/5 = 9/9.
  Real bug fixed by the worker: ScreenStates.loading is a
  ListView rendered inside a SingleChildScrollView threw
  "vertical viewport given unbounded height" on first
  paint of out-pass/leave/link-child — scrollStepBody
  added to the scaffold. Deliberately submit-less (no
  endpoint / no permission): leave submit (no leave
  endpoint server-side — validates/reviews/copies a
  summary), post notice submit (teacher preset lacks
  communication.conversation.manage), link-child submit
  (needs students.record.manage + lookup by admission
  number); admission lists for parents (no structure /
  profile read in the parent preset — child-derived grade
  fallback, but a parent with no linked children cannot
  pick a grade). FINDING for a later auth fix (out of
  scope here): the web CSRF token lives only in JS
  memory — a full page reload after login drops it, so a
  wizard POST 403s (identity.csrf_invalid, proven from
  the trace) until a 401 triggers a refresh; the spec
  navigates client-side only, as a user does. Cleanup
  DONE by the worker: deleted its 2 synthetic admissions
  (CurlFirst/WizardLast) + the Wizard fee plan from
  scratch_web; verified via API afterwards: applications
  0, fee-plans 0, backend still ready. Process note: the
  worker's first Playwright run hit the stale U9 vite on
  :5173 (reuseExistingServer) and tested stale code; it
  used :5174 after that — and once killed the U9 vite
  with a pkill matching its own shell (self-healed, U9
  restarted its own vite; PG18 backend never touched).
- 2026-12-09 ~20:47 IST: U9 WEB LISTS LANDED + VERIFIED
  (PG18 full suite green). Worker commit `4ed7d44` (9 files,
  +1110/-171, rebased onto main `94a36c1` first): ListChrome
  + ListPage rebuild + grid cards/chips/tabs across the
  pages + restyle-lists.spec.ts (13 tests), as recorded in
  the ~19:56 entry. PG18 full suite (raw JSON read by the
  coordinator): 129 passed / 6 skipped / 0 failed / 0
  flaky on 135 — exactly the expected 116/6/0 baseline +
  13 new tests; Go 375/0 both TZs; flutter 465/4. The
  rebase 81df16e..4ed7d44 changed TRACK.md ONLY (+54
  lines), so the PG18 suite evidence fully covers the
  landed code. One targeted re-run on the rebased tree
  showed 17/18: "People tabs" expects the Admissions tab
  to read 0, but it read "Admissions 2" — DIAGNOSED as
  seed pollution, not a U9 regression: the U10 steppers
  worker's web verification submitted 2 real applications
  ("CurlFirst CurlLast", "WizardFirst WizardLast") to the
  shared scratch_web DB, and the tab correctly shows the
  live count 2 — the feature works, the test's hard-coded
  0 is the brittle part. Nothing was deleted (U10 is still
  running and may need its rows); U10 was asked to delete
  its 2 synthetic admissions when its verification is
  done, and to report whether it did. FOLLOW-UP OWED for
  the final §7 item-8 pass: harden restyle-lists.spec.ts
  so the Admissions assertion reads the live count from
  the API instead of hard-coding 0 (same class of
  shared-DB brittleness as the Phase 4 flakes).
- 2026-12-09 ~19:56 IST: U9 WEB LISTS — VERIFIED TARGETED,
  FULL SUITE KILLED BY 18TH VM REPLACEMENT. Worker commit
  `81df16e` (9 files, +1110/-171, rebased onto main
  `402ae08` first — clean): new shared ListChrome.tsx
  (CountTabs with live counts, ChipRail of server-validated
  filter values with live counts, grid/table toggle
  remembered per page in localStorage, 480px detail
  drawer, 4 mini health bars); ListPage.tsx rebuilt on it;
  grid cards/chips/tabs across Students, People,
  Academics, Finance, Campus, Misc pages; new spec
  restyle-lists.spec.ts (13 tests). Coordinator verified:
  npm run build green; restyle-lists 13 + theme-override 5
  = 18/18 on the rebased tree. Coverage: every ListPage
  list got CountTabs + toggle + grid card (Students, Staff,
  Guardians, Admissions, Enquiries, Classes, Attendance
  sessions, Assessments, Fee plans, Payments, Concessions,
  Waivers, Refunds, Hostel buildings, Transport, Library,
  Loans, Overdue, Facilities, Announcements,
  Conversations, Alerts, Audit, Logs, Exports); Invoices
  hand-rolled the same; Timetable got tabs + day chips +
  toggle; Results got CountTabs only; Finance Reports got
  tabs + saved-reports MasonryGrid. Deliberate omissions
  (verified per page against the Go handlers): ChipRail
  absent where no server-validated filter dimension exists
  (Staff, Guardians, Classes, Fee plans, Concessions,
  Waivers, Hostel buildings, Transport, Loans, Overdue,
  Facilities, Announcements, Conversations, Alerts, Audit,
  Logs); Results has no toggle/chips (pickers are its
  filters); Announcements/Conversations keep full-page
  navigation (a thread is not a record detail); Hostel,
  Analytics, Notification rules, Roles, Settings are not
  list pages. Student grid cards carry the 4 health bars
  (Homework/Results honestly "Not yet" — no endpoint).
  Worker process note: its first writes landed in the main
  checkout instead of the worktree (wrong cwd); it caught
  this before committing, moved all 9 files, reverted the
  main checkout, verified clean — nothing committed or
  pushed from main. This also explains the stray Playwright
  worker seen in the main checkout during the U8 landing.
  FULL SUITE: the coordinator's run on the rebased tree
  was killed mid-run (SIGTERM ~7 min in, no results file)
  by the 18TH VM REPLACEMENT (~14:25 UTC): PostgreSQL
  wiped, /tmp wiped, :8080 backend dead. NOT a U9
  regression. PG18 worker spawned to re-provision
  PostgreSQL per POSTGRES_SETUP.md, rebuild scratch_web +
  smoke users, restart the backend, re-verify Go 375/375
  both TZs + flutter 465/4, and run the full Playwright
  suite (JSON) on the U9 worktree (expect 129/6/0 on
  135). U9 lands only after that suite is green. U10
  steppers worker is running in parallel (spawned before
  the replacement; its worktree is in home, so its files
  survive — its web verification will report blocked on
  the dead backend per its brief, or re-verify after PG18
  restores it).
- 2026-12-09 ~19:44 IST: U8 MOBILE PAY LANDED + VERIFIED.
  Worker commit `6312903` (18 files, +1346/-374, rebased onto
  main `ae4b655` first — clean, re-verified after rebase):
  Pay as feed → invoice preview (paper card + draggable
  PreviewWithSheet: Student, Instalment stepper, Pay with,
  Receipt email) → Pay (existing PayPage, method +
  instalment prefilled via query params; PayPage stays the
  one place a payment is recorded, idempotency key kept);
  Upload document as a real top-level route
  /upload-document (capture review + ActionDock), replacing
  the U5 "not built yet" SnackBar; NAV_MAP.md gained the
  route row. Coordinator verified: flutter analyze clean,
  flutter test 465/4 (453/4 + 12 new), all 4 goldens
  present. §3.3 fix 4 VERIFIED in code: GetBalance requires
  finance.ledger.read (service_payments.go:1667 via
  permLedgerRead), which the parent preset does not hold
  (roles.go:96 — invoice/payment/concession read only), so
  a parent 403d on the old balance call; FeesPage now never
  calls /finance/balances/* (test asserts no such request)
  and builds the balance from the parent's readable
  invoices via OutstandingBalance.fromInvoices, replicating
  the server SQL (non-void/non-paid, outstanding > 0;
  overdue = past-due outstanding). fetchBalance stays in
  the repository for staff/ledger views. Real bug fixed by
  the worker: shared SettingsRow overflowed on long values
  (email ran 101px past the sheet) — values now ellipsize,
  existing widget goldens byte-identical. Caveats: Upload
  dock (Submit / Share / Save PDF / Send to teacher)
  disabled with the reason named — no document-upload
  endpoint and no camera/share/PDF plugin, nothing faked;
  Instalment stepper stays at 1 for parents (plans read
  403s — no fee.read); FeesPage Receipts / Fee structure /
  Payments tabs still old ListTile styling (only Pay header
  + Invoices tab restyled); "Apply leave" and "Post notice"
  still not-built-yet SnackBars. ANOMALY at landing: the
  main checkout held an UNCOMMITTED 8-line deletion in
  flows_widget_test.dart, byte-identical to the U8 branch
  commit (the mocked /finance/balances response removal),
  mtime 13:48 UTC — cause unknown (no worker was briefed
  to edit the main checkout). It was restored with
  git checkout before the merge; the merge then brought
  the identical change from the branch, so nothing was
  lost. ALSO NOTED: a Playwright worker process (pid
  38106, from 13:49 UTC) was running inside the MAIN
  checkout's apps/web during the landing — owner unknown
  (U9 was briefed to run in its own worktree); flagged
  for the U9 report, not acted on.
- 2026-12-09 ~19:08 IST: U6 WEB SHELL LANDED + VERIFIED
  (PG17 full suite green). Worker commit `2bd7fd3` (10 files,
  +978/-258, rebased onto main `bd8353b` first, re-verified
  after rebase): search-first shell + Dashboard + all three
  §4.3 fixes as recorded in the ~18:25 entry. PG17 worker
  (restyle-PG17-reprovision) re-provisioned PostgreSQL after
  the 17th VM replacement (cluster 16/main up, psql 16.15),
  rebuilt scratch_web + smoke users (admin login 200, parent
  id pinned as seed-smoke-data.mjs hard-codes; fresh ids
  renamed back to the helpers.ts values, incl. the
  non-FK student_id columns the F3 note warned about),
  backend left running on :8080 (pid 16330, binary
  /tmp/scratch-server-pg17, log ~/tmp-build/server-pg17.log,
  /health/ready 200, 18 modules). Coordinator verified from
  the raw logs: Playwright JSON 116 passed / 6 skipped /
  0 failed / 0 flaky on 122 (exactly the expected 104/6/0
  baseline + 12 search-shell tests); Go 375 PASS / 0 FAIL
  under BOTH TZs (counted in both logs); flutter analyze
  clean, test 453/4. Coordinator also re-ran build +
  search-shell + theme-override 17/17 on the rebased tree.
  U6 is on main at `2bd7fd3`. NOTE — parallel terms program:
  the user decided at 18:28 IST to grant family roles a
  terms read; the program AUDITED first and STOPPED at
  ~18:51 IST (recorded in PHASE6_GATE.md + TRACK by that
  coordinator, commit `bd8353b`): institution.profile.read
  gates 12 reads incl. GET /institution/config, which
  returns the full tenant config blob as free-form JSON
  with no key allowlist and no own-scope filtering — the
  grant would have exposed finance/identity/communication
  sections to every parent/student. Structural stop, not a
  live leak (stored sections are benign `{}`). Proposed
  alternative: a scoped terms/calendar read, or
  section-filtered GetConfig. Results finding stays
  PARTIAL on the parent terms gap; gate stays MET. Wave 4
  spawned: U8 mobile Pay + Upload document (§3.3 fix 4:
  Fees balance from the parent's invoices) and U9 web list
  pages (CountTabs + ChipRail + MasonryGrid + 480px
  drawers).
- 2026-12-09 ~18:25 IST: U6 WEB SHELL — VERIFIED TARGETED,
  FULL SUITE BLOCKED BY 17TH VM REPLACEMENT. Worker commit
  `dc2ff05` (10 files, +978/-258, rebased onto main
  `65b5b50`): letter sidebar removed — header is now logo ·
  SearchScope (scope dropdown + input + ⌘K palette) ·
  Explore ▾ mega menu from role-filtered nav.ts groups ·
  bell + unread badge · initials avatar (Campus / Role /
  Theme / Sign out) · black "+ New" pill; 1280px max width,
  32px gutters; below 1024px search → icon, Explore →
  full-screen sheet; Dashboard rebuilt (greeting, urgent
  hero per role, 4 KPI cards with unchanged destinations,
  chart cards, Approvals/Activity feed); stale index.css
  line-5 comment fixed. §4.3 all three diagnosed live and
  fixed: (a) footer "undefined · …" — server GET /me
  returns memberships with NO tenant_name field, so the
  footer now renders only when tenant_name is a non-empty
  string; (b) invoices stuck on skeletons after hard reload
  — StrictMode double effect fired two concurrent GET /me
  → two concurrent POST /refresh, loser 500s on the
  rotating token and its retry backoff held the skeleton;
  fixed with single-flight bootstrap + single-flight
  refresh in lib/auth.tsx (refreshInFlight /
  bootstrapPromise refs); new spec asserts an expired
  session hard reload renders the invoices table with
  exactly one refresh POST; (c) "Attendance today 0.0%"
  with 0 sessions now reads "No sessions marked yet"
  (principal + family KPIs). Coordinator verified:
  npm run build green; search-shell (12) + theme-override
  (5) = 17/17 on the coordinator's own vite :5175 against
  the then-healthy backend; auth.tsx single-flight
  mechanism confirmed in the diff. Deviations: "+ New"
  deep-links to the intake/list page (no create routes
  exist); SearchScope submit for Invoices/Messages/Audit
  lands without ?q= (those pages have no query filter);
  "+ New" uses the ink token, not hard-coded black.
  FULL SUITE: first attempt failed to start (Vite 8
  command-lock: the config webServer tried to start a
  second dev process while the coordinator's :5176 vite
  held the lock — lesson: never pre-start a vite when
  Playwright manages one); second attempt ran 32.3 min
  and gave 10 passed / 6 skipped — ONLY the no-auth tests
  (unauth redirects, wrong password, skeleton,
  theme-override 5/5) — because the 17TH VM REPLACEMENT
  hit mid-run (~12:18 UTC): PostgreSQL wiped, /tmp wiped,
  :8080 backend dead from the start of the run. NOT a U6
  regression. Fix-run verification CLOSED meanwhile
  (per MEMORY.md): Playwright resolved 104 passed /
  6 skipped / 0 failed on 110 tests, matching the
  coordinator — so the pre-U6 baseline is 104/6/0, and
  U6 adds 12 tests (expect ~116/6/0 on 122). PG17 worker
  spawned to re-provision PostgreSQL per POSTGRES_SETUP.md,
  rebuild scratch_web + smoke users, restart the backend,
  re-verify Go 375/375 both TZs + flutter 453/4, and run
  the full Playwright suite (JSON) on the U6 worktree.
  U6 lands only after that suite is green (modulo known
  screen-states flakes, re-proven by re-run).
- 2026-12-09 ~16:36 IST: U7 MOBILE HOME LANDED + VERIFIED.
  Worker commit `cd674e4` (14 files, +1491/-556, rebased onto
  the fix run's F3 merge `299dd2a` first — clean, re-verified
  after rebase): Home is now "My Children" — one ObjectCard
  per child with initials avatar + 4 health bars (Attendance
  · Homework · Results · Fees) + hero promo + feed; child
  detail same card/bars with large avatar header; every card
  / bar / feed row deep-links through app_router.dart with
  back to Home; FloatingPillNav shell, app_role.dart and the
  router table untouched. Coordinator verified: flutter
  analyze clean, flutter test 453/4 (445/4 + 8 new), both
  new goldens present (lavender + lavenderDark). Worker
  caught a real bug via golden inspection (bar fill
  FractionallySizedBox had no widthFactor, bars rendered as
  empty tracks — fixed with widthFactor 1.0, goldens
  regenerated). §3.3 fix 1 done: Home renders children cards
  + feed with missing data (empty-state card, never hide).
  §3.3 fix 2 done in Home scope: fee tile used to always say
  "Due" (warning); now pure isFeeOverdue (server status
  overdue, or past due date with money outstanding) renders
  "Overdue" with danger status — widget test proves
  "₹6,000 · Overdue" never "Due". Live-trip surface has no
  such mapping to fix (route status shown raw; campus
  widgets already map overdue to the bad chip tone).
  DIAGNOSIS — §3.3 fix 3 (Learning wall for a parent) NOT
  fixed in real usage, and the cause is now proven:
  ListSlots/GetSlot accept academics.timetable.manage OR
  academics.structure.read (service.go:407,421), but the
  parent preset holds NEITHER (roles.go: parent =
  students.record.read, admissions.application.create,
  finance.*, communication.*, notifications.* only) — so a
  parent's timetable read 403s and Learning shows
  "Timetable is not available for your role". Teachers hold
  structure.read, so they render. U5's fix-3 test only
  proved the UI renders when the server answers 200; U7
  proved the real server answers 403 for a parent (two
  widget tests, same route/role, 200 renders / 403 walls).
  The worker correctly changed NO preset or backend code
  per the brief. DECISION NEEDED from the user: grant
  parents a read (preset change), add a parent-scoped
  timetable read (backend change), or accept the wall.
  Caveats: child subtitle ("Grade 8 (8-A)") usually absent
  for parents (no structure read — best-effort); Homework
  bar always "Not yet" (no endpoint, by design); hero uses
  the latest notice (no events endpoint). Stale
  timetable_page.dart comment ("needs manage alone") still
  open for the Learning unit. NOTE: the fix run landed F3
  (screen-states Results entry, merge `299dd2a`) on main
  while U7 was verifying — shared-main sequencing held, no
  conflict.
- 2026-12-09 ~15:53 IST: U5 MOBILE NAV LANDED + VERIFIED.
  Worker commit `1f970ab` (8 files, +632): FloatingPillNav
  replaces the 5-tab bar — family Home · Learning · Pay ·
  Messages, teacher Home · Classes · Approvals · Messages,
  warden Home · Hostel · Approvals · Messages, driver Home ·
  Route · Incidents · Messages; Me → top-right InitialsAvatar;
  bell → Alerts sheet; + → role quick-action sheet; /me
  stays a route from the avatar; StatefulShellRoute kept,
  extendBody + 24px bottom inset. Coordinator verified:
  flutter analyze clean, flutter test 445/4 (baseline 433/4
  + 12 new), no BottomNavigationBar, no serif in the touched
  files. §3.3 fix 3 VERIFIED by the worker (full report
  arrived after the landing): a parent Learning tab renders
  TimetablePage with a slot (08:00-08:45) and no role wall
  when the timetable endpoint answers 200; a negative
  control with a 403 identity.forbidden response still shows
  the wall, so the test can detect a regression. No preset
  or permission was changed. U7 still re-proves it as
  belt-and-braces. Three quick actions have no screen yet
  (Apply leave, Upload document, Post notice) — their sheet
  items show a SnackBar naming the action as not built yet;
  building them belongs to their screen units. Stale comment
  left in lib/features/academics/timetable_page.dart ("needs
  academics.timetable.manage") — out of scope for U5, fix in
  a later unit. InitialsAvatar semantics merges label +
  initials ("Me, RS") — U2-owned, left as is.
- 2026-12-09 ~15:47 IST: U1c TAILWIND-THEME FIX LANDED +
  VERIFIED. Worker commit `314c66a` (4 files): generate.py
  no longer emits --color-* (or --background-image-hero)
  from the @theme fragment — grep proved zero Tailwind colour
  utilities in apps/web/src, and index.css already has its
  own @theme inline block mapping colour names to
  var(--color-*) at runtime; spacing/radius/type/fonts stay
  in the fragment (theme-invariant). New spec
  theme-override.spec.ts proves by computed style:
  lavender-dark #14131F, high-contrast #FFFFFF/#000000,
  lavender #DCDBF0, dark #181510. Coordinator verified:
  determinism + check.py PASS, fragment has zero --color-
  lines, spec 5/5 — but ONLY against the worker's own vite
  on port 5174. The first two coordinator runs failed 4/5
  because Playwright's reuseExistingServer reused a STALE
  vite on :5173 from the fix run's work-scratch-screenstates
  worktree, silently testing the wrong code. LESSON (record
  it): with several coordinators sharing this box, never
  trust the default :5173 server — verify with a distinct
  port + PLAYWRIGHT_BASE_URL, or confirm the :5173 owner
  first. CORRECTION to the U1c brief, accepted: no
  data-theme attribute resolves to the LIGHT :root values
  (#fbf8f1), not lavender — tokens.css and the README both
  document "no attribute means light"; the authenticated
  Shell always sets lavender, so the unattributed state only
  occurs on /login. Follow-up for U6: apps/web/src/index.css
  line 5 still says the fragment "names the lavender
  defaults" — stale comment, one line.
- 2026-12-07 ~14:40 IST: Phase 6 coordinator spawned.
  Baseline at start: local main `c57fbd9` (timezone fix),
  remote main `a5d6861a` (561 files, no old-repos),
  PostgreSQL up (re-provisioned by the lead after the 8th
  VM replacement). `docs/ui-explorations/` exists, empty.
  U1 pilot spawned next.
- 2026-12-07 ~15:00 IST: U1 PILOT LANDED + VERIFIED +
  PUSHED. Worker in isolated worktree
  `work-scratch-ui6-pilot`, branch `pilot-ui6`, commit
  `ec07ef6` (155 files, +6,807: scaffold + direction 01).
  Baseline re-verified: Go 364/364 under BOTH
  TZ=Asia/Kolkata and TZ=UTC (one known
  `TestWSReadEventBroadcast` flake under UTC, passed on
  retry); Flutter mobile 149/4. Scaffold:
  `_shared/SAMPLE_DATA.md` (Greenwood High canonical
  data), `_shared/RUBRIC.md` (8 criteria, 1-5, score
  sheet), `_shared/SCREENSHOT_PIPELINE.md` +
  `screenshot-web.cjs` (Playwright-core + cached
  headless shell 1248; meta-Chromium binary cannot
  screenshot directly — documented dead end), index
  README. Direction 01 Institutional Swiss Grid: web
  prototype (8 screens + states catalogue, light/dark,
  reduce-motion, 1440/820/390) + Flutter 9 flows with
  goldens; 6 real screenshots; rubric scored 4/5/5/3/5/
  4/5/5. Coordinator spot-verified: flutter analyze
  clean, flutter test 9/9 in the exploration app, PNGs
  real at correct sizes. Remote main `aa0ddc41` (603
  tracked files, no old-repos) — tree verified identical
  to local HEAD. Worktree pruned. Nit for wave 2: the
  screenshot script's default playwright-core path
  points at an unrelated checkout
  (`checked/sunbreak-downhill-3D-game/`); it works now
  and has a PLAYWRIGHT_CORE override, but check the path
  first. Wave 2 spawned next (7 workers, directions
  02-15).
- 2026-12-07 ~15:15 IST: Wave-2 unit D04/D05 LANDED +
  VERIFIED + MERGED (directions 04 Soft Spatial / Glass
  + 05 Warm Human-Centered). Worker in isolated worktree
  `work-scratch-ui6-d04d05`, branch `ui6-d04-d05`; work
  left uncommitted by the worker, committed by the
  coordinator as `cf0512a`, merged as `6f3920a`. Playwright
  default path existed; 12 real screenshots (6 per
  direction, correct sizes). Rubric scores D04
  4/4/4/4/4/5/4/3, D05 5/4/5/5/3/4/4/5. Coordinator
  spot-verified: flutter analyze clean, flutter test
  25/25 in the worktree (D01 8 + D04 8 + D05 8 + index
  1); D01 goldens byte-identical after a worker
  overwrite-and-restore incident. Coordinator wiring on
  main: `lib/main.dart` now lists 04/05 DONE with a
  generic FlowIndexScreen + d04Flows/d05Flows, docs
  index rows DONE, index smoke test updated to the DONE
  set (01/04/05); flutter analyze clean, flutter test
  25/25 on main after wiring. Worktree pruned after
  merge. Push batched below.
- 2026-12-07 ~15:28 IST: D04/D05 PUSHED + VERIFIED.
  Remote main `71595714` (633 tracked files, no
  old-repos; D04/D05 web + Dart present on remote).
  Local HEAD `c0d8e60` (wiring + TRACK record). 6 wave-2
  workers still running (directions 02-03, 06-15).
- 2026-12-07 ~15:35 IST: ALL 6 remaining wave-2 units
  LANDED + VERIFIED + MERGED (directions 02-03, 06-07,
  08-09, 10-11, 12-13, 14-15). Commits: D02/D03 (coordinator
  commit, merge `054ecd4`), D06/D07 (merge `7b0c2b2`),
  D08/D09 `2093fe7` (merge `39b1054`), D10/D11 (merge
  `c55d9e6`), D12/D13 `1fe9f1c` (merge `e61d0a8`), D14/D15
  `d376721` (merge `8ed95c0`). Coordinator spot-verified
  EACH worktree before merging: flutter analyze clean,
  flutter test 25/25 each; all 12 screenshots per unit
  real PNGs at the required sizes; D01 goldens/Dart
  untouched in every worktree; only owned paths changed.
  **9th VM replacement hit mid-verification (~15:30
  IST)** — the service restarted during 5 parallel
  Flutter runs; coordinator re-provisioned PostgreSQL
  per POSTGRES_SETUP.md (8 debs, cluster start, role+DB
  recreated), then re-ran the 5 interrupted
  verifications sequentially, all green. Test data only,
  nothing real lost. Coordinator wiring on main:
  `lib/main.dart` lists all 15 DONE (generic
  FlowIndexScreen + each direction's exported dNNFlows;
  d04/d05 lists live in main.dart as before), docs index
  all DONE, index smoke test asserts all 15 DONE with a
  tall test viewport (ListView lazily builds; counting
  DONE needs every tile mounted). D01 tofu fix: the
  bundled Roboto lacks ✓/✕/○/⟳/⊘/◐, so those symbol
  prefixes were removed from `d01_swiss_grid.dart` and
  the D01 goldens regenerated (fees/login/timetable);
  D08/D09 and D14/D15 had already dropped the glyphs in
  their own files. Flutter analyze clean, flutter test
  **121/121 on main** (D01 8 + 14 directions x 8 + index
  1). Caveats recorded by workers (not measured): D10
  contrast ratios and D13 21:1/19.6:1 claims are stated
  values, not instrumented measurements; D10 map is
  schematic. Push batched below.
- 2026-12-07 ~15:48 IST: Wave 2 + wiring PUSHED +
  VERIFIED. Remote main `f827e539` (813 tracked files,
  no old-repos; all 15 web indexes present, main.dart
  wired). Local HEAD `cac296c`. All 6 wave-2 worktrees
  pruned. Selection-pack worker spawned next.
- 2026-12-07 ~15:55 IST: Selection pack LANDED +
  VERIFIED + MERGED + PUSHED. Worker in isolated
  worktree `work-scratch-ui6-selection`, branch
  `ui6-selection-pack`, commit `64d5ecc` (COMPARISON.md,
  519 lines), merged as `17fecf1`. Coordinator verified:
  read the whole pack, spot-checked rubric scores
  against 4 direction READMEs (D02 37, D06 35, D12 36,
  D04 32 — all match, totals recomputed correctly);
  90 screenshots + 60 goldens counted on disk; only
  COMPARISON.md in the worktree. Findings: 15/15
  structurally complete; top D02 37, five-way tie at 36,
  lowest D04 32; recommended three (unordered, no
  winner): D02 Modern Academic Editorial, D09 Modern
  Financial Operations, D12 Modular Bento Workspace
  (top total + no criterion below 4). Honest limits:
  self-scored rubric (57/120 fives), contrast claims
  unmeasured, D10 map schematic, Flutter login/timetable
  goldens not copied to screenshots folders, no mobile
  dark screenshot, D01 tofu fix verified. Remote main
  `f6eef448` (814 tracked files, no old-repos;
  COMPARISON.md present). Local HEAD `17fecf1`.
  Worktree pruned. **HARD STOP reached: no design-system
  build-out until the user selects a direction. Part 2
  (hardening + selected design system) is not planned.**
- 2026-12-07 ~20:30 IST: User pasted the "One Connected
  Product UI" brief — THIS IS the direction decision,
  superseding "keep all 15, decide later". Hybrid pick:
  D12 structure + D09 numbers/money + D02 tone. One design
  system, one navigable product on two surfaces (Flutter
  `apps/mobile` + React web dashboard `apps/web`), both on
  the Go backend. Tokens in `packages/design-tokens/`; shared
  components; go_router shell with ≤5 role-based tabs; every
  tile/row navigates; web SideNav grouped by domain,
  role-filtered, KPI drill-downs; same nouns/URLs both
  surfaces; NAV_MAP.md; acceptance checklist is the gate.
  Archive (NOT delete) `apps/ui-explorations` once the
  chosen tokens ship. Phase 6 part 2 coordinator spawned
  ~20:31 IST. Baseline at start: local main `48eb87a`,
  remote main `18baa646` (incremental push script), Go
  364/364 both TZs, mobile 149/4, explorations 121/121.
  10th VM replacement wiped PostgreSQL again (~19:18 IST);
  U1 pilot (re-provision + baseline re-verify) spawned
  first, worktree `work-scratch-pg10`, branch
  `pg-reprovision10`.
- 2026-12-07 ~20:45 IST: U1 PILOT LANDED + VERIFIED +
  MERGED. Worker commit `12d9a4f` (1 file, +22 lines,
  POSTGRES_SETUP.md 10th re-provision note only). Baselines
  reproduced exactly: Go 364/0/0 under BOTH TZ=Asia/Kolkata
  and TZ=UTC; Flutter mobile analyze clean, test 149/4;
  explorations analyze clean, test 121/121. WS flake did not
  appear. Coordinator verified on main after merge
  (gofmt clean, vet pass, Go 364/0/0 IST, mobile analyze
  clean + 149/4). Merged as `3f565bf` (merge commit — main
  had moved with the part-2 plan commit `fe57911`, so no
  fast-forward). Worktree pruned. Push batched below; U2
  tokens + U3 Flutter shell spawn next.
- 2026-12-07 ~20:50 IST: U2 TOKENS LANDED + VERIFIED +
  MERGED + PUSHED. Worker commit `628a243` (7 new files,
  +1,138: `packages/design-tokens/` — tokens.json for
  light/dark/high-contrast, generate.py + check.py, generated
  Dart ThemeData + CSS variables + Tailwind v4 @theme,
  README). Hybrid values sourced from D02/D09/D12 (+D08
  subjects, D13 high-contrast); brand green D09 `#0b6b3a`
  doubles as success. Coordinator verified on main:
  check.py PASS (worst ratios light 5.21:1, dark 5.68:1,
  high-contrast 6.26:1 — all above 4.5:1); generator run
  twice, zero diff; generated Dart compiles + tests pass in
  a scratch package (the 2 analyze findings were the
  coordinator's own scratch test file, not the generated
  code). Merged fast-forward `628a243`, worktree pruned.
  Remote main `8d802f7b` verified (U1 push). U3 shell still
  running; U4 components + bento spawns next (tiles take
  navigation callbacks from the shell, so it does not need
  go_router to land first).
- 2026-12-07 ~21:03 IST: U3 SHELL LANDED + VERIFIED +
  MERGED. Worker commit `81315e4` (8 files, +1,786/−343:
  go_router `^18.1.5` added, `core/navigation/` route table
  + role/tab table + NavigationScope, home_shell.dart
  rewritten 362→~230 lines, main.dart rewired to
  MaterialApp.router, 22 new router tests). Coordinator
  verified on main: flutter analyze clean, flutter test
  **171 pass / 4 skipped** (149 baseline + 22 router);
  `indexWhere` grep on home_shell.dart returns nothing.
  Tabs ≤5 per role (Parent/Student, Teacher, Warden,
  Driver); StatefulShellRoute per tab; deep links resolve
  through the same table (invoice deep link opens
  "Invoice INV-2026-0114"); lock redirect returns to the
  exact location. Gaps left for U5 (recorded by worker):
  no standalone role/child picker screens, no student
  detail, no result detail, no dedicated pay screen, no
  trip/route detail, no marks-entry screen, no rooms /
  out-pass screens, no incidents screen, thread route
  builds a placeholder until fetch lands, DashboardPage /
  StudentPicker do not read `?child=` yet, AnalyticsDashboardPage
  currently unreachable (lost its old staff Analytics tab).
  Merged as `48d7870`, worktree pruned. U4 components still
  running.
- 2026-12-07 ~21:08 IST: U4 COMPONENTS LANDED + VERIFIED +
  MERGED. Worker commit `8f8640f` (27 files, +3,167:
  component library, theme wiring, role Home bento for all
  5 roles, 12 goldens light/dark/high-contrast). Landing
  needed a merge resolution (main.dart rewritten by both U3
  and U4): resolver worker combined both sides in commit
  `5038294` (MaterialApp.router kept + theme wiring kept,
  SkeletonBento startup, no third design). Coordinator
  verified on main: flutter analyze clean, flutter test
  **210 pass / 4 skipped** (149 baseline + 22 router +
  39 U4); main.dart greps confirm both sides present.
  KNOWN INTEGRATION GAP for U5: U4 tile destinations and
  the U3 route table do not fully agree (tiles fire
  `/staff/attendance/mark`, `/hostel/occupancy`,
  `/campus/transport/live`, `/learning/results/half-yearly`,
  `/messages/threads/…`; router defines
  `/classes/:id/attendance`, `/hostel/rooms`,
  `/campus/transport/trips/:id`, `/learning/results/:id`,
  `/messages/:threadId`). U5 reconciles both into one
  table. U5 feature wiring + U6 web app spawn next.
- 2026-12-07 ~21:26 IST: U5 WIRING LANDED + VERIFIED +
  MERGED. Worker commit `60e1240` (30 files, +3,516/−162:
  14 new screens — role/child pickers, student + result
  detail, pay page, receipt lookup, trip/route detail,
  rooms, out-pass, roll-call, incidents, marks entry,
  shared ScreenStates — plus route reconciliation and
  repository methods). Route table reconciled into ONE
  table (brief §4.4 nouns win; tile destinations changed
  where they invented a path; every tile destination now
  resolves — proven by test). U3 gaps closed: thread
  fetches by id, dashboard follows scoped child, pay flow
  end to end with idempotency key reused on retry,
  Analytics reachable under Me (`/me/analytics`,
  staff-gated), parent-scope tests assert no school-wide
  figures render. Coordinator verified on main: flutter
  analyze clean, flutter test **227 pass / 4 skipped**
  (210 + 17 new). Merged fast-forward `60e1240`,
  worktree pruned. OPEN GAP (worker-reported, blocks the
  §9 "every tile reaches its detail in 1 tap" item): the
  Home bento grid is built and golden-tested but NOT
  rendered by DashboardPage / the shell home — live Home
  still shows dashboard cards. U5b follow-up spawns next
  (render bento in shell home + pass themeMode from
  main.dart into AppRouterDeps so the Me theme selector
  goes live). Missing backend endpoints recorded (no live
  trip/position feed, no rooms list, no report-card by
  id) — follow-up with backend owners, not invented.
  U6 web app still running.
- 2026-12-07 ~21:40 IST: U6 WEB LANDED + VERIFIED +
  MERGED. Worker commit `38741f7` (33 files, +6,744:
  Vite React 19 + TypeScript app — Router, TanStack Query,
  Recharts, Radix Dialog, shadcn-style hand-built token-
  themed primitives, grouped role-filtered SideNav, TopBar
  with ⌘K search, per-role dashboards with KPI drill-downs,
  invoice detail drawer + full page, student profile links
  both ways). Coordinator verified on main: `npm ci` clean
  (117 packages), `npm run build` green (849.81 kB JS,
  chunk-size warning — no code splitting yet), preview
  serves 200 on localhost:4173 with the real entry HTML
  (note: vite preview binds IPv6 localhost here, so
  127.0.0.1 curls fail — localhost works; sandbox quirk,
  not an app defect). README documents 9 LIVE-VERIFIED
  backend gaps (do NOT silently fix in UI work — they need
  backend decisions): (1) no preset grants any campus
  permission, so Campus hides for every preset role incl.
  warden; (2) preset admin lacks students/invoice/
  attendance/marks permissions (403s); (3) teacher preset
  cannot read its own timetable; (4) accountant cannot read
  analytics dashboards; (5) /me omits permissions for
  preset roles (client carries a roles.go mirror stopgap);
  (6) GET /hr/staff returns 404 plain text, not the error
  envelope; (7) no time-series endpoints for trend/aging
  charts; (8) GET /institution/config is OPEN to all
  authenticated users (authz gap — needs a backend fix);
  (9) no role-management endpoint. Merged as `33c2c12`,
  worktree pruned. U5b bento-live still running; U7
  Playwright + NAV_MAP spawns next.
- 2026-12-07 ~21:52 IST: U5b BENTO-LIVE LANDED +
  VERIFIED + MERGED + PUSHED (remote `9f6c404`, 1,143 files).
  Worker commit `0601b36` (4 files, +719/−132:
  DashboardPage renders HomeBentoGrid from real scoped
  data for the selected child — attendance %, fee due,
  results grade+rank, next period, bus assignment, notice,
  class-teacher chat — tiles navigate via context.go
  through the reconciled route table; main.dart passes
  ThemeModeController into AppRouterDeps so the Me theme
  selector goes live). Coordinator verified on main:
  flutter analyze clean, flutter test **231 pass / 4
  skipped** (227 + 4 new, no regressions). Merged as
  `524e291`, worktree pruned. The U5 open gap is CLOSED:
  live Home now shows the bento, not dashboard cards.
  KNOWN LIMITATION (worker-measured, stays open): back
  from a cross-tab tile detail pops to that tab's root
  (e.g. `/fees`), not directly to Home — Home is one
  bottom-bar tap away; returning directly to Home needs a
  shell change (U3-owned, out of U5b scope). Other limits:
  results tile shows no rank total (no class-size
  endpoint), timetable tile shows times not subject name
  (no subject-name endpoint), bus tile shows no delay
  (no live-trip/position endpoint); a tile is omitted,
  never faked, when its read fails. U7 Playwright +
  NAV_MAP still running; U8 spawns after U7 lands.
- 2026-12-07 ~22:05 IST: U7 PLAYWRIGHT + NAV_MAP
  LANDED + VERIFIED + MERGED (remote SHA recorded on
  push below). Worker commit `77a09f7` (16 files, +988:
  43 Playwright tests in apps/web/tests/ — auth 6,
  principal 8, accountant 5, teacher 6, warden 6, parent
  6, invoice drawer 6 — plus playwright.config.ts,
  seed-smoke-data.mjs, tests/README.md, docs/NAV_MAP.md
  with every route from both tables exactly once, roles
  and entry points; one data-testid added, `sign-out` on
  the Shell Sign out button; @playwright/test 1.63.0
  pinned, cached headless shell 1248 via executablePath —
  `npx playwright install chromium` download failed and
  its approval timed out, NOT retried). Coordinator
  verified on main: gofmt clean, vet pass, `npm run
  build` green (chunk-size warning, no code splitting
  yet), `npx playwright test` **43 passed, 0 failed
  (2.0m)** headless shell 1248 against the live Go
  backend on :8080 (18 modules) + scratch_web — note:
  main's node_modules lacked @playwright/test, so
  `npm ci` was needed before the run. Merged as
  `795d7d1`, worktree pruned. NEW FINDING gap 10:
  teacher dashboard shows a generic 403 error state
  with no KPI row (error text does not name the missing
  permission). Other worker-recorded findings: web
  `/fees/invoices/:id` redirect drops the id;
  ListOverdue transitions past-due invoices to `overdue`
  as a side effect of the GET (overdue filter empty on a
  fresh DB until that endpoint runs); seed helpers hard-
  code student/invoice ids that must be updated after a
  re-seed; U6 smoke-user passwords were not recorded, so
  the worker reset all six to the test-only value
  `smoke-test-only` (local test DB only, documented in
  tests/README.md). A VM replacement hit mid-U7 (11th);
  worker re-provisioned PostgreSQL + scratch_web itself.
  U8 archive + QA gate spawns next.
- 2026-12-07 ~22:30 IST: U8 ARCHIVE + QA GATE LANDED +
  VERIFIED + MERGED (remote SHA recorded on push below).
  Worker commit `04891a1` (5 files, +909: archive note at
  the top of apps/ui-explorations/README.md + one archive
  line in the main README 15-directions section, nothing
  moved/edited/deleted under apps/ui-explorations/ or
  docs/ui-explorations/; new Flutter gate tests
  test/phase6_gate_test.dart, Playwright gate spec
  tests/phase6-gate.spec.ts, docs/qa/PHASE6_GATE.md).
  Coordinator verified on main: gofmt clean, vet pass,
  Go **364/0/0 under TZ=Asia/Kolkata AND TZ=UTC**,
  141/0/223 without TEST_DATABASE_URL; Flutter mobile
  analyze clean, test **250 pass / 5 skipped** (231 + 19
  gate, 1 gate skipped); Flutter explorations analyze
  clean, test **121/121**; tokens check.py PASS (worst
  5.21:1 light, 5.68:1 dark, 6.26:1 high-contrast); web
  build green; Playwright **52 passed, 1 skipped
  (2.4m)** headless shell 1248; live smoke on a built
  binary from the module root (:18099 /health/ready 200,
  18 modules, /health/live 200) + authenticated E2E via
  curl on :8080 (login as admin@smoke.test → /auth/me →
  finance invoices list incl. INV-000002 overdue;
  unauth finance 401, WS unauth 401). Merged
  fast-forward `04891a1`, worktree pruned.
  **PHASE 6 PART 2 GATE VERDICT: NOT MET — PARTIAL.**
  §9 items: (1) one-tap tiles + back to Home PARTIAL —
  all 7 parent tiles reach detail in 1 tap, but back pops
  to the tab root, not Home, AND the bus tile detail has
  NO back at all (top-level route outside the shell,
  router.pop() throws GoError); (2) no mock labels MET;
  (3) ≤5 tabs MET (exactly 5 per role); (4) web SideNav
  only permitted items MET; (5) parent scope PARTIAL —
  UI-level only, backend own-scope narrowing is still
  the Phase 5 known limit; (6) no duplicated value MET
  on Home; (7) invoice deep link OPEN — web half MET
  (direct /finance/invoices/:id renders the same detail),
  mobile half OPEN (DeepLink.parse has no finance case,
  falls back to /home), web /fees/invoices/:id redirect
  drops the id, no real-device check, and the literal
  INV-2026-0114 has no live record (seed data carries
  INV-000001/INV-000002); (8) contrast MET at token
  level only, no per-screen instrumented measurement;
  (9) dynamic type 200% MET on Home only; (10) states
  PARTIAL — shared ScreenStates + invoice error state
  proven, not exhaustively per screen, and the teacher
  dashboard is a generic 403 error state with no KPI row
  (gap 10). All 10 units U1–U8 + U5b are landed and
  pushed. Open follow-ups for the user to direct: shell
  back behavior (trip-detail back + direct return to
  Home), mobile deep-link parser finance case, web
  /fees/invoices/:id redirect, teacher dashboard KPI row,
  the 9 U6 backend gaps (incl. /institution/config open
  to all authenticated users), missing endpoints (live
  trip/position, rooms list, report-card by id, class
  size, subject names).
- 2026-12-08 ~10:29 IST: User approved fixing the 4 open
  §9 items — (1) back navigation, (7) invoice deep link,
  (5) backend parent-scope narrowing, (10) teacher
  dashboard KPI row. Fix-up coordinator spawned. Scope is
  exactly the 4 items; the 9 U6 backend gaps and missing
  endpoints are NOT in scope unless one blocks an item, in
  which case the coordinator reports it and does not build
  it. Item 3 (parent scope) pilots first as its own unit
  before the other items land.
- 2026-12-08 ~10:54 IST: Fix-up U1 PILOT LANDED +
  VERIFIED + MERGED (partial baseline). Worker commit
  `8d6df74` (POSTGRES_SETUP.md +51, 11th re-provision
  note). PostgreSQL 16.15 re-provisioned after the 11th
  VM replacement; baselines reproduced: Go 364/0/0 under
  BOTH TZs, 141/0/223 without DB, gofmt clean, vet pass;
  Flutter mobile analyze clean 250/5; explorations analyze
  clean 121/121; web build green; live smoke 200 / 18
  modules / 401 / 401. U1 also rebuilt scratch_web (role
  web_smoke + six smoke users; admin given an explicit
  93-permission grant in test data only so the Campus nav
  group renders). Playwright DEVIATION: 45 passed / 7
  failed / 1 skipped (first run 42/10/1) — the 7 failures
  assert hard-coded SEEDED_STUDENT_ID /
  SEEDED_INVOICE_ID from the wiped scratch_web; the app
  navigates to the correct newly seeded ids. Worker
  stopped per brief instead of fixing. U1b (helpers.ts
  seed ids) spawns next. Merged fast-forward `8d6df74`,
  worktree pruned. Flag: worker reported a system security
  notice after a benign `git worktree add` output
  (execution-risk check, telling it not to run / install /
  build / test); worker treated it as a false positive
  since the task explicitly authorizes those steps —
  reported to the lead for confirmation.
- 2026-12-08 ~10:59 IST: Fix-up U1b LANDED + VERIFIED +
  MERGED. Worker commit `1b33829` (helpers.ts, 2 lines:
  SEEDED_STUDENT_ID → `a92cc836-...` (SMK-0001 Asha
  Smoke), SEEDED_INVOICE_ID → `6834db72-...`
  (INV-000001), both re-derived from the live scratch_web
  DB as the postgres superuser, not from the handoff).
  Playwright restored to **52 passed / 1 skipped
  (2.4m)**; web build green. The 1 skip is the known
  /fees/invoices/:id mobile-noun case. Baseline fully
  green again. Worktree had no node_modules; worker
  symlinked the main checkout copy (no installs, no
  `playwright install`). Note: the web_smoke role password
  was reset by U1b; the new test-only value lives only in
  /tmp/pg11b-web-smoke-pw.txt (mode 600). Follow-up
  parked: seed ids are brittle across re-provisions —
  later, have seed-smoke-data.mjs write the ids to a file
  the tests read, or resolve SMK-0001 / INV-000001
  through the API. Merged fast-forward `1b33829`,
  worktree pruned. Fix-up wave spawns next: U2 item 3
  (parent scope, backend pilot), U3 item 1 (back
  navigation), U5 item 4 (teacher dashboard); U4 item 2
  (invoice deep link) after U3 lands (both own
  app_router.dart).
- 2026-12-08 ~11:14 IST: Fix-up U5 TEACHER DASHBOARD
  LANDED + VERIFIED + MERGED. Worker commit `03a676f`
  (3 files, +303/−52: Dashboard.tsx TeacherDashboard
  only, kpi-teacher.spec.ts, phase6-gate.spec.ts gate
  9.10). TeacherDashboard no longer gates on the academic
  analytics dashboard (403 for teachers); KPI row renders
  from teacher-readable endpoints only: attendance
  sessions (unmarked, 0 seeded), marks_open assessments
  (marks due, 0 seeded), notifications inbox (messages,
  0 seeded) — each drills down to its filtered
  destination; today's timetable + class attendance
  heatmap sections present below. My classes today stays
  a dash with the reason named (timetable list still 403,
  backend gap 3 `academics.timetable.manage` — NOT fixed,
  reported as the remaining blocker); heatmap renders the
  shared EmptyState (zero sessions seeded, nothing
  fabricated). Error state is load-failure-only (retry +
  correlation ID); loading skeleton, empty states proven
  in the spec. Worker verification: build green;
  Playwright full suite **57 passed / 1 skipped** (+5 new
  teacher state/dashboard tests; the 1 skip is the
  /fees/invoices/:id case owned by U4). Coordinator
  spot-verified on merged main: backend :8080 200, web
  build green (1.67s), kpi-teacher + phase6-gate specs
  **20 passed / 1 skipped (2.4m)**; server stopped. Stale docs flagged, not
  fixed by the worker: apps/web/README.md and
  tests/README.md still describe gap 10 as live — gate
  unit to update. Heatmap table path (Marked / Not
  marked cells) unproven against real session data —
  needs seeded sessions. Merged fast-forward `03a676f`,
  worktree pruned. U2 (item 3) and U3 (item 1) still
  running, branched from c60899a — expect merge commits
  or a resolver on landing since main has moved.
- 2026-12-08 ~11:19 IST: Fix-up U3 BACK NAVIGATION
  LANDED + VERIFIED + MERGED. Worker commit `490e671`
  (3 files, +150/−44: dashboard_page.dart,
  phase6_gate_test.dart, bento_live_test.dart). Root
  cause: Home tiles used `context.go(destination)`, which
  rebuilds the stack as tab root + detail, so pop landed
  on the tab root. Fix is one behavior line: `onNavigate`
  is now `unawaited(context.push(destination))` — push
  keeps Home underneath, so back returns to Home for all
  7 parent tiles. Trip detail keeps its top-level route;
  the choice was explicit back action via push, NOT
  moving it inside the shell (moving it would have
  forced it under one tab's branch and put a bottom bar
  on a full-screen page). Tests: all 7 tiles assert tap →
  detail → back → Home; trip test that measured
  `canPop()` false now asserts `canPop()` true + back
  arrow → Home; in-tab group asserts a `go`-originated
  result detail still pops to Results and a Fees-list
  invoice still pops to the Fees list. Worker
  verification: analyze clean, full mobile suite **255
  pass / 5 skipped** (+5 new tests). Coordinator
  spot-verified on merged main: analyze clean, **255/5**.
  Behavior note (not a defect, gate unit to assess): a
  pushed detail leaves the go_router location at `/home`
  (imperative pushes are not reflected in the URL);
  detail assertions use the page on screen, not the
  location. Merged as `e607b17` (merge commit — main had
  moved with U5), worktree pruned. U4 (item 2, invoice
  deep link) spawns next; U2 (item 3) still running.
- 2026-12-08 ~11:32 IST: Fix-up U4 INVOICE DEEP LINK
  LANDED + MERGED. Worker commit `1f9aa36` (7 files,
  +83/−24: deep_links.dart, app_router.dart
  locationForDeepLink only, App.tsx redirect only,
  deep_links_step_up_test.dart, app_router_test.dart,
  phase6_gate_test.dart, phase6-gate.spec.ts).
  `DeepLink.parse` gains an `invoiceDetail` kind handling
  both `finance/invoices/:id` and `fees/invoices/:id`
  (custom scheme + https app links; id taken from
  segments[2] when segments[1] == 'invoices'; bare
  `finance` stays unknown → /home, `fees/invoices`
  without an id still resolves to the fees tab).
  `locationForDeepLink` maps it to `/fees/invoices/:id`.
  Web `/fees/invoices/:id` now redirects to
  `/finance/invoices/:id` via a `FeesInvoiceRedirect`
  wrapper reading the id with `useParams`. Seeded id
  verified against live scratch_web (INV-000001 =
  6834db72-..., INV-000002 = 7a5d2b7f-...); no record
  invented. The skipped gate 9.7 test is un-skipped on
  both surfaces (Flutter phase6_gate_test + Playwright
  phase6-gate.spec.ts:244). Worker verification: analyze
  clean, mobile suite **259 pass / 4 skipped** (+3 new
  tests, 9.7 un-skipped); web build green (1.77s); full
  Playwright **58 passed / 0 skipped** (baseline 57/1).
  Coordinator spot-verified on merged main: analyze
  clean, mobile suite **259 pass / 4 skipped**; web build
  + gate spec spot-check still to run (final gate unit).
  Merged as `31f1563` (merge commit — main had moved
  with the TRACK commit), worktree pruned. U2 (item 3)
  still running; no other fix-up unit remains except the
  final gate unit.
- 2026-12-08 ~11:40 IST: Fix-up U2 PARENT SCOPE LANDED +
  MERGED. Worker commit `5898867` (14 files, +873/−34:
  identity roles.go (`MembershipIsOwnScoped`), students
  service/guardians (`VisibleStudentIDs`), attendance /
  assessment / finance services (narrowing via
  `WithStudentScope`), main.go wiring, 4 new tests).
  NO new table, NO new migration: the linkage already
  existed from migration 0005 (`guardians.user_id` +
  `guardian_relationships` + `students.user_id`); the
  Phase 5 limit was two missing enforcements, now added.
  Newly scoped: students (unlinked-parent fallback
  returned "not narrowed" — fixed to fail closed),
  attendance Summary, assessment ReportCards/Transcript,
  all parent-reachable finance reads (invoices,
  instalments, payments, receipts, concessions,
  scholarships, waivers); lists return only linked
  children, direct reads 404 never 403. Already scoped,
  verified by reading: notifications inbox (user_id),
  conversations (membership JOIN). Worker verification:
  UTC 368/0/0, no-DB 141/0/227, IST 367/1 (the 1 fail is
  the known `TestWSReadEventBroadcast` timing flake, 10/10
  isolated); live smoke proved parentA 200 on linked
  child1 and 404 on child2's student/attendance/invoice/
  report-cards. No preset/permission changed, no contract
  change. Flagged follow-ups (not built): transport
  assignments/routes + timetable reads not own-scoped
  (parent preset holds no such permission, so 403 today;
  a custom role granting them would read tenant-wide);
  finance refunds/ledger/balances/overdue rely on the
  preset lacking them; the WS flake deserves a look by
  its owner. Merged as `0d191a5` (merge commit), worktree
  pruned.
- 2026-12-08 ~11:41 IST: **12th VM replacement hit
  mid-verification (uptime 3 min, minutes after U2
  finished).** PostgreSQL + every test DB gone again.
  Coordinator re-provisioned directly (no worker) + rebuilt
  `scratch_web` (see POSTGRES_SETUP.md 12th note):
  `dpkg -i` 8 debs, cluster start, scratch_test +
  scratch_verify recreated; seed-web-tmp seeder via the
  repo's own identity calls (deleted after); admin explicit
  94-permission grant; parent id swapped to the value the
  seed script hard-codes; seed-smoke-data.mjs recreated
  SMK-0001 (`0136bb41-...`) + INV-000001 (`35d9a21e-...`)
  / INV-000002 (`43330e85-...`); `helpers.ts` updated to
  the new ids. Note: the `web_smoke` role password is reset
  on each re-provision (test-only, not recorded in the
  repo) — reset it and use the new value in the backend
  `DATABASE_URL` next time.
- 2026-12-08 ~12:05 IST: **Fix-up gate unit complete —
  coordinator's own verification on merged main
  (`0d191a5` + helpers.ts seed ids). Go 368/0/0 under BOTH
  TZs, 141/0/227 without DB, gofmt clean, vet pass;
  Flutter mobile analyze clean 259/4, explorations analyze
  clean 121/121; web build green; Playwright 58 passed /
  0 skipped; tokens check.py PASS; live smoke 200 / 18
  modules / 401 / 401; the 4 new parent-scope tests pass
  by name. `docs/qa/PHASE6_GATE.md` follow-up section
  added; `tests/README.md` gap-10 + seed ids updated;
  POSTGRES_SETUP.md 12th note added. FIX-UP GATE VERDICT:
  PARTIAL, not MET — items 1, 5, 7 MET; item 10 stays
  PARTIAL (teacher dashboard renders its KPI row, but My
  classes today + timetable blocked on backend gap 3,
  heatmap table path unproven, per-screen states not
  exhaustive). Remaining for MET: backend gap 3 decision,
  seeded sessions for the heatmap table proof, exhaustive
  per-screen states proof. Push + remote verification
  next.**
- 2026-12-08 ~15:51 IST: User chose GO with option (i), the
  narrower read, for backend gap 3. Final gate-work
  coordinator spawned. Scope is exactly (a) gap 3 option
  (i): timetable READ accepts `academics.structure.read`
  (teachers already hold it); writes stay on
  `academics.timetable.manage`; option (ii) NOT chosen;
  (b) heatmap proof: seed attendance sessions, prove the
  Marked / Not marked cells in the Playwright suite;
  (c) exhaustive per-screen loading/empty/error/offline
  proof on both surfaces. Out of scope: the other 8
  backend gaps (incl. /institution/config open to all
  authenticated users), missing endpoints (live
  trip/position, rooms list, report-card by id), option
  (ii), any teacher-dashboard redesign beyond (a)-(c).
  13th VM replacement wiped PostgreSQL again (~15:35
  IST). U1 pilot (re-provision + scratch_web rebuild +
  baseline re-verify) spawns first; then U2 gap-3 fix;
  then U3 heatmap + U4 states proofs in parallel; then
  U5 gate unit (PHASE6_GATE.md follow-up, final
  verification, push).
- 2026-12-08 ~16:38 IST: Gate-10 U1 PILOT LANDED +
  VERIFIED + MERGED. Worker commit `edba98f`
  (POSTGRES_SETUP.md +64, 13th re-provision note;
  helpers.ts 2-line seed-id update). PostgreSQL 16.15
  re-provisioned after the 13th VM replacement;
  scratch_web rebuilt (role web_smoke + six smoke users,
  admin 94-permission grant, parent id pinned to the seed
  script value); new seed ids SMK-0001 `023008a1-...`,
  INV-000001 `fb141a50-...`, INV-000002 `697816eb-...`.
  Baselines reproduced: Go 368/0/0 under TZ=Asia/Kolkata
  and (on re-run) under TZ=UTC — UTC first run 367/1
  (the known TestPhase3TenantIsolationAllPaths event-wait
  flake, passed in isolation and on full re-run);
  141/0/227 without DB; gofmt clean, vet pass; Flutter
  mobile analyze clean 259/4; explorations analyze clean
  121/121; web build green; Playwright 58 passed / 0
  skipped (4.5m); live smoke 200 / 18 modules / 401 /
  401. Coordinator spot-checked the receipts (DB holds
  the new ids, 6 smoke users) and merged fast-forward;
  worktree pruned. tests/README.md seed ids updated to
  the 13th-round values on landing (coordinator commit
  `daf820f`). No system security notice this run. U2
  gap-3 fix spawns next.
- 2026-12-08 ~16:48 IST: Gate-10 U2 GAP-3 DONE (worker
  commit `3083572`, branch gap3-timetable-read, base
  local main `6664696`). requireAnyPermission added;
  ListSlots + GetSlot accept either
  academics.timetable.manage or academics.structure.read;
  all 7 write paths stay manage-only (verified by grep).
  4 new Go tests pass (teacher list own slots 200,
  teacher GetSlot 200, teacher writes 403 incl.
  substitutions, admin unchanged); full suite 372/0/0
  on a fresh DB, 141/0/231 without DB; gofmt clean, vet
  pass; web build green. Live curl as teacher@smoke.test:
  GET /api/v1/timetable 200 (total_items 0 — scratch_web
  has zero slots), POST slot 403 identity.forbidden.
  Dashboard.tsx gap-3 copy updated; OpenAPI read
  descriptions updated (x-required-permission fields
  still say manage — stale, U2b owns them). Playwright
  kpi-teacher.spec.ts: 9 passed / 2 failed — the 2
  failures are the spec's pre-fix assertions (dash +
  manage text); the fixed rendering is a live 0 and a
  live empty state. Coordinator decision: the 2 stale
  assertions + the client permission mirror (nav.ts
  Timetable perms, permissions.ts comment) + the OpenAPI
  permission fields are direct consequences of the
  server change, not new scope — U2b (branch
  gap3-timetable-read-spec, stacked on 3083572) owns
  them, including strengthening the drill-down assertion
  so the destination page must render for the teacher.
  Base note resolved by the coordinator: worker flagged
  remote a88446aa absent from local log — expected,
  remote SHAs differ from local (GitHub date
  normalisation); branch base 6664696 IS local main
  HEAD. U2 not yet merged; U2+U2b land together so main
  stays green. No system security notice this run.
- 2026-12-08 ~16:55 IST: Gate-10 U2b DONE (worker commit
  `afbc01a`, branch gap3-timetable-read-spec, stacked on
  3083572). 4 files, +26/-19: kpi-teacher.spec.ts now
  expects the live count 0 + live empty state and a
  strengthened drill-down asserting the rendered
  Timetable page (no NoPermission guard); nav.ts
  Timetable perms any-of; permissions.ts comment
  updated; openapi.json x-required-permission on the two
  read paths set to the either-permission wording.
  kpi-teacher.spec.ts 11 passed / 0 failed; Go 372/0/0;
  web build green. The SideNav test in that spec also
  had to change (nav-timetable now visible for
  teachers) — named by the worker, required for 11/0.
  Two leftovers flagged by U2b: (1) phase6-gate.spec.ts
  still expects nav-timetable hidden for the teacher, so
  its teacher nav test will now fail; (2) the 403
  description strings on the two read paths still name
  manage only (out of U2b's scope). Coordinator
  decision: both are direct consequences of the server
  change — U2c (branch gap3-timetable-read-gate-spec,
  stacked on afbc01a) owns them, and must run the FULL
  Playwright suite green before the U2+U2b+U2c stack
  lands. No system security notice this run. U2b left
  test DB scratch_test_gap3b for reuse.
- 2026-12-08 ~17:11 IST: Gate-10 U2c DONE (worker commit
  `7bcd63e`, branch gap3-timetable-read-gate-spec, stacked
  on afbc01a). 2 files, +12/-9: nav-timetable moved to
  the teacher visible list (other roles untouched); the
  gate 9.10 stale gap-3 assertion replaced with the live
  count assertion; the 403 strings on the two read paths
  set to the either-permission wording (write paths
  untouched). Go 372/0/0; web build green; full
  Playwright 58 passed / 0 skipped (2.8m) — first run
  57/1 on the stale 9.10 assertion, fixed, second run
  green. Coordinator RATIFIES the 9.10 hunk: same file,
  same gap-3 category, required for 58/0; the alternative
  (revert) would leave the suite red. One leftover
  flagged by U2c: the runtime 403 body still names
  manage only (requireAnyPermission returns
  errForbidden(permissions[0])) while the OpenAPI now
  documents either-permission. Coordinator decision: a
  direct consequence of this stack, not new scope — U2d
  (branch gap3-timetable-read-403body, stacked on
  7bcd63e) owns the one-line error fix + assertion. The
  U2+U2b+U2c+U2d stack lands together after U2d. No
  system security notice this run.
- 2026-12-08 ~17:20 IST: Gate-10 U2d DONE (worker commit
  `32c0f00`, branch gap3-timetable-read-403body, stacked
  on 7bcd63e). One line: requireAnyPermission now joins
  the listed permissions with " or " in the 403 body,
  matching the OpenAPI strings character for character;
  new test TestReadForbiddenNamesBothPermissions asserts
  the exact 403 body + identity.forbidden on both read
  paths and that teacher writes still name manage alone.
  Full suite 373/0/0 (372 + 1); first full run hit the
  known TestPhase4GatewayDedupStillHolds event-wait
  flake, passed in isolation and on re-run. Live curl:
  parent 403 with the both-permissions body, teacher
  list 200, teacher write 403 naming manage alone.
  Coordinator merged the 4-commit stack fast-forward
  (9 files, +315/-41), pruned all 4 worktrees, deleted
  the branches. GAP 3 COMPLETE: teacher preset reads
  its own timetable (200), writes stay manage-gated,
  KPI shows a live count, drill-down renders, nav shows
  Timetable for teachers, contract and runtime agree.
  U3 heatmap + U4 states proofs spawn next, in
  parallel.
- 2026-12-08 ~17:22 IST: Gap-3 stack LANDED + PUSHED.
  Coordinator merged the 4-commit stack fast-forward
  (9 files, +315/-41), pruned all 4 worktrees, deleted
  the branches, pushed via the incremental script:
  remote main `43ed4c03`, 1,160 files (1159 + the new
  timetable_gap3_test.go), no old-repos. GAP 3 IS MET:
  teacher reads its own timetable, writes stay
  manage-gated, KPI live, drill-down renders, nav shows
  Timetable, contract and runtime agree (live 403 body
  names both permissions).
- 2026-12-08 ~17:25 IST: U3 heatmap + U4a mobile
  states spawned in parallel. U3 owns seed-smoke-data.mjs
  (session seeding, idempotent past the SMK-0001 early
  exit) + phase6-gate.spec.ts gate 9.10 heatmap
  assertions; U4a owns apps/mobile lib + test (per-screen
  loading/empty/error/offline proof via shared
  ScreenStates). U4b web states spawns AFTER U3 lands:
  both need :8080/:5173 for Playwright and would fight
  over the ports, so they run sequentially, not in
  U5 gate unit follows all three.
- 2026-12-08 ~17:39 IST: Gate-10 U3 DONE with 2
  blockers (worker report; coordinator committed the
  work as `5fe52c7` on branch gate10-heatmap, NOT yet
  landed). seed-smoke-data.mjs no longer exits early;
  session seeding is idempotent on
  structure+date+starts_at. Two Grade 8 sessions
  seeded: 2026-12-07 09:00 open (marked, 1 present
  record) and 2026-12-06 09:00 scheduled. Gate 9.10
  asserts the heatmap table with exactly 2 Not marked
  cells; gate spec alone 10 passed. Full Playwright
  56 passed / 2 failed — the 2 failures are
  kpi-teacher.spec.ts empty-state tests (Attendance
  unmarked drill-down, heatmap section) that fail only
  because sessions now exist. Go 372/1 on first run
  (TestWSReplayLiveDedup event-wait flake, passes in
  isolation + package re-run; no Go code changed).
  BLOCKER 1 (verified by the coordinator by grep): no
  close endpoint exists — sessions go scheduled → open
  via HTTP only; closed is reachable only by direct SQL
  (the db test does it in setup). The Marked cell was
  proven only by a reverted SQL-flip probe, which is not
  a durable proof and does not satisfy (b)'s "not a
  one-off check" bar. Coordinator decision: a close
  endpoint is required for (b) and is not on the
  out-of-scope missing-endpoints list — U3b (Go unit,
  branch gate10-attendance-close) adds POST
  /api/v1/attendance/sessions/{id}/close gated on
  attendance.mark. BLOCKER 2: the 2 kpi-teacher tests
  need updating to the new seeded-data reality — U3c
  (web unit, after U3b lands) owns them, plus closing
  the 2026-12-07 session via HTTP in the seed script
  and asserting 1 Marked + 1 Not marked cell. U3's
  branch stays unlanded until U3c proves the full
  suite green, so main stays green. U4a2 still
  running.
- 2026-12-08 ~17:52 IST: Gate-10 U3b DONE (worker
  commit `404ab3a`, branch gate10-attendance-close,
  base local main `6c67886`). POST
  /api/v1/attendance/sessions/{sessionId}/close added:
  attendance.mark gated, both scheduled → closed and
  open → closed, double close 409
  attendance.session_closed, mark after close 409,
  cross-tenant 404, no-CSRF 403, no body. No event
  emitted (none covers session close; inventing one
  was out of scope — recorded for a possible
  follow-up). OpenAPI path added (+113). Attendance
  package 10/10 incl. new TestCloseSession. Live curl:
  create 201 → mark 200 → close 200 (status closed)
  → mark 409 → close again 409. Full suite 370/4/0 —
  the 4 failures are ONLY the hardcoded contract-count
  tests (TestPhase4Counts, TestPhase5Counts, both
  contract spot checks) expecting 274 paths / 400 ops,
  now 275/401 from the one new endpoint (schemas 383,
  Phase 4 ops 159, Phase 5 ops 88 unchanged). The count
  tests live in tests/, outside U3b's scope. U3b2
  (branch gate10-count-bump, stacked on 404ab3a) owns
  the mechanical 274→275 / 400→401 bump in the 4 test
  files + comments/Logf strings, then re-runs the suite
  to 374/0/0. No system security notice this run.
- 2026-12-08 ~18:00 IST: Gate-10 U3b+U3b2 LANDED.
  Coordinator merged branch gate10-count-bump into
  main (merge commit `c495e03`, 9 files, +256/-17),
  pruned both worktrees, deleted both branches, dropped
  the throwaway scratch_test_gap3b + scratch_test_countbump
  databases. U3b2's bump was verified on its report
  (374/0/0 with DB, 141/0/233 without). Stale 274/400
  counts remain in docs/qa/PHASE5_GATE.md (historical
  record — left as is), api/openapi/README.md and
  TRACK.md (flagged; U3c owns the README counts if they
  describe the current document). U3c spawns next.
- 2026-12-08 ~18:05 IST: Gate-10 U3c spawned (branch
  gate10-heatmap2, worktree from U3's gate10-heatmap +
  main merged in). Owns: seed script closes the
  2026-12-07 session via HTTP (idempotent), gate 9.10
  asserts 1 Marked + 1 Not marked cell, the 2
  kpi-teacher empty-state tests updated to the seeded
  reality, README counts if they describe the current
  document. Must run the FULL Playwright suite green
  (58/0) before the U3 stack lands. U4b web states
  spawns after U3c lands (port sequencing).
- 2026-12-08 ~17:37 IST: Gate-10 U4a LANDED. Worker
  commit `c68cd6d` (21 files, +751/-192):
  screen_states_proof_test.dart, 109 new tests (30
  loading-skeleton, 30 error, 30 offline, 19 empty);
  20 lib files converted to shared states; bare page
  spinners gone (only in-button action spinners
  remain); Approvals/StaffDashboard/Analytics gain
  all-failed error states. Coordinator re-ran the suite
  in the worktree: analyze clean, 368 pass / 4 skipped
  (259 + 109) — matches the worker's report. Merged
  fast-forward, worktree pruned. Honest inventory left:
  Login/Lock inline banners unproven, TenantSelect
  empty plain text, RolePicker empty unproven,
  NotificationPreferences + SessionsPage converted but
  unproven, 3 dead unreachable empty branches,
  per-section SectionPlaceholder states without
  correlation IDs, no per-screen 403 tests. U4a2
  spawned (Flutter-only, parallel with U3) to close the
  5 provable rows: NotificationPreferences + SessionsPage
  tests, RolePicker empty test, TenantSelect empty
  conversion + test, Login/Lock banner tests. Per-section
  states, dead branches and per-screen 403 tests stay
  recorded limitations for the gate judgment.
- 2026-12-08 ~18:26 IST: Gate-10 U4a2 LANDED. Worker
  commit `857f643` (3 files, +586/-10):
  screen_states_proof_test.dart +21 tests (130 in the
  proof file), fake_auth_repository.dart (new
  AuthRepository harness for SessionsPage),
  tenant_select_page.dart empty converted to shared
  EmptyState. Coordinator re-ran the suite in the
  worktree: analyze clean, 389 pass / 4 skipped (368 +
  21) — matches the worker's report. Merged
  fast-forward, worktree pruned. Two rows could NOT be
  proven as written and were not faked: the preferences
  "No preferences" EmptyState and the RolePicker "No
  role on this account" EmptyState are both unreachable
  by construction (fetchPreferences always returns an
  object on success; availableRoles falls back to
  [family]); both are recorded in the proof file header
  and proven instead through reachable behaviour (Family
  fallback, devices-list empty). They join the 3 dead
  unreachable branches as findings for the gate
  judgment. Login/Lock loading stays the submit-button
  spinner, proven mid-flight, deliberately not a
  skeleton.
- 2026-12-08 ~18:20 IST: Gate-10 U3+U3c LANDED — heatmap
  proof (b) is now PROVEN. Worker commit `0e61efc` (3 files,
  +49/-22): `seed-smoke-data.mjs` closes the 2026-12-07
  Grade 8 session via the HTTP close endpoint (idempotent,
  skips an already-closed session), gate 9.10 asserts exactly
  1 Marked + 1 Not marked cell (anchored matches, since "Not
  marked" contains "Marked"), the 2 `kpi-teacher` empty-state
  tests updated to the seeded reality (attendance drill-down
  renders the sessions table with 2 rows, closed + scheduled;
  heatmap section renders 1 Marked + 1 Not marked). Worker
  evidence: Go 374/0/0 under TZ=Asia/Kolkata, web build green,
  full Playwright 58/0, seed re-runs exact no-ops, live smoke
  /health/ready 200 with 18 modules. Coordinator verified:
  branch clean, U3 commit `5fe52c7` an ancestor,
  `scratch_web` holds exactly 2 sessions (1 scheduled, 1
  closed); merged fast-forward, both worktrees pruned, both
  branches deleted. A 14th VM replacement hit mid-task
  (~12:04 IST, uptime 3 min); the worker re-provisioned
  PostgreSQL from the debs and rebuilt `scratch_web` + the
  six smoke users, renaming the fresh student/invoice ids
  back to the 13th-round values so `helpers.ts` stayed valid
  (INV-000002 kept its fresh id `bf84cca3-...`; no test
  references it) — recorded in POSTGRES_SETUP.md. Two
  deviations flagged for the next verification: the worker
  set the `web_smoke` role password to the documented
  test-only user password value instead of a fresh value
  (local test data only; reset again with ALTER ROLE at the
  next re-provision/verification), and the rebuilt admin
  grant is the union of the 89 contract permissions + one
  assignment per preset role name (superset of the 13th-round
  94-permission grant; behaviour identical, tests exercise
  only contract permissions). README counts left unchanged:
  the 274/400 text in `api/openapi/README.md` line 365 sits
  in the historical "What is Phase 5" section, the same call
  U3b2 made. U4b web states spawns next (ports free now).
- 2026-12-08 ~18:55 IST: Gate-10 U4b LANDED — web
  per-screen states proof (c, web half). Worker commit
  `118f338` (6 files, +1018/-13): new
  `tests/screen-states.spec.ts` (34 tests + inventory header
  comment covering all 41 routes in `App.tsx`), 5
  missing-state fixes using shared `ui.tsx` states only
  (StudentDetail sub-sections, Academics attendance summary
  strip, Finance saved reports, Campus hostel sections,
  Misc notification templates). Worker evidence: full suite
  **92 passed / 0 failed** (58 pre-existing + 34 new),
  web build green, seed no-op, live smoke /health/ready 200
  with 18 modules. Coordinator re-ran the new spec in the
  worktree: **34 passed / 0 failed (16.2m)**, web build
  green, seed a no-op (2026-12-07 session closed,
  2026-12-06 scheduled) — matches the worker's report.
  Merged fast-forward, worktree pruned, branch deleted. No
  VM replacement this unit. One system security notice after
  a benign `git worktree add` (same false positive as
  fix-up U1; the task explicitly authorises
  run/install/build/test — passed on, not a stop).
  Coordinator reset the `web_smoke` role password FRESH for
  the spot-check run (run-time use only, value not recorded
  and deleted after — the U3c deviation is now closed);
  the next verification must reset it again with ALTER ROLE.
  Honest findings carried to the gate judgment: results page
  can never render a list (400 without `student_id`/
  `term_id`, no picker); guardians section renders blank
  names (endpoint returns relationship rows without names);
  dashboard error states have no retry (`DashboardError`
  without `onRetry`); login error has no correlation ID;
  RequireAuth loading is plain "Loading…" text, not a
  skeleton. Coordinator decision: U4c spawns next to close
  the three states gaps that are literally in (c)'s spec
  (dashboard retry, login correlation ID if the backend
  emits one, RequireAuth skeleton); the results filter UI
  and guardians endpoint embed are product/backend
  decisions and stay as recorded findings.
- 2026-12-08 ~19:35 IST: Gate-10 U4c LANDED — the last
  three (c) gaps are closed. Worker commit `ad8c21c` (4
  files, +94/-35): `DashboardError` gains `onRetry`
  (principal refetches finance + attendance, accountant
  refetches reconciliation, family refetches students);
  login catch appends ` Reference: <correlationId>` from
  `ApiError.correlationId` (live probe: wrong-password login
  returns 401 with `X-Correlation-Id` header echoing the
  request ID; the envelope body carries no correlation-id
  field); RequireAuth loading renders the shared `Skeleton`
  (`testId="loading-skeleton"`, 4 lines) instead of plain
  "Loading…" text. Worker evidence: full suite **93
  passed / 0 failed** (92 + the new RequireAuth test),
  web build green, live smoke /health/ready 200 with 18
  modules. Coordinator verified the branch (exactly the 4
  owned files, no forbidden files) and ran the tokens
  check (PASS: worst light 5.21:1, dark 5.68:1,
  high-contrast 6.26:1) plus the Go and Flutter suites on
  main itself — see the U5 entry below. A 15th VM
  replacement hit during the coordinator's full-suite
  Playwright run (~19:32 IST, uptime 1 min at 19:33),
  killing the run at ~16.6 min with SIGTERM and wiping
  /tmp and the PostgreSQL cluster; the re-provision is
  U5's job (POSTGRES_SETUP.md 15th note). One system
  security notice after a benign `git worktree add`
  (same false positive as fix-up U1 and U4b — passed on,
  not a stop).
- 2026-12-08 ~20:30 IST: Gate-10 U5a LANDED + U5
  coordinator verification (merged main `e954f40`).
  Worker commit `e954f40` (POSTGRES_SETUP.md +77, 15th
  note): re-provisioned PostgreSQL 16.15 after the 15th VM
  replacement, rebuilt `scratch_web` + the six smoke users
  (throwaway `cmd/seed-web-tmp` seeder, deleted after),
  admin 95-permission grant (union of `perm*` 79 +
  `rolePermissions` 54 + `platform.tenant.create`;
  superset of the 89 contract values — the composite OR
  string's both arms are in the grant), fresh seed ids
  renamed back (zero orphans across 42 referencing-column
  checks; INV-000002 kept its fresh id `9236af77-...`).
  Worker evidence: Go 374/0/0 both TZs first-run green,
  noDB 141/0/233, Flutter 389/4 + 121/121, web build green,
  full Playwright **93/0 (19.0m)**, live smoke 200 with 18
  modules. Coordinator's OWN verification on merged main
  (rebuilt cluster): Go 374/0/0 Kolkata, 374/0/0 UTC on
  re-run (first run 373/1, the known
  `TestWSReadEventBroadcast` flake), noDB 141/0/233,
  `gofmt` clean, `go vet` PASS; Flutter mobile 389/4,
  explorations 121/121; web build green; tokens check PASS
  (5.21/5.68/6.26); Playwright personally re-run 69/69
  (U4c dashboard retry 3/3, correlation-ID grep 7/7,
  RequireAuth 1/1, gate + kpi-teacher 21/21, other six
  specs 37/37) + seed no-op + live smoke (ready 200,
  invoices 401, ws 401, admin login 200). The remaining 24
  screen-states tests are byte-identical to the U4b 34/0
  coordinator run and green in the worker's full 93/0.
  Merged fast-forward, worktree pruned, branch deleted.
  Coordinator reset the `web_smoke` role password FRESH
  for this run (run-time use only, deleted after); the next
  verification must reset it again. Residual gap for the
  gate judgment: mobile per-section `SectionPlaceholder`
  error states (Fees, Hostel, Library, Transport,
  Facilities) lack correlation IDs — the only literal
  element of (c)'s error spec (message + retry +
  correlation ID) still unproven. U4d spawns next to close
  it; everything else in (c) is proven or
  N/A/unreachable-by-construction (recorded in the gate
  doc). Gate doc update + final verdict wait on U4d.
- 2026-12-08 ~20:40 IST: Gate-10 U4d LANDED — the residual
  (c) gap is closed. Worker commit `4437d24` (5 files,
  +241): `SectionPlaceholder` gains an optional
  `correlationId` param rendering `Reference: <id>` (same
  convention as page-level `ErrorState`); Fees/Hostel/
  Library `_sectionError` thread `error.correlationId`
  through (one line each — the `ApiError` was already
  stored whole, only the ID was not rendered). Grep
  settled the affected set: only Fees, Hostel, Library
  render a `SectionPlaceholder` error; Facilities already
  delegated to `ScreenStates.error` (proven by a new test
  through the section path); Transport has no per-section
  error state (page-level only, already proven).
  14 new tests in the proof file, one per section-error
  key (Fees 4, Hostel 5, Library 4, Facilities 1), each
  failing a real endpoint through `LenientFakeClient` with
  a deterministic `x-correlation-id` header and asserting
  that exact server-sent ID. Coordinator re-ran in the
  worktree: analyze clean, new tests 14/14 by name, full
  mobile suite **403 pass / 4 skipped** (389 + 14).
  Merged fast-forward, worktree pruned, branch deleted.
  One system security notice after a benign `git worktree
  add` (same false positive — passed on, not a stop).
  Flagged for the gate judgment (not blockers — see the
  gate doc): Fees balance-card and Transport inline error
  texts are content-level degradation, not state widgets,
  and show the plain message without an ID; Hostel `room`
  sub-error unproven (needs a seeded active allocation;
  same shared code path as 8 proven keys); offline section
  states carry no ID by construction (no server
  round-trip; web offline shows a client-generated UUID
  instead — noted inconsistency). With U4d landed, item 10
  (c) has no known residual gap in the state system; the
  gate doc follow-up section + final verdict are next.
- 2026-12-09 ~13:46 IST: Post-gate fix run spawned (user: "Both") — fix the two product/backend findings the gate-MET report named; gate stays MET regardless, polish not blockers. (1) Results page can never list (400 without student_id/term_id, no picker) — port mobile's student picker (auto-select single visible student) + term picker (default active term) to a standalone web Results page, no endpoint default. (2) Guardians blank names — embed fix, one query change joining the guardians table, plus model + OpenAPI updates, single request.
- 2026-12-09 ~14:10 IST: Post-gate U1 (pilot: 16th re-provision + re-verify) LANDED PARTIAL. 17th VM replacement hit mid-task and wiped the just-installed PostgreSQL a second time; install repeated, all counts from after the second install. Go 374/374 under BOTH TZ=Asia/Kolkata and TZ=UTC (first UTC run 373/1, known TestWSReadEventBroadcast flake; full re-run 374/0/0), Flutter mobile 403/4, explorations 121/121, web build green, live smoke ready 200 (18 modules). Playwright did NOT fully restore: full suite 88 passed / 5 failed (27.0m), targeted re-run 6 passed / 2 failed — all 5 failures are the offline step of screen-states.spec.ts (hostel, notification rules, analytics, institution settings, dashboards-principal), changing failure modes, under VM contention (two other agents running Flutter + Playwright in parallel worktrees, load 12.08, ~6 GB RAM); web tree identical to the 93/0 tree (empty diff), so not a code regression. Seed ids renamed back to the 13th-round values; scratch_web holds exactly 2 attendance sessions (2026-12-08 closed, 2026-12-07 scheduled). Procedure deviations recorded: temp SQL under ~/tmp-build fails Permission denied (use /tmp mode 644); DISABLE TRIGGER ALL as web_smoke fails (RI triggers are system triggers — id rename must run as postgres superuser). Fix units F1/F2 spawn next; full Playwright re-run on a quiet machine still owed at final verification.
- 2026-12-09 ~14:55 IST: Post-gate F2 (Guardians embed) LANDED — commit `0f691c5`, merged fast-forward, worktree pruned. One inner join to `guardians` in `ListStudentGuardians` + new `scanRelationshipWithGuardian`, four additive `omitempty` fields on `GuardianRelationship` (no rename/removal), OpenAPI schema + dated note (version stays `0.5.0-phase5` because `contract_test.go` asserts it), new Go test `TestStudentGuardiansEmbedGuardianNames` (HTTP-level, literal values, original link fields asserted intact) and new Playwright spec `guardians.spec.ts` (2 passed, asserts rendered names + zero requests to `/api/v1/guardians`). Worker verification: full Go suite 375/0/0, web build green, live API proof in one response. Deviations carried: worker based the worktree on current main `bf5d445` (restyle U0/U1 commits landed after the brief was written — local main is one commit ahead of remote `50453cf`, that one commit being the tokens README; the push will carry it along, no rebase); `:8080` was held by a restyle worker's server so F2 verified on `:8081`/`:5174`; `web_smoke` password now shared via `/tmp/pgfix/web_smoke_pw` after two competing resets. F1 (Results port) still running.
- 2026-12-09 ~15:20 IST: Post-gate F1 (Results port) LANDED — commit `134c3a6`, merged `8512129`, worktree pruned. Standalone `ResultsPage` (student picker auto-selects first visible student, term picker defaults to active term, report cards fetched with student_id + term_id); seed gained idempotent `seedReportCards` (Term 1 active + Term 2, SMK-MATH, second student Ravi Smoke SMK-0002 with no guardian link, three published assessments; Asha 85 Term 1, Ravi 60 Term 1, Asha 70 Term 2). Worker verification: web build green, `results.spec.ts` 4/4, phase6-gate + kpi-parent + kpi-teacher 27/27. PARTIAL against full acceptance: PARENT TERMS GAP — `GET /terms` needs `institution.profile.read`, granted by the institution overlay to every staff role but not to parent/student, so for parents the term picker stays disabled behind a per-section error; the mobile flow fails at the same call, so the gap predates the port. The parent can still read a report card given a term id (verified 85% rank 1 by direct call). The fix is backend-side (grant family roles a terms read or add a scoped terms read) — a permission decision for the user, not taken here. Also: `screen-states.spec.ts` has 3 intentional failures (the results live-error premise is false by design) — F3 spawns next to re-point the Results entry; the other 9 failures in that run were environmental (shared :8080 backend died mid-run; re-ran 9/9 on the worker's own backend). Deviations: F1 based on `bf5d445` (restyle commits on main); first spec run failed 4/4 on a stale Vite server on :5173, re-ran green on :5174.
- 2026-12-09 ~16:20 IST: Post-gate F3 (screen-states Results entry) LANDED — commit `6c272fa`, merged `299dd2a`, worktree pruned. Results entry moved from `liveError` to normal list coverage (loading settles on the table; empty live via no-marks Term 3; error fails report-cards with 500 + correlation ID, retry recovers; offline aborts it, retry recovers). Full spec 35/35, results.spec.ts 4/4, web build green. 18th VM replacement hit mid-task; F3 re-provisioned PostgreSQL again (scratch_web only — coordinator later recreated scratch_test for the Go runs) and rebuilt the six smoke users. Data bug found by the id rename: `marks.student_id` has no FK to `students`, so FK-based renames miss it — 2 `marks` rows corrected in seed data only; future renames must also cover non-FK `student_id` columns (`marks`, `mark_corrections`, `roster_memberships`, `attendance_records`, `attendance_corrections`).
- 2026-12-09 ~16:51 IST: Post-gate fix run VERIFIED + PUSHED by the coordinator (own verification on merged main `299dd2a`, not worker claims). Go 375/0/0 under BOTH TZ=Asia/Kolkata and TZ=UTC (374 + F2's guardians test; no-DB 141/0/233); Flutter mobile analyze clean, 445 pass / 4 skipped (403 at gate MET + 42 from restyle mobile-nav work landed meanwhile); explorations 121/121; web build green; Playwright full suite 104 passed / 6 skipped / 0 failed (29.1m — the 6 skips are restyle's component-gallery.spec.ts, skipped by design without COMPONENT_GALLERY_URL); live smoke ready 200 (18 modules), unauth finance/WS 401, admin login 200. Verdicts: finding 2 (Guardians) MET; finding 1 (Results) PARTIAL — port proven for staff, parent terms gap open (GET /terms needs institution.profile.read, staff-only; verified in code: parent preset has no institution.profile.read or academics.* permission). Gate stays MET. Left: the parent terms-read decision.
- 2026-12-09 ~18:28 IST: User decided — GRANT family roles a terms read. Terms program spawned (coordinator). Scope is exactly the grant (add `institution.profile.read` to parent + student presets in identity/roles.go) + tests + verification; the scoped-read alternative, the other 8 backend gaps and the missing endpoints stay out of scope. Coordinator audit BEFORE landing (read in code): `institution.profile.read` gates GetSessionTenant (profile), ListCampuses/GetCampus, ListAcademicYears/GetAcademicYear, ListTerms/GetTerm, ListHolidays/GetHoliday (all calendar.go, read-only tenant-scoped), assessment ListSchemes/GetScheme (grading schemes), AND GetConfig — GET /api/v1/institution/config returns the full tenant config sections blob (academic_calendar, academic_structure, branding, communication, finance, grading, hostel, identity, notifications, plans_and_limits, policies, modules_enabled), stored as free-form JSON (addSection validates only that each section is a JSON object, no key allowlist), with no own-scope filtering. Config history requires institution.audit.read, not profile.read. If the independent pilot audit confirms the config exposure, the broad grant does NOT land: stop and report to the lead with the exact exposure, proposing the scoped terms read instead. Pilot unit terms-U1 spawned (verify baselines on current main + independently reproduce the audit; no code changes, no push). Restyle program still landing on main (local HEAD cd66de2, remote 53c1156 at spawn); PostgreSQL up, no new replacement.
- 2026-12-09 ~18:51 IST: Terms pilot terms-U1 DONE, verdict STOP — the broad grant does NOT land. Baselines on current main (worktree, fresh DB scratch_verify_terms): Go 375/0/0 under BOTH TZ=Asia/Kolkata and TZ=UTC (no-DB 141/0/234), Flutter mobile analyze clean 453/4, explorations 121/121, web build green, live smoke ready 200 (18 modules), unauth finance/WS 401, admin login 200. Playwright BLOCKED (no number): :8080 is owned by a restyle worker's server (restyle-web-shell, HEAD dc2ff05, not a current-main build) and the pilot correctly did not kill it. Independent audit CONFIRMS all four claims with file:line evidence — 12 endpoints gated on institution.profile.read (GetSessionTenant, GetConfig, List/GetCampus, List/GetAcademicYear, List/GetTerm, List/GetHoliday, assessment List/GetScheme); (a) GET /institution/config returns the full tenant config via GetConfig gated only on profile.read; (b) sections are free-form JSON, addSection validates only that each section is a JSON object, no key allowlist; (c) GetConfig has no own-scope filtering (tenant-wide config to any profile.read holder; MembershipIsOwnScoped never consulted); (d) parent/student presets hold no profile.read in either the identity table or the institution overlay. Live probe (pilot's server): parent login 200, parent GET /institution/config, /institution/tenant, /assessment/grading-schemes all 403 today. Two extra findings: assessment requirePermission uses identity.HasPermission only (never the overlay), so teachers cannot ListSchemes today while the grant would unlock grading schemes for families as a side effect; TestHasPermissionInstitutionPresets asserts the student does NOT hold profile.read, so the grant as described would break that test. Current stored section contents are benign — the STOP is structural (unbounded free-form blob, no allowlist, no filtering), not a live leak. Coordinator's own verification: re-read the decisive code paths (roles.go presets, ListTerms requireSessionTenant, GetConfig + sectionsIntoConfig + addSection, overlay table, assessment requirePermission, the test assertion) and confirms the pilot's audit; live probe not re-run by the coordinator because the web_smoke password rotated again under the running restyle program and resetting it would break its servers. Decision: STOP, no grant unit spawned. Proposed alternative for the user: a scoped terms/calendar read (new permission for calendar reads only) or section-filtered GetConfig for family roles. Results finding stays PARTIAL on the parent terms gap. Gate stays MET.

## Phase 5 plan (units)

- U1 PILOT: PostgreSQL re-provision (6th VM replacement) +
  baseline re-verify (286/286 Go, Flutter 130/4).
- U0 contract revision: 409 `hostel.bed_unavailable` doc fix in
  OpenAPI (contract example said `hostel.bed_already_allocated`);
  no code change unless a contract test proves otherwise.
- U2 contracts Phase 5: OpenAPI 0.5.0-phase5 + event schemas
  (finance, analytics, audit/log analyzer), contract-first;
  finance 501 stubs become real ops.
- U3 data platform: migrations for finance/analytics/log
  tables + RLS; `finance_invoice_id` wiring for library fines
  and hostel charges.
- U4 finance domain: fee structures, invoices, discounts/
  concessions/scholarships, payments (adapter + fake only),
  receipts, refunds, ledger, reminders, overdue.
- U5 analytics domain: dashboard summaries, reports, scheduled
  generation, CSV exports; product analytics, audit logs, app
  logs, infra metrics kept distinct.
- U6 log analyzer: log ingestion, search/filter, audit-log
  queries, retention notes.
- U7 Flutter fees + analytics (apps/mobile only): fee structure
  view, invoices, receipts, payment status, dashboard summaries.
- U8 QA gate: fee-to-payment E2E, ledger/audit export,
  analytics reconciliation, log ingestion/search, tenant
  isolation, contract spot-check, live smoke.
- Rolling window max 7 direct children. One owner per path,
  isolated worktrees under `~/workspace/work-scratch-<unit>`.
  TRACK.md and CHANGELOG.md are coordinator-owned; workers
  never edit them. Verify each unit on its own fresh DB while
  another worker runs (Phase 4 lesson: shared-DB cross-talk).

## Phase 5 progress

- 2026-12-07 ~10:40 IST: U1 PILOT LANDED (PostgreSQL
  re-provision, 6th VM replacement). Worker in isolated
  worktree `work-scratch-pg6`, branch `pg-reprovision6`,
  commit `e83b0ee` (1 file, +22 lines, POSTGRES_SETUP.md status
  paragraph only). Eight .debs reinstalled in documented order,
  cluster 16/main started, scratch_test role + database
  recreated. Full suite re-verified: **286 pass / 0 fail /
  0 skip** with a real DB (twice, two consecutive green runs);
  without DSN 108 pass / 178 skip / 0 fail; `flutter analyze`
  clean, `flutter test` 130 pass / 4 skipped. Coordinator
  verified on main after fast-forward merge (gofmt clean, vet
  pass, 286/0/0). Pilot falsified nothing in the brief template;
  fan-out starts.
- 2026-12-07 ~10:56 IST: U1 PUSHED + VERIFIED. Remote main
  `76c1179b` (504 files, no old-repos). Worktree
  `work-scratch-pg6` pruned. U0 contract revision spawned
  (worktree `work-scratch-contract409`, branch
  `contract-409-fix`).
- 2026-12-07 ~11:00 IST: U0 LANDED (409 contract revision).
  Worker in isolated worktree `work-scratch-contract409`,
  branch `contract-409-fix`, commit `787c880` (2 files, 4
  insertions / 4 deletions: the two 409 examples in
  openapi.json + the two rows in TestPhase4ConflictsDocumented).
  Coordinator spot-checked the diff and re-ran
  TestPhase4ConflictsDocumented PASS on a fresh DB
  `scratch_test_p5u0`. Decision on the 7 remaining
  `bed_already_allocated` occurrences: TRACK.md and
  docs/qa/PHASE4_GATE.md stay as historical record;
  api/openapi/README.md:139 and the stale comment in
  tests/qa_gate_phase4_test.go:752 fold into U2.
- 2026-12-07 ~11:02 IST: U0 PUSHED + VERIFIED. Remote main
  `8e388b6f` (504 files, no old-repos). Worktree
  `work-scratch-contract409` pruned. U2 contracts Phase 5
  spawned next.
- 2026-12-07 ~11:10 IST: U2 LANDED (contracts Phase 5).
  Worker in isolated worktree `work-scratch-contracts5`,
  branch `contracts-phase5`, commit `00bde5f` (15 files).
  OpenAPI 0.5.0-phase5: 274 paths, 400 operations, 383 schemas,
  88 Phase 5 operations across 64 paths (finance 51, analytics
  22, audit 15); 10 new event schemas; 13 new permissions
  listed for PRODUCT_SCOPE. Decisions: Idempotency-Key required
  on the three money writes (400 missing, 409
  `finance.idempotency_key_conflict` on reuse); hostel charge
  is an invoice line (`source_type` `hostel_charge`), library
  fine is an invoice line with `finance_invoice_id` set on the
  fine; no public log-ingestion write endpoint; PDF export out
  of scope (CSV only). Coordinator integration in `28b0fa2`:
  the 7 pinned Phase 3/4 assertions updated to Phase 5
  (version 0.5.0-phase5, 274/400/383, stubs hr + support only),
  the finance 404 drift comments updated (contract now defines
  the real operation; live route lands with U4), the 13
  permissions recorded in PRODUCT_SCOPE.md §4.3. Verified on a
  FRESH DB `scratch_test_p5int`: **297 pass / 0 fail / 0 skip**
  (286 + 10 new contract tests + 1 fixed pin); without DSN not
  re-run for this unit (unchanged skip behaviour); gofmt clean,
  vet pass. One miss caught by the coordinator: the schemas
  count pin (302) was left in TestPhase4Counts and fixed before
  the green run.
- 2026-12-07 ~11:40 IST: U2 PUSHED + VERIFIED. Remote main
  `bbfb1c29` (515 files, no old-repos, contract_phase5 test
  present). Worktree `work-scratch-contracts5` pruned. Note:
  the first push attempt was killed by SIGTERM at ~250s before
  completing; the re-run landed cleanly. U3 data platform
  spawned next.
- 2026-12-07 ~11:50 IST: U3 LANDED (data platform Phase 5).
  Worker in isolated worktree `work-scratch-data5`, branch
  `data-phase5`, commit `c0be977` (7 new files, +1,614).
  Migrations 0017 finance (15 tables), 0018 analytics
  (4 tables), 0019 audit (5 tables); 24 tables, 24 RLS
  policies. Money is integer minor units + currency; the
  idempotency partial unique index covers invoice create,
  payment record, refund request; `library_fines.
  finance_invoice_id` is a composite FK; hostel charges have
  no separate record (invoice line is the linkage); audit,
  ledger, and app-log rows are append-only by trigger.
  A 7th VM replacement wiped the cluster mid-unit; the worker
  re-provisioned PostgreSQL itself, and the coordinator added
  the 7th-replacement paragraph to POSTGRES_SETUP.md after the
  merge.
  Coordinator integration in `f3b4961`: retired the stale
  `TestPhase4LibraryFineInvoiceStaysNull` no-finance-table
  half (Phase 5 finance exists by design; the pre-link NULL
  half stays). Verified on a FRESH DB `scratch_test_p5int2`:
  **307 pass / 0 fail / 0 skip** (297 + 10 new); gofmt clean,
  vet pass. Known limits: `library_fines.amount` stays
  numeric(12,2) from Phase 4; sums/caps are service rules,
  not DB constraints.
- 2026-12-07 ~12:00 IST: U3 PUSHED + VERIFIED. Remote main
  `94110c53` (522 files, no old-repos, migration 0017
  present). Worktree `work-scratch-data5` pruned. Wave 2
  spawned: U4 finance, U5 analytics, U6 log analyzer,
  U7 Flutter.
- 2026-12-07 ~12:15 IST: U6 LANDED (audit/log-analyzer
  domain). Worker in isolated worktree `work-scratch-logs`,
  branch `loganalyzer-domain`, commit `2ca13d2` (7 new files,
  +2,872). All 15 contract operations; append-only triggers
  proven by test; redaction proven with seeded secrets
  (`sk-live-SECRET-VALUE-123`, `password=hunter2-secret-value`
  absent from both CSVs); correlation trace across logs +
  audit events; no public log-ingestion write endpoint.
  Coordinator spot-verified the loganalyzer package green on
  a fresh DB `scratch_test_p5u6v` and re-ran the two
  parallel-run timeouts the worker reported
  (`TestInboxListGetMarkReadAndCounts`,
  `TestFacilitiesRooms`) in isolation — both pass, so the
  cause is parallel-run lock contention, not a defect.
  Flagged for coordinator integration: identity role presets
  do not yet contain `audit.log.read`, `audit.log.manage`,
  `audit.export.manage` (explicit membership permissions only).
  Merged to main as `a648742`; push batched with the next
  wave-2 landing. U4, U5, U7 still running.
- 2026-12-07 ~12:20 IST: U7 LANDED (Flutter fees +
  analytics). Worker in isolated worktree
  `work-scratch-flutter5`, branch `flutter-finance`, commit
  `5c91c95` (15 files, +3,000/-58). FeesPage with student
  picker, balance card, four tabs (invoices, receipts, fee
  structure, payments); invoice + receipt detail pages;
  analytics dashboard with five independently loading cards;
  record-payment with Idempotency-Key reused on retry; money
  as integer minor units (`Money` type, single float-to-int
  conversion at the parse boundary). Coordinator re-ran
  `flutter analyze` (no issues) and `flutter test` in the
  worktree: **149 pass / 4 skipped, 0 fail** (130 + 19 new).
  Live check did not run (no backend up in the worktree);
  coordinator smoke-tests at integration. Merged to main as
  `1240acd`; push batched with the next wave-2 landing. U4,
  U5 still running.
- 2026-12-07 ~12:21 IST: U5 LANDED (analytics domain).
  Worker in isolated worktree `work-scratch-analytics`,
  branch `analytics-domain`, commit `13ff844` (8 new files,
  +3,549). All 22 contract operations: 5 dashboard summaries,
  report definitions/runs, scheduled reports, CSV exports,
  infra metrics. Dashboards aggregate the underlying source
  tables tenant-scoped at read time (no reporting views exist
  in migration 0018 — a reporting-view layer is a coordinator
  follow-up); reconciliation proven in tests with exact seeded
  numbers (enrollment 3/2/1/1, attendance rate 0.5, academic
  pass rate 0.5 / average 60 with the absent mark excluded,
  finance invoiced 1500.00 / collected 600.00 / outstanding
  900.00 / overdue 500.00 / rate 0.4, hostel occupancy 0.5).
  Runs and exports execute synchronously in the request (no
  background worker this phase); export CSV bytes live in
  service memory keyed by export id, so a process restart
  makes a download return 404 (the contract stale-link
  outcome). No PDF path. Coordinator spot-verified the
  analytics package green on a fresh DB `scratch_test_p5u5v`:
  **15 pass / 0 fail** (7 unit, 8 real-DB); gofmt clean, vet
  pass. The worker's full-suite run showed 321 pass / 1 fail
  (`TestWSReadEventBroadcast`, websocket timing flake that
  passes in isolation; no websocket file touched — not caused
  by this change). Flagged for coordinator integration:
  identity role presets do not yet grant the new Phase 5
  analytics permissions (`analytics.dashboard.read`,
  `analytics.report.manage`, `analytics.metrics.read`);
  explicit membership permissions only. Merged to main as
  `06db8ab`; push batched with the next wave-2 landing.
  Worktree `work-scratch-analytics` pruned. U4 still running.
- 2026-12-07 ~12:22 IST: U4 LANDED (finance domain).
  Worker in isolated worktree `work-scratch-finance`,
  branch `finance-domain`, commit `d02faa9` (10 new files,
  +6,320). All 51 contract operations: fee heads/plans/
  schedules, invoices (incl. void, reminders, instalments),
  concessions/scholarships, payments/receipts, refunds/
  waivers with approve/reject, ledger, balances, overdue,
  reconciliation. Money is int64 minor units + currency in
  the service, decimal major units only at the HTTP boundary.
  Invoice/receipt numbers are monotonic per tenant under a
  transaction advisory lock. Idempotency: stored-row replay
  with a SHA-256 fingerprint — replay returns 200 with the
  original, a different request returns 409
  `finance.idempotency_key_conflict`, a missing key returns
  400. Library fine linkage via `finance_invoice_id` on the
  fine; hostel charge as an invoice line (`source_type`
  `hostel_charge`, `source_id` of the allocation). Fake
  payment adapter only; no gateway credentials, keys, or
  card data anywhere. Coordinator spot-verified the finance
  package green on a fresh DB `scratch_test_p5u4v`: **16
  pass / 0 fail** (11 flow + 5 unit); gofmt clean, vet pass.
  One flaky assertion in the worker's first full run
  (invoice lines with equal timestamps order by UUID; the
  test assumed insertion order) was root-caused and fixed
  in the test by looking lines up by `source_type`;
  finance re-ran 16/16. Known limits: parent/student
  own-scope narrowing is not implemented beyond tenant +
  permission (no user-to-student linkage in this slice);
  concession/scholarship creation, invoice void, refund/
  waiver requests and rejections, and reminders write no
  outbox event (no event schema exists for them); unmatched
  gateway payments in reconciliation are gateway-method
  payments recorded with no gateway reference (no external
  feed). Merged to main as `3464cb8`; worktree
  `work-scratch-finance` pruned. Wave 2 complete: all four
  units landed.
- 2026-12-07 ~12:30 IST: Wave-2 INTEGRATION (coordinator).
  Wired finance, analytics, and loganalyzer into
  `cmd/server/main.go` (both the with-DB branch via
  `ModuleWithService(NewService(db, identitySvc))` and the
  no-DB branch via `Module()`), following the hostel
  pattern; finance uses the fake payment adapter. Added all
  19 Phase 5 permissions to the identity role presets per
  PRODUCT_SCOPE §4.3 (the 13 new ones plus the 6 that
  already existed in the scope table: institution
  administrator gains fee.read, invoice.manage, payment.
  read, ledger.read, concession.manage, reminder.manage,
  dashboard.read, report.manage, metrics.read, log.read,
  log.manage, export.manage; accountant gains the full
  finance set; parent/student gain invoice.read,
  payment.read, concession.read; teacher gains payment.
  record; auditor gains fee.read, ledger.read, dashboard.
  read, log.read, export.manage; owner/principal/director
  gain dashboard.read; IT/ops admin gains metrics.read and
  log.manage; academic coordinator gains dashboard.read and
  report.manage). Verified on a FRESH DB
  `scratch_test_p5int3`: **355 pass / 0 fail / 0 skip**
  (307 + U4 16 + U5 15 + U6 17); without DSN 141 pass /
  214 skip / 0 fail; gofmt clean, vet pass, build pass.
  Live smoke on a built binary (:18101, fresh DB
  `scratch_test_p5smoke`): `/health/ready` 200 db ready,
  18 modules incl. finance, analytics, audit;
  `GET /api/v1/finance/invoices` unauthenticated now
  answers **401, not 404 — the Phase 3/4 finance stub
  drift is RESOLVED**; analytics dashboard/metrics,
  finance fee-heads, and audit/logs all answer 401
  unauthenticated (routes live, auth-gated). The
  authenticated fee-to-payment curl flow is left to U8
  (QA gate E2E).
- 2026-12-07 ~12:40 IST: Wave-2 PUSHED + VERIFIED. Remote
  main `049a9d6da6ee340731539ca9c6694d0a3bc7852f` (558 files
  in tree, 0 paths under `all old-repos/`; finance
  module.go present on remote). Covers the U4 merge
  (`3464cb8`), U5 merge (`06db8ab`), U6 merge (`a648742`),
  U7 merge (`1240acd`), and the wave-2 integration
  (`b4736c6`). Push took ~6.5 min via the Contents API.
  U8 QA gate spawned next.
- 2026-12-07 ~12:50 IST: U8 LANDED (QA gate Phase 5).
  Worker in isolated worktree `work-scratch-qagate5`,
  branch `qa-gate-phase5`, commit `579f374` (2 new files,
  +2,009: `tests/qa_gate_phase5_test.go`, `docs/qa/
  PHASE5_GATE.md`). 7 gate tests, all against the real DB
  and the full 18-module registry: (1) fee-to-payment E2E
  with idempotency replay/conflict/missing-key, receipt,
  ledger reconcile, refund path; (2) ledger + audit exports
  (totals, tenant scoping, redaction); (3) analytics
  reconciliation across all 5 dashboards + report run and
  export; (4) log search/filter, correlation trace,
  append-only triggers, no public ingestion endpoint,
  redaction in CSV; (5) tenant isolation 404/401/403 across
  finance, analytics, audit; (6) contract spot-check (88/88
  Phase 5 ops live 401 unauthenticated, 10 event schemas,
  GET /finance/invoices live 200); (7) all 19 Phase 5
  permissions exercised by preset-only users. Live smoke
  on :18101 against a fresh DB: 29/29 checks, authenticated
  fee-to-payment probe over HTTP (invoice 10000 → payment
  4000 + receipt → replay 200 same id → payment 6000 →
  invoice paid 10000/0, reconciliation and dashboard
  agreeing 10000/10000/0). Five first-run failures were
  test bugs, fixed in the tests. **Gate Finding 1:** a
  double-decide returns `finance.refund_not_requested`
  (and `finance.waiver_not_requested`) while the contract
  examples promised `finance.refund_already_decided` /
  `finance.waiver_already_decided`. Status is still 409
  and money does not move twice. **Coordinator decision
  (Phase 4 409 precedent): doc revision, not a service
  change** — the service deliberately uses one code for
  "not in requested state"; the contract implied a distinct
  code the service never emits. Fixed in `60038b8` (2
  files, 12/12: the 4 examples in openapi.json + the 4
  rows in TestPhase5ConflictsDocumented). A distinct
  already-decided code is a possible Phase 6 refinement,
  parked, not built. Coordinator spot-verified all 7 gate
  tests PASS on a fresh DB `scratch_test_p5u8v`; gofmt
  clean, vet pass. Merged to main as `2398c1e`;
  worktree `work-scratch-qagate5` pruned.
- 2026-12-07 ~12:55 IST: Phase 5 FINAL VERIFICATION
  (coordinator, independent, on main after the U8 merge).
  Fresh DB `scratch_test_p5final`: **362 pass / 0 fail /
  0 skip** (355 + 7 gate tests); without DSN 141 pass /
  221 skip / 0 fail; gofmt clean, vet pass. `flutter
  analyze` no issues, `flutter test` **149 pass / 4
  skipped**. Live smoke on a built binary (:18102, fresh
  DB `scratch_test_p5finallive`): `/health/ready` 200 db
  ready, 18 modules incl. finance, analytics, audit;
  finance invoices and audit logs answer 401
  unauthenticated; server stopped afterwards. **Phase 5
  GATE: MET.** All 9 units landed; no VM replacement
  during the final stretch (the 7th was mid-U3).
- 2026-12-07 ~13:00 IST: U8 + gate docs PUSHED +
  VERIFIED. Remote main
  `8b829c7384a2a948886b3a2caaa60bf186e0f15c` (560 files
  in tree, 0 paths under `all old-repos/`; PHASE5_GATE.md
  and qa_gate_phase5_test.go present on remote). This
  TRACK entry itself is local-only, batched with the next
  push.

## Phase 4 plan (units)

- U1 PILOT: PostgreSQL re-provision (4th VM replacement) +
  baseline re-verify (209/209 Go, Flutter 106/2).
- U2 contracts Phase 4: OpenAPI 0.4.0-phase4 + event schemas
  (hostel, facilities/library/transport), contract-first.
- U3 data platform: migrations for hostel/facilities/library/
  transport + RLS.
- U4 gateway duplicate-delivery fix (Phase 3 Finding 1):
  gateway-side dedup, client dedup kept as defense-in-depth.
- U5 identity follow-ups: `communication.conversation.read`
  in role presets + `sessions.device_id` migration so device
  revoke blocks refresh. Runs after U3 (migration numbering).
- U6 hostel domain: structure, applications + approvals,
  allocation, gate/visitors, mess, maintenance.
- U7 facilities/library/transport domains.
- U8 Flutter hostel/campus flows (apps/mobile only).
- U9 QA gate: hostel E2E, gate register, inventory audit,
  transport linkage, tenant isolation, contract spot-check,
  live smoke.
- Rolling window max 7 direct children. One owner per path,
  isolated worktrees under `~/workspace/work-scratch-<unit>`.
  TRACK.md and CHANGELOG.md are coordinator-owned; workers
  never edit them.

## Phase 4 progress

- 2026-12-06 ~17:40 IST: U1 PILOT LANDED (PostgreSQL
  re-provision, 4th VM replacement). Worker in isolated
  worktree `work-scratch-pg5`, branch `pg-reprovision5`,
  merged ff to main as `7f76847` (1 file, +19 lines,
  POSTGRES_SETUP.md status paragraph only). Eight .debs
  reinstalled in documented order, cluster 16/main started,
  scratch_test role + database recreated. Full suite
  re-verified: **209 pass / 0 fail / 0 skip** with a real
  DB; without DSN 91 pass / 118 skip / 0 fail; `flutter
  analyze` clean, `flutter test` 106 pass / 2 skipped.
  Coordinator verified in the worktree (gofmt clean, vet
  pass, 16 packages ok, no FAIL, two consecutive green
  runs). Pilot falsified nothing in the brief template;
  fan-out starts.
- 2026-12-06 ~17:47 IST: U1 PUSHED + VERIFIED. Remote main
  `e7569fa5` (416 files, no old-repos). Worktree
  `work-scratch-pg5` pruned. Wave 1 spawned: U2 contracts
  Phase 4 (worktree `work-scratch-contracts4`, branch
  `contracts-phase4`) and U4 gateway duplicate-delivery fix
  (worktree `work-scratch-wsfix`, branch `ws-dedup-fix`).
- 2026-12-06 ~18:10 IST: U2 LANDED (contracts Phase 4).
  Worker in isolated worktree `work-scratch-contracts4`,
  branch `contracts-phase4`, commit `aaba933` (30 files,
  +31,318/-7,322 — mostly openapi.json). OpenAPI
  0.4.0-phase4: 213 paths, 315 operations, 302 schemas, 159
  Phase 4 operations across 101 paths, 97 new paths; 27 new
  event schemas (13 hostel, 5 library, 5 transport, 4
  facilities); 34 new permissions declared; 10 new contract
  tests. Decisions: DOMAIN_MAP is the event-name authority
  (library.item.issued, not library.book.issued);
  transport.route.assigned is a route-to-vehicle assignment,
  distinct from transport.student.mapped; library fines are a
  finance stub reference only; HR stays a planned stub; no
  emergency broadcast op (no DOMAIN_MAP event defines one).
  Coordinator integration in `4214e29`: the 3 pinned Phase 3
  assertions updated to Phase 4 (version 0.4.0-phase4, 5
  remaining stubs: analytics, audit, finance, hr, support),
  the 34 permissions recorded in PRODUCT_SCOPE.md §4.3, the
  27 events listed in api/events/README.md. Verified on a
  FRESH DB `scratch_test_p4u2`: **219 pass / 0 fail /
  0 skip** (209 + 10 new); without DSN 101 pass / 118 skip /
  0 fail; gofmt clean, vet pass. Lesson recorded: the first
  verify run on the shared `scratch_test` DB showed 4
  flaky Phase 3 gate failures (login 500, deadlock on
  TRUNCATE) because the U4 worker was running its -count=20
  dedup test against the same shared DB at the same time —
  cross-talk, not a regression. Verify each unit on its own
  fresh DB while another worker runs.
- 2026-12-06 ~18:15 IST: U2 PUSHED + VERIFIED. Remote main
  `1c07e102` (444 files, no old-repos, contract test
  present). Worktree `work-scratch-contracts4` pruned.
  U4 still running. U3 data platform spawned next
  (worktree `work-scratch-data4`, branch `data-phase4`).
- 2026-12-06 ~18:30 IST: U4 LANDED (gateway duplicate-delivery
  fix, Phase 3 Finding 1). Worker in isolated worktree
  `work-scratch-wsfix`, branch `ws-dedup-fix`, commit
  `e7a42a5` (6 files, +245/-18). Fix shape: per-connection
  delivered event_ids split by source — a live broadcast
  never repeats anything the connection already saw, live
  or replayed; an explicit replay re-sends only what a
  previous replay sent and skips events already received
  live; idempotent send-retry confirmation bypasses dedup
  on purpose (it answers the client's repeated send frame).
  Set bounded at 1024 entries with FIFO eviction; relay
  poll unchanged at 250 ms. New tests
  `TestWSReplayLiveDedup` + `TestConnDeliverDedupsBySource`:
  unpatched code fails 20/20 (each message delivered twice
  with the identical event_id), fixed code passes 20/20 and
  -count=20 (400 attempts, zero duplicates). Client dedup
  untouched as defense-in-depth. Coordinator verified in
  the worktree on a FRESH DB `scratch_test_p4u4`: **211
  pass / 0 fail / 0 skip**, gofmt clean, vet pass; merged
  to main as `28e2eba` (merge commit, main had moved on
  U2). Verified on main on the same fresh DB: **221 pass /
  0 fail / 0 skip** (219 + 2 new). Known limit: past 1024
  delivered events on one long-lived connection the oldest
  entry evicts, so a duplicate is theoretically possible
  again — accepted, not a gate item. U3 still running.
- 2026-12-06 ~18:38 IST: U4 PUSHED + VERIFIED. Remote main
  `0c6bcc2c` (445 files, no old-repos, dedup test present).
  Worktree `work-scratch-wsfix` pruned. U3 data platform
  still running.
- 2026-12-06 ~18:55 IST: U3 LANDED (data platform Phase 4).
  Worker in isolated worktree `work-scratch-data4`, branch
  `data-phase4`, commit `d90c332` (9 files, +2,208).
  Migrations 0012 hostel, 0013 library, 0014 transport,
  0015 facilities: **39 tables, 39 RLS policies** (one per
  table, keyed on app.current_tenant_id). Every table
  carries tenant_id UUID NOT NULL + id/created_at/
  updated_at. Composite FKs enforce tenant consistency
  (each Phase 4 parent carries UNIQUE (tenant_id, id); 3
  pre-existing parents gained additive UNIQUE indexes in
  0012). Uniqueness in the DB: one active allocation per
  bed, one active loan per copy, one active booking per
  facility window (trigger + per-facility advisory lock,
  btree_gist avoided), barcode/route code/vehicle
  registration per tenant, and per-parent sequencing
  (stop per route, floor per block, bed per room, mess
  menu per building/date/meal). Library fines carry a
  nullable finance_invoice_id with no FK and no finance
  table (Phase 5). No separate trips table: the contract
  models a trip as a pickup/drop leg of a transport
  assignment. Coordinator verified in the worktree on a
  FRESH DB `scratch_test_p4u3v`: **230 pass / 0 fail /
  0 skip** (219 + 11 new), gofmt clean, vet pass; merged
  to main as `8ef55c2`. Verified on main on a fresh DB
  `scratch_test_p4u3m`: **232 pass / 0 fail / 0 skip**
  (230 + 2 U4 tests). Known limits: RLS inert for the
  owner connection (domain code must use
  TenantTxWithSetting); room-number uniqueness within a
  building, bed-in-room-in-building chain across the three
  allocation columns, assignment-stop-belongs-to-route,
  and waitlist positions are service rules, not DB
  constraints. Next migration number is 0016 (U5 owns it).
- 2026-12-06 ~19:00 IST: U3 PUSHED + VERIFIED. Remote main
  `57f480ed` (454 files, no old-repos, migration 0012
  present). Worktree `work-scratch-data4` pruned. Wave 2
  spawned in parallel:
- 2026-12-06 ~19:05 IST: U5 LANDED (identity follow-ups).
  Worker in isolated worktree `work-scratch-id4`, branch
  `identity-phase4`, commit `52cba86` (8 files, +480/-61).
  Migration 0016 adds `sessions.device_id` (plain nullable
  UUID + index, no FK to devices — the modular-monolith
  boundary forbids a domain owning another domain's table;
  recorded in the migration file). Login binds the session
  to the presented `device_id`; refresh checks the registry
  before rotating and preserves device_id across rotation;
  refresh with a revoked device returns 401
  `identity.refresh_revoked` and revokes the token family
  plus the session; a stale link (device row gone) is
  treated as not revoked; a registry error is a 500, never
  a silent pass. Presets changed: administrator,
  coordinator, teacher, class-teacher, parent, student,
  hostel warden each gained `communication.conversation.read`
  plus the own-use notifications permissions (inbox read,
  preferences manage, device manage, template read).
  `TestPhase3DeviceRevokeDoesNotBlockRefresh` converted to
  `TestPhase3DeviceRevokeBlocksRefresh` and
  `TestPhase3PresetRolesCannotChat` converted to
  `TestPhase3PresetRolesCanChat`; neither test was deleted.
  Worker reported 233 pass / 2 fail: both failures were
  stale notifications fixtures seeding the no-permission
  user as a preset teacher (which now holds notifications
  permissions by design). Coordinator integration in
  `a736157`: the fixture now uses an unknown role (fail
  closed, per the Phase 2 precedent); added the production
  `DeviceStatus` method on the notifications service and
  the one-line `WithDeviceRegistry` wiring in
  `cmd/server/main.go` (the worker had wired the registry
  only in gate tests); added `device_id` to the OpenAPI
  `LoginRequest` and `Session` schemas (10 insertions);
  updated docs/qa/PHASE3_GATE.md limitations (a) and (b)
  to FIXED. Coordinator also added
  `TestDeviceStatusForIdentityRegistry` on main (`bf05234`):
  active device reports owner/tenant/not-revoked, revoked
  device reports revoked, missing device returns
  `identity.ErrDeviceNotFound`. Verified on a FRESH DB
  `scratch_test_p4u5v`: **235 pass / 0 fail / 0 skip**;
  merged to main as `b3588eb`. Verified on main on fresh
  DBs: 234 pass / 1 fail (the known `TestWSReadEventBroadcast`
  flake, 3/3 green on re-run, timing under concurrent
  worker load — not a U5 regression), then **236 pass /
  0 fail / 0 skip** on `scratch_test_p4u5w` with the new
  test. Known limit: an already-issued session cookie stays
  valid until expiry or the next refresh; device revoke
  bites at refresh, not on live session use. U6/U7 still
  running.
- 2026-12-06 ~19:12 IST: U5 PUSHED + VERIFIED. Remote main
  `0ebc8eef` (456 files, no old-repos, migration 0016
  present). Worktree `work-scratch-id4` pruned. U6/U7
  still running.
- 2026-12-06 ~19:20 IST: U6 LANDED (hostel domain). Worker
  in isolated worktree `work-scratch-hostel`, branch
  `hostel-domain`, commit `87c55dd` (12 files, +8,593).
  All 81 hostel contract operations registered and served:
  structure CRUD (room-number uniqueness within a building,
  bed/resident capacity caps), applications (duplicate live
  application 409; one-step approval by default, two-step
  with tenant config `hostel.parent_approval_required`,
  only the final step emits `hostel.application.decided`),
  allocations (approved application required, one active
  allocation per bed in service + partial unique index,
  transfer closes the old allocation as transferred),
  check-in/check-out/vacate with bed freeing, waitlist with
  service-managed queue positions, wardens + duty rosters,
  out-passes (guardian approval recording, late return lands
  the row overdue with actual_return_at kept and still fires
  `hostel.outpass.returned`; return before leave time is a
  409), visitors (check-in accepts registered or approved —
  no visitor-approve endpoint exists in the contract),
  mess menus (one per building/date/meal) + meal attendance,
  tickets (triage/resolve), roll-calls (counts from
  records), incidents (restricted flag filter, manage-only
  read), inventory issue/return + stock checks. Mess billing
  is a stub linkage only; no finance code. Coordinator
  verified in the worktree on a FRESH DB `scratch_test_p4u6v`:
  **259 pass / 0 fail / 0 skip** (232 + 27 new), gofmt
  clean, vet pass; merged to main as `097e2e2`. Known
  limits: writes with no matching event schema persist the
  row with no outbox row (only 13 hostel schemas exist);
  out-pass rejection and application withdrawal emit no
  event; no background job marks unreturned out-passes
  overdue (only the return call does); the two-step parent
  approval flag has no config endpoint of its own.
- 2026-12-06 ~19:22 IST: U7 LANDED (library, transport,
  facilities). Worker in isolated worktree
  `work-scratch-campus`, branch `campus-domains`, commit
  `f373491` (18 files, +8,710). Library (21 ops): catalogue
  CRUD + search, copies with service-owned counts, issue/
  return/renew, reservations with queue positions, overdue
  listing, MarkOverdue, RecordFine with NULL
  finance_invoice_id. Transport (31 ops): routes + stops,
  vehicles, documents, maintenance reminders, drivers/
  attendants, assignments (one active assignment per student
  per academic year; stop-on-route is a service rule),
  pickup/drop legs; a document expiring within 30 days
  emits `transport.vehicle.document.expiring` on create.
  Facilities (26 ops): facilities/rooms, bookings with
  overlap mapped to the contract 409, inventory issue/
  return through PATCH, stock checks, maintenance triage/
  resolution, append-only audit trail for every booking and
  inventory change. Every write with an event schema
  persists its outbox event in the same TenantTxWithSetting
  transaction. Coordinator verified in the worktree on a
  FRESH DB `scratch_test_p4u7v`: **247 pass / 0 fail /
  0 skip** (232 + 15 new), gofmt clean, vet pass; merged to
  main as `333a520`. Known limits: catalogue/copy writes
  emit no outbox event (no schema exists for them);
  reservation fulfilment issues a loan for 14 days (the
  contract fulfil request carries no due date); approve
  decision notes and trip recorded_at are accepted but have
  no column; stock checks start at zero discrepancies.
  Both U6 and U7 runs saw the known
  `TestWSReadEventBroadcast` timing flake once under load
  (3/3 green on re-run, not a domain defect). Coordinator
  wiring in `e999adf`: all four modules registered in
  `cmd/server/main.go` via ModuleWithService on the shared
  identity service (ModuleWithDB would build a second
  identity service). Verified on main on a FRESH DB
  `scratch_test_p4u67m`: **278 pass / 0 fail / 0 skip**
  (236 + 27 + 15), gofmt clean, vet pass. Live smoke on
  :18095: `/health/ready` 200 `db: ready`, **15 modules**
  incl. hostel, library, transport, facilities; all four
  new routes answer 401 unauthenticated (routes exist, auth
  enforced); server stopped cleanly.
- 2026-12-06 ~19:25 IST: U6+U7 PUSHED + VERIFIED. Remote main
  `33fad9b5` (490 files, no old-repos, hostel + library
  present). Worktrees `work-scratch-hostel` and
  `work-scratch-campus` pruned. U8 Flutter flows spawned
  next (worktree `work-scratch-flutter4`, branch
  `flutter-hostel`).
- 2026-12-06 ~19:40 IST: U8 LANDED (Flutter hostel/campus
  flows). Worker in isolated worktree
  `work-scratch-flutter4`, branch `flutter-hostel`, commit
  `3cb43ea` (12 files, +5,492/-1, apps/mobile only). Campus
  hub page links all four areas. Hostel: applications with
  create/status/warden approve/reject/withdraw, room and bed
  status from the active allocation with occupancy counts,
  out-pass create/decide/return confirmation, visitor
  register with check-in/out, mess menu for today with meal
  attendance marking. Library: catalogue search (client-side
  — the contract has no server search query), loans with
  return and 14-day renew, reservations with cancel, overdue
  list, fines display with the real amount and no pay action.
  Transport: route/stop assignment with pickup/drop
  recording and a request flow. Facilities: bookings with
  approve and cancel (no reject endpoint exists in the
  contract, so cancel is the alternative and the page says
  so), maintenance requests with resolve, rooms per facility.
  Each section loads independently; a 403 renders the server
  reason, never an empty list. Coordinator verified in the
  worktree: `flutter analyze` clean, `flutter test` **130
  pass / 4 skipped / 0 fail** (106 + 24 new: 13 repository,
  11 widget); Go suite on a FRESH DB `scratch_test_p4u8v`:
  **278 pass / 0 fail / 0 skip**; merged to main as
  `b474c33`. Live campus checks 2/2 vs a server built from
  the worktree on :18095: unauthenticated lists 401 on all
  10 probed endpoints, authenticated lists 200 on all 15,
  seeded catalogue/routes read back live; finance invoices
  answer 404 live (the known Phase 5 drift against the
  contract 501). Known limits: APK/web builds BLOCKED (no
  Android SDK/Chrome); real-device biometric/push/deep-link
  UNVERIFIED; live writes not attempted (covered by
  fake-client repository tests); the Phase 3 live check file
  was not re-run (needs Phase 3 provisioned users and a
  seeded conversation; the shell change is additive only).
- 2026-12-06 ~19:40 IST: VM REPLACED A FIFTH TIME (uptime
  1 min at ~14:06 IST). PostgreSQL gone again (no cluster,
  no role, no test databases). The U8 worker re-provisioned
  it mid-task per POSTGRES_SETUP.md (8 .debs, cluster
  16/main, scratch_test + scratch_test_p4u8 +
  scratch_test_p4u8live recreated) and re-verified the Go
  suite 278/278; the coordinator recorded the fifth
  re-provision paragraph in POSTGRES_SETUP.md after the
  merge (the worker's scope was apps/mobile only, so it did
  not edit that file). No real data lost (test DB only).
- 2026-12-06 ~19:45 IST: U8 PUSHED + VERIFIED. Remote main
  `6dbdbb15` (502 files, no old-repos, campus pages
  present). Worktree `work-scratch-flutter4` pruned. U9 QA
  gate spawned next (worktree `work-scratch-qa4`, branch
  `qa-gate-phase4`).
- 2026-12-06 ~20:50 IST: U9 LANDED (QA gate) — **PHASE 4
  GATE MET.** Worker in isolated worktree `work-scratch-qa4`,
  branch `qa-gate-phase4`, commit `513ceee` (2 files, +1,888).
  8 gate tests in `tests/qa_gate_phase4_test.go` over the
  full 15-module registry on a real PostgreSQL database:
  hostel application-to-allocation with two-step warden then
  parent approval (waitlist + vacate freeing the bed); gate
  register with on-time and late out-pass returns plus
  visitor check-in/out; inventory audit (library issue/
  return/reservation, facility booking overlap 409 + cancel,
  asset issue/return/stock check, 4-entry audit trail);
  transport linkage (route/stops/vehicle/driver/assignment/
  pickup/drop legs, stop-on-route 409); tenant isolation
  read + write per new domain (404/401/403); contract
  spot-check (159 Phase 4 operations 401 unauthenticated,
  27 event schemas verified, OpenAPI 0.4.0-phase4);
  gateway dedup regression (exactly one replay delivery in
  the window); device-revoke-blocks-refresh regression.
  Coordinator verified in the worktree on a FRESH DB
  `scratch_test_p4u9v`: **286 pass / 0 fail / 0 skip**
  (278 + 8 gate), gofmt clean, vet pass; merged to main as
  `a8301f2`. Verified on main on a FRESH DB `scratch_test_p4u9m`:
  **286 pass / 0 fail / 0 skip**; `flutter analyze` clean,
  `flutter test` **130 pass / 4 skipped**. Live smoke on
  :18096: `/health/ready` 200 `db: ready`, 15 modules,
  hostel route 401, `/auth/me` 401; server stopped cleanly.
  Full evidence in `docs/qa/PHASE4_GATE.md`. Findings:
  (1) contract drift — live POST /hostel/allocations returns
  409 `hostel.bed_unavailable` while the contract example
  promises `hostel.bed_already_allocated` (transfer path uses
  the same live code; the gate asserts the live code and
  records the drift — a contract-revision item, not a code
  defect); (2) finance 404-not-501 (Phase 5, known);
  (3) two single-occurrence timing flakes, neither
  reproduced (`TestPhase4GatewayDedupStillHolds` once, then
  7/7 green; `TestWSReadEventBroadcast` once in the first
  full run, then 3/3 green); (4) environment only — /tmp
  (512M tmpfs) hit 98% full during the gate run and broke
  one link step; TMPDIR on the home disk fixed it (the
  coordinator now uses `~/tmp-build` for Go builds).
  **Gate question for the user: approve Phase 5
  (finance + analytics) or redirect.** Phases 5–6 do NOT
  start until he says so. Open item: the
  `hostel.bed_unavailable` vs `hostel.bed_already_allocated`
  contract revision (doc only, code already consistent).
  U5 identity follow-ups (worktree `work-scratch-id4`,
  branch `identity-phase4`), U6 hostel domain (worktree
  `work-scratch-hostel`, branch `hostel-domain`), U7
  facilities/library/transport domains (worktree
  `work-scratch-campus`, branch `campus-domains`).

## Phase 3 plan (units)

- U1 PILOT: 409 contract revision (doc only) + baseline re-verify.
- U2 contracts Phase 3: OpenAPI 0.3.0-phase3 + event schemas.
- U3 data platform: migrations for conversations/messages/devices/
  notifications + RLS.
- U4 communication domain: REST, idempotency, outbox, moderation.
- U5 WebSocket gateway: auth, presence/typing, reconnect recovery.
- U6 notifications domain: inbox, templates, preferences, devices,
  FCM adapter (fake, no real credentials), email/SMS interfaces.
- U7 Flutter foundation: SDK check first; scaffold, auth, networking,
  offline patterns, biometric re-entry.
- U8 Flutter flows: student/parent + staff, chat UI, push, deep links.
- U9 QA gate: offline/reconnect E2E, idempotency, revocation,
  tenant isolation, contract spot-check, live smoke.
- Rolling window max 7 direct children. One owner per path, isolated
  worktrees under `~/workspace/work-scratch-<unit>`. TRACK.md and
  CHANGELOG.md are coordinator-owned; workers never edit them.

## Phase 3 progress

- 2026-12-06 ~11:12 IST: U1 PILOT LANDED (409 contract revision).
  Worker in isolated worktree `work-scratch-409`, branch
  `contract-409`, merged ff to main as `af06d5c` (3 files, +80/-1).
  POST `/api/v1/academics/assignments` now documents 409
  `academics.assignment_exists` in OpenAPI, matching the
  implementation exactly; new contract test
  `TestFacultyAssignmentCreateDocumentsDuplicate409`. Baseline
  re-verified on a fresh DB `scratch_test_p3u1`: **127 pass /
  0 fail / 0 skip** (126 baseline + 1 new test); without DSN
  57 pass / 70 skip / 0 fail. Coordinator verified in the
  worktree (gofmt clean, vet pass, api tests pass) and refreshed
  the stale "(U5 open item)" comment in `tests/qa_gate_test.go`.
  Pilot falsified nothing in the brief template; fan-out starts.
- Wave 1 next: U2 contracts Phase 3 + U7 Flutter foundation
  (independent of U2; SDK check first).
- 2026-12-06 ~11:16 IST: U1 PUSHED + VERIFIED. Remote main
  `5e148379` (189 files, no old-repos). Worktree
  `work-scratch-409` pruned. Wave 1 spawned: U2 contracts
  Phase 3 (worktree `work-scratch-contracts3`, branch
  `contracts-phase3`) and U7 Flutter foundation (worktree
  `work-scratch-flutter`, branch `flutter-foundation`).
- 2026-12-06 ~11:24 IST: U2 LANDED (contracts Phase 3).
  Worker in isolated worktree `work-scratch-contracts3`,
  branch `contracts-phase3`, merged ff to main as `81b7d5e`
  (13 files, +11,181/-4,650 — mostly sorted-key insertion
  in openapi.json). OpenAPI 0.3.0-phase3: 116 paths, 158
  schemas, 41 Phase 3 operations, 9 new event schemas.
  Decisions: idempotency key on send with replay, non-members
  get 404 not 403, attachments metadata only with signed URLs,
  device tokens write-only, 4 new permissions. Full suite on
  a fresh DB `scratch_test_p3u2`: **132 pass / 0 fail /
  0 skip** (127 + 5 new contract tests); without DSN 62 pass /
  70 skip / 0 fail. Coordinator verified in the worktree
  (version, counts, ws path, gofmt/vet clean, api tests pass).
  Reconciliation note: DOMAIN_MAP §§3.11-3.12 name three
  events the U2 brief did not (`communication.message.moderated`,
  `notifications.delivery.failed`,
  `notifications.device.invalidated`) — U6 to add them or
  record why not.
- 2026-12-06 ~11:27 IST: U2 PUSHED + VERIFIED. Remote main
  `6aff7291` (198 files, no old-repos). Worktree
  `work-scratch-contracts3` pruned. U3 spawned (data platform,
  worktree `work-scratch-data3`, branch `data-phase3`).
  U7 Flutter foundation still running.
- 2026-12-06 ~12:04 IST: U3 LANDED (Phase 3 schema).
  Worker in isolated worktree `work-scratch-data3`, branch
  `data-phase3`, merged ff to main as `47545b3` (8 files,
  +1,071/-16). Migrations 0009 communication + 0010
  notifications: 14 tables, 14 RLS policies, idempotency
  UNIQUE (tenant, conversation, sender, key), dedup partial
  UNIQUE, token_hash only on devices, GIN search index,
  `TenantTxWithSetting` helper. Full suite on a fresh DB
  `scratch_test_p3u3`: **141 pass / 0 fail / 0 skip**
  (132 + 9 new tests). Coordinator verified in the worktree
  (diff, migrations present, gofmt/vet clean, database
  package tests pass). Limit: RLS inert for the owner
  connection; domain code must use `TenantTxWithSetting`.
- 2026-12-06 ~12:10 IST: U3 PUSHED + VERIFIED. Remote main
  `dc9e3073` (204 files, no old-repos). Worktree
  `work-scratch-data3` pruned.
- 2026-12-06 ~12:05 IST: U7 LANDED (Flutter foundation).
  Worker in isolated worktree `work-scratch-flutter`, branch
  `flutter-foundation`, merged to main as `36a6da4` (merge
  commit, main had moved on U2/U3; 98 files, +7,038). Flutter
  SDK was found after all: `~/flutter-sdk`, Flutter 3.47.6,
  Dart 3.13.5 — no install needed. `flutter analyze` clean,
  `flutter test` 55/55 pass. Auth state machine, secure
  refresh storage, biometric re-entry with password fallback,
  step-up hook, FCM/local notifications wiring with fake
  fallback, deep links, offline outbox (in-memory for now).
  Coordinator verified in the worktree (analyze + tests
  re-run: clean, 55/55; build/ not tracked, no secret files,
  no keys in lib/pubspec). BLOCKED, honestly: `flutter build
  apk` has no Android SDK in this sandbox, no Chrome either;
  real-device push/biometric stays UNVERIFIED. Inbox/chat
  pages show 501 not-implemented until U4/U6 land; no chat
  send or device registration endpoint yet.
- 2026-12-06 ~12:09 IST: VM REPLACED AGAIN (uptime 2 min).
  PostgreSQL gone (no /usr/lib/postgresql, no cluster).
  The Go suite check on main after the U7 merge failed only
  on connection refused, not on code. Re-provision unit
  spawned (worktree `work-scratch-pg3`, branch
  `pg-reprovision3`): reinstall .debs per POSTGRES_SETUP.md,
  recreate scratch_test, re-verify 141/141. U4/U6 spawn
  after the database is back. U7 push waits for the same
  re-verification (Flutter part already verified in the
  worktree).
- 2026-12-06 ~12:12 IST: PG RE-PROVISIONED (second time).
  Worker in isolated worktree `work-scratch-pg3`, branch
  `pg-reprovision3`, merged ff to main as `f4f25fe` (1 file,
  +17). Eight .debs reinstalled, cluster 16/main started,
  scratch_test recreated. Full suite re-verified: **141 pass
  / 0 fail / 0 skip** with a real DB; without DSN 64 pass /
  77 skip / 0 fail. Coordinator verified in the worktree
  (pg_isready accepting, gofmt/vet clean, database + api
  packages pass). U4/U6 spawn next.
- 2026-12-06 ~12:00 IST: U7 PUSHED + VERIFIED. Remote main
  `db23f9b5` (357 files, no old-repos, mobile present).
  Worktrees `work-scratch-pg3` and `work-scratch-flutter`
  pruned. U4 communication + U6 notifications spawned in
  parallel (worktrees `work-scratch-u4` / `work-scratch-u6`).
- 2026-12-06 ~12:15 IST: U4 LANDED (communication domain).
  Worker in isolated worktree `work-scratch-u4`, branch
  `u4-communication`, merged ff to main as `7ce52d3` (10
  files, +5,055). `internal/domains/communication/`:
  conversations (all 7 types), membership, messages with
  replies/reactions/pins, edit/delete with audit history,
  read states + unread counts, GIN search, moderation
  reports/restrictions, blocks, attachment metadata only
  with `StorageAdapter` fake (`LocalAdapter`, 15-min URLs,
  25 MiB, allowlist), persist-then-deliver via transactional
  outbox (`TenantTxWithSetting`), idempotency UNIQUE with
  replay returning 200 + original, per-sender rate limit
  30/min (429 `communication.rate_limited`), non-members
  404. Added the missing `communication.message.moderated`
  event schema (DOMAIN_MAP §§3.11-3.12 reconciliation, one
  of three; U6 owns the two notifications ones). Full suite
  on the real test DB: **159 pass / 0 fail / 0 skip** (141
  + 18 new); without DSN 71 pass / 88 skip / 0 fail.
  Coordinator verified on main (gofmt clean, vet pass,
  counts re-run). Known limit: `communication.conversation.read`
  is in NO identity role preset — reads need an explicit
  permission on the assignment; identity owner to add the
  preset (worker did not edit `roles.go`). No `delivered`
  transition yet — U5 gateway owns delivery confirmation.
  U6 still running; U5 spawns after U6 lands (gateway needs
  U4 messages + U6 device/revocation behaviour).
- 2026-12-06 ~12:20 IST: U4 PUSHED + VERIFIED. Remote main
  `ae75f58b` (367 files, no old-repos, communication
  present). Worktree `work-scratch-u4` pruned. U6 still
  running (worktree `work-scratch-u6`, branch
  `u6-notifications`, already has a local commit).
- 2026-12-06 ~12:30 IST: U6 LANDED (notifications domain).
  Worker in isolated worktree `work-scratch-u6`, branch
  `u6-notifications`, commit `205ccee` (15 files, +4,737/-7),
  merged to main as `02538ad` (merge commit — main had moved
  on U4; one conflict in `cmd/server/main.go`, both module
  registrations kept). `internal/domains/notifications/`:
  inbox, unread counts, preferences (quiet hours, category
  opt-outs), templates (migration 0011 adds `version`,
  create stamps 1, update bumps it; version internal only),
  devices (register/rotate/list/revoke, token_hash only),
  delivery fan-out (persist-then-deliver, in-app + push +
  email/SMS adapter interfaces with noop adapters, fake FCM
  adapter only), bounded retries (3, backoff, cap 10m),
  dead-letter listing (service-level), all 6 events via
  outbox. Reconciliation DONE: both DOMAIN_MAP events added
  (`notifications.delivery.failed`,
  `notifications.device.invalidated`) + registered in the
  event-existence guard (now 12 files incl. U4's
  `communication.message.moderated`, which the coordinator
  added to the guard list during the merge — U4's worker had
  not). Full suite on the real test DB: **183 pass / 0 fail
  / 0 skip** (141 + 18 U4 + 24 U6); without DSN 83 pass /
  100 skip / 0 fail. Coordinator verified on main (gofmt
  clean, vet pass, counts re-run). Known limits: device
  revoke does NOT block identity refresh tokens — identity
  sessions carry only a free-text `device_label` with no
  device link; needs an identity migration (`sessions.device_id`
  + refresh-path check), identity-owned, not done here.
  Dead-letter listing, unread counts, template create/update
  have no HTTP path yet (service-level only, for a future
  contract revision); no HTTP create for notifications
  (internal-only by design). Real-device push UNVERIFIED.
  Next: U5 WebSocket gateway (builds on U4 messages + U6
  devices/revocation).
- 2026-12-06 ~12:35 IST: U6 PUSHED + VERIFIED. Remote main
  `f5aa8b6a` (380 files, no old-repos, notifications +
  communication present). Worktree `work-scratch-u6` pruned.
  U5 WebSocket gateway spawned next (worktree
  `work-scratch-ws5`, branch `ws-gateway`).
- 2026-12-06 ~12:50 IST: U5 LANDED (WebSocket gateway).
  Worker in isolated worktree `work-scratch-ws5`, branch
  `ws-gateway`, merged ff to main as `99ab00a` (13 files,
  +2,700/-1). `internal/platform/websocket/`: gateway, hub,
  conn, relay (outbox poll 250 ms, ≤250 ms latency), delivery,
  frames. Auth per connection + membership re-checked on
  every subscribe/send/typing/ack; WS send goes through
  `communication.Service.SendMessage` (same tx + outbox +
  idempotency); reconnect replay via `last_event_id` (outbox)
  and `after_message_id` (DB); ack drives the `delivered`
  transition; typing/presence in-memory only, never
  persisted/replayed. gorilla/websocket v1.5.1 (was in the
  module cache). `statusWriter` gained `Hijack` (+15 lines)
  so the upgrade works through the observability middleware.
  Full suite on the real test DB: **202 pass / 0 fail /
  0 skip** (183 + 19 new); without DSN 91 pass / 111 skip /
  0 fail; `go test -race` on the websocket package clean.
  Coordinator verified on main (gofmt clean, vet pass,
  counts re-run, `TestWSReadEventBroadcast` 3x green) plus a
  live smoke on :18091: `/health/ready` 200 `db: ready`,
  11 modules incl. communication + notifications +
  websocket, unauthenticated WS 401. Known limits: one
  unexplained flake — `TestWSReadEventBroadcast` timed out
  once in an early full-suite run, never reproduced (10x +
  3x + 2x + 3x green since); the test now dumps outbox/hub/
  relay state on timeout so any recurrence is root-causable.
  `delivery.go` does one narrow cross-domain write (direct
  UPDATE messages → delivered); preferred future move is an
  exported `communication.Service.MarkDelivered`. Gateway
  extensions pending a contract revision: `send`/`error`
  frames, `after_message_id` (openapi.json untouched).
  Device-level revocation cannot terminate WS sessions
  (identity-owned gap, same as U6). Next: U8 Flutter flows.
- 2026-12-06 ~12:55 IST: U5 PUSHED + VERIFIED. Remote main
  `62af065e` (390 files, no old-repos, websocket present).
  Worktree `work-scratch-ws5` pruned. U8 Flutter flows
  spawned next (worktree `work-scratch-u8`, branch
  `flutter-flows`).
- 2026-12-06 ~13:20 IST: U8 LANDED (Flutter flows).
  Worker in isolated worktree `work-scratch-u8`, branch
  `flutter-flows`, merged ff to main as `2176e03` (30 files,
  +8,333/-224, apps/mobile only). Chat list + thread (REST
  source of truth, WS live updates, replies/reactions/pins,
  edit/delete/report, typing, offline outbox with idempotent
  flush), notifications inbox + preferences (quiet hours,
  category toggles, devices + register/revoke with step-up),
  family dashboard/attendance/timetable/results, staff
  attendance marking + approvals, deep links. `flutter
  analyze` clean, `flutter test` **106 pass / 2 skipped /
  0 fail** (U7 baseline 55 → +51; the 2 skipped are live
  checks gated on LIVE_CHECK=1). Live checks vs a server
  built from the worktree on :18092: login, conversations,
  unread, inbox, send, read-back, idempotent replay same
  message id, recipient live WS receive, ack flips sent →
  delivered, reconnect with `last_event_id` — both live
  tests pass, 6 consecutive runs green (one stale-event
  flake fixed in the test: fresh gateway connections can
  replay recent missed events; the test now waits for the
  event naming its own send). Ack semantics corrected
  during live testing (gateway ignores sender acks; the
  controller now acks only others' messages). Coordinator
  verified on main (`flutter analyze` clean, `flutter test`
  106/106 + 2 skipped; Go suite still 16 packages ok /
  0 FAIL). Known limits: fees NOT WIRED (`GET
  /api/v1/finance/invoices` is a 501 planned stub, Phase 5);
  timetable 403 for most roles (needs
  `academics.timetable.manage`); chat/inbox/preferences/
  device 403 for preset-only roles — no role preset grants
  those permissions, explicit-permission memberships only
  (server-side role decision for the coordinator/gate);
  assessment publishing not in the approvals page; APK/web
  builds BLOCKED (no Android SDK/Chrome); real-device
  biometric/push/deep-link/token-refresh UNVERIFIED;
  outbox in-memory (queued write lost if the app is killed
  before reconnect). Next: U9 QA gate.
- 2026-12-06 ~13:30 IST: U8 PUSHED + VERIFIED. Remote main
  `467c063e` (413 files, no old-repos, mobile chat flows
  present). Worktree `work-scratch-u8` pruned. U9 QA gate
  spawned next (worktree `work-scratch-qa3`, branch
  `qa-gate-phase3`).
- 2026-12-06 ~13:33 IST: VM REPLACED A THIRD TIME (uptime
  2 min). PostgreSQL gone again (no /usr/lib/postgresql, no
  cluster, `pg_isready` not found). Go 1.24.0, Flutter SDK,
  and the eight .debs at `~/pgsql-binaries/debs/` survive.
  No real data lost (test DB only).
- 2026-12-06 ~13:35 IST: U9 BLOCKED MID-GATE (VM replacement).
  Worker in worktree `work-scratch-qa3`, branch
  `qa-gate-phase3`, commit `81c2a71` (2 files, +1,324):
  7 gate tests in `tests/qa_gate_phase3_test.go` + partial
  evidence doc `docs/qa/PHASE3_GATE.md`. Last green-DB run:
  **4/7 PASS, 3/7 FAIL — all three test-side relay-timing
  races, root-caused, fixes planned but unapplied** (relay
  polls the outbox every 50 ms in tests; stale buffered
  events / re-subscribe within one poll tick). PASS:
  revocation blocks push+session, device-revoke-does-not-
  block-refresh (pins limitation (b)), preset roles cannot
  chat (pins limitation (a)), contract spot-check 41/41 ops
  + 12/12 event schemas. NOT RUN (blocked): full Go suites,
  Flutter checks, LIVE_CHECK=1, live smoke, Phase 2
  regression. FINDINGS: (1) finance stub drift — contract
  promises 501 `platform.not_implemented` for `GET
  /api/v1/finance/invoices` but no finance route exists in
  Go code; live answer is 404, not 501 (Phase 5, not a §14
  criterion). (2) Duplicate-delivery window on WS resume
  (code-read, NOT empirically confirmed): subscribing with
  `after_message_id` within one relay poll interval can
  deliver the same `message.created` event twice (explicit
  replay + relay live broadcast; same `event_id`, so
  event-id dedup saves a client). **GATE VERDICT so far:
  NOT MET** — unverifiable, not a product failure. Resume
  plan: re-provision PostgreSQL first, then U9-resume worker
  applies the three test fixes in `work-scratch-qa3`,
  confirms/refutes Finding 2, runs the full set, and records
  exact counts.
- 2026-12-06 ~13:40 IST: PG RE-PROVISIONED (third time).
  Worker in isolated worktree `work-scratch-pg4`, branch
  `pg-reprovision4`, merged ff to main as `3ba0c98` (1 file,
  +18: POSTGRES_SETUP.md third-replacement paragraph). Eight
  .debs reinstalled, cluster 16/main started, scratch_test
  recreated. Full suite re-verified: **202 pass / 0 fail /
  0 skip** with a real DB; without DSN 91 pass / 111 skip /
  0 fail. Coordinator verified on main (pg_isready accepting,
  202/0/0 re-run). Worktree `work-scratch-pg4` pruned.
  U9-resume spawned in the existing `work-scratch-qa3`.
- 2026-12-06 ~14:00 IST: U9 RESUMED + COMPLETE — **PHASE 3
  GATE MET.** Worker in worktree `work-scratch-qa3`, branch
  `qa-gate-phase3`, commit `f5ea98e` (2 files, +309/-181 on
  top of `81c2a71`), merged to main as `afa5226` (merge
  commit — main had moved on docs only; no conflicts). All
  three test-side fixes applied (drain + 300 ms settle +
  drain with DB-looked-up message id; 300 ms settle before
  re-subscribe; subscribe-first ordering) plus a fourth test
  bug fixed (ListMessages returns newest-first; assertion
  corrected to server behaviour). **7/7 gate tests PASS.**
  Finding 2 CONFIRMED empirically: subscribing with
  `after_message_id` within one relay poll interval delivers
  the newest message twice with the IDENTICAL `event_id`
  (explicit replay + relay live broadcast) — 5/5 attempts;
  client coverage verified in code (`ChatController._fetchAndInsert`
  dedups by message id + in-flight guard), so no user-visible
  duplicate; wire-level wart, gateway-side fix is a new unit,
  not this gate. Finding 1 unchanged (finance 404-not-501).
  Full evidence in `docs/qa/PHASE3_GATE.md`. Full suite with
  real DB: **209 pass / 0 fail / 0 skip** (202 + 7 gate,
  two consecutive runs identical); without DSN 91 pass / 118
  skip / 0 fail. `flutter analyze` clean, `flutter test`
  106 pass / 2 skipped; LIVE_CHECK=1 2/2 pass vs a built
  server on :18092. Live smoke on a built binary :18092:
  ready 200, 11 modules, WS send → offline REST send →
  reconnect replay → mark-read flips sent → read; REST
  idempotent replay returns 200 with the original id.
  Contract spot-check: 41/41 Phase 3 ops 401 unauthenticated,
  12/12 event schemas. Phase 2 regression 4/4. One
  unexplained transient: a piped triple-count run reported
  208 on its first pass, unreproduced, recorded in the gate
  doc (209 lists account for all tests: 202 + 7).
  Coordinator verified on merged main (gofmt clean, vet pass,
  209/0/0 with DB, 91/0/118 without, flutter analyze clean,
  flutter test 106/106 + 2 skipped, live smoke on :18093:
  ready 200 `db: ready`, 11 modules, unauth WS 401, server
  stopped cleanly). **Gate question for the user: approve
  Phase 4 (hostel/campus ops) or redirect.** Phases 4–6 do
  NOT start until he says so. Known limits carried forward:
  (a) preset 403s, (b) device revoke ≠ refresh block,
  (c) no HTTP path for dead-letter/unread-counts/template
  management, (d) finance 404-not-501, (e) poll relay ≤250 ms,
  (f) `TestWSReadEventBroadcast` flake never recurred in 4+
  full runs, (g) `delivery.go` direct UPDATE, (h) WS
  `send`/`error`/`after_message_id` extensions unenumerated,
  (i) APK/web builds BLOCKED, real-device UNVERIFIED.
- 2026-12-06 ~14:05 IST: U9 PUSHED + VERIFIED. Remote main
  `00ba0eef` (416 files, no old-repos, gate doc + gate test
  present). Worktree `work-scratch-qa3` pruned. All Phase 3
  worktrees pruned; main is the only worktree. Phase 3
  COMPLETE — awaiting the user's Phase 4 decision.

## Completed

- 2026-12-06: Spec placed in Scratch-build/
  (`master-project-prompt-education-platform-v2.md`, 1,430 lines).
- 2026-12-06: Go 1.24.0 installed at `~/go-dist/go` (no Go in sandbox
  before; `go version go1.24.0 linux/amd64`). PostgreSQL / Docker not
  present in sandbox — data-platform agent to verify install path.
- 2026-12-06: Phase 0 docs written: README, TRACK, ARCHITECTURE,
  DECISIONS, TESTING, CHANGELOG, skill usage log.
- 2026-12-06: Go foundation scaffolded (see below) with tests.
- 2026-12-06 ~03:07 IST: Foundation VERIFIED live. `gofmt -l` clean,
  `go vet ./...` pass, `go test ./...` pass (7 tests: 6 httpserver +
  1 outbox). Live smoke on :18080: `/health/live` 200 `{"status":"ok"}`,
  `/health/ready` 503 degraded `db: not-configured`, tenant-a →
  `{"tenant_id":"tenant-a"}`, no tenant → 400
  `identity.tenant_missing`, `/api/v1/modules` → `["identity"]`.
  Correlation IDs assigned + echoed (`X-Correlation-ID`).

## In progress

- Phase 2, wave 1 DONE: U2 contracts Phase 2 LANDED (see below)
  and U3 platform LANDED 2026-12-06 ~09:50 IST (see below).
  Wave 2 DONE: U4 institution, U5 academics, U6 people,
  U7 timetable + attendance, U8 assessment, all LANDED and
  integrated (see below). Wave 3 DONE: U9 QA + gate
  verification LANDED (see below). Phase 2 gate evidence is
  complete; the gate decision is the user's.
- 2026-12-06 ~10:50 IST: U9 LANDED (QA + gate verification).
  Worker in isolated worktree `work-scratch-qa`, branch
  `qa-gate`, merged to main as `d289a8f` (11 files,
  +1,233/-11). New `tests/qa_gate_test.go` (4 tests) wires
  the full 8-module registry exactly as cmd/server/main.go
  behind the real httpserver shell: school E2E (year -> term
  -> grade -> subject -> application -> review -> decide ->
  enroll -> roster -> slot -> session -> mark -> scheme ->
  exam -> marks 78 -> moderate -> approve -> publish ->
  report card, marks 78 grade B overall 78/B), college E2E
  (programme -> 4-credit course -> internal assessment
  weightage 40 -> marks 85 -> moderate -> approve -> publish
  -> transcript, credits 4 and weightage 40 survive),
  tenant-isolation across all 7 new domains (read + write
  per domain: cross-tenant 404, unauthenticated 401
  identity.unauthenticated, wrong-permission 403
  identity.forbidden), contract no-placeholder check
  (unknown path 404, wrong method 405). Live-server E2E on
  :18086: 52/52 curl checks pass. Contract spot-check: all
  90 OpenAPI paths compared against live routes; the 12
  future-domain paths (analytics, audit, communication,
  facilities, finance, hostel, hr, library, notifications,
  support, transport, websocket) correctly 404. RLS: 26
  policies on 26 tables exist (inert for the owner
  connection, as known). No defects found in product code.
  Flake FIXED in test helpers only (no production change):
  per-package schema isolation following the assessment
  precedent (identity_test, qa_gate_test, and the other
  domain schemas) plus a migrate retry for the two packages
  that must test the public schema itself; root cause was
  shared-schema TRUNCATEs plus an unlocked migrator. U9
  verified default parallel `go test ./...` 6/6 green
  (was 0/3). Coordinator re-verified on a fresh
  scratch_test_u9v: gofmt clean, vet pass, without DSN 56
  pass / 70 skip / 0 fail, with DSN serial -p 1 126 pass /
  0 fail / 0 skip, parallel 3/3 green. Notes carried
  forward (not defects): attendance session creation
  requires academics.timetable.manage, not just
  attendance.mark; roster POST returns 201; report-cards
  returns a 200 empty shell for unknown/cross-tenant
  students (query is tenant-scoped, no leak); U5 proposal
  (a) still open — duplicate faculty assignment POST is
  409 academics.assignment_exists while the contract lists
  no 409 (asserted in the isolation test; contract-revision
  proposal, gate item).
- 2026-12-06 ~10:35 IST: U4, U6, U7, U8 LANDED + integrated.
  U4 institution (`6e8a231`, 11 files, +3,816): tenants
  registry, tenant config + history, campuses, academic years,
  terms, holidays; FK from identity memberships to tenants
  (0003, with backfill for pre-registry memberships); RLS
  policies on the new tables; BOOTSTRAP_ADMIN.md documents the
  first admin via CreateUser + CreateMembership (no seed
  backdoor); PRODUCT_SCOPE gained the two contract permissions
  (admissions.application.create, academics.structure.read).
  U6 people (`e1ad82a`, 13 files, +5,081): students, guardians
  + relationships + consent, admissions (enquiries,
  applications, review/decide/enroll); enrollment creates the
  student in one transaction with both domains' events.
  U7 timetable + attendance (`1dbc489`, 12 files, +4,065):
  slots, conflict detection (teacher/room/structure overlap),
  substitutions with approval, sessions, marking, summaries,
  corrections with approval; absence escalation fires once at
  a third consecutive absence. U8 assessment (`9b66389`,
  8 files, +3,273): grading schemes, assessments on one marks
  model (absent distinct from zero), moderation, approval,
  publication freezes marks, corrections with history,
  competition-rank report cards and transcripts. All four
  merged to main (merge commits, main had moved on U5) and
  wired by the coordinator in `442b2b4`: cmd/server/main.go
  registers all 8 modules via ModuleWithService on one shared
  identity service. Coordinator integration fixes in the same
  commit: identity role presets aligned with PRODUCT_SCOPE
  4.3 Phase 2 permissions (teacher/class-teacher gain
  students.record.read, academics.structure.read,
  attendance.mark, attendance.correct,
  assessment.marks.enter; parent/student/accountant/
  librarian/hostel/transport gain students.record.read;
  coordinator gains attendance.correct,
  academics.structure.read, admissions.application.create;
  admin/auditor gain academics.structure.read) — this resolves
  U5's proposal (b); proposal (a) (409
  academics.assignment_exists on POST assignments) is still
  open, gate item. Test-only: every DB test helper seeds the
  tenants row the 0003 membership FK requires (ensureTenant);
  two tests that asserted the pre-Phase-2 preset state were
  fixed to match PRODUCT_SCOPE (students permission test now
  uses an explicitly permission-less teacher; academics
  noPermAuth now uses an unknown role, fail closed).
  Coordinator verified: gofmt clean, go vet pass, without DB
  56 pass / 66 skip / 0 fail, with real DB on a FRESH
  scratch_test_int 122 pass / 0 fail / 0 skip (serial -p 1).
  Correction recorded: the first integration verification
  accidentally ran against the shared scratch_test DB — the
  DSN db-name swap used a grouped-alternation sed pattern
  (`s|/scratch_test\(?\|$\)|...|`) that silently never matches;
  use two plain substitutions instead. Re-ran everything on
  the fresh DB and re-ran the live smoke there. Live smoke on
  :18085 against scratch_test_int: /health/ready 200 db ready,
  modules [identity, institution, students, admissions,
  academics, timetable, attendance, assessment]; school E2E
  via curl (year -> term -> grade structure -> subject ->
  application -> review -> decide -> enroll -> slot ->
  session -> mark -> scheme -> exam -> marks -> moderate ->
  approve -> publish -> report card, marks 78 grade B) and
  college variant (programme -> 4-credit course -> internal
  assessment -> marks -> moderate -> approve -> publish) both
  PASS; unauthenticated 401, unknown student 404. Outbox
  events confirmed in the DB (structure.changed,
  application.submitted/decided, student.enrolled, marks
  entered/approved, results.published, attendance.marked,
  slot.created, student.created). Known: the relay worker was
  not running during the smoke, so those events are pending
  delivery; relay delivery itself is covered by U3's tests.
  Smoke seed helper (cmd/smokeseed) was temporary and deleted
  before commit; smoke tenants remain as test-only rows in
  scratch_test and scratch_test_int.
- 2026-12-06 ~10:05 IST: U5 LANDED (academics). Worker in
  isolated worktree `work-scratch-academics`, branch `academics`,
  merged ff to main as `225df1c` (7 files, +2,490 lines).
  One structure kind enum, subjects, faculty assignments,
  rosters; cross-tenant reads/writes 404, never 403; roster
  add idempotent; outbox events in the same transaction.
  Coordinator verified: gofmt clean, go vet pass, without DB
  38 pass / 29 skip / 0 fail, with real DB 67 pass / 0 fail /
  0 skip (sequential -p 1; worker reported 66, coordinator
  counted 67, both 0 fail). Coordinator wiring at integration:
  cmd/server/main.go now shares one identity service between
  the identity module and academics (ModuleWithService), and
  live smoke on :18084 proves it: modules [identity,
  academics], ready 200 db ready, unauthenticated academics
  call 401 identity.unauthenticated (not 503). Flake
  root-caused by U5: parallel go test with DSN fails on
  different packages because identity and academics test
  setups TRUNCATE users/outbox_events mid-flight; run the
  with-DSN suite with -p 1 until test databases are
  per-package. Two contract proposals from U5: (a) add 409
  academics.assignment_exists to POST assignments — still
  open, gate item; (b) add academics.structure.read to the
  admin, coordinator, teacher, and auditor presets — RESOLVED
  at integration (presets now grant it per PRODUCT_SCOPE
  4.3; the manage-implies-read fallback in the academics
  service stays harmless).
- 2026-12-06 ~09:50 IST: U3 LANDED (platform: shared pool,
  outbox relay, RLS). Worker in isolated worktree
  `work-scratch-platform2`, branch `platform-shared-pool`,
  merged to main as `d08c20c` (merge commit, 9 files,
  +1,097/-71). Server opens exactly one pgx pool (MaxConns 8)
  and injects it into identity; identity no longer opens a
  pool (grep-verified by coordinator). Outbox relay worker:
  SELECT FOR UPDATE SKIP LOCKED claim, exponential backoff,
  dead-letter after 5 attempts, LogDispatcher interim sink
  (log-only delivery until a real consumer is wired).
  Migration 0008: RLS enabled on all 6 tables, tenant-scoped
  policies keyed on app.current_tenant_id, users_global policy
  for global accounts. Honest limit: RLS is inert for the app
  today because it connects as the table owner; RLS.md records
  the two steps before it bites (non-owner app role + SET LOCAL
  per tenant operation). Coordinator verified: gofmt clean, go
  vet pass, with real DB 54 pass / 0 fail / 0 skip, without DB
  32 pass / 22 skip / 0 fail. Note: the VM was replaced again
  mid-task; the worker re-provisioned PostgreSQL per
  POSTGRES_SETUP.md (test data only, nothing lost).
- 2026-12-06 ~09:45 IST: U2 LANDED (contracts Phase 2). Worker
  in isolated worktree `work-scratch-contracts2`, branch
  `contracts-phase2`, merged ff to main as `319e0da` (26 files,
  +15,785/-1,464). OpenAPI 0.2.0-phase2: 90 paths, 120 schemas,
  81 Phase 2 operations; 7 Phase 2 stubs implemented keeping
  path + method, 12 Phase 3-5 stubs still 501. 22 new event
  schemas, dotted form per ADR-014. Decisions: one academic
  structure kind enum (grade/section/faculty/department/
  programme/course/semester/batch); two new permissions
  (admissions.application.create, academics.structure.read)
  declared in the contract; HR staff stays a Phase 4 stub per
  DOMAIN_MAP 3.17. Coordinator verified: gofmt clean, go vet
  pass, api tests 12 pass, full suite 51/0/0 on a fresh
  scratch_test2 database; Phase 1 operations byte-identical
  except the 7 intended stub implementations. Follow-up: the
  two new permissions exist in the contract but not yet in
  docs/product/PRODUCT_SCOPE.md; a docs sync is owed (U4 or
  a small follow-up unit). Flake watch: TestTenantIsolationOutbox
  failed once on the worker's run, then passed on re-run
  (third occurrence of the migration-race pattern); U9 to
  investigate.
- 2026-12-06 ~09:35 IST: U1 LANDED (PostgreSQL re-provision,
  pilot). Worker in isolated worktree `work-scratch-pg2`, branch
  `pg-reprovision`, merged ff to main as `cd5f1f4` (1 file, +17
  lines, POSTGRES_SETUP.md status section only). Eight .debs
  reinstalled in documented order, cluster 16/main started,
  scratch_test role + database recreated. Coordinator verified:
  gofmt clean, go vet pass, without DB all packages ok, with real
  DB 46 pass / 0 fail / 0 skip on the first run, pg_isready
  accepting connections. Flake noted by the worker: its first
  with-DSN run failed 2 tests (TestProbeEndpointRemoved,
  TestLoginMeAndTenantSelect) with duplicate-key violations on
  schema_migrations; the next three runs passed 46/0/0 and the
  coordinator's run passed first try. Suspected parallel migration
  race against the shared test DB; Phase 2 QA (U9) to look at it
  before leaning on the suite. Brief-path correction recorded:
  `~/pgsql-binaries/` and `~/go-dist/` are directly under home,
  not under `~/workspace/`.
  20-agent roster per spec addendum §1; orchestrator is not counted
  among the 20. Agents own isolated paths only; integration via the
  lead. Push checkpoints via `../scripts/push-to-github.py` only.
- 2026-12-06 ~03:50 IST: U3 LANDED (product scope / domain map /
  threat model). Worker in isolated worktree `work-scratch-product`,
  branch `product-domain`, merged ff to main as `65e8943` (4 files,
  +1,215 lines). PRODUCT_SCOPE (18 role presets, 40+ permissions,
  13-area config model), DOMAIN_MAP (20 bounded contexts, acyclic,
  Phase 1: identity/institution/audit-config slice), THREAT_MODEL
  (8 trust boundaries, QA-002/QA-003 as must-never-recur), ADR-011
  session-issued tenant resolution, ADR-012 one canonical model per
  concept, ADR-013 no placeholder success responses. Note: brief
  said 19 contexts, ARCHITECTURE.md lists 20 names; worker mapped
  all 20, correct call. Coordinator verified: secret grep clean,
  ADRs append-only, files match reported sizes.
- 2026-12-06 ~04:00 IST: U2 LANDED (data platform). Worker in
  isolated worktree `work-scratch-dataplatform`, branch
  `data-platform`, merged to main as `9ad99a1` (13 files, +1,248
  lines; merge commit, main had moved on U3, no rebase). Real
  PostgreSQL 16.15 now running locally (cluster 16/main, :5432,
  installed from Ubuntu .debs via curl after apt stalled 8+ min
  through the proxy and the EDB tarball 403d; .debs kept at
  `~/pgsql-binaries/debs/`, rebuild steps in POSTGRES_SETUP.md).
  pgx v5.7.5 (v5.10 needs Go 1.25), pool MaxConns 8, tenant-scoped
  helpers with empty-tenant refusal, PostgresOutbox, checksum
  migration runner + 0001 outbox migration. Coordinator verified
  against the real DB: 21/21 tests pass (11 unit + 3 real-DB
  database, 6 httpserver, 1 events), tenant isolation proven
  (tenant-a 2 rows, tenant-b 1 row), tables present in psql.
  Test-only DB password is documented as test-only in
  POSTGRES_SETUP.md. No RLS policies yet, relay worker not built.
- 2026-12-06 ~04:05 IST: U6 LANDED (health wiring). Worker in
  isolated worktree `work-scratch-health`, branch `health-wiring`,
  merged ff to main as `067c248` (3 files, +228/-25). /health/ready
  now runs the real DB check (2s timeout, error logged server-side
  never in the body), migrations run at startup (fail fast on
  unreachable DB or migration failure), DSN never logged. HealthCheck
  is a func type so httpserver stays decoupled from the database
  package. Coordinator verified: gofmt clean, go vet pass, without
  DB 19 pass / 5 skip / 0 fail, with real DB 24 pass / 0 skip.
  Live smoke on :18081 (built binary, direct PID kill): with DB
  live 200 / ready 200 `db: ready`, without DB live 200 / ready 503
  `db: not-configured`. Known limitation: migrations load from disk
  via a module-root walk, not go:embed (embed cannot reach
  `../../migrations`); a root package owning the embed is a future
  slice. Lesson recorded: `go run` leaves orphan server children;
  smoke with a built binary and kill the exact PID, never pkill
  patterns that match the shell.
- 2026-12-06 ~04:10 IST: U4 LANDED (contracts). Worker in isolated
  worktree `work-scratch-contracts`, branch `contracts`, merged to
  main as `1179f13` (11 files, +5,204 lines; merge commit, main had
  moved on U6, no rebase). OpenAPI 3.1: 43 paths, 32 schemas, 24
  Phase 1 operations fully specified, 19 planned stubs returning
  501, session-cookie + refresh-bearer auth per ADR-011, tenant
  from the session on every tenant-scoped path. Event schemas:
  envelope + 5 Phase 1 events. 7 contract tests pass. Two fix
  rounds before landing, both verified by the coordinator: (1)
  event names corrected from underscore to dotted form per spec
  section 7; (2) tenant/config event names corrected to the
  DOMAIN_MAP institution-domain names and the missing
  `institution.campus.created` schema added. ADR-014 records the
  canonical dotted form and DOMAIN_MAP as ownership authority.
  Coordinator verified: gofmt clean, go vet pass, JSON valid,
  old-name greps empty. Campus emit-note asymmetry flagged by the
  fix unit was checked and is a non-issue: no operation carries an
  emit note in its description.
- 2026-12-06 ~04:25 IST: U5 LANDED (identity + tenancy, Phase 1
  gate unit). Worker in isolated worktree `work-scratch-identity`,
  branch `identity`, merged to main as `ff980ef` (15 files, +3,009
  lines; merge commit, no rebase). Migration 0002: users,
  memberships, sessions, refresh_tokens, invitations (tenant_id
  UUID, no FK to a tenants table yet — institution owner adds it).
  All 12 contract identity endpoints implemented: login (Argon2id,
  x/crypto v0.37.0), logout, refresh with rotation + family
  revocation on reuse, me, memberships, tenant/select, session
  list + revoke, invitations (create/list/cancel/accept). Server-side
  permission checks from PRODUCT_SCOPE presets; roles never from a
  request parameter. Cross-tenant session revoke returns 404, never
  403. Outbox events `identity.user.created` /
  `identity.session.revoked` in the same transaction. Header-tenant
  probe endpoint removed per ADR-011. Coordinator fix during
  integration: the 2 foundation httpserver tests calling the removed
  probe were replaced by one test asserting the probe returns 404
  (tenant isolation now covered by identity real-DB tests).
  Coordinator verified on the worktree: gofmt clean, go vet pass,
  with real DB 46 pass / 0 fail / 0 skip (16 identity, 14 database,
  8 httpserver, 7 contract, 1 events), without DB 32 pass / 14 skip
  / 0 fail. ADR-015 records the refresh-token cookie (contract gap:
  `LoginResponse` has no refresh_token field). Known limitations:
  identity module opens its own DB pool from DATABASE_URL (server
  opens a second pool; two pools of MaxConns 8), no tenants-table FK
  yet, no MFA, in-memory rate limit, no seed/bootstrap admin,
  `identity.session.revoked` skipped when a session has no active
  tenant, no RLS policies yet.
- 2026-12-06 ~03:45 IST: PILOT U1 LANDED (reference inventory).
  Worker in isolated worktree `work-scratch-reference`, branch
  `pilot-reference`, merged ff to main as `e2c8f06` (3 files,
  +1,051 lines). `docs/reference/` complete: REFERENCE_REPOSITORIES,
  FEATURE_COVERAGE_MATRIX (82 rows, modules A-M, Adopt 24 / Adapt 48 /
  Reject 10), KNOWN_LEGACY_PROBLEMS (QA-001..042 correctly attributed
  to the clean scaffold, not the old backend). Coordinator verified:
  gofmt clean, go vet pass, go test 7/7, secret grep clean. Pilot
  falsified nothing in the brief template; scaling to a rolling
  window (max 7 direct children) with the same brief shape.

## Blockers

- PostgreSQL blocker RESOLVED 2026-12-06 (U2): real PostgreSQL
  16.15 running locally on :5432, test DB `scratch_test`. Identity
  persistence and tenant-isolation tests can now run against a
  real database. Caveat: the cluster lives only in this VM and
  does not survive a VM replacement; rebuild via POSTGRES_SETUP.md.
  The replacement happened before Phase 2 approval; U1
  re-provisioned 2026-12-06 ~09:35 IST and re-verified 46/46.
  Known flake: parallel migration race on schema_migrations
  (see U1 note above); U9 to investigate.
- No physical iOS/Android devices in the sandbox: biometric, FCM/APNs
  and push flows are UNVERIFIED on real hardware until the user runs
  them on a device. Do not claim PASS for those.
- 15 UI directions and the final design choice are Phase 6 and need
  the user's selection — do not lock a visual system early.

## Next actions

1. Phase 2 gate decision (user): approve Phase 2 (academic
   core) or redirect. Evidence is complete (see U9 entry
   above). Open gate item: U5 proposal (a), 409
   academics.assignment_exists on POST assignments — the
   implementation returns it, the contract lists no 409; a
   contract revision, not a code fix. If the user approves,
   next is Phase 3 (communication/mobile) planning, not
   started.
2. Parked decisions, resolved for Phase 2: bootstrap-admin path
   is first-admin via the accepted-invitation flow (no seed
   backdoor, no default admin password; documented in
   docs/operations/BOOTSTRAP_ADMIN.md). Refresh token stays
   HttpOnly cookie per ADR-015; do not change LoginResponse
   unless it blocks academic core, then bring a
   contract-revision proposal to the gate.
3. Lead: push verified checkpoints periodically; never force-push.

## Agent owners (roster, spec addendum §1)

1 Architecture & contracts · 2 Identity/tenant security · 3 Academic
core · 4 Student lifecycle · 5 Finance · 6 Hostel/campus ops ·
7 Communication · 8 Analytics/reporting · 9 Data platform & DB ·
10 Security & cryptography · 11 React dashboard foundation ·
12 Dashboard product modules · 13 Dashboard analytics/observability UI ·
14 Flutter foundation · 15 Flutter student/parent · 16 Flutter staff/admin ·
17 iOS integration · 18 Android integration · 19 Quality engineering ·
20 SRE/integration/release. Orchestrator: Jelly (lead, not counted).

## Handoff format (every agent)

TASK ID / OWNER / SCOPE / FILES OWNED / FILES CHANGED / CONTRACTS USED /
DECISIONS / IMPLEMENTED / TESTS RUN / TEST RESULTS / KNOWN LIMITATIONS /
BLOCKERS / NEXT SAFE STEP / COMMIT / BRANCH
