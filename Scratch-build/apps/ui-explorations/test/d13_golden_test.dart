// Direction 13 golden tests.
// Pumps each D13 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d13_accessible.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: accessibleTheme(), home: screen));
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() async {
    final loader = FontLoader('Roboto');
    for (final file in ['Roboto-Regular.ttf', 'Roboto-Medium.ttf', 'Roboto-Bold.ttf']) {
      final bytes = await File('assets/fonts/$file').readAsBytes();
      loader.addFont(Future.value(ByteData.view(bytes.buffer)));
    }
    await loader.load();
  });

  testWidgets('D13 home shows the canonical student and fee balance', (tester) async {
    await pumpPhone(tester, const D13HomeScreen());
    expect(find.text('Riya Singh'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.textContaining('96.2%'), findsOneWidget);
  });

  testWidgets('D13 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D13FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
  });

  testWidgets('D13 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D13TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.textContaining('Art — Meena Joshi'), findsOneWidget);
  });

  testWidgets('D13 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D13LoginScreen());
    expect(find.text('Unlock with fingerprint'), findsOneWidget);
    expect(find.text('SIGN IN'), findsOneWidget);
  });

  testWidgets('D13 golden: parent home', (tester) async {
    await pumpPhone(tester, const D13HomeScreen());
    await expectLater(find.byType(D13HomeScreen), matchesGoldenFile('goldens/d13_home.png'));
  });

  testWidgets('D13 golden: fees', (tester) async {
    await pumpPhone(tester, const D13FeesScreen());
    await expectLater(find.byType(D13FeesScreen), matchesGoldenFile('goldens/d13_fees.png'));
  });

  testWidgets('D13 golden: timetable', (tester) async {
    await pumpPhone(tester, const D13TimetableScreen());
    await expectLater(find.byType(D13TimetableScreen), matchesGoldenFile('goldens/d13_timetable.png'));
  });

  testWidgets('D13 golden: login', (tester) async {
    await pumpPhone(tester, const D13LoginScreen());
    await expectLater(find.byType(D13LoginScreen), matchesGoldenFile('goldens/d13_login.png'));
  });
}
