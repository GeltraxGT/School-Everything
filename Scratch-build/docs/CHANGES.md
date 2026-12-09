# CHANGES — New UI direction for the School App and the Admin Dashboard

> Source: seven reference screens supplied on 2026-12-09. Four are from a device-companion
> app (device cards, a Wi-Fi setup stepper, a recommendations feed, scan and print preview),
> one is from a fashion store app (editorial menu with a floating glass nav bar), and one is
> from a stock-photo website (search-first header, count tabs, filter chips, masonry grid).
>
> This file covers: (1) what those UIs are and why they work, (2) the combined design
> language, (3) the concrete changes to `apps/mobile`, (4) the concrete changes to
> `apps/web`, (5) copy-paste build prompts, and (6) image-generation prompts.
>
> Rule: borrow the **patterns**, never the brands. No logos, product names, photos or
> trade dress from the references go into this product.

—

## 1. What these reference UIs are

| # | Reference screen | Pattern name | What makes it work |
|---|---|---|—|
| 1 | "My Printer / My Laptop / My Dock / My Pen" list | **Owned-object cards** | One tinted background; white cards with a 20–24 px radius; **title + one coloured subtitle on the left, a large cut-out object image on the right**. The first card carries live status (C/M/Y/K supply bars). No dividers, no shadows, a lot of air. Top-right has round icon buttons (+, bell) and an initials avatar. |
| 2 | "Connect to Wi-Fi" | **Guided stepper** | A full-height white sheet; a soft line illustration on a pale circle; one plain sentence of instruction; a **vertical stepper** (numbered circles, connector line, the active step in the accent colour with a sub-status); one wide disabled-until-ready button pinned to the bottom. |
| 3 | "Top recommendations" | **Feed with a hero promo** | A gradient hero card (eyebrow caps → large headline → "Explore now" → illustration overlapping the card edge), then smaller white cards with title, subtitle, an accent "Shop now" link and an image on the right; then a "Shop by …" section. |
| 4 | "Scan preview" | **Capture review** | Large preview, pill chips above it (+ Add, Rotate), a floating accent "…" button on the corner, and a white **action dock** of 4 round outline icons with labels (Print, Share/Save, Shortcuts, Fax). |
| 5 | "Print preview" | **Preview + settings sheet** | The document preview on the tint; a **draggable white bottom sheet** of settings rows (label left, value + chevron right, ± stepper); one full-width accent primary button. Round back button top-left, a "Done" pill top-right. |
| 6 | Fashion store menu | **Editorial navigation** | Uppercase letter-spaced text tabs across the top (the active one bold); a 2-up image grid with captions; then long uppercase category lists with an optional "NEW" tag; a **floating frosted-glass pill nav bar** with 4 icons and a centre "MENU" text button. |
| 7 | Stock-photo website | **Search-first web index** | Logo + one very wide search with a scope dropdown ("Photos ▾") + a few text links + one black primary button; a big page title; **tabs that carry counts** (Photos 118.6K · Videos 37.1K · Users 7.8K); a horizontal **filter-chip rail with thumbnail avatars + counts**; a masonry grid; one sponsored card that's styled like a native card. |

**What they share:** calm tinted canvas, white rounded surfaces, one saturated accent,
big friendly sans type, imagery doing the talking, at most one primary action per screen,
and navigation that floats rather than docks.

—

## 2. The combined design language ("Soft Lavender Campus”)

### 2.1 Tokens. Add a new theme to `packages/design-tokens/tokens.json`

Add `color.lavender` (light) next to the existing `light / dark / highContrast` modes, so
the theme selector on **Me** offers it, and make it the default. Keep the other modes;
dark becomes `lavenderDark`.

| Token | Light (`lavender`) | Dark (`lavenderDark`) | Use |
|---|---|---|—|
| `surface.bg` | `#DCDBF0` | `#14131F` | App canvas (the lavender tint) |
| `surface.surface` | `#FFFFFF` | `#1E1D2C` | Cards, sheets |
| `surface.surfaceRaised` | `#F4F3FB` | `#272638` | Nested rows inside cards |
| `surface.chip` | `#C9C8E2` | `#33324A` | Round icon buttons, inactive nav pill |
| `brand.primary` | `#3B3BF5` | `#8C8CFF` | Buttons, active step, links |
| `brand.primaryContainer` | `#E6E5FF` | `#2B2A5C` | Selected chip, avatar bg |
| `brand.gradientHero` | `#3B3BF5 → #A68BD8 → #E7A9C9` (160°) | same at 80% | Hero promo card |
| `text.textPrimary` | `#17171C` | `#F2F1FA` | Titles |
| `text.textSecondary` | `#4A4A57` | `#B9B8CC` | Body |
| `text.link` | `#3B3BF5` | `#9C9CFF` | Card subtitles, "View" links |
| `status.*` | keep the current values | keep | Present / due / overdue |
| `subjects.*` | keep the current 8 hues | keep | Used as **bar colours** (see Home) |

- **Radius:** `card 22`, `sheet 28`, `pill 999`, `button 26` (fully round, 52 px tall).
- **Elevation:** cards are **flat** (0). Only floating things get a shadow: nav pill, sheet, and the corner FAB (`0 8 24 rgba(30,30,80,.12)`).
- **Spacing:** canvas side padding 16; gap between cards 16; card inner padding 20.
- **Type:** one geometric grotesk such as **Hanken Grotesk** or **Manrope** (open source). Display 30/36 semibold, Title 22/28 medium, Card title 20/26 medium, Body 15/22, Caption 13/18. Editorial caps style: 12/16, letter-spacing +1.2, uppercase (from ref 6). Drop the serif headings used now ("Smoke Parent", "Sign in”).
- **Icons:** 1.5 px outline set (Lucide / Phosphor Regular), never filled except the active nav item.
- **Imagery:** every card has a **cut-out object render** on the right (see §6). People photos only of staff and only with consent. **Children are never photographed in UI chrome.** They get illustrated avatars or initials.

### 2.2 Shared components to build (Flutter and React, same names)

`TintScaffold` · `ObjectCard` (title, linkSubtitle, trailing image, optional status slot) ·
`HeroPromoCard` · `FeedCard` (title, subtitle, linkLabel, image) · `RoundIconButton` ·
`InitialsAvatar` · `FloatingPillNav` · `GlassPillNav` (with a centre text item) ·
`VerticalStepper` · `PreviewWithSheet` (draggable sheet) · `ActionDock` (4 round
labelled actions) · `SettingsRow` (label · value · chevron | stepper) · `EditorialTabs`
(caps text tabs) · `CapsList` (uppercase rows + "NEW" tag) · `CountTabs` (web) ·
`ChipRail` (thumb + label + count) · `MasonryGrid` (web) · `SearchScope` (web: scope
dropdown + input).

—

## 3. Mobile app (`apps/mobile`): what changes and how it's arranged

### 3.1 Navigation: from a 5-tab bar to a floating pill

Today: a Material bottom bar with 5 tabs (Home · Learning · Fees · Messages · Me) in
`core/navigation/app_role.dart`, a teal selected pill, and a serif title bar.

New:

```
┌───────────────────────────────┐
│ (+)  (🔔)  (AS)   ← round icon buttons + initials avatar, top-right
│ Title (Display)               │
│ ┌──── white card ──────────┐  │
│ │ ...                      │  │
│ └──────────────────────────┘  │
│                               │
│        ╭───────────────╮      │
│        │ (●)  ( )  ( ) │  ← FloatingPillNav, 3–4 icons, no labels,
│        ╰───────────────╯     active = accent circle (ref 1 & 3)
└───────────────────────────────┘
```

| Shell | Pill items (icons) | Moved out of the bar |
|---|---|—|
| Family | **Home** · **Learning** · **Pay** · **Messages** | "Me" moves to the initials avatar, top-right (ref 1) |
| Teacher | Home · Classes · Approvals · Messages | Me → avatar |
| Warden | Home · Hostel · Approvals · Messages | Me → avatar |
| Driver | Home · Route · Incidents · Messages | Me → avatar |

- The bell button opens the Alerts inbox (a full-height sheet). The "+" button opens a **quick-action sheet** for the role: Family: *Apply leave, Upload document, Pay fee*. Teacher: *Mark attendance, Post notice*.
- Implementation: keep `StatefulShellRoute` in `app_router.dart`, and replace only the `bottomNavigationBar` widget with `FloatingPillNav` positioned over the body (`extendBody: true`, 24 px bottom inset). Tab count drops to 4 in `tabsForRole`, and `/me` stays a route opened from the avatar.

### 3.2 Screen-by-screen mapping (reference → school screen)

| School screen | Reference pattern | Layout |
|---|---|---|
| **Home (family)** | Ref 1 owned-object cards + ref 3 hero | **"My Children"**: one `ObjectCard` per child. Title "Asha Smoke", link subtitle "Grade 8 · Section A", right side = the child's illustrated avatar. Status slot = **4 vertical "health bars"** styled like the supply bars: **Attendance · Homework · Results · Fees**, each filled to its % in its colour, with a label under it and "Estimated for this term" caption. Below the children: a `HeroPromoCard` for the next event (PTM / Annual Day), then `FeedCard`s: "Fee due ₹8,500 · Pay now", "New notice · Read", "Bus 7 · 10 min away · Track". |
| **Child detail** (tap a child card) | Ref 1, expanded | A large avatar header, the 4 health bars, each bar tappable → Attendance / Homework / Results / Fees filtered to that child. |
| **Learning** | Ref 6 editorial | `EditorialTabs`: **TODAY · TIMETABLE · RESULTS · HOMEWORK**. TODAY = 2-up image grid ("Next class: Science", "Homework due") with caps captions, then a `CapsList` of today's periods; "NEW" tag on fresh homework/results. |
| **Pay (Fees)** | Ref 3 feed + ref 5 sheet | Top: an outstanding total as a Display number + a status chip. Then invoice `FeedCard`s (INV-000002, ₹8,500, *Overdue*, "Pay now"). Tapping one opens **Invoice preview + bottom sheet** (ref 5): rows *Student ›*, *Instalment − 1 +*, *Pay with › UPI*, *Receipt email ›*, then the full-width **Pay ₹8,500** button. "Done" pill top-right returns. |
| **Upload document** (leave note, medical cert, homework photo) | Ref 4 capture review | Camera → preview with chips **+ Add page · Rotate · Crop**, a corner "…" FAB, and an `ActionDock`: **Submit · Share · Save PDF · Send to teacher**. |
| **Onboarding / Link a child / Admission / Out-pass request** | Ref 2 stepper | White sheet, a line illustration, one instruction sentence, `VerticalStepper` (e.g. *Verify phone → Find your school → Link child → Turn on alerts*), Continue disabled until the step completes. |
| **Messages** | Ref 1 cards | Thread `ObjectCard`s: title = teacher name, link subtitle = class/subject, trailing = unread count bubble; filter chips (All · Teachers · Class · School). |
| **Me** (from the avatar) | Ref 5 settings rows | `SettingsRow`s in white cards: Children ›, Theme (Lavender / Dark / High contrast), Biometric unlock, Devices & sessions ›, Sign out. |
| **Explore campus** (from a Home section, not a tab) | Ref 3 "Shop by product" + ref 6 caps list | "Campus services" `FeedCard`s with 3D object renders: Library (book stack), Transport (bus), Hostel (bed), Canteen (lunch box) → each opens its module. |

### 3.3 Fixes to bring along (seen in the simulator on 2026-12-09)

1. **Home showed a single "Fee due" tile** and nothing else for a parent. Children cards and the feed must render even when some data is missing; show an empty-state card instead of hiding it.
2. **The tile said "Due" for an overdue invoice (due 15 Jun 2026).** Map the status `overdue` to `status.danger` with an "Overdue” label.
3. **Learning was a "not available for your role" wall.** The parent preset lacks `academics.structure.read` (backend gap 3). Fix the preset, or hide TIMETABLE for that role. Don't land a tab on a lock screen.
4. **Fees: "Balance is not available… finance.ledger.read".** Compute the parent's balance from their invoices (already readable) instead of the ledger, or grant a scoped read.
5. **Serif headings and a teal selected pill** don't match the tokens. Move to the grotesk + lavender theme above.
6. **Firebase crash on launch without config.** Keep the `try/catch` fallback in `main.dart` (added locally, uncommitted).

—

## 4. Admin dashboard (`apps/web`): what changes and how it's arranged

### 4.1 Layout: from a letter sidebar to a search-first shell (ref 7)

Today: a narrow sidebar of single letters (D, S, G, A…) that is unreadable at small widths,
a search box, a campus select, a theme select, a bell, an avatar and "Sign out”.

New:

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ ◉ Greenwood   [ Students ▾ | Search students, invoices, staff…   ⌘K  🔍 ]    │
│               Explore ▾   Reports   ···                    (🔔) (SA) [ + New ]│
├──────────────────────────────────────────────────────────────────────────────┤
│ Students                                         ← Display title             │
│ (Students 1,240) Staff 86  Guardians 2,104  Applications 37   ← CountTabs     │
│ [≡ Filters] (◐ Grade 8 · 212) (◐ Grade 9 · 198) (◐ Hostel · 140) (◐ Bus 7…) › │
│ ┌────────┐ ┌────────┐ ┌────────┐                                              │
│ │ card   │ │ card   │ │ card   │   ← MasonryGrid / table toggle               │
│ └────────┘ └────────┘ └────────┘                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

- **Search scope dropdown** (ref 7 "Photos ▾"): *Everything · Students · Staff · Invoices · Messages · Audit*. ⌘K opens the same search as a command palette.
- **Explore ▾** is a mega menu that replaces the letter sidebar. It has 4 columns, grouped as in `components/nav.ts`: *People · Academics · Finance · Campus*, plus *Communication · Insights · Admin*. Each item has an icon + name + a one-line description. Hide what the role can't access, as today.
- **+ New** (black primary pill): context-aware. *New student* on Students, *New invoice* on Finance, *New notice* on Communication.
- Max content width **1280 px**, centred, 32 px gutters. Below 1024 px the search collapses to an icon and Explore becomes a full-screen sheet.

### 4.2 Page patterns

| Page | Pattern | Detail |
|---|---|---|
| **Dashboard** | Hero + KPI cards + feed | A greeting in Display type, then one `HeroPromoCard`-style banner for the most urgent item ("214 fee accounts overdue · Review →"), then 4 KPI cards (white, 22 radius, number in Display, link subtitle "View 37 →"), then charts in white cards, then a 2-column feed (Approvals · Recent activity). Every KPI deep-links exactly as `docs/NAV_MAP.md` lists. |
| **List pages** (Students, Staff, Guardians, Invoices…) | Ref 7 | Title → `CountTabs` (counts from the list endpoints) → `ChipRail` (class/section/house/route chips with a tiny thumbnail and count) → grid/table toggle. **Grid** = cards (initials avatar, name, link subtitle "Grade 8 · A", 4 mini health bars). **Table** = the existing `ListPage.tsx` with the new styling. |
| **Detail** (student, invoice) | Ref 5 | Right-side drawer, 480 px: preview header + `SettingsRow` style facts + a pinned primary action ("Record payment", "Message guardian"). |
| **Wizards** (Admit student, Create fee plan, Bulk import) | Ref 2 | Centred white sheet with a `VerticalStepper` on the left and the step form on the right, Continue pinned at the bottom. |
| **Campus** (Library, Transport, Hostel, Facilities) | Ref 3 + ref 1 | `FeedCard`s with 3D object renders; Hostel rooms as object cards with an occupancy bar (supply-bar style). |
| **Reports / Exports** | Ref 7 masonry | Report thumbnails in a masonry grid, each opening a preview + an export sheet. |

### 4.3 Fixes to bring along (seen in the browser on 2026-12-09)

1. **The letter-only sidebar** is replaced by Explore ▾ (above).
2. The **footer read "undefined · School Platform web dashboard"** on Finance › Invoices. The version/tenant variable is missing, so render nothing when it's undefined.
3. **Invoices stayed on skeletons** after a hard reload. Check the auth bootstrap on a direct deep-link load before queries fire.
4. KPI "Attendance today 0.0%" with 0 sessions should read "No sessions marked yet", not 0%.

—

## 5. Build prompts (copy-paste)

### 5.1 Mobile

```text
You are working in Scratch-build/apps/mobile (Flutter, go_router, generated tokens in
packages/design-tokens). Restyle and re-arrange the app to the "Soft Lavender Campus”
language in Scratch-build/docs/CHANGES.md §2–§3. Do not change API calls or permissions.

1. Add the `lavender` and `lavenderDark` modes to tokens.json, regenerate the Dart theme with
   scripts/generate.py, and make lavender the default. Swap the heading font to Hanken Grotesk
   (bundle the TTFs; no network fonts).
2. Build the shared widgets in lib/core/ui/: TintScaffold, ObjectCard, HeroPromoCard,
   FeedCard, RoundIconButton, InitialsAvatar, FloatingPillNav, VerticalStepper,
   PreviewWithSheet, ActionDock, SettingsRow, EditorialTabs, CapsList. Add a golden test per
   widget in light and dark.
3. Replace the bottom bar in the StatefulShellRoute with FloatingPillNav (4 icon-only items
   per role, as in the §3.1 table). Move Me to the top-right InitialsAvatar, the bell to the
   Alerts sheet, and + to a role quick-action sheet.
4. Rebuild the screens per the §3.2 table: Home (My Children cards with 4 health bars +
   hero + feed), Child detail, Learning (editorial tabs), Pay (feed → invoice preview +
   bottom sheet → Pay), Upload document (capture review + action dock), onboarding and
   link-child (vertical stepper), Messages, Me.
5. Apply the §3.3 fixes (overdue status, no lock-screen tabs, balance from invoices,
   Firebase fallback).
6. Every card is tappable and deep-links through app_router.dart. Update docs/NAV_MAP.md.
7. Accept when: all existing tests pass, new goldens pass, there's no serif anywhere, and every
   screen has loading, empty, error and offline states in the new style.
```

### 5.2 Admin web

```text
You are working in Scratch-build/apps/web (React + Vite + TanStack Query). Re-arrange the
dashboard to the search-first layout in Scratch-build/docs/CHANGES.md §4. Keep the routes,
permission guards (components/nav.ts, lib/permissions.ts) and the API calls.

1. Consume the same tokens (lavender theme) as CSS variables; set the font to Hanken
   Grotesk; set the card radius to 22 with flat cards.
2. Replace the letter sidebar in components/Shell.tsx with: logo · SearchScope (scope
   dropdown + input + ⌘K palette) · Explore ▾ mega menu built from nav.ts groups ·
   bell · initials avatar · a context-aware black "+ New" pill. Max width 1280, centred.
3. Add CountTabs, ChipRail and MasonryGrid components. Use them on every ListPage with a
   grid/table toggle (remember the choice per page in localStorage, wrapped in try/catch).
4. Dashboard: greeting, an urgent-item hero banner, 4 KPI cards that deep-link per
   docs/NAV_MAP.md, chart cards, and an Approvals / Activity feed.
5. Detail pages open as a 480 px right drawer; wizards use a centred sheet with a vertical
   stepper.
6. Apply the §4.3 fixes. Extend the Playwright suite: every KPI and every count tab lands
   on the filtered destination.
```

—

## 6. Image-generation prompts

One shared style block keeps every image consistent. Paste it in front of each prompt.

**STYLE BLOCK:**
`Clean 3D product render, soft studio lighting, single object centred, isolated on a
transparent background, gentle contact shadow, slightly elevated 3/4 view, matte
materials, muted palette with indigo #3B3BF5 and lavender #DCDBF0 accents, no text, no
logos, no people, 1024×1024 PNG with alpha.`

### 6.1 Object renders (right side of cards, like the device photos in ref 1/3)

| Card | Prompt (after the style block) |
|---|—|
| Fees / Pay | `a neat stack of three paper invoices held by an indigo binder clip, with a small gold coin beside it` |
| Attendance | `a white tablet showing a calendar grid with check marks, standing at a slight angle` |
| Results | `an open report card folder with a small indigo ribbon rosette` |
| Homework | `a closed spiral notebook with a pencil laid diagonally across it` |
| Timetable | `a minimalist desk clock with an indigo face` |
| Library | `a small stack of four hardcover books, spines in lavender, indigo and cream` |
| Transport | `a compact rounded yellow school bus toy model, friendly proportions` |
| Hostel | `a single neatly made bed with a lavender blanket, miniature diorama style` |
| Canteen | `a stainless-steel lunch box with two compartments, lid propped open` |
| Messages | `two overlapping speech bubbles made of soft matte plastic, indigo and white` |
| Facilities | `a small key ring with three keys and an indigo tag` |

### 6.2 Line illustrations (steppers and empty states, like ref 2)

Style: `Flat line illustration, 2 px indigo #3B3BF5 strokes with pale lavender fills, a
soft circular lavender halo behind the subject, lots of white space, no text, no logos,
800×600 PNG with alpha.`

- Onboarding: `a smartphone with a school building icon on the screen and a small link chain badge`
- Link a child: `two puzzle pieces joining, one with a parent silhouette icon, one with a backpack icon`
- Out-pass request: `a door slightly open with a small clock badge`
- Empty messages: `an empty inbox tray with a tiny paper plane above it`
- No permission: `a padlock resting on a closed folder, calm, not alarming`
- Offline: `a cloud with a small dotted line and a pause badge`

### 6.3 Hero banners (ref 3 gradient card)

Style: `Wide 16:9 illustration on a gradient from indigo #3B3BF5 to lilac #A68BD8 to soft pink #E7A9C9,
editorial flat illustration with paper textures, the subject overlapping the bottom-right
edge, leave the left 45% empty for text, no text, no logos.`

- Parent-teacher meeting: `a round table with two chairs, a notebook and two coffee cups, seen from above`
- Annual Day: `stage curtains, a spotlight and paper confetti`
- Sports Day: `a running track lane with a relay baton and a small trophy`
- Exam week: `a neat desk with a pencil, an eraser and a sand timer`
- Fee reminder: `a calendar page with one day circled and a small coin stack`

### 6.4 Avatars (children and staff)

`Friendly flat illustrated avatar, head and shoulders, simple geometric shapes, pastel
background circle in lavender, neutral school uniform, no facial detail beyond eyes and
smile, no text, 512×512.` Generate a set of 12 varied skin tones and hairstyles, then
assign them by a hash of the user id, or let the parent pick one. **Never generate an
avatar from a real child's photo.**

—

## 7. Order of work

1. Tokens + font + shared widgets/components (both surfaces).
2. Navigation: FloatingPillNav (mobile), Explore ▾ + search shell (web).
3. Home / Dashboard.
4. Pay flow (sheet) and Upload document (capture review).
5. Stepper flows (onboarding, link child, admission wizard).
6. List pages with count tabs + chip rail + masonry (web).
7. Generate the images from §6, then drop them into `assets/illustrations/` (mobile) and
   `public/illustrations/` (web).
8. Update `docs/NAV_MAP.md`, re-run goldens and Playwright, and archive the old theme.
