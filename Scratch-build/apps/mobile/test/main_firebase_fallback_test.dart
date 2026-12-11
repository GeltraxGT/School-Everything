import 'package:flutter_test/flutter_test.dart';
import 'package:connectivity_plus/connectivity_plus.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/network/connectivity_monitor.dart';
import 'package:school_platform/core/notifications/notification_service.dart';
import 'package:school_platform/core/storage/outbox.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/auth/login_page.dart';
import 'package:school_platform/main.dart';

import 'fake_auth_repository.dart';
import 'test_client.dart';

// Firebase is not configured in tests (no google-services.json or
// GoogleService-Info.plist), so the real service must fail and the
// app must fall back to FakeNotificationService and still render.

/// Marks the factory result so a test can tell which service was used.
class _MarkerNotificationService extends FakeNotificationService {}

/// Connectivity is a platform singleton; the fake reports one online
/// state and never touches the platform channel.
class _FakeConnectivity implements Connectivity {
  @override
  Future<List<ConnectivityResult>> checkConnectivity() async => [
    ConnectivityResult.wifi,
  ];

  @override
  Stream<List<ConnectivityResult>> get onConnectivityChanged =>
      const Stream<List<ConnectivityResult>>.empty();
}

void main() {
  test(
    'createNotificationService falls back to the fake when Firebase throws',
    () {
      final service = createNotificationService(
        real: () => throw StateError('No Firebase App has been created'),
      );
      expect(service, isA<FakeNotificationService>());
    },
  );

  test('createNotificationService uses the real service when it builds', () {
    final service = createNotificationService(
      real: () => _MarkerNotificationService(),
    );
    expect(service, isA<_MarkerNotificationService>());
  });

  testWidgets('app renders the first screen when push setup throws', (
    tester,
  ) async {
    final apiClient = ApiClient(
      baseUrl: Uri.parse('http://localhost:8080'),
      httpClient: FakeHttpClient([]),
    );
    final auth = AuthController(repository: FakeAuthRepository());

    await tester.pumpWidget(
      SchoolApp(
        auth: auth,
        authRepository: FakeAuthRepository(),
        apiClient: apiClient,
        credentialStore: InMemoryCredentialStore(),
        connectivity: ConnectivityMonitor(connectivity: _FakeConnectivity()),
        outbox: Outbox(),
        biometric: FakeBiometricUnlock(),
        scope: NavigationScope(),
        notificationFactory: () =>
            throw StateError('No Firebase App has been created'),
      ),
    );

    // The router and login page settle over a few frames; no pumpAndSettle,
    // because the startup skeleton can animate.
    for (var i = 0; i < 20; i++) {
      await tester.pump(const Duration(milliseconds: 50));
    }

    expect(tester.takeException(), isNull);
    expect(find.byType(LoginPage), findsOneWidget);
  });
}
