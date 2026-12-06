OwnXP 0.12 — Command workspace with safe recovery

Export a JSON backup and completely stop the previous desktop service before upgrading. Extract to a NEW folder. Run Start-OwnXP.cmd (or the retained Start-FocusDesk.cmd shortcut), then restore your backup in settings. Alternatively copy the entire previous data directory next to the new EXE only after fully stopping the previous process. Retain the original. Do not run both versions simultaneously.

Fresh desktop workspaces are empty. Existing databases are migrated transactionally and their workspace payload remains compatible. Existing appearance choices are kept; select Command in Personalize & settings to use the new cyan theme. New workspaces default to Command/Vazirmatn 16px. Choose Cinematic, Subtle or Light effects independently of the theme. App and OS reduced motion are respected.

Use Quick Capture in the top bar or Ctrl/Cmd+Shift+A to record an action immediately; it stays in Inbox until project, priority, next action and planned date are triaged. Dashboard → choose task → start/pause session → return to overview. Navigation does not stop the timer. Session completion is explicit and does not automatically complete a task. Focus hub still provides duration controls, local audio, games and history. Team preview is unchanged and separate. Translator/voice/AI are not implemented in this release.

The `OwnXP-MVP-01-preview.html` preview contains fictional sample data and separate browser-local storage. It is not connected to the desktop database; Recovery Center, native reminders, Google connections and team access require their desktop/backend services. Export a backup to retain preview edits.

Build: Python 3, Go >=1.22 and Node.js. Run python3 build.py, node test_ownxp_modes.cjs, node test_ownxp_capture.cjs, python3 test_migration_contract.py, go test -buildvcs=false ./..., then python3 build_release.py. Linux tests require libsqlite3 development files, requests, playwright and Chromium. Tests accept FOCUSDESK_TEST_BINARY and FOCUSDESK_CHROMIUM; release checks also need FOCUSDESK_PREVIOUS_BINARY.

Windows x64 is cross-compiled; Windows runtime, native dialogs, audible audio and Surface performance were not tested here. See TEST-REPORT.md for exact scope.
