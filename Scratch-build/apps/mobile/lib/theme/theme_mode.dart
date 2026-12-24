import 'package:flutter/material.dart';

import '../core/ui/glass.dart';
import 'app_theme.dart';

/// Theme-mode state for the app. Lavender is the default; light, dark,
/// lavenderDark, and high contrast are all token modes, so switching mode
/// only swaps the generated [ThemeData]; no widget hard-codes a colour
/// for a mode.
///
/// The controller is held by [SchoolApp] and handed to the settings
/// surface later (U5 wires it into Me). A settings-level switch is
/// enough for this unit: [ThemeModeSelector] in the component library
/// calls [setMode].
class ThemeModeController extends ChangeNotifier {
  ThemeModeController([this._mode = SchoolThemeMode.lavender]);

  SchoolThemeMode _mode;

  SchoolThemeMode get mode => _mode;

  void setMode(SchoolThemeMode mode) {
    if (mode == _mode) return;
    _mode = mode;
    notifyListeners();
  }

  void cycle() {
    setMode(switch (_mode) {
      SchoolThemeMode.lavender => SchoolThemeMode.lavenderDark,
      SchoolThemeMode.lavenderDark => SchoolThemeMode.light,
      SchoolThemeMode.light => SchoolThemeMode.dark,
      SchoolThemeMode.dark => SchoolThemeMode.highContrast,
      SchoolThemeMode.highContrast => SchoolThemeMode.lavender,
    });
  }
}

/// Carries the generated token colours through the widget tree so a
/// component can reach status and subject tokens without importing
/// the generated file or guessing the mode from brightness. The
/// generated theme sets high-contrast brightness to dark while its
/// surfaces are white, so brightness alone cannot tell the modes
/// apart and must never be used for that.
class SchoolThemeExtension extends ThemeExtension<SchoolThemeExtension> {
  const SchoolThemeExtension(this.mode, this.colors);

  final SchoolThemeMode mode;
  final SchoolColors colors;

  @override
  SchoolThemeExtension copyWith({SchoolThemeMode? mode, SchoolColors? colors}) {
    return SchoolThemeExtension(mode ?? this.mode, colors ?? this.colors);
  }

  @override
  SchoolThemeExtension lerp(
    ThemeExtension<SchoolThemeExtension>? other,
    double t,
  ) {
    if (other is! SchoolThemeExtension) return this;
    return t < 0.5 ? this : other;
  }
}

/// [ThemeData] for one token mode, with the extension attached and
/// the text theme tinted to the token text colour. The tint matters
/// in high contrast: the generated theme leaves the text theme
/// untinted, and its dark brightness would otherwise render light
/// default text on a white surface.
ThemeData schoolThemeDataFor(SchoolThemeMode mode) {
  final base = schoolThemeData(mode);
  final colors = colorsFor(mode);
  return withGlassControls(base, mode, colors).copyWith(
    // Material's default tracking (+0.1 to +0.5) makes Hanken look loose.
    typography: base.typography.copyWith(
      englishLike: base.typography.englishLike.apply(letterSpacingFactor: 0),
    ),
    textTheme: base.textTheme.apply(
      fontFamily: SchoolType.body.fontFamily,
      bodyColor: colors.textTextPrimary,
      displayColor: colors.textTextPrimary,
    ),
    extensions: <ThemeExtension<dynamic>>[SchoolThemeExtension(mode, colors)],
  );
}

/// Token colours for the mode in effect. Falls back to brightness
/// when no extension is present (for example a test that pumps a
/// plain [ThemeData]), so components never crash outside the app.
SchoolColors schoolColorsOf(BuildContext context) {
  final extension = Theme.of(context).extension<SchoolThemeExtension>();
  if (extension != null) return extension.colors;
  return Theme.of(context).brightness == Brightness.dark
      ? schoolColorsDark
      : schoolColorsLight;
}

/// The token mode in effect, or light when no extension is present.
SchoolThemeMode schoolModeOf(BuildContext context) {
  return Theme.of(context).extension<SchoolThemeExtension>()?.mode ??
      SchoolThemeMode.light;
}

/// Minimum touch target for the mode in effect. High contrast uses
/// the larger D13 target.
double schoolMinTarget(BuildContext context) {
  return schoolModeOf(context) == SchoolThemeMode.highContrast
      ? SchoolTouch.minTargetHighContrast
      : SchoolTouch.minTarget;
}
