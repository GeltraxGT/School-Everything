# 15 — Premium Institutional Suite

## Rationale

Quiet luxury for a serious institution: ivory paper, deep navy, one
restrained gold, Georgia serif display type, and hairline gold rules.
The bet is that a principal, a board member, or a fee-paying parent
trusts an institution more when its software looks considered: an
executive summary in a navy panel up front ("1.9 points below the 95%
attendance target"), a gold collection-trajectory bar on fees, serif
totals, and tables with generous leading instead of cramped rows.
Motion is deliberately subtle: a slow fade on the loading line only,
disabled under reduced motion. Nothing shouts; the polish is in the
spacing, the type, and the summary that answers the question before
the tables are read.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the loading fade. Breakpoints
1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d15_premium.dart`
(`D15LoginScreen` through `D15ProfileScreen`, nine flows) with the
shared `premiumTheme()`. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | The executive summary answers the key question first; find Riya, mark attendance, and check the Q4 balance stay one screen away. |
| 2 | Information hierarchy and scanability | 5 | Serif totals, letterspaced labels, and the navy summary panel make the most important fact the first thing seen. |
| 3 | Accessibility and contrast | 4 | Navy on ivory exceeds 7:1 and focus is a clear 2px gold outline, but the italic serif notes are harder at small sizes. |
| 4 | Mobile ergonomics and platform fit | 3 | Elegant single-column rows work one-handed, but the enterprise idiom is desktop-first and ignores phone platform patterns. |
| 5 | Data-dense screen usability | 5 | Generous leading, hairline rules, and tabular figures keep the 8-row directory and 10-row timetable calm and readable. |
| 6 | Visual distinctiveness and consistency | 5 | Unmistakable premium voice: navy summary panel, gold rules, and serif display recur identically on web and Flutter. |
| 7 | Component reuse and maintainability | 5 | Web: panel, stat row, bar list, data table, tag. Flutter: GoldLabel, PremiumRow, PremiumScreen. One pattern per job. |
| 8 | Performance and implementation complexity | 5 | Static HTML/CSS, zero dependencies; Flutter is stock widgets with one theme and a single 6px progress bar. |

## Trade-offs

- Premium reads as expensive and formal, which reassures a board and
  can feel distant to a 13-year-old student; it is an admin and parent
  direction first.
- The executive summary is an editorial judgement, not raw data: it
  picks which two problems matter this week, so it needs a human to
  keep it honest as the numbers change.
- Georgia is a system serif, so the display type renders everywhere
  with no download, but its metrics differ across platforms and the
  masthead wraps earlier on narrow screens.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x6944, whole page),
`web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
