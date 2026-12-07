# Design tokens

Single source of truth for the Scratch-build product UI. One hybrid system,
chosen by the product owner: **D12 Modular Bento** structure, **D09 Modern
Financial Operations** numbers and money, **D02 Modern Academic Editorial**
tone and typography. High-contrast rules come from **D13**. Subject hues come
from **D08** (the only direction that defined one colour per subject).

No screen in either surface may hard-code a colour, size, radius, or
duration from this package. Change the value here, regenerate, and both
surfaces move together.

## Files

| File | What it is |
|---|---|
| `tokens.json` | The only hand-edited file. Every token, all three modes. |
| `scripts/generate.py` | Generator (Python 3, stdlib only). Reads `tokens.json`, writes the three files below. Deterministic. |
| `scripts/check.py` | Shape validation plus WCAG contrast for every text pair in all three modes. Exit 0 means pass. |
| `dart/app_theme.dart` | Generated. Flutter `ThemeData` plus token constants. |
| `css/tokens.css` | Generated. CSS custom properties per mode, tabular-numeral helper, focus, reduced-motion. |
| `css/tailwind-theme.css` | Generated. Tailwind v4 `@theme` fragment naming the light defaults. |

## Token groups

- **color.brand.** `primary`, `primaryContainer`, `onPrimary`. The brand
  green is D09 `#0b6b3a` in light mode, because money is the hierarchy and
  the same green doubles as success. Dark primary is D09 `#4cc27e` with
  on-primary `#0d1f13`. High-contrast primary is D13 `#0033cc`.
- **color.surface.** `bg`, `surface`, `surfaceRaised`, `border`, `divider`.
  Light surfaces are D02 paper `#fbf8f1` and panel `#fffdf8`. Dark surfaces
  are D02 dark paper `#181510` and panel `#221e17`; `surfaceRaised`
  `#2a251c` is a chosen step between panel and border, because no direction
  defined a raised dark surface. High contrast is D13: white surfaces, black
  borders.
- **color.text.** `textPrimary`, `textSecondary`, `textMuted`. Light muted
  `#6f6858` and dark muted `#a89d87` are chosen values: the directions'
  soft inks were kept for secondary, but a third, visibly quieter tier was
  needed and both chosen values still clear 4.5:1 on every surface.
- **color.status.** `success` (present, paid), `warning` (due, delayed),
  `danger` (absent, overdue), `info`. Success, warning, and danger are the
  D09 values in light and dark. Info is D12 accent `#2f5d8a` light and
  `#8fb8dd` dark; D09 and D02 defined no info colour. Status is always
  carried by text as well as colour, per D13. High-contrast status values
  are D13.
- **color.subjects.** Eight fixed hues for subject identity, accents only,
  never body text: maths, english, science, social, hindi, cs, pe, art.
  Light and high-contrast values are D08 light; dark values are D08 dark.
  In high-contrast mode a subject is always paired with its text label.
- **type.** Display 34, title 22, headline 17, body 15, label 13, caption
  12. Display and title are the D02 serif stack (Georgia first); body text
  is the system sans stack. Every style carries tabular numerals, so money
  columns align; money is right-aligned per D09.
- **spacing.** 4pt grid: 4, 8, 12, 16, 24, 32, 48.
- **radius.** Control 8, tile 14, sheet 20. Tile radius 14 is the brief
  value; D12 used 16 in its prototype and the brief overrides it.
- **elevation.** Row 0, tile 1, sheet and menu 3. Shadow definitions are
  D12, per mode; high contrast uses no shadow and relies on borders.
- **motion.** Press 150ms, push 250ms, standard easing
  `cubic-bezier(0.2, 0, 0, 1)`. Reduced motion is respected, never
  overridden: the generated CSS kills animation and transition durations
  under `prefers-reduced-motion`, and Flutter callers must skip animation
  when `MediaQuery.disableAnimations` is true.
- **focus.** 3px outline, 2px offset; high contrast uses a 3px offset, per
  D13.
- **touch.** Minimum target 44x44pt, encoded as a token; high contrast 48,
  per D13.

## Modes

`light`, `dark`, and `highContrast`. High contrast is a single mode built
on the D13 light rules (black on white, 3px focus outlines, 48px targets,
status as text plus symbol). It is not a light/dark pair.

## Regenerate

From this package directory:

```sh
python3 scripts/generate.py
python3 scripts/check.py
```

Re-running the generator must produce zero diff. If a run changes a
generated file, the generator or `tokens.json` changed, and the diff is the
review. Never edit `dart/app_theme.dart`, `css/tokens.css`, or
`css/tailwind-theme.css` by hand.

## Contrast

`scripts/check.py` computes WCAG ratios from the hex values and fails below
the bar. Text must be at least 4.5:1; large numerals (display size) at
least 3:1. Worst ratios at time of writing: light 5.21:1 (textMuted on bg),
dark 5.68:1 (textMuted on surfaceRaised), high contrast 6.26:1 (textMuted
on surfaceRaised). Every pair passes in all three modes.

## How each surface consumes the output

### Flutter (`apps/mobile`)

U4 owns the wiring. The intended wiring is: copy or symlink
`packages/design-tokens/dart/app_theme.dart` into the mobile app (for
example `apps/mobile/lib/theme/app_theme.dart`), then call
`schoolThemeData(SchoolThemeMode.light)` and
`schoolThemeData(SchoolThemeMode.dark)` from `MaterialApp.theme` and
`darkTheme`, and `schoolThemeData(SchoolThemeMode.highContrast)` when the
user enables high contrast. Use `SchoolSpacing`, `SchoolRadius`,
`SchoolElevation`, `SchoolMotion`, `SchoolTouch`, and `SchoolType` for
layout values instead of literals. `schoolColorsLight`, `schoolColorsDark`,
and `schoolColorsHighContrast` are available when a widget needs a raw
token. This package does not wire itself into `apps/mobile`; that is U4
scope.

### Web (`apps/web`)

Import `css/tokens.css` once at the app root, then `css/tailwind-theme.css`
for the Tailwind v4 `@theme` fragment. Set `data-theme="dark"` or
`data-theme="high-contrast"` on the root element to switch modes; no
attribute means light. Use the variables (`var(--color-brand-primary)`,
`var(--spacing-lg)`, `var(--radius-tile)`, and so on) in components, and
the `.tabular` class or `data-figures` attribute for money and figure
columns. Focus and reduced-motion behaviour ship with `tokens.css`.

## Decisions recorded

- Brand green is D09, not D02, because the same value serves as success
  and keeps money and status in one colour family.
- Tile radius 14 follows the brief over D12's prototype 16.
- Dark `surfaceRaised` `#2a251c`, light `textMuted` `#6f6858`, and dark
  `textMuted` `#a89d87` are chosen values, not copied ones; each was picked
  as the closest step to its source direction that still clears 4.5:1, and
  the check script proves it.
- Info status is D12 accent; D02 and D09 defined no info colour.
- Standard easing is `cubic-bezier(0.2, 0, 0, 1)`; no direction named an
  easing curve, and this is the common standard curve.
- Subject hues are D08, the only direction that defined them, because the
  brief requires eight fixed subject hues and D02, D09, and D12 have none.
- The generator is Python, not Node, so regeneration needs no dependency
  install: Python 3 stdlib only.
