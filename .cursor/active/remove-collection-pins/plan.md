# Implementation Plan

## Feature
- Slug: `remove-collection-pins`
- Source: `.cursor/features/remove-collection-pins/feature.md`
- Design: `docs/superpowers/specs/2026-12-27-remove-collection-pins-design.md`

## Goal
- Desired outcome: Collection pinning удалён (профильная вкладка, pin API, `user_collection_pin`, `is_pinned` в collection summaries). Каталог коллекций, деталь, прогресс, film links, achievement pins без регрессии.

## Assumptions
- Данные `user_collection_pin` в prod допускается безвозвратно удалить (DROP TABLE).
- Клиенты mini app деплоятся вместе с API (breaking: убраны endpoints и JSON field).
- Inline pin handlers в `handlers_writes.go` (legacy `collection_slug` column) снимаются целиком — не чинить pin SQL отдельно.

## Step-by-step plan

### Phase 0 — Baseline
1. Прочитать design spec; grep `user_collection_pin`, `collection-pin`, `is_pinned`, `ListPinned`, `PinCollection`, `ProfileCollections` по `apps/` — зафиксировать в `progress.md`.
2. Отделить hits в `achievements` / `achievementDisplay` (оставить).

### Phase 1 — Database & sqlc
| # | Action | Files |
|---|--------|-------|
| 1.1 | Goose Up: drop table + sequence | `db/migrations/20261227130000_drop_user_collection_pin.sql` |
| 1.2 | Down: recreate `user_collection_pin`, indexes, FKs per pre-drop `schema.sql` | same migration |
| 1.3 | Удалить pin queries | `db/queries/collections.sql`, `db/queries/profile.sql` |
| 1.4 | `make backend-sqlc`; remove `UserCollectionPin` model if orphaned | `internal/platform/db/` |
| 1.5 | Синхронизировать `db/schema.sql` | `db/schema.sql` |

### Phase 2 — Backend domain & transport
| # | Action | Files |
|---|--------|-------|
| 2.1 | Удалить profile list use case | `internal/profile/pinned_collections.go` |
| 2.2 | Убрать pin из collections loaders | `internal/collections/get.go`, `list.go`, `list_for_film.go`, `row_helpers.go`, `types.go` (`IsPinned`) |
| 2.3 | Снять GET profile collections | `register.go`, `handlers_users.go` |
| 2.4 | Снять POST/DELETE collection-pins | `register_writes.go`, `handlers_writes.go` |
| 2.5 | Обновить manifest allowlist | `routes_manifest_test.go` |
| 2.6 | Grep `apps/backend-go` — ноль ссылок на collection pin (кроме migration Down / archived docs) | repo |

### Phase 3 — Frontend removal
| # | Action | Files |
|---|--------|-------|
| 3.1 | Убрать tab `collections` | `ProfileMainTabs.tsx` (`ProfileMainTab` type) |
| 3.2 | Удалить panel + pages wiring | `ProfilePage.tsx`, `PublicProfilePage.tsx`, удалить `ProfileCollectionsPanel.tsx`, `ProfilePinnedCollectionRow.tsx` |
| 3.3 | Удалить pin control on detail | `CollectionDetailHeader.tsx`, `PinCollectionButton.tsx` |
| 3.4 | Удалить API/hooks/keys | `collectionsApi.ts`, `collectionsTypes.ts`, `useCollectionPinMutation.ts`, `useProfilePinnedCollectionsQuery.ts`, `collectionQueryKeys.ts` |
| 3.5 | Grep frontend — нет `collection-pins`, profile pinned collections (achievements `is_pinned` OK) | `apps/frontend` |

### Phase 4 — Tests & verification
| # | Action | Files |
|---|--------|-------|
| 4.1 | Обновить integration/manifest если ломаются на удалённых paths | `tests/integration/` |
| 4.2 | `make backend-test` | Docker |
| 4.3 | `npm run lint && npm run build` | `apps/frontend` |

### Phase 5 — Docs & closeout
1. `docs/features/remove-collection-pins.md` (removed product summary + migration id).
2. Design spec status → `implemented`.
3. `result.md`, BACKLOG shipped row, action-log fragment; HOT только при promote workflow.

## Verification checklist
- [ ] No `/api/profiles/{id}/collections` or `/api/me/collection-pins/{slug}` in router or manifest.
- [ ] Collection JSON responses omit `is_pinned`.
- [ ] Profile UI: two main tabs only (movies, stats) + achievements block unchanged.
- [ ] `/collections` route and collection detail still reachable from catalog.
