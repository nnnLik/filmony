# Developer Mode & Feature Flags — Design Spec

**Date:** 2026-12-10  
**Status:** approved — implementation pending  
**Feature slug:** `developer-mode`

---

## 1. Context

Новые фичи (первым кейсом будет `year-recap`) нужно тестировать на проде до публичного rollout. Видеть и включать их должен только один доверенный Telegram-аккаунт — `475835202`. Публично фича выключена, но developer с включённым режимом видит её на реальных данных.

В Filmony уже есть надёжная база для identity:

- `VerifyTelegramInitDataService` валидирует `initData` по HMAC-SHA256 с bot token и проверяет `auth_date` (≤ 900 секунд).
- `UpsertTelegramUserService` пишет `User.telegram_user_id` из проверенного payload.
- Session JWT содержит только `user.id`; `get_current_user` загружает `User` из БД.
- Cookie-сессия `HttpOnly`, `Secure` в prod, `SameSite=Lax`; для мутаций есть CSRF-проверка `_assert_cookie_mutation_allowed`.

Не хватает только слоя, который:

1. проверяет Telegram ID по allowlist **на сервере**;
2. хранит состояние «режим разработчика включён»;
3. резолвит feature flags с учётом developer bypass;
4. гейтит endpoints так, чтобы клиент не мог обойти флаг.

---

## 2. Goals

1. **Жёсткая серверная проверка** developer-доступа по `User.telegram_user_id`.
2. **Один оператор** в v1: allowlist `{475835202}` в коде, без env/DB/UI-конфигурации.
3. **Developer mode toggle** в настройках профиля, доступный только developer.
4. **Feature flags** с серверным resolution и `require_feature` dependency.
5. **Structured audit logs** без отдельной таблицы.
6. **Тесты на подделку** и privilege escalation.

---

## 3. Non-goals (v1)

| Исключено | Примечание |
|-----------|------------|
| RBAC / роли кроме developer | Developer mode — одиночный операторский переключатель |
| Несколько админов | Добавление — code change + deploy |
| Env-конфигурация allowlist | Только code constant |
| Управление allowlist из UI | Нет |
| Отдельная таблица audit log | Structured logs достаточно |
| Feature flag targeting (сегменты, проценты) | Только global + developer bypass |
| Админка для чужих данных | Нет |
| Отдельный cron/Beat | Нет |

---

## 4. Threat model

| Угроза | Вектор | Защита |
|--------|--------|--------|
| Подделка Telegram ID | Клиент присылает `telegram_user_id=475835202` в body/query | ID не читается из запроса; только `User.telegram_user_id` из БД |
| Подделка admin-флага | `is_admin=true`, `role=admin`, `X-Developer-Mode: 1` | Сервер игнорирует клиентские поля; проверка по allowlist |
| Подделка JWT | Самоподписанный токен | `DecodeSessionJwtService` проверяет HS256-подпись и `typ=session` |
| Кража сессии | Угон cookie/bearer | `HttpOnly`, `Secure` в prod, короткий TTL, CSRF-защита |
| Подмена initData | Фейковый `initData` | HMAC-SHA256 с bot token + `auth_date` freshness |
| Privilege escalation через `PATCH` | Non-admin вызывает toggle | `require_developer` → `403` |
| Обход feature flag | Клиент форсирует флаг в localStorage | Флаги резолвятся на сервере; клиент только для UX |
| Утечка admin ID | Бандл/логи | ID не отдаётся на фронт; в логах только при audit-событиях |
| Timing-атака на allowlist | Перебор по времени ответа | `hmac.compare_digest` на строковом представлении |

---

## 5. Trust chain

```mermaid
flowchart TD
  A[Telegram initData] --> B[VerifyTelegramInitDataService]
  B -->|HMAC-SHA256 + auth_date| C[TelegramWebAppUser]
  C --> D[UpsertTelegramUserService]
  D --> E[(User.telegram_user_id)]
  E --> F[Session JWT sub=user.id]
  F --> G[get_current_user]
  G --> H[(User from DB)]
  H --> I[IsDeveloperService]
  I -->|telegram_user_id in allowlist| J[require_developer]
  J --> K[PATCH /api/me/developer-mode]
  H --> L[ResolveFeatureFlagsService]
  L --> M[require_feature]
```

Ключевой инвариант: **ни одно значение из HTTP-запроса не участвует в определении developer-статуса**. Только `User.telegram_user_id`, который был записан из проверенного initData.

---

## 6. Allowlist

`backend/src/const/developers.py`:

```python
from __future__ import annotations

import hmac

DEVELOPER_TELEGRAM_USER_IDS: frozenset[int] = frozenset({475835202})


def is_developer_telegram_id(telegram_user_id: int) -> bool:
    """Constant-time membership check for the developer allowlist."""
    candidate = str(telegram_user_id)
    return any(
        hmac.compare_digest(candidate, str(allowed))
        for allowed in DEVELOPER_TELEGRAM_USER_IDS
    )
```

Правила:

- Не env-конфигурируется.
- Не импортируется во frontend.
- Не логируется целиком.
- Добавление/удаление — только code change + deploy.
- `hmac.compare_digest` — защита от timing-атак, хоть и избыточна для одного ID.

---

## 7. Data model

### 7.1 `user_developer_mode`

| Column | Type | Constraints |
|--------|------|-------------|
| `user_id` | UUID | PK, FK `user.id` ON DELETE CASCADE |
| `enabled` | bool | NOT NULL, default false |
| `updated_at` | timestamptz | NOT NULL, server default now(), on update now() |

Модель: `backend/src/models/user_developer_mode.py`.

Миграция: `backend/src/migrations/versions/<rev>_user_developer_mode.py`.

Почему отдельная таблица, а не колонка на `User`:

- не трогаем core-модель;
- состояние developer mode — отдельный домен;
- проще удалить/пересоздать без влияния на пользователей.

### 7.2 Audit

Отдельной таблицы нет. Используем structured logs:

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

| Event | Когда | Поля |
|-------|-------|------|
| `developer_mode.enabled` | toggle on | `user_id`, `telegram_user_id`, `action` |
| `developer_mode.disabled` | toggle off | `user_id`, `telegram_user_id`, `action` |
| `developer_feature.access` | доступ к гейтированной фиче с bypass | `user_id`, `telegram_user_id`, `feature`, `path` |

Запрещено логировать: `initData`, JWT, bot token, cookie.

---

## 8. Feature flags

### 8.1 Registry

`backend/src/const/feature_flags.py`:

```python
from enum import StrEnum


class FeatureFlag(StrEnum):
    YEAR_RECAP_ENABLED = 'year_recap_enabled'
    YEAR_RECAP_PUBLIC_ENABLED = 'year_recap_public_enabled'
    YEAR_RECAP_MUSIC_ENABLED = 'year_recap_music_enabled'
    YEAR_RECAP_DETAILS_ENABLED = 'year_recap_details_enabled'
    YEAR_RECAP_SHARE_ENABLED = 'year_recap_share_enabled'
    YEAR_RECAP_TELEGRAM_ENABLED = 'year_recap_telegram_enabled'


DEVELOPER_BYPASS_FLAGS: frozenset[FeatureFlag] = frozenset(FeatureFlag)
```

`DEVELOPER_BYPASS_FLAGS` можно сузить, если какая-то фича не должна быть доступна даже developer. В v1 — все.

### 8.2 Settings

`backend/src/conf/settings.py`:

```python
class FeatureFlagSettings(BaseSettings):
    year_recap_enabled: bool = Field(False, alias='YEAR_RECAP_ENABLED')
    year_recap_public_enabled: bool = Field(False, alias='YEAR_RECAP_PUBLIC_ENABLED')
    year_recap_music_enabled: bool = Field(True, alias='YEAR_RECAP_MUSIC_ENABLED')
    year_recap_details_enabled: bool = Field(False, alias='YEAR_RECAP_DETAILS_ENABLED')
    year_recap_share_enabled: bool = Field(True, alias='YEAR_RECAP_SHARE_ENABLED')
    year_recap_telegram_enabled: bool = Field(False, alias='YEAR_RECAP_TELEGRAM_ENABLED')
```

Добавить `feature_flags: FeatureFlagSettings` в `Settings` и `Settings.build()`.

### 8.3 Resolution

`backend/src/services/feature_flags/resolve_feature_flags.py`:

```python
@dataclass
class ResolveFeatureFlagsService:
    _settings: FeatureFlagSettings
    _developer_mode_svc: GetDeveloperModeService

    async def execute(self, user: User | None) -> dict[FeatureFlag, bool]:
        flags = {
            FeatureFlag.YEAR_RECAP_ENABLED: self._settings.year_recap_enabled,
            FeatureFlag.YEAR_RECAP_PUBLIC_ENABLED: self._settings.year_recap_public_enabled,
            FeatureFlag.YEAR_RECAP_MUSIC_ENABLED: self._settings.year_recap_music_enabled,
            FeatureFlag.YEAR_RECAP_DETAILS_ENABLED: self._settings.year_recap_details_enabled,
            FeatureFlag.YEAR_RECAP_SHARE_ENABLED: self._settings.year_recap_share_enabled,
            FeatureFlag.YEAR_RECAP_TELEGRAM_ENABLED: self._settings.year_recap_telegram_enabled,
        }
        if user is None or not is_developer_telegram_id(user.telegram_user_id):
            return flags
        if not await self._developer_mode_svc.execute(user.id):
            return flags
        for flag in DEVELOPER_BYPASS_FLAGS:
            flags[flag] = True
        return flags
```

### 8.4 Enforcement

`backend/src/deps/feature_flags.py`:

```python
def require_feature(flag: FeatureFlag):
    async def _dep(
        user: OptionalUser,
        db: Annotated[AsyncSession, Depends(get_db)],
    ) -> None:
        flags = await ResolveFeatureFlagsService.build(db).execute(user)
        if not flags[flag]:
            raise HTTPException(status_code=404, detail='not found')
    return _dep
```

Использование:

```python
@router.get('/me/year-recap/{year}', dependencies=[Depends(require_feature(FeatureFlag.YEAR_RECAP_ENABLED))])
async def get_my_year_recap(...): ...
```

Для публичного endpoint — тот же dependency, но `OptionalUser` даст `None` для анонима, и bypass не сработает.

### 8.5 Developer self-preview публичной колоды

Если `YEAR_RECAP_PUBLIC_ENABLED=false`, публичный endpoint возвращает `404` всем, кроме случая:

- viewer — developer с включённым режимом;
- target user — сам viewer.

Это позволяет проверить публичную страницу до глобального включения. Реализация — в route после `require_feature`: если флаг выключен, но `viewer` developer и `viewer.id == target.id`, разрешить.

---

## 9. API contracts

### 9.1 `GET /api/me/developer-mode`

Auth required.

```json
{
  "is_developer": true,
  "enabled": true
}
```

Non-admin:

```json
{
  "is_developer": false,
  "enabled": false
}
```

### 9.2 `PATCH /api/me/developer-mode`

Developer only. Body:

```json
{ "enabled": true }
```

Response: same as `GET`.

Errors:

| Status | Detail |
|--------|--------|
| `401` | not authenticated |
| `403` | developer access required |
| `422` | invalid body |

### 9.3 `GET /api/me/feature-flags`

Auth required. Response:

```json
{
  "flags": {
    "year_recap_enabled": true,
    "year_recap_public_enabled": false,
    "year_recap_music_enabled": true,
    "year_recap_details_enabled": false,
    "year_recap_share_enabled": true,
    "year_recap_telegram_enabled": false
  },
  "developer_mode": true
}
```

Non-admin with global flags off:

```json
{
  "flags": {
    "year_recap_enabled": false,
    "year_recap_public_enabled": false,
    "year_recap_music_enabled": true,
    "year_recap_details_enabled": false,
    "year_recap_share_enabled": true,
    "year_recap_telegram_enabled": false
  },
  "developer_mode": false
}
```

---

## 10. Backend services & dependencies

| File | Responsibility |
|------|----------------|
| `const/developers.py` | Allowlist + constant-time check |
| `models/user_developer_mode.py` | ORM model |
| `services/developer/is_developer.py` | `IsDeveloperService` |
| `services/developer/get_developer_mode.py` | Read state |
| `services/developer/set_developer_mode.py` | Write state + audit log |
| `deps/developer.py` | `require_developer`, `RequireDeveloper` |
| `const/feature_flags.py` | `FeatureFlag`, `DEVELOPER_BYPASS_FLAGS` |
| `services/feature_flags/resolve_feature_flags.py` | Resolution |
| `deps/feature_flags.py` | `require_feature` |
| `api/developer/routes.py` | Routes |
| `api/developer/schemas.py` | Pydantic schemas |

`require_developer`:

```python
async def require_developer(user: CurrentUser) -> User:
    if not is_developer_telegram_id(user.telegram_user_id):
        raise HTTPException(status_code=403, detail='developer access required')
    return user

RequireDeveloper = Annotated[User, Depends(require_developer)]
```

---

## 11. Frontend

### 11.1 API client

`frontend/src/api/developerApi.ts`:

- `getMyDeveloperMode(): Promise<DeveloperMode>`
- `setMyDeveloperMode(enabled: boolean): Promise<DeveloperMode>`
- `getMyFeatureFlags(): Promise<FeatureFlagsResponse>`

Types: `frontend/src/api/developerTypes.ts`.

### 11.2 Hooks

- `useDeveloperModeQuery`
- `useSetDeveloperModeMutation`
- `useFeatureFlagsQuery`

`useFeatureFlagsQuery` — `staleTime: 30_000`, refetch on focus.

### 11.3 UI

`frontend/src/components/profile/DeveloperSettingsSection.tsx`:

- Рендерится только если `is_developer === true`.
- Тумблер «Режим разработчика».
- Предупреждение: «Включает функции, которые ещё не доступны всем. Только для администраторов.»
- Read-only список resolved flags.
- Состояние загрузки/ошибки.

Монтируется в `ProfileEditPage` после основных настроек.

### 11.4 Feature flag usage

- `useFeatureFlagsQuery` → `flags.year_recap_enabled` и т.д.
- Баннер «Итоги года» показывается только при `year_recap_enabled`.
- Музыка — только при `year_recap_music_enabled`.
- Share — только при `year_recap_share_enabled`.
- Details — только при `year_recap_details_enabled`.
- Сервер всё равно проверяет флаги; UI-флаги только для UX.

---

## 12. Audit logging

Стандартный `logging`:

```python
logger = logging.getLogger(__name__)

logger.info(
    'developer_mode.enabled',
    extra={
        'user_id': str(user.id),
        'telegram_user_id': user.telegram_user_id,
        'action': 'enable',
    },
)
```

Для доступа к гейтированной фиче:

```python
logger.info(
    'developer_feature.access',
    extra={
        'user_id': str(user.id),
        'telegram_user_id': user.telegram_user_id,
        'feature': flag.value,
        'path': request.url.path,
    },
)
```

Правила:

- Не логировать `initData`, JWT, cookie, bot token.
- `developer_feature.access` — только при фактическом bypass (флаг был бы `false` без developer mode).
- Уровень `INFO`.

---

## 13. Security invariants & tests

### 13.1 Invariants

1. Developer status определяется только `User.telegram_user_id`.
2. `User.telegram_user_id` пишется только из проверенного initData.
3. Session JWT подписан; `get_current_user` загружает пользователя из БД.
4. Никакие клиентские поля/заголовки не дают developer-доступ.
5. `PATCH /api/me/developer-mode` защищён `require_developer`.
6. Feature flags резолвятся на сервере; клиент не форсирует.
7. Публичные endpoints используют `OptionalUser`; без пользователя bypass нет.
8. Allowlist не env-конфигурируется и не отдаётся на фронт.
9. CSRF-защита для `PATCH` — существующий `_assert_cookie_mutation_allowed`.
10. В логах нет секретов.

### 13.2 Tests

| Test | Expected |
|------|----------|
| Non-admin `PATCH /api/me/developer-mode` | `403` |
| Non-admin `GET /api/me/developer-mode` | `{is_developer: false, enabled: false}` |
| Admin `PATCH {enabled: true}` | `200`, state persisted |
| Admin `GET` after enable | `{is_developer: true, enabled: true}` |
| Admin mode off → flags | global defaults |
| Admin mode on → flags | all `DEVELOPER_BYPASS_FLAGS` true |
| Non-admin `X-Developer-Mode: 1` | no bypass |
| Non-admin body `telegram_user_id=475835202` | ignored |
| Forged JWT | `401` |
| Invalid initData | `401` |
| Public endpoint flag off | `404` |
| Admin self-preview public recap with mode on | `200` |
| Audit log events | emitted on enable/disable/access |

---

## 14. Rollout

| Phase | Deliverable |
|-------|-------------|
| 0 | Allowlist + `IsDeveloperService` + `require_developer` + tests |
| 1 | `user_developer_mode` migration + API + frontend toggle |
| 2 | `FeatureFlag` registry + settings + `ResolveFeatureFlagsService` + `require_feature` |
| 3 | Structured audit logs + tests |
| 4 | Year-recap integration: flags off globally, dev-preview on prod |

**Prod check:**

1. Войти под `475835202`.
2. Открыть настройки профиля → «Режим разработчика» → включить.
3. Проверить `GET /api/me/feature-flags` — все `YEAR_RECAP_*` true.
4. Открыть `/me/year/latest` — колода доступна.
5. Войти под другим аккаунтом — секции нет, endpoints `404`.

---

## 15. References

- Feature doc: `.cursor/features/developer-mode/feature.md`
- Auth: `backend/src/services/auth/verify_telegram_init_data.py`
- Auth deps: `backend/src/deps/auth.py`
- Settings: `backend/src/conf/settings.py`
- Router: `backend/src/api/router.py`
- Frontend auth: `frontend/src/auth/authBootstrap.ts`
- Security audit: `docs/security/2026-12-07-security-audit.md`
- Year recap: `.cursor/features/year-recap/feature.md`, `docs/superpowers/specs/2026-12-10-year-recap-design.md`
