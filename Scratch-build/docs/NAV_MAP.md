# NAV_MAP — every route on both surfaces

One table, one row per route. Cross-checked against the code, not
from memory: web from `apps/web/src/App.tsx` (guard permissions
from `apps/web/src/components/nav.ts`, preset permissions from the
mirror of `internal/domains/identity/roles.go` in
`apps/web/src/lib/permissions.ts`); mobile from
`apps/mobile/lib/core/navigation/app_router.dart` (tab shells from
`app_role.dart`, deep links from `core/notifications/deep_links.dart`
and `locationForDeepLink`).

Roles use preset names. `admin*` means the `admin@smoke.test`
account, which carries explicit permissions for every domain and
therefore passes every web guard; the `institution_administrator`
preset without explicit permissions is listed separately as
`preset-admin` wherever it differs. Mobile roles are the shells in
`tabsForRole`: family, teacher, warden, driver. Note the mobile
gap: administrator, librarian and accountant have no dedicated
shell and get the teacher shell as the closest operational shell
(`app_role.dart`, `roleFor`).

Entry-point key: SideNav, KPI (dashboard tile), tile (Home tile),
row (list row), link (in-page link), tab (floating pill item), push
(notification tap), deep link (`schoolapp://` / https app link),
redirect.

## Entry flow

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/` | both | Mobile: splash; web: redirect to `/home` | all (unauthenticated on mobile: splash, then redirect to `/login`) | app launch, deep link |
| `/login` | both | Sign in | unauthenticated | redirect from any guarded route, sign out, deep link |
| `/biometric-opt-in` | mobile | Stand-in: shows the login flow, which offers biometric opt-in after a password login (no dedicated screen; see gap below) | unauthenticated | redirect, deep link |
| `/tenant` | both | Campus picker (shown when the session has memberships but no active tenant) | authenticated, no active tenant | redirect after login |
| `/lock` | mobile | Lock screen (biometric / PIN re-unlock) | authenticated, locked session | app resume when locked |
| `/role` | mobile | Role picker (staff shell vs family shell) | authenticated, multi-role session | role switcher, deep link |
| `/child` | mobile | Child picker (which child the family shell is scoped to) | family role, multi-child session | child switcher, deep link (`?child=` scope) |
| `/profile` | mobile | Redirect to `/me` | authenticated | legacy link, deep link (`schoolapp://profile`) |

## Home, tabs and dashboards

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/home` | both | Role dashboard (principal / accountant / teacher / warden / family) | all authenticated | tab, SideNav (Dashboard), redirect from `/`, deep link |
| `/learning` | mobile | Timetable (tab root) | family | tab, deep link (`schoolapp://timetable`) |
| `/fees` | mobile | Fees list (tab root) | family | tab, deep link (`schoolapp://fees`) |
| `/messages` | both | Conversations | web: `communication.conversation.read` (teacher, parent, warden, preset-admin); mobile: all shells | tab, SideNav, tile, link from student profile, push, deep link (`schoolapp://chat`) |
| `/me` | mobile | Profile (Me) | all shells | avatar (top-right InitialsAvatar), deep link (`schoolapp://profile`) |
| `/classes` | mobile | Mark attendance (tab root) | teacher shell | tab, tile |
| `/approvals` | mobile | Approvals (admissions + refunds queue) | teacher, warden shells | tab, tile |
| `/hostel` | mobile | Hostel (tab root) | warden shell | tab, tile |
| `/routes` | mobile | Transport routes (tab root) | driver shell | tab |
| `/incidents` | mobile | Incidents (tab root) | driver shell | tab |
| `/campus` | mobile | Campus services hub | all authenticated (server enforces per domain) | tile, `/me/campus` link |
| `/me/campus` | mobile | Campus services (inside Me) | all shells | Me link |
| `/me/analytics` | mobile | Analytics dashboard | all shells (server enforces `analytics.dashboard.read`) | Me link |
| `/upload-document` | mobile | Upload document (capture review) | family shell | quick-action sheet (+) |
| `/onboarding` | mobile | Get set up (4-step: account, school, children, alerts) | all shells | empty state in child picker ("Get set up"), deep link |
| `/link-child` | mobile | Link a child (guardian record, child details, review; copies the request — no self-link endpoint) | family shell | onboarding step 3, deep link |
| `/leave/apply` | mobile | Apply leave (child, dates, reason, review; copies a summary — no leave endpoint) | family shell | quick-action sheet (+) |
| `/admissions/new` | mobile | Apply for admission (applicant, applying for, review; real submit) | family shell | onboarding step 3, deep link |
| `/out-pass/new` | mobile | Request out-pass (child, leave & return, reason, review; real submit) | family shell | quick-action sheet (+), "+" on the out-pass list |

## People

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/students` | web | Students list | `students.record.read` / `manage`: teacher, parent, accountant, warden, preset-admin (via manage), librarian, transport manager | SideNav, link |
| `/students/:id` | both | Student profile (mobile param is `:studentId`) | web guard is `students.record.read` ONLY: teacher, parent, accountant, warden, librarian, transport manager. Preset-admin is refused here despite passing the list via `manage` | row, link from invoice detail / attendance summary / results, deep link |
| `/people/staff` | web | Staff (HR stub; endpoint unregistered, gap 6) | `hr.staff.manage`: hr_staff_administrator, admin* | SideNav |
| `/people/guardians` | web | Guardians | `students.record.read` / `manage`: as `/students` | SideNav, link |
| `/people/admissions` | web | Admissions applications | `admissions.application.review` / `students.record.manage`: preset-admin, academic coordinator | SideNav, KPI (Open approvals) |
| `/people/admissions/new` | web | Admit student wizard (centred sheet, vertical stepper: applicant, applying for, review) | `admissions.application.create`: parent, preset-admin, academic coordinator | Shell "+ New" on Admissions, deep link |
| `/people/admissions/enquiries` | web | Admission enquiries | as `/people/admissions` | link from Admissions |

## Academics

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/academics/classes` | web | Classes & Sections | `academics.structure.read`: teacher, preset-admin, academic coordinator, auditor | SideNav |
| `/academics/timetable` | web | Timetable | `academics.timetable.manage` OR `academics.structure.read` (gap 3 fixed, option (i)): preset-admin, academic coordinator, teacher. Parent is refused (holds neither) | SideNav, KPI (My classes today, Timetable), link |
| `/academics/attendance` | web | Attendance sessions + per-student summary (`?student_id=`) | `attendance.mark` / `correct`, `students.record.read` / `manage`: teacher, warden, parent, accountant, preset-admin | SideNav, KPI (Attendance today, Attendance unmarked, Attendance this month), link from student profile |
| `/academics/assessments` | web | Assessments | `assessment.marks.enter`: teacher only (preset-admin holds `moderate`, not `enter`, and is refused) | SideNav, KPI (Marks due) |
| `/academics/results` | web | Results / report cards | `students.record.read`: teacher, parent, accountant, warden, librarian, transport manager (preset-admin refused: no `read`) | SideNav, KPI, link from student profile |
| `/learning/attendance` | mobile | Attendance | family shell | tile, deep link (`schoolapp://attendance`) |
| `/learning/timetable` | mobile | Timetable | family shell | tile, deep link (`schoolapp://timetable`) |
| `/learning/results` | mobile | Results | family shell | tile, deep link (`schoolapp://results`) |
| `/learning/results/:resultId` | mobile | Result detail | family shell | row |
| `/classes/:classId/attendance` | mobile | Mark attendance for a class (`?period=`) | teacher shell | tile |
| `/classes/:classId/marks` | mobile | Marks entry for a class (`?subject=`) | teacher shell | tile |

## Finance

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/finance/fee-plans` | web | Fee plans | `finance.fee.read`: accountant, preset-admin, auditor | SideNav |
| `/finance/fee-plans/new` | web | Create fee plan wizard (centred sheet, vertical stepper: plan, fee head & year, review) | `finance.fee.configure`: accountant | Shell "+ New" on Fee plans, deep link |
| `/finance/invoices` | web | Invoices list (`?status=`, `?student_id=`) | `finance.invoice.read`: accountant, parent (preset-admin refused, gap 2) | SideNav, KPI (Fee collected, Outstanding, Overdue accounts, Fees), link from student profile |
| `/finance/invoices/:id` | web | Invoice detail (full page; same content as the drawer) | `finance.invoice.read`: as `/finance/invoices` | link from drawer ("Open as a full page"), link from student profile / payments / waivers / refunds, deep link |
| `/finance/payments` | web | Payments | `finance.payment.read`: accountant, parent, preset-admin | SideNav, KPI (Collected) |
| `/finance/concessions` | web | Concessions & Waivers | `finance.concession.read`: accountant, parent (preset-admin holds `manage`, not `read`, and is refused) | SideNav |
| `/finance/waivers` | web | Waivers | `finance.concession.read`: as `/finance/concessions` | link from Concessions |
| `/finance/refunds` | web | Refunds (`?status=requested`) | `finance.payment.refund`: accountant, preset-admin | SideNav, KPI (Pending refunds) |
| `/finance/reports` | web | Finance reports + reconciliation | `finance.ledger.read` / `analytics.reports.read`: accountant, preset-admin, principal, auditor | SideNav, link from accountant dashboard |
| `/fees/invoices/:invoiceId` | mobile | Invoice detail | family shell | tile, row, deep link |
| `/fees/invoices/:invoiceId/pay` | mobile | Pay invoice | family shell | link from invoice detail |
| `/fees/invoices/:invoiceId/receipt` | mobile | Invoice receipt | family shell | link from invoice detail / pay flow |
| `/fees/receipts/:receiptId` | mobile | Receipt detail | family shell | row, link |

## Campus

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/campus/hostel` | both | Hostel dashboard (web) / hostel page (mobile full-screen; also the warden tab root `/hostel`) | web: `hostel.*`, NO preset (gap 1), admin* only. Mobile: all authenticated, server enforces | SideNav (web, hidden for all preset roles), KPI (all four warden KPIs), tile, tab (warden), `/campus` hub |
| `/campus/hostel/buildings` | web | Hostel buildings | `hostel.structure.read`: NO preset (gap 1); admin* only | link from Hostel |
| `/campus/transport` | both | Transport | web: `transport.*`, NO preset (gap 1), admin* only. Mobile: all authenticated, server enforces | SideNav (web, hidden for all preset roles), tile, `/campus` hub |
| `/campus/library` | both | Library | web: `library.*`, NO preset (gap 1), admin* only. Mobile: all authenticated, server enforces | SideNav (web, hidden for all preset roles), tile, `/campus` hub |
| `/campus/library/loans` | web | Library loans | `library.circulation.read`: NO preset (gap 1); admin* only | link from Library |
| `/campus/library/overdue` | web | Library overdue | `library.circulation.read` / `library.fine.read`: NO preset (gap 1); admin* only | link from Library |
| `/campus/facilities` | both | Facilities | web: `facilities.*`, NO preset (gap 1), admin* only. Mobile: all authenticated, server enforces | SideNav (web, hidden for all preset roles), tile, `/campus` hub |
| `/campus/transport/trips/:tripId` | mobile | Trip detail | all authenticated | tile (live trip), row |
| `/hostel/rooms` | mobile | Rooms grid | warden shell | tile |
| `/hostel/out-pass` | mobile | Out-passes (`?status=`) | warden shell | tile |
| `/hostel/roll-call` | mobile | Roll call | warden shell | tile |
| `/routes/:routeId` | mobile | Route detail | driver shell | tile, row |

## Communication

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/communication/announcements` | web | Announcements | `communication.conversation.read`: teacher, parent, warden, preset-admin | SideNav |
| `/messages/alerts` | both | Alerts / notification inbox | web: NO guard (all authenticated); mobile: all shells | SideNav (web has no nav item; TopBar bell), KPI (Active alerts), push, deep link (`schoolapp://notifications`) |
| `/messages/alerts/:alertId` | mobile | One notification | all shells | push, deep link (`schoolapp://notifications/<id>`), tile |
| `/messages/:threadId` | both | Message thread (mobile param is the conversation id) | web: `communication.conversation.read`; mobile: all shells | row, tile, push, deep link (`schoolapp://chat/<id>`) |
| `/communication/notification-rules` | web | Notification rules (read-only) | `notifications.preferences.manage` / `notifications.template.read`: teacher, parent, warden, preset-admin | SideNav |

## Insights and admin

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/insights/analytics` | web | Analytics | `analytics.dashboard.read`: preset-admin, principal, auditor, academic coordinator | SideNav |
| `/insights/exports` | web | Exports | `analytics.reports.read` / `analytics.dashboard.read`: preset-admin, principal, auditor, academic coordinator | SideNav |
| `/admin/settings` | web | Institution settings (read-only) | `institution.config.manage` / `institution.profile.read`: preset-admin, principal, owner, auditor, campus administrator | SideNav |
| `/admin/roles` | web | Roles & permissions (read-only; no role-management endpoint) | `identity.role.read` / `identity.user.read`: preset-admin, auditor, hr_staff_administrator | SideNav |
| `/admin/audit` | web | Audit log | `audit.read` / `audit.log.read`: preset-admin, auditor | SideNav, link from dashboard (Recent audit events) |
| `/admin/logs` | web | System logs | `audit.log.read`: preset-admin, auditor | SideNav |

## Mobile tab-root aliases on web (redirects, not screens)

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `/fees` | web | Redirect to `/finance/invoices` | all authenticated | typed URL, shared mobile link |
| `/fees/invoices/:id` | web | Redirect to `/finance/invoices/:id`, preserving the id | all authenticated | typed URL, shared mobile link |
| `/learning/timetable` | web | Redirect to `/academics/timetable` | all authenticated | typed URL, shared mobile link |
| `/learning/attendance` | web | Redirect to `/academics/attendance` | all authenticated | typed URL, shared mobile link |
| `/learning/results` | web | Redirect to `/academics/results` | all authenticated | typed URL, shared mobile link |
| `/me` | web | Redirect to `/home` | all authenticated | typed URL, shared mobile link |

## Not found

| Route | Surface | Screen | Roles allowed | Entry points |
|---|---|---|---|---|
| `*` (any other path) | web | "Page not found" + link home | all authenticated | typed URL |
| unknown route | mobile | `errorBuilder`: "No page for …" + Go home button | all | typed URL, unknown deep link (falls back to `/home` instead) |

## Where the surfaces diverge

- **Web has no family/student tab roots.** Mobile `/learning`, `/fees`, `/classes`, `/approvals`, `/hostel`, `/routes`, `/incidents` exist only as mobile tab roots, and `/me` only as a mobile route opened from the top-right avatar; on web they are redirects (`/learning/*`, `/fees`, `/me`) or have no equivalent at all (`/classes`, `/approvals`, `/hostel`, `/routes`, `/incidents`). There is no web approvals queue, marks-entry, out-pass, roll-call, rooms, route-detail or incident screen.
- **Mobile has no list screens for most web domains.** Web `/students`, `/people/*`, `/academics/*`, `/finance/*` (except the family fees flow), `/campus/hostel/buildings`, `/campus/library/loans`, `/campus/library/overdue`, `/communication/*`, `/insights/*`, `/admin/*` have no mobile route. Mobile reaches the same data through its tab roots and Home tiles.
- **Same noun, different path.** Invoices are `/finance/invoices` on web and `/fees` (+ `/fees/invoices/:id`) on mobile. Timetable/attendance/results are `/academics/*` on web and `/learning/*` on mobile. Hostel is `/campus/hostel` on web and `/hostel` (tab) plus `/campus/hostel` (full-screen) on mobile. The web redirects above bridge the mobile nouns.
- **Same path, different screen.** `/campus/hostel` is the web hostel dashboard and the mobile full-screen hostel page; `/messages/alerts` is the web alerts list and the mobile inbox; `/home` is the web role dashboard and the mobile tab home (family dashboard vs staff dashboard).
- **Pay, receipt, and upload-document flows are mobile-only.** `/fees/invoices/:invoiceId/pay`, `/fees/invoices/:invoiceId/receipt`, `/fees/receipts/:receiptId`, and `/upload-document` have no web route; the web shows invoice detail only.
- **Entry flow is mobile-only except login/tenant.** `/lock`, `/role`, `/child`, `/biometric-opt-in` have no web route. The web has no lock screen, no role picker (the dashboard kind is derived from roles), and no child picker (the family dashboard takes the first linked child).
- **`/students/:id` guard is stricter than the list.** The web list accepts `students.record.manage`, but the detail guard requires `students.record.read`, so the preset admin can list students but not open a profile.

## Gaps and stand-ins (routes that exist but do not work as named)

- **Gap 1 (backend).** No preset grants any `hostel.*`, `library.*`, `transport.*` or `facilities.*` permission, so every web Campus route refuses every preset role (warden included) and the Campus SideNav group hides for all of them. The mobile campus routes exist but the server refuses the same calls.
- **Gap 2 (backend).** The `institution_administrator` preset lacks `students.record.read`, `finance.invoice.read`, `attendance.mark` and `assessment.marks.enter`, so the preset admin gets the no-permission guard on `/finance/invoices`, `/finance/invoices/:id` and the student profile, and an error state on the attendance-session list, even though its dashboard KPIs link there.
- **Gap 3 (backend) — FIXED for teachers, option (i), 2026-12-08.** `ListSlots`/`GetSlot` now accept `academics.timetable.manage` OR `academics.structure.read` (`internal/domains/timetable/service.go`, `requireAnyPermission`); all 7 write paths stay manage-only. Teachers hold `structure.read`, so `/academics/timetable` (and the mobile timetable tab for staff) now renders for them, and the teacher KPI "My classes today" drills down to the rendered page (`apps/web/tests/kpi-teacher.spec.ts`). Parents still hold neither permission, so a parent's timetable read still 403s and Learning still shows the role wall for parents — that half is an open user decision (grant a read, add a parent-scoped read, or accept the wall).
- **Gap 4 (backend).** No `analytics.dashboard.read` for accountant or teacher presets. The accountant dashboard routes around it with reconciliation; the teacher dashboard now routes around it too (its KPI row reads only what the teacher preset holds — see gap 10).
- **Gap 6 (backend).** `GET /api/v1/hr/staff` is not registered (404), so `/people/staff` always renders the error state.
- **Gap 10 (found by the Playwright drill-down tests 2026-12-07) — FIXED at UI level, 2026-12-08.** The teacher dashboard no longer calls the academic analytics dashboard as a gate: it renders its KPI row from reads the teacher preset holds (Attendance unmarked, Marks due, Messages, My classes today — the last now works via the gap-3 fix), each with a live value and a drill-down; the generic error state is load-failure-only. The analytics dashboard itself still 403s for teachers (gap 4), and the heatmap table path is proven only against the two seeded Grade 8 sessions.
- **`/biometric-opt-in` is a stand-in.** No dedicated screen exists; the route renders the login page, which offers biometric enrolment after a password login (`app_router.dart` GAP comment).
- **`/profile` is a redirect, not a screen.** It redirects to `/me`.
- **`/fees/invoices/:id` on web preserves the id (fixed 2026-12-08).** The redirect goes to `/finance/invoices/:id` (`FeesInvoiceRedirect` in `App.tsx`), so a shared mobile link lands on the invoice detail.
- **Web write UI is missing.** Messages can be read but not sent, institution settings and notification preferences are read-only, and roles cannot be edited (no role-management endpoint). The routes exist; the actions do not.
