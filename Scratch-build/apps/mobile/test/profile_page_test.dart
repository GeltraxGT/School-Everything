import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/core/ui/caps_list.dart';
import 'package:school_platform/features/settings/profile_page.dart';

import 'models_test.dart' show loginJson, meJson;
import 'test_client.dart';

class _NoBiometric implements BiometricUnlock {
  @override
  Future<bool> get isAvailable async => false;
  @override
  Future<bool> get isEnrolled async => false;
  @override
  Future<bool> authenticate({required String reason}) async => false;
}

Future<AuthController> _loggedInAuth() async {
  final store = InMemoryCredentialStore();
  final client = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: FakeHttpClient([
      jsonResponse(loginJson(), 200),
      jsonResponse(meJson(), 200),
    ]),
  );
  final repo = AuthRepository(apiClient: client, credentialStore: store);
  final auth = AuthController(repository: repo);
  await auth.login(identifier: 'riya@example.school', password: 'secret');
  return auth;
}

void main() {
  testWidgets('profile has three editorial tabs and switching swaps the body', (
    tester,
  ) async {
    final auth = await _loggedInAuth();
    await tester.pumpWidget(
      MaterialApp(
        home: ProfilePage(
          auth: auth,
          repository: AuthRepository(
            apiClient: ApiClient(
              baseUrl: Uri.parse('http://localhost:8080'),
              httpClient: FakeHttpClient([]),
            ),
            credentialStore: InMemoryCredentialStore(),
          ),
          biometric: _NoBiometric(),
          store: InMemoryCredentialStore(),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('ACCOUNT'), findsOneWidget);
    expect(find.text('CHILDREN'), findsOneWidget);
    expect(find.text('APP'), findsOneWidget);
    expect(find.text('SIGN OUT'), findsNothing);

    await tester.tap(find.text('CHILDREN'));
    await tester.pumpAndSettle();
    expect(find.text('No children linked'), findsOneWidget);
    expect(find.byType(CapsList), findsNothing);

    await tester.tap(find.text('APP'));
    await tester.pumpAndSettle();
    expect(find.text('SIGN OUT'), findsOneWidget);
    expect(find.byType(CapsList), findsWidgets);
  });
}
