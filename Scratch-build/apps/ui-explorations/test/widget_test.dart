// Smoke test for the explorations index: directions 01, 04, and 05 are
// listed DONE; the rest are listed TODO. Update the DONE set at each merge.
import 'package:flutter_test/flutter_test.dart';
import 'package:ui_explorations/main.dart';

void main() {
  testWidgets('index lists done directions as DONE and the rest as TODO', (tester) async {
    await tester.pumpWidget(const UiExplorationsApp());
    await tester.pumpAndSettle();
    expect(find.text('01 — Institutional Swiss Grid'), findsOneWidget);
    expect(find.text('04 — Soft Spatial / Glass'), findsOneWidget);
    expect(find.text('05 — Warm Human-Centered'), findsOneWidget);
    expect(find.text('DONE'), findsNWidgets(3));
    await tester.scrollUntilVisible(find.text('15 — TODO'), 300);
    await tester.pumpAndSettle();
    expect(find.text('TODO'), findsWidgets);
  });
}
