# 06 — Data Command Center

## Rationale

An operations console for the people who run the school: a sticky live
status bar (API 99.92%, 312 sessions, 2 routes delayed, 214 overdue),
a severity-ranked alert queue, monospace tabular figures, and a left
command rail. The bet is that an admin triaging a Monday morning (9-C
attendance at 88.4%, Route 7 delayed, 214 overdue fee accounts) is
fastest when every signal sits on one screen and nothing decorates.
Keyboard-first: `/` focuses search, `g d` / `g f` jump, `?` lists
shortcuts. Status is always a dot plus text, never colour alone.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the top-bar toggle (dark is the console's natural home; light is a
full theme, not an afterthought). Reduce-motion checkbox and
`prefers-reduced-motion` both stop the live-dot pulse. Breakpoints
1440 / 820 / 390; the rail collapses to a top strip below 820px.

Flutter: `apps/ui-explorations/lib/directions/d06_command.dart`
(`D06LoginScreen` through `D06ProfileScreen`, nine flows) with the
shared `commandTheme()`: dark command app bar, dense `DenseRow`
label/value pairs, `StatusDot`, card-per-section. Goldens in
`apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 5 | Keyboard jumps, `/` search, sortable directory, and the alert queue put find-Riya, mark-attendance, and check-Q4 one action away. |
| 2 | Information hierarchy and scanability | 5 | The sticky status bar and P1/P2/P3 queue answer "what is wrong right now" before any scrolling. |
| 3 | Accessibility and contrast | 4 | Status is dot plus text, 2px focus outline, reduced-motion stops the pulse; the dark theme's muted text is the weakest contrast point. |
| 4 | Mobile ergonomics and platform fit | 2 | A desktop console squeezed onto a phone: dense rows and the rail collapse work, but nothing is thumb-first or platform-native. |
| 5 | Data-dense screen usability | 5 | Six-stat grids, seven-column directory with a Signal column, and period deltas stay readable at full density. |
| 6 | Visual distinctiveness and consistency | 5 | Unmistakable ops-console voice (black bar, mono figures, severity tags) applied identically on web and Flutter. |
| 7 | Component reuse and maintainability | 5 | Web: stat grid, bar list, data table, tag, alert list. Flutter: DenseRow, StatusDot, CommandScreen. One pattern per job. |
| 8 | Performance and implementation complexity | 4 | Static HTML/CSS plus a 30-line script; Flutter is stock widgets, but the live-status idiom implies polling cost in production. |

## Trade-offs

- Density is the point and the risk: first-time parents see a wall of
  signals where they expected one number, and the mobile view inherits
  desktop density instead of rethinking it.
- Keyboard-first rewards power users and leaves touch-only users with
  the same dense tables; there is no simplified mode.
- The dark theme looks like the product, the light theme looks like a
  translation of it; an admin who works in daylight gets the weaker
  version.
- Live status is simulated in the prototype (a 09:00 IST snapshot);
  real polling, staleness, and reconnect behaviour are production work.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x5940,
whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
