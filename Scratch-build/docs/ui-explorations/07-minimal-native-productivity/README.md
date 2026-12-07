# 07 — Minimal Native Productivity

## Rationale

The parent's phone, first: one task per screen, one primary action,
large type (17px body, 52px buttons), generous spacing, and the
platform patterns a parent already knows — pill navigation, segmented
filters, soft rounded cards, a single blue accent. The bet is that a
parent checking fees on a bus finishes fastest when the screen shows
only the next thing to do: ₹17,625 due 10 Jan 2027, one Pay button,
and the three paid instalments underneath. Admin screens keep the same
voice but lead with the three things that need attention, not a wall
of numbers.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states in plain words.
Light and dark mode via the masthead toggle. Reduce-motion checkbox
and `prefers-reduced-motion` both remove the button-press transition.
Breakpoints 1440 / 820 / 390; the layout is a single 720px column at
every width, so the desktop view is deliberately a centred phone-like
column rather than a filled screen.

Flutter: `apps/ui-explorations/lib/directions/d07_minimal.dart`
(`D07LoginScreen` through `D07ProfileScreen`, nine flows) with the
shared `minimalTheme()`: large titles, `SoftCard` sections,
`_primaryButton` one-action-per-screen, bubble chat. Goldens in
`apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 5 | One task and one primary action per screen; pay Q4, mark all present, and find Riya need no hunting. |
| 2 | Information hierarchy and scanability | 4 | The big number plus one line of context reads instantly; the cost is that secondary facts are a scroll away. |
| 3 | Accessibility and contrast | 5 | 17px body, 48px+ targets, 3px focus ring, reduced-motion support, status carried by words as well as colour. |
| 4 | Mobile ergonomics and platform fit | 5 | Thumb-sized targets, bottom-weighted primary actions, segmented controls and pill nav follow platform conventions throughout. |
| 5 | Data-dense screen usability | 2 | The 8-row directory becomes a card list and the 7-column fee table becomes stacked rows; dense admin work is slower here by design. |
| 6 | Visual distinctiveness and consistency | 3 | Calm and consistent, but deliberately close to default platform UI, so it is the least visually distinct direction. |
| 7 | Component reuse and maintainability | 5 | Web: card, pill, segmented control, soft list row. Flutter: SoftCard, MinimalScreen, _primaryButton, _softRow. One pattern per job. |
| 8 | Performance and implementation complexity | 5 | Static HTML/CSS, no JavaScript framework; Flutter is stock widgets with one theme and no custom painting. |

## Trade-offs

- Simplicity is bought with admin power: no sortable columns, no
  keyboard shortcuts, no multi-signal board; a power admin will feel
  slowed down.
- The single 720px column wastes desktop width; on a 1440px monitor
  the page reads as a phone app centred on a desk.
- Looking native means looking generic: the direction is the easiest
  to build and the hardest to tell apart from any other clean app.
- Hiding secondary facts behind scrolling keeps screens calm but
  means the overview answers "what needs me" and little else.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x10833,
whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
