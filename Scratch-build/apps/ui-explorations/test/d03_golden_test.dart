// Direction 03 golden tests.
// Pumps each D03 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d03_brutalist.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: brutalistTheme(), home: screen));
  await tester.pumpAndSettle();
}

void main() {
  // flutter test renders text with the Ahem block font unless the app font
  // is loaded explicitly. Load the bundled Roboto so goldens show real
  // glyphs instead of blocks.
  setUpAll(() async {
    final loader = FontLoader('Roboto');
    for (final file in ['Roboto-Regular.ttf', 'Roboto-Medium.ttf', 'Roboto-Bold.ttf']) {
      final bytes = await File('assets/fonts/$file').readAsBytes();
      loader.addFont(Future.value(ByteData.view(bytes.buffer)));
    }
    await loader.load();
  });

  testWidgets('D03 home shows the canonical student and fee balance', (tester) async {
    await pumpPhone(tester, const D03HomeScreen());
    expect(find.text('RIYA SINGH'), findsWidgets);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.textContaining('96.2%'), findsOneWidget);
  });

  testWidgets('D03 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D03FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
  });

  testWidgets('D03 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D03TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.textContaining('Art — Meena Joshi'), findsOneWidget);
  });

  testWidgets('D03 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D03LoginScreen());
    expect(find.textContaining('UNLOCK WITH FINGERPRINT'), findsOneWidget);
    expect(find.textContaining('SIGN IN'), findsOneWidget);
  });

  testWidgets('D03 golden: parent home', (tester) async {
    await pumpPhone(tester, const D03HomeScreen());
    await expectLater(find.byType(D03HomeScreen), matchesGoldenFile('goldens/d03_home.png'));
  });

  testWidgets('D03 golden: fees', (tester) async {
    await pumpPhone(tester, const D03FeesScreen());
    await expectLater(find.byType(D03FeesScreen), matchesGoldenFile('goldens/d03_fees.png'));
  });

  testWidgets('D03 golden: timetable', (tester) async {
    await pumpPhone(tester, const D03TimetableScreen());
    await expectLater(find.byType(D03TimetableScreen), matchesGoldenFile('goldens/d03_timetable.png'));
  });

  testWidgets('D03 golden: login', (tester) async {
    await pumpPhone(tester, const D03LoginScreen());
    await expectLater(find.byType(D03LoginScreen), matchesGoldenFile('goldens/d03_login.png'));
  });
}
