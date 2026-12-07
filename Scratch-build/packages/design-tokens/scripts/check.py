#!/usr/bin/env python3
"""Validate tokens.json shape and WCAG contrast for every text token pair.

Usage (from this package directory):
    python3 scripts/check.py

Exit code 0 means every check passed. Fails on any missing key between
modes, any malformed hex value, or any text pair below its contrast bar.

Contrast bar: body text >= 4.5:1, large numerals (>= 24px, bold) >= 3:1,
in light, dark, and high-contrast modes. Subject hues are accents only,
never body text, so they are excluded from the text bar.
"""

import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TOKENS = ROOT / "tokens.json"
TEXT_BAR = 4.5
LARGE_BAR = 3.0
HEX_DIGITS = set("0123456789abcdefABCDEF")


def fail(errors, message):
    errors.append(message)


def luminance(rgb):
    def channel(c):
        c = c / 255.0
        return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4
    r, g, b = (channel(v) for v in rgb)
    return 0.2126 * r + 0.7152 * g + 0.0722 * b


def hex_rgb(value):
    value = value.lstrip("#")
    return tuple(int(value[i:i + 2], 16) for i in (0, 2, 4))


def contrast(fg, bg):
    l1 = luminance(hex_rgb(fg))
    l2 = luminance(hex_rgb(bg))
    hi, lo = max(l1, l2), min(l1, l2)
    return (hi + 0.05) / (lo + 0.05)


def check_shape(tokens, errors):
    for group in ("meta", "color", "type", "spacing", "radius",
                  "elevation", "motion", "touch", "focus"):
        if group not in tokens:
            fail(errors, "missing top-level group: %s" % group)
    for mode in ("light", "dark", "highContrast"):
        if mode not in tokens.get("color", {}):
            fail(errors, "missing color mode: %s" % mode)
        if mode not in tokens.get("focus", {}):
            fail(errors, "missing focus mode: %s" % mode)
    modes = tokens["color"]
    ref = modes["light"]
    for mode in ("dark", "highContrast"):
        for group in ref:
            if group not in modes[mode]:
                fail(errors, "%s: missing color group %s" % (mode, group))
                continue
            for key in ref[group]:
                if key not in modes[mode][group]:
                    fail(errors, "%s.%s: missing key %s" % (mode, group, key))
        for group in modes[mode]:
            for key in modes[mode][group]:
                if key not in ref.get(group, {}):
                    fail(errors, "%s.%s: extra key %s not in light mode" % (mode, group, key))
    for mode in modes:
        for group in modes[mode]:
            for key, value in modes[mode][group].items():
                if not (isinstance(value, str) and len(value) == 7
                        and value[0] == "#" and all(c in HEX_DIGITS for c in value[1:])):
                    fail(errors, "%s.%s.%s: malformed hex %r" % (mode, group, key, value))
    for name in ("display", "title", "headline", "body", "label", "caption"):
        if name not in tokens["type"]["styles"]:
            fail(errors, "missing type style: %s" % name)
    expected_sizes = {"display": 34, "title": 22, "headline": 17,
                      "body": 15, "label": 13, "caption": 12}
    for name, size in expected_sizes.items():
        got = tokens["type"]["styles"].get(name, {}).get("size")
        if got != size:
            fail(errors, "type %s size is %r, expected %d" % (name, got, size))
    for key in ("xs", "sm", "md", "lg", "xl", "xxl", "xxxl"):
        if key not in tokens["spacing"]:
            fail(errors, "missing spacing key: %s" % key)
    if tokens["spacing"].get("xs") != 4:
        fail(errors, "spacing must start on a 4pt grid")
    for key, value in (("control", 8), ("tile", 14), ("sheet", 20)):
        if tokens["radius"].get(key) != value:
            fail(errors, "radius %s is %r, expected %d" % (key, tokens["radius"].get(key), value))
    if tokens["motion"].get("pressMs") != 150 or tokens["motion"].get("pushMs") != 250:
        fail(errors, "motion durations must be 150ms press / 250ms push")
    if tokens["touch"].get("minTarget") != 44:
        fail(errors, "minimum touch target must be 44")
    if not tokens["type"]["figures"].get("tabularNumerals"):
        fail(errors, "tabular numerals must be on")


def check_contrast(tokens, errors):
    worst = {}
    for mode in ("light", "dark", "highContrast"):
        color = tokens["color"][mode]
        surfaces = {"bg": color["surface"]["bg"],
                    "surface": color["surface"]["surface"],
                    "surfaceRaised": color["surface"]["surfaceRaised"]}
        pairs = []
        for text_key in ("textPrimary", "textSecondary", "textMuted"):
            for surf_key, surf_value in surfaces.items():
                pairs.append(("%s on %s" % (text_key, surf_key),
                              color["text"][text_key], surf_value, TEXT_BAR))
        pairs.append(("onPrimary on primary",
                      color["brand"]["onPrimary"], color["brand"]["primary"], TEXT_BAR))
        pairs.append(("primary on bg (links)",
                      color["brand"]["primary"], color["surface"]["bg"], TEXT_BAR))
        pairs.append(("textPrimary on primaryContainer",
                      color["text"]["textPrimary"],
                      color["brand"]["primaryContainer"], TEXT_BAR))
        for status_key in ("success", "warning", "danger", "info"):
            pairs.append(("%s on bg" % status_key,
                          color["status"][status_key], color["surface"]["bg"], TEXT_BAR))
            pairs.append(("%s on surface" % status_key,
                          color["status"][status_key], color["surface"]["surface"], TEXT_BAR))
        pairs.append(("display numerals (large, textPrimary on bg)",
                      color["text"]["textPrimary"], color["surface"]["bg"], LARGE_BAR))
        worst_ratio = None
        worst_pair = None
        for label, fg, bg, bar in pairs:
            ratio = contrast(fg, bg)
            if worst_ratio is None or ratio < worst_ratio:
                worst_ratio, worst_pair = ratio, label
            print("  %-52s %s on %s  %5.2f:1  (bar %.1f)  %s"
                  % (label, fg, bg, ratio, bar, "PASS" if ratio >= bar else "FAIL"))
            if ratio < bar:
                fail(errors, "%s: %s is %.2f:1, below bar %.1f" % (mode, label, ratio, bar))
        worst[mode] = (worst_pair, worst_ratio)
    return worst


def main():
    with open(TOKENS, encoding="utf-8") as f:
        tokens = json.load(f)
    errors = []
    check_shape(tokens, errors)
    print("Shape check: %s" % ("PASS" if not errors else "FAIL (%d errors)" % len(errors)))
    worst = check_contrast(tokens, errors)
    for mode in ("light", "dark", "highContrast"):
        label, ratio = worst[mode]
        print("Worst ratio %s: %.2f:1 (%s)" % (mode, ratio, label))
    if errors:
        print("FAIL: %d error(s)" % len(errors))
        for error in errors:
            print("  - %s" % error)
        return 1
    print("PASS: shape valid, every text pair meets its contrast bar.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
