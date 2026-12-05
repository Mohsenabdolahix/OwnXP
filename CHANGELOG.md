# Changelog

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
