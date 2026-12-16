# Validation — FocusDesk 0.11

## Temporary GitHub Codespaces backend staging — 2026-12-14
- A GitHub Codespaces session on `main` (commit `166fc9e`) was used as a temporary public HTTPS backend. No provider account, token, database or secret was added to the repository.
- Runtime in the codespace: Go 1.27.3 and Python 3.14.2. `python3 build.py` built `app.html` and `team.html`; `go build -o /tmp/ownxp .` succeeded.
- The Go server bound to `127.0.0.1:8080`; Codespaces forwarded the port over HTTPS and the port was set to **Public**. Public `GET /healthz` returned `200 {"app":"OwnXP","ok":true}`; the full session page loaded with title `OwnXP` and the Quick Capture control.
- Live capture over the public HTTPS URL: a task with priority `P1` and a next action was saved as `source: 'Inbox'` (revision 1→2); capturing the same title again was blocked by duplicate prevention and created no record; after a full reload the task remained; `Done triage` changed its source to `Manual` (revision 2→3).
- Backend restart: the server process was stopped and restarted against the same `OWNXP_DATA`; revision 3 and the task were still present.
- Recovery drill: created recovery point id `1` at revision 3, mutated the task (revision 4), restored the point (revision 5) and verified the original title returned. The test task was then removed; final revision 6, task count 0.
- Codespaces caveat: the port proxy rewrites `Host` and `Origin` to `http://localhost:8080` while adding `X-Forwarded-*` headers. This staging instance therefore used `OWNXP_ALLOWED_HOSTS=localhost:8080,127.0.0.1:8080` and `OWNXP_ORIGIN=http://localhost:8080`. This is a temporary Codespaces-specific workaround, not the recommended production reverse-proxy configuration. The session key is a capability URL and was not committed.
- The codespace stops after idle time; the public URL and access key are intentionally not stored in this repository. This is temporary staging, not a durable deployment.
- Follow-up UI backup/restore drill in real Chromium against the same public HTTPS session URL: clicked `دانلود پشتیبان` and received `OwnXP-backup-2026-12-14.json` (498 bytes, empty workspace); created one disposable task through Quick Capture (revision 6→7); restored the exported JSON through the hidden `#importFile` input and its confirmation dialog; the UI showed `بکاپ بازیابی شد`, returned to the dashboard, and the backend ended at revision 8 with task count 0. No real workspace data was used.
- API guard checks from the authenticated session page: a wrong session key returned `404`; `PUT /api/state` without `X-FocusDesk: 1` returned `403`; `PUT /api/state` with the legacy header but an empty body returned `400 Invalid workspace`. This confirms the capability-URL and legacy-header guards are enforced over the public proxy.
- On 2026-12-16 the forwarded port no longer answered the public `/healthz` (consistent with the documented Codespaces idle-stop caveat). No repository change is required to restart it; this is not a durable deployment claim.

## Pages preview + issue #14 closure — 2026-12-14
- GitHub Pages was enabled with **Source: GitHub Actions**; `.github/workflows/pages.yml` (commit `c3e9d03`) is the deploy workflow.
- Artifact propagation was flaky for both `737e5a0` and `6e363b4`: `Preview site` alternately reported `Found 0 artifact(s)` and `Multiple artifacts named "github-pages" ... Artifact count is 2`. After deleting all stale `github-pages` artifacts before a re-run, `737e5a0` succeeded on attempt 3 and `6e363b4` succeeded on attempt 4. `Baseline checks` was green for both commits.
- Public preview is live at `https://mohsenabdolahix.github.io/OwnXP/`: HTTP `200 text/html`, 1,063,302 bytes, generated offline app (not the source tree).
- Real headless Chromium load of the public site: title `OwnXP`, Quick Capture control present (`#cc-enter` + `.fd-quick-capture`), zero console errors, no cross-origin network requests (only the document and inline `data:` fonts).
- Live Pages interaction: Quick Capture saved a task with priority `P1` and a next action as `source: 'Inbox'`; it survived a full reload; `Done triage` moved it to `source: 'Manual'`; the test task was then removed and the store returned to its prior 7 tasks.
- Issue #14 received the implementation/test evidence comment and was closed as completed; project automation moved it from Backlog to Done.
- This is static preview hosting only: capture/triage against the preview uses browser storage, not the Go/SQLite backend.
- Public backend attempt (not a deployment): Cloudflare Quick Tunnel 2026.12.0 created and registered a tunnel, but the public edge returned 1033/520 and reset the connection mid-response. On a second quick tunnel, public `GET /healthz` returned `200 {"app":"OwnXP","ok":true}`, while the 1,057,075-byte session root failed with 520.
- A free localhost.run SSH tunnel also exposed the real Go backend over HTTPS: public `/healthz` returned `200 {"app":"OwnXP","ok":true}` (26 bytes, 3.74 s), but the session root stalled at 14,752 of 1,057,075 bytes after 120 s under free-tier throttling, then the SSH session reset (`502 No tunnel here`). No full browser acceptance over a public backend was possible.
- Conclusion: static GitHub Pages is the only working free static host. The temporary Codespaces backend above did serve the real Go/SQLite app over public HTTPS for acceptance, but no durable public backend is claimed; Docker/reverse-proxy staging still needs a provider account and remains documented in `docs/DEPLOYMENT.md`.

## OwnXP deployment/release increment — 2026-12-06/07
- Static validation passed: `git diff --check`, Quick Capture/Inbox wiring checks, changed-file BOM/NUL and line-ending scan, and tracked private-data filename scan.
- GitHub Actions `Baseline checks` passed on `main`: #5 (`980f7c6`), #6 (`f1c8e93`), #7 (`5843b32`, docs-only), #8 (`907eb27`) and #9 (`b6fc4a7`) all green (`validate`, `windows-build`, `docker`). Earlier CI failures fixed: #3 (`f8738e0`) failed on `connected.go` int/int64 comparison (fixed by `b68508d`); #4 (`b68508d`) failed on Windows `cp1252` decode in build scripts (fixed by `980f7c6`).
- Local runs on 2026-12-07 used portable toolchains unpacked into a temp directory (not committed, not installed system-wide): Python 3.12.10 embeddable, Node.js v22.16.0, Go 1.27.4 (Windows archive SHA-256 verified against the published go.dev checksum). Actual results:
  - `python build.py` → `Built app.html and team.html with offline fonts` (regenerated locally).
  - `node test_ownxp_modes.cjs` → `PASS: mode default, persistence snapshot, priority/today recommendation, active timer unchanged, invalid input and failed-save rollback`.
  - `node test_ownxp_capture.cjs` → `PASS: capture normalization, open-task duplicate prevention and completed-task re-capture`.
  - `PYTHONIOENCODING=utf-8 python test_migration_contract.py` → `PASS: Schema 1→2 snapshot, forward-only restore revision, before-restore safety point and rollback contract`.
  - `go test ./...` → `ok focusdesk 1.151s`.
  - `go build .` → succeeded (13.4 MB Windows amd64 executable).
  - `python build_release.py --go <go>` → produced `OwnXP-v0.12-source.zip` (~745 KB) and `OwnXP-v0.12-Windows-x64.zip` (~8.2 MB); the Windows ZIP contains `OwnXP.exe`, `OwnXP-MVP-01-preview.html`, `Start-OwnXP.cmd`, `Start-FocusDesk.cmd`, `Start-Team.cmd`, READMEs, `FONT-NOTICES.txt`, `CHANGELOG.md`, `TEST-REPORT.md`.
- Live HTTP smoke of the packaged Windows executable (`OwnXP.exe` extracted from the release ZIP, run on `127.0.0.1:48766` with an isolated `OWNXP_DATA`): `/healthz` → `200 {"app":"OwnXP","ok":true}`; session root → `200 text/html` (1,057,075-byte `app.html`); `/<session>/api/state` → `200` with valid state JSON.
- Real headless-browser acceptance on 2026-12-07 (Chromium 131 via Playwright) against the packaged `OwnXP.exe` and the standalone preview — **16/16 checks passed**:
  - app boots and renders the quick-capture control; bundled offline font (`FDVazirmatn`) is available via `document.fonts`;
  - Quick Capture adds an Inbox task (count = ۱) with project/priority/next-action fields;
  - re-capturing the same title (after whitespace/case normalization) is blocked by open-task duplicate prevention (modal stays open, count unchanged);
  - the captured task survives a full page reload (SQLite backend persistence);
  - `Done triage` removes the item from Inbox (count = ۰), keeps it as a task, and moves its source from `Inbox` to `Manual`;
  - Persian and English bundles both render (English via `#en`, Persian default);
  - zero uncaught page errors and zero external network requests in the served app;
  - standalone `deliverables/OwnXP-MVP-01-preview.html` renders offline with zero HTTP requests and no page errors.
- A disposable Node/Chromium-independent backend restart harness also passed **3/3 checks** on 2026-12-07: the binary built from the earlier repository baseline opened the same isolated SQLite payload as the current packaged binary; the recovery API reported Schema 2; and appearance settings plus an absolute running timer survived stop/start. The separate migration contract test covers the Schema 1 → 2 `pre-migration-v2` recovery-point case.
- Standalone preview module sweep passed **32/32 view/language checks** on 2026-12-07: 16 views × Persian/English, with no uncaught page errors and no HTTP requests.
- Not run locally: Docker Compose validation / image build / container `/healthz` smoke (Docker unavailable); the repository's Python `test_release.py` harness (Python `requests`/Playwright bindings were not installed). Equivalent isolated Node backend restart and Playwright browser checks passed as recorded above.
- Still unperformed: interactive Windows Edge app-mode, native reminder delivery and audible output, plus import/export/rollback clicks in the packaged Windows app with a real user. Browser-driven import/export/restore clicks were covered on the temporary HTTPS staging instance as recorded above. Durable/reverse-proxy HTTPS staging and real-domain deployment remain open. Issue #13 stays open for real Windows offline release testing.
- No real database, workspace data, secret, token, or generated HTML artifact was added to the worktree; generated `app.html`/`team.html` and `deliverables/` are git-ignored.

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
