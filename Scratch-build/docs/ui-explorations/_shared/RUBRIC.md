# UI exploration rubric

One rubric for all 15 directions. Score each criterion 1-5. Every score
needs a one-line justification in the direction README. No direction is
declared a winner by the workers; the product owner selects after review.

## The eight criteria

1. **Task completion speed and clarity.** How fast a user finishes the
   core task (find a student, mark attendance, pay a fee) without
   hesitation or backtracking.
2. **Information hierarchy and scanability.** How quickly the eye finds
   the most important fact on a dense screen.
3. **Accessibility and contrast.** Text contrast, focus visibility,
   touch target size, screen-reader structure, reduced-motion support.
4. **Mobile ergonomics and platform fit.** Thumb reach, one-handed use,
   platform conventions, safe areas, bottom navigation where it fits.
5. **Data-dense screen usability.** Tables, timetables, and directories
   with many rows stay readable and sortable without clutter.
6. **Visual distinctiveness and consistency.** The direction looks
   different from the other 14 and stays consistent inside itself.
7. **Component reuse and maintainability.** Shared primitives, one
   pattern per job, no one-off snowflakes.
8. **Performance and implementation complexity.** How much it costs to
   build and run: bundle weight, render cost, motion cost, edge cases.

## What each score means

| Score | Meaning |
|---|---|
| 5 | Exemplary. Sets the bar for this criterion. |
| 4 | Strong. Works well with minor gaps. |
| 3 | Adequate. Works, but a real user would notice friction. |
| 2 | Weak. The criterion is visibly under-served. |
| 1 | Failing. Blocks the task or excludes users. |

## Blank score sheet

Copy this into the direction README and fill it in.

| # | Criterion | Score (1-5) | Justification (one line) |
|---|---|---|---|
| 1 | Task completion speed and clarity | | |
| 2 | Information hierarchy and scanability | | |
| 3 | Accessibility and contrast | | |
| 4 | Mobile ergonomics and platform fit | | |
| 5 | Data-dense screen usability | | |
| 6 | Visual distinctiveness and consistency | | |
| 7 | Component reuse and maintainability | | |
| 8 | Performance and implementation complexity | | |

## How to score

- Score the prototype as built, not the idea. A beautiful concept with
  an unreadable table scores 2 on criterion 5.
- Score against the canonical sample data in `SAMPLE_DATA.md`, using the
  same task in every direction (find Riya Singh, mark 8-A attendance,
  check the Q4 fee balance).
- Note accessibility findings from real checks (contrast ratios,
  keyboard walk-through, reduced-motion toggle), not from intent.
- Keep justifications to one line each. Trade-offs go in the README
  prose, not in the score table.
