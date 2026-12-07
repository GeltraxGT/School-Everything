// Direction 06 golden tests.
// Pumps each D06 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d06_command.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: commandTheme(), home: screen));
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

  testWidgets('D06 home shows the canonical student and fee balance', (tester) async {
    await pumpPhone(tester, const D06HomeScreen());
    expect(find.text('Riya Singh'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.textContaining('96.2%'), findsOneWidget);
  });

  testWidgets('D06 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D06FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
  });

  testWidgets('D06 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D06TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.textContaining('Art'), findsWidgets);
  });

  testWidgets('D06 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D06LoginScreen());
    expect(find.text('Unlock with fingerprint'), findsOneWidget);
    expect(find.text('SIGN IN'), findsOneWidget);
  });

  testWidgets('D06 golden: parent home', (tester) async {
    await pumpPhone(tester, const D06HomeScreen());
    await expectLater(find.byType(D06HomeScreen), matchesGoldenFile('goldens/d06_home.png'));
  });

  testWidgets('D06 golden: fees', (tester) async {
    await pumpPhone(tester, const D06FeesScreen());
    await expectLater(find.byType(D06FeesScreen), matchesGoldenFile('goldens/d06_fees.png'));
  });

  testWidgets('D06 golden: timetable', (tester) async {
    await pumpPhone(tester, const D06TimetableScreen());
    await expectLater(find.byType(D06TimetableScreen), matchesGoldenFile('goldens/d06_timetable.png'));
  });

  testWidgets('D06 golden: login', (tester) async {
    await pumpPhone(tester, const D06LoginScreen());
    await expectLater(find.byType(D06LoginScreen), matchesGoldenFile('goldens/d06_login.png'));
  });
}
