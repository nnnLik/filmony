# Remove collection pins — design

**Date:** 2026-12-27
**Status:** implemented
**Feature slug:** `remove-collection-pins`

Убираем из Filmony **закрепление глобальных коллекций пользователем на профиле** и связанный pin-state в API каталога. **Сохраняем** каталог коллекций, детальные страницы, прогресс `user_collection_progress`, привязки фильмов к подборкам и **achievement pins** (отдельная модель `user_achievement_pin`).

---

## 1. Context

| Area | Today (collection pins) | After removal |
|------|-------------------------|---------------|
| Product | Вкладка «Коллекции» на профиле = список pinned; pin на `/collections/{slug}` | Нет профильной вкладки и pin UI |
| API | `GET /api/profiles/{user_id}/collections`, `POST/DELETE /api/me/collection-pins/{slug}` | Endpoints отсутствуют → 404 |
| DB | `user_collection_pin` (user, collection, sort_order) | Table dropped |
| Catalog API | `is_pinned` на `collections.Summary` для залогиненного viewer | Поле убрано из JSON |
| Achievements | `is_pinned` / pin slots на ачивках | **Unchanged** |

**Naming guardrail:** `is_pinned` в `achievementsTypes.ts` / `internal/achievements/types.go` — **не трогать** в этой фиче.

---

## 2. Goals & non-goals

### Goals
1. Удалить вкладку «Коллекции» с `ProfilePage` и `PublicProfilePage`.
2. Удалить pin/unpin UI на детальной коллекции (`PinCollectionButton`, mutation hooks).
3. Удалить HTTP API для profile pinned list и self-service pin/unpin.
4. Удалить sqlc/domain код, читающий `user_collection_pin`.
5. Goose migration: drop `user_collection_pin` (+ owned sequence).
6. Убрать `is_pinned` из `collections.Summary` и frontend `CollectionSummary` type.

### Non-goals
- Удаление или изменение `user_collection_progress`, completion logic, catalog list/detail handlers.
- `GET /api/films/{film_id}/collections` — остаётся (без pin flags).
- Achievement gamification pins, passport, marathon UI.
- Epic `remove-achievements-gamification`.
- Правки HOT при постановке в BACKLOG.

---

## 3. Architecture (before → after)

```mermaid
flowchart TB
  subgraph remove [Removed]
    PROF_TAB[Profile tab Коллекции]
    PIN_UI[PinCollectionButton]
    PROF_API["GET /profiles/.../collections"]
    ME_PIN["POST/DELETE /me/collection-pins/{slug}"]
    PIN_DB[(user_collection_pin)]
    IS_PIN[is_pinned on collection Summary]
  end
  subgraph keep [Kept]
    CAT["GET /api/collections*"]
    PROG[(user_collection_progress)]
    FILM_COL["GET /films/{id}/collections"]
    ACH_PIN[Achievement pins API/UI]
  end
  remove -.->|independent| keep
```

---

## 4. Database

### 4.1 Table to drop

| Object | Role |
|--------|------|
| `user_collection_pin` | Per-user ordering of showcased global collections on profile |
| `user_collection_pin_id_seq` | Surrogate `id` PK sequence (owned by table) |

Indexes/constraints (pre-drop, from `schema.sql`): `user_collection_pin_pkey`, `uq_user_collection_pin_user_collection`, `ix_user_collection_pin_user_id`, `ix_user_collection_pin_user_id_sort_order`, FKs to `user` and `collection` ON DELETE CASCADE.

### 4.2 Migration file

- Path: `apps/backend-go/db/migrations/20261227130000_drop_user_collection_pin.sql`
- **Up:**
  - `DROP TABLE IF EXISTS user_collection_pin;` (sequence drops with table if owned).
- **Down:** recreate `user_collection_pin`, sequence default on `id`, constraints and indexes matching pre-drop `schema.sql` (empty table; no data restore).

### 4.3 sqlc

Remove queries:

| File | Queries to delete |
|------|-------------------|
| `db/queries/collections.sql` | `GetUserCollectionPinIDByUserAndCollection`, `ListPinnedCollectionIDsForUser` |
| `db/queries/profile.sql` | `ListPinnedCollectionsForUser` |

Run `make backend-sqlc`; remove `UserCollectionPin` struct from generated `models.go` if still present.

Refresh `apps/backend-go/db/schema.sql` per repo migrate policy.

---

## 5. Backend HTTP API (removed surface)

### 5.1 GET (`register.go`)

| Path | Handler (current) |
|------|-------------------|
| `/api/profiles/{user_id}/collections` | `handleProfilePinnedCollections` |

### 5.2 POST/DELETE (`register_writes.go`)

| Method | Path | Handler (current) |
|--------|------|-------------------|
| POST | `/api/me/collection-pins/{slug}` | `handlePinCollection` |
| DELETE | `/api/me/collection-pins/{slug}` | `handleUnpinCollection` |

Implementation note: `setCollectionPin` uses inline SQL with non-existent column `collection_slug` on `user_collection_pin`; removal replaces fixing that dead path.

**Client behavior:** 404 on removed routes after deploy.

---

## 6. Backend domain (collections & profile)

| Component | Action |
|-----------|--------|
| `internal/profile/pinned_collections.go` | **Delete file** |
| `internal/collections/get.go` | Remove `GetUserCollectionPinIDByUserAndCollection` / `IsPinned` assignment |
| `internal/collections/list.go`, `list_for_film.go` | Stop loading pin map via `loadViewerExtras` |
| `internal/collections/row_helpers.go` | Remove pin branch from `loadViewerExtras` (keep progress loading) |
| `internal/collections/types.go` | Remove `IsPinned *bool` from `Summary` |

**Kept:** all `user_collection_progress` sqlc queries and upsert paths used when user rates films in a collection.

---

## 7. Frontend (removed surface)

### 7.1 Profile

| Item | Action |
|------|--------|
| `ProfileMainTabs` | Remove `'collections'` from `ProfileMainTab` and tab list |
| `ProfilePage`, `PublicProfilePage` | Remove `mainTab === 'collections'` branch and `ProfileCollectionsPanel` import |
| `ProfileCollectionsPanel.tsx` | **Delete** |
| `ProfilePinnedCollectionRow.tsx` | **Delete** |
| `useProfilePinnedCollectionsQuery.ts` | **Delete** |

### 7.2 Collection detail & API client

| Item | Action |
|------|--------|
| `PinCollectionButton.tsx` | **Delete** |
| `useCollectionPinMutation.ts` | **Delete** |
| `CollectionDetailHeader.tsx` | Remove pin button props |
| `collectionsApi.ts` | Remove `getProfilePinnedCollections`, `pinCollection`, `unpinCollection` |
| `collectionsTypes.ts` | Remove `is_pinned` from summary type; remove `ProfilePinnedCollectionsResponse` |
| `collectionQueryKeys.ts` | Remove `profilePinnedCollectionsQueryKey` |

### 7.3 Kept routes

- `/collections`, `/collections/:slug` (or equivalent router paths) — unchanged entry to catalog.

---

## 8. Achievement pins (explicitly kept)

| Item | Location | Action |
|------|----------|--------|
| Pin/unpin achievements | `AchievementsPanel`, achievement pin API | **No change** |
| `is_pinned` on achievement items | `achievementsTypes.ts`, `internal/achievements/types.go` | **No change** |
| `pinnedSlugsFromAchievements` | `achievementDisplay.ts` | **No change** |

**Verification:** own/public profile still shows pinned achievement row when achievements exist; collection tab gone.

---

## 9. Tests

| Item | Action |
|------|--------|
| `routes_manifest_test.go` | Remove `/api/profiles/.../collections` from allowed set; ensure collection-pins paths not registered |
| Integration collections tests | Assert collection payloads lack `is_pinned` if tests decode JSON strictly |
| No dedicated pin integration tests today | Add manifest-only coverage sufficient unless new regression test added in implementation |

---

## 10. Documentation

| Doc | Action |
|-----|--------|
| `docs/features/remove-collection-pins.md` | Create on closeout: rationale, dropped API list, migration id |
| `docs/features/collections-directors-tab.md` | Optional one-line: profile pin showcase removed |
| `remove-achievements-gamification/feature.md` | No edit required (already lists collection pins as separate product) |

---

## 11. Acceptance & verification

1. `make migrate` (Docker) applies drop migration.
2. `make backend-sqlc` — no pin queries in `collections.sql.go` / `profile.sql.go`.
3. `make backend-test` — green.
4. `cd apps/frontend && npm run lint && npm run build` — green.
5. Grep product tree: no `user_collection_pin` in queries (except migration Down); no `collection-pins` in frontend; no `ProfileCollectionsPanel`.
6. Manual: профиль — вкладки «Фильмы» и «Статистика»; каталог коллекций открывается; деталь коллекции без pin; achievement pins видны.

---

## 12. Rollout

- Single deploy: API + frontend + migration together.
- No feature flag.
- Pinned collection data on profiles is discarded with table drop; users use `/collections` for discovery.

**Status after implementation:** set this document **Status** to `implemented` in closeout.
