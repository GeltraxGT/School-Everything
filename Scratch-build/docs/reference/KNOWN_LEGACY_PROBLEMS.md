# Known Legacy Problems

Evidence base: inspection of the five repositories under `all old-repos/`
on 2026-12-06, and the `Jelly_Reports/` QA reports stored inside
`school-backend/`. Every item names the repository and the evidence
(file, route, or report finding), never pasted code. No credential file
was opened and no secret is reproduced. Where a credential file exists,
only its existence is recorded.

Important scope note on the QA findings: the `Jelly_Reports/` run dated
2026-12-02 tested the new clean backend `school_BAckend` (Express, port
5001, in-memory seed), not the old 347-file `school-backend` repo. Its
README says so explicitly. Findings QA-001 to QA-042 therefore describe
the clean scaffold's failure modes, not the old backend's MongoDB code.
They are included here because they are the best available evidence for
which failure modes this product family has already produced, and because
the same patterns (demo auth, disconnected fee views, fake success
responses) are visible in the old repos by inspection. Items taken from
the QA reports are marked with their QA ID and the word "clean scaffold"
so the attribution stays honest. The old backend itself was not run and
was not QA-tested in that run.

## 1. Security problems

### 1.1 Demo-mode authentication and public default secret (clean scaffold, QA-002, QA-003, QA-018, QA-032)

- Repo: `school-backend/Jelly_Reports/` (target: clean `school_BAckend`).
- Evidence: `FINAL_REPORT.md` and `FAILURES.md`. QA-002: demo mode on by
  default, wrong password accepted, any phone logs in, role escalation by
  a `role` request parameter, demo tokens survive a mode flip. QA-003: a
  public default JWT secret, so anyone who can read the repo can forge
  any token, including a teacher token. QA-018 is the same root cause's
  second symptom. QA-032: silent secret fallback and uncaught startup
  crashes.
- New-platform rule: demo mode off by default, no public fallback secret,
  fail fast at startup without a real secret, role resolved server-side
  from the account, never from the request. Already fixed in the clean
  scaffold after the QA run (per MEMORY.md, 2026-12-03), but the pattern
  must never return.

### 1.2 Unauthenticated state wipe (clean scaffold, QA-001)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: `FAILURES.md` QA-001, `POST /api/__reset`, no token required,
  wipes all runtime state. Lead-reproduced live.
- New-platform rule: no unauthenticated destructive endpoint, ever; dev
  reset, if needed at all, is gated behind environment and admin auth.

### 1.3 No ownership checks (clean scaffold, QA-004, QA-008)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-004: any token reads any student's record, attendance,
  results, and fees; the seed models `parentId` and `childrenIds` but no
  route consults them. QA-008: `POST /api/fees/pay` has no ownership or
  role check, so anyone can mark anyone's invoice paid.
- The same shape is visible in the old backend by inspection: read routes
  are mounted with generic auth middleware (`authMiddleware.js`,
  `schoolAuth.js`) and there is no per-route ownership evidence in the
  route file names.
- New-platform rule: ownership scoping at repository and query
  boundaries, per `ARCHITECTURE.md` rule 5, on every read and write.

### 1.4 No rate limiting in the clean scaffold (QA-006); partial in the old backend

- Repo: `school-backend/Jelly_Reports/` (clean scaffold).
- Evidence: QA-006: 130 rapid requests, zero 429 responses, no lockout.
- Contrast: the old backend's `server.js` does mount an API rate limiter
  (`apiLimiter`) and ships `services/rateLimiter.js`. The clean scaffold
  was built without one. The lesson is that rate limiting must be a
  platform default in the new backend, not a per-service afterthought.

### 1.5 Password handling: plaintext, fake change, revealable (QA-009, QA-019; school_admin)

- Repo: `school-backend/Jelly_Reports/` and `school_admin`.
- Evidence: QA-019: plaintext passwords, bcrypt unused. QA-009:
  change-password reports success but changes nothing, and a numeric
  password bypasses the length check. Separately, `school_admin`
  ships `password-requests.tsx` and `password-reveal-modal.tsx`, a
  workflow in which a platform operator can request and reveal a user's
  password.
- New-platform rule: Argon2id hashing, real password change that verifies
  the current password, strict input types, and no password-reveal
  workflow of any kind.

### 1.6 Committed credential files (all repos)

- Repos: `school-backend`, `school_app`, `school-management`,
  `Logs_Analyzer`.
- Evidence (file names only, contents never opened): an environment file
  exists in `school-backend`, `school_app`, and `Logs_Analyzer`; a
  Firebase service-account JSON file exists in `school-backend` (twice:
  repo root and `config/`) and in `school_app`; a credentials-sharing
  text file exists in `school-backend`; a Google services JSON file
  exists in `school_app`; an environment production file exists in
  `school-management`. The old backend's README even documents mounting
  the Firebase service-account file into Docker as a read-only volume.
- New-platform rule: every credential that may have been exposed is
  rotated; secrets live in environment or secret-manager storage only,
  never in source control; service-account credentials stay out of the
  mobile app.

### 1.7 Logs analyzer calls the audit API without auth (Logs_Analyzer)

- Repo: `Logs_Analyzer`.
- Evidence: `src/api.js` calls `/api/audit` and `/api/audit/schools`;
  its README states the API is currently called without auth headers
  and lists "auth on the dashboard itself" as missing work.
- New-platform rule: server-side authorization on every endpoint,
  including audit and log reads.

### 1.8 Stored XSS, open CORS, long-lived tokens, no revocation (clean scaffold, QA-015, QA-016, QA-017, QA-033)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-015: stored XSS, user input rendered verbatim. QA-016:
  CORS `*` and no security headers. QA-017: 7-day JWTs with no
  revocation or logout. QA-033: `/health` leaks demo-mode state.
- New-platform rule: input validation and output encoding, CORS
  allowlists, secure headers, short-lived tokens with rotation and
  revocation, and a health endpoint that leaks no configuration.

### 1.9 Debug and test routes mounted beside production routes (school-backend)

- Repo: `school-backend`.
- Evidence: `server.js` mounts `/api/debug` (`debugRoutes.js`),
  `/api/test-*` (`testRoutes.js`, `testNotificationRoutes.js`,
  `testAppwriteRoutes.js`), `/api/diagnostics`
  (`diagnosticRoutes.js`), and `/api/temporary-notifications` beside
  the production routes, with no visible environment gate.
- New-platform rule: debug, test, and diagnostic routes never ship in a
  production build; diagnostics are a protected operator surface.

### 1.10 Uploads and body limits (school-backend)

- Repo: `school-backend`.
- Evidence: `server.js` sets JSON and URL-encoded body limits to 50 MB;
  `/uploads` is served as static files; the repo's `uploads/` directory
  contains real user spreadsheets and photos. Uploads are accepted
  through at least four different routes (S3, Cloudinary, Google Drive
  photo upload, local temp files).
- New-platform rule: bounded request sizes, one storage adapter, private
  files by default with short-lived signed URLs, and no user uploads in
  source control.

## 2. Duplicated systems

Each item below is two or more implementations of one feature, all live
at once. The new platform has one implementation per feature.

### 2.1 Four fee systems (school-backend, school-management, school_app)

- Repo: `school-backend`.
- Evidence: route files `simpleFeeRoutes.js`, `feesRedesignRoutes.js`,
  `paymentRoutes.js`, `newPaymentRoutes.js`, `ledgerRoutes.js`; model
  files `Fee.js`, `feeManagementModel.js`, `feePaymentModel.js`,
  `feeStructureModel.js`, `invoiceModel.js`, `newPaymentModel.js`,
  `paymentModel.js`, `simplePaymentModel.js`, `simpleStudentFeeModel.js`,
  `studentFeeModel.js`, `studentFeeProfileModel.js`, `LedgerEntry.js`.
  The dashboard has both `fees` and `payment` sections; the app has
  both `parent-fees.tsx` and `parent-fees-new.tsx`.
- Consequence, measured by QA on the clean scaffold: teacher collection
  and parent payment are two disconnected ledgers in both directions
  (QA-011); paying never updates the summary or calendar (QA-012);
  receipt IDs skip and repeat (QA-013); the seed itself disagrees
  (P-06 plus P-12 due 17,000 against a summary of 8,500, QA-014).
- New-platform rule: one fee ledger; every view (invoices, summary,
  calendar, teacher collection, analytics) is derived from it.

### 2.2 Three chat systems and two announcement systems (school-backend, school_app)

- Repo: `school-backend` and `school_app`.
- Evidence: `enhancedChatRoutes.js` plus `chatNotifyRoutes.js`,
  `messageRoutes.js` (marked legacy support), `chatRoutes.js` (disabled
  in `server.js` with a comment about HTTP 400 conflicts),
  `appwriteRoutes.js` webhooks; models `EnhancedMessage.js`,
  `messageModel.js`, `chatMessageModel.js`, `GroupChat.js`,
  `groupModel.js`; services `websocketService.js`,
  `enhancedWebSocketService.js`, `appwriteMessagingService.ts`,
  `whatsappChatService.ts`; app screens `enhanced-chat.tsx`,
  `appwrite-chat.tsx`, `parent-message.tsx`. Announcements have both
  `announcementRoutes.js` and `announcements.js`.
- New-platform rule: one communication domain (spec module G), one
  message store, persistence before delivery, outbox, idempotency keys.

### 2.3 Three push stacks (school-backend, school_app, school-management)

- Repo: `school-backend`, `school_app`, `school-management`.
- Evidence: `fcmService.js`, `pushNotificationService.js`,
  `appwriteNotificationService.js`, `oneSignalRoutes.js`,
  `firebaseMessagingService.ts`, `fcmNotificationService.ts`,
  `appwritePushNotificationService.ts`, `lib/firebase-web-push.ts`.
- Consequence: the test-marks tracker records that the Appwrite project
  used by the notification cleanup job was paused for inactivity, so one
  push path silently stopped working.
- New-platform rule: one push adapter, one token registry, invalid-token
  cleanup that is itself monitored.

### 2.4 Two marks systems (school-backend, school-management)

- Repo: `school-backend` and `school-management`.
- Evidence: `Test.js` plus `Result.js` (teacher-created tests) beside
  `MarksManagement.js` (formal published exams); `testRoutes.js` beside
  `marksManagementRoutes.js`; `TEST_MARKS_IMPLEMENTATION_TRACKER.md`
  states the analytics page had to read both sources because the two
  systems disagree, and that repeated test titles were merged until
  fixed by unique test ID.
- New-platform rule: one assessment domain, one marks model, with test
  and exam as two kinds of assessment, not two systems.

### 2.5 Two timetable route files, two event systems, two parent dashboards (school-backend, school_app)

- Repo: `school-backend` and `school_app`.
- Evidence: `timetableRoutes.js` plus legacy `timetable.js`;
  `events.js` plus `schoolEventRoutes.js` (models `Event.js` plus
  `SchoolEvent.js`); `parent-dashboard.tsx` plus `parentdashboard2.tsx`;
  `homework-old-backup.tsx` shipped in the app.
- New-platform rule: one model per concept; backup and legacy files are
  deleted, not shipped.

### 2.6 Four assignment models for one relationship (school-backend)

- Repo: `school-backend`.
- Evidence: `SubjectTeacherAssignment.js`, `TeacherAssignment.js`,
  `TeacherSubjects.js`, `teachers_assign.js`, plus
  `ClassTeacherAssignment.js` for the class-teacher variant.
- New-platform rule: one assignment model owned by the academics domain.

### 2.7 Three file pickers, four upload destinations (school_app, school-backend)

- Repo: `school_app` and `school-backend`.
- Evidence: `BasicFilePicker.tsx`, `EnhancedFilePicker.tsx`,
  `SimpleFilePicker.tsx`; upload routes for S3, Cloudinary, Google
  Drive, and local temp files.
- New-platform rule: one file-picker contract, one storage adapter.

## 3. Inconsistent behaviour

### 3.1 Fee views disagree after any payment (clean scaffold, QA-011, QA-012, QA-014)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-011 (teacher ledger vs parent invoices, both
  directions), QA-012 (summary and calendar static after payment),
  QA-014 (seed fee inconsistency, user's call, P-06 vs P-12).
- Root cause named in `FINAL_REPORT.md`: four disconnected snapshots,
  not one ledger; writes touch one and never the others.
- New-platform rule: derived views, never stored snapshots of the same
  fact.

### 3.2 Class naming and hardcoded sizes (clean scaffold, QA-030)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-030: hardcoded class sizes 42 and 38, Monday-only
  timetable, `VIII-A` vs `8-A` naming.
- New-platform rule: class and section names are data, not string
  conventions; sizes and schedules come from configuration.

### 3.3 Receipt IDs skip and repeat (clean scaffold, QA-013)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-013: receipt IDs derive from array length, so they skip
  1043 and repeat after a reset.
- New-platform rule: monotonic receipt counter, never derived from a
  collection length.

### 3.4 Change-password lies about success (clean scaffold, QA-009)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-009, see section 1.5. A misleading-success endpoint is
  worse than a missing one.
- New-platform rule: an endpoint either performs its effect or returns
  an error; never return success for an unperformed write.

### 3.5 Inline placeholder handlers return success without storing (school-backend)

- Repo: `school-backend`.
- Evidence: `server.js` has an inline `GET /api/exams/assigned` that
  returns hardcoded demo exams with a comment saying to replace it with
  a database lookup, and an inline `POST /api/marks/:term` that
  validates its payload, returns success with a count, and carries a
  TODO to persist to MarksManagement with teacher ownership checks.
- New-platform rule: no placeholder success responses in production
  code; unimplemented endpoints return an explicit not-implemented
  status, and the work is tracked, not hidden.

### 3.6 Ticket IDs collide under parallel creates (clean scaffold, QA-010)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-010: IDs from `Date.now()` collide (4 unique IDs from 5
  parallel creates in one run); the second row sharing an ID is
  unreachable by ID.
- New-platform rule: UUID or ULID identifiers everywhere, never
  millisecond timestamps.

### 3.7 Stored data that disagrees with itself elsewhere (school-backend scripts)

- Repo: `school-backend`.
- Evidence: the `scripts/` directory holds repair scripts whose names
  alone record past data corruption: `fix-duplicate-usernames.js`,
  `fixStudentFeesWithLatestStructure.js`, `fixRollNumbers.js`,
  `fixStudentPasswords.js`, `fixTeacherPasswords.js`,
  `fix_abnormal_slots.js`, `fix_teacher_ids.js`,
  `mark-all-fees-as-paid.js`, `migrateFeeData.js`,
  `migrateToMultiTenant.js`, `purgeExamData.js`,
  `backfill-invoice-remarks.js`, `enhance-invoice-payment-history.js`,
  `check-and-update-invoices.js`.
- New-platform rule: migrations are versioned, tested up and down, and
  run through a maintained tool; hand-run repair scripts are not a data
  strategy.

## 4. Incomplete behaviour

### 4.1 Hostel is entirely absent

- Repo: all five.
- Evidence: the word "hostel" returns zero matches across all five
  repositories. No route, model, screen, or component.
- Consequence: spec module I (buildings, rooms, beds, allocation,
  out-pass, roll-call, visitors, complaints, mess, inventory,
  incidents, hostel fees) has no reference workflow at all and must be
  designed from first principles.

### 4.2 No higher-education model

- Repo: all five.
- Evidence: no faculty, department, programme, course, semester, batch,
  credit, or elective model in any repo. `facultiesRoutes.js` is a
  mobile-compatibility route, not a domain. The academic model is
  school-only: grades, sections, subjects.
- Consequence: spec section 2 (colleges and universities) has no
  reference workflow; the academic structure must be configurable from
  the start, not extended later.

### 4.3 No staff leave, staff attendance, payroll, or HR workflows

- Repo: all five.
- Evidence: no leave, payroll, or salary model or route in any repo.
  Teacher data exists (profiles, applications, recruitment) but no
  employment lifecycle.
- Consequence: spec modules E (staff leave) and K are new builds; payroll
  is explicitly not to be invented without requirements.

### 4.4 No transport operations, facilities, or support-access workflow

- Repo: all five.
- Evidence: transport exists only as a fee configuration; no routes,
  stops, vehicles, or drivers. No facilities booking. No feature flags,
  no outbox or job inspection, no backup status, no support access with
  a reason and time limit. The nearest analogue, the ticket system, has
  no lifecycle (QA-021) and a spoofable author field.
- Consequence: spec modules J and M are largely new builds.

### 4.5 No multi-campus, module enablement, consent, retention, or duplicate detection

- Repo: all five.
- Evidence: no file or route name for any of these in any repo.
- Consequence: spec section 2 and module B requirements in these areas
  are new builds with no legacy constraint.

### 4.6 Missing API surface in the clean scaffold (QA-028, QA-021)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-028: no DELETE or PUT, no create endpoints for students,
  results, or notifications. QA-021: tickets have no lifecycle and a
  spoofable `from` field.
- New-platform rule: full lifecycle operations per domain, with
  server-set authorship and an explicit state machine.

## 5. Unsafe or fragile engineering practices

### 5.1 No validation layer (clean scaffold, QA-005, QA-022, QA-015)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-005: `Object.assign` mass assignment on PATCH. QA-022:
  no input type validation, `String()` coercion on login. QA-015:
  stored XSS. `FINAL_REPORT.md` names the root cause: handlers trust
  the request body verbatim.
- New-platform rule: validation at system boundaries, allowlisted
  update fields, enums for status and role, per-field length limits,
  per `ARCHITECTURE.md` boundary discipline.

### 5.2 Body-parser errors return 500 (clean scaffold, QA-007)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-007: malformed JSON, scalar bodies, and oversize
  payloads all return 500; the error handler ignores the status the
  parser already set.
- New-platform rule: centralized error handling with a stable error
  envelope that preserves the real status (400, 413), per
  `ARCHITECTURE.md` rule 7.

### 5.3 No tests in the old backend; tests verify the seed in the clean scaffold (QA-035)

- Repo: `school-backend` and `school-backend/Jelly_Reports/`.
- Evidence: the old backend's `package.json` test script is
  `echo "Error: no test specified" && exit 1`. QA-035: the clean
  scaffold has zero HTTP coverage; one test re-implements pay logic
  inline instead of calling the endpoint, which is exactly why the
  pay and summary bugs survived.
- New-platform rule: test behaviour, not implementation; HTTP and
  contract tests per domain; a feature is not complete because it
  compiles.

### 5.4 Analytics built on a shorter cache instead of fresh data (school-management)

- Repo: `school-management`.
- Evidence: `API_OPTIMIZATION_SUMMARY.md`: dashboard cache TTL cut
  from 5 minutes to 10 seconds so stats refresh more often, with
  request deduplication and pattern invalidation. The underlying data
  is still the disconnected fee and marks data, so the totals it
  refreshes cannot be trusted.
- New-platform rule: fix the source of truth first; cache freshness is
  a performance decision, not a correctness patch.

### 5.5 Analytics depends on unpublished and inactive sources (school-management)

- Repo: `school-management`.
- Evidence: `TEST_MARKS_IMPLEMENTATION_TRACKER.md`: only published
  formal-exam marks appear from one workflow while active teacher
  tests appear from the other; the Appwrite project used by the
  notification cleanup job was paused for inactivity; CSV export was
  not confirmed in the target browser; datasets over tens of thousands
  of rows need a cached or materialized aggregation, which does not
  exist.
- New-platform rule: analytics reads one source of truth; external
  dependencies are monitored; exports are verified in the target
  browser.

### 5.6 Error handling and status codes (clean scaffold, QA-023, QA-024, QA-025, QA-026, QA-034)

- Repo: `school-backend/Jelly_Reports/`.
- Evidence: QA-023: missing field returns 404, not 400. QA-024: wrong
  method returns 404, not 405. QA-025: `/me` returns raw JWT claims.
  QA-026: role silently coerced. QA-034: misleading fee-collection
  error message. QA-027: photo capture rejects a valid student ID
  format.
- New-platform rule: stable error envelope with module-specific codes,
  per `ARCHITECTURE.md` rule 7.

## 6. Full QA finding index (clean scaffold, for traceability)

Source: `school-backend/Jelly_Reports/FAILURES.md` and
`FINAL_REPORT.md`, 2026-12-02, 33 of 33 endpoints tested, 42 findings.
Critical: QA-001 unauthenticated reset; QA-002 demo-mode login; QA-003
public default JWT secret. High: QA-004 no ownership checks; QA-005
homework mass assignment; QA-006 no rate limiting; QA-007 body-parser
errors as 500; QA-008 pay without ownership check; QA-009 fake
change-password; QA-010 `Date.now()` ID collision; QA-011 disconnected
fee ledgers. Medium: QA-012 static fee summary and calendar; QA-013
receipt IDs skip and repeat; QA-014 seed fee inconsistency (P-06 vs
P-12, user's call); QA-015 stored XSS; QA-016 CORS `*` and no security
headers; QA-017 7-day JWTs without revocation; QA-018 demo tokens
survive mode flip; QA-019 plaintext passwords; QA-020 fee collection
ignores amount and method; QA-021 tickets without lifecycle and
spoofable author; QA-022 no input type validation. Low: QA-023 missing
field as 404; QA-024 wrong method as 404; QA-025 `/me` returns JWT
claims; QA-026 role silently coerced; QA-027 photo capture rejects a
valid student ID; QA-028 no DELETE or PUT and no create endpoints;
QA-029 duplicates allowed; QA-030 hardcoded class sizes and naming;
QA-031 dead demo-credential config; QA-032 uncaught startup crashes and
silent secret fallback; QA-033 `/health` leaks demo mode; QA-034
misleading fee-collection error. Info: QA-035 no lint, typecheck, or
HTTP coverage; QA-036 no git repo and no persistence; QA-037 RSS growth
uncharacterised; QA-038 no injection surface (verified clean); QA-039 no
SSRF, RCE, or upload surface (verified clean); QA-040 no N+1, database,
or async surface (not applicable); QA-041 prototype pollution not
observed; QA-042 positive controls.

Per MEMORY.md, the three criticals were fixed in the clean scaffold on
2026-12-03 (reset route deleted, demo mode off by default, public
default secret removed with fail-fast startup). That fix is recorded
here, not re-verified, because this task is feature discovery only and
does not re-run QA.
