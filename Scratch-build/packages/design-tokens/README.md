# Design tokens

Single source of truth for the Scratch-build product UI. One hybrid system,
chosen by the product owner: **D12 Modular Bento** structure, **D09 Modern
Financial Operations** numbers and money, **D02 Modern Academic Editorial**
tone and typography. High-contrast rules come from **D13**. Subject hues come
from **D08** (the only direction that defined one colour per subject).

The **Soft Lavender Campus** restyle keeps that hybrid and makes lavender
the product default. `lavender` is the default light theme and
`lavenderDark` is the default dark theme on both surfaces. The three legacy
modes (`light`, `dark`, `highContrast`) still exist and still pass the same
contrast bar, so a user who prefers the old look keeps it.

No screen in either surface may hard-code a colour, size, radius, or
duration from this package. Change the value here, regenerate, and both
surfaces move together.

## Files

| File | What it is |
|---|---|
| `tokens.json` | The only hand-edited file. Every token, all five modes. |
| `scripts/generate.py` | Generator (Python 3, stdlib only). Reads `tokens.json`, writes the three files below. Deterministic. |
| `scripts/check.py` | Shape validation plus WCAG contrast for every text pair in all five modes. Exit 0 means pass. |
| `dart/app_theme.dart` | Generated. Flutter `ThemeData` plus token constants. |
| `css/tokens.css` | Generated. CSS custom properties per mode, tabular-numeral helper, focus, reduced-motion. |
| `css/tailwind-theme.css` | Generated. Tailwind v4 `@theme` fragment for the theme-invariant keys only (spacing, radius, type, fonts). Colours live in `tokens.css`, one block per theme. |

## Token groups

- **color.brand.** `primary`, `primaryContainer`, `onPrimary`,
  `gradientHero`. The legacy brand green is D09 `#0b6b3a` in light mode,
  because money is the hierarchy and the same green doubles as success.
  Dark primary is D09 `#4cc27e` with on-primary `#0d1f13`. High-contrast
  primary is D13 `#0033cc`. Lavender primary is `#3B3BF5` with on-primary
  white; lavenderDark primary is `#8C8CFF` with on-primary `#14131F`, not
  white, because white on `#8C8CFF` measures only 2.87:1.
- **color.surface.** `bg`, `surface`, `surfaceRaised`, `border`, `divider`,
  `chip`. Light surfaces are D02 paper `#fbf8f1` and panel `#fffdf8`.
  Dark surfaces are D02 dark paper `#181510` and panel `#221e17`;
  `surfaceRaised` `#2a251c` is a chosen step between panel and border,
  because no direction defined a raised dark surface. High contrast is
  D13: white surfaces, black borders. Lavender surfaces are a soft
  lavender canvas `#DCDBF0`, white cards `#FFFFFF`, and raised
  `#F4F3FB`; lavenderDark is `#14131F` bg, `#1E1D2C` surface, `#272638`
  raised. Every mode has `chip`, so chips render the same shape in all
  five modes.
- **color.text.** `textPrimary`, `textSecondary`, `textMuted`, `link`.
  Light muted `#6f6858` and dark muted `#a89d87` are chosen values: the
  directions' soft inks were kept for secondary, but a third, visibly
  quieter tier was needed and both chosen values still clear 4.5:1 on
  every surface. `link` equals the mode primary in light, dark, and
  lavender; lavenderDark uses a lighter `#9C9CFF` so links stay readable
  on the dark bg.
- **color.status.** `success` (present, paid), `warning` (due, delayed),
  `danger` (absent, overdue), `info`. Success, warning, and danger are the
  D09 values in light and dark. Info is D12 accent `#2f5d8a` light and
  `#8fb8dd` dark; D09 and D02 defined no info colour. Status is always
  carried by text as well as colour, per D13. High-contrast status values
  are D13. Lavender reuses the light status values except `warning`,
  which is darkened one step to `#7F5200` (see Contrast).
- **color.subjects.** Eight fixed hues for subject identity, accents only,
  never body text: maths, english, science, social, hindi, cs, pe, art.
  Light and high-contrast values are D08 light; dark values are D08 dark.
  Lavender reuses the D08 light hues and lavenderDark the D08 dark hues.
  In high-contrast mode a subject is always paired with its text label.
- **type.** Hanken Grotesk for display and body (see Font). Display 30/36
  semibold, title 22/28 medium, headline 20/26 medium, body 15/22 regular,
  caption 13/18 regular, label 12/16 semibold with +1.2 letter spacing in
  capitals. Every style carries tabular numerals, so money columns align;
  money is right-aligned per D09.
- **spacing.** 4pt grid: 4, 8, 12, 16, 24, 32, 48.
- **radius.** Control 8, tile 14, card 22, button 26, sheet 28, pill 999.
  Tile radius 14 is the brief value; D12 used 16 in its prototype and the
  brief overrides it. Card 22, sheet 28, and pill 999 are the Soft
  Lavender Campus restyle values; button 26 matches the pill-shaped
  primary buttons.
- **elevation.** Row 0, tile 1, sheet and menu 3. Shadow definitions are
  D12, per mode; high contrast uses no shadow and relies on borders.
  Lavender shadows use a violet-tinted rgba; lavenderDark shadows are
  black at higher opacity.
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

Five modes, listed in `meta.modes` in this order: `light`, `dark`,
`highContrast`, `lavender`, `lavenderDark`.

| Mode | Intent |
|---|---|
| `light` | Legacy D02 paper look. Kept for users who prefer it. |
| `dark` | Legacy D02 dark look. Kept for users who prefer it. |
| `highContrast` | Single D13 mode (black on white, 3px focus outlines, 48px targets, status as text plus symbol). It is not a light/dark pair. |
| `lavender` | **Default light theme.** Soft Lavender Campus look on both surfaces. |
| `lavenderDark` | **Default dark theme.** Soft Lavender Campus dark look on both surfaces. |

Lavender is the default on both surfaces. Flutter defaults
`ThemeModeController` to `SchoolThemeMode.lavender`. Web defaults to
`lavender` when nothing is stored (`Shell.tsx`, `themeFromStored`), and
stores the choice in `localStorage` under `school-theme`.

## Font

Hanken Grotesk is the only display and body font. It is bundled, never
fetched over the network.

- Flutter: four static TTFs in `apps/mobile/assets/fonts/`
  (`Regular`, `Medium`, `SemiBold`, `Bold`), declared in
  `apps/mobile/pubspec.yaml`.
- Web: the variable font `HankenGrotesk-Variable.woff2` in
  `apps/web/public/fonts/`, loaded with `@font-face` in
  `apps/web/src/index.css`.
- Both font directories ship `OFL.txt`: the font is under the SIL Open
  Font License 1.1.
- The generated code reads the family from `tokens.json`
  (`type.families.display` and `type.families.sans`); no family name is
  hard-coded in the generated files. Mono text keeps the system mono
  stack.

## Hero gradient

`brand.gradientHero` is a gradient token, not a colour. In `tokens.json`
it is an object with an `angle` in degrees and a `stops` list of hex
colours:

```json
"gradientHero": {"angle": 160, "stops": ["#3B3BF5", "#A68BD8", "#E7A9C9"]}
```

The generator converts it for each surface:

- **Dart** (`dart/app_theme.dart`): one `LinearGradient` constant per
  mode (`schoolBrandGradientHeroLavender`, and so on), with the angle
  converted to `begin`/`end` alignments and evenly spaced stops. Call
  `gradientHeroFor(mode)` to get the gradient for a mode. The gradient
  lives outside `SchoolColors` because it is not a `Color`.
- **CSS** (`css/tokens.css`): one `--gradient-hero` custom property per
  mode block, as `linear-gradient(160deg, ...)`, with the same evenly
  spaced stops. An 8-digit stop is AARRGGBB in `tokens.json`, but CSS
  reads 8-digit hex as RRGGBBAA, so the generator emits such a stop as
  `rgba(r, g, b, alpha)` instead of raw hex. The Tailwind fragment
  (`css/tailwind-theme.css`) deliberately names no colours and no
  gradient: Tailwind emits `@theme` variables at `:root,:host` after
  the `[data-theme]` blocks, so naming one there would pin the lavender
  value for every theme at equal specificity.
- **Legacy modes** gained a two-stop `gradientHero` in the restyle so
  every mode has the same shape: light `#0b6b3a` to `#e7ede6`, dark
  `#4cc27e` to `#223528`, high contrast `#0033cc` to `#ffdd00`.

Lavender uses three stops (`#3B3BF5`, `#A68BD8`, `#E7A9C9`) at 0%, 50%,
100%. LavenderDark uses the same three hues at 80% opacity: the stops
are 8-digit hex with an alpha prefix of `CC` (`#CC3B3BF5`, `#CCA68BD8`,
`#CCE7A9C9`). Gradient stops are decoration, never text, so the check
script validates them as hex only and never contrast-checks them.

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
least 3:1. Worst ratios at time of writing, one per mode:

| Mode | Worst ratio | Pair |
|---|---|---|
| light | 5.21:1 | textMuted on bg |
| dark | 5.68:1 | textMuted on surfaceRaised |
| highContrast | 6.26:1 | textMuted on surfaceRaised |
| lavender | 4.80:1 | danger on bg |
| lavenderDark | 4.64:1 | textMuted on surfaceRaised |

Every pair passes in all five modes. Two values are deliberate
deviations from a straight copy of the legacy palette:

- **Lavender `status.warning` is `#7F5200`, not light's `#8a5a00`.**
  Light's warning measures 4.36:1 on the lavender canvas `#DCDBF0`,
  below the 4.5:1 bar, so the restyle darkened it one step. The new value
  measures 4.96:1 on the canvas.
- **LavenderDark `brand.onPrimary` is `#14131F`, not white.** White on
  the lavenderDark primary `#8C8CFF` measures 2.87:1; the dark ink
  measures 6.40:1.

## How each surface consumes the output

### Flutter (`apps/mobile`)

U4 owns the wiring. The intended wiring is: copy or symlink
`packages/design-tokens/dart/app_theme.dart` into the mobile app (for
example `apps/mobile/lib/theme/app_theme.dart`), then call
`schoolThemeData(SchoolThemeMode.lavender)` by default and
`schoolThemeData(SchoolThemeMode.lavenderDark)` for dark, with
`schoolThemeData(SchoolThemeMode.light)`,
`schoolThemeData(SchoolThemeMode.dark)`, and
`schoolThemeData(SchoolThemeMode.highContrast)` available when the user
picks them. Use `gradientHeroFor(mode)` for hero backgrounds, and
`SchoolSpacing`, `SchoolRadius`, `SchoolElevation`, `SchoolMotion`,
`SchoolTouch`, and `SchoolType` for layout values instead of literals.
`schoolColorsLight`, `schoolColorsDark`, `schoolColorsHighContrast`,
`schoolColorsLavender`, and `schoolColorsLavenderDark` are available when
a widget needs a raw token. This package does not wire itself into
`apps/mobile`; that is U4 scope.

### Web (`apps/web`)

Import `css/tokens.css` once at the app root, then `css/tailwind-theme.css`
for the Tailwind v4 `@theme` fragment (spacing, radius, type, and fonts
only). Colours stay in `tokens.css` alone, so the `[data-theme]` block
always wins over the fragment. Set `data-theme="lavender"`,
`data-theme="lavender-dark"`, `data-theme="dark"`, or
`data-theme="high-contrast"` on the root element to switch modes; no
attribute means light. The shell defaults to `lavender` when nothing is
stored. Use the variables (`var(--color-brand-primary)`,
`var(--spacing-lg)`, `var(--radius-card)`, `var(--gradient-hero)`, and so
on) in components, and the `.tabular` class or `data-figures` attribute
for money and figure columns. Focus and reduced-motion behaviour ship with
`tokens.css`.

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
- Lavender is the default on both surfaces; the legacy modes stay as user
  choices, not as the default.
- Lavender `status.warning` is darkened one step from light's `#8a5a00`
  to `#7F5200` because `#8a5a00` fails the 4.5:1 bar on the lavender
  canvas (4.36:1).
- LavenderDark `brand.onPrimary` is `#14131F` instead of white because
  white fails on the lavenderDark primary (2.87:1).
- Legacy modes gained `surface.chip`, `text.link`, and a two-stop
  `gradientHero` in the restyle so all five modes share one shape and
  the check script can require the same keys everywhere.
- LavenderDark gradient stops carry 80% opacity (`CC` alpha prefix) so
  the hero stays luminous on the dark bg instead of going flat.
- Hanken Grotesk replaces the D02 serif display stack in the restyle;
  the font is bundled under the OFL on both surfaces and never fetched
  over the network.
