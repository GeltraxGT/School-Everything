# 11 — Cardless Information Architecture

## Rationale

No cards. No boxes inside boxes. Strong grids, ruled rows, dividers,
typography, and tables carry the whole school, and the white space is
the container. A serif display face sets the institutional voice, a
system sans handles the data, and zebra-striped tables with tabular
figures do the grouping that other directions buy with card chrome. The
bet is that removing the card layer makes a dense institution feel
calmer and cheaper to build: one pattern (a row) does the work of five
components.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the spinner and smooth scrolling.
Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d11_cardless.dart`
(`D11LoginScreen` through `D11ProfileScreen`, nine flows) with the
shared `cardlessTheme()`. No `Card` widget is used anywhere; rows,
dividers, and zebra striping do the grouping. Goldens in
`apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | One row per fact with no chrome to parse; find Riya, mark attendance, check the Q4 balance in two glances. |
| 2 | Information hierarchy and scanability | 5 | Serif display type, 3px rules, and zebra tables make the most important number the first thing seen. |
| 3 | Accessibility and contrast | 5 | 7:1 body contrast in both themes, 2px accent focus outline, reduced-motion toggle, real table semantics. |
| 4 | Mobile ergonomics and platform fit | 3 | Single-column ruled rows work one-handed, but the editorial serif and wide tables feel desktop-first at 390px. |
| 5 | Data-dense screen usability | 5 | Zebra tables with 8 students, 10 timetable rows, and 4 instalments stay readable with no cards in the way. |
| 6 | Visual distinctiveness and consistency | 4 | The serif voice and total absence of cards are unmistakable; the indigo accent is restrained to a fault. |
| 7 | Component reuse and maintainability | 5 | Web: ruled index, stat row, data table, tag. Flutter: CardlessLabel, CardlessRow, CardlessScreen. One row pattern per job. |
| 8 | Performance and implementation complexity | 5 | Static HTML/CSS, zero dependencies, no JavaScript framework; Flutter is stock widgets with one theme and no custom paint. |

## Trade-offs

- Without cards, grouping relies entirely on rules and type: if a
  section heading is missed, two groups can visually merge, so the 3px
  section rule has to do real work on every screen.
- The serif display reads as serious and institutional, which suits
  admins and report cards and feels formal to parents and young
  students.
- Zebra tables are the densest readable pattern here, but they still
  scroll horizontally at 390px, like every other direction.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x6852,
whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
