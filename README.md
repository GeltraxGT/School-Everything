# School-Everything

Umbrella workspace for everything school-related. Created 2026-12-06.

Nothing was moved or copied here — existing projects stay where they are
until you say otherwise. This folder is the index + the home for whatever
comes next.

## Existing school projects (where they actually live)

| Project | Location | What it is |
|---|---|---|
| School_App_UI | `~/workspace/App_UIs/apps/School_App_UI/` | Flutter parent + teacher app, all 31 Figma frames built, mock login, 118/118 tests green. Pushed to `GeltraxGT/App_UI`. |
| school_BAckend | `~/workspace/school_BAckend/` | Express + JWT backend, port 5001, in-memory seed store (Greenwood High, Riya Singh 8-A, Ms. Sharma, ₹8,500 fees). 3 critical QA fixes applied 2026-12-03. |
| Simpedu_AppW | `~/workspace/work/Simpedu_AppW/` | Earlier Simpedu parent + teacher app with real backend. |
| School_App | `~/workspace/App_UIs/apps/School_App/` | Empty placeholder (README only) in App_UIs. |
| Simpedu website | `~/workspace/new_Company/` | Simpedu marketing / new-company site redesign work. |

## Old repos (cloned 2026-12-06)

In `all old-repos/`, cloned from `Geltrax69` with your logged-in GitHub
account (plain https clone failed — 4 of the 5 are private):

| Repo | Latest commit | Size |
|---|---|---|
| school-backend | `b880a050` 2026-12-02 — Add Jelly_Reports: QA reports for new clean school_BAckend | 73M |
| school-management | `a71b2be` 2026-09-22 — Add Test Marks performance analytics | 9.8M |
| school_app | `303fe00` 2026-05-10 — test | 250M |
| school_admin | `e058a1d` 2026-02-22 — Wire school logo upload in onboarding and update API types | 2.9M |
| Logs_Analyzer | `43fdd93` 2026-10-08 — docs: add UI screenshot to README | 1.2M |

Note: `school-backend` and `school_app` also exist as older copies under
`~/workspace/work/` — the copies in `all old-repos/` are the fresh clones.

## Layout

- `apps/` — Flutter / frontend apps that live here
- `backend/` — backend services that live here
- `docs/` — notes, decisions, QA reports
- `specs/` — specs for new work
- `Scratch-build/` — scratch / from-scratch build (empty, created 2026-12-06)
- `all old-repos/` — the 5 cloned old Geltrax69 repos

## Push rule

Everything in this workspace pushes to
[`GeltraxGT/School-Everything`](https://github.com/GeltraxGT/School-Everything)
**except `all old-repos/`** — that folder is local-only and never pushed.
It holds the old Geltrax69 clones, including committed credential files.
Enforced by `.gitignore` and by `scripts/push-to-github.py`, which pushes
via the GitHub API with GeltraxGT (plain `git push` does not work for
GT repos).

## Open question

Is this an umbrella that just links the projects above, or should the
projects themselves move in here — or is this the start of a new,
single school app built from scratch?
