# 09 — Modern Financial Operations

## Rationale

Money is the hierarchy. The money strip above the navigation reconciles
on every page: billed ₹2,16,00,000, collected ₹1,84,20,000, overdue
₹31,80,000. The fees screen is the hero: a balance-first layout, an
instalment ledger with a reconciliation column, and one receipt card per
paid instalment. Every payment carries a method, a receipt number, and a
matched-to-bank state. The bet is that a school's money work is
reconciliation work, and the interface should make an unreconciled
rupee impossible to miss.

Web prototype: `web/index.html` + `web/styles.css`, self-contained, no
external fonts or CDN. Sections 01-08 cover login, admin overview,
student directory/detail, attendance, timetable, fees, analytics, and
audit/health; section 09 catalogues the six states. The collection
waterfall on the overview proves billed equals collected plus overdue.
Light and dark mode via the masthead toggle; reduce-motion checkbox and
`prefers-reduced-motion` both disable the spinner and smooth scrolling.
Breakpoints 1440 / 820 / 390.

Flutter: `apps/ui-explorations/lib/directions/d09_finance.dart`
(`D09LoginScreen` through `D09ProfileScreen`, nine flows) with the
shared `financeTheme()`. Balance-first fee screen, ledger rows with
receipt numbers, reconciliation status on every paid row. Goldens in
`apps/ui-explorations/test/goldens/`.

## Rubric scores

| # | Criterion | Score | Justification |
|---|---|---|---|
| 1 | Task completion speed and clarity | 5 | Balance, next due date, and the pay button are the first three things on the fees screen; no hunting. |
| 2 | Information hierarchy and scanability | 5 | Money hierarchy is strict everywhere: balance first, ledger second, receipts third, audit trail last. |
| 3 | Accessibility and contrast | 5 | Tabular numerals, right-aligned money columns, 4.5:1 contrast in both themes, 2px focus outline, reduced-motion toggle. |
| 4 | Mobile ergonomics and platform fit | 4 | Balance-first layout works one-handed; the 8-column ledger scrolls horizontally at 390px. |
| 5 | Data-dense screen usability | 4 | The ledger, directory balance column, and audit money-effect column stay readable; the receipt cards add length. |
| 6 | Visual distinctiveness and consistency | 4 | The money strip, waterfall, and gold receipt rule are unmistakable; the rest of the screens reuse the same quiet grid. |
| 7 | Component reuse and maintainability | 5 | Web: money strip, waterfall, ledger table, receipt card. Flutter: MoneyRow, LedgerRow, FinanceScreen. One pattern per job. |
| 8 | Performance and implementation complexity | 4 | Static HTML/CSS, zero dependencies; the reconciliation column is a real data contract the backend must honour. |

## Trade-offs

- Finance-first means non-finance screens are deliberately quiet: the
  timetable and attendance screens carry no money, so the direction
  feels plain outside the fees flow.
- The reconciliation column is a promise, not a decoration: if the
  backend cannot match receipts to bank settlements, the column becomes
  a permanent "pending" and the direction loses its point.
- Right-aligned money columns and tabular figures are essential; any
  font change must keep tabular numerals or the ledger misaligns.
- The Flutter goldens render real glyphs: Roboto is bundled in the
  exploration app and loaded explicitly in the golden test (`FontLoader`
  in `setUpAll`), because `flutter test` otherwise renders Ahem blocks.

## Screenshots

`screenshots/`: `web-desktop-light.png` (1440x900),
`web-desktop-dark.png` (1440x900), `web-desktop-full.png` (1440x full
page, whole page), `web-mobile-light.png` (390x844), `flutter-home.png`,
`flutter-fees.png` (390x844 goldens copied from `test/goldens/`).
