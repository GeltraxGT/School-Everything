import 'package:flutter/material.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:school_platform/core/auth/auth_state.dart';
import 'package:school_platform/core/navigation/app_role.dart';
import 'package:school_platform/core/navigation/app_router.dart';
import 'package:school_platform/core/ui/floating_pill_nav.dart';
import 'package:school_platform/core/ui/initials_avatar.dart';
import 'package:school_platform/features/academics/fees_page.dart';
import 'package:school_platform/features/academics/timetable_page.dart';
import 'package:school_platform/features/campus/incidents_page.dart';
import 'package:school_platform/features/campus/out_pass_page.dart';
import 'package:school_platform/features/flows/leave_page.dart';
import 'package:school_platform/features/notifications/inbox_page.dart';
import 'package:school_platform/features/settings/profile_page.dart';
import 'package:school_platform/features/staff/attendance_marking_page.dart';

import 'app_router_test.dart';
import 'test_client.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

/// A router whose timetable endpoint answers 403 `identity.forbidden`,
/// the way the server answered a parent before the gate-10 fix.
/// The 200 case comes from [pageHandlers]: the fixed server lets a
/// parent read the timetable.
Future<GoRouter> routerWithTimetableForbidden() async {
  final built = buildAuth(['parent']);
  await built.auth.login(identifier: 'riya@example.school', password: 'secret');
  expect(built.auth.status, AuthStatus.authenticated);
  final handlers = pageHandlers();
  handlers['/api/v1/timetable/students/child-1'] = (_) => jsonResponse(
    errorBody('identity.forbidden', 'Timetable is not available.'),
    403,
  );
  final deps = depsFor(
    auth: built.auth,
    repo: built.repo,
    store: built.store,
    pagesClient: LenientFakeClient(handlers),
  );
  return buildAppRouter(deps, role: AppRole.family, initialLocation: '/home');
}

void main() {
  group('floating pill shell (CHANGES.md §3.1)', () {
    testWidgets('the shell shows a 4-item pill, no Material bottom bar', (
      tester,
    ) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      expect(find.byType(FloatingPillNav), findsOneWidget);
      expect(find.byType(NavigationBar), findsNothing);
      final pill = tester.widget<FloatingPillNav>(find.byType(FloatingPillNav));
      expect(pill.items.length, 4);
      expect(pill.items.map((i) => i.label).toList(), [
        'Home',
        'Learning',
        'Fees',
        'Messages',
      ]);
      final shell = tester.widget<Scaffold>(
        find.ancestor(
          of: find.byType(FloatingPillNav),
          matching: find.byType(Scaffold),
        ),
      );
      expect(shell.extendBody, isTrue);
      for (final label in ['Home', 'Learning', 'Fees', 'Messages']) {
        expect(find.bySemanticsLabel(label), findsOneWidget);
      }
      expect(pill.items.map((i) => i.label), isNot(contains('Me')));
    });

    testWidgets('tapping the pill switches tabs', (tester) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('Fees'));
      await tester.pumpAndSettle();
      expect(find.byType(FeesPage), findsOneWidget);

      await tester.tap(find.bySemanticsLabel('Learning'));
      await tester.pumpAndSettle();
      expect(find.byType(TimetablePage), findsOneWidget);
    });

    testWidgets('the top-right avatar opens /me', (tester) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      // The avatar's semantics label merges with its initials
      // text ('Me\nRS' from the U2 InitialsAvatar), so the tap
      // targets the widget, not the label. Scoped to the AppBar:
      // the child cards carry their own avatars below it.
      await tester.tap(
        find.descendant(
          of: find.byType(AppBar),
          matching: find.byType(InitialsAvatar),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(ProfilePage), findsOneWidget);
      expect(find.byType(FloatingPillNav), findsNothing);

      // Me is pushed over the shell, so back returns to the tab.
      await tester.tap(find.byTooltip('Back'));
      await tester.pumpAndSettle();
      expect(find.byType(ProfilePage), findsNothing);
      expect(find.byType(FloatingPillNav), findsOneWidget);
    });

    testWidgets('the bell opens the Alerts inbox as a sheet', (tester) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(
        find.descendant(
          of: find.byType(AppBar),
          matching: find.bySemanticsLabel('Alerts'),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(InboxPage), findsOneWidget);
      expect(find.text('Alerts'), findsOneWidget);
      expect(currentLocation(router).split('?').first, '/home');
    });

    testWidgets('the + sheet lists the family actions', (tester) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('Quick actions'));
      await tester.pumpAndSettle();
      expect(find.text('Quick actions'), findsOneWidget);
      expect(find.text('Link a child'), findsOneWidget);
      expect(find.text('Apply leave'), findsOneWidget);
      expect(find.text('Upload document'), findsOneWidget);
      expect(
        find.descendant(
          of: find.byType(BottomSheet),
          matching: find.text('Fees due'),
        ),
        findsOneWidget,
      );
    });

    testWidgets('Fees due in the + sheet goes to /fees', (tester) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('Quick actions'));
      await tester.pumpAndSettle();
      await tester.tap(
        find.descendant(
          of: find.byType(BottomSheet),
          matching: find.text('Fees due'),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(FeesPage), findsOneWidget);
      expect(currentLocation(router).split('?').first, '/fees');
    });

    testWidgets('the + Apply leave action opens the real leave flow', (
      tester,
    ) async {
      final router = await routerFor(['parent']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('Quick actions'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Apply leave'));
      await tester.pumpAndSettle();
      expect(find.byType(LeavePage), findsOneWidget);
      expect(find.textContaining('Pick your child, the dates'), findsOneWidget);
      // A push over the shell does not move currentLocation (the
      // helper reads the shell branch URI), so assert on the
      // match list: /leave/apply is on top of /home.
      expect(
        router.routerDelegate.currentConfiguration.matches
            .map((m) => m.matchedLocation)
            .toList(),
        contains('/leave/apply'),
      );
    });

    testWidgets('the teacher + sheet has Mark attendance and Post notice', (
      tester,
    ) async {
      final router = await routerFor(['teacher']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('Quick actions'));
      await tester.pumpAndSettle();
      expect(find.text('Mark attendance'), findsOneWidget);
      expect(find.text('Post notice'), findsOneWidget);

      await tester.tap(find.text('Mark attendance'));
      await tester.pumpAndSettle();
      expect(find.byType(AttendanceMarkingPage), findsOneWidget);
    });

    testWidgets('the warden + sheet opens out-passes and roll call', (
      tester,
    ) async {
      final router = await routerFor(['warden']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('Quick actions'));
      await tester.pumpAndSettle();
      expect(find.text('Review out-passes'), findsOneWidget);
      expect(find.text('Take roll call'), findsOneWidget);

      await tester.tap(find.text('Review out-passes'));
      await tester.pumpAndSettle();
      expect(find.byType(OutPassPage), findsOneWidget);
    });

    testWidgets('the driver + sheet opens the route and incidents', (
      tester,
    ) async {
      final router = await routerFor(['driver']);
      await tester.pumpWidget(MaterialApp.router(routerConfig: router));
      await tester.pumpAndSettle();

      await tester.tap(find.bySemanticsLabel('Quick actions'));
      await tester.pumpAndSettle();
      expect(find.text('View route'), findsOneWidget);
      expect(find.text('Report incident'), findsOneWidget);

      await tester.tap(find.text('Report incident'));
      await tester.pumpAndSettle();
      expect(find.byType(IncidentsPage), findsOneWidget);
    });
  });

  group('CHANGES.md §3.3 fix 3 (verify only, no re-fix)', () {
    testWidgets(
      'a parent Learning tab renders the timetable, not the role wall',
      (tester) async {
        final router = await routerFor(['parent']);
        await tester.pumpWidget(MaterialApp.router(routerConfig: router));
        await tester.pumpAndSettle();

        await tester.tap(find.bySemanticsLabel('Learning'));
        await tester.pumpAndSettle();
        expect(find.byType(TimetablePage), findsOneWidget);
        expect(find.text('Timetable coming soon'), findsNothing);
        expect(find.text('Social Studies'), findsOneWidget);
      },
    );

    testWidgets(
      'the same tab still shows the wall when the server answers 403',
      (tester) async {
        final router = await routerWithTimetableForbidden();
        await tester.pumpWidget(MaterialApp.router(routerConfig: router));
        await tester.pumpAndSettle();

        await tester.tap(find.bySemanticsLabel('Learning'));
        await tester.pumpAndSettle();
        expect(find.byType(TimetablePage), findsOneWidget);
        expect(find.text('Timetable coming soon'), findsOneWidget);
      },
    );
  });

  group('floating pill nav (phoneUI §2.5)', () {
    Widget navApp(int active, {bool highContrast = false}) {
      return MaterialApp(
        theme: schoolThemeDataFor(
          highContrast
              ? SchoolThemeMode.highContrast
              : SchoolThemeMode.lavender,
        ),
        home: Scaffold(
          body: Center(
            child: FloatingPillNav(
              items: const [
                FloatingPillNavItem(icon: Icons.home_outlined, label: 'Home'),
                FloatingPillNavItem(
                  icon: Icons.school_outlined,
                  label: 'Learning',
                ),
                FloatingPillNavItem(
                  icon: Icons.payment_outlined,
                  label: 'Pay',
                  badgeCount: 2,
                ),
              ],
              activeIndex: active,
              onTap: (_) {},
            ),
          ),
        ),
      );
    }

    testWidgets('items are icon-only, even the selected one', (tester) async {
      await tester.pumpWidget(navApp(1));
      await tester.pumpAndSettle();
      expect(find.text('Learning'), findsNothing);
      expect(find.text('Home'), findsNothing);
      expect(find.text('Pay'), findsNothing);
    });

    testWidgets('every item is at least 44pt and carries selected semantics', (
      tester,
    ) async {
      final handle = tester.ensureSemantics();
      await tester.pumpWidget(navApp(1));
      await tester.pumpAndSettle();
      for (final label in ['Home', 'Learning', 'Pay, 2 new']) {
        final finder = find.byWidgetPredicate(
          (w) => w is Semantics && w.properties.label == label,
        );
        expect(
          tester.getSize(finder).height,
          greaterThanOrEqualTo(SchoolTouch.minTarget),
        );
      }
      expect(
        tester
            .getSemantics(find.bySemanticsLabel('Learning'))
            .hasFlag(SemanticsFlag.isSelected),
        isTrue,
      );
      expect(
        tester
            .getSemantics(find.bySemanticsLabel('Home'))
            .hasFlag(SemanticsFlag.isSelected),
        isFalse,
      );
      handle.dispose();
    });

    testWidgets('a badge count is announced in semantics only', (tester) async {
      final handle = tester.ensureSemantics();
      await tester.pumpWidget(navApp(0));
      await tester.pumpAndSettle();
      expect(find.bySemanticsLabel('Pay, 2 new'), findsOneWidget);
      expect(find.text('2'), findsNothing);
      handle.dispose();
    });

    testWidgets('high contrast renders a solid pill', (tester) async {
      await tester.pumpWidget(navApp(0, highContrast: true));
      await tester.pumpAndSettle();
      expect(find.byType(BackdropFilter), findsNothing);
    });

    testWidgets('the glass pill blurs its backdrop in lavender', (
      tester,
    ) async {
      await tester.pumpWidget(navApp(0));
      await tester.pumpAndSettle();
      expect(find.byType(BackdropFilter), findsOneWidget);
    });
  });
}
