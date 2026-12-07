import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../auth/auth_repository.dart';
import '../auth/auth_state.dart';
import '../auth/biometric_unlock.dart';
import '../models/finance_models.dart';
import '../models/models.dart';
import '../network/api_client.dart';
import '../network/connectivity_monitor.dart';
import '../notifications/deep_links.dart';
import '../notifications/notification_service.dart';
import '../realtime/chat_socket.dart';
import '../storage/outbox.dart';
import '../storage/secure_credential_store.dart';
import '../../features/academics/attendance_page.dart';
import '../../features/academics/fees_page.dart';
import '../../features/academics/results_page.dart';
import '../../features/academics/timetable_page.dart';
import '../../features/auth/lock_screen.dart';
import '../../features/auth/login_page.dart';
import '../../features/auth/tenant_select_page.dart';
import '../../features/campus/campus_page.dart';
import '../../features/campus/facilities_page.dart';
import '../../features/campus/hostel_page.dart';
import '../../features/campus/library_page.dart';
import '../../features/campus/transport_page.dart';
import '../../features/chat/conversations_page.dart';
import '../../features/chat/message_thread_page.dart';
import '../../features/finance/invoice_detail_page.dart';
import '../../features/finance/receipt_detail_page.dart';
import '../../features/home/dashboard_page.dart';
import '../../features/home/home_shell.dart';
import '../../features/notifications/inbox_page.dart';
import '../../features/settings/profile_page.dart';
import '../../features/staff/approvals_page.dart';
import '../../features/staff/attendance_marking_page.dart';
import '../../features/staff/staff_dashboard_page.dart';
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
/// Gaps where the closest existing screen stands in for a screen
/// that does not exist yet are marked GAP below and listed for U5.
/// No new feature screen is built here.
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
      // GAP (U5): no standalone role picker screen exists. Roles
      // live on memberships, so the tenant picker is the closest
      // existing picker surface; the in-shell role switcher in the
      // top bar is the interim way to change roles.
      GoRoute(
        path: '/role',
        builder: (context, state) => TenantSelectPage(auth: deps.auth),
      ),
      // GAP (U5): no standalone child picker screen exists. The
      // home dashboard hosts the StudentPicker, so this route shows
      // the home page that carries it.
      GoRoute(
        path: '/child',
        builder: (context, state) => _homePage(deps, effectiveRole),
      ),
      GoRoute(
        path: '/profile',
        redirect: (context, state) => '/me',
      ),
      // GAP (U5): no student detail screen exists. The noun
      // /students/:id scopes the home dashboard to that child.
      GoRoute(
        path: '/students/:studentId',
        redirect: (context, state) =>
            '/home?child=${state.pathParameters['studentId']}',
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
      // GAP (U5): no trip detail screen exists. The transport page
      // is the closest existing screen; it does not consume the
      // trip id yet.
      GoRoute(
        path: '/campus/transport/trips/:tripId',
        builder: (context, state) => _titled(
          TransportPage(apiClient: deps.apiClient),
          'Trip ${state.pathParameters['tripId']}',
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
    // GAP (U5): no incidents screen exists. The inbox is the
    // alerts surface, so it stands in for incident reports.
    AppTab.incidents => InboxPage(apiClient: deps.apiClient),
  };
}

Widget _homePage(AppRouterDeps deps, AppRole role) {
  if (role == AppRole.family) {
    return DashboardPage(
      apiClient: deps.apiClient,
      currentUserId: deps.auth.me?.user.id ?? '',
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
          // GAP (U5): no result detail screen exists. The results
          // list is the closest existing screen.
          GoRoute(
            path: ':resultId',
            builder: (context, state) =>
                ResultsPage(apiClient: deps.apiClient),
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
        ),
        routes: [
          // The record-payment dialog lives on the invoice detail
          // page, so /pay resolves to it. GAP (U5): no dedicated
          // pay screen exists.
          GoRoute(
            path: 'pay',
            builder: (context, state) => InvoiceDetailPage(
              apiClient: deps.apiClient,
              invoice: _placeholderInvoice(
                state.pathParameters['invoiceId']!,
              ),
            ),
          ),
          // GAP (U5): an invoice has no single receipt id to
          // resolve, so this resolves to the invoice whose receipt
          // is sought. A receipt lookup by invoice belongs to U5.
          GoRoute(
            path: 'receipt',
            builder: (context, state) => InvoiceDetailPage(
              apiClient: deps.apiClient,
              invoice: _placeholderInvoice(
                state.pathParameters['invoiceId']!,
              ),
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
          conversation: _placeholderConversation(
            state.pathParameters['threadId']!,
          ),
          socket: deps.socket,
        ),
      ),
    ],
    AppTab.me => [
      GoRoute(
        path: 'campus',
        builder: (context, state) => CampusPage(apiClient: deps.apiClient),
      ),
    ],
    AppTab.classes => [
      GoRoute(
        path: ':classId/attendance',
        builder: (context, state) => AttendanceMarkingPage(
          apiClient: deps.apiClient,
          biometric: deps.biometric,
        ),
      ),
      // GAP (U5): no marks-entry screen exists. The results list
      // is the closest existing screen; it does not consume the
      // class id yet.
      GoRoute(
        path: ':classId/marks',
        builder: (context, state) => ResultsPage(apiClient: deps.apiClient),
      ),
    ],
    AppTab.hostel => [
      // GAP (U5): no standalone rooms screen exists. The hostel
      // page carries the rooms section.
      GoRoute(
        path: 'rooms',
        builder: (context, state) => HostelPage(apiClient: deps.apiClient),
      ),
      // GAP (U5): no standalone out-pass screen exists. The hostel
      // page carries the out-pass section.
      GoRoute(
        path: 'out-pass',
        builder: (context, state) => HostelPage(apiClient: deps.apiClient),
      ),
    ],
    AppTab.routes => [
      // GAP (U5): no route detail screen exists. The transport page
      // is the closest existing screen; it does not consume the
      // route id yet.
      GoRoute(
        path: ':routeId',
        builder: (context, state) => TransportPage(apiClient: deps.apiClient),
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
  if (path == '/me') return true;
  final segments = path.split('/').where((s) => s.isNotEmpty).toList();
  if (segments.length >= 3 &&
      segments[0] == 'fees' &&
      (segments[1] == 'invoices' || segments[1] == 'receipts')) {
    return true;
  }
  if (segments.length == 2 && segments[0] == 'messages') return true;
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
      if (segments.length == 1) return 'Timetable';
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
      return null;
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
        _ => null,
      };
    case 'routes':
      return segments.length > 1 ? 'Route ${segments[1]}' : null;
    case 'incidents':
      return 'Incidents';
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

/// The thread page renders the conversation it is given, so a deep
/// link builds a placeholder from the thread id. GAP (U5): the
/// thread route should fetch the conversation first so the title
/// names the conversation instead of the id.
ConversationSummary _placeholderConversation(String id) {
  return ConversationSummary(
    id: id,
    type: 'direct',
    title: id,
    createdAt: DateTime.fromMillisecondsSinceEpoch(0),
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
    DeepLinkKind.profile => '/me',
    DeepLinkKind.home || DeepLinkKind.unknown => '/home',
  };
}
