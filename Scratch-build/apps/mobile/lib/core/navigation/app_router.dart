import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../auth/auth_repository.dart';
import '../auth/auth_state.dart';
import '../auth/biometric_unlock.dart';
import '../models/finance_models.dart';
import '../network/api_client.dart';
import '../network/connectivity_monitor.dart';
import '../notifications/deep_links.dart';
import '../notifications/notification_service.dart';
import '../realtime/chat_socket.dart';
import '../storage/outbox.dart';
import '../storage/secure_credential_store.dart';
import '../../features/academics/attendance_page.dart';
import '../../features/academics/child_picker_page.dart';
import '../../features/academics/fees_page.dart';
import '../../features/academics/result_detail_page.dart';
import '../../features/academics/results_page.dart';
import '../../features/academics/student_detail_page.dart';
import '../../features/academics/timetable_page.dart';
import '../../features/auth/lock_screen.dart';
import '../../features/auth/login_page.dart';
import '../../features/auth/start_page.dart';
import '../../features/auth/role_picker_page.dart';
import '../../features/auth/tenant_select_page.dart';
import '../../features/campus/campus_page.dart';
import '../../features/campus/facilities_page.dart';
import '../../features/campus/hostel_page.dart';
import '../../features/campus/incidents_page.dart';
import '../../features/campus/library_page.dart';
import '../../features/campus/out_pass_page.dart';
import '../../features/campus/roll_call_page.dart';
import '../../features/campus/rooms_page.dart';
import '../../features/campus/route_detail_page.dart';
import '../../features/campus/transport_page.dart';
import '../../features/campus/trip_detail_page.dart';
import '../../features/flows/admission_page.dart';
import '../../features/flows/leave_page.dart';
import '../../features/flows/link_child_page.dart';
import '../../features/flows/onboarding_page.dart';
import '../../features/flows/out_pass_request_page.dart';
import '../../features/chat/conversations_page.dart';
import '../../features/chat/message_thread_page.dart';
import '../../features/finance/analytics_dashboard_page.dart';
import '../../features/finance/invoice_detail_page.dart';
import '../../features/finance/invoice_receipt_page.dart';
import '../../features/finance/receipt_detail_page.dart';
import '../../features/home/dashboard_page.dart';
import '../../features/home/home_shell.dart';
import '../../features/home/upload_document_page.dart';
import '../../features/notifications/inbox_page.dart';
import '../../features/settings/profile_page.dart';
import '../../features/staff/approvals_page.dart';
import '../../features/staff/attendance_marking_page.dart';
import '../../features/staff/marks_entry_page.dart';
import '../../features/staff/staff_dashboard_page.dart';
import '../../theme/theme_mode.dart';
import 'app_role.dart';
import 'navigation_scope.dart';

/// Everything the router and the shell need to build a page.
/// Owned by main(); the router never creates services of its own.
class AppRouterDeps {
  const AppRouterDeps({
    required this.auth,
    required this.authRepository,
    required this.apiClient,
    required this.credentialStore,
    required this.connectivity,
    required this.outbox,
    required this.biometric,
    required this.socket,
    required this.scope,
    this.notificationService,
    this.themeModeController,
  });

  final AuthController auth;
  final AuthRepository authRepository;
  final ApiClient apiClient;
  final SecureCredentialStore credentialStore;
  final ConnectivityMonitor connectivity;
  final Outbox outbox;
  final BiometricUnlock biometric;
  final ChatSocket socket;
  final NavigationScope scope;
  final NotificationService? notificationService;

  /// The app-wide theme controller. Null until main passes the
  /// SchoolApp controller in: ProfilePage only renders the theme
  /// selector when this is present.
  final ThemeModeController? themeModeController;
}

/// The one route table (brief section 4.4). Every screen, deep
/// link, and push notification resolves through it; there is no
/// second navigation mechanism left in the app.
///
/// Branch roots are the per-role tabs (StatefulShellRoute). Detail
/// routes nest under their tab's path but open on the root navigator,
/// so each covers the shell and back returns to its tab.
///
/// Wiring (U5): every Home tile destination resolves here, and
/// every gap the old table marked GAP now has a real screen. The
/// reconciled table is recorded in the wiring report; the tile
/// destinations in home_models.dart are the other half of it.
GoRouter buildAppRouter(
  AppRouterDeps deps, {
  AppRole? role,
  String initialLocation = '/',
}) {
  final effectiveRole = role ?? deps.scope.effectiveRole(deps.auth.me);
  final tabs = tabsForRole(effectiveRole);
  String? lockedReturnTo;

  /// The last child-carrying location the redirect adopted. A deep
  /// link or typed URL wins once, when it first arrives; after
  /// that the scope wins, so a child switch rewrites the same URL
  /// instead of the redirect re-adopting the stale child forever.
  String? lastChildLocation;

  String? redirect(BuildContext context, GoRouterState state) {
    final uri = state.uri;
    final path = uri.path;
    final auth = deps.auth;
    final isLocked =
        auth.status == AuthStatus.locked ||
        (auth.status == AuthStatus.failure &&
            auth.previousStatus == AuthStatus.locked);
    if (isLocked) {
      if (path != '/lock') {
        lockedReturnTo = uri.toString();
        return '/lock';
      }
      return null;
    }
    if (!auth.isAuthenticated) {
      if (auth.status == AuthStatus.needsTenant) {
        return path == '/tenant' ? null : '/tenant';
      }
      if (path == '/login' || path == '/biometric-opt-in') return null;
      return '/login';
    }
    if (path == '/lock') {
      final backTo = lockedReturnTo;
      lockedReturnTo = null;
      return backTo == null || backTo == '/lock' ? '/home' : backTo;
    }
    if (path == '/') return '/home';
    if (path == '/login' || path == '/biometric-opt-in') return '/home';
    if (isChildScoped(path)) {
      final childInUrl = uri.queryParameters['child'];
      final scopedChild = deps.scope.selectedChildId;
      if (childInUrl != null && childInUrl.isNotEmpty) {
        final key = '$path?child=$childInUrl';
        if (childInUrl != scopedChild) {
          if (key != lastChildLocation) {
            deps.scope.adoptChild(childInUrl);
            lastChildLocation = key;
            return null;
          }
          if (scopedChild != null && scopedChild.isNotEmpty) {
            final query = Map<String, String>.from(uri.queryParameters)
              ..['child'] = scopedChild;
            return Uri(path: path, queryParameters: query).toString();
          }
          return null;
        }
        lastChildLocation = key;
        return null;
      }
      if (scopedChild != null && scopedChild.isNotEmpty) {
        final query = Map<String, String>.from(uri.queryParameters)
          ..['child'] = scopedChild;
        return Uri(path: path, queryParameters: query).toString();
      }
    }
    return null;
  }

  // Details cover the whole screen: no nav pill, one app bar, and a
  // full-width push and swipe-back.
  final root = GlobalKey<NavigatorState>();

  return GoRouter(
    navigatorKey: root,
    initialLocation: initialLocation,
    refreshListenable: Listenable.merge([deps.auth, deps.scope]),
    redirect: redirect,
    errorBuilder: (context, state) => Scaffold(
      appBar: AppBar(title: const Text('Page not found')),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text('No page for ${state.uri}.'),
              const SizedBox(height: 16),
              FilledButton(
                onPressed: () => context.go('/home'),
                child: const Text('Go home'),
              ),
            ],
          ),
        ),
      ),
    ),
    routes: [
      GoRoute(path: '/', builder: (context, state) => const StartPage()),
      GoRoute(
        path: '/login',
        builder: (context, state) => LoginPage(
          auth: deps.auth,
          biometric: deps.biometric,
          onBiometricEnrolled: () =>
              deps.credentialStore.writeBiometricEnabled(true),
        ),
      ),
      // GAP (U5): no dedicated biometric opt-in screen exists. The
      // opt-in dialog lives in LoginPage after a password login, so
      // this route shows the login flow that offers it.
      GoRoute(
        path: '/biometric-opt-in',
        builder: (context, state) => LoginPage(
          auth: deps.auth,
          biometric: deps.biometric,
          onBiometricEnrolled: () =>
              deps.credentialStore.writeBiometricEnabled(true),
        ),
      ),
      GoRoute(
        path: '/tenant',
        builder: (context, state) => TenantSelectPage(auth: deps.auth),
      ),
      GoRoute(
        path: '/lock',
        builder: (context, state) => LockScreen(
          auth: deps.auth,
          biometric: deps.biometric,
          store: deps.credentialStore,
        ),
      ),
      GoRoute(
        path: '/role',
        builder: (context, state) =>
            RolePickerPage(auth: deps.auth, scope: deps.scope),
      ),
      GoRoute(
        path: '/child',
        builder: (context, state) =>
            ChildPickerPage(apiClient: deps.apiClient, scope: deps.scope),
      ),
      GoRoute(path: '/profile', redirect: (context, state) => '/me'),
      GoRoute(
        path: '/students/:studentId',
        pageBuilder: _push(
          (context, state) => StudentDetailPage(
            apiClient: deps.apiClient,
            studentId: state.pathParameters['studentId']!,
          ),
        ),
      ),
      GoRoute(
        path: '/upload-document',
        pageBuilder: _push((context, state) => const UploadDocumentPage()),
      ),
      // Stepper flows (CHANGES.md §3.2, ref 2). Top-level routes
      // outside the shell, like /upload-document: they are reached
      // from quick actions and empty states, not tabs.
      GoRoute(
        path: '/onboarding',
        pageBuilder: _push(
          (context, state) =>
              OnboardingPage(apiClient: deps.apiClient, auth: deps.auth),
        ),
      ),
      GoRoute(
        path: '/link-child',
        pageBuilder: _push(
          (context, state) => LinkChildPage(apiClient: deps.apiClient),
        ),
      ),
      GoRoute(
        path: '/admissions/new',
        pageBuilder: _push(
          (context, state) => AdmissionPage(apiClient: deps.apiClient),
        ),
      ),
      GoRoute(
        path: '/out-pass/new',
        pageBuilder: _push(
          (context, state) => OutPassRequestPage(apiClient: deps.apiClient),
        ),
      ),
      GoRoute(
        path: '/leave/apply',
        pageBuilder: _push(
          (context, state) => LeavePage(apiClient: deps.apiClient),
        ),
      ),
      GoRoute(
        path: '/campus',
        pageBuilder: _push(
          (context, state) =>
              _titled(CampusPage(apiClient: deps.apiClient), 'Campus services'),
        ),
      ),
      GoRoute(
        path: '/my-timetable',
        pageBuilder: _push(
          (context, state) => _titled(
            TimetablePage(
              apiClient: deps.apiClient,
              staffUserId: deps.auth.me?.user.id ?? '',
            ),
            'My timetable',
          ),
        ),
      ),
      GoRoute(
        path: '/enter-marks',
        pageBuilder: _push(
          (context, state) => MarksEntryPage(
            apiClient: deps.apiClient,
            staffUserId: deps.auth.me?.user.id,
          ),
        ),
      ),
      GoRoute(
        path: '/campus/library',
        pageBuilder: _push(
          (context, state) => _titled(
            LibraryPage(
              apiClient: deps.apiClient,
              initialChildId: deps.scope.selectedChildId,
            ),
            'Library',
          ),
        ),
      ),
      GoRoute(
        path: '/campus/transport',
        pageBuilder: _push(
          (context, state) => _titled(
            TransportPage(
              apiClient: deps.apiClient,
              initialChildId: deps.scope.selectedChildId,
            ),
            'Transport',
          ),
        ),
      ),
      GoRoute(
        path: '/campus/transport/trips/:tripId',
        pageBuilder: _push(
          (context, state) => TripDetailPage(
            apiClient: deps.apiClient,
            tripId: state.pathParameters['tripId']!,
          ),
        ),
      ),
      GoRoute(
        path: '/campus/hostel',
        pageBuilder: _push(
          (context, state) => _titled(
            HostelPage(
              apiClient: deps.apiClient,
              initialChildId: deps.scope.selectedChildId,
            ),
            'Hostel',
          ),
        ),
      ),
      GoRoute(
        path: '/campus/facilities',
        pageBuilder: _push(
          (context, state) =>
              _titled(FacilitiesPage(apiClient: deps.apiClient), 'Facilities'),
        ),
      ),
      StatefulShellRoute.indexedStack(
        builder: (context, state, navigationShell) => HomeShell(
          navigationShell: navigationShell,
          deps: deps,
          scope: deps.scope,
          role: effectiveRole,
          tabs: tabs,
        ),
        branches: [
          for (final tab in tabs)
            StatefulShellBranch(
              routes: [_branchRoute(tab, deps, effectiveRole, root)],
            ),
        ],
      ),
      // Me is not a pill item (CHANGES.md §3.1): the top-right avatar
      // pushes it over the shell, so swipe-back returns to the tab.
      GoRoute(
        path: meTab.rootPath,
        pageBuilder: _push((_, _) => _tabPage(AppTab.me, deps, effectiveRole)),
        routes: _tabChildren(AppTab.me, deps, root),
      ),
    ],
  );
}

GoRoute _branchRoute(
  ShellTab tab,
  AppRouterDeps deps,
  AppRole role,
  GlobalKey<NavigatorState> root,
) {
  return GoRoute(
    path: tab.rootPath,
    builder: (context, state) => _tabPage(tab.tab, deps, role),
    routes: _tabChildren(tab.tab, deps, root),
  );
}

Widget _tabPage(AppTab tab, AppRouterDeps deps, AppRole role) {
  return switch (tab) {
    AppTab.home => _homePage(deps, role),
    AppTab.learning => _familyTimetable(deps),
    AppTab.fees => FeesPage(
      apiClient: deps.apiClient,
      initialChildId: deps.scope.selectedChildId,
      onSelectChild: deps.scope.selectChild,
    ),
    AppTab.messages => ConversationsPage(
      apiClient: deps.apiClient,
      outbox: deps.outbox,
      currentUserId: deps.auth.me?.user.id ?? '',
      socket: deps.socket,
    ),
    AppTab.me => ProfilePage(
      apiClient: deps.apiClient,
      auth: deps.auth,
      repository: deps.authRepository,
      biometric: deps.biometric,
      store: deps.credentialStore,
      themeMode: deps.themeModeController,
    ),
    AppTab.classes => AttendanceMarkingPage(
      apiClient: deps.apiClient,
      biometric: deps.biometric,
    ),
    AppTab.approvals => ApprovalsPage(
      apiClient: deps.apiClient,
      biometric: deps.biometric,
    ),
    AppTab.hostel => HostelPage(apiClient: deps.apiClient),
    AppTab.routes => TransportPage(apiClient: deps.apiClient),
    AppTab.incidents => IncidentsPage(apiClient: deps.apiClient),
  };
}

Widget _familyTimetable(AppRouterDeps deps) => TimetablePage(
  apiClient: deps.apiClient,
  initialChildId: deps.scope.selectedChildId,
  onSelectChild: deps.scope.selectChild,
);

Widget _homePage(AppRouterDeps deps, AppRole role) {
  if (role == AppRole.family) {
    return DashboardPage(
      apiClient: deps.apiClient,
      currentUserId: deps.auth.me?.user.id ?? '',
      initialChildId: deps.scope.selectedChildId,
      onSelectChild: deps.scope.selectChild,
      remindLateFees: isParent(deps.auth.me),
    );
  }
  return StaffDashboardPage(apiClient: deps.apiClient);
}

/// A page that slides in and swipes back. go_router 18 looks for the
/// `MaterialApp` of package:material_ui, does not find Flutter's, and
/// falls back to a page with no transition, so name Flutter's page here.
GoRouterPageBuilder _push(GoRouterWidgetBuilder build) =>
    (context, state) =>
        MaterialPage<void>(key: state.pageKey, child: build(context, state));

/// Detail routes. Every one names [root], so it covers the shell.
List<GoRoute> _tabChildren(
  AppTab tab,
  AppRouterDeps deps,
  GlobalKey<NavigatorState> root,
) {
  return switch (tab) {
    AppTab.learning => [
      GoRoute(
        parentNavigatorKey: root,
        path: 'attendance',
        pageBuilder: _push(
          (context, state) => _titled(
            AttendancePage(
              apiClient: deps.apiClient,
              initialChildId:
                  state.uri.queryParameters['child'] ??
                  deps.scope.selectedChildId,
            ),
            'Attendance',
          ),
        ),
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: 'timetable',
        pageBuilder: _push(
          (context, state) => _titled(_familyTimetable(deps), 'Timetable'),
        ),
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: 'results',
        pageBuilder: _push(
          (context, state) => _titled(
            ResultsPage(
              apiClient: deps.apiClient,
              initialChildId:
                  state.uri.queryParameters['child'] ??
                  deps.scope.selectedChildId,
            ),
            'Results',
          ),
        ),
        routes: [
          GoRoute(
            parentNavigatorKey: root,
            path: ':resultId',
            pageBuilder: _push(
              (context, state) => ResultDetailPage(
                apiClient: deps.apiClient,
                resultId: state.pathParameters['resultId']!,
                initialChildId:
                    state.uri.queryParameters['child'] ??
                    deps.scope.selectedChildId,
              ),
            ),
          ),
        ],
      ),
    ],
    AppTab.fees => [
      GoRoute(
        parentNavigatorKey: root,
        path: 'invoices/:invoiceId',
        pageBuilder: _push(
          (context, state) => InvoiceDetailPage(
            apiClient: deps.apiClient,
            invoice: _placeholderInvoice(state.pathParameters['invoiceId']!),
            receiptEmail: deps.auth.me?.user.email,
          ),
        ),
        routes: [
          GoRoute(
            parentNavigatorKey: root,
            path: 'receipt',
            pageBuilder: _push(
              (context, state) => InvoiceReceiptPage(
                apiClient: deps.apiClient,
                invoiceId: state.pathParameters['invoiceId']!,
              ),
            ),
          ),
        ],
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: 'receipts/:receiptId',
        pageBuilder: _push(
          (context, state) => ReceiptDetailPage(
            apiClient: deps.apiClient,
            receipt: _placeholderReceipt(state.pathParameters['receiptId']!),
          ),
        ),
      ),
    ],
    AppTab.messages => [
      GoRoute(
        parentNavigatorKey: root,
        path: 'alerts',
        pageBuilder: _push(
          (context, state) =>
              _titled(_inboxPage(deps, context, null), 'Alerts'),
        ),
        routes: [
          GoRoute(
            parentNavigatorKey: root,
            path: ':alertId',
            pageBuilder: _push(
              (context, state) => _titled(
                _inboxPage(deps, context, state.pathParameters['alertId']),
                'Alerts',
              ),
            ),
          ),
        ],
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: ':threadId',
        pageBuilder: _push(
          (context, state) => MessageThreadPage(
            apiClient: deps.apiClient,
            outbox: deps.outbox,
            currentUserId: deps.auth.me?.user.id ?? '',
            conversationId: state.pathParameters['threadId']!,
            socket: deps.socket,
          ),
        ),
      ),
    ],
    AppTab.me => [
      GoRoute(
        parentNavigatorKey: root,
        path: 'campus',
        pageBuilder: _push(
          (context, state) =>
              _titled(CampusPage(apiClient: deps.apiClient), 'Campus services'),
        ),
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: 'analytics',
        pageBuilder: _push(
          (context, state) => _titled(
            AnalyticsDashboardPage(apiClient: deps.apiClient),
            'Analytics',
          ),
        ),
      ),
    ],
    AppTab.classes => [
      GoRoute(
        parentNavigatorKey: root,
        path: ':classId/attendance',
        pageBuilder: _push(
          (context, state) => _titled(
            AttendanceMarkingPage(
              apiClient: deps.apiClient,
              biometric: deps.biometric,
              initialStructureId: state.pathParameters['classId'],
              initialPeriod: state.uri.queryParameters['period'],
              initialSlotId: state.uri.queryParameters['slot'],
              showTitle: false,
            ),
            'Mark attendance',
          ),
        ),
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: ':classId/marks',
        pageBuilder: _push(
          (context, state) => MarksEntryPage(
            apiClient: deps.apiClient,
            classId: state.pathParameters['classId']!,
            initialSubject: state.uri.queryParameters['subject'],
          ),
        ),
      ),
    ],
    AppTab.hostel => [
      GoRoute(
        parentNavigatorKey: root,
        path: 'rooms',
        pageBuilder: _push(
          (context, state) => RoomsPage(apiClient: deps.apiClient),
        ),
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: 'out-pass',
        pageBuilder: _push(
          (context, state) => OutPassPage(
            apiClient: deps.apiClient,
            initialStatus: state.uri.queryParameters['status'],
          ),
        ),
      ),
      GoRoute(
        parentNavigatorKey: root,
        path: 'roll-call',
        pageBuilder: _push(
          (context, state) => RollCallPage(apiClient: deps.apiClient),
        ),
      ),
    ],
    AppTab.routes => [
      GoRoute(
        parentNavigatorKey: root,
        path: ':routeId',
        pageBuilder: _push(
          (context, state) => RouteDetailPage(
            apiClient: deps.apiClient,
            routeId: state.pathParameters['routeId']!,
          ),
        ),
      ),
    ],
    _ => const [],
  };
}

InboxPage _inboxPage(
  AppRouterDeps deps,
  BuildContext context,
  String? initialNotificationId,
) {
  return InboxPage(
    apiClient: deps.apiClient,
    notificationService: deps.notificationService,
    biometric: deps.biometric,
    initialNotificationId: initialNotificationId,
    onOpenConversation: (conversationId) =>
        GoRouter.of(context).go('/messages/$conversationId'),
  );
}

bool isChildScoped(String path) {
  if (path == '/home') return true;
  const prefixes = ['/learning', '/fees', '/campus', '/hostel', '/routes'];
  return prefixes.any(path.startsWith);
}

Widget _titled(Widget page, String title) {
  return Scaffold(
    appBar: AppBar(title: Text(title)),
    body: page,
  );
}

/// The invoice detail page fetches the invoice by id on load, so a
/// deep link only needs a placeholder carrying the id and the
/// invoice number. The title shows the id until the fetch lands.
Invoice _placeholderInvoice(String id) {
  return Invoice(
    id: id,
    studentId: '',
    invoiceNumber: id,
    status: 'issued',
    total: const Money(0, 'INR'),
    paid: const Money(0, 'INR'),
    outstanding: const Money(0, 'INR'),
    currency: 'INR',
    dueDate: '',
    lines: const [],
    createdAt: DateTime.fromMillisecondsSinceEpoch(0),
  );
}

/// The receipt detail page fetches the receipt by id on load, so a
/// deep link only needs a placeholder carrying the id.
Receipt _placeholderReceipt(String id) {
  return Receipt(
    id: id,
    receiptNumber: id,
    paymentId: '',
    invoiceId: '',
    studentId: '',
    amount: const Money(0, 'INR'),
    issuedAt: DateTime.fromMillisecondsSinceEpoch(0),
  );
}

/// Translates a parsed notification deep link into the same route
/// table a typed URL or a push would use. Unknown links fall back
/// to the home tab instead of crashing.
String locationForDeepLink(DeepLink link) {
  return switch (link.kind) {
    DeepLinkKind.chat => '/messages',
    DeepLinkKind.conversation => '/messages/${link.id}',
    DeepLinkKind.notifications => '/messages/alerts',
    DeepLinkKind.notificationDetail => '/messages/alerts/${link.id}',
    DeepLinkKind.timetable => '/learning/timetable',
    DeepLinkKind.attendance => '/learning/attendance',
    DeepLinkKind.results => '/learning/results',
    DeepLinkKind.fees => '/fees',
    DeepLinkKind.invoiceDetail => '/fees/invoices/${link.id}',
    DeepLinkKind.profile => '/me',
    DeepLinkKind.home || DeepLinkKind.unknown => '/home',
  };
}
