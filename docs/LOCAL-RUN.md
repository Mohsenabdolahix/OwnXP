# Local run

## Windows executable

After a successful GitHub Actions run, download the `OwnXP-windows-x64` artifact, extract the outer GitHub archive, then extract `OwnXP-v0.12-Windows-x64.zip` and run `Start-OwnXP.cmd`.

The workspace database is stored in the `data` directory next to the executable.

## Docker on the local machine

```sh
docker compose up --build
```

Then open:

```text
http://localhost:8080/change-me-to-a-long-random-secret/
```

Change `OWNXP_SESSION_KEY` in `compose.yaml` before using it outside the local machine.
