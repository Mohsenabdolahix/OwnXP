# OwnXP backup and restore

OwnXP stores the single workspace in SQLite under `/data`. Backups contain private workspace data and must stay outside the repository, image build context and public web root.

## Create a Docker volume archive

Stop the service before copying SQLite files so the database and any journal files are consistent:

```sh
mkdir -p backups
docker compose -f compose.yaml -f compose.production.yaml stop ownxp
volume=$(docker volume ls --filter label=com.docker.compose.volume=ownxp_data --format '{{.Name}}' | head -n1)
test -n "$volume"
stamp=$(date -u +%Y%m%dT%H%M%SZ)
docker run --rm \
  -v "$volume:/data:ro" \
  -v "$PWD/backups:/backup" \
  alpine \
  tar czf "/backup/ownxp-$stamp.tgz" -C / data
docker compose -f compose.yaml -f compose.production.yaml start ownxp
```

If the lookup returns no volume, inspect `docker volume ls` and set `volume` to the existing Compose volume name; do not create a replacement volume for backup. On PowerShell, replace the `mkdir`, `volume` and `stamp` lines with:

```powershell
New-Item -ItemType Directory -Force backups
$volume = docker volume ls --filter "label=com.docker.compose.volume=ownxp_data" --format "{{.Name}}" | Select-Object -First 1
if (-not $volume) { throw "OwnXP Compose volume was not found" }
$stamp = (Get-Date).ToUniversalTime().ToString("yyyyMMddTHHmmssZ")
docker run --rm -v "${volume}:/data:ro" -v "${PWD}/backups:/backup" alpine tar czf "/backup/ownxp-$stamp.tgz" -C / data
```

Keep multiple dated archives and copy at least one encrypted archive to storage separate from the host. Do not put an archive under `data/`, `backups/` in the repository, or the reverse-proxy document root.

## Restore drill

Always test an archive in a disposable volume before replacing the active workspace:

```sh
docker volume create ownxp_restore_test
docker run --rm \
  -v ownxp_restore_test:/data \
  -v "$PWD/backups:/backup:ro" \
  alpine \
  tar xzf /backup/ownxp-YYYYMMDDTHHMMSSZ.tgz -C /
docker run --rm -v ownxp_restore_test:/data alpine \
  sh -c 'test -s /data/workspace.sqlite && ls -l /data'
docker volume rm ownxp_restore_test
```

For a real restore, stop OwnXP, preserve the current volume as an untouched rollback copy, extract the selected archive into a replacement volume, start the service with that volume, and verify the session URL, workspace content, revision and recovery points. Remove the rollback copy only after acceptance.

## Recovery checklist

- Confirm the archive timestamp and source host.
- Confirm the archive is readable before deleting or replacing anything.
- Restore only into a stopped service.
- Verify `/healthz`, login/session access, expected workspace data and a new local recovery point.
- Record the result of the restore drill and retain the previous volume until verification completes.
