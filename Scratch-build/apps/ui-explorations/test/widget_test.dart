// Smoke test for the explorations index: direction 01 is listed DONE,
// directions 02-15 are listed TODO.
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/main.dart';

void main() {
  testWidgets('index lists direction 01 as DONE and 02-15 as TODO', (tester) async {
    await tester.pumpWidget(const UiExplorationsApp());
    await tester.pumpAndSettle();
    expect(find.text('01 — Institutional Swiss Grid'), findsOneWidget);
    expect(find.text('DONE'), findsOneWidget);
    await tester.scrollUntilVisible(find.text('15 — TODO'), 300);
    await tester.pumpAndSettle();
    expect(find.text('TODO'), findsWidgets);
  });
}
