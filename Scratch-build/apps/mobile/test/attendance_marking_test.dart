import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/features/staff/attendance_marking_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' show LenientFakeClient, studentJson;
import 'chat_repository_test.dart' show pageOf;
import 'test_client.dart';

const _long = 'Venkata Satyanarayana Subrahmanyeswara Raghunathan Iyer';

/// Opens marking for a class of (id, name, roll) given in join order.
Future<LenientFakeClient> _open(
  WidgetTester t,
  List<(String, String, String?)> pupils, {
  double textScale = 1,
  double width = 402,
}) async {
  t.view.physicalSize = Size(width, 874);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final client = LenientFakeClient({
    '/api/v1/academics/structures': (_) => jsonResponse(
      pageOf([
        {'id': 'c', 'name': '7-A', 'kind': 'section', 'code': 'G7-A'},
      ]),
      200,
    ),
    '/api/v1/attendance/sessions': (_) => jsonResponse(
      pageOf([
        {
          'id': 'se',
          'structure_id': 'c',
          'date': '2026-12-24',
          'starts_at': '09:00',
          'status': 'open',
        },
      ]),
      200,
    ),
    '/api/v1/attendance/sessions/se/records': (_) =>
        jsonResponse(pageOf([]), 200),
    '/api/v1/academics/structures/c/roster': (_) => jsonResponse(
      pageOf([
        for (final (id, _, _) in pupils)
          {
            'id': 'r-$id',
            'structure_id': 'c',
            'student_id': id,
            'academic_year_id': 'y',
            'status': 'active',
          },
      ]),
      200,
    ),
    '/api/v1/students': (_) => jsonResponse(
      pageOf([
        for (final (id, name, roll) in pupils)
          {
            ...studentJson(id: id, firstName: name, lastName: ''),
            'roll_number': roll,
          },
      ]),
      200,
    ),
  });
  await t.pumpWidget(
    MaterialApp(
      theme: schoolThemeDataFor(SchoolThemeMode.lavender),
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(
          context,
        ).copyWith(textScaler: TextScaler.linear(textScale)),
        child: child!,
      ),
      home: Scaffold(
        body: AttendanceMarkingPage(
          apiClient: ApiClient(
            baseUrl: Uri.parse('http://localhost:8080'),
            httpClient: client,
            maxAttempts: 1,
          ),
          initialStructureId: 'c',
          showTitle: false,
        ),
      ),
    ),
  );
  await t.pumpAndSettle();
  return client;
}

/// Student names on screen, top to bottom.
List<String> _order(WidgetTester t, List<String> names) => [...names]
  ..sort(
    (a, b) =>
        t.getTopLeft(find.text(a)).dy.compareTo(t.getTopLeft(find.text(b)).dy),
  );

Finder _mark(String name, String word) => find.bySemanticsLabel('$name $word');

void main() {
  testWidgets('the only register today opens by itself, in roll order', (
    t,
  ) async {
    final client = await _open(t, [
      ('a', 'Asha', '10'),
      ('b', 'Bela', '2'),
      ('c1', 'Chand', '01'),
    ]);
    expect(find.text('Roll'), findsOneWidget);
    expect(_order(t, ['Asha', 'Bela', 'Chand']), ['Chand', 'Bela', 'Asha']);
    expect(find.text('10'), findsOneWidget);
    // One request for the class, not one per student.
    expect(
      client.requests.where((u) => u.path.startsWith('/api/v1/students')),
      hasLength(1),
    );
  });

  testWidgets('a student without a roll number gets a dash and comes last', (
    t,
  ) async {
    await _open(t, [
      ('a', 'Zoya', null),
      ('b', 'Bela', '26'),
      ('d', 'Asha', ''),
    ]);
    expect(_order(t, ['Zoya', 'Bela', 'Asha']), ['Bela', 'Asha', 'Zoya']);
    expect(find.text('26'), findsOneWidget);
    expect(find.text('–'), findsNWidgets(2));
  });

  testWidgets('a long roll number goes under the name', (t) async {
    await _open(t, [('a', 'Asha', '2026-7A-001'), ('b', 'Bela', null)]);
    expect(find.text('Roll 2026-7A-001'), findsOneWidget);
    expect(find.text('No roll number'), findsOneWidget);
  });

  testWidgets('mark the exceptions, then everyone else: the absent mark '
      'stays, and the review lists it', (t) async {
    await _open(t, [
      ('a', 'Asha', '1'),
      ('b', 'Bela', '2'),
      ('d', 'Chand', '3'),
    ]);
    expect(find.text('Mark all present'), findsOneWidget);
    await t.tap(_mark('Bela', 'Absent'));
    await t.pumpAndSettle();
    await t.tap(find.text('Mark the other 2 present'));
    await t.pumpAndSettle();
    await t.tap(find.text('Review · 1 absent'));
    await t.pumpAndSettle();
    expect(find.text('Not present'), findsOneWidget);
    expect(find.text('Bela'), findsOneWidget);
    expect(find.text('Asha'), findsNothing);
    // Corrected on the spot; the row stays so it can be undone.
    await t.tap(_mark('Bela', 'Late'));
    await t.pumpAndSettle();
    expect(find.text('Bela'), findsOneWidget);
    expect(find.text('Submit attendance'), findsOneWidget);
  });

  for (final (scale, width) in [(1.0, 402.0), (1.0, 320.0), (2.0, 402.0)]) {
    testWidgets('a long name is shown whole at ${scale}x on ${width}pt', (
      t,
    ) async {
      await _open(
        t,
        [('a', _long, '1'), ('b', 'Bela', '2')],
        textScale: scale,
        width: width,
      );
      expect(t.takeException(), isNull);
      final text = t.renderObject(find.text(_long)) as dynamic;
      expect(text.didExceedMaxLines, isFalse);
      final name = t.getRect(find.text(_long));
      final pill = t.getRect(_mark(_long, 'Present'));
      expect(name.overlaps(pill), isFalse);
      expect(pill.width, greaterThanOrEqualTo(44));
      expect(pill.height, greaterThanOrEqualTo(44));
      expect(t.getRect(_mark(_long, 'Late')).right, lessThanOrEqualTo(width));
      // The next student starts below the whole of it.
      expect(
        t.getTopLeft(find.text('Bela')).dy,
        greaterThanOrEqualTo(name.bottom),
      );
    });
  }
}
