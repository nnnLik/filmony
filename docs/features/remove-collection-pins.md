# Remove collection pins

**Feature slug:** `remove-collection-pins`
**Status:** shipped

Удалено **закрепление глобальных коллекций на профиле** (вкладка «Коллекции», pin/unpin на детальной странице, HTTP API, таблица `user_collection_pin`, поле `is_pinned` в JSON summaries коллекций). **Сохранены** каталог `/collections`, детальные страницы, `user_collection_progress`, связи фильм↔коллекция (`FilmCollectionsStrip`), **achievement pins** (`user_achievement_pin`, `is_pinned` в achievements API).

## Что снято

### Frontend

- Вкладка `collections` в `ProfileMainTabs`; панель на `ProfilePage` / `PublicProfilePage`.
- Компоненты `ProfileCollectionsPanel`, `ProfilePinnedCollectionRow`, `PinCollectionButton`.
- Hooks `useProfilePinnedCollectionsQuery`, `useCollectionPinMutation`; query key `profilePinnedCollectionsQueryKey`.
- API: `getProfilePinnedCollections`, `pinCollection`, `unpinCollection`; типы `is_pinned` / `ProfilePinnedCollectionsResponse` в collection summaries.
- Pin UI в `CollectionDetailHeader`.

### Backend & transport

- `internal/profile/pinned_collections.go`.
- Pin loading / `IsPinned` в `internal/collections/*` (`get`, `list`, `list_for_film`, `row_helpers`, `types`).
- `GET /api/profiles/{user_id}/collections`, `POST/DELETE /api/me/collection-pins/{slug}` и связанные handlers (`handlers_writes` / registration).
- sqlc: pin queries из `db/queries/collections.sql`, `db/queries/profile.sql`; регенерация `collections.sql.go`, `profile.sql.go`.

### База данных

- Goose `apps/backend-go/db/migrations/20261227030000_drop_user_collection_pin.sql`: `DROP TABLE user_collection_pin` (+ sequence); down восстанавливает пустую таблицу по прежней схеме.
- `db/schema.sql` без `user_collection_pin` (integration bootstrap: 40 таблиц после migrate).

## Что осталось

- Маршруты `collections` / `collections/:slug` в `apps/frontend/src/routes.tsx`.
- `GET /api/collections`, `GET /api/collections/{slug}`, films list, `GET /api/films/{film_id}/collections`.
- `FilmCollectionsStrip` на карточке фильма.
- Achievement pins: `PublicProfilePinnedAchievements`, `/api/me/achievement-pins/*`, `is_pinned` в `achievementsTypes.ts` / `internal/achievements/types.go`.

## Проверка

```bash
make backend-build
make backend-lint
make backend-test-one target=./tests/integration/get_collections_gate_watchlist_test.go
cd apps/frontend && npm run lint && npm run build && npm test
```

Grep `apps/` на `user_collection_pin`, `collection-pins`, `PinCollection`, `ProfileCollectionsPanel` — только down-скрипт в `20261227030000_drop_user_collection_pin.sql`. `is_pinned` в product tree — только achievements.

## Связанные документы

- Design: `docs/superpowers/specs/2026-12-27-remove-collection-pins-design.md` (status: implemented)
- Каталог коллекций: [collections-directors-tab.md](collections-directors-tab.md) (профильный pin showcase снят; каталог и прогресс без изменений)
