# Result — remove-collection-pins

**Status:** shipped (closeout 2026-12-27)
**Product doc:** `docs/features/remove-collection-pins.md`

## Implemented

- Dropped `user_collection_pin` via `apps/backend-go/db/migrations/20261227030000_drop_user_collection_pin.sql`; updated `apps/backend-go/db/schema.sql`.
- Removed backend `pinned_collections.go`, collection pin sqlc queries, `IsPinned` / pin loaders in collections domain; unregistered profile collections list and `/api/me/collection-pins/*`.
- Removed frontend profile collections tab/panel, pin button on collection detail, API client methods, hooks, and `is_pinned` on collection summary types.
- Preserved `/collections` routes, catalog APIs, `user_collection_progress`, `FilmCollectionsStrip`, achievement pins.

## Changed files (summary)

**DB / sqlc**

- `apps/backend-go/db/migrations/20261227030000_drop_user_collection_pin.sql` (new)
- `apps/backend-go/db/schema.sql`
- `apps/backend-go/db/queries/collections.sql`, `db/queries/profile.sql`
- `apps/backend-go/internal/platform/db/collections.sql.go`, `profile.sql.go`

**Backend**

- `apps/backend-go/internal/profile/pinned_collections.go` (deleted)
- `apps/backend-go/internal/collections/get.go`, `list.go`, `list_for_film.go`, `row_helpers.go`, `types.go`
- `apps/backend-go/internal/transport/http/api/register.go`, `register_writes.go`, `handlers_writes.go`, `routes_manifest_test.go`

**Frontend**

- `apps/frontend/src/pages/ProfilePage.tsx`, `PublicProfilePage.tsx`
- `apps/frontend/src/components/profile/ProfileMainTabs.tsx`
- Deleted: `ProfileCollectionsPanel.tsx`, `ProfilePinnedCollectionRow.tsx`, `PinCollectionButton.tsx`
- Deleted: `useCollectionPinMutation.ts`, `useProfilePinnedCollectionsQuery.ts`
- `apps/frontend/src/api/collectionsApi.ts`, `collectionsTypes.ts`, `collectionQueryKeys.ts`
- `apps/frontend/src/components/collections/CollectionDetailHeader.tsx`

**Docs**

- `docs/features/remove-collection-pins.md` (new)
- `docs/features/collections-directors-tab.md`, `docs/security/2026-12-07-security-audit.md` (pin-on-profile refs)
- `docs/superpowers/specs/2026-12-27-remove-collection-pins-design.md` → implemented

## Verification

| Command | Result |
|---------|--------|
| `make backend-build` | pass |
| `make backend-lint` | pass (0 issues) |
| `make backend-test-one target=./tests/integration/get_collections_gate_watchlist_test.go` | pass (2026-12-27 re-run: 106 integration tests; includes `TestCollectionsListAndDetail`, `TestCollectionFilmsPage`) |
| `make backend-test-one target=...::TestCollectionsListAndDetail` | pass but harness reported **no tests to run** (subtest filter not applied; use file target) |
| `cd apps/frontend && npm run lint` | pass (1 pre-existing warning: `FeedVirtualizedList`) |
| `cd apps/frontend && npm run build` | pass |
| `cd apps/frontend && npm test` | pass (43 files, 176 tests) |
| Grep `apps/` pin patterns | `user_collection_pin` only in migration; achievement `is_pinned` OK |
| Routes / strip | `routes.tsx` `collections` paths; `FilmCollectionsStrip` on `MovieCardDetailPage` |

## Limitations / follow-up

- Старые клиенты с вызовами `/api/profiles/*/collections` или `/api/me/collection-pins/*` получат 404 — ожидаемо.
- Данные `user_collection_pin` в prod удаляются миграцией без экспорта.

## Lifecycle

- `feature.md` acceptance criteria checked; `progress.md` complete.
- Design spec status → `implemented`.
- `.cursor/BACKLOG.md` → Shipped (HOT not edited per task).
