# 01 — Institutional Swiss Grid

## Rationale

Swiss typographic order applied to a school: one grotesque system stack,
one red accent, hairline rules instead of cards, tabular figures, and a
strict 12-column rhythm. Nothing decorates; the grid is the decoration.
The bet is that a dense institution (1,248 students, fees, attendance,
audit) reads fastest when every screen uses the same three moves: a
numbered section header with a 3px rule, a stat row, and ruled tables.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the spinner and smooth scrolling.
Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d01_swiss_grid.dart`
(`D01LoginScreen` through `D01ProfileScreen`, nine flows) with the
shared `swissTheme()`. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | One visual language everywhere; find Riya, mark attendance, check the Q4 balance in two glances. |
| 2 | Information hierarchy and scanability | 5 | Numbered sections, 3px rules, and tabular figures make the most important number the first thing seen. |
| 3 | Accessibility and contrast | 5 | 7:1 body contrast in both themes, 2px accent focus outline, reduced-motion toggle, real table semantics. |
| 4 | Mobile ergonomics and platform fit | 3 | Single-column ruled rows work one-handed, but the desktop grid idiom is cramped at 390px and ignores platform patterns. |
| 5 | Data-dense screen usability | 5 | Ruled tables with 8 rows of students, 10 timetable rows, and 4 instalments stay readable with no cards in the way. |
| 6 | Visual distinctiveness and consistency | 4 | Unmistakable Swiss voice and perfectly consistent; the red accent is the only colour, which is both the point and the limit. |
| 7 | Component reuse and maintainability | 5 | Web: stat row, bar list, data table, tag. Flutter: MicroLabel, RuleRow, SwissScreen. One pattern per job. |
| 8 | Performance and implementation complexity | 5 | Static HTML/CSS, zero dependencies, no JavaScript framework; Flutter is stock widgets with one theme. |

## Trade-offs

- Density is the strength and the risk: at 390px the timetable table
  scrolls horizontally, and the stat row collapses to one column.
- One accent colour means status is carried by text and position, not
  colour; colour-blind-safe, but a tired admin may miss the overdue tag.
- No imagery or illustration: the direction feels institutional and
  serious, which suits admins and feels cold to parents and young
  students.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x6040,
whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
