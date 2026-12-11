import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/ui/ui.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

Widget _app(Widget child, {required bool disableAnimations}) {
  return MaterialApp(
    theme: schoolThemeDataFor(SchoolThemeMode.lavender),
    home: MediaQuery(
      data: MediaQueryData(disableAnimations: disableAnimations),
      child: Scaffold(body: Center(child: child)),
    ),
  );
}

Widget _tile() => Container(width: 120, height: 60, color: Colors.white);

void main() {
  group('motion gate (phoneUI §3)', () {
    testWidgets('reduceMotion and motionDur follow disableAnimations', (
      tester,
    ) async {
      late BuildContext captured;
      await tester.pumpWidget(
        _app(
          Builder(
            builder: (context) {
              captured = context;
              return const SizedBox();
            },
          ),
          disableAnimations: true,
        ),
      );
      expect(reduceMotion(captured), isTrue);
      expect(motionDur(captured, SchoolMotion.press), Duration.zero);
    });

    testWidgets('motionDur keeps the duration when animations are on', (
      tester,
    ) async {
      late BuildContext captured;
      await tester.pumpWidget(
        _app(
          Builder(
            builder: (context) {
              captured = context;
              return const SizedBox();
            },
          ),
          disableAnimations: false,
        ),
      );
      expect(reduceMotion(captured), isFalse);
      expect(motionDur(captured, SchoolMotion.push), SchoolMotion.push);
    });

    test('kSheetSpring is the iOS sheet feel', () {
      expect(kSheetSpring.mass, 1);
      expect(kSheetSpring.stiffness, 400);
      expect(kSheetSpring.damping, 34);
    });
  });

  group('Pressable', () {
    testWidgets('under reduced motion a press never scales, but dims', (
      tester,
    ) async {
      await tester.pumpWidget(
        _app(
          Pressable(onTap: () {}, semanticsLabel: 'Tile', child: _tile()),
          disableAnimations: true,
        ),
      );
      final gesture = await tester.startGesture(
        tester.getCenter(find.byType(Pressable)),
      );
      await tester.pump();

      expect(find.byType(AnimatedScale), findsNothing);
      final transforms = tester.widgetList<Transform>(
        find.descendant(
          of: find.byType(Pressable),
          matching: find.byType(Transform),
        ),
      );
      for (final t in transforms) {
        expect(t.transform.getMaxScaleOnAxis(), 1.0);
      }
      final dim = tester.widget<AnimatedOpacity>(
        find.descendant(
          of: find.byType(Pressable),
          matching: find.byType(AnimatedOpacity),
        ),
      );
      expect(dim.opacity, 0.85);

      await gesture.up();
      await tester.pumpAndSettle();
    });

    testWidgets('with animations a press scales to 0.97', (tester) async {
      await tester.pumpWidget(
        _app(Pressable(onTap: () {}, child: _tile()), disableAnimations: false),
      );
      final gesture = await tester.startGesture(
        tester.getCenter(find.byType(Pressable)),
      );
      await tester.pumpAndSettle();
      final scale = tester.widget<AnimatedScale>(find.byType(AnimatedScale));
      expect(scale.scale, 0.97);

      await gesture.up();
      await tester.pumpAndSettle();
      expect(
        tester.widget<AnimatedScale>(find.byType(AnimatedScale)).scale,
        1.0,
      );
    });

    testWidgets('a tap fires onTap and a null onTap has no feedback', (
      tester,
    ) async {
      var taps = 0;
      await tester.pumpWidget(
        _app(
          Pressable(onTap: () => taps++, child: _tile()),
          disableAnimations: false,
        ),
      );
      await tester.tap(find.byType(Pressable));
      expect(taps, 1);

      await tester.pumpWidget(
        _app(Pressable(onTap: null, child: _tile()), disableAnimations: false),
      );
      final gesture = await tester.startGesture(
        tester.getCenter(find.byType(Pressable)),
      );
      await tester.pump();
      expect(
        tester.widget<AnimatedScale>(find.byType(AnimatedScale)).scale,
        1.0,
      );
      await gesture.up();
    });
  });

  group('Shimmer', () {
    testWidgets('under reduced motion it is a static block with no sweep', (
      tester,
    ) async {
      await tester.pumpWidget(
        _app(Shimmer(child: _tile()), disableAnimations: true),
      );
      expect(find.byType(ShaderMask), findsNothing);
      expect(tester.hasRunningAnimations, isFalse);
    });

    testWidgets('with animations it sweeps', (tester) async {
      await tester.pumpWidget(
        _app(Shimmer(child: _tile()), disableAnimations: false),
      );
      expect(find.byType(ShaderMask), findsOneWidget);
      expect(tester.hasRunningAnimations, isTrue);
      // Let the test tear down cleanly.
      await tester.pumpWidget(const SizedBox());
    });
  });
}
