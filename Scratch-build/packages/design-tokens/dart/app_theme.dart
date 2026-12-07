// GENERATED FILE. Do not edit by hand.
// Source: tokens.json. Regenerate: python3 scripts/generate.py

import 'package:flutter/material.dart';

/// Theme mode. High contrast is the D13 rule set (black on white,
/// 3px focus outlines, 48px targets, status as text plus symbol).
enum SchoolThemeMode { light, dark, highContrast }

/// All colours for one mode, generated from tokens.json.
class SchoolColors {
  final Color brandOnPrimary;
  final Color brandPrimary;
  final Color brandPrimaryContainer;
  final Color statusDanger;
  final Color statusInfo;
  final Color statusSuccess;
  final Color statusWarning;
  final Color subjectsArt;
  final Color subjectsCs;
  final Color subjectsEnglish;
  final Color subjectsHindi;
  final Color subjectsMaths;
  final Color subjectsPe;
  final Color subjectsScience;
  final Color subjectsSocial;
  final Color surfaceBg;
  final Color surfaceBorder;
  final Color surfaceDivider;
  final Color surfaceSurface;
  final Color surfaceSurfaceRaised;
  final Color textTextMuted;
  final Color textTextPrimary;
  final Color textTextSecondary;
  const SchoolColors({
    required this.brandOnPrimary,
    required this.brandPrimary,
    required this.brandPrimaryContainer,
    required this.statusDanger,
    required this.statusInfo,
    required this.statusSuccess,
    required this.statusWarning,
    required this.subjectsArt,
    required this.subjectsCs,
    required this.subjectsEnglish,
    required this.subjectsHindi,
    required this.subjectsMaths,
    required this.subjectsPe,
    required this.subjectsScience,
    required this.subjectsSocial,
    required this.surfaceBg,
    required this.surfaceBorder,
    required this.surfaceDivider,
    required this.surfaceSurface,
    required this.surfaceSurfaceRaised,
    required this.textTextMuted,
    required this.textTextPrimary,
    required this.textTextSecondary,
  });
}

/// light colours from tokens.json.
const SchoolColors schoolColorsLight = SchoolColors(
  brandOnPrimary: Color(0xFFFFFFFF),
  brandPrimary: Color(0xFF0B6B3A),
  brandPrimaryContainer: Color(0xFFE7EDE6),
  statusDanger: Color(0xFFB3261E),
  statusInfo: Color(0xFF2F5D8A),
  statusSuccess: Color(0xFF0B6B3A),
  statusWarning: Color(0xFF8A5A00),
  subjectsArt: Color(0xFF8E2470),
  subjectsCs: Color(0xFF1565C0),
  subjectsEnglish: Color(0xFF0E7C86),
  subjectsHindi: Color(0xFFB51F5C),
  subjectsMaths: Color(0xFF5B4DBC),
  subjectsPe: Color(0xFFC2500A),
  subjectsScience: Color(0xFF2E7D32),
  subjectsSocial: Color(0xFF9A6B0F),
  surfaceBg: Color(0xFFFBF8F1),
  surfaceBorder: Color(0xFFDDD3C0),
  surfaceDivider: Color(0xFFE8E0CF),
  surfaceSurface: Color(0xFFFFFDF8),
  surfaceSurfaceRaised: Color(0xFFFFFFFF),
  textTextMuted: Color(0xFF6F6858),
  textTextPrimary: Color(0xFF211C15),
  textTextSecondary: Color(0xFF5C5546),
);

/// dark colours from tokens.json.
const SchoolColors schoolColorsDark = SchoolColors(
  brandOnPrimary: Color(0xFF0D1F13),
  brandPrimary: Color(0xFF4CC27E),
  brandPrimaryContainer: Color(0xFF223528),
  statusDanger: Color(0xFFFF7A6E),
  statusInfo: Color(0xFF8FB8DD),
  statusSuccess: Color(0xFF4CC27E),
  statusWarning: Color(0xFFF2B13C),
  subjectsArt: Color(0xFFE08AC2),
  subjectsCs: Color(0xFF7FB3F0),
  subjectsEnglish: Color(0xFF5EC8D2),
  subjectsHindi: Color(0xFFEF7FAE),
  subjectsMaths: Color(0xFFA99BF0),
  subjectsPe: Color(0xFFF09A5C),
  subjectsScience: Color(0xFF6FC77E),
  subjectsSocial: Color(0xFFE0B34E),
  surfaceBg: Color(0xFF181510),
  surfaceBorder: Color(0xFF453D2F),
  surfaceDivider: Color(0xFF3A332A),
  surfaceSurface: Color(0xFF221E17),
  surfaceSurfaceRaised: Color(0xFF2A251C),
  textTextMuted: Color(0xFFA89D87),
  textTextPrimary: Color(0xFFF3ECDD),
  textTextSecondary: Color(0xFFC3B8A2),
);

/// highContrast colours from tokens.json.
const SchoolColors schoolColorsHighContrast = SchoolColors(
  brandOnPrimary: Color(0xFFFFFFFF),
  brandPrimary: Color(0xFF0033CC),
  brandPrimaryContainer: Color(0xFFFFDD00),
  statusDanger: Color(0xFFA80000),
  statusInfo: Color(0xFF0033CC),
  statusSuccess: Color(0xFF005C1F),
  statusWarning: Color(0xFF6B3D00),
  subjectsArt: Color(0xFF8E2470),
  subjectsCs: Color(0xFF1565C0),
  subjectsEnglish: Color(0xFF0E7C86),
  subjectsHindi: Color(0xFFB51F5C),
  subjectsMaths: Color(0xFF5B4DBC),
  subjectsPe: Color(0xFFC2500A),
  subjectsScience: Color(0xFF2E7D32),
  subjectsSocial: Color(0xFF9A6B0F),
  surfaceBg: Color(0xFFFFFFFF),
  surfaceBorder: Color(0xFF000000),
  surfaceDivider: Color(0xFF595959),
  surfaceSurface: Color(0xFFFFFFFF),
  surfaceSurfaceRaised: Color(0xFFF2F2F2),
  textTextMuted: Color(0xFF595959),
  textTextPrimary: Color(0xFF000000),
  textTextSecondary: Color(0xFF1A1A1A),
);

/// Spacing in logical pixels (4pt grid).
class SchoolSpacing {
  static const double lg = 16;
  static const double md = 12;
  static const double sm = 8;
  static const double xl = 24;
  static const double xs = 4;
  static const double xxl = 32;
  static const double xxxl = 48;
}

/// Corner radii in logical pixels.
class SchoolRadius {
  static const double control = 8;
  static const double sheet = 20;
  static const double tile = 14;
}

/// Elevation levels. 0 rows, 1 tiles, 3 sheets and menus.
class SchoolElevation {
  static const double row = 0;
  static const double tile = 1;
  static const double sheet = 3;
}

/// Motion durations in milliseconds. Standard easing is
/// Curves.easeOut; honour reduced motion by skipping animation.
class SchoolMotion {
  static const Duration press = Duration(milliseconds: 150);
  static const Duration push = Duration(milliseconds: 250);
}

/// Minimum touch target side in logical pixels.
class SchoolTouch {
  static const double minTarget = 44;
  static const double minTargetHighContrast = 48;
}

/// Type scale. All figures use tabular numerals (FontFeature.tabularFigures).
class SchoolType {
  static const TextStyle display = TextStyle(
    fontFamily: 'Georgia',
    fontSize: 34,
    height: 1.15,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.01,
    fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  );
  static const TextStyle title = TextStyle(
    fontFamily: 'Georgia',
    fontSize: 22,
    height: 1.15,
    fontWeight: FontWeight.w700,
    letterSpacing: -0.01,
    fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  );
  static const TextStyle headline = TextStyle(
    fontSize: 17,
    height: 1.4,
    fontWeight: FontWeight.w700,
    fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  );
  static const TextStyle body = TextStyle(
    fontSize: 15,
    height: 1.5,
    fontWeight: FontWeight.w400,
    fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  );
  static const TextStyle label = TextStyle(
    fontSize: 13,
    height: 1.4,
    fontWeight: FontWeight.w600,
    letterSpacing: 0.12,
    fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  );
  static const TextStyle caption = TextStyle(
    fontSize: 12,
    height: 1.4,
    fontWeight: FontWeight.w400,
    fontFeatures: <FontFeature>[FontFeature.tabularFigures()],
  );
}

SchoolColors colorsFor(SchoolThemeMode mode) {
  switch (mode) {
    case SchoolThemeMode.light:
      return schoolColorsLight;
    case SchoolThemeMode.dark:
      return schoolColorsDark;
    case SchoolThemeMode.highContrast:
      return schoolColorsHighContrast;
  }
}

/// ThemeData built only from generated tokens. No hard-coded values.
ThemeData schoolThemeData(SchoolThemeMode mode) {
  final SchoolColors c = colorsFor(mode);
  final bool dark = mode != SchoolThemeMode.light;
  return ThemeData(
    brightness: dark ? Brightness.dark : Brightness.light,
    scaffoldBackgroundColor: c.surfaceBg,
    colorScheme: dark
        ? ColorScheme.dark(
            primary: c.brandPrimary,
            onPrimary: c.brandOnPrimary,
            primaryContainer: c.brandPrimaryContainer,
            surface: c.surfaceSurface,
            onSurface: c.textTextPrimary,
            error: c.statusDanger,
          )
        : ColorScheme.light(
            primary: c.brandPrimary,
            onPrimary: c.brandOnPrimary,
            primaryContainer: c.brandPrimaryContainer,
            surface: c.surfaceSurface,
            onSurface: c.textTextPrimary,
            error: c.statusDanger,
          ),
    textTheme: const TextTheme(
      displayLarge: SchoolType.display,
      titleLarge: SchoolType.title,
      headlineMedium: SchoolType.headline,
      bodyMedium: SchoolType.body,
      labelMedium: SchoolType.label,
      bodySmall: SchoolType.caption,
    ),
  );
}
