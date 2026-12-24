import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import 'core/auth/auth_repository.dart';
import 'core/auth/auth_state.dart';
import 'core/auth/biometric_unlock.dart';
import 'core/config/app_config.dart';
import 'core/navigation/app_role.dart';
import 'core/navigation/app_router.dart';
import 'core/navigation/navigation_scope.dart';
import 'core/network/api_client.dart';
import 'core/network/connectivity_monitor.dart';
import 'core/notifications/deep_links.dart';
import 'core/notifications/notification_service.dart';
import 'core/realtime/chat_socket.dart';
import 'core/storage/outbox.dart';
import 'core/storage/secure_credential_store.dart';
import 'features/auth/start_page.dart';
import 'features/chat/conversations_repository.dart';
import 'features/notifications/inbox_repository.dart';
import 'theme/theme_mode.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  final config = AppConfig.fromEnvironment();
  config.validate(isRelease: kReleaseMode);

  final apiClient = ApiClient(baseUrl: config.baseUrl);
  final credentialStore = FlutterSecureCredentialStore();
  final authRepository = AuthRepository(
    apiClient: apiClient,
    credentialStore: credentialStore,
    deviceLabel: defaultTargetPlatform == TargetPlatform.iOS
        ? 'iOS device'
        : defaultTargetPlatform == TargetPlatform.android
        ? 'Android device'
        : 'Flutter device',
  );
  // The 401 hook: refresh once, then retry the original request.
  apiClient.onUnauthorized = () => authRepository.tryRefresh();
  final auth = AuthController(repository: authRepository);
  final connectivity = ConnectivityMonitor(
    ping: () => apiClient.get('/health/live', allowAuthRetry: false),
  );
  final outbox = Outbox();
  final biometric = LocalAuthBiometricUnlock();
  final scope = NavigationScope();

  runApp(
    SchoolApp(
      auth: auth,
      authRepository: authRepository,
      apiClient: apiClient,
      credentialStore: credentialStore,
      connectivity: connectivity,
      outbox: outbox,
      biometric: biometric,
      scope: scope,
    ),
  );
}

/// Builds the push service. Firebase config is optional at build time
/// (no google-services.json / GoogleService-Info.plist in the repo),
/// so when the real service cannot be built the app logs why and runs
/// with [FakeNotificationService]. [real] is the test seam.
NotificationService createNotificationService({
  NotificationService Function()? real,
}) {
  try {
    return (real ?? () => RealNotificationService())();
  } catch (error, stack) {
    debugPrint('Push disabled, Firebase is not configured: $error\n$stack');
    return FakeNotificationService();
  }
}

class SchoolApp extends StatefulWidget {
  const SchoolApp({
    super.key,
    required this.auth,
    required this.authRepository,
    required this.apiClient,
    required this.credentialStore,
    required this.connectivity,
    required this.outbox,
    required this.biometric,
    required this.scope,
    this.notificationService,
    this.notificationFactory,
  });

  final AuthController auth;
  final AuthRepository authRepository;
  final ApiClient apiClient;
  final SecureCredentialStore credentialStore;
  final ConnectivityMonitor connectivity;
  final Outbox outbox;
  final BiometricUnlock biometric;
  final NavigationScope scope;

  /// Defaults to the real service with a fake fallback when Firebase
  /// config is missing. Tests pass [FakeNotificationService].
  final NotificationService? notificationService;

  /// Builds the real push service. Tests pass a factory that throws to
  /// exercise the fallback. Null means [RealNotificationService].
  final NotificationService Function()? notificationFactory;

  @override
  State<SchoolApp> createState() => _SchoolAppState();
}

class _SchoolAppState extends State<SchoolApp> with WidgetsBindingObserver {
  late NotificationService _notifications;
  late final Reconciler _reconciler;
  late final ChatSocket _socket;
  late AppRouterDeps _deps;
  GoRouter? _router;
  AppRole? _routerRole;
  bool _started = false;
  String? _pendingDeepLink;

  /// Theme mode (light, dark, high contrast) from the generated
  /// tokens. The controller lives here so the settings surface can
  /// switch modes; the theme itself is rebuilt from the tokens on
  /// every change.
  final ThemeModeController themeMode = ThemeModeController();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _reconciler = Reconciler(outbox: widget.outbox);
    _socket = RealChatSocket(apiClient: widget.apiClient);
    // Falls back to the fake (and logs why) before _start() runs.
    _notifications =
        widget.notificationService ??
        createNotificationService(real: widget.notificationFactory);
    _start();
  }

  Future<void> _start() async {
    await widget.connectivity.start();
    widget.connectivity.onConnectivityChanged.listen((online) {
      if (online) _reconcileOnReconnect();
    });
    try {
      await _notifications.initialise();
    } catch (error, stack) {
      // No Firebase config at build time (no google-services.json /
      // GoogleService-Info.plist). Push stays off and the app keeps
      // working: the inbox reconciles over REST on reconnect.
      debugPrint('Push initialise failed, using fake: $error\n$stack');
      _notifications = FakeNotificationService();
      await _notifications.initialise();
    }
    _notifications.onMessageOpened.listen((message) {
      // A notification tap carries the deep link in the data
      // payload. It resolves through the same route table a typed
      // URL would use; unknown links fall back to the home tab
      // instead of crashing.
      final link = DeepLink.fromMessageData(message.data);
      if (link != null && !link.isUnknown) {
        final location = locationForDeepLink(link);
        final router = _router;
        if (router != null) {
          router.go(location);
        } else {
          _pendingDeepLink = location;
        }
      }
    });
    await widget.auth.restoreSession();
    _deps = AppRouterDeps(
      auth: widget.auth,
      authRepository: widget.authRepository,
      apiClient: widget.apiClient,
      credentialStore: widget.credentialStore,
      connectivity: widget.connectivity,
      outbox: widget.outbox,
      biometric: widget.biometric,
      socket: _socket,
      scope: widget.scope,
      notificationService: _notifications,
      themeModeController: themeMode,
    );
    if (mounted) setState(() => _started = true);
  }

  /// Reconnect reconciliation (spec §3 H): replay queued writes
  /// first, then re-fetch the inbox and the conversation list, so
  /// the app never trusts push delivery alone. Queued message
  /// sends replay with their original idempotency keys through
  /// the generic write path: path + payload + key are exactly the
  /// send the user queued.
  Future<void> _reconcileOnReconnect() async {
    if (!widget.auth.isAuthenticated) return;
    final inbox = InboxRepository(apiClient: widget.apiClient);
    final conversations = ConversationsRepository(apiClient: widget.apiClient);
    await _reconciler.reconcile(
      replayWrite: (write) async {
        await widget.apiClient.post(
          write.path,
          jsonBody: write.payload,
          idempotencyKey: write.idempotencyKey,
        );
        return true;
      },
      refreshInbox: () async {
        await inbox.fetchInbox();
      },
      refreshConversations: () async {
        await conversations.fetchConversations();
      },
    );
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    // Lock on background. The session survives; only the local
    // unlock is required to come back in. The router remembers the
    // exact location and returns to it after unlock.
    if (state == AppLifecycleState.paused ||
        state == AppLifecycleState.hidden) {
      widget.auth.lock();
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.connectivity.dispose();
    _socket.dispose();
    themeMode.dispose();
    _notifications.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    // Theme mode rebuilds the whole app shell: switching light /
    // dark / high contrast only swaps the generated ThemeData, and
    // the router (with its tab back stacks) is untouched. The
    // router owns auth gating and HomeShell; main.dart only wires
    // the theme and the startup skeleton around it.
    // Auth and scope too: the router is first built before sign-in
    // (role defaults to family), so a staff sign-in must re-check
    // the effective role. The _routerRole guard below keeps
    // unrelated rebuilds from resetting tab stacks.
    return ListenableBuilder(
      listenable: Listenable.merge([themeMode, widget.auth, widget.scope]),
      builder: (context, _) {
        if (!_started) {
          return MaterialApp(
            title: 'EduConnect',
            theme: schoolThemeDataFor(themeMode.mode),
            home: const StartPage(),
          );
        }
        // The router is rebuilt only when the effective role changes:
        // a role switch needs the new role's tab branches, but any
        // other rebuild must not reset the tab back stacks.
        final role = widget.scope.effectiveRole(widget.auth.me);
        if (_router == null || _routerRole != role) {
          _router = buildAppRouter(_deps, role: role);
          _routerRole = role;
          final pending = _pendingDeepLink;
          if (pending != null) {
            _pendingDeepLink = null;
            WidgetsBinding.instance.addPostFrameCallback(
              (_) => _router?.go(pending),
            );
          }
        }
        return MaterialApp.router(
          title: 'EduConnect',
          theme: schoolThemeDataFor(themeMode.mode),
          routerConfig: _router!,
        );
      },
    );
  }
}
