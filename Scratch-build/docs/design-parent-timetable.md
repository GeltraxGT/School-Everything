# Design: parent-scoped timetable read (Program A, Fix 2)

- **Status:** DESIGN ONLY — no production code written, no tests run. Awaits lead
  confirmation before any build unit starts.
- **Base:** local main `efaf33c`, branch `progA-f2design`, worktree
  `~/workspace/work-scratch-progA-f2design`.
- **Gate:** Phase 6 part 2 is MET. This is post-gate polish; the gate stays MET
  regardless of outcome.
- **Problem (verified by the lead):** a parent's timetable read 403s because the
  parent preset holds neither `academics.timetable.manage` nor
  `academics.structure.read` (`Scratch-build/internal/domains/identity/roles.go:96`).
  Gap 3 option (i) fixed reads for teachers only: `ListSlots`/`GetSlot`
  accept manage OR `structure.read`
  (`Scratch-build/internal/domains/timetable/service.go:406-421`). The naive
  grant of `structure.read` to parents was killed by a correction: that
  permission also gates structures, subjects and faculty assignments
  (`Scratch-build/internal/domains/academics/service.go:251,371,479,564,598`),
  and `ListSlots` filters only by tenant plus optional filters — nothing scopes
  a parent to their own child's slots. Granting `structure.read` to parents
  would expose the whole school's timetable, structures, subjects and
  assignments to every parent. **That option is OFF the table as written.**
- **Goal:** after the fix, a parent sees their children's timetable in the
  mobile Learning tab instead of the wall — and nothing else.

## 0. Corrections to the brief (verified in code)

1. **There is no separate enrolments table, and no enrolment object carries
   `structure_id`.** The student record itself carries it: `Student.StructureID`
   (`Scratch-build/internal/domains/students/models.go:33`), the `students`
   table column `structure_id uuid NOT NULL`
   (`Scratch-build/migrations/0005_people.up.sql:70`), and `studentColumns`
   includes `structure_id::text`
   (`Scratch-build/internal/domains/students/service.go:269`). "Child → structure"
   is therefore one row read, not a join to an enrolments table. (A
   `roster_memberships` table exists — `migrations/0004_academics.up.sql:103` —
   but it is the academics roster, not enrolment; the students row is the
   source of truth for a child's current structure, and promote/transfer
   update it in place, see §3.)
2. **The brief's "GetSlot must 403, not leak existence" is self-contradictory,
   and contradicts both single-record precedents in the codebase.** A 403
   confirms the slot exists; the no-leak answer is 404. Both existing
   own-scope single-record reads return **404, not 403**, for an invisible
   record: `GetStudent` returns `students.not_found` 404 when `studentVisible`
   is false (`Scratch-build/internal/domains/students/service.go:533-538`),
   and assessment `ReportCards` returns `assessment.not_found` 404 for an
   invisible student
   (`Scratch-build/internal/domains/assessment/service.go:1332-1335`).
   `slotByID` already returns `timetable.not_found` 404 for a slot in another
   tenant (`Scratch-build/internal/domains/timetable/service.go:390-404`).
   **Decision (lead to confirm): GetSlot returns 404 `timetable.not_found`
   for an out-of-scope slot — indistinguishable from a nonexistent slot.**
   (The mobile repo comment claiming a parent gets 403 for an unlinked child —
   `Scratch-build/apps/mobile/lib/features/academics/academic_repository.dart:51-53`
   — is stale relative to the server code and must be corrected by the build
   unit, not relied on.)
3. **Fix 1's scoped calendar read (`institution.calendar.read`) does not exist
   in code yet.** A repo-wide grep finds it only as a proposal in
   `Scratch-build/TRACK.md:614,1852` and
   `Scratch-build/docs/qa/PHASE6_GATE.md:569-570,592`. It is therefore a
   naming *style* precedent only, not a landed pattern to reuse. This design
   does not depend on Fix 1.

## 1. Permission name and presets

### Proposal: `academics.timetable.read`

- **Exact string:** `academics.timetable.read`.
- **Granted to:** the **`parent` and `student` presets only** (in addition to
  what they hold today), in `Scratch-build/internal/domains/identity/roles.go`
  (`parent` at line 96, `student` at line 97). No other preset changes.
  Teachers keep reading via `academics.structure.read`, admins/coordinators
  via `academics.timetable.manage`; nothing about their path changes.

### Why this name

- **It follows the only naming convention in the codebase.** Every permission
  is three segments, `domain.resource.action`: `students.record.read`,
  `finance.invoice.read`, `academics.structure.read`,
  `academics.timetable.manage`
  (`Scratch-build/internal/domains/identity/roles.go:24-118`). No
  four-segment permission exists anywhere in `roles.go`. The rejected
  alternative `academics.timetable.own.read` would be the first four-segment
  permission in the system.
- **Scoping lives in the membership, not in the string.** This is the
  established pattern: `students.record.read` is *already* an own-scoped
  permission for family roles and tenant-wide for staff. `ListStudents`
  narrows family callers through `visibleStudentIDs` and lets staff read
  tenant-wide (`Scratch-build/internal/domains/students/service.go:188-232,
  566-590`), and the narrowing decision is `identity.MembershipIsOwnScoped`
  (`Scratch-build/internal/domains/identity/roles.go:154-172`), which is true
  exactly when every role assignment is `parent` or `student`. The new
  permission behaves identically: the string admits the caller, the service
  narrows by membership. Nothing new is invented.
- **It is parallel to the Fix 1 proposal's shape** (`institution.calendar.read`
  — three segments, a read alongside a manage), so the two post-gate scoped
  reads stay consistent if both land.

### Why the student preset too

- **The student sees the same wall today.** The student preset
  (`roles.go:97`) also holds no `academics.*` permission, so a student
  hitting `GET /api/v1/timetable` gets the same 403 as a parent. The
  Learning tab is the student's tab as much as the parent's
  (`Scratch-build/apps/mobile/lib/core/navigation/app_router.dart:381` —
  `AppTab.learning => TimetablePage(...)` for every role).
- **The same mechanism covers the student for free.** `visibleStudentIDs`
  already resolves a student caller to their own record
  (`students/service.go:195-209`: `SELECT id FROM students WHERE tenant_id =
  $1 AND user_id = $2`), so a student sees exactly one structure: their own.
  No extra code path is needed; excluding students would leave the wall up
  for the people the timetable is most for, for no saving.
- **Staff are unaffected.** A teacher holding `structure.read` keeps the
  tenant-wide read they have today; a mixed membership (e.g. a user who is
  both a parent and a teacher) is *not* own-scoped
  (`MembershipIsOwnScoped` returns false if any assignment is not
  parent/student, `roles.go:161-171`), so it reads tenant-wide exactly as
  `students.record.read` behaves today. This is inherited convention, not a
  new rule — see §8.

### What the permission does NOT grant

- It admits the caller to `ListSlots` and `GetSlot` only (§2). It grants no
  access to structures, subjects, assignments, substitutions, conflicts, or
  any write. It does not appear in any other handler's permission list.

## 2. Which handlers accept it

**Exactly two: `ListSlots` and `GetSlot`** in
`Scratch-build/internal/domains/timetable/service.go`.

- Today both call `requireAnyPermission(auth, "academics.timetable.manage",
  "academics.structure.read")` (`service.go:407` for `GetSlot`, `service.go:421`
  for `ListSlots`). `requireAnyPermission` returns the session tenant when the
  membership holds any listed permission and otherwise 403s naming every
  listed permission (`service.go:132-151`).
- **Change:** both calls become `requireAnyPermission(auth,
  "academics.timetable.manage", "academics.structure.read",
  "academics.timetable.read")`. The existing two permissions stay accepted:
  removing `structure.read` would be a behaviour change for teachers, and
  the design forbids it.
- **Narrowing rule (applies in both handlers, after admission):** if
  `identity.MembershipIsOwnScoped(*auth.ActiveMembership)` is true, the
  caller is own-scoped and the query is restricted to their structures (§3–§5).
  The rule keys off the membership, *not* off which permission admitted the
  caller — exactly as `ListStudents` does (it checks `requireRead`, then
  narrows by `visibleStudentIDs`, `students/service.go:562-590`). A
  hypothetical own-scoped caller who also holds `structure.read` via an
  explicit per-assignment permission override (`PermissionsFor` returns
  explicit permissions when present, `roles.go:139-145`) would still be
  narrowed; that matches the students-domain behaviour and is the safe
  direction.
- **No handler changes.** `listSlots`/`getSlot` in
  `Scratch-build/internal/domains/timetable/handlers.go` pass query params
  straight through and map service errors via `writeError`
  (`handlers.go:150-166, 208-218`); no new routes, no new params, no new
  response shape. `TimetableSlot` and `TimetableSlotListResponse` are
  unchanged (`Scratch-build/internal/domains/timetable/models.go:15-45`).
- **One cross-module caller of `GetSlot` exists and is unaffected.**
  Attendance validates a session's slot reference through its `SlotReader`
  interface, whose only method is `GetSlot`
  (`Scratch-build/internal/domains/attendance/service.go:38-40`, called at
  line 325) — but the only call site is `CreateSession`, which requires
  `academics.timetable.manage` (`attendance/service.go:304-308`), a
  permission no own-scoped membership holds. No own-scoped caller can reach
  `GetSlot` through attendance, so the narrowing is a no-op there. A repo-wide
  grep confirms no other `ListSlots(`/`GetSlot(` callers outside the
  timetable package, its handlers, and this one attendance call site.

### What stays manage-only (all seven)

Verified by grep: `requirePermission(auth, "academics.timetable.manage")`
appears at exactly seven call sites, and none of them changes:

| Method | `service.go` line | Notes |
|---|---|---|
| `CheckConflicts` | 305 | read-like check, stays manage-only |
| `CreateSlot` | 328 | write |
| `UpdateSlot` | 479 | write |
| `DeleteSlot` | 575 | write |
| `CreateSubstitution` | 672 | write |
| `ListSubstitutions` | 726 | a *read*, but manage-gated today and stays so |
| `DecideSubstitution` | 785 | write |

Consequence of `ListSubstitutions` staying manage-only: a parent never sees
the substitutions list. That is acceptable — the slot itself still carries
`status: "substituted"` (`models.go:28-29`, `timetable_slots.status` CHECK
`migrations/0006_timetable_attendance.up.sql:30-31`), which the mobile page
already renders (`timetable_page.dart:138-145`). No substitution detail is
needed for the Learning tab.

## 3. Parent → child → structure, resolved and enforced server-side

### The chain (each step verified in code)

1. **Session → user + tenant.** `identity.AuthContext` carries `User` and
   `ActiveMembership` (`Scratch-build/internal/domains/identity/service.go:97-102`);
   `ActiveTenantID()` returns the session tenant
   (`identity/service.go:104-109`). The tenant and user id never come from a
   request parameter (ADR-011; `timetable/service.go:1-8`).
2. **Parent user id → guardian profile.** `guardians.user_id` is the link:
   `scanGuardian` reads it (`Scratch-build/internal/domains/students/guardians.go:168-172`,
   `guardianColumns` includes `user_id::text`), and the `guardians` table
   defines it (`Scratch-build/migrations/0005_people.up.sql:92-114`); the
   existing own-scope query is `SELECT id::text FROM guardians WHERE
   tenant_id = $1 AND user_id = $2`
   (`Scratch-build/internal/domains/students/guardians.go:263-264`).
3. **Guardian → linked children.** One `guardian_relationships` row per
   guardian–student pair, `UNIQUE (tenant_id, guardian_id, student_id)`
   (`migrations/0005_people.up.sql:115-137`); the existing query joins it to
   guardians on the caller's user id:
   `SELECT gr.student_id::text FROM guardian_relationships gr JOIN guardians g
   ON g.id = gr.guardian_id WHERE gr.tenant_id = $1 AND g.tenant_id = $1 AND
   g.user_id = $2` (`students/service.go:210-213`). A guardian may link to
   several children and a student may have several guardians
   (`students/models.go:1-9`).
4. **Child → structure.** The child's `students.structure_id` (`NOT NULL`,
   §0.1). A promoted/transferred child keeps a current row: promote sets
   `structure_id` + `enrollment_status = 'promoted'`
   (`students/service.go:749-752`); transfer sets `structure_id` +
   `enrollment_status = 'transferred'` (`students/service.go:822-823`).

Steps 2–3 are already implemented once, as `visibleStudentIDs`
(`students/service.go:188-232`): own student record (`user_id = auth.User.ID`)
UNION linked children via the guardian join, returning `(ids, narrowed=true)`
**even when the set is empty** — "an own-scope caller with no linked children
sees nothing, never the whole tenant" (comment at `service.go:176-187`).

### The new published interface (the only cross-module addition)

The timetable service must **not** read the students tables directly. The
modular-monolith rule is already implemented as a precedent: `attendance`
defines a `StudentScope` interface with `VisibleStudentIDs(ctx, tenant, auth)`
(`Scratch-build/internal/domains/attendance/service.go:52-58`), satisfied by
`*students.Service`, wired optionally with `WithStudentScope`, and
fail-closed when unwired (own-scoped callers see nothing —
`attendance/service.go:86-95`). Assessment and finance consume the same
interface (`Scratch-build/internal/domains/assessment/service.go:60-70`;
`cmd/server/main.go:86,94`). The students side documents it as "the
published students-domain interface other domains narrow through
(ARCHITECTURE rules 3-4)" (`students/service.go:238-246`).

**Fix 2 adds one method to that published surface, on `students.Service`:**

```go
// VisibleStructureIDs returns the distinct structure ids of the students
// the caller may see, and whether the caller is narrowed at all.
// Same narrowing contract as VisibleStudentIDs; a parent sees the
// structures of their linked children, a student sees their own
// structure, staff are unrestricted (narrowed=false).
func (s *Service) VisibleStructureIDs(ctx context.Context, tenant string,
    auth *identity.AuthContext) ([]string, bool, error)
```

Implementation (build unit's contract, not code — stated here so the lead can
verify it is expressible):

- Call the existing `visibleStudentIDs` (unexported, same package) to get the
  visible student ids + narrowed flag. Do **not** re-implement the guardian
  join.
- If not narrowed, return `(nil, false, nil)`.
- If narrowed and the id set is empty, return `([], true, nil)` — empty means
  "see nothing", same as `ListStudents` (`students/service.go:575-577`).
- Otherwise one query:
  `SELECT DISTINCT structure_id::text FROM students WHERE tenant_id = $1
  AND id = ANY($2) AND enrollment_status NOT IN ('withdrawn','alumni')`.
  - `DISTINCT` because siblings share a structure (one row per structure).
  - `id = ANY($2)` is the codebase idiom for narrowing by an id set
    (`students/service.go:587`).
  - The status filter is `NOT IN ('withdrawn','alumni')`, **never**
    `= 'enrolled'`: promote sets `'promoted'` and transfer sets
    `'transferred'` (§3 step 4), so `= 'enrolled'` would wrongly hide
    promoted/transferred children. Only withdrawn/alumni rows are stale
    (their `structure_id` is the last structure, not a current one).

**Timetable side (mirrors attendance exactly):**

```go
// StudentScope is the students-domain interface this module consumes
// to narrow own-scope (parent/student) callers to their children's
// structures. Optional; unwired, own-scope callers see nothing
// (fail closed) and staff readers are unaffected.
type StudentScope interface {
    VisibleStructureIDs(ctx context.Context, tenant string,
        auth *identity.AuthContext) ([]string, bool, error)
}
```

- `Service` gains a `studentScope StudentScope` field + `WithStudentScope`
  (copy `attendance/service.go:52-78` verbatim in shape).
- Wiring is one line in `cmd/server/main.go:84` — change
  `timetable.NewService(db.Pool())` to
  `timetable.NewService(db.Pool()).WithStudentScope(studentsSvc)`; `studentsSvc`
  already exists at `main.go:80`. This matches lines 85–86 and 94, where
  attendance, assessment and finance are wired the same way. No other wiring
  file changes (`timetable/module.go` `ModuleWithService` takes the service as
  built; tests inject their own).
- **Fail-closed when unwired:** if `s.studentScope == nil` and the caller is
  own-scoped, treat the structure set as empty (see nothing). Copy
  `attendance/service.go:86-95`.

### The client-supplied `structure_id` is NEVER trusted

`fetchTimetable` already accepts an optional `structureId` and sends it as
the `structure_id` query param
(`Scratch-build/apps/mobile/lib/features/academics/academic_repository.dart:78-94`),
and the handler passes it straight to `ListSlots`
(`timetable/handlers.go:150-166`). The home health loader already calls
`fetchTimetable(structureId: student.structureId)` for a child
(`Scratch-build/apps/mobile/lib/features/home/child_health.dart:138-145`) —
that call is legitimate (the id comes from the server's own student record),
but the server cannot know that.

**Rule for own-scoped callers in `ListSlots`:** the server **intersects**.
Both conditions are applied to the same `WHERE` clause: the existing
`structure_id = $n` cond (when the param is present) **and** the new
`structure_id = ANY($n)` cond over the server-computed own structures. A
requested id outside the own set yields an **empty 200 list**, never data,
never a 403. This is the existing `ListStudents` precedent: it applies the
`structure_id` filter *and* the `id = ANY(...)` narrowing together
(`students/service.go:571-589`), so a parent filtering by a foreign
structure gets an empty list. The other filters (`staff_user_id`, `room`,
`day_of_week`) are unchanged — they can only narrow further *within* the own
structures and cannot widen anything, so they need no special handling.

## 4. Multi-structure parents

- **What they see:** the **union** of all their children's structures' slots.
  Two children in different sections (or a child in Grade 8-A and another in
  Grade 5-B) produce one list containing both structures' slots. The mobile
  page groups by day and sorts by start time
  (`timetable_page.dart:96-105`); it does not group or label by structure,
  and it does not need to — the slot payload carries `structure_id`, and a
  future per-child filter can use it client-side.
- **How `ListSlots` handles it:** **one query with an `IN` list**, not
  per-structure queries. The existing `conds`/`args` builder
  (`timetable/service.go:422-447`) gains one cond when the caller is
  own-scoped: `structure_id = ANY($n)` with the `[]string` from
  `VisibleStructureIDs`. The `ANY` idiom with a `[]string` arg against a uuid
  column is already proven by `ListStudents` (`students/service.go:587`).
  The list size is bounded by the number of linked children (single digits
  in practice); no batching or chunking is needed. The index
  `idx_timetable_slots_tenant_structure` on `(tenant_id, structure_id,
  day_of_week)` (`migrations/0006_timetable_attendance.up.sql:44-45`)
  serves the query.
- **Duplicates:** none possible — a slot belongs to exactly one structure
  (`timetable_slots.structure_id uuid NOT NULL`,
  `migrations/0006_timetable_attendance.up.sql:23`), and the `DISTINCT`
  structure list means the `ANY` set has no repeats.

## 5. Edge cases (decided)

| Case | Behaviour | Justification |
|---|---|---|
| Parent with **no linked children** | `ListSlots` → **200, empty list**, `total_items: 0`. `GetSlot` → 404 for any id. **Not a wall.** | Precedent: `ListStudents` short-circuits to an empty page when narrowed and the id set is empty (`students/service.go:575-577`); `visibleGuardianIDs` comment: "narrowed even when that set is empty: an own-scope caller with no linked profile sees nothing, never the whole tenant" (`guardians.go:252-257`). The mobile page renders its existing empty state (`timetable_page.dart:117-121`, "No timetable slots") — the same state a school with no slots shows. Returning a 403 here would re-create the wall for a legitimate user and would be indistinguishable from a permission bug. |
| Parent whose child has **no student row / no structure** | The child contributes nothing to the structure set (there is no row to read a `structure_id` from). If that is the parent's only child, the result is the empty-list case above. | `structure_id` is `NOT NULL` on the students row (§0.1), so "child with no structure" cannot occur for an existing row; the only real case is "no linked row yet" (e.g. admission not yet enrolled the child), which is the empty case. |
| Child **withdrawn / alumni** | Excluded by the `NOT IN ('withdrawn','alumni')` filter in `VisibleStructureIDs` (§3). The parent stops seeing that structure's slots. | The row's `structure_id` is stale after withdrawal (the row is never cleared). Including it would let a parent keep reading a class they no longer belong to. Promoted/transferred children stay included (their rows are current). |
| **Slot whose structure the parent is not entitled to** (`GetSlot`) | **404 `timetable.not_found`**, identical to a nonexistent slot. | §0.2: both single-record precedents return 404; a 403 would confirm the slot exists. The slot is loaded tenant-scoped via `slotByID` first (`service.go:390-404`), then `slot.StructureID` is checked against the own set; a miss returns the same 404 `slotByID` returns for a missing id, so the two cases are indistinguishable. |
| **Pagination / count under scoping** | `total_items` / `total_pages` count **only the scoped set**. The existing count query and list query share one `where` clause (`service.go:448-465`), so adding the `ANY` cond to `conds` scopes both automatically. A page beyond the scoped total returns empty `data` with the scoped totals preserved (`paginate`, `service.go:153-160`). No new pagination logic. | The count-then-list shape is already shared; scoping must not be applied to only one of them (a scoped list with an unscoped total would leak the size of the school's timetable and break the pager). |
| **Invalid `structure_id` param** (non-UUID) | Unchanged from today for all callers: `ListSlots` does not validate `structure_id` as a UUID (it is just an equality cond); whatever the database does with a non-UUID value today applies equally to own-scoped callers — the `ANY` cond cannot rescue a bad equality cond. No new validation is introduced. | Adding validation is out of scope. Note: `ListStudents` *does* validate it (`students/service.go:559-561`) — the build unit may align this, but must not change staff behaviour. |
| **Guardian link not yet `verified`** | The link **counts** (the child is visible). | `guardian_relationships.verified` defaults false (`migrations/0005_people.up.sql:121`) and `visibleStudentIDs` does **not** filter on it (`students/service.go:210-213`). Fix 2 inherits that semantics deliberately: adding a verified filter here would diverge from students/assessment/attendance and change what "linked" means in one place only. See §8 risk R3. |
| **Slot in a structure the parent's child left** (promoted/transferred) | Not visible: the child's row now points at the *new* structure, so the old structure drops out of the own set. | Follows from the row being the source of truth (§3 step 4). |

## 6. The Learning tab's other reads — audit

The Learning tab is `TimetablePage` plus its sibling routes (`attendance`,
`results`) under `/learning`
(`Scratch-build/apps/mobile/lib/core/navigation/app_router.dart:381,431-445`).
Audit of every `structure.read`-gated read against what the tab actually
calls:

| Read (academics `service.go`) | Used by the Learning tab? | Decision | User-visible consequence |
|---|---|---|---|
| `ListStructures` / `GetStructure` (lines 251, 371) | **No.** `TimetablePage` calls only `fetchTimetable()` with no args (`timetable_page.dart:47-52`). `fetchStructures()` is called by the **Home** child-health loader for the card subtitle (`child_health.dart:95-102`), by the admissions flow (`admission_page.dart:95`), and by staff pages (`attendance_marking_page.dart:83`) — none of which is the Learning tab. | **Leave walled in Fix 2.** | None in the Learning tab. On Home, a parent's child-card subtitle stays `null` (the loader's `try/catch` already swallows the 403 — `child_health.dart:94-104`) — the card shows no structure name, exactly as today. Scoping `ListStructures` the same way (an `id = ANY(...)` cond from the same `VisibleStructureIDs`) is a small, named follow-up (§7) if the lead wants the subtitle back; it touches the academics domain and is deliberately not smuggled into Fix 2. |
| `ListSubjects` / `GetSubject` (lines 479, 564) | **No.** Nothing in the Learning tab resolves a subject: `TimetablePage` renders only `startsAt–endsAt`, room and status (`timetable_page.dart:132-144`); `slot.subject_id` is never displayed. No mobile family code calls a subjects endpoint (grep: no `fetchSubjects` exists in `academic_repository.dart`). | **Leave walled.** | None. A future "show subject name on the slot" enhancement would need subject scoping first; it must not be built by granting `structure.read`. |
| `ListAssignments` (line 598) | **No.** Faculty assignments are staff data; no family UI calls it. (`fetchAssignments` in the mobile repo is the *transport* repository's method — `campus_repository.dart:447` — unrelated.) | **Leave walled.** | None. |
| `ListRoster` (line 748) | **No — and it is not `structure.read`-gated at all.** It takes `students.record.read` (which parents already hold) with **no own-scope narrowing**: any parent can pass any `structure_id` and read that structure's active roster (`service.go:748-797`). | **Leave as-is in Fix 2; flag as a separate finding (§8 R5).** The Learning tab never calls it (`fetchRoster` is used only by staff `attendance_marking_page.dart:151` and `marks_entry_page.dart:97`). Fix 2 must neither widen it nor silently fix it. | None in the Learning tab. The pre-existing roster exposure stays open until its own decision. |

**Net: the Learning tab needs no other `structure.read`-gated read.** Fix 2
changes the timetable domain (+ one published method on students) and
nothing else on the server.

## 7. What the mobile Learning tab shows after the fix, and what proves it

### User-visible behaviour (mobile; the page code needs only comment updates, no logic change)

- **Parent with children:** `GET /api/v1/timetable` returns 200 with the
  union of the children's structures' slots. `TimetablePage` renders the day
  chips and the day's slots as today (`timetable_page.dart:96-145`). The
  `?child=` deep link from Home (`dashboard_page.dart:278`,
  `home_models.dart:281`) is accepted by the route but ignored by the page —
  the page takes only `apiClient`
  (`app_router.dart:431-432`, `timetable_page.dart:21-24`) — so all children's
  slots show regardless of which child was tapped. That is the designed
  behaviour for Fix 2 (union, §4); a per-child filter is a follow-up, not a
  gap.
- **Parent with no linked children:** 200 empty list → the existing empty
  state "No timetable slots" (`timetable_page.dart:117-121`), **not** the
  403 wall ("Timetable is not available for your role",
  `timetable_page.dart:82-88`). The empty state copy is accurate for this
  case only by accident (it also says "No slots are scheduled for this
  institution yet"); the build unit may adjust the copy for the
  empty-because-no-children case, but must not invent a new state machine.
- **Student:** 200 with their own structure's slots; same rendering as a
  parent with one child.
- **Staff (unchanged):** teacher still reads tenant-wide via `structure.read`
  (Gap 3 behaviour, `timetable_gap3_test.go:18-64` — including the
  unfiltered-list-returns-everything case); admin/coordinator via manage.
  `TimetablePage` behaviour for staff is byte-identical.
- **Home child cards:** the "next slot" chip starts working for parents,
  because `child_health.dart:138-145` calls
  `fetchTimetable(structureId: student.structureId)` — a client-supplied id
  that is now inside the own set, so the intersection (§3) admits it. The
  card subtitle stays blank (structures still walled, §6). No Home code
  change is needed.
- **Web:** the web `TimetablePage` calls the same endpoint
  (`Scratch-build/apps/web/src/pages/Academics.tsx:35-47`) with no
  client-side permission gate in the page, so it benefits automatically —
  **except the nav**: `nav.ts:40` gates the Timetable nav item on
  `['academics.timetable.manage', 'academics.structure.read']`, and
  `apps/web/src/lib/permissions.ts` mirrors the presets (parent/student
  lists at lines ~124-133 hold no timetable permission; its line 8-9 comment
  documents the Gap 3 rule). The build unit must add
  `academics.timetable.read` to the parent/student mirrors and to the nav
  item's `perms`, or parents will be able to call the API but never see the
  nav entry. The OpenAPI `x-required-permission` on `GET /timetable` and
  `GET /timetable/slots/{id}` (currently `academics.structure.read`, e.g.
  `api/openapi/openapi.json:15660` for assignments — the timetable paths
  carry the same marker shape) must be updated to list the new permission.

### Tests that will prove it (named, not written — this unit writes no tests)

**Go** (real-DB tests, same harness as `timetable_gap3_test.go`; that env
currently seeds only admin/teacher per tenant and builds the service with
`NewService(db.Pool())` and no scope wired —
`Scratch-build/internal/domains/timetable/timetable_db_test.go:136-175` —
so the build unit must extend it; the parent-seeding pattern to copy is
`attendance_db_test.go:710-753`: parent + unlinked-parent users, guardian
row with `UserID: &parent.ID`, link to one child only):

New file `internal/domains/timetable/timetable_parent_scope_test.go`:

1. `TestParentListsOnlyOwnChildrenSlots` — two structures, slots in both
   plus a third structure's slots; parent linked to children in the first
   two; list returns exactly the first two structures' slots, `total_items`
   matches, no third-structure slot present.
2. `TestParentListIntersectsClientStructureFilter` — parent passes
   `?structure_id=` of their own child's structure → only those slots;
   passes a foreign structure's id → 200 with zero items (never 403, never
   data).
3. `TestParentListEmptyWhenNoChildren` — unlinked parent → 200, zero items,
   `total_items: 0`, `total_pages: 0`.
4. `TestParentGetOwnSlot` — 200 with the slot.
5. `TestParentGetForeignSlot404` — slot in a structure the parent has no
   child in → 404 `timetable.not_found`, identical body to a nonexistent id.
6. `TestStudentListsOwnStructureSlots` — student caller sees only their own
   structure's slots; a second structure's slots are absent.
7. `TestTeacherReadUnchanged` — teacher unfiltered list still returns every
   tenant slot (Gap 3 regression guard).
8. `TestParentWritesStillForbidden` — parent POST/PATCH/DELETE slot,
   POST conflicts, substitutions → 403 (all seven §2 methods).
9. `TestUnwiredScopeFailClosed` — service built without `WithStudentScope`:
   own-scoped caller sees nothing; staff read unaffected.

**Students domain:** unit/DB tests for the new `VisibleStructureIDs` in
`internal/domains/students/students_db_test.go` (near the existing
`visibleStudentIDs` coverage at line ~801): parent with two children in two
structures → both ids; student → own one; withdrawn child → excluded;
unlinked parent → `([], true)`; staff → `(nil, false)`.

**Identity:** extend the preset test that asserts preset contents (the terms
STOP recorded that `TestHasPermissionInstitutionPresets` asserts the student
does NOT hold `profile.read` — the build unit must add the new permission to
the parent/student preset assertions there, and confirm no other preset
assertion breaks).

**Mobile (widget tests, headless):** parent session with linked children →
Learning tab renders slots; parent with no children → empty state, no error
state; student session → own slots. Also update the two stale comments that
state the old permission reality: `timetable_page.dart:7-15` and
`academic_repository.dart:13-18` (both say the timetable read requires
manage, which the parent/student presets do not carry).

**Playwright (web, quiet machine):** parent login → Academics → Timetable
shows the children's slots; parent with no children → empty state; staff
regression (existing spec). The web nav change (§7) is a precondition for the
Playwright case to be reachable.

## 8. Risks, alternatives, and the STOP condition

### Risks (residual, accepted or flagged)

- **R1 — `staff_user_id` / `room` probing.** An own-scoped caller can filter
  by any `staff_user_id` or `room`, but only *within* their own structures —
  the `ANY` cond applies regardless of other filters. A parent can learn
  whether a given teacher has slots in their child's class. That is inside
  their own scope (the teacher teaches their child) and is accepted.
- **R2 — Slot payload carries opaque ids.** A slot returns `subject_id` and
  `staff_user_id` as bare UUIDs (`models.go:21-22`). Those ids are not
  resolvable by a parent (subjects/assignments stay walled, §6), so they
  leak nothing — but the build unit must not "helpfully" embed subject or
  teacher names into the slot response.
- **R3 — Unverified guardian links confer visibility.** Inherited from
  `visibleStudentIDs` (§5 table). If the product later decides an unverified
  link must not confer access, that change must land in `visibleStudentIDs`
  once and propagate to students/assessment/attendance/finance/timetable
  together — never as a Fix 2-only filter.
- **R4 — Mixed-role memberships read tenant-wide.** Inherited convention
  (§1). A user who is both parent and teacher reads the whole timetable.
  That is the existing `students.record.read` behaviour, not a Fix 2
  invention — but it is the one way the "parent" label does not imply
  scoping, and the lead should be aware of it.
- **R5 — Pre-existing roster exposure (adjacent, not caused by Fix 2).**
  `ListRoster` takes `students.record.read` with no own-scope narrowing
  (§6). Fix 2 does not touch it. Flagged here so the coordinator can open
  its own decision; Fix 2 must not be used as cover to widen or fix it.
- **R6 — The empty state copy.** "No timetable slots / No slots are
  scheduled for this institution yet" will now also be shown to a parent
  with no linked children, for whom the second sentence is misleading. Minor
  copy fix in the build unit; not a design risk.

### Deliberately left out

- Scoping `ListStructures`/`GetStructure` (Home subtitle) — named follow-up
  (§6). Scoping subjects/assignments — no UI need (§6). Per-child filtering
  in the Learning tab (the `?child=` param is ignored by the page) —
  follow-up; the union is the correct Fix 2 behaviour. Substitutions list
  for parents — stays manage-only (§2). Any change to `visibleStudentIDs`
  itself — shared by four domains; Fix 2 only *reads* it through the new
  method.

### Alternatives considered and rejected

- **Grant `structure.read` to parents** — killed (see header): exposes
  structures, subjects, assignments and the whole timetable. OFF the table.
- **`academics.timetable.own.read` (four-segment)** — rejected in §1: no
  four-segment permission exists; scoping already lives in the membership.
- **New endpoint (e.g. `GET /timetable/mine`)** — rejected: it would fork
  the contract for one caller type, duplicate pagination/filter logic, and
  leave the existing endpoint walled. The own-scope pattern in this codebase
  is always "same endpoint, server narrows" (`ListStudents`, assessment,
  attendance, finance).
- **Client-side scoping (app passes the child's `structure_id`, server
  trusts it)** — rejected: a client-supplied filter is untrusted by
  definition (ADR-011); the server must intersect it with its own set (§3).
  The home loader's `structureId` param is a hint, never proof.
- **Timetable reads students tables directly** — rejected: violates the
  module-boundary rule; the published-interface route (§3) already exists
  and is used by three domains.

### STOP condition — when Fix 2 must NOT land

Fix 2 **cannot be scoped safely, and must STOP (report, do not land), if
either of these is found during the build:**

1. **The mapping cannot be resolved through the published interface.** If
   `students.Service` cannot expose `VisibleStructureIDs` built on the
   existing `visibleStudentIDs` — e.g. the guardian linkage turns out not to
   resolve to student rows server-side for some caller class, or the only
   way to get structures is for timetable to query students tables directly
   — the design's core premise fails. Do not work around it with a direct
   table read or a client-supplied structure id.
2. **The new permission admits a caller the service cannot narrow.** If
   during the build the permission has to be granted to a preset or an
   explicit-permission assignment whose membership is *not* own-scoped
   (so `MembershipIsOwnScoped` is false and the caller would read
   tenant-wide), or if `requireAnyPermission` is shared with another
   handler that would silently gain the new read, the grant is broad, not
   scoped — stop and report, exactly as the terms program stopped on
   2026-12-09.

**Pre-build check for the build unit (5 minutes, before writing code):**
confirm in the fresh-DB test env that a parent user, a guardian row with
that user's id, a guardian_relationships link, and a student row with a
`structure_id` resolve through `visibleStudentIDs` to a non-empty set, and
that `VisibleStructureIDs` (as specified in §3) returns exactly that
child's structure. If that check fails, STOP and report — do not proceed to
the handlers.

## 9. Build contract (checklist for the build unit — no code in this doc)

- [ ] `identity/roles.go`: add `"academics.timetable.read"` to `parent` and
      `student` presets only.
- [ ] `students/service.go`: add exported `VisibleStructureIDs` (§3),
      built on `visibleStudentIDs`, with the `NOT IN ('withdrawn','alumni')`
      filter.
- [ ] `timetable/service.go`: add `StudentScope` interface + field +
      `WithStudentScope` (attendance shape); `GetSlot`/`ListSlots` accept
      the new permission; own-scoped narrowing via `structure_id = ANY($n)`
      in `ListSlots`, structure-membership check + 404 in `GetSlot`.
      No other method changes.
- [ ] `cmd/server/main.go:84`: wire `.WithStudentScope(studentsSvc)` on the
      timetable service.
- [ ] `api/openapi/openapi.json`: `x-required-permission` + descriptions on
      `GET /timetable` and `GET /timetable/slots/{id}`.
- [ ] `apps/web/src/lib/permissions.ts`: parent/student mirrors + line 8–9
      comment; `apps/web/src/components/nav.ts:40`: add the permission to
      the Timetable nav item.
- [ ] Mobile: correct the stale permission comments in
      `timetable_page.dart:7-15` and `academic_repository.dart:13-18`
      (optional copy tweak for the no-children empty state).
- [ ] Tests named in §7 (Go + students + identity preset + mobile widget +
      Playwright); Go suite re-verified on a fresh DB under both
      `TZ=Asia/Kolkata` and `TZ=UTC`; baselines from the pilot
      (Go 375/0/0, Flutter 456/4, explorations 121/121, web build green,
      Playwright 133/6/0) must not regress.
- [ ] Lead confirms the §0.2 deviation (GetSlot 404, not 403) before the
      build unit writes the `GetSlot` check.

## 10. Grounding — every load-bearing claim and where it was read

- Parent/student presets hold no `academics.*` — `identity/roles.go:96-97`.
- `MembershipIsOwnScoped` (parent/student only) — `identity/roles.go:154-172`.
- `PermissionsFor` explicit-permission override — `identity/roles.go:139-145`.
- `GetSlot`/`ListSlots` permission gate — `timetable/service.go:406-421`;
  `requireAnyPermission` — `service.go:132-151`; shared count/list `where` —
  `service.go:448-465`; `paginate` — `service.go:153-160`; `slotByID` 404 —
  `service.go:390-404`.
- Seven manage-only methods — `timetable/service.go:305,328,479,575,672,726,785`.
- `Student.StructureID`, students table `structure_id uuid NOT NULL` —
  `students/models.go:33`, `migrations/0005_people.up.sql:70`;
  `studentColumns` — `students/service.go:269`.
- Guardian chain queries — `students/service.go:195-213`;
  `visibleStudentIDs` contract + empty-set rule — `students/service.go:176-232`;
  `VisibleStudentIDs` published interface — `students/service.go:238-246`;
  `ListStudents` narrowing + empty short-circuit + `ANY` idiom —
  `students/service.go:566-590`; `GetStudent` 404 — `service.go:533-538`.
- `guardian_relationships` DDL (`verified` default false, unique pair) —
  `migrations/0005_people.up.sql:115-137`; guardian-by-user query —
  `students/guardians.go:263-264`; empty-set rule comment —
  `guardians.go:252-257`.
- Promote/transfer/withdraw status writes — `students/service.go:749-752,
  822-823, 885`.
- Attendance `StudentScope` precedent + fail-closed unwired —
  `attendance/service.go:52-95`; assessment/finance wiring —
  `assessment/service.go:60-70`, `cmd/server/main.go:85-86,94`; timetable
  wiring site + existing `studentsSvc` — `cmd/server/main.go:80,84`.
- Academics gates: structures 251/371, subjects 479/564, assignments 598,
  roster 748 (roster takes `students.record.read`, no narrowing) —
  `academics/service.go`.
- Timetable slot DDL + index — `migrations/0006_timetable_attendance.up.sql:21-45`.
- Mobile: `TimetablePage` only calls `fetchTimetable()` — `timetable_page.dart:47-52`;
  renders time/room/status only — `timetable_page.dart:132-144`;
  403 wall vs empty state — `timetable_page.dart:82-88,117-121`;
  `fetchTimetable(structureId:)` param — `academic_repository.dart:78-94`;
  home `fetchTimetable(structureId: student.structureId)` —
  `child_health.dart:138-145`; home `fetchStructures()` for subtitle —
  `child_health.dart:95-102`; Learning tab route ignores `?child=` —
  `app_router.dart:381,431-432`; deep links carry `?child=` —
  `dashboard_page.dart:278`, `home_models.dart:281`.
- Web: timetable page calls the endpoint — `apps/web/src/pages/Academics.tsx:35-47`;
  nav gate — `apps/web/src/components/nav.ts:40`; permission mirrors +
  Gap 3 comment — `apps/web/src/lib/permissions.ts:8-9,124-133` (parent/
  student lists).
- Gap 3 test harness + teacher expectations — `timetable_gap3_test.go:18-85`;
  timetable test env (admin/teacher only, no scope wired) —
  `timetable_db_test.go:136-175`; parent-seeding pattern to copy —
  `attendance_db_test.go:710-753`.
- Assessment single-record 404 — `assessment/service.go:1332-1335`.
- Attendance `SlotReader` is `GetSlot`, called only from manage-gated
  `CreateSession` — `attendance/service.go:38-40,304-308,325`.
- Fix 1 calendar-read proposal (not landed) — `TRACK.md:614,1852`,
  `docs/qa/PHASE6_GATE.md:569-570,592`.

## 11. UNVERIFIED claims (flagged on re-read, not asserted)

- **U1 — `TestHasPermissionInstitutionPresets` location/content.** The terms
  STOP (TRACK.md:1852) says this test asserts the student does NOT hold
  `profile.read`; this design did not re-read that test file, so the exact
  assertion text and the file it lives in are UNVERIFIED — the build unit
  must locate it before editing preset assertions. (The *existence* of a
  preset test is taken from TRACK.md, not from code read in this unit.)
- **U2 — OpenAPI marker text for the timetable paths.** The `x-required-permission`
  shape was verified on the assignments path (`api/openapi/openapi.json:15660`)
  and the pattern was assumed identical for `GET /timetable` and
  `GET /timetable/slots/{id}`; the exact lines for those two paths were not
  re-read. Build unit to confirm before editing.
- **U3 — pgx `[]string` arg against a uuid `ANY` parameter.** `ListStudents`
  passes a `[]string` to `id = ANY($n)` where `id` is uuid
  (`students/service.go:587`), so the idiom is proven for uuid columns in
  this codebase — but only for the `students.id` column, not for
  `timetable_slots.structure_id`. Risk is minimal; the Go tests in §7 will
  prove it or fail loudly.
- **U4 — Web `permissions.ts` parent/student list line numbers.** The parent
  list was read at lines ~124-133; the student list immediately follows and
  was not re-read line by line. Treat the cited range as approximate.
- **U5 — CLOSED during re-read.** Attendance's `SlotReader` *is* `GetSlot`
  (`attendance/service.go:38-40,325`), but its only call site is
  `CreateSession`, which requires `academics.timetable.manage`
  (`attendance/service.go:304-308`) — unreachable by own-scoped callers.
  A repo-wide grep found no other `ListSlots(`/`GetSlot(` callers outside
  the timetable package, its handlers, and that one call site. Recorded in
  §2 instead of asserted here.

## 12. STOP finding

**None.** The mapping resolves server-side through an existing published
interface pattern (`VisibleStudentIDs` → new `VisibleStructureIDs` on the
same service, consumed the same way attendance/assessment/finance already
consume it), the permission fits the existing naming convention, and every
handler the fix touches is identified. The design is buildable as specified,
subject to the lead confirming the §0.2 GetSlot-404 deviation and the §9
checklist. The STOP conditions in §8 are stated for the build unit to enforce.
