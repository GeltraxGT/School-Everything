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
    expect(find.text('EduConnect'), findsOneWidget);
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

  testWidgets('sign-in fits at 1.35 text and scrolls with the keyboard', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1.0;
    tester.platformDispatcher.textScaleFactorTestValue = 1.35;
    addTearDown(tester.view.reset);
    addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
    await tester.pumpWidget(_app(_auth()));
    await tester.pumpAndSettle();
    final button = find.widgetWithText(FilledButton, 'Sign in');
    expect(tester.takeException(), isNull);
    expect(tester.getRect(button).bottom, lessThanOrEqualTo(844));

    tester.view.viewInsets = const FakeViewPadding(bottom: 400);
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    await tester.ensureVisible(button);
    await tester.pumpAndSettle();
    expect(tester.getRect(button).bottom, lessThanOrEqualTo(444));
  });
}
