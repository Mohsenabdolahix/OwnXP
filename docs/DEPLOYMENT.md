# OwnXP deployment

## Current architecture

OwnXP is currently a **single-workspace, single-process** application:

- Go HTTP server
- embedded HTML/CSS/JavaScript
- one SQLite database
- session access through a private URL key

This is appropriate for personal use or a private single-tenant deployment. It is not the final architecture for a public multi-user SaaS.

## Docker

```sh
docker build -t ownxp .
docker run -d --name ownxp \
  -p 127.0.0.1:8080:8080 \
  -e PORT=8080 \
  -e OWNXP_DATA=/data \
  -e OWNXP_NO_BROWSER=1 \
  -e OWNXP_ALLOW_PUBLIC=1 \
  -e OWNXP_ALLOWED_HOSTS=app.example.com \
  -e OWNXP_ORIGIN=https://app.example.com \
  -e OWNXP_SESSION_KEY=replace-with-a-long-random-secret \
  -v ownxp_data:/data \
  --restart unless-stopped \
  ownxp
```

Set a real random `OWNXP_SESSION_KEY`; never use the example value.

For Compose staging, copy `.env.example` to `.env`, replace every placeholder, then run:

```sh
docker compose -f compose.yaml -f compose.production.yaml up --build -d
```

The production override requires the public Host, exact HTTPS origin and session key through environment variables.

See [BACKUP-RESTORE.md](BACKUP-RESTORE.md) before using a persistent deployment. Backups are private workspace data and must be tested before a live restore.

## Reverse proxy

Point the domain to the host and proxy HTTPS traffic to `127.0.0.1:8080`. Keep the Docker port publication bound to host loopback so the container is not directly reachable from the internet.

Required settings:

- TLS/HTTPS at the reverse proxy
- `OWNXP_ALLOWED_HOSTS` set to the real host
- `OWNXP_ORIGIN` set to the exact public origin, including `https://`
- persistent volume mounted at `/data`
- Docker health check monitors `/healthz`

The app rejects a non-HTTPS origin when `OWNXP_ALLOWED_HOSTS` contains a public host. HTTP is accepted only for localhost-only development configurations. The app must not be exposed directly to the public internet without HTTPS and the host/origin settings.

## Reverse proxy examples

Use one of these provider-neutral configurations after DNS and TLS are configured:

### Caddy

```caddyfile
app.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

### Nginx

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-Proto https;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
}
```

Keep certificate issuance, renewal and the `server_name`/domain block in the provider's configuration.

## Before public multi-user launch

The following are still required:

1. User authentication and session management
2. Per-user workspace isolation
3. CSRF/auth hardening independent of a URL key
4. Rate limiting and abuse protection
5. External backups and restore drills
6. Monitoring, error reporting, privacy policy and terms
7. Browser, Windows and migration acceptance testing
