import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' show BaseRequest, Request, StreamedResponse;
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/staff/attendance_marking_page.dart';
import 'package:school_platform/features/staff/marks_entry_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient, studentJson;
import 'chat_repository_test.dart' show pageOf;
import 'test_client.dart';

Map<String, dynamic> _roster(String id) => {
  'id': 'r-$id',
  'structure_id': 'struct-1',
  'student_id': id,
  'academic_year_id': 'y',
  'status': 'active',
};

Map<String, dynamic> _assessment(String id, String title) => {
  'id': id,
  'structure_id': 'struct-1',
  'subject_id': 's',
  'kind': 'unit_test',
  'status': 'draft',
  'max_marks': 50,
  'held_on': '2026-12-20',
  'title': title,
};

ApiClient _api(LenientFakeClient http) =>
    ApiClient(baseUrl: Uri.parse('http://localhost:8080'), httpClient: http);

Widget _app(Widget page) => MaterialApp(
  theme: schoolThemeDataFor(SchoolThemeMode.lavender),
  home: Scaffold(body: page),
);

class _Recorder extends LenientFakeClient {
  _Recorder(super.handlers);

  Map<String, dynamic>? sent;

  @override
  Future<StreamedResponse> send(BaseRequest request) {
    if (request is Request && request.method == 'POST') {
      sent = jsonDecode(request.body) as Map<String, dynamic>;
    }
    return super.send(request);
  }
}

void main() {
  testWidgets('Retry never shows one test\'s marks under another', (t) async {
    var fails = true;
    final http = LenientFakeClient({
      '/api/v1/assessment/assessments': (_) => jsonResponse(
        pageOf([
          _assessment('a', 'Unit test 1'),
          _assessment('b', 'Unit test 2'),
        ]),
        200,
      ),
      '/api/v1/academics/structures/struct-1/roster': (_) =>
          jsonResponse(pageOf([_roster('child-1')]), 200),
      '/api/v1/assessment/assessments/a/marks': (_) => jsonResponse(
        pageOf([
          {
            'id': 'm',
            'assessment_id': 'a',
            'student_id': 'child-1',
            'absent': false,
            'corrected': false,
            'marks': 41,
          },
        ]),
        200,
      ),
      '/api/v1/assessment/assessments/b/marks': (_) => fails
          ? jsonResponse(errorBody('platform.internal', 'Failed.'), 500)
          : jsonResponse(pageOf([]), 200),
      '/api/v1/students': (_) => jsonResponse(pageOf([studentJson()]), 200),
    });
    await t.pumpWidget(
      _app(MarksEntryPage(apiClient: _api(http), classId: 'struct-1')),
    );
    await t.pumpAndSettle();
    await t.tap(find.text('Unit test 1'));
    await t.pumpAndSettle();
    expect(find.text('41'), findsOneWidget);
    await t.tap(find.text('Choose another assessment'));
    await t.pumpAndSettle();
    await t.tap(find.text('Unit test 2'));
    await t.pumpAndSettle();
    fails = false;
    await t.tap(find.text('Retry'));
    await t.pumpAndSettle();
    expect(find.text('Unit test 2'), findsOneWidget);
    expect(find.text('41'), findsNothing);
  });

  testWidgets('marks entry: roll order, and A sends absent for the right '
      'student', (t) async {
    t.view.physicalSize = const Size(402, 874);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final http = _Recorder({
      '/api/v1/assessment/assessments': (_) =>
          jsonResponse(pageOf([_assessment('a', 'Unit test 1')]), 200),
      '/api/v1/academics/structures/struct-1/roster': (_) =>
          jsonResponse(pageOf([_roster('ten'), _roster('two')]), 200),
      '/api/v1/assessment/assessments/a/marks': (_) =>
          jsonResponse(pageOf([]), 200),
      '/api/v1/students': (_) => jsonResponse(
        pageOf([
          {
            ...studentJson(id: 'ten', firstName: 'Asha', lastName: 'Rao'),
            'roll_number': '10',
          },
          {
            ...studentJson(id: 'two', firstName: 'Zoya', lastName: 'Khan'),
            'roll_number': '2',
          },
        ]),
        200,
      ),
    });
    await t.pumpWidget(
      _app(MarksEntryPage(apiClient: _api(http), classId: 'struct-1')),
    );
    await t.pumpAndSettle();
    await t.tap(find.text('Unit test 1'));
    await t.pumpAndSettle();
    expect(find.text('10'), findsOneWidget);
    expect(
      t.getTopLeft(find.text('Zoya Khan')).dy,
      lessThan(t.getTopLeft(find.text('Asha Rao')).dy),
    );
    await t.enterText(find.byType(TextField).first, '41');
    await t.tap(find.bySemanticsLabel('Asha Rao Absent'));
    await t.pumpAndSettle();
    await t.tap(find.text('Save marks'));
    await t.pumpAndSettle();
    expect(http.sent!['marks'], [
      {'student_id': 'two', 'marks': 41},
      {'student_id': 'ten', 'absent': true},
    ]);
  });

  testWidgets('enter marks lists open tests of my classes only', (t) async {
    final asked = <String?>[];
    final http = LenientFakeClient({
      '/api/v1/assessment/assessments': (uri) {
        final status = uri.queryParameters['status'];
        asked.add(status);
        return jsonResponse(
          pageOf([
            if (status == 'marks_open') ...[
              _assessment('a', 'Unit test 1'),
              {..._assessment('b', 'Not mine'), 'structure_id': 'struct-2'},
            ],
          ]),
          200,
        );
      },
      '/api/v1/academics/structures': (_) => jsonResponse(
        pageOf([
          {'id': 'struct-1', 'name': 'Grade 7-A', 'kind': 'section'},
        ]),
        200,
      ),
      '/api/v1/timetable': (_) => jsonResponse(
        pageOf([
          {
            'id': 's',
            'structure_id': 'struct-1',
            'subject_id': 'x',
            'staff_user_id': 'me',
            'day_of_week': 1,
            'starts_at': '09:00',
            'ends_at': '09:45',
            'status': 'active',
          },
        ]),
        200,
      ),
    });
    await t.pumpWidget(
      _app(MarksEntryPage(apiClient: _api(http), staffUserId: 'me')),
    );
    await t.pumpAndSettle();
    expect(find.text('Unit test 1'), findsOneWidget);
    expect(find.textContaining('Grade 7-A'), findsOneWidget);
    expect(find.text('Not mine'), findsNothing);
    expect(asked, unorderedEquals(['draft', 'marks_open', 'moderated']));
  });

  testWidgets('attendance names a student missing from the first page', (
    t,
  ) async {
    t.view.physicalSize = const Size(402, 874);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final http = LenientFakeClient({
      '/api/v1/academics/structures': (_) => jsonResponse(
        pageOf([
          {
            'id': 'struct-1',
            'name': '8-A',
            'grade': '8',
            'section': 'A',
            'academic_year_id': 'y',
            'status': 'active',
          },
        ]),
        200,
      ),
      '/api/v1/attendance/sessions': (_) => jsonResponse(
        pageOf([
          {
            'id': 'sess',
            'structure_id': 'struct-1',
            'date': '2026-12-24',
            'starts_at': '09:00',
            'status': 'open',
          },
        ]),
        200,
      ),
      '/api/v1/attendance/sessions/sess/records': (_) =>
          jsonResponse(pageOf([]), 200),
      '/api/v1/academics/structures/struct-1/roster': (_) =>
          jsonResponse(pageOf([_roster('child-1'), _roster('child-51')]), 200),
      '/api/v1/students': (_) => jsonResponse(pageOf([studentJson()]), 200),
      '/api/v1/students/child-51': (_) => jsonResponse(
        studentJson(id: 'child-51', firstName: 'Diya', lastName: 'Rao'),
        200,
      ),
    });
    await t.pumpWidget(
      _app(
        AttendanceMarkingPage(
          apiClient: _api(http),
          initialStructureId: 'struct-1',
          initialPeriod: '09:00',
          showTitle: false,
        ),
      ),
    );
    for (var i = 0; i < 5; i++) {
      await t.pump(const Duration(seconds: 1));
    }
    expect(find.text('Diya Rao'), findsOneWidget);
  });
}
