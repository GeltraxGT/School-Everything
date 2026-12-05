# Reference Repositories

Source of truth for this document: inspection of the five repositories under
`all old-repos/` on 2026-12-06, plus the spec
(`master-project-prompt-education-platform-v2.md`, sections 0-3) and
`ARCHITECTURE.md`. These repositories are reference material for feature
discovery and workflow understanding only. Nothing in them is the source of
truth for the new platform. No implementation was copied. No credential file
was opened, read, or reproduced; where one exists, only its existence is
recorded below, and rotation is advised.

Method: directory listings, README files, route and model file names, route
mounts in `school-backend/server.js`, dashboard page trees, mobile screen
file names, service file names, and the `Jelly_Reports/` QA reports stored
inside `school-backend/`. Depth: `school-backend` and `school_app` were
inspected thoroughly (routes, models, controllers, screens, services).
`school-management`, `school_admin`, and `Logs_Analyzer` were inspected at
README, route, and page-tree level. Confidence levels in the feature matrix
reflect that split.

## 1. Inventory at a glance

| Repository | Size / files (per spec section 1) | Stack (observed) | Role in the old system |
|---|---|---|---|
| `Logs_Analyzer` | 26 files, ~1.2 MB | React 19 + Vite 8, react-router-dom v7, Axios, lucide-react, Vercel | SIEM-style log/audit dashboard for school IT admins. Three pages only. |
| `school-backend` | 347 files, ~73 MB | Node.js + Express + Mongoose (MongoDB), Socket.IO / ws, firebase-admin, node-appwrite, AWS SDK, Cloudinary, node-cron, xlsx, qrcode | The old API server. 60+ route files, 57 model files, 49 controller files. Serves the web dashboards and the mobile app. Also holds the QA reports (see section 6). |
| `school-management` | 233 files, ~9.8 MB | Next.js + TypeScript + Tailwind, Firebase web push, Recharts | Institution (school) admin dashboard: students, teachers, fees, marks, timetable, attendance, library, tickets, marketplace. |
| `school_admin` | 99 files, ~2.9 MB | Next.js + TypeScript + Tailwind | Platform (super-admin) console: school onboarding, school management, subscriptions, users, audit logs, system administration. |
| `school_app` | 178 files, ~250 MB | Expo / React Native + expo-router, Firebase + Appwrite, Socket.IO client, expo-notifications | Parent, student, and teacher mobile app (47 screens under `app/`). |

All five point at the same old backend. `school_admin/lib/api.ts` and
`school-management/lib/api.ts` both default to the same hosted backend
base URL (`school-backend-eysq.onrender.com/api`). The mobile app has its
own `config/api.ts` / `config/apiClient.ts`. There is no shared API client,
no shared contract, and no shared auth library across the three clients.

## 2. Logs_Analyzer

Purpose (per its README): a frontend analytics dashboard for monitoring
school security and audit logs in one place, for school IT admins. Status
in its README: in progress, 75 percent, dashboard UI complete and builds,
depends on an external logs API.

Observed surfaces:

- Routes in `src/App.jsx`: `/` (DashboardOverview), `/alerts`
  (SecurityAlerts), `/schools` (SchoolLogs). Sidebar navigation in
  `src/components/Sidebar.jsx`.
- API layer in `src/api.js`: paged log fetching with filters (event type,
  school, role, action, category) against `/api/audit` and
  `/api/audit/schools` on the old backend.
- Utility in `src/utils/logs.js`.

What it teaches the new platform (spec module L, layer 5, and module M):

- The log-analyzer UI shape the spec asks for already exists as a concept:
  filters, saved searches, correlation IDs, error grouping, time ranges,
  safe export. This repo implements filters and paged fetching only.
- Its README lists as missing: fallback/demo mode, real-time streaming,
  an alert-rules engine, CSV/PDF export, auth on the dashboard itself, and
  tests (no test files exist).

What not to carry over:

- Its README states the API is called without auth headers. That is the
  opposite of the new platform's rule (server-side authorization on every
  endpoint, spec section 3 M and `ARCHITECTURE.md` security baseline).
- It assumes a single `/api/audit` endpoint exists on the backend. The old
  backend does have `routes/auditRoutes.js` mounted at `/api/audit`, but
  there is no evidence of a shared audit event schema between the two.

Gaps for the new platform: no correlation-ID display, no saved searches,
no export, no alert rules, no multi-tenant scoping visible in the client.

Credential note: a credential file exists in this repository (environment
file). It was not opened. Advise rotation if it was ever shared or
committed to a shared remote.

## 3. school-backend (old API server)

The largest and most informative reference. Express + Mongoose, MongoDB
per school (see tenancy below), Socket.IO and `ws`, Firebase Admin for
push, Appwrite for messaging/notifications, AWS S3 and Cloudinary for
uploads, Google Drive for photo uploads, `node-cron` schedulers,
`xlsx` bulk import, QR codes, Gemini proxy for question-paper generation.

### 3.1 Route mounts (from `server.js`, in mount order)

Auth and identity: `/api/auth` (`authRoutes.js`), `/api/teachers`
(`teacherRoutes.js` + `teacherAuthRoutes.js`), `/faculties`
(`facultiesRoutes.js`, mobile compatibility), `/api/admin`
(`adminRoutes.js`), `/api/simpedu-admin` (`simpEduAdminRoutes.js`),
`/api/parent` (`parentRoutes.js`), `/api/student-public`
(`publicStudentRoutes.js`), `/api/teacher/students`
(`teacherStudentRoutes.js`), `/api/teachers-mgmt` (`newTeacherRoutes.js`).

Students and admissions: `/api/students` (`studentRoutes.js`),
`/api/admissions` (`admissionApplicationRoutes.js`),
`/api/teacher-applications` (`teacherApplicationRoutes.js`),
`/api/enrollment` (`enrollmentRoutes.js`), `/api/roll-numbers`
(`rollNumberRoutes.js`).

Academics: `/api/timetable` (`timetableRoutes.js`, plus a legacy
`timetable.js`), `/api/subjects` (`subjectRoutes.js`),
`/api/subject-assignments` (`subjectAssignmentRoutes.js`),
`/api/teacher-assignments` (`teacherAssignmentRoutes.js`),
`/api/class-teacher` (`classTeacherRoutes.js`), `/api/academic-records`
(`academicRecordRoutes.js`), `/api/tests` (`testRoutes.js`),
`/api/marks` (`marksManagementRoutes.js`), `/api/exam-schedule`
(`examScheduleRoutes.js`), `/api/exams/assigned` (inline placeholder in
`server.js`), `/api/question-paper` (`questionPaperRoutes.js`, Gemini
proxy), `/api/homework` (`homeworkRoutes.js`).

Attendance and calendar: `/api/attendance` (`attendanceRoutes.js`),
`/api/attendance-config` (`attendanceConfigRoutes.js`), `/api/calendar`
(`CalendarRoutes.js`), `/api/holidays` (`holidayRoutes.js`),
`/api/events` (`events.js`), `/api/school-events` (`schoolEventRoutes.js`),
`/api/activities` (`activityRoutes.js`).

Fees and finance: `/api/simple-fees` (`simpleFeeRoutes.js`),
`/api/fees` (`feesRedesignRoutes.js`), `/api/payments`
(`paymentRoutes.js`), `/api/new-payment` (`newPaymentRoutes.js`),
`/api/ledger` (`ledgerRoutes.js`), transport fee globals
(`transportFeeGlobalRoutes.js`, mounted under `/api`).

Communication and notifications: `/api/messages` (`messageRoutes.js`,
legacy), `/api/chat` (`enhancedChatRoutes.js` + `chatNotifyRoutes.js`),
`/api/announcements` (`announcementRoutes.js`, plus a duplicate
`announcements.js`), `/api/notifications` (`notificationRoutes.js`),
`/api/temporary-notifications` (`temporaryNotificationRoutes.js`),
`/api/test-notifications` (`testNotificationRoutes.js`),
`/api/push-token` (`pushTokenRoutes.js`), `/api/test-appwrite`
(`testAppwriteRoutes.js`), `/api` Appwrite webhooks
(`appwriteRoutes.js`), `/api/scheduler` (`schedulerRoutes.js`),
`/api/oneSignal` (`oneSignalRoutes.js`).

Support, files, and operations: `/api/tickets` (`ticketRoutes.js`),
`/api/library` (`libraryRoutes.js`), `/api/s3` (`s3Routes.js`),
`/api/audit` (`auditRoutes.js`), `/api/schools` (`schoolRoutes.js`),
photo uploads (`photoUploadRoutes.js`, `cloudinaryPhotoRoutes.js`,
`photoStorageRoutes.js`, `litterboxUploadRoutes.js`, `tempFileRoutes.js`),
`/api/diagnostics` (`diagnosticRoutes.js`), `/api/debug`
(`debugRoutes.js`), `/api/test-*` test routes.

Global middleware in `server.js`: CORS, an API rate limiter
(`apiLimiter`), `cookieParser`, JSON body parsing with a 50 MB limit,
`requestLogger`, `adminAccessLogger`, `securityMonitor`, static serving
of `/uploads`.

### 3.2 Models (57 files in `models/`)

Student domain: `studentModel.js`, `admissionApplication.js`,
`classSectionModel.js`, `AcademicRecord.js`, `attendance.js`,
`AttendanceConfig.js`, `Calendar.js`, `Holiday.js`, `Event.js`,
`SchoolEvent.js`, `Activity.js`, `Timetable.js`, `Subject.js`,
`SubjectTeacherAssignment.js`, `TeacherAssignment.js`,
`TeacherSubjects.js`, `ClassTeacherAssignment.js`, `teachers_assign.js`,
`ExamSchedule.js`, `Test.js`, `Result.js`, `MarksManagement.js`,
`homework.js`, `HomeworkSubmission.js`.

Staff: `teacherModel.js`, `teacherApplication.js`, `adminModel.js`,
`SimpEduAdmin.js`, `passwordResetRequestModel.js`, `RefreshToken.js`.

Fees (the most duplicated area, see `KNOWN_LEGACY_PROBLEMS.md`):
`Fee.js`, `feeManagementModel.js`, `feePaymentModel.js`,
`feeStructureModel.js`, `invoiceModel.js`, `newPaymentModel.js`,
`paymentModel.js`, `simplePaymentModel.js`, `simpleStudentFeeModel.js`,
`studentFeeModel.js`, `studentFeeProfileModel.js`, `LedgerEntry.js`,
`TransportFeeGlobal.js`, `transportConfigModel.js`.

Communication: `chatMessageModel.js`, `messageModel.js`,
`EnhancedMessage.js`, `GroupChat.js`, `groupModel.js`,
`Announcement.js`, `notificationModel.js`,
`temporaryNotificationModel.js`.

Other: `School.js`, `Book.js`, `LibraryTransaction.js`, `Ticket.js`,
`auditLogModel.js`.

### 3.3 Services and jobs (in `services/`, `middleware/`, `jobs/`)

Auth: `authMiddleware.js`, `adminAuth.js`, `schoolAuth.js`,
`simpEduAdminAuth.js`, `tokenService.js`, `rateLimiter.js`.
Notifications: `notificationService.js`, `pushNotificationService.js`,
`fcmService.js`, `appwriteNotificationService.js`,
`notificationCleanupJob.js`, `reminderService.js`, `reminderJob.js`,
`marksNotificationService.js`, `schedulerService.js`.
Files: `fileUploadService.js`, `s3Service.js`, `uploadMiddleware.js`,
`temporaryFileService.js`, `litterboxUploadService.js`.
Realtime: `websocketService.js`, `enhancedWebSocketService.js`.
Other: `emailService.js`, `invoiceGenerator.js`,
`rollNumberService.js`, `securityMonitor.js`, `requestLogger.js`,
`adminAccessLogger.js`, `validateBulkUpload.js`, `schoolDatabase.js`.

### 3.4 Tenancy model (observed, not endorsed)

`config/databaseManager.js` gives each school its own MongoDB database
(`school_<schoolUID>`, per the file's own comment) and
`getSchoolConnection(schoolUID)` throws when no school UID is supplied.
That is a database-per-school approach, not the new platform's model
(single PostgreSQL, tenant = institution, isolation at repository and
query boundaries plus row-level security as defense-in-depth, per
`ARCHITECTURE.md` rule 5). The old approach is recorded here as an
observed workflow only. It was not verified end to end, and no claim is
made that every route passes the school UID correctly.

### 3.5 What is absent from the old backend

No file or route name for hostel, warden, mess, out-pass, room, or bed
was found in any of the five repositories (word search for "hostel"
returns zero matches). No payroll or salary engine. No staff-leave
workflow. No college or university structure (no faculty, department,
programme, course, semester, or credit model; `facultiesRoutes.js` is a
mobile-compatibility route, not a higher-education domain). Transport
exists only as a fee configuration (`TransportFeeGlobal`,
`transportConfigModel.js`, a transport fee form in the dashboard); there
are no routes, stops, vehicles, or drivers. There is no multi-campus
model. There is no subscription or plan enforcement visible beyond the
platform admin UI.

### 3.6 Credential and upload notes

Credential files exist in this repository, including an environment file,
a Firebase service-account JSON file (present twice, at the repo root and
under `config/`), and a credentials-sharing text file. None was opened and
none of their contents is reproduced here. Advise rotation of every
credential that may have been exposed, and advise that the new platform
keep all secrets in environment or secret-manager storage only, never in
source control. The `uploads/` directory in the repo contains real user
uploads (spreadsheets and photos with timestamped file names). That is
recorded as a legacy problem, not reproduced.

## 4. school-management (institution dashboard)

Next.js + TypeScript + Tailwind. Dashboard page tree under
`app/dashboard/`: `academic/grades`, `activities`, `announcements`,
`attendance` (including `attendance/class-teachers` and
`attendance/config`), `events` (including `events/manage`), `fees`
(including `fees/ledger`), `library`, `login-devices`, `marketplace`,
`marketplace-inventory` (products, orders, settings),
`marketplace/cart`, `marketplace/orders`, `marks` (assignments,
exam-marks, exam-timetable, publish, detail), `payment` (fee-config,
history, invoices, students), `profile`, `students` (admissions,
id-cards, profiles, records), `teacher-marks`, `teachers`
(create-exam-paper, performance, profiles, recruitment), `test-marks`,
`tickets`, `timetable` (all, edit), `users`. Login at `app/login`.

Notable components: `student-bulk-import.tsx`,
`teacher-bulk-import.tsx`, `fee-collection-analytics.tsx`,
`enrollment-trends.tsx`, `quick-stats.tsx`, `id-card-designs.tsx`,
`timetable/BulkTimetableEditor.tsx`,
`timetable/TimetableSetupWizard.tsx`, `test-marks/test-marks-dashboard.tsx`,
`payment/fee-config/transport-config-form.tsx`, marketplace components
(product card, cart, orders, revenue chart), `web-push-init.tsx`,
`lib/firebase-web-push.ts`, `lib/tokenRefresh.ts`,
`lib/utils/api-cache.ts` (10-second TTL cache, request deduplication,
retry with backoff, pattern invalidation, per
`API_OPTIMIZATION_SUMMARY.md`).

Trackers: `API_OPTIMIZATION_SUMMARY.md` (API caching work) and
`TEST_MARKS_IMPLEMENTATION_TRACKER.md` (test-marks analytics, last
updated 2026-09-22). The tracker is the best-documented workflow in any
reference repo: it records that teacher-created tests use `Test` +
`Result` while formal published exams use `MarksManagement`, that absent
marks stay distinct from zero, that rankings use competition ranking for
ties, and that test-to-test deltas are percentage-point changes. It also
records that the backend has no test runner and no isolated test
database, and that the Appwrite project used by the notification cleanup
job was paused for inactivity.

What it teaches: the institution dashboard's full section list, the
marks-analytics workflow, bulk import, fee configuration, and the
marketplace (a school shop: products, cart, orders, inventory). The
marketplace is out of scope for the new platform's spec modules A-M and
is recorded as a candidate for rejection in the matrix.

## 5. school_admin (platform console)

Next.js + TypeScript + Tailwind. A single-page console (components, not
routes): `school-management.tsx`, `school-onboarding-modal.tsx`,
`school-details-modal.tsx`, `school-status-modal.tsx`,
`school-success-modal.tsx`, `edit-school-modal.tsx`,
`subscription-management.tsx`, `user-management.tsx`, `audit-logs.tsx`,
`password-requests.tsx`, `password-reveal-modal.tsx`,
`master-settings.tsx`, `system-administration.tsx`,
`dashboard-overview.tsx`, `login.tsx`, `auth-test.tsx`.
`lib/api.ts` points at the same hosted backend base URL as the
institution dashboard.

What it teaches: the platform-operator workflow the spec's module A and
module M require: school onboarding and status management, subscription
management, user management, audit-log review, master settings, system
administration. Notable for the new platform's threat model:
`password-requests.tsx` and `password-reveal-modal.tsx` are a workflow in
which platform operators can request and reveal passwords. That workflow
must not be carried over; the new platform hashes passwords (Argon2id)
and never reveals them.

## 6. school_app (mobile app)

Expo / React Native + expo-router, 47 screens under `app/`. Parent
screens: `parent-dashboard.tsx`, `parentdashboard2.tsx` (a second parent
dashboard, see legacy problems), `parent-fees.tsx` and
`parent-fees-new.tsx` (two fee screens), `parent-homework.tsx`,
`parent-marks.tsx`, `parent-invoices.tsx`, `parent-message.tsx`,
`parent-profile.tsx`, `parent-exam-timetable.tsx`. Student screens:
`student-attendance.tsx`, `student-homework.tsx`, `student-results.tsx`,
`student-test-results.tsx`, `student-profile.tsx`, `student-tickets.tsx`.
Teacher screens: `teacher-marks.tsx`, `teacher-profile.tsx`,
`teacher-search.tsx`, `teacher-exam-duty.tsx`, `enter-marks.tsx`,
`exam-fee-collection.tsx`, `homework-create.tsx`, `homework-students.tsx`,
`capture-photo.tsx`, `apply-teacher.tsx`. Shared screens: `login.tsx`,
`dashboard.tsx`, `attendance.tsx`, `homework.tsx`, `results.tsx`,
`announcements.tsx`, `notifications.tsx`, `events.tsx`, `activities.tsx`,
`calendar.tsx`, `all-timetable.tsx`, `create-ticket.tsx`,
`change-password.tsx`, `profile.tsx`, `student-profile.tsx`,
`appwrite-chat.tsx`, `enhanced-chat.tsx`. Also present:
`homework-old-backup.tsx` (a backup screen file shipped in the app).

Services in `services/`: `messagingService.ts`,
`appwriteMessagingService.ts`, `appwriteNotificationService.ts`,
`appwritePushNotificationService.ts`, `firebaseMessagingService.ts`,
`fcmNotificationService.ts`, `notificationService.ts`,
`websocketService.ts` (an `EnhancedWebSocketService` with a message
queue and reconnect), `whatsappChatService.ts` (plus a `.backup` copy),
`feesService.ts`, `marks.ts`, `studentAcademicService.ts`,
`attendanceModeService.ts`, `PermissionService.ts`. Contexts:
`DarkModeContext`, `ThemeContext`, `PermissionSyncContext`,
`UpdateContext`. Config: `api.ts`, `apiClient.ts`, `appwrite.config.ts`,
`firebase.config.ts`, `google.config.ts` / `google.config.js`, and
`config/routes/index.ts`.

Observed workflows: role-based dashboards (parent, student, teacher),
marks entry, homework creation and submission, fee viewing and payment,
exam-duty and exam-fee collection, photo capture (teacher photo upload),
tickets, announcements, events, calendar, and three parallel chat
implementations (Appwrite chat, enhanced chat over WebSocket, WhatsApp
chat service). Push uses both Firebase messaging and Appwrite push.
`API_CALL_AUDIT_PARENT_TEACHER.md` records an earlier audit of parent
and teacher API calls.

Credential note: credential files exist in this repository, including an
environment file, a Firebase service-account JSON file, and a Google
services JSON file. None was opened. Advise rotation if exposed, and
advise keeping all such credentials out of the mobile app and source
control in the new platform (spec section 3 H).

## 7. Jelly_Reports QA reports (stored inside school-backend)

`school-backend/Jelly_Reports/` holds a QA run dated 2026-12-02. Its own
README states the target was the new clean backend `school_BAckend`
(Express, port 5001, in-memory seed), not the old 347-file
`school-backend` repo: 33 of 33 endpoints tested live, about 1,830 HTTP
calls, 42 findings (3 critical, 8 high, 11 medium, 12 low, 8 info).
Verdict in `FINAL_REPORT.md`: solid local demo, not safe beyond
localhost. The full finding list is summarized in
`KNOWN_LEGACY_PROBLEMS.md`; it is not repeated here. Two points matter
for this inventory:

- The reports are evidence about a clean-room scaffold, not about the old
  backend's MongoDB code. Do not attribute QA-001 to QA-042 to the old
  `school-backend` routes. The old backend's own security posture was not
  QA-tested in that run.
- The reports are still the best available evidence for which failure
  modes this product family has already produced (demo-mode auth, public
  default secrets, no ownership checks, disconnected fee ledgers, fake
  success responses, `Date.now()` IDs, static derived views). The new
  platform's design must be checked against each of them, which is why
  they are carried into `KNOWN_LEGACY_PROBLEMS.md`.

## 8. Cross-repo map

| Spec module | Strongest reference evidence | Weakest or absent |
|---|---|---|
| A Platform / institution admin | `school_admin` components; `school-backend` `/api/schools`, `/api/admin`, `/api/simpedu-admin` | No multi-campus, no module enablement, no config audit history |
| B Admissions / student lifecycle | `school-backend` admissions, enrollment, roll numbers; `school-management` students/admissions, id-cards; `school_app` student profiles | No duplicate detection, no consent or retention workflow, no alumni handling |
| C Academics / timetable | Timetable routes, wizard, bulk editor; subjects and assignments | No conflict detection evidence, no substitution, no higher-education structure |
| D Assessments / results | MarksManagement + Test/Result dual system; test-marks analytics | Two parallel marks systems that disagree; no moderation or correction history |
| E Attendance / leave | Attendance routes and config; class-teacher attendance pages | No staff leave, no hostel attendance, no QR or device capture evidence |
| F Fees / finance | Four fee systems; ledger; invoices; receipts | Four disconnected views of one payment; no gateway adapter, no reconciliation |
| G Communication | Three chat implementations; announcements; groups | No moderation, retention, edit/delete audit, or idempotency evidence |
| H Notifications | FCM, OneSignal, Appwrite push, reminders, scheduler | Token cleanup job exists but its Appwrite project was paused; no preference or quiet-hours model |
| I Hostel | Nothing observed in any repo | Entire module absent |
| J Library / transport / facilities | Library routes and page; transport fee config only | No circulation detail, no routes/stops/vehicles, no facilities booking |
| K HR / staff admin | Teacher profiles, recruitment, applications | No staff attendance, leave, documents, or payroll |
| L Analytics / reports | Test-marks analytics; Logs_Analyzer; fee analytics | No institution analytics layer, no audit-trail UI beyond logs |
| M Admin / support | `school_admin`; audit routes; diagnostics | No outbox or job inspection, no feature flags, no backup status |

## 9. Method limits

- File names, route names, and README claims were treated as evidence of
  a feature existing, not of it working. The old backend was not run.
- Where two files claim the same feature (fees, chat, announcements,
  parent dashboard, parent fees), both are recorded and the duplication
  itself is the finding.
- The old backend's `scripts/` directory is full of one-off fix and
  migration scripts (`fix-duplicate-usernames.js`,
  `fixStudentFeesWithLatestStructure.js`, `migrateToMultiTenant.js`,
  `mark-all-fees-as-paid.js`, and others). Their names alone show a
  history of data repair done by hand; their contents were not needed
  for this inventory.
- The `uploads/` directory contains real user files. No file was opened.
