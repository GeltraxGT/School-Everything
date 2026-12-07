import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/features/home/home_bento.dart';
import 'package:school_platform/features/home/home_models.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'sample_data.dart';

/// Headless golden tests only. They assert the rendered layout in
/// light, dark, and high-contrast modes; they are not a check of how
/// the Home feels on a real device.
Widget wrap(Widget child, SchoolThemeMode mode) {
  return MaterialApp(
    theme: schoolThemeDataFor(mode),
    home: child,
  );
}

Future<void> pumpHome(
  WidgetTester tester,
  HomeRole role,
  List<HomeTileData> tiles,
  SchoolThemeMode mode,
) async {
  tester.view.physicalSize = const Size(780, 1688);
  tester.view.devicePixelRatio = 2.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    wrap(
      HomeBentoPage(role: role, tiles: tiles, onNavigate: (_) {}),
      mode,
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  group('Home bento goldens', () {
    testWidgets('parent home, light', (tester) async {
      await pumpHome(
        tester,
        HomeRole.parent,
        parentHomeTiles(sampleParentData()),
        SchoolThemeMode.light,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_parent_light.png'),
      );
    });

    testWidgets('parent home, dark', (tester) async {
      await pumpHome(
        tester,
        HomeRole.parent,
        parentHomeTiles(sampleParentData()),
        SchoolThemeMode.dark,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_parent_dark.png'),
      );
    });

    testWidgets('parent home, high contrast', (tester) async {
      await pumpHome(
        tester,
        HomeRole.parent,
        parentHomeTiles(sampleParentData()),
        SchoolThemeMode.highContrast,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_parent_high_contrast.png'),
      );
    });

    testWidgets('student home, light', (tester) async {
      await pumpHome(
        tester,
        HomeRole.student,
        studentHomeTiles(sampleStudentData()),
        SchoolThemeMode.light,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_student_light.png'),
      );
    });

    testWidgets('student home, dark', (tester) async {
      await pumpHome(
        tester,
        HomeRole.student,
        studentHomeTiles(sampleStudentData()),
        SchoolThemeMode.dark,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_student_dark.png'),
      );
    });

    testWidgets('teacher home, light', (tester) async {
      await pumpHome(
        tester,
        HomeRole.teacher,
        teacherHomeTiles(sampleTeacherData),
        SchoolThemeMode.light,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_teacher_light.png'),
      );
    });

    testWidgets('teacher home, dark', (tester) async {
      await pumpHome(
        tester,
        HomeRole.teacher,
        teacherHomeTiles(sampleTeacherData),
        SchoolThemeMode.dark,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_teacher_dark.png'),
      );
    });

    testWidgets('warden home, light', (tester) async {
      await pumpHome(
        tester,
        HomeRole.warden,
        wardenHomeTiles(sampleWardenData),
        SchoolThemeMode.light,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_warden_light.png'),
      );
    });

    testWidgets('warden home, dark', (tester) async {
      await pumpHome(
        tester,
        HomeRole.warden,
        wardenHomeTiles(sampleWardenData),
        SchoolThemeMode.dark,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_warden_dark.png'),
      );
    });

    testWidgets('transport home, light', (tester) async {
      await pumpHome(
        tester,
        HomeRole.transport,
        transportHomeTiles(sampleTransportData),
        SchoolThemeMode.light,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_transport_light.png'),
      );
    });

    testWidgets('transport home, dark', (tester) async {
      await pumpHome(
        tester,
        HomeRole.transport,
        transportHomeTiles(sampleTransportData),
        SchoolThemeMode.dark,
      );
      await expectLater(
        find.byType(HomeBentoPage),
        matchesGoldenFile('goldens/home_transport_dark.png'),
      );
    });

    testWidgets('tile set, high contrast', (tester) async {
      await pumpHome(
        tester,
        HomeRole.teacher,
        teacherHomeTiles(sampleTeacherData),
        SchoolThemeMode.highContrast,
      );
      await expectLater(
        find.byType(HomeBentoGrid),
        matchesGoldenFile('goldens/tiles_teacher_high_contrast.png'),
      );
    });
  });
}
