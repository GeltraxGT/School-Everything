import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/components/states.dart';
import 'package:school_platform/core/navigation/navigation_scope.dart';
import 'package:school_platform/core/navigation/app_router.dart';
import 'package:school_platform/core/ui/glass.dart';
import 'package:school_platform/features/auth/login_page.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'app_router_test.dart' as r;
import 'test_client.dart';

void main() {
  testWidgets('a filled sign-in field keeps its label, inside the field', (
    tester,
  ) async {
    final b = r.buildAuth(['parent']);
    final d = r.depsFor(auth: b.auth, repo: b.repo, store: b.store);
    await tester.pumpWidget(
      MaterialApp(
        theme: schoolThemeDataFor(SchoolThemeMode.lavender),
        home: LoginPage(
          auth: b.auth,
          biometric: d.biometric,
          onBiometricEnrolled: () {},
        ),
      ),
    );
    await tester.pumpAndSettle();
    final field = find.widgetWithText(TextFormField, 'Email or username');
    await tester.enterText(field, 'asha@school.in');
    await tester.pumpAndSettle();

    final label = find.text('Email or username');
    final fade = tester.widget<AnimatedOpacity>(
      find.ancestor(of: label, matching: find.byType(AnimatedOpacity)).first,
    );
    expect(fade.opacity, 1);
    expect(tester.getRect(label).top, greaterThan(tester.getRect(field).top));
  });

  test('disabled buttons and tracks carry no lavender in green and brown', () {
    for (final mode in [SchoolThemeMode.light, SchoolThemeMode.dark]) {
      final c = colorsFor(mode);
      final track = schoolTrack(c);
      // Lavender has more blue than red; these themes are warm.
      expect(track.b, lessThanOrEqualTo(track.r), reason: mode.name);
    }
  });

  testWidgets('no-permission state shows the lock, not the picture tile', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: schoolThemeDataFor(SchoolThemeMode.lavender),
        home: const Scaffold(
          body: PermissionDeniedState(
            title: 'Not available',
            body: 'No access.',
          ),
        ),
      ),
    );
    expect(find.byType(Image), findsNothing);
    expect(find.byType(Icon), findsOneWidget);
  });

  testWidgets('a pushed Timetable that is refused shows its title once', (
    tester,
  ) async {
    final b = r.buildAuth(['parent']);
    await b.auth.login(identifier: 'a', password: 'b');
    final router = buildAppRouter(
      r.depsFor(
        auth: b.auth,
        repo: b.repo,
        store: b.store,
        scope: NavigationScope(),
        pagesClient: r.LenientFakeClient({
          '/api/v1/students': (_) =>
              jsonResponse(errorBody('platform.forbidden', 'No access.'), 403),
        }),
      ),
      initialLocation: '/home',
    );
    await tester.pumpWidget(
      MaterialApp.router(
        theme: schoolThemeDataFor(SchoolThemeMode.lavender),
        routerConfig: router,
      ),
    );
    await tester.pump(const Duration(seconds: 1));
    router.push('/learning/timetable');
    for (var i = 0; i < 20; i++) {
      await tester.pump(const Duration(milliseconds: 100));
    }
    expect(find.text('Timetable coming soon'), findsOneWidget);
    expect(find.text('Timetable'), findsOneWidget);
  });
}
