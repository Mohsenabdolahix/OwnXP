# Architecture — 0.12

Go serves a single-workspace personal app with SQLite snapshots and revision checks. It binds to loopback by default; an explicit public bind is available for a single-user self-hosted deployment only with a configured Host/origin, persistent URL-safe session key and HTTPS origin. Windows uses system winsqlite3.dll. Linux uses libsqlite3 via cgo. Separate team listener/database and existing role/conflict behavior remain unchanged.

## Schema and recovery
- `meta.schema_version` is authoritative for database structure; current schema is 2. `PRAGMA user_version` mirrors it after migration.
- An unversioned legacy database is treated as Schema 1. Migration runs in `BEGIN IMMEDIATE` and leaves the prior database unchanged on failure.
- Schema 2 adds `recovery_points`. Existing workspace payload is copied to `pre-migration-v2` before the schema marker advances.
- Manual recovery points and automatic `before-restore` points contain the complete local workspace payload. They are private local data and are limited to 20 records.
- Restore requires the caller's current revision, preserves the pre-restore state, increments revision and retains the normal 30-entry history.
- Workspace JSON remains version 1 in this increment. Database schema version and payload version are intentionally independent.

## Authoritative UI inputs
- app-fa.js and app-en.js: existing independent language cores.
- ownxp-capture.js: shared, pure quick-capture normalization and duplicate checks; captured tasks use the legacy task payload with the `Inbox` source tag and are triaged without a schema migration.
- personalization.js/css: shared preferences, fonts, nav and settings.
- cinematic.js/css: shared Command dashboard and mission view; delegates all timer/task operations to the existing core.
- app.template.html, team.template.html, fonts/, seed.json.
- build.py injects shared capture, personalization and cinematic layers before init in both language scripts and composes CSS/fonts/seed into app.html. app.html and team.html are generated assets, embedded by Go.
- Historical standalone assistant/focus/knowledge/connected/aurora assets are not build inputs; their operative copies are in the language cores/template. Do not edit those legacy standalone files expecting a runtime change.

Appearance adds effects = off | subtle | cinematic and theme = command. Unknown appearance fields are preserved when changing preferences. Existing theme/font/size selections are respected. New workspaces use Command, Vazirmatn 16px. reduceMotion overrides effects; OS reduced-motion also suppresses animation.

The existing 350ms timer refresh updates the numeric clock and SVG progress. No new polling loop. Animation runs only during an active session in cinematic mode; hidden document state disables motion. Timer authority remains endAt, with existing explicit session finalization. Navigation and restarting the backend do not reset it.

build_preview.py builds a standalone localStorage app from the generated HTML, replacing server operations with explicit preview behavior. Its v011 key is separate from desktop data and v010 preview. demo.json is fictional; never used to initialize desktop SQLite.
