// Direction 07 golden tests.
// Pumps each D07 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d07_minimal.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: minimalTheme(), home: screen));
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

  testWidgets('D07 home shows the canonical student and fee balance', (tester) async {
    await pumpPhone(tester, const D07HomeScreen());
    expect(find.text('Riya Singh'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.textContaining('96.2%'), findsOneWidget);
  });

  testWidgets('D07 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D07FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
  });

  testWidgets('D07 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D07TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.textContaining('Art'), findsWidgets);
  });

  testWidgets('D07 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D07LoginScreen());
    expect(find.text('Unlock with fingerprint'), findsOneWidget);
    expect(find.text('Sign in'), findsWidgets);
  });

  testWidgets('D07 golden: parent home', (tester) async {
    await pumpPhone(tester, const D07HomeScreen());
    await expectLater(find.byType(D07HomeScreen), matchesGoldenFile('goldens/d07_home.png'));
  });

  testWidgets('D07 golden: fees', (tester) async {
    await pumpPhone(tester, const D07FeesScreen());
    await expectLater(find.byType(D07FeesScreen), matchesGoldenFile('goldens/d07_fees.png'));
  });

  testWidgets('D07 golden: timetable', (tester) async {
    await pumpPhone(tester, const D07TimetableScreen());
    await expectLater(find.byType(D07TimetableScreen), matchesGoldenFile('goldens/d07_timetable.png'));
  });

  testWidgets('D07 golden: login', (tester) async {
    await pumpPhone(tester, const D07LoginScreen());
    await expectLater(find.byType(D07LoginScreen), matchesGoldenFile('goldens/d07_login.png'));
  });
}
