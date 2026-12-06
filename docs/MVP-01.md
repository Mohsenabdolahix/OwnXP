# OwnXP MVP-01 — Experience Modes (development preview)

Base: FocusDesk v0.12. This is an additive prototype increment, not a production release or the final OwnXP redesign. OwnXP-Phase-01 could not be opened; merge these changes into the newer code only after comparing it. The original source and existing user database are not modified.

## Preview
Open OwnXP-MVP-01-preview.html in a desktop browser. Demo data and a separate localStorage key are used; do not enter sensitive production data. Choose Standard / Beast / Zen. Beast suggests the existing highest-ranked ready task; Zen prefers a ready task already planned today. Mode selection does not modify task priority, timer state or database schema. Sound and notification profiles and full app-wide art direction are deferred.

## Apply patch
Copy the five source/test files in this archive into a **copy** of FocusDesk v0.12 source, after reviewing diffs (especially build scripts). Retain the original assets/fonts and Go files. Run `python build.py`, `python build_preview.py`, `node test_ownxp_modes.cjs`, `python test_migration_contract.py`, `go test ./...`. Preview is generated into `deliverables/OwnXP-MVP-01-preview.html`. Review and integrate manually if your baseline differs.

## Checks completed
- Node mode unit test (mocked UI/persistence): PASS — default, persisted snapshot, suggestions, timer unchanged, rollback on save failure and invalid mode.
- Generated FA/EN JS syntax: PASS.
- Existing migration contract and Go tests: PASS.
- Build + preview generation: PASS.
- Real browser end-to-end: NOT RUN successfully; environment policy blocks browser navigation. Windows binary not built/tested.

## MVP acceptance gate
A user can capture a task, set priority and plan it, enter focus, return without resetting timer, complete the task and recover their data. Mode switch persists across restart; task and timer state remain unchanged. FA/EN and RTL/LTR render correctly, including narrow windows. Next: verify end-to-end on actual browser and merge newer Phase-01 before full visual redesign. No automatic task edits, remote synchronization or new DB migration are introduced here.
