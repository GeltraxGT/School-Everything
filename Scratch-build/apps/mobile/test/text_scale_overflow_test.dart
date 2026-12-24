import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/auth/auth_repository.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/auth/biometric_unlock.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/storage/secure_credential_store.dart';
import 'package:school_platform/features/auth/login_page.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/features/settings/profile_page.dart';
import 'package:school_platform/features/staff/staff_dashboard_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient;
import 'bento_live_test.dart' show bentoHandlers;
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

class _RoutedClient extends http.BaseClient {
  _RoutedClient(this.routes);
  final Map<String, Object> routes;

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final body = routes[request.url.path] ?? {'data': []};
    return http.StreamedResponse(
      Stream.value(utf8.encode(jsonEncode(body))),
      200,
      headers: {'content-type': 'application/json'},
    );
  }
}

Map<String, Object> _slot(String id, String start, String end, String sub) => {
  'id': id,
  'structure_id': 'st-8a',
  'subject_id': sub,
  'staff_user_id': 'u1',
  'day_of_week': 4,
  'starts_at': start,
  'ends_at': end,
  'status': 'scheduled',
};

Map<String, Object> _teacherRoutes() => {
  '/api/v1/identity/auth/me': {
    'user': {
      'id': 'u1',
      'email': 't@x.test',
      'display_name': 'Tara Teacher',
      'status': 'active',
      'created_at': '2026-12-10T00:00:00.000Z',
      'updated_at': '2026-12-10T00:00:00.000Z',
    },
    'memberships': [],
    'roles_in_active_tenant': [],
  },
  '/api/v1/timetable': {
    'data': [
      _slot('s1', '08:00', '08:45', 'sub-en'),
      _slot('s2', '09:00', '09:45', 'sub-ma'),
      _slot('s3', '10:00', '10:45', 'sub-ma'),
    ],
  },
  '/api/v1/academics/structures': {
    'data': [
      {'id': 'st-8a', 'name': 'Grade 8-A', 'kind': 'section', 'code': 'G8-A'},
    ],
  },
  '/api/v1/academics/subjects': {
    'data': [
      {'id': 'sub-en', 'name': 'English'},
      {'id': 'sub-ma', 'name': 'Mathematics'},
    ],
  },
};

ApiClient _api(http.Client c) => ApiClient(
  baseUrl: Uri.parse('http://localhost:8080'),
  httpClient: c,
  maxAttempts: 1,
);

Future<AuthController> _loggedInAuth() async {
  final client = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: FakeHttpClient([
      jsonResponse(loginJson(), 200),
      jsonResponse(meJson(), 200),
    ]),
  );
  final auth = AuthController(
    repository: AuthRepository(
      apiClient: client,
      credentialStore: InMemoryCredentialStore(),
    ),
  );
  await auth.login(identifier: 'riya@example.school', password: 'secret');
  return auth;
}

void main() {
  for (final mode in [SchoolThemeMode.lavender, SchoolThemeMode.lavenderDark]) {
    group('no overflow at text scale 1.35 (${mode.name})', () {
      Future<void> pump(WidgetTester tester, Widget page) async {
        tester.view.physicalSize = const Size(390, 844);
        tester.view.devicePixelRatio = 1.0;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);
        await tester.pumpWidget(
          MaterialApp(
            theme: schoolThemeDataFor(mode),
            builder: (context, child) => MediaQuery(
              data: MediaQuery.of(
                context,
              ).copyWith(textScaler: const TextScaler.linear(1.35)),
              child: child!,
            ),
            home: Scaffold(body: page),
          ),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      }

      testWidgets('teacher Home', (tester) async {
        await pump(
          tester,
          StaffDashboardPage(
            apiClient: _api(_RoutedClient(_teacherRoutes())),
            clock: () => DateTime(2026, 12, 10, 9, 50),
          ),
        );
        expect(find.textContaining('Period 2'), findsWidgets);
      });

      testWidgets('parent Home', (tester) async {
        await pump(
          tester,
          DashboardPage(
            apiClient: _api(LenientFakeClient(bentoHandlers())),
            currentUserId: 'user-1',
            initialChildId: 'child-1',
          ),
        );
        expect(find.text('Homework'), findsOneWidget);
        expect(find.byTooltip('Link a child'), findsNothing);
      });

      testWidgets('login', (tester) async {
        final auth = AuthController(
          repository: AuthRepository(
            apiClient: _api(FakeHttpClient([])),
            credentialStore: InMemoryCredentialStore(),
          ),
        );
        await pump(
          tester,
          LoginPage(
            auth: auth,
            biometric: _NoBiometric(),
            onBiometricEnrolled: () {},
          ),
        );
      });

      testWidgets('Profile', (tester) async {
        final auth = await _loggedInAuth();
        await pump(
          tester,
          ProfilePage(
            auth: auth,
            repository: AuthRepository(
              apiClient: _api(FakeHttpClient([])),
              credentialStore: InMemoryCredentialStore(),
            ),
            biometric: _NoBiometric(),
            store: InMemoryCredentialStore(),
          ),
        );
        for (final tab in ['Children', 'App']) {
          await tester.tap(find.text(tab));
          await tester.pumpAndSettle();
          expect(tester.takeException(), isNull);
        }
      });
    });
  }
}
