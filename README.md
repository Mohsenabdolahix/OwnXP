# OwnXP

Local-first personal productivity, focus and growth workspace with Persian/English UI.

## Status

OwnXP is an MVP/development baseline built on the FocusDesk v0.12 lineage. It is suitable for local or single-workspace self-hosting; it is **not yet a multi-user SaaS**.

The current baseline includes:

- Go + SQLite local workspace storage
- Standard / Beast / Zen experience modes
- Keyboard-accessible Quick Capture with local Inbox triage
- Revision conflict checks and local recovery points
- Offline-capable FA/EN UI with RTL/LTR support
- Optional legacy Team and Google integration previews

## Build and verify

Requirements: Python 3, Go 1.22+, Node.js, and a SQLite-compatible platform.

```sh
python3 build.py
node test_ownxp_modes.cjs
node test_ownxp_capture.cjs
python3 test_migration_contract.py
go test ./...
go build .
```

`app.html` and `team.html` are generated artifacts. Build them before Go commands.

## Local Windows build

```powershell
python build.py
go build -o OwnXP.exe .
.\OwnXP.exe
```

GitHub Actions also produces an `OwnXP-windows-x64` artifact after a successful push.

## Docker / host deployment

The application supports:

- `PORT` — listen port (for example `8080`)
- `OWNXP_ADDR` — explicit listen address (for example `:8080` or `127.0.0.1:8080`)
- `OWNXP_DATA` — persistent SQLite data directory
- `OWNXP_ALLOWED_HOSTS` — allowed Host values
- `OWNXP_ORIGIN` — expected browser origin for mutating API requests
- `OWNXP_SESSION_KEY` — private URL access key (minimum 16 characters)
- `OWNXP_ALLOW_PUBLIC=1` — explicit opt-in for non-loopback binding
- `OWNXP_NO_BROWSER=1` — disable desktop browser launch

Non-loopback deployment requires an explicit Host/origin configuration and an `https://` origin. HTTP is reserved for localhost-only development.

Build and run locally:

```sh
docker compose up --build -d
```

For a real domain, copy `.env.example` to `.env`, set real values, and use `compose.production.yaml`; terminate HTTPS at Nginx/Caddy/Traefik and proxy to the container. See [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

Before hosting real workspace data, follow [docs/BACKUP-RESTORE.md](docs/BACKUP-RESTORE.md) and complete a disposable restore drill.

## Important hosting limitation

One OwnXP process currently owns one SQLite workspace. Before offering public accounts to multiple users, the project needs authentication, per-user tenant isolation, rate limiting, backup policy, and a production security review.

## Project management

- [Issues](https://github.com/Mohsenabdolahix/OwnXP/issues)
- [Milestones](https://github.com/Mohsenabdolahix/OwnXP/milestones)
- [Project context](docs/PROJECT-CONTEXT.md)
- [Deployment guide](docs/DEPLOYMENT.md)
