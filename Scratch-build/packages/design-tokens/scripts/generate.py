#!/usr/bin/env python3
"""Generate Dart and CSS themes from tokens.json.

Single source of truth: tokens.json in this package. Nothing else in the
repo may hard-code a colour, size, radius, or duration from these tokens.

Usage (from this package directory):
    python3 scripts/generate.py

Outputs (checked in, deterministic: re-running produces zero diff):
    dart/app_theme.dart        Flutter ThemeData + token constants
    css/tokens.css             CSS custom properties per mode + helpers
    css/tailwind-theme.css     Tailwind v4 @theme fragment

Requires only the Python standard library.
"""

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TOKENS = ROOT / "tokens.json"
MODES = ("light", "dark", "highContrast", "lavender", "lavenderDark")
# Modes whose surfaces are light (brightness.light). Every other mode is
# brightness.dark, including highContrast, whose surfaces are white.
LIGHT_MODES = ("light", "lavender")


def load_tokens():
    with open(TOKENS, encoding="utf-8") as f:
        return json.load(f)


def hex_to_argb(value):
    """6-digit hex -> 0xFFRRGGBB; 8-digit hex -> 0xAARRGGBB (alpha kept)."""
    value = value.lstrip("#")
    if len(value) == 8:
        return "0x" + value.upper()
    return "0xFF" + value.upper()


def gradient_angle_to_alignment(angle):
    """CSS gradient angle (0deg = to top, clockwise) to Flutter begin/end.

    The gradient travels toward (sin a, -cos a); begin is its opposite.
    """
    import math
    a = math.radians(angle)
    x = math.sin(a)
    y = -math.cos(a)
    return (-x, -y), (x, y)


def gradient_stops(stops):
    """Evenly spaced stop positions for n colour stops."""
    n = len(stops)
    if n == 1:
        return [0.0]
    return [round(i / (n - 1), 3) for i in range(n)]


def css_color(stop):
    """A gradient stop as CSS. 6-digit hex passes through unchanged.

    8-digit hex in tokens.json is AARRGGBB (the order Dart reads), but
    CSS reads 8-digit hex as RRGGBBAA, so emitting it raw would swap
    the alpha into the red channel. Convert it to rgba() instead.
    """
    value = stop.lstrip("#")
    if len(value) == 8:
        alpha = int(value[0:2], 16)
        r, g, b = (int(value[i:i + 2], 16) for i in (2, 4, 6))
        return "rgba(%d, %d, %d, %s)" % (r, g, b, "%g" % (alpha / 255.0))
    return stop


def gradient_css(gradient):
    parts = []
    for stop, pos in zip(gradient["stops"], gradient_stops(gradient["stops"])):
        parts.append("%s %d%%" % (css_color(stop), round(pos * 100)))
    return "linear-gradient(%ddeg, %s)" % (gradient["angle"], ", ".join(parts))


def hex_to_rgb(value):
    value = value.lstrip("#")
    return tuple(int(value[i:i + 2], 16) for i in (0, 2, 4))


def camel(group, key):
    return group + key[0].upper() + key[1:]


def flat_colors(mode_colors):
    """Flatten nested colour groups to (camelCase name, hex) pairs, sorted.

    Gradient values are dicts, not hex strings; they are skipped here
    and emitted separately by gradient handling, never through hex_to_argb.
    """
    out = []
    for group in sorted(mode_colors):
        for key in sorted(mode_colors[group]):
            value = mode_colors[group][key]
            if isinstance(value, dict):
                continue
            out.append((camel(group, key), value))
    return out


def flat_gradients(mode_colors):
    """Gradient tokens as (camelCase name, gradient dict) pairs, sorted."""
    out = []
    for group in sorted(mode_colors):
        for key in sorted(mode_colors[group]):
            value = mode_colors[group][key]
            if isinstance(value, dict):
                out.append((camel(group, key), value))
    return out


def generate_dart(tokens):
    lines = []
    lines.append("// GENERATED FILE. Do not edit by hand.")
    lines.append("// Source: tokens.json. Regenerate: python3 scripts/generate.py")
    lines.append("")
    lines.append("import 'package:flutter/material.dart';")
    lines.append("")
    lines.append("/// Theme mode. Lavender is the product default; dark is the")
    lines.append("/// legacy dark, highContrast is the D13 rule set (black on white,")
    lines.append("/// 3px focus outlines, 48px targets, status as text plus symbol).")
    lines.append("enum SchoolThemeMode { light, dark, highContrast, lavender, lavenderDark }")
    lines.append("")
    lines.append("/// All colours for one mode, generated from tokens.json.")
    lines.append("class SchoolColors {")
    names = [n for n, _ in flat_colors(tokens["color"]["light"])]
    for name in names:
        lines.append("  final Color %s;" % name)
    lines.append("  const SchoolColors({")
    for name in names:
        lines.append("    required this.%s," % name)
    lines.append("  });")
    lines.append("}")
    lines.append("")
    for mode in MODES:
        lines.append("/// %s colours from tokens.json." % mode)
        lines.append("const SchoolColors schoolColors%s = SchoolColors(" % (mode[0].upper() + mode[1:]))
        for name, value in flat_colors(tokens["color"][mode]):
            lines.append("  %s: Color(%s)," % (name, hex_to_argb(value)))
        lines.append(");")
        lines.append("")
    lines.append("/// Hero gradient per mode, generated from tokens.json.")
    lines.append("/// The gradient is not a Colour, so it lives outside SchoolColors.")
    for mode in MODES:
        for name, gradient in flat_gradients(tokens["color"][mode]):
            begin, end = gradient_angle_to_alignment(gradient["angle"])
            lines.append("const LinearGradient school%s%s = LinearGradient(" % (
                name[0].upper() + name[1:], mode[0].upper() + mode[1:]))
            lines.append("  begin: Alignment(%.3f, %.3f)," % begin)
            lines.append("  end: Alignment(%.3f, %.3f)," % end)
            lines.append("  colors: <Color>[")
            for stop in gradient["stops"]:
                lines.append("    Color(%s)," % hex_to_argb(stop))
            lines.append("  ],")
            lines.append("  stops: <%s>[%s]," % (
                "double",
                ", ".join("%s" % p for p in gradient_stops(gradient["stops"]))))
            lines.append(");")
            lines.append("")
    lines.append("/// Hero gradient for a mode.")
    lines.append("LinearGradient gradientHeroFor(SchoolThemeMode mode) {")
    lines.append("  switch (mode) {")
    for mode in MODES:
        for name, _ in flat_gradients(tokens["color"][mode]):
            lines.append("    case SchoolThemeMode.%s:" % mode)
            lines.append("      return school%s%s;" % (
                name[0].upper() + name[1:], mode[0].upper() + mode[1:]))
    lines.append("  }")
    lines.append("}")
    lines.append("")
    lines.append("/// Spacing in logical pixels (4pt grid).")
    lines.append("class SchoolSpacing {")
    for key in sorted(tokens["spacing"]):
        lines.append("  static const double %s = %d;" % (key, tokens["spacing"][key]))
    lines.append("}")
    lines.append("")
    lines.append("/// Corner radii in logical pixels.")
    lines.append("class SchoolRadius {")
    for key in sorted(tokens["radius"]):
        lines.append("  static const double %s = %d;" % (key, tokens["radius"][key]))
    lines.append("}")
    lines.append("")
    lines.append("/// Elevation levels. 0 rows, 1 tiles, 3 sheets and menus.")
    lines.append("class SchoolElevation {")
    for key in ("row", "tile", "sheet"):
        lines.append("  static const double %s = %d;" % (key, tokens["elevation"][key]))
    lines.append("}")
    lines.append("")
    lines.append("/// Motion durations in milliseconds. Standard easing is")
    lines.append("/// Curves.easeOut; honour reduced motion by skipping animation.")
    lines.append("class SchoolMotion {")
    lines.append("  static const Duration press = Duration(milliseconds: %d);" % tokens["motion"]["pressMs"])
    lines.append("  static const Duration push = Duration(milliseconds: %d);" % tokens["motion"]["pushMs"])
    lines.append("}")
    lines.append("")
    lines.append("/// Minimum touch target side in logical pixels.")
    lines.append("class SchoolTouch {")
    lines.append("  static const double minTarget = %d;" % tokens["touch"]["minTarget"])
    lines.append("  static const double minTargetHighContrast = %d;" % tokens["touch"]["minTargetHighContrast"])
    lines.append("}")
    lines.append("")
    lines.append("/// Type scale. All figures use tabular numerals (FontFeature.tabularFigures).")
    lines.append("/// The font family comes from tokens.json; no family is hard-coded here.")
    lines.append("class SchoolType {")
    for name in ("display", "title", "headline", "body", "label", "caption"):
        style = tokens["type"]["styles"][name]
        family = tokens["type"]["families"][style["family"]].split(",")[0].strip().strip("'\"")
        lines.append("  static const TextStyle %s = TextStyle(" % name)
        lines.append("    fontFamily: '%s'," % family)
        lines.append("    fontSize: %d," % style["size"])
        lines.append("    height: %s," % style["lineHeight"])
        lines.append("    fontWeight: FontWeight.w%d," % style["weight"])
        if style["letterSpacing"]:
            lines.append("    letterSpacing: %s," % style["letterSpacing"])
        lines.append("    fontFeatures: <FontFeature>[FontFeature.tabularFigures()],")
        lines.append("  );")
    lines.append("}")
    lines.append("")
    lines.append("SchoolColors colorsFor(SchoolThemeMode mode) {")
    lines.append("  switch (mode) {")
    for mode in MODES:
        lines.append("    case SchoolThemeMode.%s:" % mode)
        lines.append("      return schoolColors%s;" % (mode[0].upper() + mode[1:]))
    lines.append("  }")
    lines.append("}")
    lines.append("")
    lines.append("/// ThemeData built only from generated tokens. No hard-coded values.")
    lines.append("ThemeData schoolThemeData(SchoolThemeMode mode) {")
    lines.append("  final SchoolColors c = colorsFor(mode);")
    lines.append("  final bool dark = !{%s}.contains(mode);" % (
        ", ".join("SchoolThemeMode.%s" % m for m in LIGHT_MODES)))
    lines.append("  return ThemeData(")
    lines.append("    brightness: dark ? Brightness.dark : Brightness.light,")
    lines.append("    scaffoldBackgroundColor: c.surfaceBg,")
    lines.append("    colorScheme: dark")
    lines.append("        ? ColorScheme.dark(")
    lines.append("            primary: c.brandPrimary,")
    lines.append("            onPrimary: c.brandOnPrimary,")
    lines.append("            primaryContainer: c.brandPrimaryContainer,")
    lines.append("            surface: c.surfaceSurface,")
    lines.append("            onSurface: c.textTextPrimary,")
    lines.append("            error: c.statusDanger,")
    lines.append("          )")
    lines.append("        : ColorScheme.light(")
    lines.append("            primary: c.brandPrimary,")
    lines.append("            onPrimary: c.brandOnPrimary,")
    lines.append("            primaryContainer: c.brandPrimaryContainer,")
    lines.append("            surface: c.surfaceSurface,")
    lines.append("            onSurface: c.textTextPrimary,")
    lines.append("            error: c.statusDanger,")
    lines.append("          ),")
    lines.append("    textTheme: const TextTheme(")
    lines.append("      displayLarge: SchoolType.display,")
    lines.append("      titleLarge: SchoolType.title,")
    lines.append("      headlineMedium: SchoolType.headline,")
    lines.append("      bodyMedium: SchoolType.body,")
    lines.append("      labelMedium: SchoolType.label,")
    lines.append("      bodySmall: SchoolType.caption,")
    lines.append("    ),")
    lines.append("  );")
    lines.append("}")
    lines.append("")
    return "\n".join(lines)


def css_var_name(name):
    return "--color-" + name.replace("_", "-")


def generate_css(tokens):
    lines = []
    lines.append("/* GENERATED FILE. Do not edit by hand. */")
    lines.append("/* Source: tokens.json. Regenerate: python3 scripts/generate.py */")
    lines.append("")
    lines.append("/* Light mode is :root. Lavender is the product default: the")
    lines.append("   web shell sets data-theme=\"lavender\" when nothing is stored. */")
    for mode, selector in (
        ("light", ":root"),
        ("dark", '[data-theme="dark"]'),
        ("highContrast", '[data-theme="high-contrast"]'),
        ("lavender", '[data-theme="lavender"]'),
        ("lavenderDark", '[data-theme="lavender-dark"]'),
    ):
        lines.append("%s {" % selector)
        for name, value in flat_colors(tokens["color"][mode]):
            lines.append("  %s: %s;" % (css_var_name(name), value))
        for name, gradient in flat_gradients(tokens["color"][mode]):
            short = name
            if short.startswith("brandGradient"):
                short = short[len("brandGradient"):]
            lines.append("  --gradient-%s: %s;" % (short.lower(), gradient_css(gradient)))
        lines.append("  --spacing-xs: %dpx;" % tokens["spacing"]["xs"])
        lines.append("  --spacing-sm: %dpx;" % tokens["spacing"]["sm"])
        lines.append("  --spacing-md: %dpx;" % tokens["spacing"]["md"])
        lines.append("  --spacing-lg: %dpx;" % tokens["spacing"]["lg"])
        lines.append("  --spacing-xl: %dpx;" % tokens["spacing"]["xl"])
        lines.append("  --spacing-xxl: %dpx;" % tokens["spacing"]["xxl"])
        lines.append("  --spacing-xxxl: %dpx;" % tokens["spacing"]["xxxl"])
        for key in sorted(tokens["radius"]):
            lines.append("  --radius-%s: %dpx;" % (key, tokens["radius"][key]))
        lines.append("  --elevation-row: %d;" % tokens["elevation"]["row"])
        lines.append("  --elevation-tile: %d;" % tokens["elevation"]["tile"])
        lines.append("  --elevation-sheet: %d;" % tokens["elevation"]["sheet"])
        lines.append("  --shadow: %s;" % tokens["elevation"]["shadow"][mode])
        lines.append("  --motion-press: %dms;" % tokens["motion"]["pressMs"])
        lines.append("  --motion-push: %dms;" % tokens["motion"]["pushMs"])
        lines.append("  --motion-easing: %s;" % tokens["motion"]["easing"])
        lines.append("  --focus-width: %dpx;" % tokens["focus"][mode]["width"])
        lines.append("  --focus-offset: %dpx;" % tokens["focus"][mode]["offset"])
        lines.append("  --touch-min-target: %dpx;" % (
            tokens["touch"]["minTargetHighContrast"] if mode == "highContrast"
            else tokens["touch"]["minTarget"]))
        lines.append("  --font-display: %s;" % tokens["type"]["families"]["display"])
        lines.append("  --font-sans: %s;" % tokens["type"]["families"]["sans"])
        lines.append("  --font-mono: %s;" % tokens["type"]["families"]["mono"])
        for name in ("display", "title", "headline", "body", "label", "caption"):
            style = tokens["type"]["styles"][name]
            lines.append("  --text-%s-size: %dpx;" % (name, style["size"]))
            lines.append("  --text-%s-line-height: %s;" % (name, style["lineHeight"]))
            lines.append("  --text-%s-weight: %d;" % (name, style["weight"]))
        lines.append("}")
        lines.append("")
    lines.append("/* All figures use tabular numerals so money columns align. */")
    lines.append(".tabular, [data-figures] { font-variant-numeric: tabular-nums; }")
    lines.append("")
    lines.append(":focus-visible {")
    lines.append("  outline: var(--focus-width) solid var(--color-brand-primary);")
    lines.append("  outline-offset: var(--focus-offset);")
    lines.append("}")
    lines.append("")
    lines.append("/* Reduce motion: honour the OS setting, no exceptions. */")
    lines.append("@media (prefers-reduced-motion: reduce) {")
    lines.append("  *, *::before, *::after {")
    lines.append("    animation-duration: 0.01ms !important;")
    lines.append("    transition-duration: 0.01ms !important;")
    lines.append("    scroll-behavior: auto !important;")
    lines.append("  }")
    lines.append("}")
    lines.append("")
    return "\n".join(lines)


def generate_tailwind(tokens):
    lines = []
    lines.append("/* GENERATED FILE. Do not edit by hand. */")
    lines.append("/* Source: tokens.json. Regenerate: python3 scripts/generate.py */")
    lines.append("/* Tailwind v4 @theme fragment. Import after tokens.css. */")
    lines.append("/* Colours are deliberately NOT named here. Tailwind emits */")
    lines.append("/* @theme variables at :root,:host AFTER the [data-theme] */")
    lines.append("/* blocks, so any colour named here would pin the lavender */")
    lines.append("/* value for every theme at equal specificity. tokens.css */")
    lines.append("/* owns every --color-* and --gradient-* value per theme. */")
    lines.append("/* Only theme-invariant keys live here: spacing, radius, */")
    lines.append("/* type sizes and font families. Colour utilities come from */")
    lines.append("/* the @theme inline block in apps/web/src/index.css, which */")
    lines.append("/* maps kebab-case names to var(--color-*) at runtime. */")
    lines.append("@theme {")
    for key in sorted(tokens["spacing"]):
        lines.append("  --spacing-%s: %dpx;" % (key, tokens["spacing"][key]))
    for key in sorted(tokens["radius"]):
        lines.append("  --radius-%s: %dpx;" % (key, tokens["radius"][key]))
    for name in ("display", "title", "headline", "body", "label", "caption"):
        style = tokens["type"]["styles"][name]
        lines.append("  --text-%s: %dpx;" % (name, style["size"]))
        lines.append("  --text-%s--line-height: %s;" % (name, style["lineHeight"]))
    lines.append("  --font-display: %s;" % tokens["type"]["families"]["display"])
    lines.append("  --font-sans: %s;" % tokens["type"]["families"]["sans"])
    lines.append("  --font-mono: %s;" % tokens["type"]["families"]["mono"])
    lines.append("}")
    lines.append("")
    return "\n".join(lines)


def main():
    tokens = load_tokens()
    (ROOT / "dart" / "app_theme.dart").write_text(generate_dart(tokens), encoding="utf-8")
    (ROOT / "css" / "tokens.css").write_text(generate_css(tokens), encoding="utf-8")
    (ROOT / "css" / "tailwind-theme.css").write_text(generate_tailwind(tokens), encoding="utf-8")
    print("Generated dart/app_theme.dart, css/tokens.css, css/tailwind-theme.css from tokens.json")
    return 0


if __name__ == "__main__":
    sys.exit(main())
