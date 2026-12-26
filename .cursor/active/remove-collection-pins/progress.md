# Progress — remove-collection-pins

**Status:** `complete` (shipped 2026-12-27)

## 2026-12-27
- Created lifecycle artifacts: `feature.md`, `plan.md`, design spec `docs/superpowers/specs/2026-12-27-remove-collection-pins-design.md`.
- Queued in `.cursor/BACKLOG.md` under **Removal / deprecation**.

## Implementation
- Migration `20261227030000_drop_user_collection_pin.sql`; `schema.sql` and sqlc pin queries removed.
- Backend: dropped `pinned_collections.go`, collection `IsPinned` wiring, profile collections + collection-pins HTTP routes.
- Frontend: profile collections tab/panel, pin button, hooks, API; `CollectionDetailHeader` without pin.
- Achievement pins unchanged (`is_pinned` in achievements only).

## Verification (closeout)
- `make backend-build`, `make backend-lint` — pass.
- `make backend-test-one target=./tests/integration/get_collections_gate_watchlist_test.go` — pass (`TestCollectionsListAndDetail`, `TestCollectionFilmsPage`, full package 106 tests).
- `cd apps/frontend && npm run lint && npm run build && npm test` — pass.
- Grep: no `collection-pins` / `ProfileCollectionsPanel` / `PinCollection` in `apps/`; `user_collection_pin` only in migration down.

## Closeout
- `docs/features/remove-collection-pins.md`, `result.md`, action log, BACKLOG → Shipped.
