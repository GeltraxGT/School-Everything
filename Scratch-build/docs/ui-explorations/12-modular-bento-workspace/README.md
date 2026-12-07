# 12 — Modular Bento Workspace

## Rationale

A workspace, not a dashboard: the same data rearranged per role. Admin,
teacher, and parent each get a bento grid where tile size is the priority
signal. The big tile is the next action (the ₹17,625 Q4 balance, the
current period), the medium tiles are the week's numbers, the small tiles
are glanceable facts. Soft tints (green, amber, blue, rose) separate
module families without a colour legend, and every status is text plus a
tag, never colour alone. The role switcher at the top is the honest
version of the idea: one dataset, three arrangements.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the hover lift, the spinner, and
smooth scrolling. Breakpoints 1440 / 820 / 390; the 6-column bento
collapses to 2 columns at 820 and a single column at 390.

Flutter: `apps/ui-explorations/lib/directions/d12_bento.dart`
(`D12LoginScreen` through `D12ProfileScreen`, nine flows) with the
shared `bentoTheme()`, `BentoTile`, `TileKicker`, `TileBig`, and
`TileRow` primitives. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 5 | The next action is the biggest tile on every screen: Q4 balance on home, P3 now on timetable, sign-in on login. |
| 2 | Information hierarchy and scanability | 5 | Tile size, tint, and position all say the same thing about priority, so the eye lands on the big tile first. |
| 3 | Accessibility and contrast | 4 | 4.5:1 body contrast in both themes, 3px focus outline, reduced-motion toggle; tile tints are low-contrast decoration only. |
| 4 | Mobile ergonomics and platform fit | 4 | Single-column tile stack with 48px buttons is one-hand friendly, but the bento idiom is a desktop-first idea adapted down. |
| 5 | Data-dense screen usability | 4 | Tables live in full-width tiles and stay readable; the 8-row directory works, but tile padding costs rows at 390px. |
| 6 | Visual distinctiveness and consistency | 5 | No other direction uses varied tile sizes and role workspaces; the bento grammar is identical on web and mobile. |
| 7 | Component reuse and maintainability | 5 | Web: tile, kicker, big-num, bar list, data table. Flutter: BentoTile, TileKicker, TileBig, TileRow. One pattern per job. |
| 8 | Performance and implementation complexity | 4 | Static HTML/CSS and stock Flutter widgets, but the 6-column grid plus role variants is the most layout code of any direction so far. |

## Trade-offs

- Tile size is a strong priority signal, but it is also an opinion the
  product has to maintain: every new module needs a size decision, and a
  wrong size buries a task.
- The role switcher is a prototype promise: the three workspaces share
  the same sections here, and a real build would need per-role tile
  configuration and persistence.
- Soft tints make modules easy to tell apart, but four tints plus four
  status colours is a lot of colour to keep consistent across a full
  product.
- At 390px the bento collapses to one column and the size signal
  disappears; the mobile home relies on order alone to carry priority.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (whole page),
`web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
