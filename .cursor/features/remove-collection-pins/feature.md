# Remove collection pins (profile showcase)

## Metadata
- Feature slug: `remove-collection-pins`
- Title: Remove user collection pinning from profiles and catalog summaries
- Status: `shipped`
- Author: r.makkhmudov
- Created at: 2026-12-27
- Priority: medium (removal / deprecation)
- Target area: frontend + backend-go + DB

## Problem
- Продукт убирает **закрепление глобальных коллекций на профиле** («Коллекции»-вкладка показывала только pinned rows, pin/unpin на детальной странице коллекции, API `/api/me/collection-pins/*`, таблица `user_collection_pin`, поле `is_pinned` в summary коллекций).
- Фича дублирует вход в каталог (`/collections`) и не несёт отдельной ценности после упрощения профиля.
- **Не путать** с **achievement pins** (`user_achievement_pin`, `is_pinned` в achievements API) — они остаются.

## Goal
Полностью убрать collection pinning из Filmony: вкладка «Коллекции» на своём и чужом профиле, pin UI на детальной коллекции, HTTP endpoints pin + profile collections list, sqlc/domain вокруг `user_collection_pin`, поле `is_pinned` в JSON summaries коллекций. **Сохранить** каталог `/collections`, детальную страницу коллекции, `user_collection_progress`, связи фильм↔коллекция, achievement pins.

## Scope

### In scope
- **DB:** goose `DROP TABLE user_collection_pin` (+ sequence); обновить `db/schema.sql`; удалить pin-related queries из `db/queries/collections.sql`, `db/queries/profile.sql`; `make backend-sqlc`.
- **Backend domain:** удалить `internal/profile/pinned_collections.go`; убрать pin loading из `internal/collections/get.go`, `list.go`, `row_helpers.go` (`loadViewerExtras` pin branch / `IsPinned` на `collections.Summary`).
- **HTTP:** снять `GET /api/profiles/{user_id}/collections`, `POST/DELETE /api/me/collection-pins/{slug}`; удалить handlers `handleProfilePinnedCollections`, `handlePinCollection`, `handleUnpinCollection`, `setCollectionPin`; обновить `routes_manifest_test.go`.
- **Frontend:** убрать вкладку `collections` из `ProfileMainTabs` и условный рендер на `ProfilePage` / `PublicProfilePage`; удалить `ProfileCollectionsPanel`, `ProfilePinnedCollectionRow`, `PinCollectionButton`, `useCollectionPinMutation`, `useProfilePinnedCollectionsQuery`; убрать pin API из `collectionsApi.ts`, `is_pinned` из `collectionsTypes.ts`, query keys; убрать `PinCollectionButton` из `CollectionDetailHeader`.
- **Docs:** design spec `docs/superpowers/specs/2026-12-27-remove-collection-pins-design.md`; cross-refs в collections docs при closeout → `docs/features/remove-collection-pins.md`.
- **Tests:** добавить/обновить integration при необходимости (manifest, collections GET без `is_pinned`); `make backend-test` + `npm run lint && npm run build` green.

### Out of scope
- Каталог `GET /api/collections`, `GET /api/collections/{slug}`, films list, film-level collections.
- Таблица и логика `user_collection_progress` (прогресс по оценкам в подборке).
- **Achievement** pins, `AchievementsPanel`, `/api/me/achievement-pins/*`, `is_pinned` в achievements types.
- Epic `remove-achievements-gamification` (отдельный slug).
- HOT.md update при постановке в BACKLOG (promote отдельно).

## Functional requirements (post-removal)
- [x] Нет вкладки «Коллекции» на `ProfilePage` и `PublicProfilePage`.
- [x] Нет кнопки pin/unpin на странице коллекции.
- [x] Нет запросов к `/api/profiles/*/collections` и `/api/me/collection-pins/*`; manifest test не перечисляет эти paths.
- [x] Нет таблицы `user_collection_pin` после миграции.
- [x] Ответы `GET /api/collections` и `GET /api/collections/{slug}` без поля `is_pinned` (или поле отсутствует в Go struct / JSON).
- [x] `/collections` в router и прогресс пользователя по коллекциям работают как до удаления pins.
- [x] Achievement pins на профиле без регрессии.

## Acceptance criteria
- [x] Goose up на пустой/seed БД проходит; down восстанавливает `user_collection_pin` по spec.
- [x] `make backend-sqlc` после удаления pin queries.
- [x] `make backend-test` green (verified via integration file `get_collections_gate_watchlist_test.go`).
- [x] `cd apps/frontend && npm run lint && npm run build` green.
- [x] Closeout: `result.md`, `docs/features/remove-collection-pins.md`, design spec status → `implemented`, BACKLOG → Shipped.

## Constraints
- Docker-first: `.cursor/tech.md`, `make backend-test`, `make migrate`.
- Design spec: `docs/superpowers/specs/2026-12-27-remove-collection-pins-design.md` — полный, без TBD.

## References
- Catalog collections: `docs/features/collections-directors-tab.md` (и связанные collections-core notes в BACKLOG shipped).
- Distinct feature: `.cursor/features/remove-achievements-gamification/feature.md` (achievement pins — out of scope here).
- Plan: `.cursor/active/remove-collection-pins/plan.md`
