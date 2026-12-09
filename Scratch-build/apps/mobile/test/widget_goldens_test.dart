import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:school_platform/core/ui/ui.dart';
import 'package:school_platform/theme/app_theme.dart';
import 'package:school_platform/theme/theme_mode.dart';

/// Headless golden tests for the lavender widget library, in
/// lavender and lavenderDark. They assert the rendered layout in
/// each mode; they are not a check of how a widget feels on a real
/// device. No network images or fonts are used: trailing images
/// are plain coloured placeholder boxes until the §6 images unit
/// lands the real renders.

Widget _placeholderImage(BuildContext context) {
  final colors = schoolColorsOf(context);
  return Container(
    decoration: BoxDecoration(
      color: colors.brandPrimaryContainer,
      borderRadius: BorderRadius.circular(SchoolRadius.card),
    ),
    child: Icon(
      Icons.image_outlined,
      size: SchoolSpacing.xl,
      color: colors.brandPrimary,
    ),
  );
}

Widget _sampleObjectCard() {
  return Builder(
    builder: (context) => ObjectCard(
      title: 'Asha Smoke',
      linkSubtitle: 'Grade 8 · Section A',
      trailingImage: _placeholderImage(context),
      status: Text(
        'Attendance 92% · Homework 88%',
        style: SchoolType.caption.copyWith(
          color: schoolColorsOf(context).textTextSecondary,
        ),
      ),
      onTap: () {},
    ),
  );
}

Widget _sampleHeroCard() {
  return Builder(
    builder: (context) => HeroPromoCard(
      eyebrow: 'Parent-teacher meeting',
      headline: 'Meet Asha\u2019s teachers on Saturday',
      linkLabel: 'Explore now',
      trailingImage: _placeholderImage(context),
      onTap: () {},
    ),
  );
}

Widget _sampleFeedCard() {
  return Builder(
    builder: (context) => FeedCard(
      title: 'Fee due \u20b98,500',
      subtitle: 'INV-000002 · Overdue',
      linkLabel: 'Pay now',
      trailingImage: _placeholderImage(context),
      onTap: () {},
    ),
  );
}

Widget _samplePillNav() {
  return FloatingPillNav(
    items: const [
      FloatingPillNavItem(icon: Icons.home_outlined, label: 'Home'),
      FloatingPillNavItem(icon: Icons.school_outlined, label: 'Learning'),
      FloatingPillNavItem(icon: Icons.payment_outlined, label: 'Pay'),
      FloatingPillNavItem(
        icon: Icons.message_outlined,
        label: 'Messages',
        badgeCount: 2,
      ),
    ],
    activeIndex: 1,
    onTap: (_) {},
  );
}

Widget _sampleStepper() {
  return const VerticalStepper(
    steps: [
      VerticalStep(
        title: 'Verify phone',
        subtitle: 'Done',
        state: VerticalStepState.complete,
      ),
      VerticalStep(
        title: 'Find your school',
        subtitle: 'Greenwood High',
        state: VerticalStepState.active,
      ),
      VerticalStep(title: 'Link child'),
      VerticalStep(title: 'Turn on alerts'),
    ],
  );
}

Widget _sampleSheet() {
  return PreviewWithSheet(
    preview: Builder(
      builder: (context) => Container(
        color: schoolColorsOf(context).surfaceBg,
        alignment: Alignment.topCenter,
        child: Padding(
          padding: EdgeInsets.only(top: SchoolSpacing.xxxl),
          child: Text(
            'Invoice preview',
            style: SchoolType.title.copyWith(
              color: schoolColorsOf(context).textTextPrimary,
            ),
          ),
        ),
      ),
    ),
    title: 'Invoice INV-000002',
    primaryLabel: 'Pay \u20b98,500',
    onPrimary: () {},
    onBack: () {},
    onDone: () {},
    sheetContent: const Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        SettingsRow(label: 'Student', value: 'Asha Smoke', onTap: null),
        SettingsRow(label: 'Instalment', stepperValue: 1),
        SettingsRow(label: 'Pay with', value: 'UPI', onTap: null),
      ],
    ),
  );
}

Widget _sampleDock() {
  return ActionDock(
    items: [
      ActionDockItem(icon: Icons.send_outlined, label: 'Submit', onTap: () {}),
      ActionDockItem(icon: Icons.share_outlined, label: 'Share', onTap: () {}),
      ActionDockItem(
        icon: Icons.picture_as_pdf_outlined,
        label: 'Save PDF',
        onTap: () {},
      ),
      ActionDockItem(
        icon: Icons.person_outline,
        label: 'Send to teacher',
        onTap: () {},
      ),
    ],
  );
}

Widget _sampleSettingsRows() {
  return const Column(
    mainAxisSize: MainAxisSize.min,
    children: [
      SettingsRow(label: 'Children', value: 'Asha Smoke', onTap: null),
      SettingsRow(label: 'Instalment', stepperValue: 1),
      SettingsRow(label: 'Theme', value: 'Lavender', onTap: null),
    ],
  );
}

Widget _sampleTabs() {
  return EditorialTabs(
    tabs: const ['Today', 'Timetable', 'Results', 'Homework'],
    selectedIndex: 0,
    onSelected: (_) {},
  );
}

Widget _sampleCapsList() {
  return const CapsList(
    items: [
      CapsListItem(label: 'Science', isNew: true),
      CapsListItem(label: 'Mathematics'),
      CapsListItem(label: 'English', isNew: true),
    ],
  );
}

Future<void> _pumpSample(
  WidgetTester tester,
  Widget child,
  SchoolThemeMode mode, {
  bool fullScreen = false,
}) async {
  tester.view.physicalSize = const Size(780, 1688);
  tester.view.devicePixelRatio = 2.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  final Widget home = fullScreen
      ? child
      : Scaffold(
          body: SafeArea(
            child: Padding(
              padding: EdgeInsets.all(SchoolSpacing.lg),
              child: Align(
                alignment: Alignment.topCenter,
                child: child,
              ),
            ),
          ),
        );
  await tester.pumpWidget(
    MaterialApp(theme: schoolThemeDataFor(mode), home: home),
  );
  await tester.pumpAndSettle();
}

Future<void> _golden(
  WidgetTester tester,
  Widget child,
  Type finderType,
  String name,
  SchoolThemeMode mode, {
  bool fullScreen = false,
  Finder? finder,
}) async {
  await _pumpSample(tester, child, mode, fullScreen: fullScreen);
  await expectLater(
    finder ?? find.byType(finderType),
    matchesGoldenFile('goldens/$name.png'),
  );
}

String _modeName(SchoolThemeMode mode) =>
    mode == SchoolThemeMode.lavender ? 'lavender' : 'lavender_dark';

void main() {
  group('Lavender widget goldens', () {
    for (final mode in [
      SchoolThemeMode.lavender,
      SchoolThemeMode.lavenderDark,
    ]) {
      final suffix = _modeName(mode);
      testWidgets('tint scaffold, $suffix', (tester) async {
        await _golden(
          tester,
          TintScaffold(
            title: 'My Children',
            subtitle: 'Greenwood High',
            actions: [
              RoundIconButton(icon: Icons.add, onPressed: () {}),
            ],
            body: _sampleObjectCard(),
            bottomNav: _samplePillNav(),
          ),
          TintScaffold,
          'tint_scaffold_$suffix',
          mode,
          fullScreen: true,
        );
      });

      testWidgets('object card, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleObjectCard(),
          ObjectCard,
          'object_card_$suffix',
          mode,
        );
      });

      testWidgets('hero promo card, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleHeroCard(),
          HeroPromoCard,
          'hero_promo_card_$suffix',
          mode,
        );
      });

      testWidgets('feed card, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleFeedCard(),
          FeedCard,
          'feed_card_$suffix',
          mode,
        );
      });

      testWidgets('round icon button, $suffix', (tester) async {
        await _golden(
          tester,
          RoundIconButton(icon: Icons.add, onPressed: () {}),
          RoundIconButton,
          'round_icon_button_$suffix',
          mode,
        );
      });

      testWidgets('initials avatar, $suffix', (tester) async {
        await _golden(
          tester,
          const InitialsAvatar(name: 'Asha Smoke'),
          InitialsAvatar,
          'initials_avatar_$suffix',
          mode,
        );
      });

      testWidgets('floating pill nav, $suffix', (tester) async {
        await _golden(
          tester,
          _samplePillNav(),
          FloatingPillNav,
          'floating_pill_nav_$suffix',
          mode,
        );
      });

      testWidgets('vertical stepper, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleStepper(),
          VerticalStepper,
          'vertical_stepper_$suffix',
          mode,
        );
      });

      testWidgets('preview with sheet, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleSheet(),
          PreviewWithSheet,
          'preview_with_sheet_$suffix',
          mode,
          fullScreen: true,
        );
      });

      testWidgets('action dock, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleDock(),
          ActionDock,
          'action_dock_$suffix',
          mode,
        );
      });

      testWidgets('settings rows, $suffix', (tester) async {
        await _golden(
          tester,
          KeyedSubtree(
            key: const ValueKey<String>('settings-rows'),
            child: _sampleSettingsRows(),
          ),
          SettingsRow,
          'settings_row_$suffix',
          mode,
          finder: find.byKey(const ValueKey<String>('settings-rows')),
        );
      });

      testWidgets('editorial tabs, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleTabs(),
          EditorialTabs,
          'editorial_tabs_$suffix',
          mode,
        );
      });

      testWidgets('caps list, $suffix', (tester) async {
        await _golden(
          tester,
          _sampleCapsList(),
          CapsList,
          'caps_list_$suffix',
          mode,
        );
      });
    }
  });

  group('Lavender widget behaviour', () {
    testWidgets('floating pill nav reports the tapped index', (tester) async {
      var tapped = -1;
      await _pumpSample(
        tester,
        FloatingPillNav(
          items: const [
            FloatingPillNavItem(icon: Icons.home_outlined, label: 'Home'),
            FloatingPillNavItem(icon: Icons.school_outlined, label: 'Learning'),
          ],
          activeIndex: 0,
          onTap: (index) => tapped = index,
        ),
        SchoolThemeMode.lavender,
      );
      await tester.tap(find.byIcon(Icons.school_outlined));
      expect(tapped, 1);
    });

    testWidgets('object card fires onTap and meets the touch target',
        (tester) async {
      var tapped = false;
      await _pumpSample(
        tester,
        ObjectCard(title: 'Asha Smoke', onTap: () => tapped = true),
        SchoolThemeMode.lavender,
      );
      await tester.tap(find.byType(ObjectCard));
      expect(tapped, isTrue);
      final size = tester.getSize(find.byType(ObjectCard));
      expect(size.height, greaterThanOrEqualTo(SchoolTouch.minTarget));
    });

    testWidgets('settings stepper reports increment', (tester) async {
      var value = 1;
      await _pumpSample(
        tester,
        StatefulBuilder(
          builder: (context, setState) => SettingsRow(
            label: 'Instalment',
            stepperValue: value,
            onIncrement: () => setState(() => value += 1),
            onDecrement: () => setState(() => value -= 1),
          ),
        ),
        SchoolThemeMode.lavender,
      );
      await tester.tap(find.byIcon(Icons.add));
      await tester.pump();
      expect(value, 2);
      expect(find.text('2'), findsOneWidget);
    });
  });
}
