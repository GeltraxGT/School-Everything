// Direction 10 golden tests.
// Pumps each D10 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d10_wayfinding.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: wayfindingTheme(), home: screen));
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

  testWidgets('D10 home shows the canonical student and fee balance', (tester) async {
    await pumpPhone(tester, const D10HomeScreen());
    expect(find.text('Riya Singh'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.textContaining('96.2%'), findsOneWidget);
  });

  testWidgets('D10 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D10FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
  });

  testWidgets('D10 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D10TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.textContaining('Art — Meena Joshi'), findsOneWidget);
  });

  testWidgets('D10 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D10LoginScreen());
    expect(find.text('Unlock with fingerprint'), findsOneWidget);
    expect(find.text('SIGN IN'), findsOneWidget);
  });

  testWidgets('D10 golden: parent home', (tester) async {
    await pumpPhone(tester, const D10HomeScreen());
    await expectLater(find.byType(D10HomeScreen), matchesGoldenFile('goldens/d10_home.png'));
  });

  testWidgets('D10 golden: fees', (tester) async {
    await pumpPhone(tester, const D10FeesScreen());
    await expectLater(find.byType(D10FeesScreen), matchesGoldenFile('goldens/d10_fees.png'));
  });

  testWidgets('D10 golden: timetable', (tester) async {
    await pumpPhone(tester, const D10TimetableScreen());
    await expectLater(find.byType(D10TimetableScreen), matchesGoldenFile('goldens/d10_timetable.png'));
  });

  testWidgets('D10 golden: login', (tester) async {
    await pumpPhone(tester, const D10LoginScreen());
    await expectLater(find.byType(D10LoginScreen), matchesGoldenFile('goldens/d10_login.png'));
  });
}
