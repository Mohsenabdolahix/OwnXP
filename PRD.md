# FocusDesk 0.11 — Command workspace

Personal offline workspace, with optional separate team and Google integration previews.

Delivered scope: dashboard → chosen task → focus session → dashboard, using existing task and absolute-time timer state. Original orbital SVG, project trajectories, actual planned items, next actions and logged focus statistics. Four themes including Command; font pairs, text size, density, reduced motion and independent visual intensity.

Acceptance verified: both language bundles; real custom Persian font; task selection cannot change an active session; overview navigation leaves timer running; exactly-once log; preferences persist; prior task records remain unchanged; blank workspace works. See TEST-REPORT.md for limits.

Out of scope: translator, voice/AI integration, production team auth/sync, native Windows WebView. No fabricated AI activity or telemetry. Existing Focus Hub, knowledge, Kanban and other modules remain available.

0.11.1 candidate adds an App Health section to Settings. It validates the selected bundled font, backup/domain structure, local storage/revision and backend readability. It exports a content-free technical report. Desktop reminder delivery is not inferred from service presence and still requires an explicit user-triggered notification test.

## 0.12 Recovery foundation

Settings includes a desktop-only Recovery Center. The user can create a local recovery point, see its date/schema/revision, and restore it after an explicit confirmation. Restore first creates a `before-restore` point, so it is recoverable. The newest 20 points are retained. JSON export remains necessary for disk failure or device migration because recovery points live in the same SQLite file.

Acceptance target: legacy unversioned DB migrates transactionally to Schema 2; payload bytes are preserved; a pre-migration point exists; stale restore is rejected; successful restore increments revision and preserves the replaced state. No automatic restore and no cloud upload.

Fresh desktop starts empty. Preview uses explicitly fictional data. Existing databases are loaded unchanged; importing a backup remains an explicit user action.
