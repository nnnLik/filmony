# backend-go

Каноничный **HTTP API**, **фоновый worker** и **CLI** Filmony на Go. Те же JSON-контракты и Postgres-схема, что у исторического Python/FastAPI стека; прод переведён на этот код (декабрь 2026).

Дизайн миграции: [docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md](../../docs/superpowers/specs/2026-12-11-backend-go-rewrite-design.md)
Маршруты и проверки: [docs/engineering/backend-go-api-parity.md](../../docs/engineering/backend-go-api-parity.md)

## Binaries

| Command | Role |
|---------|------|
| `cmd/filmony-api` | HTTP API (chi) |
| `cmd/filmony-worker` | Asynq jobs (Redis) |
| `cmd/filmony-cli` | Migrations (`migrate up`), batch/cron ops |

## Layout

```
cmd/                    # entrypoints
internal/               # domain packages (cards, feed, auth, …)
internal/transport/http/ # handlers, routing
db/schema.sql           # frozen baseline snapshot
db/migrations/          # goose SQL after baseline
db/queries/             # sqlc
tests/unit/             # pure logic, no Postgres
tests/integration/      # HTTP + DB
```

## Local run

**Docker (рекомендуется):** из корня репозитория `make start`, `make migrate`.

**С хоста** (нужны `DATABASE_URL`, секреты из `vars/.env.development*`):

```bash
cd apps/backend-go
go build ./...
go run ./cmd/filmony-api
```

## Database

- Новые DDL — только `db/migrations/*.sql` (goose); не дублировать старый Alembic.
- `make migrate` / `filmony-cli migrate up` в контейнере `backend`.
- sqlc: `make backend-go-sqlc` из корня репо.

## Tests & lint

```bash
make backend-test
make backend-lint
make backend-test-one target=./tests/integration/...
```

См. [`.cursor/tech.md`](../../.cursor/tech.md) и [`.cursor/rules/backend-go-standards.mdc`](../../.cursor/rules/backend-go-standards.mdc).
