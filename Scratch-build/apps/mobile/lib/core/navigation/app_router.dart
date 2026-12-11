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
import '../../features/finance/pay_page.dart';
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
/// Branch roots are the per-role tabs. Detail routes nest under
/// their tab's branch so each tab keeps its own back stack
/// (StatefulShellRoute). Full-screen campus routes sit outside the
/// shell because they are reached from Home tiles and Me, not tabs.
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
    if (_isChildScoped(path)) {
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

  return GoRouter(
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
      GoRoute(
        path: '/',
        builder: (context, state) => const _SplashPage(),
      ),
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
        builder: (context, state) => ChildPickerPage(
          apiClient: deps.apiClient,
          scope: deps.scope,
        ),
      ),
      GoRoute(
        path: '/profile',
        redirect: (context, state) => '/me',
      ),
      GoRoute(
        path: '/students/:studentId',
        builder: (context, state) => StudentDetailPage(
          apiClient: deps.apiClient,
          studentId: state.pathParameters['studentId']!,
        ),
      ),
      GoRoute(
        path: '/upload-document',
        builder: (context, state) => const UploadDocumentPage(),
      ),
      // Stepper flows (CHANGES.md §3.2, ref 2). Top-level routes
      // outside the shell, like /upload-document: they are reached
      // from quick actions and empty states, not tabs.
      GoRoute(
        path: '/onboarding',
        builder: (context, state) => OnboardingPage(
          apiClient: deps.apiClient,
          auth: deps.auth,
        ),
      ),
      GoRoute(
        path: '/link-child',
        builder: (context, state) =>
            LinkChildPage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: '/admissions/new',
        builder: (context, state) =>
            AdmissionPage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: '/out-pass/new',
        builder: (context, state) =>
            OutPassRequestPage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: '/leave/apply',
        builder: (context, state) => LeavePage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: '/campus',
        builder: (context, state) => _titled(
          CampusPage(apiClient: deps.apiClient),
          'Campus services',
        ),
      ),
      GoRoute(
        path: '/campus/library',
        builder: (context, state) => _titled(
          LibraryPage(apiClient: deps.apiClient),
          'Library',
        ),
      ),
      GoRoute(
        path: '/campus/transport',
        builder: (context, state) => _titled(
          TransportPage(apiClient: deps.apiClient),
          'Transport',
        ),
      ),
      GoRoute(
        path: '/campus/transport/trips/:tripId',
        builder: (context, state) => TripDetailPage(
          apiClient: deps.apiClient,
          tripId: state.pathParameters['tripId']!,
        ),
      ),
      GoRoute(
        path: '/campus/hostel',
        builder: (context, state) => _titled(
          HostelPage(apiClient: deps.apiClient),
          'Hostel',
        ),
      ),
      GoRoute(
        path: '/campus/facilities',
        builder: (context, state) => _titled(
          FacilitiesPage(apiClient: deps.apiClient),
          'Facilities',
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
              routes: [_branchRoute(tab, deps, effectiveRole)],
            ),
          // Me is not a pill item (CHANGES.md §3.1): it opens
          // from the top-right avatar. It stays a shell branch
          // so `/me`, `/me/campus`, and `/me/analytics` keep
          // their own back stack and the shell's detail handling.
          // The pill never renders while this branch is active:
          // HomeShell short-circuits on isDetailWithOwnScaffold.
          StatefulShellBranch(
            routes: [_branchRoute(meTab, deps, effectiveRole)],
          ),
        ],
      ),
    ],
  );
}

GoRoute _branchRoute(ShellTab tab, AppRouterDeps deps, AppRole role) {
  return GoRoute(
    path: tab.rootPath,
    builder: (context, state) => _tabPage(tab.tab, deps, role),
    routes: _tabChildren(tab.tab, deps),
  );
}

Widget _tabPage(AppTab tab, AppRouterDeps deps, AppRole role) {
  return switch (tab) {
    AppTab.home => _homePage(deps, role),
    AppTab.learning => TimetablePage(apiClient: deps.apiClient),
    AppTab.fees => FeesPage(apiClient: deps.apiClient),
    AppTab.messages => ConversationsPage(
      apiClient: deps.apiClient,
      outbox: deps.outbox,
      currentUserId: deps.auth.me?.user.id ?? '',
      socket: deps.socket,
    ),
    AppTab.me => ProfilePage(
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

Widget _homePage(AppRouterDeps deps, AppRole role) {
  if (role == AppRole.family) {
    return DashboardPage(
      apiClient: deps.apiClient,
      currentUserId: deps.auth.me?.user.id ?? '',
      initialChildId: deps.scope.selectedChildId,
      onSelectChild: deps.scope.selectChild,
    );
  }
  return StaffDashboardPage(apiClient: deps.apiClient);
}

List<GoRoute> _tabChildren(AppTab tab, AppRouterDeps deps) {
  return switch (tab) {
    AppTab.learning => [
      GoRoute(
        path: 'attendance',
        builder: (context, state) =>
            AttendancePage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: 'timetable',
        builder: (context, state) => TimetablePage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: 'results',
        builder: (context, state) => ResultsPage(apiClient: deps.apiClient),
        routes: [
          GoRoute(
            path: ':resultId',
            builder: (context, state) => ResultDetailPage(
              apiClient: deps.apiClient,
              resultId: state.pathParameters['resultId']!,
              initialChildId:
                  state.uri.queryParameters['child'] ??
                  deps.scope.selectedChildId,
            ),
          ),
        ],
      ),
    ],
    AppTab.fees => [
      GoRoute(
        path: 'invoices/:invoiceId',
        builder: (context, state) => InvoiceDetailPage(
          apiClient: deps.apiClient,
          invoice: _placeholderInvoice(state.pathParameters['invoiceId']!),
          receiptEmail: deps.auth.me?.user.email,
        ),
        routes: [
          GoRoute(
            path: 'pay',
            builder: (context, state) {
              final method = state.uri.queryParameters['method'];
              final amountMinor = int.tryParse(
                state.uri.queryParameters['amount_minor'] ?? '',
              );
              return PayPage(
                apiClient: deps.apiClient,
                invoiceId: state.pathParameters['invoiceId']!,
                initialMethod: method,
                initialAmount: amountMinor == null
                    ? null
                    : Money(amountMinor, 'INR'),
              );
            },
          ),
          GoRoute(
            path: 'receipt',
            builder: (context, state) => InvoiceReceiptPage(
              apiClient: deps.apiClient,
              invoiceId: state.pathParameters['invoiceId']!,
            ),
          ),
        ],
      ),
      GoRoute(
        path: 'receipts/:receiptId',
        builder: (context, state) => ReceiptDetailPage(
          apiClient: deps.apiClient,
          receipt: _placeholderReceipt(state.pathParameters['receiptId']!),
        ),
      ),
    ],
    AppTab.messages => [
      GoRoute(
        path: 'alerts',
        builder: (context, state) => _inboxPage(deps, context, null),
        routes: [
          GoRoute(
            path: ':alertId',
            builder: (context, state) => _inboxPage(
              deps,
              context,
              state.pathParameters['alertId'],
            ),
          ),
        ],
      ),
      GoRoute(
        path: ':threadId',
        builder: (context, state) => MessageThreadPage(
          apiClient: deps.apiClient,
          outbox: deps.outbox,
          currentUserId: deps.auth.me?.user.id ?? '',
          conversationId: state.pathParameters['threadId']!,
          socket: deps.socket,
        ),
      ),
    ],
    AppTab.me => [
      GoRoute(
        path: 'campus',
        builder: (context, state) => CampusPage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: 'analytics',
        builder: (context, state) =>
            AnalyticsDashboardPage(apiClient: deps.apiClient),
      ),
    ],
    AppTab.classes => [
      GoRoute(
        path: ':classId/attendance',
        builder: (context, state) => AttendanceMarkingPage(
          apiClient: deps.apiClient,
          biometric: deps.biometric,
          initialStructureId: state.pathParameters['classId'],
          initialPeriod: state.uri.queryParameters['period'],
          initialSlotId: state.uri.queryParameters['slot'],
          showTitle: false,
        ),
      ),
      GoRoute(
        path: ':classId/marks',
        builder: (context, state) => MarksEntryPage(
          apiClient: deps.apiClient,
          classId: state.pathParameters['classId']!,
          initialSubject: state.uri.queryParameters['subject'],
        ),
      ),
    ],
    AppTab.hostel => [
      GoRoute(
        path: 'rooms',
        builder: (context, state) => RoomsPage(apiClient: deps.apiClient),
      ),
      GoRoute(
        path: 'out-pass',
        builder: (context, state) => OutPassPage(
          apiClient: deps.apiClient,
          initialStatus: state.uri.queryParameters['status'],
        ),
      ),
      GoRoute(
        path: 'roll-call',
        builder: (context, state) =>
            RollCallPage(apiClient: deps.apiClient),
      ),
    ],
    AppTab.routes => [
      GoRoute(
        path: ':routeId',
        builder: (context, state) => RouteDetailPage(
          apiClient: deps.apiClient,
          routeId: state.pathParameters['routeId']!,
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

/// A detail page that carries its own Scaffold and AppBar, so the
/// shell must not wrap it in a second one. Tab-root pages are bare
/// bodies and stay inside the shell Scaffold.
bool isDetailWithOwnScaffold(String path) {
  if (path == '/me' || path == '/incidents') return true;
  final segments = path.split('/').where((s) => s.isNotEmpty).toList();
  if (segments.isEmpty) return false;
  if (segments[0] == 'students') return true;
  if (segments.length >= 3 &&
      segments[0] == 'fees' &&
      (segments[1] == 'invoices' || segments[1] == 'receipts')) {
    return true;
  }
  if (segments.length == 2 && segments[0] == 'messages') return true;
  if (segments.length >= 3 &&
      segments[0] == 'learning' &&
      segments[1] == 'results') {
    return true;
  }
  if (segments.length >= 3 &&
      segments[0] == 'classes' &&
      segments[2] == 'marks') {
    return true;
  }
  if (segments.length >= 2 && segments[0] == 'hostel') return true;
  if (segments.length >= 2 && segments[0] == 'routes') return true;
  if (segments.length >= 4 &&
      segments[0] == 'campus' &&
      segments[1] == 'transport' &&
      segments[2] == 'trips') {
    return true;
  }
  return false;
}

/// A nested detail inside a tab branch, as opposed to a tab root.
/// The shell shows a back arrow for these; the arrow pops the
/// branch stack through go_router, not the root navigator.
bool isShellDetailLocation(Uri uri) {
  const tabRoots = {
    '/home',
    '/learning',
    '/fees',
    '/messages',
    '/me',
    '/classes',
    '/approvals',
    '/hostel',
    '/routes',
    '/incidents',
  };
  return !tabRoots.contains(uri.path);
}

/// Title naming the item for a detail location, for the shell
/// AppBar (brief section 4.4). Tab roots return null and keep the
/// user's name as their title.
String? routeTitleFor(Uri uri) {
  final segments =
      uri.path.split('/').where((s) => s.isNotEmpty).toList();
  if (segments.isEmpty) return null;
  switch (segments[0]) {
    case 'learning':
      if (segments.length == 1) return null;
      return switch (segments[1]) {
        'attendance' => 'Attendance',
        'timetable' => 'Timetable',
        'results' => segments.length > 2
            ? 'Result ${segments[2]}'
            : 'Results',
        _ => null,
      };
    case 'fees':
      if (segments.length == 1) return null;
      if (segments[1] == 'invoices' && segments.length >= 3) {
        final id = segments[2];
        if (segments.length == 4 && segments[3] == 'pay') {
          return 'Pay invoice $id';
        }
        if (segments.length == 4 && segments[3] == 'receipt') {
          return 'Receipt for invoice $id';
        }
        return 'Invoice $id';
      }
      if (segments[1] == 'receipts' && segments.length >= 3) {
        return 'Receipt ${segments[2]}';
      }
      return null;
    case 'messages':
      if (segments.length == 1) return null;
      if (segments[1] == 'alerts') {
        return segments.length > 2
            ? 'Notification ${segments[2]}'
            : 'Alerts';
      }
      return 'Conversation ${segments[1]}';
    case 'me':
      if (segments.length == 2 && segments[1] == 'campus') {
        return 'Campus services';
      }
      if (segments.length == 2 && segments[1] == 'analytics') {
        return 'Analytics';
      }
      return null;
    case 'students':
      return segments.length > 1 ? 'Student ${segments[1]}' : 'Student';
    case 'classes':
      if (segments.length >= 3 && segments[2] == 'attendance') {
        return 'Mark attendance';
      }
      if (segments.length >= 3 && segments[2] == 'marks') {
        return 'Marks entry';
      }
      return null;
    case 'hostel':
      if (segments.length == 1) return null;
      return switch (segments[1]) {
        'rooms' => 'Rooms',
        'out-pass' => 'Out-passes',
        'roll-call' => 'Roll call',
        _ => null,
      };
    case 'routes':
      return segments.length > 1 ? 'Route ${segments[1]}' : null;
    case 'incidents':
      return 'Incidents';
    case 'role':
      return 'Choose your role';
    case 'child':
      return 'Choose a child';
    case 'campus':
      if (segments.length == 1) return 'Campus services';
      if (segments[1] == 'transport' && segments.length >= 4) {
        return 'Trip ${segments[3]}';
      }
      return switch (segments[1]) {
        'library' => 'Library',
        'transport' => 'Transport',
        'hostel' => 'Hostel',
        'facilities' => 'Facilities',
        _ => null,
      };
    default:
      return null;
  }
}

bool _isChildScoped(String path) {
  if (path == '/home') return true;
  const prefixes = ['/learning', '/fees', '/campus', '/hostel', '/routes'];
  return prefixes.any(path.startsWith);
}

Widget _titled(Widget page, String title) {
  return Scaffold(appBar: AppBar(title: Text(title)), body: page);
}

class _SplashPage extends StatelessWidget {
  const _SplashPage();

  @override
  Widget build(BuildContext context) {
    return const Scaffold(
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            CircularProgressIndicator(),
            SizedBox(height: 16),
            Text('School Platform'),
          ],
        ),
      ),
    );
  }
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
