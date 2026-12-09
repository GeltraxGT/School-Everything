import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/ui/illustrations.dart';
import 'package:school_platform/features/home/dashboard_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'bento_live_test.dart' show bentoDashboardScript;
import 'finance_repository_test.dart' show apiWithFake;
import 'test_client.dart';

String _modeName(SchoolThemeMode mode) =>
    mode == SchoolThemeMode.lavender ? 'lavender' : 'lavender_dark';

void main() {
  group('lavender Home goldens', () {
    for (final mode in [
      SchoolThemeMode.lavender,
      SchoolThemeMode.lavenderDark,
    ]) {
      final suffix = _modeName(mode);
      testWidgets('My Children Home, $suffix', (tester) async {
        tester.view.physicalSize = const Size(800, 1400);
        tester.view.devicePixelRatio = 1.0;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);
        final fake = FakeHttpClient(bentoDashboardScript());
        await tester.pumpWidget(
          MaterialApp(
            theme: schoolThemeDataFor(mode),
            home: Scaffold(
              body: DashboardPage(
                apiClient: apiWithFake(fake),
                currentUserId: 'user-1',
                initialChildId: 'child-1',
              ),
            ),
          ),
        );
        // Asset images decode asynchronously and pumpAndSettle
        // alone does not wait for them, so the golden would
        // capture blank image boxes. Precache every §6 image
        // this Home can show (feed objects, the child avatar,
        // and all five hero banners) so the golden proves the
        // renders, not the empty boxes.
        await tester.runAsync(() async {
          final context = tester.element(find.byType(DashboardPage));
          for (final asset in [
            SchoolIllustrations.fees,
            SchoolIllustrations.timetable,
            SchoolIllustrations.transport,
            SchoolIllustrations.messages,
            SchoolIllustrations.avatarAssetForId('child-1'),
            SchoolIllustrations.heroPtm,
            SchoolIllustrations.heroAnnualDay,
            SchoolIllustrations.heroSportsDay,
            SchoolIllustrations.heroExamWeek,
            SchoolIllustrations.heroFeeReminder,
          ]) {
            await precacheImage(AssetImage(asset), context);
          }
        });
        await tester.pumpAndSettle();
        await expectLater(
          find.byType(DashboardPage),
          matchesGoldenFile('goldens/home_my_children_$suffix.png'),
        );
      });
    }
  });
}
