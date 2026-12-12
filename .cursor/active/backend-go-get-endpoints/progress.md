# backend-go-get-endpoints — progress

**Branch:** `feat/backend-go-get-endpoints`  
**Status:** `in_progress`

## Commits

- `de61c08` — actors, franchises, search/members (20 GET)
- `4b8c3e8` — catalog + film browse (28 GET, ~30% GET parity)
- `a606b3f` — collections, gate, watchlist GET batch (9 routes → 37 GET, ~40% parity)

## Latest slice

- Added `internal/collections`, `internal/gate`, `internal/watchlist` + HTTP handlers
- Integration tests: `get_collections_gate_watchlist_test.go`
- `TestNativeGETRoutesNot501` updated; `go build ./...` OK
- Integration suite: run `make backend-go-test-integration` when homelab Postgres is reachable

## Latest slice (2026-12-12)

- Commit `614e45c`: year-recap, taste-quiz, feed-posts GET (+14 routes → **85** GET parity)
- `go build ./...` OK; integration: `get_yearrecap_taste_feed_test.go`

## Latest slice (digest / recap / feed SSE)

- GET `/api/me/recap/*`, `/api/me/digest/*` (7 routes) — JSON via Python bridge (`DIGEST_RECAP_PYTHON`)
- GET `/api/feed/global/events` — SSE; Redis `filmony:feed:global:head` INCR/PUBLISH + in-process fallback; 2 streams/user → 429
- `feed_head_version` on `/api/feed/global` from broker
- **93 / 93** GET parity; `go build ./...` OK; unit + manifest tests; `get_digest_recap_feed_sse_test.go`

## Next

- Native Go `BuildMonthlyRecap` / `BuildPersonalDigest` (drop Python bridge)
- Wire `FeedHead.Bump` on card/post create in Go write handlers
- Native Go `BuildYearRecap` or keep `YEAR_RECAP_PYTHON_BUILD=1` bridge until precompute-only