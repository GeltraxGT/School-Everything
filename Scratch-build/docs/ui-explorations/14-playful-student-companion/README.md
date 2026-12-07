# 14 — Playful Student Companion

## Rationale

A student-facing companion that feels encouraging without feeling childish:
warm cream, coral plus teal plus amber, big rounded cards, chunky 48px
touch targets, and progress you can see. The bet is that a student (and
their parent) opens the app more often when it celebrates progress: a
12-day attendance streak card on the home screen, a 75% fee progress ring,
subject bars on results, and achievement badges (Maths Whiz for the 19/20
quiz, Perfect Week for the Saturday 100%, Explorer one day away). The web
prototype keeps the same eight screens and dataset as every direction, but
its tone is plain-worded and warm: "Riya is on a roll!" instead of a KPI
grid, and every status is spelled out in a sentence.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. Light and dark mode
via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the badge hover lift and the loading
pulse. Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d14_companion.dart`
(`D14LoginScreen` through `D14ProfileScreen`, nine flows) with the
shared `companionTheme()`. Goldens in `apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 4 | Plain-worded cards and one big action per screen; find Riya, check the Q4 balance, and see the streak in two glances. |
| 2 | Information hierarchy and scanability | 4 | The streak card and progress ring lead, but badges and warm colour compete with the numbers on dense screens. |
| 3 | Accessibility and contrast | 4 | 48px targets, 3px focus outline, reduced-motion toggle; white-on-coral badge text is the tightest contrast at 3.9:1. |
| 4 | Mobile ergonomics and platform fit | 5 | Rounded cards, bottom-friendly actions, and thumb-sized targets are built for one-handed phone use first. |
| 5 | Data-dense screen usability | 3 | Cards breathe well, but the 8-row directory and 10-row timetable take far more vertical space than a table. |
| 6 | Visual distinctiveness and consistency | 5 | Unmistakable warm companion voice: coral streak card, rings, and badges recur identically on web and Flutter. |
| 7 | Component reuse and maintainability | 4 | Web: card, badge, stat, bar, tag. Flutter: BuddyCard, BuddyBadge, BuddyScreen. One pattern per job, with two card colours. |
| 8 | Performance and implementation complexity | 4 | Static HTML/CSS, zero dependencies; the conic-gradient ring and card shadows are cheap, but shadows cost on low-end phones. |

## Trade-offs

- Warmth costs density: the card layout is friendly at 390px but the
  directory and timetable scroll longer than a ruled table, so admins
  scanning 1,248 students will prefer a denser direction.
- Badges motivate students and can feel gimmicky to an admin or a
  principal; the same screen must serve both, so badges stay on the
  home and results screens, not on audit or fees tables.
- White text on the coral streak card is the weakest contrast in the
  direction (3.9:1, large text only); body text elsewhere meets 4.5:1.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x6723, whole page),
`web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
