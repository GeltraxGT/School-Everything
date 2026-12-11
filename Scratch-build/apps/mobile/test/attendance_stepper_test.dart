import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/ui/ui.dart';
import 'package:school_platform/features/staff/attendance_marking_page.dart';

class _Client extends http.BaseClient {
  _Client({this.noSessions = false, this.createStatus = 201});

  /// Sessions listing is empty until one is created.
  final bool noSessions;
  final int createStatus;
  final List<String> created = [];

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    final path = request.url.path;
    if (request.method == 'POST' && path == '/api/v1/attendance/sessions') {
      created.add((request as http.Request).body);
      final body = createStatus == 201
          ? {
              'id': 'se-new',
              'structure_id': 'st-8a',
              'timetable_slot_id': 'slot-1',
              'date': '2026-12-10',
              'starts_at': '09:00',
              'status': 'open',
            }
          : {
              'error': {
                'code': 'identity.forbidden',
                'module': 'identity',
                'message': 'Permission academics.timetable.manage is required.',
              },
            };
      return http.StreamedResponse(
        Stream.value(utf8.encode(jsonEncode(body))),
        createStatus,
        headers: {'content-type': 'application/json'},
      );
    }
    Object body = {'data': []};
    if (path == '/api/v1/academics/structures') {
      body = {
        'data': [
          {
            'id': 'st-8a',
            'name': 'Grade 8-A',
            'kind': 'section',
            'code': 'G8-A',
          },
        ],
      };
    } else if (path == '/api/v1/attendance/sessions') {
      body = noSessions
          ? {'data': []}
          : {
              'data': [
                {
                  'id': 'se1',
                  'structure_id': 'st-8a',
                  'date': '2026-12-10',
                  'starts_at': '09:00',
                  'status': 'open',
                },
              ],
            };
    } else if (path == '/api/v1/academics/structures/st-8a/roster') {
      body = {
        'data': [
          for (final i in [1, 2])
            {
              'id': 'r$i',
              'structure_id': 'st-8a',
              'student_id': 's$i',
              'academic_year_id': 'y',
              'status': 'active',
            },
        ],
      };
    } else if (path == '/api/v1/students') {
      body = {
        'data': [
          for (final i in [1, 2])
            {
              'id': 's$i',
              'first_name': 'Student$i',
              'last_name': 'X',
              'enrollment_status': 'active',
            },
        ],
      };
    }
    return http.StreamedResponse(
      Stream.value(utf8.encode(jsonEncode(body))),
      200,
      headers: {'content-type': 'application/json'},
    );
  }
}

Widget _app(Widget child) => MaterialApp(home: Scaffold(body: child));

ApiClient _api(http.Client c) => ApiClient(
  baseUrl: Uri.parse('http://localhost:8080'),
  httpClient: c,
  maxAttempts: 1,
);

void main() {
  testWidgets('no session today: opens one for the tapped slot, then shows '
      'the roster', (tester) async {
    tester.view.physicalSize = const Size(780, 1688);
    tester.view.devicePixelRatio = 2.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    final client = _Client(noSessions: true);
    await tester.pumpWidget(
      _app(
        AttendanceMarkingPage(
          apiClient: _api(client),
          initialStructureId: 'st-8a',
          initialPeriod: '09:00',
          initialSlotId: 'slot-1',
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(client.created, hasLength(1));
    final sent = jsonDecode(client.created.single) as Map<String, dynamic>;
    expect(sent['structure_id'], 'st-8a');
    expect(sent['timetable_slot_id'], 'slot-1');
    expect(sent['starts_at'], '09:00');
    expect(find.text('Mark all present'), findsOneWidget);
    expect(find.textContaining('No sessions scheduled'), findsNothing);
  });

  testWidgets('opening the session is refused: friendly message, no raw '
      'permission code', (tester) async {
    tester.view.physicalSize = const Size(780, 1688);
    tester.view.devicePixelRatio = 2.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    await tester.pumpWidget(
      _app(
        AttendanceMarkingPage(
          apiClient: _api(_Client(noSessions: true, createStatus: 403)),
          initialStructureId: 'st-8a',
          initialPeriod: '09:00',
          initialSlotId: 'slot-1',
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.textContaining('Ask your school admin'), findsOneWidget);
    expect(find.textContaining('academics.'), findsNothing);
  });

  testWidgets('period pre-selects the session, lands on Mark; Review '
      'enables once every student is marked', (tester) async {
    tester.view.physicalSize = const Size(780, 1688);
    tester.view.devicePixelRatio = 2.0;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    final api = ApiClient(
      baseUrl: Uri.parse('http://localhost:8080'),
      httpClient: _Client(),
      maxAttempts: 1,
    );
    await tester.pumpWidget(
      _app(
        AttendanceMarkingPage(
          apiClient: api,
          initialStructureId: 'st-8a',
          initialPeriod: '09:00',
        ),
      ),
    );
    await tester.pumpAndSettle();

    // Step 2 (Mark) is active.
    expect(find.text('Mark every student to review'), findsOneWidget);
    FilledButton pill() =>
        tester.widget<FilledButton>(find.byType(FilledButton));
    expect(pill().onPressed, isNull);

    await tester.tap(find.text('Mark all present'));
    await tester.pumpAndSettle();
    expect(find.text('Review 2 present · 0 absent'), findsOneWidget);
    expect(pill().onPressed, isNotNull);

    await tester.tap(find.byType(FilledButton));
    await tester.pumpAndSettle();
    expect(find.text('Submit attendance'), findsOneWidget);
  });

  testWidgets('VerticalStepper: active step is selected; dock items are '
      '>= 44pt', (tester) async {
    await tester.pumpWidget(
      _app(
        Column(
          children: [
            const VerticalStepper(
              steps: [
                VerticalStep(title: 'One', state: VerticalStepState.complete),
                VerticalStep(title: 'Two', state: VerticalStepState.active),
                VerticalStep(title: 'Three'),
              ],
            ),
            ActionDock(
              items: [
                for (final l in ['Crop', 'Retake', 'Rename', 'Upload'])
                  ActionDockItem(icon: Icons.crop, label: l, onTap: () {}),
              ],
            ),
          ],
        ),
      ),
    );
    await tester.pumpAndSettle();
    final handle = tester.ensureSemantics();
    final node = tester.getSemantics(find.text('Two'));
    expect(
      node.getSemanticsData().flagsCollection.isSelected.toBoolOrNull(),
      isTrue,
    );
    expect(
      tester
          .getSemantics(find.text('Three'))
          .getSemanticsData()
          .flagsCollection
          .isSelected
          .toBoolOrNull(),
      isNot(true),
    );
    expect(find.byType(Pressable), findsNWidgets(4));
    for (final e in find.byType(Pressable).evaluate()) {
      final size = tester.getSize(find.byWidget(e.widget));
      expect(size.width, greaterThanOrEqualTo(44));
      expect(size.height, greaterThanOrEqualTo(44));
    }
    handle.dispose();
  });
}
