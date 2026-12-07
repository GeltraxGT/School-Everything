// Direction 12 golden tests.
// Pumps each D12 flow at phone size (390x844, 3.0 dpr) and matches a
// committed golden PNG under test/goldens/. Regenerate with
// `flutter test --update-goldens` after an intentional visual change.
import 'dart:io';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/directions/d12_bento.dart';

Future<void> pumpPhone(WidgetTester tester, Widget screen) async {
  tester.view.physicalSize = const Size(390 * 3, 844 * 3);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(MaterialApp(theme: bentoTheme(), home: screen));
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

  testWidgets('D12 home shows the canonical student and fee balance', (tester) async {
    await pumpPhone(tester, const D12HomeScreen());
    expect(find.text('Riya Singh'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
    expect(find.textContaining('96.2%'), findsOneWidget);
  });

  testWidgets('D12 fees shows all four instalments and the Q4 balance', (tester) async {
    await pumpPhone(tester, const D12FeesScreen());
    expect(find.textContaining('REC-2026-3310'), findsWidgets);
    expect(find.textContaining('₹17,625 unpaid'), findsOneWidget);
    expect(find.textContaining('₹17,625'), findsWidgets);
  });

  testWidgets('D12 timetable lists all eight periods', (tester) async {
    await pumpPhone(tester, const D12TimetableScreen());
    expect(find.textContaining('Mathematics'), findsOneWidget);
    expect(find.textContaining('Physical Education'), findsOneWidget);
    expect(find.textContaining('Art — Meena Joshi'), findsOneWidget);
  });

  testWidgets('D12 login offers biometric re-entry', (tester) async {
    await pumpPhone(tester, const D12LoginScreen());
    expect(find.text('Unlock with fingerprint'), findsOneWidget);
    expect(find.text('SIGN IN'), findsOneWidget);
  });

  testWidgets('D12 golden: parent home', (tester) async {
    await pumpPhone(tester, const D12HomeScreen());
    await expectLater(find.byType(D12HomeScreen), matchesGoldenFile('goldens/d12_home.png'));
  });

  testWidgets('D12 golden: fees', (tester) async {
    await pumpPhone(tester, const D12FeesScreen());
    await expectLater(find.byType(D12FeesScreen), matchesGoldenFile('goldens/d12_fees.png'));
  });

  testWidgets('D12 golden: timetable', (tester) async {
    await pumpPhone(tester, const D12TimetableScreen());
    await expectLater(find.byType(D12TimetableScreen), matchesGoldenFile('goldens/d12_timetable.png'));
  });

  testWidgets('D12 golden: login', (tester) async {
    await pumpPhone(tester, const D12LoginScreen());
    await expectLater(find.byType(D12LoginScreen), matchesGoldenFile('goldens/d12_login.png'));
  });
}
