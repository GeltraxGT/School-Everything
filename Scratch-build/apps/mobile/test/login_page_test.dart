import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/auth/login_page.dart';

import 'test_client.dart';

class _NoBiometric implements BiometricUnlock {
  @override
  Future<bool> get isAvailable async => false;
  @override
  Future<bool> get isEnrolled async => false;
  @override
  Future<bool> authenticate({required String reason}) async => false;
}

AuthController _auth() {
  final store = InMemoryCredentialStore();
  final client = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: FakeHttpClient([]),
  );
  return AuthController(
    repository: AuthRepository(apiClient: client, credentialStore: store),
  );
}

Widget _app(AuthController auth) => MaterialApp(
  home: LoginPage(
    auth: auth,
    biometric: _NoBiometric(),
    onBiometricEnrolled: () {},
  ),
);

FilledButton _signInButton(WidgetTester tester) =>
    tester.widget<FilledButton>(find.widgetWithText(FilledButton, 'Sign in'));

void main() {
  testWidgets('login has no app bar and shows the title', (tester) async {
    await tester.pumpWidget(_app(_auth()));
    await tester.pumpAndSettle();
    expect(find.byType(AppBar), findsNothing);
    expect(find.text('School Platform'), findsOneWidget);
  });

  testWidgets('sign-in pill is disabled until both fields have text', (
    tester,
  ) async {
    await tester.pumpWidget(_app(_auth()));
    await tester.pumpAndSettle();
    expect(_signInButton(tester).onPressed, isNull);

    await tester.enterText(
      find.widgetWithText(TextFormField, 'Email or username'),
      'riya@example.school',
    );
    await tester.pump();
    expect(_signInButton(tester).onPressed, isNull);

    await tester.enterText(
      find.widgetWithText(TextFormField, 'Password'),
      'secret',
    );
    await tester.pump();
    expect(_signInButton(tester).onPressed, isNotNull);
  });
}
