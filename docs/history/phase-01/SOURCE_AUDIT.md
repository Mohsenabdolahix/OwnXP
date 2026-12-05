# Source audit — static inspection

## Baseline
- File: FocusDesk-v0.12-preview.html
- Library date: 2026-11-29; 1,046,548 bytes.
- SHA256: a3fb161e59f79ee1bcc5a54b6e653af1d640e946d86004db9be07e4e59be0f7f
- One HTML file, two separate inline JS payloads (FA 157,658 / EN 157,873 characters), 8 style blocks, embedded assets/fonts, JSON seed, language loader.
- Both language implementations have duplicated logic and multiple later overrides of earlier functions. Modularization should be gradual and backed by parity tests.

## Observed in code (not runtime-tested)
| Area | Finding |
|---|---|
| Task and project management | CRUD functions, task ranking, dependencies, boards and milestone functions present |
| Planning | Weekly planner, timeline/Gantt and calendar functions present |
| Focus | Pomodoro state/timer, synthesized audio, local file playback and games present |
| Assistant | Local executive assistant with rules/commands, not a verified LLM integration |
| Knowledge | Notes and knowledge-block editor functions present |
| Appearance | Command, Orbit, Midnight and Studio themes; font loading checks, reduced motion preferences |
| Persistence | Preview explicitly uses localStorage key `focusdesk-preview-v012`; IndexedDB helper functions exist but are not the active preview storage path |
| Team and connected | Preview displays desktop-only guidance; cannot infer team backend or Google connection works |
| Recovery | Preview banner states recovery center is desktop-only; actual desktop behavior unknown |
| Data | Fictional seed projects/tasks; not personal or production data |

## Changes in brand.1
Visible name/wordmark, browser title (including focus timer title), breadcrumb, command/assistant/focus headings and settings version changed to OwnXP in both language payloads. Small CSS adjustment to XP placeholder. Legacy storage, API and calendar/reminder identifiers preserved. No schema change, no feature removed; original file unchanged. Placeholder wordmark is not a final logo. Existing theme palettes unchanged. No Beast Mode implementation claimed.

## Tests
- `node --check`: PASS for both original and both patched FA/EN JS payloads (4 checks).
- JSON seed equality: PASS.
- Presence counts of five legacy storage/API/calendar/reminder identifiers: unchanged.
- Chromium navigation smoke test: BLOCKED by environment administrator for file and test URL; no runtime, rendering, storage persistence, font, RTL/LTR, timer or click tests verified.
- Full desktop package/build: unavailable. Browser localStorage may be isolated per file URL/origin; use existing export/import and test recovery before switching files; matching keys alone do not guarantee access to earlier saved data.
- Candidate SHA256: 47a1d475f63a33caa955d1c9a0c054dbe0adc47b4094a6325fc24c8f33bf8ff6
