# syntax=docker/dockerfile:1
FROM golang:1.22-bookworm AS build
WORKDIR /src
RUN apt-get update && apt-get install -y --no-install-recommends python3 nodejs ca-certificates gcc libc6-dev libsqlite3-dev && rm -rf /var/lib/apt/lists/*
COPY go.mod ./
COPY . .
RUN python3 build.py
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /out/ownxp .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl tzdata libsqlite3-0 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/ownxp /app/ownxp
RUN useradd --system --uid 10001 ownxp && mkdir -p /data && chown -R ownxp:ownxp /app /data
USER ownxp
ENV PORT=8080
ENV OWNXP_ADDR=:8080
ENV OWNXP_DATA=/data
ENV OWNXP_NO_BROWSER=1
EXPOSE 8080
VOLUME ["/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD curl --fail --silent http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["/app/ownxp"]
