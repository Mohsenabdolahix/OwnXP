# Baseline audit — 2026-12-05

## Evidence and scope
- Recovered FocusDesk-v0.12-source.zip (2026-11-29, 1,792,031 bytes, 64 files); SHA256 `c7e440ddb007de49f2011eeb3dd10fd1a0cb96b2d5abc0bbe977aa399f00c8eb`.
- Read archive architecture, changelog, test report and file inventory; recovered prior Persian roadmap.
- Executed `python3 test_migration_contract.py`: PASS (Schema 1→2 snapshot, forward-only restore revision, before-restore point, rollback contract). Full UI and Windows tests not rerun. Historical test report is not current execution evidence.
- Library entries: FocusDesk-v0.12-Windows-x64.zip, OwnXP-Phase-01.zip (2026-12-03, 610146 bytes), OwnXP-v0.12-brand.1-preview.html. Newer Phase-01 package raw access failed; do not infer its implementation or merge blindly.
- Connected GitHub owner Mohsenabdolahix returned DECATE, In-Store, crmgo-db-test; no visible OwnXP repo. No repo or code changed.

## Technical baseline
Go loopback service, SQLite schema 2 / workspace payload version 1, Windows system SQLite and Linux cgo, separate local team listener/database. Recovery points and optimistic revision checks; pre-migration and before-restore snapshots. UI uses app-fa.js and app-en.js, personalization.js/css, cinematic.js/css, app.template.html, team.template.html. Build.py generates embedded HTML; do not patch generated HTML or historical standalone assets expecting durable runtime changes. Preview is a separate localStorage environment, not desktop data.

## Governance recommendation
Keep v0.12 as recovered baseline, not claim newest release. Reconcile Phase-01 with file-level diff and verify changes in authoritative sources. Preserve prior source, data and design direction. Private OwnXP GitHub repo proposed; no publication until source reconciliation and secret/data review. B2C-first overrides team-first roadmap emphasis, not reliability or data safety. DECATE sync and browser extension are exploration items, not approved MVP scope. Do not mix corporate/customer data into consumer repo.

## Exit gate
Obtain Phase-01 ZIP, compare against v0.12, identify source vs preview changes, verify reproducible build and migrations, record source hash/commit and manual Windows checks. Then approve baseline and import into private repo with safe exclusions. Do not commit actual user data, tokens, credentials or runtime backups.
