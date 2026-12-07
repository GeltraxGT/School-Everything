# 10 — Campus Wayfinding System

## Rationale

Place first, record second. Every screen opens with a campus map or a
room: the login shows the Main Gate and the walk to the Main Block, the
admin overview is a live map with places needing attention, the student
detail gives the route to Room 8-A, and the timetable is a route through
the day (8-A → Lab 2 → Comp Lab 1 → Field → Art Room). The bet is that
parents and new staff orient faster when the interface answers "where is
it?" before "what is it?". Teal ground, amber dashed route, warm paper;
the map is CSS-drawn text pins, never an image, so it stays readable at
any zoom and costs no network.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the spinner, the route pulse, and
smooth scrolling. Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d10_wayfinding.dart`
(`D10LoginScreen` through `D10ProfileScreen`, nine flows) with the
shared `wayfindingTheme()` and a `CampusMap` widget of positioned pins.
Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | Place-first framing gets a parent to the right room fast; the map adds one glance before the record. |
| 2 | Information hierarchy and scanability | 4 | The map is the anchor on every screen, but it competes with the numbers on the densest screens. |
| 3 | Accessibility and contrast | 4 | Text pins and 7:1 body contrast in both themes, 2px focus outline, reduced-motion toggle; the dashed route alone carries no meaning. |
| 4 | Mobile ergonomics and platform fit | 5 | The map is a natural phone pattern; pins are thumb-sized and the route reads one-handed on the bus. |
| 5 | Data-dense screen usability | 3 | Tables stay readable, but the map eats vertical space, so the 8-row directory and 10-row timetable scroll sooner. |
| 6 | Visual distinctiveness and consistency | 5 | No other direction is map-first; teal ground plus amber route is unmistakable and used identically everywhere. |
| 7 | Component reuse and maintainability | 4 | Web: map panel, place list, stat row, data table. Flutter: CampusMap, WayRow, WayScreen. One map widget, reused. |
| 8 | Performance and implementation complexity | 4 | Static HTML/CSS plus a positioned-pin map; Flutter is stock widgets, but a real map tile layer would cost far more. |

## Trade-offs

- The map earns its space on home, login, and timetable, and costs
  space on the directory and fees screens, where a parent wants rows,
  not geography.
- A schematic map is honest about being a diagram, not a survey: room
  positions are illustrative, and a real campus would need a surveyed
  layout and a tile or vector layer.
- Room context helps new parents and visitors most; a daily admin who
  already knows the campus may find the map repetitive, so the map
  panels collapse to a one-line route on repeat visits in a production
  build.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x6644,
whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
