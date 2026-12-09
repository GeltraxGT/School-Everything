import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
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
        await tester.pumpAndSettle();
        await expectLater(
          find.byType(DashboardPage),
          matchesGoldenFile('goldens/home_my_children_$suffix.png'),
        );
      });
    }
  });
}
