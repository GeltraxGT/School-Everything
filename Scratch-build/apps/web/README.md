# School Platform — web dashboard (`apps/web`)

The second surface of the one connected product (brief §5): the React
web dashboard for staff, warden, accountant and family roles, themed
from the shared design tokens and talking to the real Go API. No mock
data in production builds. The mobile surface (`apps/mobile`) shares
the same route nouns and the same tokens.

## Stack

- React 19 + TypeScript + Vite 8
- React Router 7 (same paths as the mobile `go_router` table)
- TanStack Query 5 against the Go API
- Recharts 3 for charts
- Radix Dialog for the invoice detail drawer; the rest of the
  primitives (button, card, input, badge, skeleton, empty/error
  states) are small token-themed components in `src/components/ui.tsx`
  following shadcn/ui patterns, not the shadcn CLI output. (Full
  shadcn CLI setup is a follow-up; the primitives API is compatible
  with being swapped for generated ones.)
- Tailwind CSS v4, themed only through `packages/design-tokens`
  (`css/tokens.css` + `css/tailwind-theme.css`, imported in
  `src/index.css`). No colour, size, radius or duration is hard-coded
  in components; they use `var(--…)` or the Tailwind theme utilities
  derived from the tokens.

## Run

```sh
cd Scratch-build/apps/web
npm install
npm run dev      # Vite on :5173, /api proxied to the Go backend on :8080
npm run build    # tsc + vite build
npm run preview  # serves the production build on :4173
```

The backend must be running for anything past the login screen:

```sh
cd Scratch-build
DATABASE_URL=postgres://<user>:<pass>@localhost:5432/<db>?sslmode=disable \
  ADDR=:8080 go run ./cmd/server
```

In dev, the Vite proxy forwards `/api` and `/health` to
`http://localhost:8080`, so the browser stays same-origin with the
API (the HttpOnly cookies work). A production deployment must serve
the app and the API from one origin, or set `VITE_API_BASE` to the
API origin with CORS + credentials configured.

## Auth

Same flow as the Flutter app (`apps/mobile/lib/core/network/api_client.dart`,
`core/auth/auth_repository.dart`):

1. `POST /api/v1/identity/auth/login` with `{identifier, password,
   device_label}`. The server sets HttpOnly `session_id` and
   `refresh_token` cookies and returns a `csrf_token`.
2. The browser carries the cookies automatically (`fetch` with
   `credentials: 'include'`). JavaScript never reads or stores the
   session or refresh tokens; the CSRF token lives only in memory.
3. Unsafe requests send `X-CSRF-Token`; every request sends a fresh
   `X-Correlation-ID` (the server echoes it; error screens show it).
4. On 401 the client tries one `POST /api/v1/identity/auth/refresh`
   (cookie fallback per ADR-015; the web has no secure storage for a
   refresh bearer, so the cookie is the credential) and retries the
   original request once.
5. `GET /api/v1/identity/auth/me` gives the user, memberships and
   roles in the active tenant. With no active tenant the app shows
   the campus picker (`/tenant`, `POST /identity/auth/tenant/select`).
6. No tenant header, query parameter or tenant field is ever sent
   (ADR-011): the tenant comes from the session, server-side.

## Routes

Same nouns/URLs as mobile (brief §6). `/` redirects to `/home`.

| Route | Page |
|---|---|
| `/home` | Role dashboard |
| `/login`, `/tenant` | Sign in, campus picker |
| `/students`, `/students/:id` | Students list, student profile |
| `/people/staff`, `/people/guardians` | Staff (HR stub, see gaps), guardians |
| `/people/admissions`, `/people/admissions/enquiries` | Admissions |
| `/academics/classes`, `/academics/timetable`, `/academics/attendance`, `/academics/assessments`, `/academics/results` | Academics |
| `/finance/fee-plans`, `/finance/invoices`, `/finance/invoices/:id`, `/finance/payments`, `/finance/concessions`, `/finance/waivers`, `/finance/refunds`, `/finance/reports` | Finance |
| `/campus/hostel`, `/campus/hostel/buildings`, `/campus/transport`, `/campus/library`, `/campus/library/loans`, `/campus/library/overdue`, `/campus/facilities` | Campus |
| `/communication/announcements`, `/messages`, `/messages/alerts`, `/messages/:threadId`, `/communication/notification-rules` | Communication |
| `/insights/analytics`, `/insights/exports` | Insights |
| `/admin/settings`, `/admin/roles`, `/admin/audit`, `/admin/logs` | Admin |

Mobile tab-root aliases redirect: `/fees` → `/finance/invoices`,
`/learning/timetable|attendance|results` → `/academics/*`,
`/me` → `/home`.

## Role visibility rule

A nav item shows only when the session carries one of the
permissions its read endpoint actually enforces (checked against
the Go services, e.g. timetable list requires
`academics.timetable.manage`, attendance sessions require
`attendance.mark`). Items a role cannot access are **hidden, not
greyed out**. The server still enforces every permission; the UI
only hides what the server would refuse. The full per-item list is
`NAV_GROUPS` in `src/components/nav.ts`; the route guard
(`RequireDomain` in `src/App.tsx`) uses the same list, so nav and
guard cannot drift apart.

Permissions reach the client two ways: an assignment carrying
explicit `permissions` keeps them; a preset role resolves through a
mirror of `internal/domains/identity/roles.go` in
`src/lib/permissions.ts` (`PRESET_PERMISSIONS`). The mirror is a
stopgap: `/me` omits `permissions` for preset roles, and no
endpoint serves the preset table. The backend should serve resolved
permissions on `/me` (or a presets endpoint) and the mirror should
then be deleted. Unknown roles grant nothing (fail closed).

School-wide totals and alert queues appear only to staff roles
holding the permission. Family dashboards are scoped to the
signed-in parent's own children; a parent never sees another
family's or class's data.

## KPI-to-destination mapping

Every KPI is a link to its filtered destination (drill-down rule).
A row opens the invoice detail drawer; the same detail is a full
page at `/finance/invoices/:id`; from there a link goes to the
student profile, and from the profile links go back to attendance,
results and messages.

### Principal / Admin dashboard

| KPI | Destination |
|---|---|
| Attendance today % | `/academics/attendance` |
| Fee collected vs due | `/finance/invoices` |
| Open approvals (applications + pending refunds) | `/people/admissions` |
| Active alerts (unread notifications) | `/messages/alerts` |

Below: attendance totals chart, collection totals chart, alert
queue, recent audit events (`/admin/audit`).

### Accountant dashboard

| KPI | Destination |
|---|---|
| Collected (to date) | `/finance/payments` |
| Outstanding | `/finance/invoices` |
| Overdue accounts | `/finance/invoices?status=overdue` |
| Pending refunds | `/finance/refunds?status=requested` |

Built on `/finance/reconciliation` + `/finance/overdue`, because
the accountant preset holds no `analytics.dashboard.read` and the
analytics finance dashboard 403s for accountants (verified live).

### Teacher dashboard

| KPI | Destination |
|---|---|
| My classes today | `/academics/timetable` |
| Attendance unmarked | `/academics/attendance` |
| Marks due | `/academics/assessments` |
| Messages (unread) | `/messages` |

Below: today's timetable. Note: the teacher preset holds no
`academics.timetable.manage`, so the server refuses the timetable
list for teachers; the dashboard degrades to dashes with the reason
named instead of failing the page.

### Warden dashboard

| KPI | Destination |
|---|---|
| Occupancy | `/campus/hostel` |
| Out-passes active | `/campus/hostel` |
| Night roll: absent | `/campus/hostel` |
| Open complaints | `/campus/hostel` |

Note: no preset grants any `hostel.*` permission, so the hostel
dashboard 403s for wardens; the dashboard degrades to dashes with
the reason named.

### Parent / Student dashboard

Same tiles as the mobile Home, scoped to the parent's own children:

| KPI | Destination |
|---|---|
| Attendance this month | `/academics/attendance?student_id=…` |
| Fees | `/finance/invoices?student_id=…` |
| Timetable | `/academics/timetable` |
| Messages (unread) | `/messages` |

## Screen states (brief §7)

Every screen uses the shared states in `src/components/ui.tsx`:
loading is a skeleton (never a bare spinner), empty explains itself
and names the next action, error shows a plain message, a retry and
the correlation ID, and a route the role may not use shows the
no-permission state. Light, dark and high-contrast modes all come
from the tokens (`data-theme` on `<html>`, switcher in the TopBar);
long content scrolls inside tables instead of breaking layout.

## `data-testid` catalogue (for Playwright, U7)

- `login-form`, `login-email`, `login-password`, `login-submit`, `login-error`
- `tenant-picker`, `tenant-option`
- `sidenav`, `sidenav-drawer`, `menu-button`, `nav-<item>` (e.g. `nav-invoices`, `nav-students`, `nav-hostel`)
- `topbar-search`, `campus-switcher`, `role-switcher`, `theme-switcher`, `notifications-bell`, `user-avatar`
- `page-title`, `kpi-row`, `kpi-<name>` (see mapping above, e.g. `kpi-overdue-accounts`, `kpi-attendance-today`)
- `chart-attendance`, `chart-collection`, `chart-aging`, `alert-queue`, `recent-audit`, `today-timetable`, `hostel-occupancy`, `outpass-queue`, `rollcall-status`, `visitor-log`
- `students-table`, `student-profile`, `invoices-table`, `invoice-drawer`, `invoice-detail`, `drawer-close`
- `fee-plans-table`, `payments-table`, `concessions-table`, `waivers-table`, `refunds-table`, `reconciliation`
- `classes-table`, `timetable-table`, `attendance-table`, `attendance-summary`, `assessments-table`, `results-table`
- `staff-table`, `guardians-table`, `admissions-table`, `enquiries-table`, `my-roles`, `institution-config`
- `hostel-buildings-table`, `transport-table`, `library-table`, `library-loans-table`, `library-overdue-table`, `facilities-table`
- `announcements-table`, `conversations-table`, `message-thread`, `alerts-table`, `notification-preferences`
- `analytics-<name>`, `exports-table`, `audit-table`, `logs-table`
- `table-row`, `row-link`, `status-filter`, `search-filter`
- `loading-skeleton`, `error-state`, `error-retry`, `empty-state`, `no-permission`

## Known backend gaps (found while building, live-verified)

1. **No preset grants campus permissions.** `roles.go` has no
   `hostel.*`, `library.*`, `transport.*` or `facilities.*` entry,
   so every preset role gets 403 on Campus reads (warden included).
   The Campus nav group therefore hides for all preset roles.
   Fix: grant campus read permissions to the warden / librarian /
   transport-manager / admin presets (or to explicit assignments).
2. **Preset admin is not a full admin.** `institution_administrator`
   lacks `students.record.read`, `finance.invoice.read`,
   `attendance.mark` and `assessment.marks.enter`, so it gets 403 on
   the students list (via manage it passes), the invoice list, the
   attendance-session list and the assessments list. Fix: add the
   read permissions to the preset (or grant explicit permissions).
3. **Teacher preset cannot read its own timetable.**
   `ListSlots` requires `academics.timetable.manage`; teachers hold
   no such permission, so `/timetable` 403s for teachers. Fix: let
   the timetable read accept `academics.structure.read` (or grant
   the manage permission to teachers for their own slots).
4. **Accountant preset cannot read analytics dashboards.**
   No `analytics.dashboard.read`, so the finance/attendance/hostel
   dashboard endpoints 403 for accountants. The accountant
   dashboard in this app uses reconciliation instead (see above).
5. **`/me` omits permissions for preset roles.** Only explicit
   assignment permissions are returned, which forces the client-side
   preset mirror in `src/lib/permissions.ts`. Fix: return resolved
   permissions on `/me` (or serve the preset table).
6. **HR staff endpoint is not registered.** `GET /api/v1/hr/staff`
   returns `404 page not found` (plain text, not the error
   envelope), although the contract lists it as a planned stub.
   The Staff page renders the error state honestly.
7. **No time-series endpoints.** The analytics dashboards return
   current-period totals only, so charts show totals, not trends.
   A trend chart needs a new endpoint (or `from`/`to` on the
   dashboard endpoints). The aging-bucket chart likewise shows
   totals; bucket breakdown needs a new endpoint.
8. **`GET /institution/config` is open to all authenticated users**
   (verified live: warden and accountant both get 200). The nav
   still restricts Institution settings to admin-ish roles, which
   is stricter than the server here.
9. **No write UI yet.** Messages can be read but not sent from the
   web, institution settings and notification preferences are
   read-only, and roles cannot be edited (no role-management
   endpoint in the contract). All are follow-ups, not silent gaps.

## Files

- `src/lib/` — `api.ts` (HTTP boundary), `auth.tsx` (session
  lifecycle), `permissions.ts` (visibility + preset mirror),
  `types.ts` (OpenAPI-mirroring domain types), `format.ts` (D09
  money/percent formatting)
- `src/components/` — `Shell.tsx` (SideNav + TopBar), `nav.ts`
  (grouped nav + per-item permissions), `ui.tsx` (shared states +
  primitives), `KpiCard.tsx`, `ListPage.tsx` (generic list screen),
  `Charts.tsx`
- `src/pages/` — `Login.tsx`, `Dashboard.tsx` (5 role dashboards),
  `Students.tsx`, `Finance.tsx`, `Academics.tsx`, `People.tsx`,
  `Campus.tsx`, `Misc.tsx` (communication, insights, admin)
- `src/App.tsx` — route table + `RequireDomain` guard
