import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:school_platform/core/navigation/app_role.dart';
import 'package:school_platform/core/navigation/app_router.dart';
import 'package:school_platform/core/network/api_client.dart';
import 'package:school_platform/core/ui/pickers.dart';
import 'package:school_platform/features/academics/class_timetable.dart';
import 'package:school_platform/features/academics/timetable_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart';
import 'finance_repository_test.dart' show pageOf;
import 'test_client.dart';

const _names = ['Aarav', 'Diya', 'Kabir', 'Meera', 'Vihaan'];

Widget _host(Widget child, {double width = 390, double textScale = 1}) =>
    MaterialApp(
      theme: schoolThemeDataFor(SchoolThemeMode.lavender),
      home: MediaQuery(
        data: MediaQueryData(
          size: Size(width, 800),
          textScaler: TextScaler.linear(textScale),
        ),
        child: Scaffold(
          body: Center(
            child: SizedBox(width: width, child: child),
          ),
        ),
      ),
    );

Widget _switch(int n, String selected, ValueChanged<String> onSelect) =>
    ChildSwitch(
      children: [
        for (var i = 0; i < n; i++) (id: 'c$i', name: '${_names[i]} Sharma'),
      ],
      selectedId: selected,
      onSelect: onSelect,
    );

void main() {
  group('ChildSwitch', () {
    for (final (names, labels) in [
      (
        ['Mohammed Ali Khan', 'Mohammed Omar Khan', 'Mohammed Zaid Khan'],
        ['Ali', 'Omar', 'Zaid'],
      ),
      (['Ali Raza', 'Mohammed Ali'], ['Ali', 'Mohammed']),
      (['Asha Devi Rao', 'Asha Rao'], ['Devi', 'Asha Rao']),
    ]) {
      testWidgets('tells ${names.join(' / ')} apart', (t) async {
        await t.pumpWidget(
          MaterialApp(
            home: Scaffold(
              body: ChildSwitch(
                children: [
                  for (final (i, n) in names.indexed) (id: '$i', name: n),
                ],
                selectedId: '0',
                onSelect: (_) {},
              ),
            ),
          ),
        );
        await t.pumpAndSettle();
        for (final label in labels) {
          expect(find.text(label), findsOneWidget);
          final text = t.renderObject(find.text(label)) as dynamic;
          expect(text.didExceedMaxLines, isFalse, reason: label);
        }
        expect(t.takeException(), isNull);
      });
    }

    for (final (n, scale) in [
      (2, 1.0),
      (3, 1.0),
      (3, 2.0),
      (5, 1.0),
      (5, 2.0),
    ]) {
      testWidgets('$n children at text scale $scale do not overflow', (
        tester,
      ) async {
        await tester.pumpWidget(
          _host(_switch(n, 'c0', (_) {}), width: 320, textScale: scale),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('five keep whole names and bring the chosen one into view', (
      tester,
    ) async {
      var selected = 'c0';
      await tester.pumpWidget(
        _host(
          StatefulBuilder(
            builder: (context, set) =>
                _switch(5, selected, (id) => set(() => selected = id)),
          ),
        ),
      );
      await tester.pumpAndSettle();
      final last = find.bySemanticsLabel('Show Vihaan Sharma');
      expect(tester.getRect(last).left, greaterThan(300), reason: 'scrolled');
      await tester.drag(find.byType(ChildSwitch), const Offset(-400, 0));
      await tester.pumpAndSettle();
      await tester.tap(last);
      await tester.pumpAndSettle();
      expect(selected, 'c4');
      expect(tester.getRect(last).right, lessThanOrEqualTo(595));
      final text = tester.renderObject(find.text('Vihaan')) as dynamic;
      expect(text.didExceedMaxLines, isFalse);
    });

    testWidgets('opens with a late child already in view', (tester) async {
      await tester.pumpWidget(_host(_switch(5, 'c4', (_) {})));
      await tester.pumpAndSettle();
      final box = tester.getRect(find.byType(ChildSwitch));
      final chosen = tester.getRect(
        find.bySemanticsLabel('Show Vihaan Sharma'),
      );
      expect(chosen.right, lessThanOrEqualTo(box.right));
    });
  });

  testWidgets('SheetDropdown opens a sheet, searches and returns the pick', (
    tester,
  ) async {
    String? value = 's1';
    await tester.pumpWidget(
      _host(
        StatefulBuilder(
          builder: (context, set) => SheetDropdown<String?>(
            label: 'Student',
            value: value,
            options: [
              (null, 'Anyone'),
              for (var i = 1; i < 12; i++) ('s$i', 'Student $i'),
            ],
            onChanged: (v) => set(() => value = v),
          ),
        ),
      ),
    );
    await tester.tap(find.bySemanticsLabel('Student: Student 1'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), 'nobody');
    await tester.pumpAndSettle();
    expect(find.textContaining('No match'), findsOneWidget);
    await tester.enterText(find.byType(TextField), 'anyone');
    await tester.pumpAndSettle();
    await tester.tap(find.text('Anyone'));
    await tester.pumpAndSettle();
    expect(value, isNull);
    expect(find.text('Anyone'), findsOneWidget);

    // Closing the sheet changes nothing.
    await tester.tap(find.bySemanticsLabel('Student: Anyone'));
    await tester.pumpAndSettle();
    await tester.tapAt(const Offset(10, 10));
    await tester.pumpAndSettle();
    expect(value, isNull);
  });

  test('upNext skips finished days, weekends and empty weeks', () {
    ClassPeriod p(int day, String start, String end) =>
        ClassPeriod(day: day, start: start, end: end, subject: 'Maths');
    final week = ClassTimetable(
      periods: [
        p(5, '10:00', '10:45'),
        p(5, '09:00', '09:45'),
        p(1, '09:00', '09:45'),
      ],
    );
    // 25 Dec 2026 is a Friday.
    UpNext at(int day, int hour, [int minute = 0]) =>
        week.upNext(DateTime(2026, 12, day, hour, minute))!;
    expect((at(25, 8).when, at(25, 8).index), ('Next', 0));
    expect((at(25, 9, 15).when, at(25, 9, 15).live), ('Now', true));
    expect(at(25, 9, 15).progress(DateTime(2026, 12, 25, 9, 15)), 15 / 45);
    expect((at(25, 9, 50).when, at(25, 9, 50).index), ('Next', 1));
    expect((at(25, 12).when, at(25, 12).day), ('Monday', 1));
    expect(at(27, 12).when, 'Tomorrow');
    expect(at(24, 20).when, 'Tomorrow');
    expect(const ClassTimetable().upNext(DateTime(2026, 12, 25)), isNull);
  });

  testWidgets('a child chosen on Learning is the child on Home and Pay', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(800, 1400);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);
    final built = buildAuth(['parent']);
    await built.auth.login(identifier: 'riya@example.school', password: 'x');
    final handlers = pageHandlers();
    http.Response week(String subject, String className) => jsonResponse({
      'student_id': 'x',
      'class_name': className,
      'data': [
        for (var day = 1; day <= 7; day++)
          {
            'id': 'p$day',
            'day_of_week': day,
            'starts_at': '08:00',
            'ends_at': '08:45',
            'subject_name': subject,
            'teacher_name': 'Tara Teacher',
            'room': 'Room 7',
          },
      ],
    }, 200);
    handlers['/api/v1/timetable/students/child-1'] = (_) =>
        week('English', 'Grade 8-A');
    handlers['/api/v1/timetable/students/child-2'] = (_) =>
        week('Science', 'Grade 7-A');
    handlers['/api/v1/finance/invoices'] = (_) =>
        jsonResponse(pageOf(<Map<String, dynamic>>[]), 200);
    final client = LenientFakeClient(handlers);
    final router = buildAppRouter(
      depsFor(
        auth: built.auth,
        repo: built.repo,
        store: built.store,
        pagesClient: client,
      ),
      role: AppRole.family,
      initialLocation: '/home',
    );
    await tester.pumpWidget(MaterialApp.router(routerConfig: router));
    await tester.pumpAndSettle();
    expect(find.text('English'), findsOneWidget);
    expect(find.textContaining('Grade 8-A'), findsOneWidget);

    await tester.tap(find.bySemanticsLabel('Fees'));
    await tester.pumpAndSettle();
    await tester.tap(find.bySemanticsLabel('Learning'));
    await tester.pumpAndSettle();
    await tester.tap(find.bySemanticsLabel(RegExp('^Show Aarav')));
    await tester.pumpAndSettle();
    expect(find.text('Science'), findsOneWidget);
    expect(find.textContaining('Tara Teacher'), findsOneWidget);

    client.requests.clear();
    await tester.tap(find.bySemanticsLabel('Home'));
    await tester.pumpAndSettle();
    expect(find.text('Science'), findsOneWidget);
    expect(find.textContaining('Grade 7-A'), findsOneWidget);
    await tester.tap(find.bySemanticsLabel('Fees'));
    await tester.pumpAndSettle();
    final chosen = tester.getSemantics(
      find.bySemanticsLabel(RegExp('^Show Aarav')),
    );
    expect('${chosen.flagsCollection.isSelected}', contains('isTrue'));
  });

  testWidgets('a teacher sees their own periods with class names', (
    tester,
  ) async {
    final handlers = pageHandlers();
    handlers['/api/v1/academics/subjects'] = (_) => jsonResponse(
      pageOf([
        {'id': 'subj-1', 'name': 'Science'},
      ]),
      200,
    );
    handlers['/api/v1/academics/structures'] = (_) => jsonResponse(
      pageOf([
        {'id': 'struct-1', 'name': 'Grade 7-A', 'kind': 'section'},
      ]),
      200,
    );
    final client = LenientFakeClient(handlers);
    await tester.pumpWidget(
      _host(
        TimetablePage(
          apiClient: ApiClient(
            baseUrl: Uri.parse('http://localhost:8080'),
            httpClient: client,
          ),
          staffUserId: 'teacher-1',
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Science'), findsOneWidget);
    expect(find.text('Room 8-A · Grade 7-A'), findsOneWidget);
    expect(
      client.requests
          .firstWhere((u) => u.path == '/api/v1/timetable')
          .queryParameters['staff_user_id'],
      'teacher-1',
    );
  });
}
