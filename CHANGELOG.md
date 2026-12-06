# Changelog

## Unreleased — 2026-12-06
- Added provider-neutral Docker and Compose deployment files with persistent `/data` storage.
- Added explicit public-binding configuration, Host/origin checks, security headers, server timeouts and `/healthz`.
- Added Docker health monitoring for `/healthz` and CI validation for Compose overlays, source packaging and container smoke routes.
- Added a Docker volume backup/restore runbook with a disposable restore drill.
- Windows release verification now requires `OwnXP.exe` and all three supported launchers in the ZIP.
- Updated packaged Persian/English instructions to use `OwnXP.exe` and the generated `OwnXP-MVP-01-preview.html` name while retaining legacy shortcut identifiers.
- Windows release artifacts now include the generated offline preview alongside the executable and launchers.
- The Windows Actions artifact now contains the versioned distributable ZIP instead of a loose executable set.
- Added bilingual keyboard-accessible Quick Capture with local Inbox tagging, triage fields, an Inbox review view and open-task duplicate prevention.
- Source packaging now rejects private data, generated workspace assets and non-example environment files.
- Preserved legacy FocusDesk environment aliases, `X-FocusDesk` request headers and storage/API identifiers while updating visible OwnXP branding.
- Local verification is limited to static checks in the current environment; Python, Node.js, Go, Docker, Windows runtime and browser execution remain unavailable or unperformed.

## 0.12 release candidate — 2026-11-29
- Added explicit SQLite schema metadata and a transactional Schema 1 → 2 migration.
- Legacy databases receive an automatic `pre-migration-v2` recovery point before metadata advances.
- Added Recovery Center: create local recovery points, list the latest 20, and restore with optimistic revision checks.
- Restore always captures the current workspace as `before-restore`, advances revision, and keeps existing history retention.
- Added content-safe recovery APIs and a standard-library SQLite migration contract test.
- Workspace JSON remains version 1; no task/project/note fields are rewritten in this increment.
- Built and tested with Go 1.27.4 on Linux; Windows amd64 package cross-compiled. Windows runtime behavior remains a separate manual gate.

## 0.11.1 candidate — 2026-11-28
- Added a local App Health center in Settings for bundled-font loading, workspace schema, storage/revision and backend checks.
- Reminder delivery is explicitly marked as requiring a manual desktop test; the health check never triggers a notification.
- Technical health export contains only version, mode, revision, aggregate record counts and check results—not task or note content.
- Test runner can validate a newly built `app.html` against the real SQLite backend via `FOCUSDESK_APP_HTML`, avoiding false success from an older embedded UI.
- No database schema or user-record changes.

## 0.11 — 2026-11-28
- Original Command atmosphere with orbital timer, project rails, today's plan and next-action list.
- Reworked mission view linking real tasks, persisted timer and existing soundscapes; explicit return-to-overview action.
- Four themes; three independent effect levels; OS/app reduced-motion support; hidden-tab animation suppression.
- Default 16px Vazirmatn for fresh preferences; existing choices retained.
- Preserve unknown appearance fields when changing settings.
- Empty desktop seed; separately labeled fictional demo preview. No database schema changes.
- Build and documentation consolidated; new integration, restart/upgrade and standalone checks.

## 0.10 — baseline retained
Offline Vazirmatn, curated font pairs, Orbit/Midnight/Studio, saved appearance, reproducible shared assets. Its previous design/research report is historical.
