# Backend Go API parity (Python FastAPI → `filmony-api`)

Inventory as of the current Python `backend/src/api/**` route modules and Go `internal/transport/http/api/register.go`.

## Totals

| Metric | Python | Go native |
|--------|--------|-----------|
| **All HTTP methods under `/api`** | **143** | **20** (GET only so far) |
| **`GET` under `/api`** | **93** | **20** |
| **Parity (all methods)** | — | **14.0%** (20 ÷ 143) |
| **Parity (`GET` only)** | — | **21.5%** (20 ÷ 93) |

Counts: Python — `rg '@router\.(get|post|put|patch|delete)\(' backend/src/api` (2026-12-12); excludes non-route matches in schemas. `GET /api` excludes the two `/health` handlers in `api/health` (mounted at app root, not `/api`).

## Go-native `GET` routes (20)

| Path | Notes |
|------|--------|
| `/api/hello` | |
| `/api/me` | |
| `/api/me/streak` | |
| `/api/me/developer-mode` | |
| `/api/me/feature-flags` | |
| `/api/me/weekly-controversy` | persisted state; full compute WIP |
| `/api/reactions/catalog` | |
| `/api/reactions/actors` | |
| `/api/search` | |
| `/api/search/members` | community member list |
| `/api/search/suggestions` | |
| `/api/genres` | |
| `/api/genres/{slug}` | |
| `/api/genres/{slug}/films` | |
| `/api/directors` | |
| `/api/directors/{kinopoisk_id}` | |
| `/api/directors/{kinopoisk_id}/films` | |
| `/api/actors/{kinopoisk_id}` | optional `user_id` query (profile owner) |
| `/api/actors/{kinopoisk_id}/films` | user-scoped rated list + `rated_at` cursor |
| `/api/franchises/*` | chi wildcard; `{franchise_key}` may contain `/`; `/films` suffix |

Also at app root (not in `/api` parity denominator): `/`, `/health`, `/health/ready`.

## Product removals (Go returns 404)

- `/api/watch-parties*`
- `/api/films/{id}/playback`

## Verification

- Integration: `make backend-go-test-integration`
- Manifest smoke: `go test ./internal/transport/http/api/ -run TestNativeGETRoutesNot501`

## References

- Python routers: `backend/src/api/router.py`
- Go mount: `backend-go/internal/transport/http/api/register.go`
- Earlier inventory: `.cursor/active/backend-go-init/get-endpoints-inventory.md`