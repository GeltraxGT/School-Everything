import 'dart:math' as math;

import 'package:flutter/cupertino.dart' show CupertinoIcons;
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/components/components.dart';
import 'package:school_platform/core/ui/pickers.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';
import 'package:school_platform/core/ui/feed_card.dart';
import 'package:school_platform/core/ui/hero_promo_card.dart';
import 'package:school_platform/core/ui/round_icon_button.dart';

Widget wrap(
  Widget child, {
  SchoolThemeMode mode = SchoolThemeMode.light,
  double textScaler = 1.0,
}) {
  return MaterialApp(
    theme: schoolThemeDataFor(mode),
    builder: (context, widget) {
      return MediaQuery(
        data: MediaQuery.of(
          context,
        ).copyWith(textScaler: TextScaler.linear(textScaler)),
        child: widget!,
      );
    },
    home: Scaffold(body: child),
  );
}

double _luminance(Color color) {
  double channel(int value) {
    final c = value / 255;
    return c <= 0.03928
        ? c / 12.92
        : math.pow((c + 0.055) / 1.055, 2.4).toDouble();
  }

  return 0.2126 * channel((color.r * 255.0).round().clamp(0, 255)) +
      0.7152 * channel((color.g * 255.0).round().clamp(0, 255)) +
      0.0722 * channel((color.b * 255.0).round().clamp(0, 255));
}

double _ratio(Color foreground, Color background) {
  final l1 = _luminance(foreground);
  final l2 = _luminance(background);
  final lighter = l1 > l2 ? l1 : l2;
  final darker = l1 > l2 ? l2 : l1;
  return (lighter + 0.05) / (darker + 0.05);
}

void main() {
  group('MoneyAmount', () {
    test('formats Indian grouping', () {
      expect(formatIndianRupees(1762500), '₹17,625');
      expect(formatIndianRupees(1000000000), '₹1,00,00,000');
      expect(formatIndianRupees(0), '₹0');
      expect(formatIndianRupees(100), '₹1');
      expect(formatIndianRupees(100000), '₹1,000');
      expect(formatIndianRupees(10000000), '₹1,00,000');
    });

    testWidgets('due and overdue states name the state in words', (
      tester,
    ) async {
      await tester.pumpWidget(
        wrap(
          const Column(
            children: [
              MoneyAmount(
                paise: 1762500,
                state: MoneyState.due,
                showStateLabel: true,
              ),
              MoneyAmount(
                paise: 1762500,
                state: MoneyState.overdue,
                showStateLabel: true,
              ),
              MoneyAmount(
                paise: 1762500,
                state: MoneyState.paid,
                showStateLabel: true,
              ),
            ],
          ),
        ),
      );
      expect(find.text('Due'), findsOneWidget);
      expect(find.text('Overdue'), findsOneWidget);
      expect(find.text('Paid'), findsOneWidget);
      expect(find.text('₹17,625'), findsNWidgets(3));
    });
  });

  group('ListRow flexible value column', () {
    testWidgets(
      'long value, long name, and crore amount do not overflow at 200% text scale',
      (tester) async {
        await tester.pumpWidget(
          wrap(
            const SingleChildScrollView(
              child: Column(
                children: [
                  ListRow(
                    label: 'Attendance',
                    value: 'Present · all 6 periods',
                  ),
                  ListRow(
                    label: 'Student',
                    value: 'Venkata Subramanian Krishnamurthy Iyer-Chandran',
                  ),
                  ListRow(
                    label: 'Fee',
                    valueWidget: MoneyAmount(paise: 1000000000),
                  ),
                ],
              ),
            ),
            textScaler: 2.0,
          ),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        expect(find.text('Present · all 6 periods'), findsOneWidget);
        expect(
          find.text('Venkata Subramanian Krishnamurthy Iyer-Chandran'),
          findsOneWidget,
        );
        expect(find.text('₹1,00,00,000'), findsOneWidget);
      },
    );
  });

  group('states', () {
    testWidgets('ErrorState shows the message, retry, and correlation ID', (
      tester,
    ) async {
      var retried = false;
      await tester.pumpWidget(
        wrap(
          ErrorState(
            title: 'Could not load',
            message: 'The server returned an error.',
            correlationId: 'corr-123',
            onRetry: () => retried = true,
          ),
        ),
      );
      expect(find.text('Reference: corr-123'), findsOneWidget);
      await tester.tap(find.text('Retry'));
      expect(retried, isTrue);
    });

    testWidgets('EmptyState offers its next action', (tester) async {
      var acted = false;
      await tester.pumpWidget(
        wrap(
          EmptyState(
            title: 'Nothing here',
            body: 'Nothing has arrived yet.',
            actionLabel: 'View timetable',
            onAction: () => acted = true,
          ),
        ),
      );
      await tester.tap(find.text('View timetable'));
      expect(acted, isTrue);
    });

    testWidgets('OfflineBanner keeps its last-synced label', (tester) async {
      await tester.pumpWidget(
        wrap(const OfflineBanner(lastSyncedLabel: '10:15 AM')),
      );
      expect(find.textContaining('Last synced 10:15 AM'), findsOneWidget);
    });

    testWidgets('Skeleton renders without a spinner', (tester) async {
      await tester.pumpWidget(wrap(const SkeletonBento()));
      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.byType(Skeleton), findsWidgets);
    });
  });

  group('Switchers, inputs', () {
    testWidgets('RoleSwitcher fires the selected role', (tester) async {
      String? picked;
      await tester.pumpWidget(
        wrap(
          RoleSwitcher<String>(
            options: const [
              SwitcherOption(value: 'parent', label: 'Parent'),
              SwitcherOption(value: 'teacher', label: 'Teacher'),
            ],
            selected: 'parent',
            onSelected: (value) => picked = value,
          ),
        ),
      );
      await tester.tap(find.text('Teacher'));
      expect(picked, 'teacher');
    });

    testWidgets(
      'ChildSwitcher with one child renders plain text, not a control',
      (tester) async {
        await tester.pumpWidget(
          wrap(
            ChildSwitcher(
              children: const [
                SwitcherOption(value: 'child-1', label: 'Aarav Sharma'),
              ],
              selectedId: 'child-1',
              onSelected: (_) {},
            ),
          ),
        );
        expect(find.text('Aarav Sharma'), findsOneWidget);
        expect(find.byType(SheetDropdown<String>), findsNothing);
      },
    );

    testWidgets('SearchField reports text and clears', (tester) async {
      var last = '';
      await tester.pumpWidget(
        wrap(
          SearchField(hintText: 'Search', onChanged: (value) => last = value),
        ),
      );
      await tester.enterText(find.byType(TextField), 'maths');
      await tester.pump();
      expect(last, 'maths');
      await tester.tap(find.byIcon(CupertinoIcons.xmark_circle_fill));
      await tester.pump();
      expect(last, '');
    });

    testWidgets('FilterBar fires the chosen filter', (tester) async {
      String? picked;
      await tester.pumpWidget(
        wrap(
          FilterBar<String>(
            options: const [
              FilterOption(value: 'all', label: 'All'),
              FilterOption(value: 'due', label: 'Due'),
            ],
            selected: 'all',
            onSelected: (value) => picked = value,
          ),
        ),
      );
      await tester.tap(find.text('Due'));
      expect(picked, 'due');
    });

    testWidgets('ThemeModeSelector switches the controller mode', (
      tester,
    ) async {
      final controller = ThemeModeController();
      await tester.pumpWidget(wrap(ThemeModeSelector(controller: controller)));
      await tester.tap(find.text('Dark'));
      expect(controller.mode, SchoolThemeMode.dark);
      await tester.tap(find.text('High contrast'));
      expect(controller.mode, SchoolThemeMode.highContrast);
    });

    testWidgets('SubjectChip always prints the subject name', (tester) async {
      await tester.pumpWidget(
        wrap(const SubjectChip(subject: Subject.maths, label: 'Mathematics')),
      );
      expect(find.text('Mathematics'), findsOneWidget);
    });

    testWidgets('StatusPill always prints its label', (tester) async {
      await tester.pumpWidget(
        wrap(const StatusPill(label: 'Delayed', kind: PillKind.warning)),
      );
      expect(find.text('Delayed'), findsOneWidget);
    });
  });

  group('token contrast', () {
    test(
      'text clears 4.5 to 1 and large numerals clear 3 to 1 in every mode',
      () {
        for (final mode in SchoolThemeMode.values) {
          final colors = colorsFor(mode);
          for (final text in [
            colors.textTextPrimary,
            colors.textTextSecondary,
            colors.textTextMuted,
          ]) {
            for (final surface in [
              colors.surfaceBg,
              colors.surfaceSurface,
              colors.surfaceSurfaceRaised,
            ]) {
              expect(
                _ratio(text, surface),
                greaterThanOrEqualTo(4.5),
                reason: '$mode text $text on $surface',
              );
            }
          }
          expect(
            _ratio(colors.textTextPrimary, colors.surfaceBg),
            greaterThanOrEqualTo(3.0),
            reason: '$mode large numerals',
          );
        }
      },
    );

    test('lavender is the default theme and carries the §2.1 tokens', () {
      expect(ThemeModeController().mode, SchoolThemeMode.lavender);
      final theme = schoolThemeDataFor(SchoolThemeMode.lavender);
      expect(theme.scaffoldBackgroundColor, const Color(0xFFEFF2F5));
      expect(theme.colorScheme.primary, const Color(0xFF1655F0));
      expect(theme.colorScheme.surface, const Color(0xFFFCFCFC));
      final dark = schoolThemeDataFor(SchoolThemeMode.lavenderDark);
      expect(dark.scaffoldBackgroundColor, const Color(0xFF14131F));
      expect(dark.colorScheme.primary, const Color(0xFF8C8CFF));
      expect(dark.brightness, Brightness.dark);
      expect(SchoolType.display.fontFamily, 'Hanken Grotesk');
      expect(SchoolType.display.fontSize, 30);
      expect(
        gradientHeroFor(SchoolThemeMode.lavender).colors.first,
        const Color(0xFF1655F0),
      );
    });
  });

  group('phoneUI H2 cards', () {
    testWidgets('HeroPromoCard shows the eyebrow as written', (tester) async {
      await tester.pumpWidget(
        wrap(
          const HeroPromoCard(
            eyebrow: 'This week',
            headline: 'Exam week starts Monday',
            linkLabel: 'Explore now',
          ),
        ),
      );
      expect(find.text('This week'), findsOneWidget);
    });

    testWidgets('FeedCard fires onTap and meets the touch target', (
      tester,
    ) async {
      var tapped = false;
      await tester.pumpWidget(
        wrap(
          FeedCard(
            title: 'Maths',
            subtitle: 'Ms Rao',
            linkLabel: 'Open',
            onTap: () => tapped = true,
          ),
        ),
      );
      await tester.tap(find.byType(FeedCard));
      expect(tapped, isTrue);
      expect(
        tester.getSize(find.byType(FeedCard)).height,
        greaterThanOrEqualTo(SchoolTouch.minTarget),
      );
    });

    testWidgets('RoundIconButton is at least 44pt and fires onPressed', (
      tester,
    ) async {
      var pressed = false;
      await tester.pumpWidget(
        wrap(
          RoundIconButton(
            icon: Icons.add,
            tooltip: 'Link child',
            onPressed: () => pressed = true,
          ),
        ),
      );
      await tester.tap(find.byType(RoundIconButton));
      expect(pressed, isTrue);
      final size = tester.getSize(find.byType(RoundIconButton));
      expect(size.width, greaterThanOrEqualTo(SchoolTouch.minTarget));
      expect(size.height, greaterThanOrEqualTo(SchoolTouch.minTarget));
    });
  });
}
