# 05 — Warm Human-Centered

## Rationale

Warmth first, paperwork second. Cream neutrals, a terracotta accent,
big rounded shapes, and plain friendly words: the school speaks like a
helpful person, not a ledger. Every screen leads with one human fact
(Riya is present today, Q4 is due 10 Jan 2027, the bus is 15 minutes
late) and one clear next step, with large 48px-plus touch targets for
parents on the move. The bet is that student and parent workflows
(attendance, fees, results, chat with Anita Sharma) get done faster
when the interface feels approachable, while admins still get the same
canonical numbers in the same tables.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the breathing shimmer and smooth
scrolling. Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d05_warm.dart`
(`D05LoginScreen` through `D05ProfileScreen`, nine flows) with the
shared `warmTheme()`. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 5 | One human fact and one next step per screen; pay Q4, check attendance, message the teacher in one glance. |
| 2 | Information hierarchy and scanability | 4 | Warm accent and large type rank the key fact well, but generous spacing pushes secondary data further down. |
| 3 | Accessibility and contrast | 5 | 16px body, 48px targets, 3px focus outline, reduced-motion toggle, terracotta on cream passes 4.5:1. |
| 4 | Mobile ergonomics and platform fit | 5 | Big rounded targets, pill navigation, and friendly copy are built for one-handed parent use at 390px. |
| 5 | Data-dense screen usability | 3 | The 8-row directory and 10-row timetable stay readable, but warm padding and large type cost density for admins. |
| 6 | Visual distinctiveness and consistency | 4 | Unmistakable warm terracotta-and-cream voice, consistent on web and Flutter; close in spirit to other friendly directions. |
| 7 | Component reuse and maintainability | 4 | Web: warm panel, stat card, data table, tag. Flutter: WarmLabel, WarmRow, WarmScreen. One pattern per job. |
| 8 | Performance and implementation complexity | 5 | Static HTML/CSS, zero dependencies, no blur or heavy motion; Flutter is stock widgets with one theme. |

## Trade-offs

- Friendliness trades against density: an admin scanning 214 overdue
  accounts sees fewer rows per screen than in a grid direction.
- The warm palette suits parents and students, but feels less formal
  for audit and system-health screens, where the same terracotta has
  to carry seriousness.
- Large type and spacing are a strength at 390px and a cost at 1440px,
  where the page can feel airy for a data-heavy overview.
- One accent colour means status is carried by text and position as
  well as colour, which is colour-blind-safe but quieter than a
  multi-colour status system.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x full
page, whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
