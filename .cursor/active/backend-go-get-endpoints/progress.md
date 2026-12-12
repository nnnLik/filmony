# backend-go-get-endpoints — progress

**Branch:** `feat/backend-go-get-endpoints`  
**Status:** `in_progress`

## Commits

- `de61c08` — actors, franchises, search/members (20 GET)
- `4b8c3e8` — catalog + film browse (28 GET, ~30% GET parity)
- _(pending)_ — collections, gate, watchlist GET batch (9 routes → 37 GET, ~40% parity)

## Latest slice

- Added `internal/collections`, `internal/gate`, `internal/watchlist` + HTTP handlers
- Integration tests: `get_collections_gate_watchlist_test.go`
- `TestNativeGETRoutesNot501` updated; `go build ./...` OK
- Integration suite: run `make backend-go-test-integration` when homelab Postgres is reachable

## Next

- Deferred: `GET /api/catalog/search`, `GET /api/catalog/candidates` (Kinopoisk/RAWG HTTP)