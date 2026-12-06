import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';

import 'core/auth/auth_repository.dart';
import 'core/auth/auth_state.dart';
import 'core/auth/biometric_unlock.dart';
import 'core/config/app_config.dart';
import 'core/network/api_client.dart';
import 'core/network/connectivity_monitor.dart';
import 'core/notifications/notification_service.dart';
import 'core/storage/outbox.dart';
import 'core/storage/secure_credential_store.dart';
import 'features/auth/lock_screen.dart';
import 'features/auth/login_page.dart';
import 'features/auth/tenant_select_page.dart';
import 'features/home/home_shell.dart';
import 'features/settings/profile_page.dart';
import 'features/chat/conversations_repository.dart';
import 'features/notifications/inbox_repository.dart';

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
  final connectivity = ConnectivityMonitor();
  final outbox = Outbox();
  final biometric = LocalAuthBiometricUnlock();

  runApp(
    SchoolApp(
      auth: auth,
      authRepository: authRepository,
      apiClient: apiClient,
      credentialStore: credentialStore,
      connectivity: connectivity,
      outbox: outbox,
      biometric: biometric,
    ),
  );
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
    this.notificationService,
  });

  final AuthController auth;
  final AuthRepository authRepository;
  final ApiClient apiClient;
  final SecureCredentialStore credentialStore;
  final ConnectivityMonitor connectivity;
  final Outbox outbox;
  final BiometricUnlock biometric;

  /// Defaults to the real service with a fake fallback when Firebase
  /// config is missing. Tests pass [FakeNotificationService].
  final NotificationService? notificationService;

  @override
  State<SchoolApp> createState() => _SchoolAppState();
}

class _SchoolAppState extends State<SchoolApp> with WidgetsBindingObserver {
  late NotificationService _notifications;
  late final Reconciler _reconciler;
  bool _started = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _reconciler = Reconciler(outbox: widget.outbox);
    _notifications = widget.notificationService ?? RealNotificationService();
    _start();
  }

  Future<void> _start() async {
    await widget.connectivity.start();
    widget.connectivity.onConnectivityChanged.listen((online) {
      if (online) _reconcileOnReconnect();
    });
    try {
      await _notifications.initialise();
    } catch (_) {
      // No Firebase config at build time (no google-services.json /
      // GoogleService-Info.plist). Push stays off and the app keeps
      // working: the inbox reconciles over REST on reconnect.
      _notifications = FakeNotificationService();
      await _notifications.initialise();
    }
    _notifications.onMessageOpened.listen((message) {
      // Deep-link taps route through the home shell. The shell is
      // rebuilt from auth state; the link is handled there.
    });
    await widget.auth.restoreSession();
    if (mounted) setState(() => _started = true);
  }

  /// Reconnect reconciliation (spec §3 H): replay queued writes
  /// first, then re-fetch the inbox and the conversation list, so
  /// the app never trusts push delivery alone.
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
    // unlock is required to come back in.
    if (state == AppLifecycleState.paused || state == AppLifecycleState.hidden) {
      widget.auth.lock();
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.connectivity.dispose();
    _notifications.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'School Platform',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.teal),
        useMaterial3: true,
      ),
      home: !_started
          ? const Scaffold(body: Center(child: CircularProgressIndicator()))
          : ListenableBuilder(
              listenable: widget.auth,
              builder: (context, _) {
                return switch (widget.auth.status) {
                  AuthStatus.authenticated => HomeShell(
                      auth: widget.auth,
                      apiClient: widget.apiClient,
                      connectivity: widget.connectivity,
                    ),
                  AuthStatus.needsTenant => TenantSelectPage(auth: widget.auth),
                  AuthStatus.locked => LockScreen(
                      auth: widget.auth,
                      biometric: widget.biometric,
                      store: widget.credentialStore,
                    ),
                  AuthStatus.failure when widget.auth.previousStatus == AuthStatus.locked =>
                    LockScreen(
                      auth: widget.auth,
                      biometric: widget.biometric,
                      store: widget.credentialStore,
                    ),
                  _ => LoginPage(
                      auth: widget.auth,
                      biometric: widget.biometric,
                      onBiometricEnrolled: () =>
                          widget.credentialStore.writeBiometricEnabled(true),
                    ),
                };
              },
            ),
      routes: {
        '/profile': (context) => ProfilePage(
              auth: widget.auth,
              repository: widget.authRepository,
              biometric: widget.biometric,
              store: widget.credentialStore,
            ),
      },
    );
  }
}
