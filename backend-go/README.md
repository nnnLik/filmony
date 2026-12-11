# backend-go

Нативная пересборка Filmony API на Go: **те же HTTP-контракты и те же чтения/записи в Postgres**, что у Python. Трафик на Go **не переключаем** — приложение развиваем параллельно для сверки (diff ответов, контрактные тесты).

Дизайн: [docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md](../docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md)

**Прокси на Python нет** — каждый эндпоинт переносится через порт соответствующего `services/*` и SQL (sqlc + pgx).

## Binaries

| Command | Role |
|---------|------|
| `cmd/filmony-api` | HTTP API (chi) |
| `cmd/filmony-worker` | Asynq (Redis) |
| `cmd/filmony-cli` | Cron / batch ops |

## GET migration status

См. [.cursor/active/backend-go-init/get-endpoints-inventory.md](../.cursor/active/backend-go-init/get-endpoints-inventory.md).

Перенесённые GET (нативно): `/api/hello`, `/api/me`, `/api/me/streak`, `/api/me/developer-mode`, `/api/me/feature-flags`, `/api/reactions/catalog`, `/api/reactions/actors`, `/health*`, `/`.

Остальные GET пока **501** `not implemented` до портирования логики.

## Local run

```bash
cd backend-go
go build ./...
go run ./cmd/filmony-api
```

Те же `vars/.env.development*` / `DATABASE_URL`, `AUTH_JWT_SECRET`, флаги year recap, `REACTION_MEDIA_*`, `RUSTFS_*`, что у Python.

## Docker

```bash
make backend-go-up
```

## Database

- `db/schema.sql` — снимок схемы Postgres (freeze baseline)
- `db/queries/` — sqlc
- `db/migrations/` — goose после freeze