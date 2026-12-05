# Product roadmap — approved planning baseline

Decision date: 2026-11-28. Horizon: 2026-11-29 through 2027-04-30, followed by a product-direction gate on 2027-05-01. The detailed Persian rationale, timeline audit, success metrics and acceptance gates are delivered separately as `FocusDesk-Product-Roadmap-1405-1406-fa.md`.

## Product thesis

FocusDesk first becomes a reliable personal execution system: capture → choose → plan within real capacity → focus → close the day/week. Cinematic design, projects, knowledge and local intelligence support this loop. Translator, cloud AI, production team sync, full mobile and heavier effects are outside the critical path until the loop is proven in daily use.

## Cycles

| Cycle | Dates | Deliverable | Exit gate |
|---|---|---|---|
| 0 | Nov 29–Dec 5 | Real Windows/Surface validation and resource baseline | No P0/P1 Windows or data blocker |
| 1 | Dec 6–19 | Schema/migration/recovery foundation | Upgrade, rollback and restore fixtures pass |
| 2 | Dec 20–Jan 2 | Shared language core, Quick Capture and Inbox | <10s capture and parity between languages |
| 3 | Jan 3–16 | Unified temporal model and capacity | Old dates preserved; conflicts explainable |
| 4 | Jan 17–30 | Today ritual and time-block planning | User confirms plan; no silent rescheduling |
| 5 | Jan 31–Feb 13 | Recurrence and reliable reminder lifecycle | Boundary scenarios, edit/cancel/restart pass |
| 6 | Feb 14–27 | Weekly objectives and project health | Work relates to objective/project or explicit standalone |
| 7 | Feb 28–Mar 13 | Editable project timeline and dependencies | Planner/form/timeline remain one source of truth |
| 8 | Mar 14–20 | Shutdown/review, local analytics and RC freeze | Windows/restore regression; no known P0/P1 |
| Buffer | Mar 21–Apr 2 | Nowruz; no feature commitment | Only data/Windows blockers handled |
| 9 | Apr 3–16 | Real-use pilot, first two ordinary weeks | Comparable local metrics; zero new blockers |
| 10 | Apr 17–30 | Real-use pilot, second two weeks and refinement | Four ordinary weeks; evidence-backed direction decision |

Cycle 0 status on 2026-11-28: Linux/backend/browser regression repeated; local App Health diagnostics implemented and verified against the real SQLite API. Actual Windows/Surface execution, Edge app-mode, audible output and native notification delivery remain open and keep the Cycle 0 gate incomplete.

Cycle 1 status on 2026-11-29: Schema 2 metadata, transactional legacy migration, bounded recovery points, optimistic restore and Recovery Center are implemented. Go unit tests, real HTTP recovery API, previous-version upgrade/restart, UI/backend integration and offline preview checks pass. Windows amd64 cross-build passes; actual Windows/Surface runtime remains open.

## Decision gate on May 1, 2027

Default recommendation: Personal OS Pro (knowledge links, translator, calendar/Drive, mobile capture, then optional AI). Choose Team Execution only with a real multi-user need and capacity for a separate 4–6 month production-auth/sync/security track.

## Success signal

Locally measure the complete execution loop on at least 3 of 5 workdays for four ordinary workweeks. Guardrails: zero data loss in supported migrations, zero duplicate reminders in restart tests, under 30% carry-over after calibration, under 20% planned tasks without estimates, and a 30-second maximum to identify the next action in normal data.

Historical `REVIEW-v0.10-fa.md` is superseded where it differs. Delivered 0.11 behavior is described in PRD.md and CHANGELOG.md.
