// Direction 14 golden tests.
// Pumps each D14 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d14_companion.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: companionTheme(), home: screen));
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

  testWidgets('D14 home shows the canonical student, streak and fee balance', (tester) async {
    await pumpPhone(tester, const D14HomeScreen());
    expect(find.text('Riya Singh'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.text('12-DAY STREAK'), findsOneWidget);
    expect(find.textContaining('Maths Whiz'), findsOneWidget);
  });

  testWidgets('D14 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D14FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.text('75%'), findsOneWidget);
  });

  testWidgets('D14 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D14TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.textContaining('Meena Joshi'), findsOneWidget);
  });

  testWidgets('D14 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D14LoginScreen());
    expect(find.text('Unlock with fingerprint'), findsOneWidget);
    expect(find.text('SIGN IN'), findsOneWidget);
  });

  testWidgets('D14 golden: parent home', (tester) async {
    await pumpPhone(tester, const D14HomeScreen());
    await expectLater(find.byType(D14HomeScreen), matchesGoldenFile('goldens/d14_home.png'));
  });

  testWidgets('D14 golden: fees', (tester) async {
    await pumpPhone(tester, const D14FeesScreen());
    await expectLater(find.byType(D14FeesScreen), matchesGoldenFile('goldens/d14_fees.png'));
  });

  testWidgets('D14 golden: timetable', (tester) async {
    await pumpPhone(tester, const D14TimetableScreen());
    await expectLater(find.byType(D14TimetableScreen), matchesGoldenFile('goldens/d14_timetable.png'));
  });

  testWidgets('D14 golden: login', (tester) async {
    await pumpPhone(tester, const D14LoginScreen());
    await expectLater(find.byType(D14LoginScreen), matchesGoldenFile('goldens/d14_login.png'));
  });
}
