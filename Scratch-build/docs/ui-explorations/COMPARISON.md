# UI selection pack: 15 design directions compared

Status: comparison only. No winner is declared in this document. The product
owner selects one direction after reading this pack. Only after that selection
does the design system build out start.

- Base commit: `cac296c` (feat(scratch-build): wire all 15 UI directions into
  explorations index; fix D01 tofu glyphs), local main, 2026-12-07.
- Spec: `Scratch-build/master-project-prompt-education-platform-v2.md`,
  section 5. The spec requires screenshots or runnable prototypes, a concise
  rationale, rubric scores, and trade offs for each direction, a
  recommendation of the strongest two or three, and no silent winner.
- Rubric: `docs/ui-explorations/_shared/RUBRIC.md`, 8 criteria, 1 to 5 each,
  40 maximum. Sample data: `_shared/SAMPLE_DATA.md` (Greenwood High,
  Riya Singh 8-A, fixed INR amounts, fixed dates). Same task everywhere:
  find Riya Singh, mark 8-A attendance, check the Q4 fee balance.
- How this pack was verified: every cell in section 1 was checked against
  files on disk, not against the direction READMEs alone. Web coverage was
  checked by grepping section ids in each `web/index.html` and counting
  `@media` queries and `prefers-reduced-motion` in each `web/styles.css`.
  Flutter coverage was checked by listing screen classes in each
  `lib/directions/dNN_*.dart` and counting goldens in
  `apps/ui-explorations/test/goldens/`. Screenshots were checked with `file`
  on every PNG. Rubric scores were copied from each direction README and
  every total was recomputed by hand in this pack. The D01 goldens were
  opened and read visually to check the tofu fix.

## 1. Completeness check

Legend: Y means present and verified on disk. All 15 directions are
structurally complete. The only gaps found are listed in the Gaps column and
in section 5. None of them is a missing screen, state, or flow.

| # | Direction | Web 8 screens | 6 states | Light/dark | Breakpoints | Reduced motion | Flutter 9 flows | Screenshots 6 | README 8/8 scores | Gaps |
|---|---|---|---|---|---|---|---|---|---|---|
| 01 | Institutional Swiss Grid | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None. See note G1 |
| 02 | Modern Academic Editorial | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 03 | Neo-Brutalist Campus | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 04 | Soft Spatial / Glass | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 05 | Warm Human-Centered | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 06 | Data Command Center | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None. See note G2 |
| 07 | Minimal Native Productivity | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 08 | Color-Coded Academic Atlas | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 09 | Modern Financial Operations | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 10 | Campus Wayfinding System | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None. Map is schematic, see section 5 |
| 11 | Cardless Information Architecture | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 12 | Modular Bento Workspace | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 13 | Accessible High-Contrast Utility | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 14 | Playful Student Companion | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |
| 15 | Premium Institutional Suite | Y | Y | Y | Y (1440/820/390) | Y | Y | Y | Y | None |

Verification detail behind the table.

- Web 8 screens: every `web/index.html` contains the section ids `s-login`,
  `s-overview`, `s-students`, `s-attendance`, `s-timetable`, `s-fees`,
  `s-analytics`, and `s-audit`. Counted 9 `<section>` elements in 14
  directions (8 screens plus the states section) and 10 in D06.
- 6 states: every `s-states` section names empty, loading, error,
  permission-denied, offline, and success. Checked by grep inside the states
  section of each file, all 6 present in all 15.
- Light/dark: every direction has a masthead theme toggle and a dark theme in
  `styles.css`. Every direction ships a `web-desktop-dark.png`.
- Breakpoints: every `styles.css` has 3 `@media` queries covering 1440, 820,
  and 390. D07 is the deliberate exception in behaviour, not in coverage:
  it renders a single centred 720px column at every width.
- Reduced motion: every `styles.css` has a `prefers-reduced-motion` rule and
  every masthead has a reduce-motion checkbox.
- Flutter 9 flows: every `lib/directions/dNN_*.dart` defines Login, Home,
  Timetable, Attendance, Results, Fees, Notifications, Chat, and Profile
  screens (9 classes each). D04 and D05 each add one shared base screen
  class (`D04Screen`, `D05Screen`), which is a 10th class, not a 10th flow.
  All 15 files are imported and listed in `apps/ui-explorations/lib/main.dart`.
- Goldens: `apps/ui-explorations/test/goldens/` holds 60 PNGs, 4 per
  direction (login, home, timetable, fees).
- Screenshots: every `screenshots/` folder holds exactly 6 PNGs, verified
  with `file`. Dimensions are uniform across directions except the full-page
  height, which varies with content length.

Screenshot dimensions (all directions, verified with `file`):

| File | Dimensions |
|---|---|
| `web-desktop-light.png` | 1440 x 900 |
| `web-desktop-dark.png` | 1440 x 900 |
| `web-mobile-light.png` | 390 x 844 |
| `flutter-home.png` | 390 x 844 |
| `flutter-fees.png` | 390 x 844 |
| `web-desktop-full.png` | 1440 x variable (see below) |

Full-page heights: D01 6040, D02 8737, D03 7583, D04 6555, D05 7028,
D06 5940, D07 10833, D08 6676, D09 6698, D10 6644, D11 6852, D12 6735,
D13 8338, D14 6723, D15 6944. D07 is tallest because its single-column
layout stacks every screen vertically. D13 is second tallest because of
its 17px base type and thick borders. Height differences are a property of
each direction, not a defect.

Notes on the table.

- G1: the D01 fees golden previously rendered tofu boxes from
  Roboto-missing glyphs. That was fixed on main in `cac296c` by removing the
  symbol prefixes and regenerating the goldens. Verified in this pack: the
  only non-ASCII characters left in `d01_swiss_grid.dart` are the rupee sign,
  the middot, dashes, and curly quotes, all of which Roboto renders. The
  current `flutter-fees.png` and `flutter-home.png` were opened and read
  visually. No tofu boxes. The rupee amounts render correctly.
- G2: D06 has 10 `<section>` elements because it adds a hero/status section
  above the 8 screens. That is extra content, not a gap.

One coverage gap applies to all 15 directions equally. Each `screenshots/`
folder copies only 2 of the 4 Flutter goldens (home and fees). The login and
timetable goldens exist in `apps/ui-explorations/test/goldens/` (for example
`d01_login.png`, `d01_timetable.png`) but are not copied into any
`screenshots/` folder. The Flutter login and timetable flows are therefore
verifiable only from the goldens directory or by running the app, not from
the screenshots folder. No web screenshot shows the mobile dark theme either;
the mobile shot is light only in every direction.

## 2. Rubric table

Scores copied from each direction README. Totals recomputed in this pack.
No direction README states a total, so there was no claimed total to correct.
All 15 recomputed totals are the sums shown here.

Criteria: 1 task speed, 2 hierarchy and scanability, 3 accessibility and
contrast, 4 mobile ergonomics, 5 data-dense usability, 6 distinctiveness and
consistency, 7 reuse and maintainability, 8 performance and complexity.

| # | Direction | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | Total /40 |
|---|---|---|---|---|---|---|---|---|---|---|
| 01 | Institutional Swiss Grid | 4 | 5 | 5 | 3 | 5 | 4 | 5 | 5 | 36 |
| 02 | Modern Academic Editorial | 4 | 5 | 5 | 4 | 4 | 5 | 5 | 5 | 37 |
| 03 | Neo-Brutalist Campus | 5 | 4 | 4 | 5 | 3 | 5 | 4 | 4 | 34 |
| 04 | Soft Spatial / Glass | 4 | 4 | 4 | 4 | 4 | 5 | 4 | 3 | 32 |
| 05 | Warm Human-Centered | 5 | 4 | 5 | 5 | 3 | 4 | 4 | 5 | 35 |
| 06 | Data Command Center | 5 | 5 | 4 | 2 | 5 | 5 | 5 | 4 | 35 |
| 07 | Minimal Native Productivity | 5 | 4 | 5 | 5 | 2 | 3 | 5 | 5 | 34 |
| 08 | Color-Coded Academic Atlas | 5 | 5 | 4 | 4 | 4 | 5 | 4 | 4 | 35 |
| 09 | Modern Financial Operations | 5 | 5 | 5 | 4 | 4 | 4 | 5 | 4 | 36 |
| 10 | Campus Wayfinding System | 4 | 4 | 4 | 5 | 3 | 5 | 4 | 4 | 33 |
| 11 | Cardless Information Architecture | 4 | 5 | 5 | 3 | 5 | 4 | 5 | 5 | 36 |
| 12 | Modular Bento Workspace | 5 | 5 | 4 | 4 | 4 | 5 | 5 | 4 | 36 |
| 13 | Accessible High-Contrast Utility | 4 | 4 | 5 | 5 | 3 | 3 | 5 | 5 | 34 |
| 14 | Playful Student Companion | 4 | 4 | 4 | 5 | 3 | 5 | 4 | 4 | 33 |
| 15 | Premium Institutional Suite | 4 | 5 | 4 | 3 | 5 | 5 | 5 | 5 | 36 |

Top totals: D02 37, then a five-way tie at 36 (D01, D09, D11, D12, D15).
Lowest total is D04 at 32. The spread from first to last is 5 points out of
40, which is narrow. Totals alone do not separate the pack. The shape of
each score row matters more than the sum, and section 4 uses the shape.

Criterion means across all 15 directions: 1 task speed 4.47, 2 hierarchy
4.53, 3 accessibility 4.47, 4 mobile 4.07, 5 data-dense 3.80, 6
distinctiveness 4.47, 7 reuse 4.60, 8 performance 4.40. Overall mean 4.32
out of 5. Data-dense usability is the lowest-scoring criterion in the pack
and mobile ergonomics is second lowest. That is the central tension of this
platform: no direction scores 5 on both. The directions that score 5 on
data density (D01, D06, D11, D15) score 3 or 2 on mobile. The directions
that score 5 on mobile (D03, D05, D07, D10, D13, D14) score 3 or 2 on data
density, except D05 which scores 3. Any selection is a choice about which
side of that tension to favour, or a decision to borrow across directions.

Score distribution: 57 of the 120 scores are 5 (47.5 percent), 2 scores are
2 (D06 mobile, D07 data-dense), and no score is 1. See section 5 for what
that distribution implies about self-scoring.

## 3. Per-direction notes

Each paragraph gives the direction character in one line, its strongest
criterion, its weakest criterion, and its key trade-off, drawn from its
README.

**D01 Institutional Swiss Grid.** Strict typographic order: one grotesque
stack, one red accent, hairline rules instead of cards, tabular figures.
Strongest: 5 on hierarchy, accessibility, data density, reuse, and
performance (tied). Weakest: mobile 3, the desktop grid idiom is cramped at
390px and the timetable scrolls horizontally. Key trade-off: density is the
strength and the risk, and one accent colour means status is carried by text
and position, which is colour-blind safe but easy for a tired admin to miss.

**D02 Modern Academic Editorial.** A school read like a good journal: serif
display headlines, generous whitespace, small-caps gold kickers, one idea
per page. Strongest: 5 on hierarchy, accessibility, distinctiveness, reuse,
and performance (tied). Weakest: no score below 4; the lowest tier is 4 on
task speed, data density, and mobile. Key trade-off: whitespace is the
strength and the cost, dense screens show fewer rows per viewport than the
Swiss grid, so an admin scrolls more.

**D03 Neo-Brutalist Campus.** Loud borders, big type, flat colour blocks,
hard shadows, stickers. Strongest: 5 on task speed, mobile, and
distinctiveness (tied). Weakest: data density 3, thick borders and shadows
eat space and the timetable scrolls horizontally at 390px. Key trade-off:
the loudness is the strength and the risk, fastest to scan and easiest to
tire of, and it reads young for a formal institution.

**D04 Soft Spatial / Glass.** Depth does the organising: translucent panels
over a calm gradient, frosted masthead, soft shadows instead of hard rules.
Strongest: distinctiveness 5. Weakest: performance 3, backdrop blur costs
paint time on low-end devices and needs a solid-panel fallback. Key
trade-off: glass over a gradient risks text contrast, so dense content is
deliberately kept off the most translucent surfaces, and an admin scanning
214 overdue accounts may want harder edges and denser rows.

**D05 Warm Human-Centered.** Warmth first, paperwork second: cream
neutrals, terracotta accent, big rounded shapes, plain friendly words.
Strongest: 5 on task speed, accessibility, mobile, and performance (tied).
Weakest: data density 3, warm padding and large type cost density for
admins. Key trade-off: friendliness trades against density, and the warm
palette feels less formal on audit and system-health screens.

**D06 Data Command Center.** An operations console: sticky live status bar,
severity-ranked alert queue, monospace figures, left command rail,
keyboard-first. Strongest: 5 on task speed, hierarchy, data density,
distinctiveness, and reuse (tied). Weakest: mobile 2, a desktop console
squeezed onto a phone, nothing thumb-first or platform-native. Key
trade-off: density is the point and the risk, first-time parents see a wall
of signals where they expected one number, and there is no simplified mode.

**D07 Minimal Native Productivity.** The parent phone first: one task per
screen, one primary action, platform patterns a parent already knows.
Strongest: 5 on task speed, accessibility, mobile, reuse, and performance
(tied). Weakest: data density 2, the directory becomes a card list and the
fee table becomes stacked rows, dense admin work is slower here by design.
Key trade-off: simplicity is bought with admin power, no sortable columns,
no keyboard shortcuts, no multi-signal board, and the single 720px column
wastes desktop width.

**D08 Color-Coded Academic Atlas.** One colour per entity, used identically
everywhere: subjects, fee states, terms, attendance bands. Strongest: 5 on
task speed, hierarchy, and distinctiveness (tied). Weakest: no score below
4; the lowest tier is 4 on accessibility, mobile, data density, reuse, and
performance. Key trade-off: eight subject hues plus three fee states plus
three attendance bands is a lot to learn, the atlas key must stay visible
for new users, and every new subject colour must be checked in both themes.

**D09 Modern Financial Operations.** Money is the hierarchy: a money strip
that reconciles on every page, a balance-first fees screen, an instalment
ledger with a reconciliation column, one receipt card per paid instalment.
Strongest: 5 on task speed, hierarchy, accessibility, and reuse (tied).
Weakest: no score below 4; the lowest tier is 4 on mobile, data density,
distinctiveness, and performance. Key trade-off: finance-first means
non-finance screens are deliberately quiet, and the reconciliation column
is a promise, not a decoration, because if the backend cannot match
receipts to bank settlements the column becomes a permanent pending.

**D10 Campus Wayfinding System.** Place first, record second: every screen
opens with a campus map or a room, teal ground, amber dashed route, CSS-drawn
text pins. Strongest: 5 on mobile and distinctiveness (tied). Weakest: data
density 3, the map eats vertical space so the directory and timetable scroll
sooner. Key trade-off: the map earns its space on home, login, and timetable
and costs space on the directory and fees screens, where a parent wants rows,
not geography. The map is schematic, not surveyed; see section 5.

**D11 Cardless Information Architecture.** No cards, no boxes inside boxes:
strong grids, ruled rows, dividers, typography, zebra tables. Strongest: 5
on hierarchy, accessibility, data density, reuse, and performance (tied).
Weakest: mobile 3, single-column ruled rows work one-handed but the serif
and wide tables feel desktop-first at 390px. Key trade-off: without cards,
grouping relies entirely on rules and type, so if a section heading is
missed, two groups can visually merge.

**D12 Modular Bento Workspace.** A workspace, not a dashboard: the same data
rearranged per role, tile size as the priority signal, admin, teacher, and
parent workspaces. Strongest: 5 on task speed, hierarchy, distinctiveness,
and reuse (tied). Weakest: no score below 4; the lowest tier is 4 on
accessibility, mobile, data density, and performance. Key trade-off: tile
size is an opinion the product has to maintain, every new module needs a
size decision, and the role switcher is a prototype promise, because the
three workspaces share the same sections here and a real build would need
per-role tile configuration and persistence.

**D13 Accessible High-Contrast Utility.** Access is the design: black on
white at 17px, 3px focus outlines, 48px minimum targets, status always as
text plus a symbol, yellow on black dark mode, a Larger text toggle.
Strongest: 5 on accessibility, mobile, reuse, and performance (tied).
Weakest: 3 on data density and distinctiveness (tied), large type and thick
borders cost rows and the plain language reads as a utility, not a brand.
Key trade-off: legibility wins and density loses, and the plain visual
language is a strength for accessibility and a risk for adoption.

**D14 Playful Student Companion.** A student-facing companion that feels
encouraging without feeling childish: warm cream, coral plus teal plus
amber, streak card, progress ring, achievement badges. Strongest: 5 on
mobile and distinctiveness (tied). Weakest: data density 3, the card layout
is friendly at 390px but the directory and timetable scroll longer than a
ruled table. Key trade-off: badges motivate students and can feel gimmicky
to an admin or a principal, and white text on the coral streak card is the
tightest contrast in the direction at 3.9:1, large text only.

**D15 Premium Institutional Suite.** Quiet luxury for a serious institution:
ivory paper, deep navy, one restrained gold, Georgia serif display, hairline
gold rules, executive summary up front. Strongest: 5 on hierarchy, data
density, distinctiveness, reuse, and performance (tied). Weakest: mobile 3,
the enterprise idiom is desktop-first and ignores phone platform patterns.
Key trade-off: premium reassures a board and can feel distant to a
13-year-old student, and the executive summary is an editorial judgement
that needs a human to keep it honest as the numbers change.

## 4. Recommendation: the strongest three

This pack recommends three directions for the product owner to choose from.
The set is unordered. No winner is declared here and no ranking inside the
set is implied. The list below is in direction-number order, not preference
order.

- D02 Modern Academic Editorial.
- D09 Modern Financial Operations.
- D12 Modular Bento Workspace.

Selection rule used, stated so the owner can disagree with it: these are
the three directions that combine a top total (36 or 37 out of 40) with no
rubric criterion below 4. D02 totals 37 with a minimum of 4. D09 and D12
total 36 with a minimum of 4. The other 36-point directions (D01, D11, D15)
all carry a mobile score of 3, which is a real liability for a platform
whose parents and students live on phones. The rule therefore favours
directions with no weak flank over directions with a higher peak and a
visible hole.

Why each one earns its place, tied to the rubric and to the platform needs.

**D02 Modern Academic Editorial (37/40, no score below 4).** The highest
total in the pack and the most even row. It scores 5 on hierarchy,
accessibility, distinctiveness, reuse, and performance, and 4 on task speed,
data density, and mobile. For a multi-tenant school, college, and university
platform, that evenness matters: the same direction has to serve a principal
reading an overview, a teacher marking attendance between periods, and a
parent checking a fee balance on a bus. Its weakness is honest and bounded:
whitespace costs rows per viewport, so admins scroll more than in D01 or
D11. It is the calmest choice, and the only one whose trade-off is a matter
of scrolling rather than of excluding a user group or a device.

**D09 Modern Financial Operations (36/40, no score below 4).** The only
direction built around the platform money core. It scores 5 on task speed,
hierarchy, accessibility, and reuse. Fees, invoices, receipts, refunds, and
reconciliation are first-class Phase 5 scope, and D09 is the only direction
whose fees screen makes an unreconciled rupee impossible to miss: balance
first, ledger second, receipts third, audit trail last, with a
reconciliation column on every paid row. Its weakness is that non-finance
screens are deliberately quiet, and the reconciliation column depends on a
backend contract the platform must actually honour. It is the choice if the
owner believes money work is the work that most needs to be unmistakable.

**D12 Modular Bento Workspace (36/40, no score below 4).** The only
direction built around roles, which maps directly onto this platform.
Multi-tenant school, college, and university means admin, teacher, parent,
and student see the same data arranged differently, and D12 is the only
direction that prototypes that arrangement with a role switcher and tile
size as the priority signal. It scores 5 on task speed, hierarchy,
distinctiveness, and reuse, and 4 on accessibility, mobile, data density,
and performance. Its weakness is that the role switcher is a prototype
promise: the three workspaces share the same sections here, so per-role tile
configuration and persistence are real build work after selection. It is the
choice if the owner believes role-based workspaces are the product idea,
not just a layout.

What the three share: each one is genuinely different from the other two
(editorial calm, finance ledger, bento tiles), so the owner is choosing
between real alternatives, not between shades of one idea. Each one scores
4 or better on accessibility and on mobile, which keeps the parent and
student phone audience inside the tent. None of the three scores 5 on data
density, so whichever is selected will need to borrow density patterns from
D01 or D11 for the heaviest admin tables, and accessibility provisions from
D13 (larger text handling, focus treatment, status as text plus symbol).
That borrowing is expected: the spec says the selected direction is
consolidated into one design system after selection, and the unselected
directions remain a source of patterns, not waste.

What this recommendation is not: it is not a claim that D02, D09, and D12
are better in every criterion than the rest. D01 and D11 beat all three on
data density (5 against 4). D07 beats all three on mobile ergonomics in
spirit (5 with a phone-first layout, against their 4s). D13 sets the
accessibility bar the whole pack should be measured against. The owner may
legitimately prefer one of those peaks and accept its hole. This pack only
says that, on the rubric as self-scored, D02, D09, and D12 are the three
with the strongest all-round rows.

## 5. Honest limits

Read this section before acting on sections 2 to 4. These limits qualify
every number in this pack.

**Self-scored rubric.** Every score in section 2 was assigned by the
direction own builder, not measured independently. No task was timed, no
user was observed, and no score was checked by a second person. The
distribution shows the skew: 57 of 120 scores are 5, only 2 scores are 2,
and no score is 1. The overall mean is 4.32 out of 5. Treat the scores as
each builder judgement of their own work, useful for comparing the shape of
directions, not as measured usability. The totals in section 2 rank builder
confidence as much as they rank the directions. An independent re-score by
someone who did not build the directions would almost certainly lower the
means, and could change the order at the top, where five directions tie at
36.

**Contrast ratios are stated, not measured.** No contrast ratio in any README
was verified with an instrument in this pack. The claims are: 7:1 body
contrast in both themes (D01, D02, D10, D11), navy on ivory exceeds 7:1
(D15), 4.5:1 or better (D03, D04, D05, D09, D12), 21:1 in light mode and
19.6:1 yellow on black in dark mode (D13). D13 21:1 is the theoretical
maximum for black on white, which is plausible for its palette but still
unmeasured here. D14 is the one direction that states a failing number
honestly: white on coral at 3.9:1, large text only, below the 4.5:1 bar for
normal text. Before the selected direction ships, its claimed ratios should
be measured against the real hex values in both themes, including the
secondary text that several READMEs admit is weaker (D06 muted dark-mode
text, D03 saturated dark-theme colours, D04 glass panels over gradients,
D08 eight hues in dark mode).

**Generous accessibility scores sit next to admitted contrast weaknesses.**
Several directions score themselves 4 on accessibility while their own
trade-offs name a contrast problem: D04 (glass lowers contrast where panels
overlap), D06 (muted dark-mode text is the weakest contrast point), D03
(dark theme leans on saturated colour), D08 (eight hues demand careful
dark-mode tuning). A 4 that carries a named contrast weakness is not the
same as a 4 with no weakness named. The owner should weigh D13, which
scores 5 on accessibility and names its cost (density and plainness)
instead of a contrast gap, when judging what 4 and 5 mean in this pack.

**The D10 map is schematic, not surveyed.** D10 own README states this:
room positions are illustrative, and a real campus would need a surveyed
layout and a tile or vector layer. The prototype map is CSS-drawn text
pins, which costs no network and stays readable at any zoom, but it proves
the wayfinding idea, not any real campus geography. The D10 performance
score of 4 already notes that a real map tile layer would cost far more.
Do not read D10 as a working map.

**D01 tofu is fixed and verified, not assumed fixed.** The wiring commit
`cac296c` removed the symbol prefixes from `d01_swiss_grid.dart` and
regenerated the D01 goldens. This pack verified the fix two ways: the only
non-ASCII characters left in the D01 Dart file are the rupee sign, the
middot, dashes, and curly quotes, and the current `flutter-fees.png` and
`flutter-home.png` were opened and read visually, with no tofu boxes and
correct rupee rendering. One cosmetic note from that visual check: golden
headers carry flow numbers, not direction numbers (home reads "02 Parent
home", fees reads "06 Fees"). That is the flow order (login 01, home 02,
timetable 03, attendance 04, results 05, fees 06), not a mislabel, but it
can confuse a reader who expects the direction number.

**Screenshot coverage is thinner than the goldens.** Each `screenshots/`
folder holds 6 PNGs, but only 2 of the 4 Flutter goldens per direction are
copied there (home and fees). Login and timetable goldens exist only under
`apps/ui-explorations/test/goldens/`. There is also no mobile dark-mode
screenshot in any direction. The web full-page screenshot covers all 8 web
screens and the states section, so web coverage is complete in one image,
but the Flutter login and timetable flows have no screenshot-folder
representation. This pack did not re-run the screenshot pipeline or the
Flutter tests; the completeness verdict rests on files on disk and on the
visual check of the two D01 goldens named above.

**Other gaps and mismatches found.** D02 serif type does not match across
surfaces: system Georgia and Times on the web, italic Roboto in the Flutter
goldens (the exploration app bundles Roboto only), so the two surfaces rhyme
rather than match. D06 live status is simulated (a 09:00 IST snapshot), and
its own README says real polling, staleness, and reconnect behaviour are
production work; its light theme is admitted to be the weaker version. D07
desktop view is a centred 720px column by design, which wastes a 1440px
monitor. D12 role switcher shares the same sections across roles in the
prototype. D09 reconciliation column depends on a backend matching
contract. D15 executive summary is an editorial judgement that needs a
human to keep it honest. None of these is a missing deliverable. Each is a
prototype promise that becomes real work after selection.

**What was not checked.** No Flutter test run and no screenshot pipeline
re-run were done for this pack, per the brief. No real-device check exists
for any direction. No accessibility audit beyond reading the READMEs was
done. The Flutter app was not run. If the owner wants a live check of a
shortlisted direction, that is a separate verification step, not something
this pack claims.

## 6. How to view each direction, and how selection proceeds

**Web prototype.** Open the direction `web/index.html` in a browser. No
server and no network are needed; system fonts only. Use the dark-mode
toggle and the reduce-motion checkbox in the masthead. Every direction has
the same 8 screens plus the states section on one page, so the
`web-desktop-full.png` screenshot shows the whole prototype at once.

| # | Direction | Web prototype | Screenshots |
|---|---|---|---|
| 01 | Institutional Swiss Grid | `docs/ui-explorations/01-institutional-swiss-grid/web/index.html` | `docs/ui-explorations/01-institutional-swiss-grid/screenshots/` |
| 02 | Modern Academic Editorial | `docs/ui-explorations/02-modern-academic-editorial/web/index.html` | `docs/ui-explorations/02-modern-academic-editorial/screenshots/` |
| 03 | Neo-Brutalist Campus | `docs/ui-explorations/03-neo-brutalist-campus/web/index.html` | `docs/ui-explorations/03-neo-brutalist-campus/screenshots/` |
| 04 | Soft Spatial / Glass | `docs/ui-explorations/04-soft-spatial-glass/web/index.html` | `docs/ui-explorations/04-soft-spatial-glass/screenshots/` |
| 05 | Warm Human-Centered | `docs/ui-explorations/05-warm-human-centered/web/index.html` | `docs/ui-explorations/05-warm-human-centered/screenshots/` |
| 06 | Data Command Center | `docs/ui-explorations/06-data-command-center/web/index.html` | `docs/ui-explorations/06-data-command-center/screenshots/` |
| 07 | Minimal Native Productivity | `docs/ui-explorations/07-minimal-native-productivity/web/index.html` | `docs/ui-explorations/07-minimal-native-productivity/screenshots/` |
| 08 | Color-Coded Academic Atlas | `docs/ui-explorations/08-color-coded-academic-atlas/web/index.html` | `docs/ui-explorations/08-color-coded-academic-atlas/screenshots/` |
| 09 | Modern Financial Operations | `docs/ui-explorations/09-modern-financial-operations/web/index.html` | `docs/ui-explorations/09-modern-financial-operations/screenshots/` |
| 10 | Campus Wayfinding System | `docs/ui-explorations/10-campus-wayfinding-system/web/index.html` | `docs/ui-explorations/10-campus-wayfinding-system/screenshots/` |
| 11 | Cardless Information Architecture | `docs/ui-explorations/11-cardless-information-architecture/web/index.html` | `docs/ui-explorations/11-cardless-information-architecture/screenshots/` |
| 12 | Modular Bento Workspace | `docs/ui-explorations/12-modular-bento-workspace/web/index.html` | `docs/ui-explorations/12-modular-bento-workspace/screenshots/` |
| 13 | Accessible High-Contrast Utility | `docs/ui-explorations/13-accessible-high-contrast-utility/web/index.html` | `docs/ui-explorations/13-accessible-high-contrast-utility/screenshots/` |
| 14 | Playful Student Companion | `docs/ui-explorations/14-playful-student-companion/web/index.html` | `docs/ui-explorations/14-playful-student-companion/screenshots/` |
| 15 | Premium Institutional Suite | `docs/ui-explorations/15-premium-institutional-suite/web/index.html` | `docs/ui-explorations/15-premium-institutional-suite/screenshots/` |

All web paths are relative to `Scratch-build/`. The screenshots folder in
each row holds `web-desktop-light.png`, `web-desktop-dark.png`,
`web-desktop-full.png`, `web-mobile-light.png`, `flutter-home.png`, and
`flutter-fees.png`.

**Flutter prototype.** `cd Scratch-build/apps/ui-explorations && flutter
run`, pick the direction, then a flow. Each direction owns one file under
`lib/directions/` (`d01_swiss_grid.dart` through `d15_premium.dart`), with
9 flows each (login, home, timetable, attendance, results, fees,
notifications, chat, profile). Goldens live in
`apps/ui-explorations/test/goldens/` (4 per direction: login, home,
timetable, fees). Run `flutter test` for the goldens. No real-device check
has been done for any direction.

**How selection proceeds.** The product owner reads this pack, views the
prototypes or screenshots, and selects one direction. The recommended set
in section 4 (D02, D09, D12, unordered) is a shortlist, not a decision.
Until the owner selects, no design-system work starts, no direction is
applied across the platform, and no prototype-only duplication is removed.
Once the owner selects, the chosen direction is consolidated into one design
system and prototype-only duplication is removed, per the spec section 5.
The unselected directions stay in `docs/ui-explorations/` as reference and
as a source of patterns to borrow (density from D01 and D11, accessibility
provisions from D13, mobile ergonomics from D07). If the owner prefers a
direction outside the recommended three, that is a legitimate choice; this
pack records the trade-off that comes with it in section 3.
