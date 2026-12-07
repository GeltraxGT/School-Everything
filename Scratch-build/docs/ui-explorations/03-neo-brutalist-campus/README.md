# 03 — Neo-Brutalist Campus

## Rationale

Loud borders, big type, zero whispering. Every number gets a thick
3px frame, a hard offset shadow, and a flat block of yellow, pink,
blue, or green, so a busy admin sees the point from across the room
and a parent finds the fee button in one tap. The bet is that a school
system used in corridors, on buses, and between periods should behave
like a poster: the hierarchy is deliberately unconventional (colour
blocks and stickers instead of quiet rules), but every action stays
large, labelled, and in the same place. Usability is the constraint;
the noise is the voice.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01–08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the sticker wiggle, the spinner,
and smooth scrolling. Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d03_brutalist.dart`
(`D03LoginScreen` through `D03ProfileScreen`, nine flows) with the
shared `brutalistTheme()`. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 5 | The loudest element on every screen is the next action; find Riya, mark attendance, pay Q4 in one glance each. |
| 2 | Information hierarchy and scanability | 4 | Colour blocks and huge numbers scan instantly, but four loud colours compete for the eye on the overview. |
| 3 | Accessibility and contrast | 4 | 4.5:1 or better everywhere, 4px focus outline, 48px+ targets, reduced-motion toggle; dark theme leans on saturated colour. |
| 4 | Mobile ergonomics and platform fit | 5 | Chunky 48px targets, thumb-sized buttons, and colour-coded cards are built for one-handed phone use. |
| 5 | Data-dense screen usability | 3 | Thick borders and shadows eat space: 8-row tables and the 10-row timetable feel crowded at 390px and scroll horizontally. |
| 6 | Visual distinctiveness and consistency | 5 | The most visually distinct of the fifteen; stickers, hard shadows, and four flat colours are unmistakable and consistent. |
| 7 | Component reuse and maintainability | 4 | Web: stat block, panel, data table, state strip. Flutter: BrutalBox, BrutalRow, BrutalScreen, BrutalStat; colour assignment is per-screen. |
| 8 | Performance and implementation complexity | 4 | Static HTML/CSS, zero dependencies; hard shadows and per-screen colour blocks are cheap, but the look needs discipline to extend. |

## Trade-offs

- The loudness is the strength and the risk: it is the fastest to
  scan and the easiest to tire of; a whole day of pink and yellow may
  wear on admins, and it reads young for a formal institution.
- Colour carries meaning (green paid, yellow due, red overdue), so a
  colour-blind user relies on the text labels too — every status keeps
  its word, never colour alone.
- Density suffers: thick borders and shadows cost roughly a row per
  screen versus the Swiss grid, and the timetable scrolls horizontally
  at 390px.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (whole page),
`web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
