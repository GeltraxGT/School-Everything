import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/components/components.dart';
import 'package:school_platform/features/home/home_bento.dart';
import 'package:school_platform/features/home/home_models.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

import 'sample_data.dart';

Widget wrap(Widget child, {double textScaler = 1.0}) {
  return MaterialApp(
    theme: schoolThemeDataFor(SchoolThemeMode.light),
    builder: (context, widget) {
      return MediaQuery(
        data: MediaQuery.of(context).copyWith(
          textScaler: TextScaler.linear(textScaler),
        ),
        child: widget!,
      );
    },
    home: child,
  );
}

void _noop(String _) {}

Future<List<String>> tapAllTiles(
  WidgetTester tester,
  HomeBentoPage page,
) async {
  final destinations = <String>[];
  await tester.pumpWidget(
    wrap(
      HomeBentoPage(
        role: page.role,
        tiles: page.tiles,
        onNavigate: destinations.add,
        greeting: page.greeting,
      ),
    ),
  );
  await tester.pumpAndSettle();
  for (final tile in page.tiles) {
    await tester.ensureVisible(find.byKey(ValueKey(tile.id)));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(ValueKey(tile.id)));
    await tester.pump();
  }
  return destinations;
}

void main() {
  group('parent Home tiles fire the right destination', () {
    testWidgets('every parent tile navigates to its filtered module', (tester) async {
      final tiles = parentHomeTiles(sampleParentData());
      final destinations = await tapAllTiles(
        tester,
        HomeBentoPage(
          role: HomeRole.parent,
          tiles: tiles,
          onNavigate: (_) {},
        ),
      );
      expect(destinations, [
        '/learning/attendance?child=child-1&term=2026-27-T2',
        '/learning/results/half-yearly?child=child-1&term=2026-27-T2',
        '/learning/timetable?child=child-1&term=2026-27-T2&period=P4',
        '/fees/invoices/inv-2026-1042',
        '/campus/transport/live?route=7&trip=trip-7-morning',
        '/messages/alerts/notice-ptm-12dec',
        '/messages/threads/thread-teacher-8a',
      ]);
    });

    testWidgets('attendance figure appears exactly once', (tester) async {
      final tiles = parentHomeTiles(sampleParentData());
      await tester.pumpWidget(
        wrap(
          HomeBentoPage(
            role: HomeRole.parent,
            tiles: tiles,
            onNavigate: (_) {},
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('96.2%'), findsOneWidget);
      expect(find.text('₹17,625'), findsOneWidget);
    });
  });

  group('student Home tiles', () {
    testWidgets('every student tile navigates, and there is no fee tile', (tester) async {
      final tiles = studentHomeTiles(sampleStudentData());
      expect(tiles.map((tile) => tile.id), isNot(contains('fees')));
      final destinations = await tapAllTiles(
        tester,
        HomeBentoPage(
          role: HomeRole.student,
          tiles: tiles,
          onNavigate: (_) {},
        ),
      );
      expect(destinations, [
        '/learning/attendance?child=child-1&term=2026-27-T2',
        '/learning/results/half-yearly?child=child-1&term=2026-27-T2',
        '/learning/timetable?child=child-1&term=2026-27-T2&period=P4',
        '/campus/transport/live?route=7&trip=trip-7-morning',
        '/messages/alerts/notice-ptm-12dec',
        '/messages/threads/thread-teacher-8a',
      ]);
    });
  });

  group('teacher Home tiles', () {
    testWidgets('every teacher tile navigates to its pre-selected screen', (tester) async {
      final tiles = teacherHomeTiles(sampleTeacherData);
      final destinations = await tapAllTiles(
        tester,
        HomeBentoPage(
          role: HomeRole.teacher,
          tiles: tiles,
          onNavigate: (_) {},
        ),
      );
      expect(destinations, [
        '/staff/attendance/mark?period=P1&class=8-A',
        '/staff/approvals',
        '/staff/marks/entry?class=8-A&subject=Mathematics',
      ]);
    });
  });

  group('warden Home tiles', () {
    testWidgets('every warden tile navigates', (tester) async {
      final tiles = wardenHomeTiles(sampleWardenData);
      final destinations = await tapAllTiles(
        tester,
        HomeBentoPage(
          role: HomeRole.warden,
          tiles: tiles,
          onNavigate: (_) {},
        ),
      );
      expect(destinations, [
        '/hostel/occupancy',
        '/hostel/out-passes?status=pending',
        '/hostel/roll-call',
      ]);
    });
  });

  group('transport Home tiles', () {
    testWidgets('every transport tile navigates', (tester) async {
      final tiles = transportHomeTiles(sampleTransportData);
      final destinations = await tapAllTiles(
        tester,
        HomeBentoPage(
          role: HomeRole.transport,
          tiles: tiles,
          onNavigate: (_) {},
        ),
      );
      expect(destinations, [
        '/campus/transport/routes/route-7',
        '/campus/transport/live?trip=trip-7-morning',
        '/campus/transport/riders?route=route-7',
      ]);
    });
  });

  group('Home states', () {
    testWidgets('loading shows a skeleton, not a spinner', (tester) async {
      await tester.pumpWidget(
        wrap(
          const HomeBentoPage(
            role: HomeRole.parent,
            tiles: [],
            onNavigate: _noop,
            loading: true,
          ),
        ),
      );
      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.byType(SkeletonBento), findsOneWidget);
    });

    testWidgets('empty explains and offers the next action', (tester) async {
      var acted = false;
      await tester.pumpWidget(
        wrap(
          HomeBentoPage(
            role: HomeRole.parent,
            tiles: const [],
            onNavigate: (_) {},
            emptyActionLabel: 'View timetable',
            onEmptyAction: () => acted = true,
          ),
        ),
      );
      expect(find.text('Nothing to show yet'), findsOneWidget);
      await tester.tap(find.text('View timetable'));
      expect(acted, isTrue);
    });

    testWidgets('error shows the message, retry, and correlation ID', (tester) async {
      var retried = false;
      await tester.pumpWidget(
        wrap(
          HomeBentoPage(
            role: HomeRole.parent,
            tiles: const [],
            onNavigate: (_) {},
            errorMessage: 'The server returned an error.',
            correlationId: 'corr-456',
            onRetry: () => retried = true,
          ),
        ),
      );
      expect(find.text('Reference: corr-456'), findsOneWidget);
      await tester.tap(find.text('Retry'));
      expect(retried, isTrue);
    });

    testWidgets('offline shows the banner above the last-synced tiles', (tester) async {
      await tester.pumpWidget(
        wrap(
          HomeBentoPage(
            role: HomeRole.parent,
            tiles: parentHomeTiles(sampleParentData()),
            onNavigate: (_) {},
            offline: true,
            lastSyncedLabel: '10:15 AM',
          ),
        ),
      );
      expect(find.textContaining('Last synced 10:15 AM'), findsOneWidget);
      expect(find.text('96.2%'), findsOneWidget);
    });

    testWidgets('no permission names the missing access', (tester) async {
      await tester.pumpWidget(
        wrap(
          const HomeBentoPage(
            role: HomeRole.parent,
            tiles: [],
            onNavigate: _noop,
            noPermission: true,
          ),
        ),
      );
      expect(
        find.text('You do not have access to this Home'),
        findsOneWidget,
      );
    });

    testWidgets('parent home does not clip or overflow at 200% text scale', (tester) async {
      await tester.pumpWidget(
        wrap(
          HomeBentoPage(
            role: HomeRole.parent,
            tiles: parentHomeTiles(sampleParentData()),
            onNavigate: (_) {},
          ),
          textScaler: 2.0,
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.text('96.2%'), findsOneWidget);
    });
  });
}
