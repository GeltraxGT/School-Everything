# 04 — Soft Spatial / Glass

## Rationale

Depth does the organising. Translucent panels float over a calm
blue-grey gradient, with a sticky frosted masthead, offset stat layers,
and soft shadows instead of hard rules. Glass is used sparingly and
only where it helps: the masthead, the section headers, and the state
cards. Dense tables sit on near-opaque panels so text never fights its
background. The bet is that a busy institution (1,248 students, fees,
attendance, audit) feels lighter when hierarchy is spatial rather than
typographic, while every number stays exactly the canonical sample data.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the shimmer and smooth scrolling.
Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d04_glass.dart`
(`D04LoginScreen` through `D04ProfileScreen`, nine flows) with the
shared `glassTheme()`. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | One clear next step per panel; find Riya, mark attendance, check the Q4 balance without hunting. |
| 2 | Information hierarchy and scanability | 4 | Offset layers and soft shadows rank panels, but glass can soften the top number on busy backgrounds. |
| 3 | Accessibility and contrast | 4 | Body text 4.5:1 or better in both themes, 3px focus outline, reduced-motion toggle; glass lowers contrast where panels overlap. |
| 4 | Mobile ergonomics and platform fit | 4 | Rounded 20px targets and a sticky frosted header suit one-handed use; the spatial idiom is not a native platform pattern. |
| 5 | Data-dense screen usability | 4 | Tables sit on near-opaque panels and stay readable, but 8-row directories lose some scan speed to padding and radius. |
| 6 | Visual distinctiveness and consistency | 5 | Unmistakable layered glass voice, applied the same way on web and Flutter, in light and dark. |
| 7 | Component reuse and maintainability | 4 | Web: glass panel, stat layer, data table, tag. Flutter: GlassLabel, GlassRow, GlassScreen. One pattern per job. |
| 8 | Performance and implementation complexity | 3 | Backdrop blur on many panels costs paint time on low-end devices and needs a solid-panel fallback. |

## Trade-offs

- Backdrop blur is the signature and the cost: it is the most expensive
  effect in this direction, and it must degrade to solid panels where
  blur is unavailable or slow.
- Glass over a gradient risks text contrast, so dense content is
  deliberately kept off the most translucent surfaces.
- The soft, calm feel suits parents and students, but an admin scanning
  214 overdue accounts may want harder edges and denser rows.
- Dark mode keeps the glass voice, but the gradient is subtler and the
  depth cues rely more on shadow than on light.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x full
page, whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
