# backend-go init scaffold

Initial Go backend layout for the Filmony rewrite. Product behavior is unchanged until cutover; Python `backend/` remains authoritative.

## Layout

- `cmd/filmony-api` — HTTP (chi)
- `cmd/filmony-worker` — Asynq on Redis
- `cmd/filmony-cli` — cron / batch entrypoint
- `internal/platform` — config, slog, pgx pool, redis/s3 stubs
- `db/` — schema snapshot (placeholder), sqlc queries, goose migrations after freeze

Design reference: `docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md`.

## Local commands

```bash
make backend-go-build
make backend-go-run-api   # :8080, map 8889 in compose overlay
make backend-go-up        # requires filmony-network from main compose
```

Health: `GET /health`, readiness: `GET /api/v1/ready`.

## Compose

```bash
docker compose -f docker-compose.yml -f docker-compose.go.yml --profile go up -d
```

Services: `filmony-api-go` (port 8889), `filmony-worker-go`. Shares `filmony-network` and `homelab-infra-network` with the Python stack.