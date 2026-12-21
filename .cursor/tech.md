# Техническая документация (кратко)

## 1. Проект
Сервис для оценки фильмов с двойной системой оценок (оценка 1–10 + теги контекста) и рекомендациями на основе «двойников». Работает через Telegram Mini App.

## 2. Архитектура

### 2.1. Локальная разработка (`docker-compose.yml` + homelab-infra)

**homelab-infra** (`make dev-up`): PostgreSQL, Redis, Caddy (сеть **`homelab-infra-network`**). Этот репозиторий: **RustFS**, **backend** (Go `filmony-api`), **worker** (Go `filmony-worker`, Asynq) — сеть **`filmony-network`**, плюс **`homelab-infra-network`** для БД, Redis и Caddy.

```
Telegram Mini App (React) ──► Go API (filmony-backend)
                                    │
              homelab Postgres ◄────┴────► RustFS
                                    │
                         homelab Redis ◄┘
                                    ▲
                           filmony-worker (Asynq)
```

Порты и порядок запуска — [`docs/engineering/getting-started.md`](../docs/engineering/getting-started.md).

### 2.2. Продуктовый контур

Тот же стек: React Mini App → Caddy/Nginx → Go API; Postgres; Redis для очередей и кеша; отдельный worker; Telegram Bot API для уведомлений. Детали деплоя — [`getting-started.md`](../docs/engineering/getting-started.md) и [`go-cutover-runbook.md`](../docs/engineering/go-cutover-runbook.md).

## 3. Локальная разработка (Docker)

Исходники Go монтируются в контейнер `backend` (`infra/compose/docker-compose.yml`, `apps/backend-go/Dockerfile`, target `dev`).

**Поднять стек:**

```bash
make start
```

**Типовые команды (через Makefile, внутри compose):**

```bash
make backend-lint
make backend-format
make backend-fix
make backend-test
make backend-test-unit
make backend-test-integration
make backend-test-one target=./tests/integration/post_auth_telegram_test.go
make migrate
make make-migration msg=short_slug
```

**Pre-commit:** `make pre-commit-install`. Go: **unit** + **integration** на commit, **all** на push (`make backend-test-unit` / `make backend-test-integration` / `make backend-test`). См. `.pre-commit-config.yaml`.

**Без Makefile** (из корня, compose `up`):

```bash
docker compose -f docker-compose.yml exec backend filmony-cli migrate up
docker compose -f docker-compose.yml logs -f backend
```

Интеграционные тесты с хоста (нужен Postgres, см. `DATABASE_TEST_URL` в CI):

```bash
cd apps/backend-go && go test -tags=integration ./tests/integration/...
```

Для полного прогона в Docker используй `make backend-test` (сервис `backend-go-tool`, profile `tools`). Вывод: компактный список тестов + сводка `Итог:`; для `backend-test` в конце — `Итог overall`. HTTP access-log в integration по умолчанию скрыт (`BACKEND_TEST_QUIET_HTTP=1`); для отладки: `BACKEND_TEST_QUIET_HTTP=0 make backend-test-integration`.

**Интеграционные тесты и `filmony_test`:** homelab Postgres + bootstrap (`schema.sql` + goose без `*_seed_*`, ~3–5s на пустой БД) + тесты с `TRUNCATE` только. Повторный прогон при том же коде: skip по `apps/backend-go/db/integration-bootstrap.stamp` (~0.3s). Сброс: `INTEGRATION_BOOTSTRAP_FORCE=1`; wedged DB: `INTEGRATION_RECREATE_TEST_DB=1` или `docker restart homelab-postgres`.

**`schema.sql`:** frozen baseline для sqlc и первого наката; новый DDL — `db/migrations/`. Периодически обновляй dump с БД на head миграций и коммить `integration-bootstrap.stamp`.

## 4. Стек

| Компонент | Технология | Примечание |
|-----------|-----------|------------|
| Бэкенд | Go 1.26, chi, pgx, sqlc | `apps/backend-go` |
| Миграции | goose + `filmony-cli migrate` | `apps/backend-go/db/migrations/` |
| База данных | PostgreSQL | homelab-infra (дев) |
| Объектное хранилище | RustFS (S3 API) | медиа реакций |
| Очереди | Asynq + Redis | сервис `worker` |
| Фронтенд | React + @telegram-apps/telegram-ui + lucide-react + Vite + TS | `apps/frontend` |
| Интеграция | Telegram Bot API, Kinopoisk API Unofficial | |

**Фронт — линт и типы:** `cd apps/frontend && npm run lint && npm run build`. См. [`.cursor/rules/frontend-react-telegram-ui-standards.mdc`](./rules/frontend-react-telegram-ui-standards.mdc).

UI: [`docs/frontend/ui-conventions.md`](../docs/frontend/ui-conventions.md).
Структура репо: [`docs/engineering/project-structure-and-style.md`](../docs/engineering/project-structure-and-style.md).

## 5. Основной функционал

**Пользователи:** подписки (follow). **Карточки:** Кинопоиск, оценка 1–10 (шаг 0.5), теги контекста. **Лента:** подписки + discovery — см. `docs/features/feed-recommendation-engine.md`. **Профили:** публичные карточки и статистика.

## 6–8. Кеш, рекомендации, фоновые задачи

Целевая модель Redis/SSE описана в фиче-доках; реализация — в пакетах Go (`internal/`). Тяжёлые и отложенные задачи — **worker** + cron/`filmony-cli` (см. `docs/engineering/prod-cron-filmony.md`).

## 9. CI/CD и деплой

- **CI Backend:** один job `backend` (lint + govulncheck + unit + integration на одном `setup-go`); на push в `master` — job `image` пушит `ghcr.io/<repo>/backend:$SHA` и `:latest` (BuildKit GHA cache).
- **CI Frontend:** один job (`npm ci` → audit → lint → build).
- **Deploy** (`workflow_dispatch`): только pull образа по `BACKEND_IMAGE_TAG` (по умолчанию SHA коммита) + сборка статики фронта на раннере; сборка бэкенда только при флаге **rebuild_backend_image**. На сервере: `BACKEND_IMAGE_TAG` в env для `compose.yml` (см. `infra/compose/docker-compose.prod.yml`).
- Локально: `make prod-up` — pull, up, migrate. См. [`getting-started.md`](../docs/engineering/getting-started.md).
