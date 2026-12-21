# Структура репозитория и стиль кода (Filmony)

Документ для разработчиков и агентов: где что лежит, что считать каноничным источником правды, как не плодить мёртвый код и как выровнять стиль бэкенда и фронта **без смены продуктового flow**.

## 1. Карта репозитория

| Путь | Назначение |
|------|------------|
| [`apps/backend-go/`](/apps/backend-go/) | Go API (`filmony-api`), worker, CLI, SQL migrations, integration tests |
| [`apps/frontend/src/`](/apps/frontend/src/) | React Mini App: `pages/`, `components/`, `api/`, `auth/`, `layout/` |
| [`docker-compose.yml`](/docker-compose.yml) | Корневой include → [`infra/compose/docker-compose.yml`](/infra/compose/docker-compose.yml) (RustFS, Go `backend`/`worker`; Postgres/Redis — homelab-infra) |
| [`infra/scripts/`](/infra/scripts/) | Dev/CI shell-утилиты (Go lint/test, фикстуры, legacy Python manage via `python-ops.sh`) |
| [`fixtures/`](/fixtures/) | SQL-фикстуры; порядок загрузки — [`infra/scripts/load-fixtures.sh`](/infra/scripts/load-fixtures.sh); объём и правила — [`fixtures/README.md`](/fixtures/README.md) |
| [`.cursor/rules/`](/.cursor/rules/) | Обязательные правила агентов (workflow, Go API, React/TGUI) |
| [`.cursor/features/`](/.cursor/features/) | Входящие спеки фич: папки `<slug>/feature.md` + унаследованные нумерованные `.md` |
| [`.cursor/active/<slug>/`](/.cursor/active/) | Живой цикл фичи: `plan.md`, `progress.md`, `result.md` |
| [`.cursor/plans/`](/.cursor/plans/) | Дополнительные планы Cursor (черновики / параллельные сессии) |
| [`.cursor/memory/logs/`](/.cursor/memory/logs/) | Поштучный action log + индекс [`action-log.md`](/.cursor/memory/logs/action-log.md) |
| [`docs/features/`](/docs/features/) | Итоговые outcome-доки по фичам (см. [`README.md`](/docs/features/README.md)) |
| [`docs/frontend/ui-conventions.md`](/docs/frontend/ui-conventions.md) | UI: лента, реакции, `IconButton`, lucide |

Техническое резюме и команды Docker: [`.cursor/tech.md`](/.cursor/tech.md).

## 2. Документация: что канонично

### 2.1. Иерархия

1. **Правила процесса** — `.cursor/rules/` (в т.ч. feature delivery).
2. **Спека фичи** — `.cursor/features/<slug>/feature.md` (шаблон: [`templates/feature-request-template.md`](/.cursor/features/templates/feature-request-template.md)).
3. **Исполнение** — `.cursor/active/<slug>/` (plan / progress / result).
4. **Публичный итог** — `docs/features/<slug>.md` после доставки.

### 2.2. Нумерованные файлы в `.cursor/features/*.md`

Рядом с папками лежат исторические файлы вида `001-…`, `004-…`, `007-…`. После консолидации дорожной карты часть из них помечена как **legacy** и отсылает к актуальным slug’ам и `docs/features/*`. Для новой работы:

- **Канон спеки** — папка `<feature-slug>/feature.md`.
- Нумерованные `.md` **не дублировать** новым контентом; при смене направления — обновлять папку slug и `docs/features`.

### 2.3. `.cursor/plans/*.plan.md`

Файлы в `.cursor/plans/` могут дублировать или дополнять `.cursor/active/<slug>/plan.md`. **Политика:** для «живой» фичи один согласованный план в `.cursor/active/`; содержимое из `.cursor/plans/` при необходимости **переносить или ссылаться** из active, чтобы не расходились два источника.

### 2.4. Сводка: feature slug → артефакты

| Slug (папка в `.cursor/features/`) | `docs/features/*.md` | `.cursor/active/` |
|-----------------------------------|----------------------|------------------|
| `telegram-user-base` | `telegram-user-base.md` | да |
| `profile-and-public-profiles` | `profile-and-public-profiles.md` | да |
| `user-subscriptions` | `user-subscriptions.md` | да |
| `frontend-subscriptions-ui` | `frontend-subscriptions-ui.md` | да |
| `movie-card-create-flow` | `movie-card-create-flow.md` | да |
| `movie-card-comments` | `movie-card-comments.md` | да |
| `movie-card-comments-telegram-like` | `movie-card-comments-telegram-like.md` | да |
| `profile-stats-details` | `profile-stats-details.md` | да |
| `movie-card-edit-delete` | `movie-card-edit-delete.md` | да |
| `feed-ui-card-design` | `feed-ui-card-design.md` | да |
| `feed-recommendation-engine` | `feed-recommendation-engine.md` | да |
| `feed-posts` | `feed-posts.md` | да |
| `movie-card-custom-reactions` | `movie-card-custom-reactions.md` | да |
| `telegram-engagement-notifications` | `telegram-engagement-notifications.md` | да |

Итог по Кинопоиску (ссылка из legacy `004-…`): [`docs/features/kinopoisk-movie-by-link.md`](/docs/features/kinopoisk-movie-by-link.md).

## 3. Бэкенд (Go)

### 3.1. Слои и точка входа

- Бинарники: `cmd/filmony-api`, `cmd/filmony-worker`, `cmd/filmony-cli` — см. [`apps/backend-go/README.md`](/apps/backend-go/README.md).
- HTTP: `internal/transport/http/api/` — chi handlers, auth middleware, `apijson` ответы.
- Домен: `internal/<domain>/` — оркестрация use case. Правила — [`.cursor/rules/backend-go-standards.mdc`](/.cursor/rules/backend-go-standards.mdc).
- Роуты: `internal/transport/http/api/register.go`.

### 3.2. Миграции и схема

- Baseline: [`apps/backend-go/db/schema.sql`](/apps/backend-go/db/schema.sql).
- Новые DDL: goose в [`apps/backend-go/db/migrations/`](/apps/backend-go/db/migrations/).
- Применение: `make migrate` (`filmony-cli migrate up`). Новый Alembic на Python **не** ведём.

### 3.3. sqlc, lint, security

- Запросы: [`apps/backend-go/db/queries/`](/apps/backend-go/db/queries/), codegen — `make backend-sqlc`. Политика **sqlc + inline hybrid**: [`backend-sql-queries.md`](./backend-sql-queries.md), [`.cursor/rules/backend-sql-queries.mdc`](/.cursor/rules/backend-sql-queries.mdc).
- Lint/format: `make backend-lint`, `make backend-format`.
- Pre-commit: **govulncheck** на `apps/backend-go`.

### 3.4. Тесты

- `apps/backend-go/tests/unit/` — без Postgres; `tests/integration/` — HTTP + БД.
- Запуск: `make backend-test`, `make backend-test-one target=./tests/integration/...` — [`.cursor/tech.md`](/.cursor/tech.md).

## 4. Фронтенд (React + Telegram UI)

### 4.1. Маршруты и точка входа

- Маршруты: [`apps/frontend/src/routes.tsx`](/apps/frontend/src/routes.tsx), оболочка [`AppShell`](/apps/frontend/src/layout/AppShell.tsx).
- Соглашение по импортам: **без суффикса `.tsx`** в путях модулей (единообразие с остальным деревом).

### 4.2. API-слой

- Общий fetch/ошибки: [`api/client.ts`](/apps/frontend/src/api/client.ts).
- Эндпоинты по доменам: `api/cardApi.ts`, `api/profileApi.ts`, `api/reactionApi.ts` и т.д.
- **Мягкая цель:** типы ответов, общие для нескольких модулей, со временем вынести в явный `api/types.ts` или `api/filmTypes.ts` вместо разрастания «чужих» типов в `profileTypes.ts` — без обязательного немедленного рефакторинга.

### 4.3. UI

Обязательно: [`docs/frontend/ui-conventions.md`](/docs/frontend/ui-conventions.md) и `.cursor/rules/frontend-react-telegram-ui-standards.mdc`.

Крупные виджеты разбиты на подпапки рядом с публичным входом (импорты в коде не меняются): например `components/reactions/ReactionStrip.tsx` реэкспортирует из `reactionStrip/`; карточка ленты использует `feedCardUtils.ts` и `FeedCardIcons.tsx`.

- ESLint: `consistent-type-imports`, `no-unused-vars` с префиксом `_` — [`apps/frontend/eslint.config.js`](/apps/frontend/eslint.config.js); включён **type-aware** режим (`typescript-eslint` + `tsconfig.app.json`). Tailwind v4: `eslint-plugin-tailwindcss` с `enforces-canonical-classname` (ошибка, `--fix`: `text-[var(--x)]` → `text-(--x)`); `cssConfigPath`: `src/index.css`. Классы только в модульных константах / сложных шаблонах `className` правило может не увидеть — держать утилиты в самом атрибуте или прогонять `npm run lint -- --fix`.

**Линт и типы (обязательно к прочтению агентам):** см. раздел *TypeScript, ESLint, and `src/lib` boundaries* в [`.cursor/rules/frontend-react-telegram-ui-standards.mdc`](/.cursor/rules/frontend-react-telegram-ui-standards.mdc). Кратко:

- перед PR: **`cd apps/frontend && npm run lint && npm run build`** — без ошибок и без «заглушек» `eslint-disable` для `no-unsafe-*` / `react-hooks/*` (только осознанное исключение с обоснованием в PR);
- чистые функции над DTO API (фильтры списков, форматирование без React) — в **узких** `apps/frontend/src/lib/*.ts`, без смешения с токенами/парсерами, чтобы не ловить ложные `no-unsafe-call` при импорте из «толстых» модулей;
- проблемный `setState` внутри `useEffect` — чинить паттерном (отложенный колбэк, `key` на дочернем виджете, перенос состояния), а не отключением правила.

### 4.4. Проверки

```bash
cd apps/frontend && npm run lint && npm run build
```

## 5. Поиск неиспользуемого кода и «висячих» файлов

Автоматика **не даёт 100% гарантии**: динамические импорты, chi-роутинг, строковые CLI entrypoints и re-export дают ложные срабатывания.

### 5.1. TypeScript / React

- **[knip](https://github.com/webpro/knip)** или **ts-prune**: задать entry (`main.tsx`, `vite.config.ts`), исключить `*.d.ts` и конфиги.
- После отчёта — **ручная** проверка: действительно ли символ не используется (динамический `import`, re-export).

### 5.2. Go

- **`go test` / staticcheck / deadcode** (по мере подключения в CI) — с ручной проверкой handler-only символов.
- Неиспользуемый код в `internal/` — grep по импортам и `register.go`.

Итог любого автоматического отчёта помечать в PR как «проверено вручную» для спорных символов.

### 5.3. Локальные артефакты

Каталог `tmp/` в корне в [`.gitignore`](/.gitignore) — не коммитить выгрузки HTML/дампы; это не часть сборки.

## 6. Чеклист перед PR

| Слой | Команда |
|------|---------|
| Бэкенд | `make backend-lint`, `make backend-test` (см. [.cursor/tech.md](/.cursor/tech.md)) |
| Фронтенд | `npm run lint`, `npm run build` в `apps/frontend/` |
| Документация фичи | При изменении поведения — актуализировать `docs/features/<slug>.md` и при работе через агентов — action log |

## 7. Legacy Python

Каталог `backend/` (FastAPI, Alembic, Celery) **удалён из основного контура** после Go cutover. Исторические спеки и `.cursor/active/*` могут ссылаться на старые пути — для новой работы ориентируйтесь на `apps/backend-go/` и актуальные правила в `.cursor/rules/`.

---

*Синхронизация с инфраструктурой: `docker-compose.yml` + homelab-infra vs прод — [`.cursor/tech.md`](/.cursor/tech.md), [`README.md`](/README.md).*
