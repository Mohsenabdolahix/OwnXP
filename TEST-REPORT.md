# Validation — FocusDesk 0.11

## OwnXP deployment/release increment — 2026-12-06
- Static validation passed: `git diff --check`, Quick Capture/Inbox wiring checks, changed-file BOM/NUL and line-ending scan, and tracked private-data filename scan.
- GitHub Actions `Baseline checks` passed on `main`: #5 (`980f7c6`) and #6 (`f1c8e93`) both green (`validate`, `windows-build`, `docker`). Earlier CI failures fixed: #3 (`f8738e0`) failed on `connected.go` int/int64 comparison (fixed by `b68508d`); #4 (`b68508d`) failed on Windows `cp1252` decode in build scripts (fixed by `980f7c6`).
- CI-covered (not local runtime acceptance): build, mode/capture helper tests, source-package, cross-compiled Windows ZIP, versioned Windows package artifact, Compose config, Docker image, and `/healthz`/session smoke checks.
- Not run locally: `python build.py`, `node test_ownxp_modes.cjs`, `node test_ownxp_capture.cjs`, `python test_migration_contract.py`, `go test ./...`, `go build .`, `python build_release.py`, Docker Compose/image smoke. Python (Store alias only), Node.js, Go, and Docker are unavailable here. `app.html`/`team.html` were not regenerated locally.
- Windows runtime/browser acceptance, HTTPS reverse-proxy staging, and real-domain deployment remain unperformed. Issue #13 remains open for real Windows offline release testing.
- No real database, workspace data, secret, token, or generated HTML artifact was added to the worktree.

Date: 2026-11-28. Tests used temporary isolated databases and fictional fixtures. No user production database was modified.

## 0.12 release candidate — 2026-11-29
- Passed `test_migration_contract.py` using a temporary SQLite database and fictional demo payload.
- The test executes the exact Schema 1 → 2 migration SQL extracted from `migration.go` and verifies schema metadata, `PRAGMA user_version`, byte-identical pre-migration payload and recovery point metadata.
- Verified forward-only restore revision, automatic `before-restore` snapshot and transaction rollback semantics.
- Go 1.27.4 unit tests and Linux build passed. The official Go archive checksum matched the checksum published on go.dev.
- Real HTTP API passed: recovery status, manual snapshot, stale-revision 409, restore, forward revision and automatic `before-restore` point.
- Full UI/backend suite passed: 15 views × 2 languages × 4 themes, real bundled Vazirmatn glyphs, persistence, timers, team preview isolation and zero uncaught page errors.
- Previous 0.11.1 SQLite with fictional records migrated byte-equivalent to Schema 2; `pre-migration-v2` point exists; appearance and running timer survive backend restart.
- Standalone 0.12 preview remains offline, retains state, makes zero HTTP(S) requests and renders all 30 blank module/language states.
- Windows amd64 application and test binary cross-compilation passed. This is not Windows runtime testing: Edge app-mode, native reminder delivery, audible output and Surface performance remain unverified.

## 0.11.1 candidate increment
- Freshly generated `app.html` was tested against the real v0.11 SQLite/backend binary using the new `FOCUSDESK_APP_HTML` test-runner path.
- App Health returned four automated passes (font, data structure, storage/revision and backend) plus one explicitly manual reminder-delivery check.
- The exported health object contains aggregate counts and technical state only; tests assert the expected keys and do not include task or note content.
- Full `test_v011.py` and `test_release.py` passed after the change; a real rendered Persian Settings/App Health screenshot was captured.
- Environment limitation: `/usr/bin/go` is an unrelated board game binary, not the Go compiler. A new Windows executable was therefore not built or claimed in this increment.

## Passed
- Baseline v0.10 Go tests and full original test_v010.py suite before validating the new release.
- Current Go unit tests (including existing mocked Google transport tests), Linux build and Windows amd64 cross-compilation.
- Real SQLite backend via a browser fetch bridge: 15 views × 2 languages × 4 themes = 120 render combinations; zero uncaught page errors.
- Four font presets load; Chrome DevTools confirms custom Vazirmatn glyph rendering for Persian, not just a CSS family name.
- Font size/density/motion/theme/effects persistence, valid JSON backup schema, unknown preference preservation; original task records unchanged.
- Dashboard, mission, focus hub and settings fit 390/768/1366 px in Persian at 18px body size; same view/width coverage in English at default size.
- Choose task → start → return to dashboard → reload state → pause/resume. Active task selector locked; attempting to select another task preserves the active session.
- Absolute endAt retained; forced timer expiry logs exactly one session and keeps task status unchanged.
- Cinematic orbital animation tied to running state; subtle/off remove it; OS prefers-reduced-motion suppresses it.
- Existing timer/reset, generated audio AudioContext, game interaction and command palette search.
- Team single-use invitation, owner/member/viewer permissions, workspace isolation, stale revision conflict, UI login and Persian font.
- v0.10-created SQLite database opened byte-equivalent at the JSON record level by v0.11. New appearance settings and running timer survive full backend process stop/restart.
- Standalone file preview persists preferences and running timer across browser reload, with zero HTTP(S) requests during the tested flow.
- Empty workspace: 15 views × 2 languages = 30 additional render states without errors.
- Real rendered screenshots captured for review: Persian Command dashboard/mission/settings; English Studio dashboard and narrow mission.

## Limits
- Windows x64 EXE was cross-compiled, not executed on Windows. Edge app-mode, native reminders, audible output and Surface-specific performance remain unverified.
- This is not a GPU/CPU benchmark or an exhaustive accessibility/security audit.
- User aesthetic acceptance and long-session distraction still require real use; research references are not proof of this UI's usability.
- Google OAuth/live API calls were not tested; transport mocks only. Team functionality is the retained local preview, not production cloud collaboration.
- Translator/voice/new AI features are not implemented.
- Browser environment required headless-shell single-process mode. An initial release-test harness closed its only browser context and hit TargetClosedError; it was corrected to reuse an explicit context, then all release checks passed.

## Reproduce
1. Install Python requirements-test.txt, Chromium and Go >=1.22; Linux backend also needs SQLite development headers/library.
2. python3 build.py; python3 build_preview.py
3. go test -buildvcs=false ./...
4. go build -buildvcs=false -o /tmp/focusdesk-v011-test .
5. FOCUSDESK_TEST_BINARY=/tmp/focusdesk-v011-test FOCUSDESK_CHROMIUM=/path/to/chromium python3 test_v011.py
6. Add FOCUSDESK_PREVIOUS_BINARY=/path/to/v010-binary and run python3 test_release.py for upgrade/restart and standalone/empty-state checks.
7. python3 build_release.py --go /path/to/go

Optional FOCUSDESK_SCREENSHOTS sets the local screenshot directory. The test HTTP bridge still reads/writes a real temporary SQLite backend; it is not a mocked in-memory store.
