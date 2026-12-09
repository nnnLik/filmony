# Developer Mode & Feature Flags

## Metadata

| Field | Value |
|-------|-------|
| Feature slug | `developer-mode` |
| Status | `planned` |
| Stack | fullstack |
| Created | 2026-12-10 |
| Priority | high (security-critical) |
| Target area | backend + frontend |

## Problem

Нужно тестировать новые фичи (первым кейсом будет `year-recap`) на проде до публичного rollout. Видеть и включать их должен только один доверенный Telegram-аккаунт — `475835202`. Нельзя допустить, чтобы кто-то другой получил доступ через подделку клиентских полей, заголовков, JWT или localStorage.

Отдельно нужен переиспользуемый механизм feature flags: глобально фича выключена, но developer с включённым режимом видит её и может проверить на реальных данных.

## Goal

Ввести серверный developer mode и feature flags:

- allowlist из одного Telegram ID в коде;
- проверка только по `User.telegram_user_id`, записанному из проверенного Telegram initData;
- тумблер «Режим разработчика» в настройках, доступный только developer;
- `ResolveFeatureFlagsService` и `require_feature` для серверного гейтинга;
- structured audit logs без отдельной таблицы;
- тесты на попытки подделки и privilege escalation.

## Scope

### In scope (v1)

- `backend/src/const/developers.py` с `DEVELOPER_TELEGRAM_USER_IDS = frozenset({475835202})`.
- `IsDeveloperService` / `require_developer` dependency.
- Таблица `user_developer_mode` (`user_id`, `enabled`, `updated_at`).
- `FeatureFlag` enum + `FeatureFlagSettings` + `ResolveFeatureFlagsService`.
- `require_feature(flag)` dependency для authenticated и public endpoints.
- API: `GET/PATCH /api/me/developer-mode`, `GET /api/me/feature-flags`.
- Frontend: `DeveloperSettingsSection` в `ProfileEditPage`, виден только `is_developer`.
- Structured audit logs: `developer_mode.enabled`, `developer_mode.disabled`, `developer_feature.access`.
- Тесты на подделку и на bypass.

### Out of scope (v1)

- RBAC и роли кроме developer.
- Несколько админов / управление allowlist из UI.
- Env-конфигурация allowlist.
- Отдельная таблица `developer_audit_log` не нужна — только structured logs.
- Админка для управления чужими данными.
- Feature flag targeting по сегментам, процентам, городам и т.п.

## Functional Requirements

### FR-1 Trust chain & allowlist

Единственный источник личности — `User.telegram_user_id`, записанный из проверенного initData.

```text
Telegram Mini App initData
  → VerifyTelegramInitDataService (HMAC-SHA256, bot token, auth_date <= 900s)
  → UpsertTelegramUserService (User.telegram_user_id)
  → session JWT (sub = user.id)
  → get_current_user (loads User from DB)
  → IsDeveloperService (telegram_user_id in allowlist)
```

Allowlist:

```python
# backend/src/const/developers.py
DEVELOPER_TELEGRAM_USER_IDS: frozenset[int] = frozenset({475835202})
```

Правила:

- Не env-конфигурируется.
- Не отдаётся на фронт.
- Не логируется целиком.
- Добавление/удаление — только code change + deploy.
- `is_developer_telegram_id(tid)` использует `hmac.compare_digest` на строковом представлении (защита от timing-атак, хоть и избыточно).

### FR-2 Developer mode state

Таблица `user_developer_mode`:

| Поле | Тип | Смысл |
|------|-----|-------|
| `user_id` | UUID PK/FK `user.id` | Кто |
| `enabled` | bool default false | Включён ли дев-режим |
| `updated_at` | timestamptz | Когда меняли |

Правила:

- Состояние хранится на сервере, не в localStorage.
- `PATCH /api/me/developer-mode` доступен только `require_developer`.
- Non-admin получает `403`.
- `GET /api/me/developer-mode` для non-admin возвращает `{is_developer: false, enabled: false}` (200, чтобы UI мог скрыть секцию).

### FR-3 Feature flags

`FeatureFlag` enum — общий реестр:

- `YEAR_RECAP_ENABLED`
- `YEAR_RECAP_PUBLIC_ENABLED`
- `YEAR_RECAP_MUSIC_ENABLED`
- `YEAR_RECAP_DETAILS_ENABLED`
- `YEAR_RECAP_SHARE_ENABLED`
- `YEAR_RECAP_TELEGRAM_ENABLED`

`FeatureFlagSettings` в `conf/settings.py` с env-алиасами. Дефолты:

| Флаг | Default |
|------|---------|
| `YEAR_RECAP_ENABLED` | `false` |
| `YEAR_RECAP_PUBLIC_ENABLED` | `false` |
| `YEAR_RECAP_MUSIC_ENABLED` | `true` |
| `YEAR_RECAP_DETAILS_ENABLED` | `false` |
| `YEAR_RECAP_SHARE_ENABLED` | `true` |
| `YEAR_RECAP_TELEGRAM_ENABLED` | `false` |

`ResolveFeatureFlagsService.execute(user: User | None)`:

1. Берёт глобальные значения из настроек.
2. Если `user` — developer и `developer_mode_enabled=true` → все флаги из `DEVELOPER_BYPASS_FLAGS` становятся `true`.
3. Возвращает `dict[FeatureFlag, bool]`.

`require_feature(flag)` dependency:

- authenticated endpoint → resolve для `CurrentUser`;
- public endpoint → resolve для `OptionalUser`;
- `false` → `404` (не раскрываем выключенную фичу).

### FR-4 API

| Метод | Путь | Доступ | Назначение |
|-------|------|--------|------------|
| `GET` | `/api/me/developer-mode` | auth | `{is_developer, enabled}` |
| `PATCH` | `/api/me/developer-mode` | developer only | `{enabled}` |
| `GET` | `/api/me/feature-flags` | auth | Resolved flags для текущего пользователя |

Ошибки:

- `403` — non-admin `PATCH`.
- `401` — нет/невалидная сессия.
- `422` — невалидный body.

### FR-5 Frontend

- `DeveloperSettingsSection` в `ProfileEditPage`, виден только при `is_developer=true`.
- Тумблер «Режим разработчика» с предупреждением: «Включает функции, которые ещё не доступны всем. Только для администраторов.»
- Read-only список resolved flags для отладки.
- Admin ID не попадает в бандл; фронт знает только `is_developer` из ответа сервера.
- `useDeveloperModeQuery`, `useSetDeveloperModeMutation`, `useFeatureFlagsQuery`.

### FR-6 Audit logging

Без отдельной таблицы. Structured logs через стандартный `logging`:

```python
logger.info(
    'developer_mode.enabled',
    extra={
        'user_id': str(user.id),
        'telegram_user_id': user.telegram_user_id,
        'action': 'enable',
    },
)
```

События:

- `developer_mode.enabled`
- `developer_mode.disabled`
- `developer_feature.access` — при доступе к гейтированной фиче с developer bypass.

Правила:

- Не логировать initData, JWT, bot token.
- Логировать только `user_id`, `telegram_user_id`, `action`, `feature`, `path`.
- Уровень `INFO` для enable/disable, `INFO` или `DEBUG` для access (по объёму).

### FR-7 Security invariants

- Admin ID берётся **только** из `User.telegram_user_id`, записанного из проверенного initData.
- Никакие клиентские `is_admin`, `role`, `telegram_user_id`, `X-Developer-Mode`, query/body поля не дают доступ.
- `PATCH /api/me/developer-mode` защищён `require_developer`.
- Feature flags резолвятся на сервере; клиент не может их форсировать.
- Публичные endpoints используют `OptionalUser`; без пользователя bypass невозможен.
- Session JWT подписан; `get_current_user` загружает пользователя из БД; невалидный токен → `401`.
- CSRF-защита для `PATCH` — существующий `_assert_cookie_mutation_allowed`.
- Allowlist не env-конфигурируется и не отдаётся на фронт.
- Developer mode — не RBAC; это одиночный операторский переключатель. Мультиадмин — отдельный дизайн.

### FR-8 Tests

- Non-admin `PATCH /api/me/developer-mode` → `403`.
- Non-admin `GET /api/me/developer-mode` → `{is_developer: false, enabled: false}`.
- Admin `PATCH` → `200`, состояние сохраняется.
- Admin с mode off → глобальные флаги.
- Admin с mode on → все `DEVELOPER_BYPASS_FLAGS` `true`.
- Non-admin с `X-Developer-Mode: 1` → bypass не срабатывает.
- Поддельный JWT → `401`.
- Body `telegram_user_id=475835202` от non-admin → игнорируется.
- Public endpoint при выключенном флаге → `404`; admin self-preview с mode on → `200` (если включено).
- Structured log-события пишутся на enable/disable/access.

## Acceptance Criteria

- [ ] `const/developers.py` содержит `frozenset({475835202})`; allowlist не env-конфигурируется.
- [ ] `IsDeveloperService` проверяет только `User.telegram_user_id`.
- [ ] Миграция создаёт `user_developer_mode`.
- [ ] `GET/PATCH /api/me/developer-mode` работают; non-admin получает `403` на `PATCH`.
- [ ] `GET /api/me/feature-flags` возвращает resolved flags.
- [ ] `ResolveFeatureFlagsService` включает bypass для developer с mode on.
- [ ] `require_feature` гейтит endpoints; выключенная фича → `404`.
- [ ] `DeveloperSettingsSection` виден только `is_developer`; admin ID отсутствует в бандле.
- [ ] Structured logs пишутся на enable/disable/access; initData/JWT не логируются.
- [ ] Тесты на подделку и privilege escalation проходят.
- [ ] Frontend lint/build/tests проходят.
- [ ] Feature doc published at closeout: `docs/features/developer-mode.md`.

## Constraints

- **Allowlist:** только code constant; никакой env/DB/UI-конфигурации в v1.
- **Identity:** только `User.telegram_user_id` из проверенного initData.
- **State:** server-side `user_developer_mode`; не localStorage.
- **Flags:** server-side resolution; клиент не форсирует.
- **Audit:** structured logs, без отдельной таблицы.
- **Tests:** Docker-first (`make backend-test`, `make backend-test-one target=…`).
- **Frontend:** без admin ID в бандле; только `is_developer` из API.

## References

### Sibling feature slugs

| Slug | Relationship |
|------|----------------|
| `year-recap` | Первый потребитель: флаги `YEAR_RECAP_*`, dev-preview на проде |
| `personal-digest-redesign` | Паттерн настроек и Celery-задач |
| `app-hardening-pass` | Общие security-практики |

### Docs & tech

- [`docs/superpowers/specs/2026-12-10-developer-mode-design.md`](../../../docs/superpowers/specs/2026-12-10-developer-mode-design.md)
- [`docs/security/2026-12-07-security-audit.md`](../../../docs/security/2026-12-07-security-audit.md)
- [`docs/features/celery-redis-workers.md`](../../../docs/features/celery-redis-workers.md)

### Code touchpoints

- `backend/src/services/auth/verify_telegram_init_data.py` — HMAC-валидация initData
- `backend/src/services/auth/upsert_telegram_user.py` — запись `telegram_user_id`
- `backend/src/deps/auth.py` — `CurrentUser`, `OptionalUser`
- `backend/src/api/auth/routes.py` — auth flow
- `backend/src/conf/settings.py` — паттерн настроек
- `backend/src/api/router.py` — регистрация роутов
- `frontend/src/auth/authBootstrap.ts` — auth bootstrap
- `frontend/src/pages/ProfileEditPage.tsx` — настройки профиля
- `frontend/src/api/profileApi.ts` — API-клиент
