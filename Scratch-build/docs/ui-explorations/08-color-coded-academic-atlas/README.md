# 08 — Color-Coded Academic Atlas

## Rationale

One colour per entity, used identically everywhere. Mathematics is violet
in the timetable, the results bars, and the mobile app. Fee states are
green, amber, and red in the directory, the reminders, and the parent
home. Terms are blue (Term 1) and violet (Term 2). Attendance is a
green, amber, red heatmap. The bet is that a school is a place where the
same things recur hundreds of times a day, and recognising a colour is
faster than reading a label every time.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. The atlas key sits
above the navigation so the legend is never more than a scroll away.
Light and dark mode via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the spinner and smooth scrolling.
Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d08_atlas.dart`
(`D08LoginScreen` through `D08ProfileScreen`, nine flows) with the
shared `atlasTheme()`. Subject-coloured timetable rows, state dots in
the directory, and the same fee chips as the web. Goldens in
`apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 5 | Colour pre-reads the verdict: overdue red and the Q4 balance are found before any label is read. |
| 2 | Information hierarchy and scanability | 5 | The atlas key plus coloured bars, heatmap, and timetable rows make the most important fact the first thing seen. |
| 3 | Accessibility and contrast | 4 | Colour is never the only signal (every chip and dot pairs with text), but 8 subject hues demand careful dark-mode tuning. |
| 4 | Mobile ergonomics and platform fit | 4 | Colour chips and dots survive the 390px column well; the timetable keeps its left-edge colour when columns collapse. |
| 5 | Data-dense screen usability | 4 | Eight directory rows, ten timetable rows, and four instalments stay readable, though the key strip adds vertical cost. |
| 6 | Visual distinctiveness and consistency | 5 | No other direction is built on a fixed colour vocabulary; the same hues recur identically on web and mobile. |
| 7 | Component reuse and maintainability | 4 | Web: chip, dot, stat, bar list, data table. Flutter: SubjectChip, StateDot, AtlasScreen. One vocabulary, one pattern per job. |
| 8 | Performance and implementation complexity | 4 | Static HTML/CSS, zero dependencies; the cost is maintaining the colour registry as subjects and states grow. |

## Trade-offs

- Colour is powerful and risky: eight subject hues plus three fee states
  plus three attendance bands is a lot to learn, and the atlas key must
  stay visible for new users.
- Colour-blind users get text labels everywhere, but the speed advantage
  of colour is partly lost for them; the design never relies on hue alone.
- Dark mode needs every hue re-tuned for contrast; a new subject colour
  must be checked in both themes before it ships.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x full
page, whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
