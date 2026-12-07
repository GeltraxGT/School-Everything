// Smoke test for the explorations index: all 15 directions are listed DONE.
// The viewport is made tall so the lazily built ListView renders every tile
// at once; otherwise off-screen DONE labels do not exist yet.
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/main.dart';

void main() {
  testWidgets('index lists all 15 directions as DONE', (tester) async {
    tester.view.physicalSize = const Size(800, 3200);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);
    await tester.pumpWidget(const UiExplorationsApp());
    await tester.pumpAndSettle();
    expect(find.text('01 — Institutional Swiss Grid'), findsOneWidget);
    expect(find.text('04 — Soft Spatial / Glass'), findsOneWidget);
    expect(find.text('05 — Warm Human-Centered'), findsOneWidget);
    expect(find.text('15 — Premium Institutional Suite'), findsOneWidget);
    expect(find.text('DONE'), findsNWidgets(15));
    expect(find.text('TODO'), findsNothing);
  });
}
