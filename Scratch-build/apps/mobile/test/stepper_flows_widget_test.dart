import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/flows/admission_page.dart';
import 'package:school_platform/features/flows/leave_page.dart';
import 'package:school_platform/features/flows/link_child_page.dart';
import 'package:school_platform/features/flows/onboarding_page.dart';
import 'package:school_platform/features/flows/out_pass_request_page.dart';
import 'package:school_platform/features/flows/post_notice_sheet.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient, buildAuth;
import 'finance_repository_test.dart' show pageOf;
import 'test_client.dart';

/// The stepper flows (CHANGES.md §7 item 5): onboarding,
/// link-child, admission, out-pass request, apply leave, and post
/// notice. Each test drives the flow the way a user does — fill a
/// step, Continue only when it validates, review before submit —
/// and asserts the result the user sees, not the implementation.
/// Submits assert on the request the flow actually sent.

/// A fake client keyed by path that records every request body, so
/// a submit test can assert on the POST it sent. Unhandled paths
/// get a 501, like [LenientFakeClient].
class _RecordingClient extends http.BaseClient {
  _RecordingClient(this._handlers);

  final Map<String, http.Response Function(http.BaseRequest request)>
      _handlers;
  final List<http.BaseRequest> requests = [];
  final List<String?> requestBodies = [];

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    requests.add(request);
    requestBodies.add(
      request is http.Request ? request.body : null,
    );
    final handler = _handlers[request.url.path];
    final response = handler != null
        ? handler(request)
        : jsonResponse(
            errorBody('platform.not_implemented', 'Not implemented.'),
            501,
          );
    return http.StreamedResponse(
      Stream.value(utf8.encode(response.body)),
      response.statusCode,
      headers: response.headers,
    );
  }
}

({ApiClient api, _RecordingClient client}) _recordingApi(
  Map<String, http.Response Function(http.BaseRequest request)> handlers,
) {
  final client = _RecordingClient(handlers);
  final api = ApiClient(
    baseUrl: Uri.parse('http://localhost:8080'),
    httpClient: client,
    maxAttempts: 1,
  );
  api.csrfToken = 'csrf-1';
  return (api: api, client: client);
}

Map<String, dynamic> _childJson() => {
      'id': 'child-1',
      'first_name': 'Riya',
      'last_name': 'Singh',
      'enrollment_status': 'active',
      'structure_id': 'struct-g8',
      'academic_year_id': 'year-1',
    };

Map<String, dynamic> _structureJson() => {
      'id': 'struct-g8',
      'name': 'Grade 8',
      'kind': 'grade',
      'code': 'G8',
      'academic_year_id': 'year-1',
    };

Map<String, dynamic> _yearJson() => {
      'id': 'year-1',
      'name': '2026-27',
      'starts_on': '2026-04-01',
      'ends_on': '2027-03-31',
      'status': 'active',
      // AcademicYear.fromJson requires created_at.
      'created_at': '2026-04-01T00:00:00Z',
    };

Map<String, dynamic> _allocationJson() => {
      'id': 'alloc-1',
      'student_id': 'child-1',
      'academic_year_id': 'year-1',
      'bed_id': 'bed-1',
      'building_id': 'b-1',
      'room_id': 'room-1',
      'status': 'active',
      'created_at': '2026-12-01T00:00:00Z',
      'updated_at': '2026-12-01T00:00:00Z',
    };

Map<String, dynamic> _applicationJson() => {
      'id': 'app-1',
      'applicant_first_name': 'Asha',
      'applicant_last_name': 'Smoke',
      'applying_for_structure_id': 'struct-g8',
      'academic_year_id': 'year-1',
      'date_of_birth': '2020-12-09',
      'status': 'submitted',
      'created_at': '2026-12-09T00:00:00Z',
      'updated_at': '2026-12-09T00:00:00Z',
    };

Map<String, dynamic> _outPassJson() => {
      'id': 'pass-1',
      'student_id': 'child-1',
      'allocation_id': 'alloc-1',
      'leave_at': '2026-12-10T10:00:00Z',
      'expected_return_at': '2026-12-10T18:00:00Z',
      'reason': 'Family function',
      'status': 'requested',
      'created_at': '2026-12-09T00:00:00Z',
      'updated_at': '2026-12-09T00:00:00Z',
    };

Map<String, dynamic> _prefsJson({bool pushEnabled = false}) => {
      'user_id': 'u-1',
      'push_enabled': pushEnabled,
      'email_enabled': true,
      'sms_enabled': false,
      'lock_screen_privacy': 'minimal',
      'categories': <String, bool>{},
      'updated_at': '2026-12-09T00:00:00Z',
    };

Widget _wrap(Widget child) {
  return MaterialApp(
    theme: schoolThemeDataFor(SchoolThemeMode.lavender),
    home: Scaffold(body: child),
  );
}

/// The test binding answers no platform-channel call by default,
/// so Clipboard.setData would never complete and the copy
/// confirmation in the leave / link-child flows would never
/// appear. Answer it (the binding resets mocks between tests).
void _mockClipboard() {
  TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
      .setMockMethodCallHandler(
    SystemChannels.platform,
    (call) async => null,
  );
}

/// The stepper flows are taller than the default 800x600 test
/// viewport (illustration box + stepper + step body + pinned
/// bar), so tests run at the phone viewport the goldens use.
/// Without it, taps below the fold miss and the test fails on a
/// finder, not on the flow.
void _tallViewport(WidgetTester tester) {
  tester.view.physicalSize = const Size(780, 1688);
  tester.view.devicePixelRatio = 2.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

Finder _continueWith(String label) =>
    find.widgetWithText(FilledButton, label);

bool _continueEnabled(WidgetTester tester, String label) {
  final button = tester.widget<FilledButton>(_continueWith(label));
  return button.onPressed != null;
}

Future<void> _tapContinue(WidgetTester tester, [String label = 'Continue']) async {
  await tester.tap(_continueWith(label));
  await tester.pumpAndSettle();
}

/// Confirms a Material date picker, then a time picker when one
/// appears (the out-pass flow picks date and time in sequence).
Future<void> _confirmPickers(WidgetTester tester) async {
  await tester.tap(find.text('OK'));
  await tester.pumpAndSettle();
  if (find.text('OK').evaluate().isNotEmpty) {
    await tester.tap(find.text('OK'));
    await tester.pumpAndSettle();
  }
}

void main() {
  group('admission flow', () {
    late _RecordingClient client;
    late ApiClient api;

    setUp(() {
      final built = _recordingApi({
        '/api/v1/academics/structures': (_) =>
            jsonResponse(pageOf([_structureJson()]), 200),
        '/api/v1/institution/academic-years': (_) =>
            jsonResponse(pageOf([_yearJson()]), 200),
        '/api/v1/students': (_) =>
            jsonResponse(pageOf([_childJson()]), 200),
        '/api/v1/admissions/applications': (request) =>
            jsonResponse(_applicationJson(), 200),
      });
      api = built.api;
      client = built.client;
    });

    testWidgets('progress, per-step validation, review, real submit',
        (tester) async {
      _tallViewport(tester);
      await tester.pumpWidget(_wrap(AdmissionPage(apiClient: api)));
      await tester.pumpAndSettle();

      expect(find.text('Applicant'), findsOneWidget);
      expect(_continueEnabled(tester, 'Continue'), isFalse);

      await tester.enterText(find.byType(TextField).at(0), 'Asha');
      await tester.enterText(find.byType(TextField).at(1), 'Smoke');
      await tester.tap(find.text('Pick a date'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      expect(find.text('Grade 8'), findsOneWidget);
      expect(_continueEnabled(tester, 'Continue'), isFalse);
      await tester.tap(find.text('Grade 8'));
      await tester.pumpAndSettle();
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      // The applicant name shows twice on the review step: once as
      // the completed-step summary in the stepper, once in the
      // review row itself.
      expect(find.text('Asha Smoke'), findsNWidgets(2));
      expect(find.text('2026-27'), findsOneWidget);
      await _tapContinue(tester, 'Submit application');
      expect(
        find.text('Application submitted for Asha Smoke.'),
        findsOneWidget,
      );

      final posts = client.requests
          .where((r) => r.method == 'POST')
          .toList(growable: false);
      expect(posts, hasLength(1));
      expect(posts.first.url.path, '/api/v1/admissions/applications');
      final body = jsonDecode(
        client.requestBodies[client.requests.indexOf(posts.first)]!,
      ) as Map<String, dynamic>;
      expect(body['applicant_first_name'], 'Asha');
      expect(body['applying_for_structure_id'], 'struct-g8');
      expect(body['academic_year_id'], 'year-1');
    });

    testWidgets('falls back to a linked child grade when the lists 403',
        (tester) async {
      final built = _recordingApi({
        '/api/v1/academics/structures': (_) => jsonResponse(
              errorBody(
                'identity.forbidden',
                'Permission academics.structure.read is required.',
              ),
              403,
            ),
        '/api/v1/institution/academic-years': (_) => jsonResponse(
              errorBody(
                'identity.forbidden',
                'Permission institution.profile.read is required.',
              ),
              403,
            ),
        '/api/v1/students': (_) =>
            jsonResponse(pageOf([_childJson()]), 200),
        '/api/v1/admissions/applications': (_) =>
            jsonResponse(_applicationJson(), 200),
      });
      final fallbackApi = built.api;
      _tallViewport(tester);
      await tester.pumpWidget(_wrap(AdmissionPage(apiClient: fallbackApi)));
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField).at(0), 'Asha');
      await tester.enterText(find.byType(TextField).at(1), 'Smoke');
      await tester.tap(find.text('Pick a date'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      await _tapContinue(tester);

      expect(find.text('Same grade as Riya Singh'), findsOneWidget);
      // The note carries the server message after the prefix, so
      // match the prefix as a substring.
      expect(
        find.textContaining('Not available for your role'),
        findsOneWidget,
      );
      await tester.tap(find.text('Same grade as Riya Singh'));
      await tester.pumpAndSettle();
      expect(_continueEnabled(tester, 'Continue'), isTrue);
    });
  });

  group('out-pass request flow', () {
    testWidgets('child, times, reason, review, real submit',
        (tester) async {
      final built = _recordingApi({
        '/api/v1/students': (_) =>
            jsonResponse(pageOf([_childJson()]), 200),
        '/api/v1/hostel/allocations': (_) =>
            jsonResponse(pageOf([_allocationJson()]), 200),
        '/api/v1/hostel/out-passes': (_) =>
            jsonResponse(_outPassJson(), 200),
      });
      final api = built.api;
      final client = built.client;
      _tallViewport(tester);
      await tester.pumpWidget(_wrap(OutPassRequestPage(apiClient: api)));
      await tester.pumpAndSettle();

      expect(_continueEnabled(tester, 'Continue'), isFalse);
      await tester.tap(find.text('Riya Singh'));
      await tester.pumpAndSettle();
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      await tester.tap(find.text('Pick a date and time').first);
      await tester.pumpAndSettle();
      await _confirmPickers(tester);
      await tester.tap(find.text('Pick a date and time').first);
      await tester.pumpAndSettle();
      await _confirmPickers(tester);
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      await tester.enterText(find.byType(TextField), 'Family function');
      await tester.pump();
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      expect(find.text('Family function'), findsWidgets);
      await _tapContinue(tester, 'Submit request');
      expect(
        find.text('Out-pass requested for Riya Singh.'),
        findsOneWidget,
      );

      final posts = client.requests
          .where((r) => r.method == 'POST')
          .toList(growable: false);
      expect(posts, hasLength(1));
      expect(posts.first.url.path, '/api/v1/hostel/out-passes');
      final body = jsonDecode(
        client.requestBodies[client.requests.indexOf(posts.first)]!,
      ) as Map<String, dynamic>;
      expect(body['student_id'], 'child-1');
      expect(body['allocation_id'], 'alloc-1');
      expect(body['reason'], 'Family function');
    });
  });

  group('apply leave flow', () {
    testWidgets('opens a real screen, validates, reviews, names the blocker',
        (tester) async {
      _mockClipboard();
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient({
          '/api/v1/students': (_) =>
              jsonResponse(pageOf([_childJson()]), 200),
        }),
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      _tallViewport(tester);
      await tester.pumpWidget(_wrap(LeavePage(apiClient: api)));
      await tester.pumpAndSettle();

      expect(_continueEnabled(tester, 'Continue'), isFalse);
      await tester.tap(find.text('Riya Singh'));
      await tester.pumpAndSettle();
      await _tapContinue(tester);

      await tester.tap(find.text('Pick a date').first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Pick a date').first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      await tester.enterText(find.byType(TextField), 'Family wedding');
      await tester.pump();
      await _tapContinue(tester);

      expect(find.text('Family wedding'), findsWidgets);
      expect(find.textContaining('cannot be filed from the app yet'),
          findsOneWidget);
      expect(find.widgetWithText(FilledButton, 'Copy summary'),
          findsOneWidget);
      await _tapContinue(tester, 'Copy summary');
      expect(find.text('Summary copied.'), findsOneWidget);
    });
  });

  group('link child flow', () {
    testWidgets('guardian record, details, review, copy request',
        (tester) async {
      _mockClipboard();
      final api = ApiClient(
        baseUrl: Uri.parse('http://localhost:8080'),
        httpClient: LenientFakeClient({
          '/api/v1/guardians': (_) => jsonResponse(
                pageOf([
                  {
                    'id': 'g-1',
                    'first_name': 'Riya',
                    'last_name': 'Singh',
                    'email': 'riya@example.school',
                  },
                ]),
                200,
              ),
        }),
        maxAttempts: 1,
      );
      api.csrfToken = 'csrf-1';
      _tallViewport(tester);
      await tester.pumpWidget(_wrap(LinkChildPage(apiClient: api)));
      await tester.pumpAndSettle();

      expect(find.text('Riya Singh'), findsOneWidget);
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      await tester.enterText(find.byType(TextField).at(0), 'ADM-42');
      await tester.enterText(find.byType(TextField).at(1), 'Asha');
      await tester.enterText(find.byType(TextField).at(2), 'Smoke');
      await tester.pump();
      expect(_continueEnabled(tester, 'Continue'), isTrue);
      await _tapContinue(tester);

      expect(find.text('ADM-42'), findsOneWidget);
      expect(find.textContaining('cannot link a child themselves yet'),
          findsOneWidget);
      await _tapContinue(tester, 'Copy request');
      expect(find.text('Request copied.'), findsOneWidget);
    });
  });

  group('onboarding flow', () {
    testWidgets('account, school, children, alerts toggle, done',
        (tester) async {
      final built = buildAuth(['parent']);
      final auth = built.auth;
      await auth.login(
        identifier: 'parent@smoke.test',
        password: 'smoke-test-only',
      );
      final recorded = _recordingApi({
        '/api/v1/students': (_) =>
            jsonResponse(pageOf([_childJson()]), 200),
        '/api/v1/notifications/preferences': (request) {
          if (request.method == 'PATCH') {
            return jsonResponse(_prefsJson(pushEnabled: true), 200);
          }
          return jsonResponse(_prefsJson(), 200);
        },
      });
      final api = recorded.api;
      final client = recorded.client;
      final router = GoRouter(
        initialLocation: '/',
        routes: [
          GoRoute(
            path: '/',
            builder: (context, state) =>
                OnboardingPage(apiClient: api, auth: auth),
          ),
          GoRoute(
            path: '/home',
            builder: (context, state) => const Text('Home'),
          ),
        ],
      );
      _tallViewport(tester);
      await tester.pumpWidget(
        MaterialApp.router(
          theme: schoolThemeDataFor(SchoolThemeMode.lavender),
          routerConfig: router,
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Riya Singh'), findsWidgets);
      expect(find.text('riya@example.school'), findsOneWidget);
      await _tapContinue(tester);
      expect(find.text('Greenwood High'), findsOneWidget);
      await _tapContinue(tester);
      expect(find.text('Riya Singh'), findsWidgets);
      await _tapContinue(tester);
      expect(find.text('Push alerts'), findsOneWidget);
      final pushSwitch = tester.widget<Switch>(
        find.byType(Switch),
      );
      expect(pushSwitch.value, isFalse);
      await tester.tap(find.byType(Switch));
      await tester.pumpAndSettle();
      expect(
        client.requests.any(
          (r) =>
              r.method == 'PATCH' &&
              r.url.path == '/api/v1/notifications/preferences',
        ),
        isTrue,
      );
      await _tapContinue(tester, 'Done');
      expect(find.text('Home'), findsOneWidget);
    });
  });

  group('post notice sheet', () {
    testWidgets('opens a real form, validates, names why it cannot send',
        (tester) async {
      _tallViewport(tester);
      await tester.pumpWidget(_wrap(
        Builder(
          builder: (context) => FilledButton(
            onPressed: () => showPostNoticeSheet(context),
            child: const Text('Open notice'),
          ),
        ),
      ));
      await tester.tap(find.text('Open notice'));
      await tester.pumpAndSettle();

      expect(find.text('Post notice'), findsWidgets);
      // Until a title and body are entered the button names what
      // is missing; once they are, it reads "Post notice" — but
      // it stays disabled either way (see the sheet).
      var postButton = find.widgetWithText(
        FilledButton,
        'Post notice — add a title and notice first',
      );
      expect(postButton, findsOneWidget);
      expect(tester.widget<FilledButton>(postButton).onPressed, isNull);

      await tester.enterText(find.byType(TextField).at(0), 'PTM moved');
      await tester.enterText(find.byType(TextField).at(1), 'Saturday 10am');
      await tester.pump();
      postButton = find.widgetWithText(FilledButton, 'Post notice');
      expect(postButton, findsOneWidget);
      expect(tester.widget<FilledButton>(postButton).onPressed, isNull);
      expect(find.textContaining('communication.conversation.manage'),
          findsOneWidget);
    });
  });
}
