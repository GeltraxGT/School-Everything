import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/core/ui/caps_list.dart';
import 'package:school_platform/features/settings/profile_page.dart';

import 'app_router_test.dart' show LenientFakeClient, studentTimetableResponse;
import 'finance_repository_test.dart' show pageOf;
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

    expect(find.text('Account'), findsOneWidget);
    expect(find.text('Children'), findsOneWidget);
    expect(find.text('App'), findsOneWidget);
    expect(find.text('Sign out'), findsNothing);

    await tester.tap(find.text('Children'));
    await tester.pumpAndSettle();
    expect(find.text('No children linked'), findsOneWidget);
    expect(find.byType(CapsList), findsNothing);

    await tester.tap(find.text('App'));
    await tester.pumpAndSettle();
    expect(find.text('Sign out'), findsOneWidget);
    expect(find.byType(CapsList), findsWidgets);
  });

  testWidgets('the Children tab lists the linked children', (tester) async {
    final auth = await _loggedInAuth();
    ApiClient client(Map<String, http.Response Function(Uri)> handlers) =>
        ApiClient(
          baseUrl: Uri.parse('http://localhost:8080'),
          httpClient: LenientFakeClient(handlers),
          maxAttempts: 1,
        );
    await tester.pumpWidget(
      MaterialApp(
        home: ProfilePage(
          auth: auth,
          repository: AuthRepository(
            apiClient: client({}),
            credentialStore: InMemoryCredentialStore(),
          ),
          biometric: _NoBiometric(),
          store: InMemoryCredentialStore(),
          apiClient: client({
            '/api/v1/students': (_) => jsonResponse(
              pageOf([
                {
                  'id': 'c1',
                  'first_name': 'Asha',
                  'last_name': 'Rao',
                  'admission_number': 'SMK-0001',
                },
                {'id': 'c2', 'first_name': 'Vik', 'last_name': 'Rao'},
              ]),
              200,
            ),
            '/api/v1/timetable/students/c1': studentTimetableResponse,
            '/api/v1/guardians': (_) => jsonResponse(
              pageOf([
                {'id': 'g0', 'user_id': 'someone', 'phone': '111'},
                {'id': 'g1', 'user_id': auth.me!.user.id, 'phone': '98765'},
              ]),
              200,
            ),
          }),
        ),
      ),
    );
    await tester.pumpAndSettle();
    // Only the parent's own phone, never another guardian's.
    expect(find.text('98765'), findsOneWidget);
    expect(find.text('111'), findsNothing);
    expect(find.text(auth.me!.user.email), findsOneWidget);
    await tester.tap(find.text('Children'));
    await tester.pumpAndSettle();
    expect(find.text('Asha Rao'), findsOneWidget);
    expect(find.text('Grade 8-A'), findsOneWidget);
    expect(find.text('Admission no. SMK-0001'), findsOneWidget);
    // No class known for the second child: nothing is made up.
    expect(find.text('Vik Rao'), findsOneWidget);
  });
}
