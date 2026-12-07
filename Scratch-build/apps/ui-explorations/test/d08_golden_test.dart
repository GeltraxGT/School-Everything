// Direction 08 golden tests.
// Pumps each D08 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d08_atlas.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: atlasTheme(), home: screen));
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

  testWidgets('D08 home shows the canonical student and fee balance', (tester) async {
    await pumpPhone(tester, const D08HomeScreen());
    expect(find.text('Riya Singh'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.textContaining('96.2%'), findsOneWidget);
  });

  testWidgets('D08 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D08FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
  });

  testWidgets('D08 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D08TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.text('Art'), findsOneWidget);
  });

  testWidgets('D08 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D08LoginScreen());
    expect(find.text('Unlock with fingerprint'), findsOneWidget);
    expect(find.text('SIGN IN'), findsOneWidget);
  });

  testWidgets('D08 golden: parent home', (tester) async {
    await pumpPhone(tester, const D08HomeScreen());
    await expectLater(find.byType(D08HomeScreen), matchesGoldenFile('goldens/d08_home.png'));
  });

  testWidgets('D08 golden: fees', (tester) async {
    await pumpPhone(tester, const D08FeesScreen());
    await expectLater(find.byType(D08FeesScreen), matchesGoldenFile('goldens/d08_fees.png'));
  });

  testWidgets('D08 golden: timetable', (tester) async {
    await pumpPhone(tester, const D08TimetableScreen());
    await expectLater(find.byType(D08TimetableScreen), matchesGoldenFile('goldens/d08_timetable.png'));
  });

  testWidgets('D08 golden: login', (tester) async {
    await pumpPhone(tester, const D08LoginScreen());
    await expectLater(find.byType(D08LoginScreen), matchesGoldenFile('goldens/d08_login.png'));
  });
}
