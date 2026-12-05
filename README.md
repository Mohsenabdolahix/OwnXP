# OwnXP
Local-first personal productivity, focus and growth workspace. Private development repository.

## Current baseline
FocusDesk v0.12 Go + SQLite source, with OwnXP MVP-01 mode patch (Standard / Beast / Zen). The separate Phase-01 brand preview was recovered: its visible rebrand is still to be reconciled in authoritative source. No real user data is included. Existing identifiers remain compatible. Not a production release.

## Build / check
Requirements: Python 3, Go 1.22+, Node.js, SQLite-compatible platform (Windows/Linux).
```sh
python3 build.py
go test ./...
node test_ownxp_modes.cjs
python3 test_migration_contract.py
go build .
```
Generated app.html and team.html aren't tracked; build them first. See docs/MVP-01.md for mode acceptance and prior test evidence. [Initial CI run](https://github.com/Mohsenabdolahix/OwnXP/actions/runs/47579236680) passed asset generation, mode and migration contract checks, Go tests and build at commit `642daff`. Browser and Windows verification remain open.

## Project management
- [OwnXP — MVP Delivery](https://github.com/users/Mohsenabdolahix/projects/1/views/1): private Kanban, priorities and roadmap.
- [Issues](https://github.com/Mohsenabdolahix/OwnXP/issues): canonical backlog.
- [Milestones](https://github.com/Mohsenabdolahix/OwnXP/milestones): delivery roadmap.
- [Project context](docs/PROJECT-CONTEXT.md): decisions, scope and handoff.
- Historical context is preserved under docs/history; its old status is not current.
