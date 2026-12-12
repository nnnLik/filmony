# Backend Go API parity (Python FastAPI → `filmony-api`)

Inventory as of the current Python `backend/src/api/**` route modules and Go `internal/transport/http/api/register.go`.

## Totals

| Metric | Python | Go native |
|--------|--------|-----------|
| **All HTTP methods under `/api`** | **143** | **93** (GET only so far) |
| **`GET` under `/api`** | **93** | **93** |
| **Parity (all methods)** | — | **65.0%** (93 ÷ 143) |
| **Parity (`GET` only)** | — | **100%** (93 ÷ 93) |

Counts: Python — `rg '@router\.(get|post|put|patch|delete)\(' backend/src/api` (2026-12-12); excludes non-route matches in schemas. `GET /api` excludes the two `/health` handlers in `api/health` (mounted at app root, not `/api`).

## Go-native `GET` routes (93)

| Path | Notes |
|------|--------|
| `/api/hello` | |
| `/api/me` | |
| `/api/me/profile` | `MyProfileResponse` + counts |
| `/api/me/bootstrap` | profile + first `feed_for_you` page |
| `/api/me/card-categories` | owner shelves |
| `/api/me/movie-card-tags` | tag frequency (`limit` query) |
| `/api/me/gate-access-requests` | developer allowlist only |
| `/api/me/streak` | |
| `/api/me/developer-mode` | |
| `/api/me/feature-flags` | |
| `/api/me/weekly-controversy` | persisted state; full compute WIP |
| `/api/me/planned-card` | `card_id` / `film_id` / `catalog_item_id` |
| `/api/me/watchlist/overlaps` | mutual «Позже» overlaps |
| `/api/me/watchlist/evening-for-two` | `partner_user_id` query |
| `/api/me/watchlist/presence` | `card_id` query |
| `/api/me/watchlist/films/{film_id}` | Kinopoisk card_id mapping |
| `/api/me/recap/latest` | monthly recap; Python bridge (`DIGEST_RECAP_PYTHON` ≠ `0`) |
| `/api/me/recap/{year}/{month}` | |
| `/api/me/digest/week/latest` | weekly personal digest; Python bridge |
| `/api/me/digest/week/{period_key}` | ISO week key e.g. `2026-W19` |
| `/api/me/digest/month/latest` | same payload shape as monthly recap |
| `/api/me/digest/month/{year}/{month}` | |
| `/api/me/year-recap/banners` | `YEAR_RECAP_ENABLED` (+ dev bypass) |
| `/api/me/year-recap/latest` | |
| `/api/me/year-recap/{year}` | snapshot read; build via `YEAR_RECAP_PYTHON_BUILD=1` bridge when missing |
| `/api/year-recap/music/{kinopoisk_id}.mp3` | RustFS proxy; `YEAR_RECAP_MUSIC_ENABLED` |
| `/api/users/{user_id}/year-recap/latest` | optional auth; `YEAR_RECAP_PUBLIC_ENABLED` |
| `/api/users/{user_id}/year-recap/{year}` | |
| `/api/taste-quiz/can-play` | |
| `/api/taste-quiz/sessions/{session_id}` | guesser-only |
| `/api/taste-quiz/knowledge` | `direction` `to_them` / `to_me` |
| `/api/taste-quiz/invites/{token}` | |
| `/api/feed-posts/{post_id}` | `FeedPostFeedItem` shape |
| `/api/feed-posts/{post_id}/comments` | flat list (`flat=true` parity) |
| `/api/feed-posts/{post_id}/comments/{comment_id}/replies` | |
| `/api/feed-posts/media/{media_key}` | RustFS proxy (no auth) |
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
| `/api/cards/feed` | personal mixed feed (`mode`, `cursor`, `limit`); simplified merge vs Python multi-stream |
| `/api/cards/watched-inline-picker` | `q`, `limit` |
| `/api/cards/{card_id}` | `UserCardDetailResponse` |
| `/api/cards/{card_id}/comments` | flat list (`cursor` id, `limit`) |
| `/api/cards/{card_id}/comments/{comment_id}/replies` | threaded replies |
| `/api/cards/{card_id}/following-ratings` | same film among subscriptions |
| `/api/cards/media/{media_key}` | RustFS proxy (no auth); `nosniff` |
| `/api/feed/global` | `feed_head_version` from Redis key `filmony:feed:global:head` or in-process fallback |
| `/api/feed/global/events` | SSE `{"version":n}`; max 2 streams per user → 429 |

Also at app root (not in `/api` parity denominator): `/`, `/health`, `/health/ready`.

## Known gaps (this batch)

- Personal `/api/cards/feed`: no full Python multi-stream merge / affinity scoring; JSON shape aligned, `feed_source` simplified.
- Reactions on cards/comments/posts: empty `counts` / `my_reaction_type_ids` until reaction aggregation ports.
- Inline `referenced_movie_cards` / mentions in feed post comments: empty arrays.
- Year recap payload **build** in pure Go: not ported; optional `YEAR_RECAP_PYTHON_BUILD=1` docker bridge or precomputed snapshots.
- Monthly recap / personal digest **build** in pure Go: not ported; docker Python bridge when `DIGEST_RECAP_PYTHON` ≠ `0` (set `DIGEST_RECAP_PYTHON=0` to disable).
- Global feed head **bump** on new cards/posts: not wired in Go write paths yet (read/SSE only).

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