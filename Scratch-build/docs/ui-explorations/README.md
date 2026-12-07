# UI explorations — 15 design directions

Fifteen genuinely different visual design concepts for the
School-Everything platform, each represented on web (React-style
prototype in plain HTML/CSS) and mobile (Flutter). Built from scratch
per the spec (master prompt, section 5). No screens copied from existing
repos or component libraries.

## Shared material

- `_shared/SAMPLE_DATA.md` — the single canonical dataset every direction
  must use (Greenwood High, Riya Singh 8-A, fixed INR amounts, fixed
  dates). Same numbers everywhere so the comparison is fair.
- `_shared/RUBRIC.md` — the eight-criterion rubric (1-5 each) plus the
  blank score sheet.
- `_shared/SCREENSHOT_PIPELINE.md` — exactly how screenshots are produced
  and verified in this sandbox, including what did not work.
- `_shared/screenshot-web.cjs` — the web screenshot script used by every
  direction.
- `../apps/ui-explorations/` — the Flutter exploration app. Each direction
  owns one file under `lib/directions/`; goldens live in `test/goldens/`.

## Index

| # | Direction | Status | Web | Flutter |
|---|---|---|---|---|
| 01 | Institutional Swiss Grid | DONE | `01-institutional-swiss-grid/web/` | `lib/directions/d01_swiss_grid.dart` |
| 02 | Modern Academic Editorial | TODO | — | — |
| 03 | Neo-Brutalist Campus | TODO | — | — |
| 04 | Soft Spatial / Glass | DONE | `04-soft-spatial-glass/web/` | `lib/directions/d04_glass.dart` |
| 05 | Warm Human-Centered | DONE | `05-warm-human-centered/web/` | `lib/directions/d05_warm.dart` |
| 06 | Data Command Center | TODO | — | — |
| 07 | Minimal Native Productivity | TODO | — | — |
| 08 | Color-Coded Academic Atlas | TODO | — | — |
| 09 | Modern Financial Operations | TODO | — | — |
| 10 | Campus Wayfinding System | TODO | — | — |
| 11 | Cardless Information Architecture | TODO | — | — |
| 12 | Modular Bento Workspace | TODO | — | — |
| 13 | Accessible High-Contrast Utility | TODO | — | — |
| 14 | Playful Student Companion | TODO | — | — |
| 15 | Premium Institutional Suite | TODO | — | — |

## How to view a direction

- Web: open `<dir>/web/index.html` in a browser (no server, no network;
  system fonts only). Use the dark-mode toggle and the reduce-motion
  checkbox in the masthead.
- Flutter: `cd Scratch-build/apps/ui-explorations && flutter run`, pick the
  direction, then a flow. Or run `flutter test` for the goldens.
- Screenshots: `<dir>/screenshots/` (web desktop/mobile/dark/full-page
  plus Flutter goldens).

## How to add a direction

1. Copy `01-institutional-swiss-grid/` as the template (web + README +
   screenshots folders). Copy the D01 Dart file pattern, not its visuals.
2. Use only `_shared/SAMPLE_DATA.md` values. Same tasks, same content.
3. Cover the required screens. Web: login, admin overview, student
   directory/detail, attendance, timetable, fees, analytics, audit/health.
   Flutter: login/biometric, home, timetable, attendance, results, fees,
   notifications, chat, profile/security.
4. Include the six states (empty, loading, error, permission-denied,
   offline, success), light/dark where it makes sense, responsive
   breakpoints, reduced-motion behaviour.
5. Score all eight rubric criteria (1-5, one-line justification each) in
   the direction README with trade-offs. Do not declare a winner; the
   product owner selects.
6. Produce screenshots per `_shared/SCREENSHOT_PIPELINE.md` and re-run
   its end-of-direction checklist.
7. Update this index row to DONE and add the direction to the Flutter
   app index (`apps/ui-explorations/lib/main.dart`).
