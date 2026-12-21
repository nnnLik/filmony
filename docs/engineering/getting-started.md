# Быстрый старт для разработчиков

Практическое руководство: как поднять Filmony локально, прогнать миграции и тесты, задеплоить в прод. О продукте и CI-бейджах — в корневом [README](../../README.md).

## Стек (кратко)

| Слой | Технологии |
|------|------------|
| Frontend | React 19, TypeScript, Vite, Tailwind 4, [@telegram-apps/sdk](https://docs.telegram-mini-apps.com/) — `apps/frontend/` |
| Backend | Go 1.26, chi, pgx, sqlc — `apps/backend-go/` |
| Данные | PostgreSQL, Redis (в деве — **homelab-infra**, см. `vars/.env.development`) |
| Локальная инфра | `docker-compose.yml` → RustFS, Go `backend`, Go `worker` |

**Filmony** — Telegram Mini App для оценки фильмов. API и worker на Go; авторизация через Telegram initData / JWT.

## Структура репозитория

```
apps/backend-go/   apps/frontend/   docs/   vars/
infra/compose/     infra/scripts/
docker-compose.yml   Makefile
```

Карта каталогов — [`project-structure-and-style.md`](project-structure-and-style.md).

## Предварительные требования

- **Docker** и **Docker Compose**
- **homelab-infra** — PostgreSQL, Redis, Caddy (`make dev-up` в том репозитории), сеть **`homelab-infra-network`**
- **`/etc/hosts`**: `filmony-api.localhost`, `filmony.localhost` → `127.0.0.1`
- **Node.js** — для фронта (`cd apps/frontend && npm install`)
- **Go** (опционально) — локальный `go test` / `go build` в `apps/backend-go`

## Локальная разработка (Docker)

### Порядок запуска

1. Поднять **homelab-infra**.
2. Настроить [`vars/.env.development`](../../vars/.env.development) (Postgres/Redis, `VITE_API_ORIGIN`, RustFS).
3. Из корня:

```bash
make start
make migrate
```

### Порты и URL

| Сервис | Адрес |
|--------|--------|
| API (прямой) | http://127.0.0.1:8888 |
| API через Caddy (dev) | http://filmony-api.localhost:5080/ |
| Postgres с хоста | 127.0.0.1:**15432** |
| RustFS | http://127.0.0.1:7900 |

### Архитектура dev-стека

```
Telegram Mini App (React) ──► Go API (backend)
                                    │
              homelab Postgres ◄────┴────► RustFS
                                    │
                         homelab Redis ◄┘
                                    ▲
                              worker (Asynq)
```

### Стикеры реакций в RustFS

```bash
make sync-reactions-rustfs
make sync-reactions-rustfs WITH_DB=1
```

## Фронтенд

```bash
cd apps/frontend && npm run dev
```

Vite: порт **5176**. Перед PR: `npm run lint && npm run build`.

## Миграции и тесты

### SQL-миграции (goose)

```bash
make migrate
make make-migration msg=short_description
```

Файлы: `apps/backend-go/db/migrations/`. Baseline: `apps/backend-go/db/schema.sql`. Применение: `filmony-cli migrate up` в контейнере `backend`.

### Тесты и качество бэкенда

```bash
make backend-test
make backend-test-integration
make backend-test-one target=./tests/integration/post_auth_telegram_test.go
make backend-lint
make backend-format
```

Дерево тестов: `apps/backend-go/tests/unit/` и `apps/backend-go/tests/integration/`.

### Pre-commit

`make pre-commit-install` — git hooks: gofmt, golangci-lint, **backend-go test unit** + **integration** (commit), **backend-go test all** (push), eslint/vitest, govulncheck, advisory npm audit. Те же три режима вручную:

```bash
make backend-test-unit
make backend-test-integration
make backend-test
```

Перед integration: `make dev-infra-up` (скрипт вызывается и сам из `make backend-test-integration`).

### Фикстуры

```bash
make fixtures-load
```

Нужен **homelab-postgres**; порядок — `infra/scripts/load-fixtures.sh`.

## Makefile (частое)

| Цель | Назначение |
|------|------------|
| `make start` | build + up |
| `make migrate` | goose up |
| `make make-migration msg=…` | новый SQL-файл миграции |
| `make backend-test` | Go tests (Docker tool profile) |
| `make logs` / `make worker-logs` | API / worker |
| `make prod-up` | прод: pull + up + migrate |

Legacy Python one-off скрипты (сиды, backfill) — через `infra/scripts/python-ops.sh`, только если скрипт ещё не портирован в `filmony-cli`.

## Продакшен

Образы **filmony-api** / **filmony-worker** в GHCR. На сервере: compose + `vars/.env.production`. Деплой: **Actions → Deploy**. Cron: [`prod-cron-filmony.md`](prod-cron-filmony.md). Cutover с Python: [`go-cutover-runbook.md`](go-cutover-runbook.md).

## Дальнейшее чтение

| Документ | Содержание |
|----------|------------|
| [README](../../README.md) | продукт, бейджи |
| [`.cursor/tech.md`](../../.cursor/tech.md) | архитектура, команды |
| [`project-structure-and-style.md`](project-structure-and-style.md) | слои Go, фронт |
| [`apps/backend-go/README.md`](../../apps/backend-go/README.md) | бинарники, sqlc |
| [`docs/features/`](../features/) | outcome по фичам |
