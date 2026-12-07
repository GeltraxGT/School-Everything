# 13 — Accessible High-Contrast Utility

## Rationale

Access is the design, not a feature bolted on. Black on white at a 17px
base, 3px focus outlines with 3px offset, 48px minimum touch targets,
and status always as text plus a symbol, never colour alone. Dark mode
is yellow on black (19.6:1), not grey on grey. A Larger text toggle
raises the base size to 19px and every layout reflows; Reduce motion and
`prefers-reduced-motion` stop the spinner and smooth scrolling. The
direction deliberately spends its visual budget on legibility: thick
rules, plain panels, and one accent for links and focus.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle, plus the Larger text toggle. Breakpoints
1440 / 820 / 390; tables scroll horizontally only below 390px.

Flutter: `apps/ui-explorations/lib/directions/d13_accessible.dart`
(`D13LoginScreen` through `D13ProfileScreen`, nine flows) with the
shared `accessibleTheme()`, `A11yPanel`, `A11yRow`, and `A11yLabel`
primitives. Buttons are 56px tall with 3px borders; the fee balance
panel uses a yellow highlight so the action is visible without colour
vision.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | The fee balance is a yellow highlighted panel and the pay button is 56px, so the core task is unmissable, but plain panels make secondary tasks slower to find. |
| 2 | Information hierarchy and scanability | 4 | Thick rules, large type, and one highlight colour give a clear order; with no colour coding, dense tables scan by position and text alone. |
| 3 | Accessibility and contrast | 5 | 21:1 body contrast in light mode, 19.6:1 yellow on black in dark, 3px focus, 48px targets, text scaling, reduced motion: the direction sets the bar. |
| 4 | Mobile ergonomics and platform fit | 5 | 56px buttons, 17px type, and a single-column stack are built for one-handed phone use and large-text system settings. |
| 5 | Data-dense screen usability | 3 | Tables stay readable and sortable, but the large type and thick borders cost rows: the 8-row directory needs more scrolling than any other direction. |
| 6 | Visual distinctiveness and consistency | 3 | Unmistakable in its severity and perfectly consistent, but deliberately plain: it reads as a utility, not a brand. |
| 7 | Component reuse and maintainability | 5 | Web: panel, stat, bar list, data table, state block. Flutter: A11yPanel, A11yRow, A11yLabel. One pattern per job, no one-offs. |
| 8 | Performance and implementation complexity | 5 | Static HTML/CSS, zero dependencies, no motion beyond one spinner; Flutter is stock widgets with one theme. |

## Trade-offs

- Legibility wins and density loses: 17px type with thick borders shows
  fewer rows per screen, so data-dense admin work scrolls more.
- The plain visual language is a strength for accessibility and a risk
  for adoption: parents and students may read it as unfinished next to
  a warmer direction.
- Yellow-on-black dark mode is the highest-contrast option, but it is
  also the most visually aggressive; some users will find it tiring for
  long sessions.
- Status is text plus symbol everywhere, which is robust for colour
  blindness but makes the status vocabulary (Paid, Due, Overdue,
  Syncing) do all the work; wording has to stay exact.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (whole page),
`web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
