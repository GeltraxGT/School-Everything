# 02 — Modern Academic Editorial

## Rationale

A school read like a good journal: serif display headlines, generous
whitespace, small-caps gold kickers, and one idea per page. The bet is
that parents and admins absorb a dense institution (1,248 students,
fees, attendance, audit) better when the numbers arrive as headlines
with room to breathe, not as a wall of boxes. The voice is calm and
academic: a standfirst under every heading, a pull-quote on the login
page, footnotes for fee structure, and a single deep-green accent.
Nothing shouts; the hierarchy does the work.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections I–VIII cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section IX catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the spinner, the fade-in, and
smooth scrolling. Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d02_editorial.dart`
(`D02LoginScreen` through `D02ProfileScreen`, nine flows) with the
shared `editorialTheme()`. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | One headline per screen and a clear next action; the standfirsts slow a hurried admin slightly. |
| 2 | Information hierarchy and scanability | 5 | Serif headlines, kickers, and headline stats make the most important number the first thing seen. |
| 3 | Accessibility and contrast | 5 | 7:1 body contrast in both themes, 3px focus outline, 999px pill targets, reduced-motion toggle, real table semantics. |
| 4 | Mobile ergonomics and platform fit | 4 | Generous spacing and pill buttons suit one-handed use; the journal voice is still desktop-shaped at 390px. |
| 5 | Data-dense screen usability | 4 | 8-row directory, 10-row timetable, and 4 instalments stay readable, but whitespace costs rows per viewport. |
| 6 | Visual distinctiveness and consistency | 5 | Unmistakable editorial voice, perfectly consistent; the only serif-and-gold direction of the fifteen. |
| 7 | Component reuse and maintainability | 5 | Web: headline stat, bar list, data table, state strip. Flutter: Kicker, EditorialRow, EditorialScreen, HeadlineStat. |
| 8 | Performance and implementation complexity | 5 | Static HTML/CSS, zero dependencies, system fonts only; Flutter is stock widgets with one theme. |

## Trade-offs

- Whitespace is the strength and the cost: dense screens show fewer
  rows per viewport than the Swiss grid, so an admin scrolls more.
- The calm voice suits parents and principals; it can feel slow and
  formal to a teacher marking attendance in a hurry between periods.
- Serif display type is system Georgia/Times on the web and italic
  Roboto in the Flutter goldens (the exploration app bundles Roboto
  only), so the two surfaces rhyme rather than match exactly.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (whole page),
`web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
