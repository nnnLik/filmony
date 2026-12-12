# Backend Go API parity (Python FastAPI → `filmony-api`)

Inventory as of the current Python `backend/src/api/**` route modules and Go `internal/transport/http/api/register.go`.

## Totals

| Metric | Python | Go native |
|--------|--------|-----------|
| **All HTTP methods under `/api`** | **143** | **58** (GET only so far) |
| **`GET` under `/api`** | **93** | **58** |
| **Parity (all methods)** | — | **40.6%** (58 ÷ 143) |
| **Parity (`GET` only)** | — | **62.4%** (58 ÷ 93) |

Counts: Python — `rg '@router\.(get|post|put|patch|delete)\(' backend/src/api` (2026-12-12); excludes non-route matches in schemas. `GET /api` excludes the two `/health` handlers in `api/health` (mounted at app root, not `/api`).

## Go-native `GET` routes (58)

| Path | Notes |
|------|--------|
| `/api/hello` | |
| `/api/me` | |
| `/api/me/streak` | |
| `/api/me/developer-mode` | |
| `/api/me/feature-flags` | |
| `/api/me/weekly-controversy` | persisted state; full compute WIP |
| `/api/me/planned-card` | `card_id` / `film_id` / `catalog_item_id` |
| `/api/me/watchlist/overlaps` | mutual «Позже» overlaps |
| `/api/me/watchlist/evening-for-two` | `partner_user_id` query |
| `/api/me/watchlist/presence` | `card_id` query |
| `/api/me/watchlist/films/{film_id}` | Kinopoisk card_id mapping |
| `/api/collections` | optional session; `kind` filter |
| `/api/collections/{slug}` | optional session |
| `/api/collections/{slug}/films` | cursor `sort_order:film_id` |
| `/api/gate/status` | gate session JWT |
| `/api/reactions/asset/{asset_key}` | RustFS/S3 proxy; no auth |
| `/api/reactions/catalog` | |
| `/api/reactions/actors` | |
| `/api/me/achievements` | catalog + unlocks + progress |
| `/api/me/gamification` | passport stamps + shelf physics |
| `/api/users/{user_id}/achievements/compare` | |
| `/api/users/{user_id}/gamification/passport` | unlocked stamps only |
| `/api/users/{user_id}/rated-directors` | |
| `/api/users/{user_id}/rated-franchises` | |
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
| `/api/catalog/films` | sort, period, `q`, cursor, limit |
| `/api/catalog/search` | `provider` kinopoisk/rawg; local-first + provider HTTP |
| `/api/catalog/candidates` | mixed Kinopoisk + RAWG; `meta.degraded_sources` |
| `/api/catalog/items/{catalog_item_id}` | film/game detail + `my_card_id` |
| `/api/catalog/items/{catalog_item_id}/community-cards` | |
| `/api/catalog/items/{catalog_item_id}/following-ratings` | |
| `/api/films/{film_id}` | film passport fields + award badges from DB |
| `/api/films/{film_id}/community-cards` | |
| `/api/films/{film_id}/following-ratings` | |
| `/api/films/{film_id}/collections` | viewer progress when logged in |
| `/api/users/avatar-media/{media_key}` | custom avatar bytes from RustFS |
| `/api/users/{user_id}/telegram-avatar` | proxied Telegram photo (404 without bot token / photo) |
| `/api/users/{user_id}` | `PublicProfileResponse` |
| `/api/users/{user_id}/movie-card-tags` | tag frequency for profile filters |
| `/api/users/{user_id}/card-categories` | shelves for public profile |
| `/api/users/{user_id}/cards` | `ListUserCardsService` filters + pagination |
| `/api/users/{user_id}/watchlist` | hydrated watchlist page |
| `/api/users/{user_id}/feed-posts` | profile posts tab |
| `/api/users/{user_id}/activity-heatmap` | 30-day heatmap + shelf counts |
| `/api/users/{user_id}/stats` | `UserCardStatsApiResponse` |
| `/api/users/{user_id}/subscriptions` | list other members (writes disabled) |
| `/api/profiles/{user_id}/collections` | pinned collection summaries |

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