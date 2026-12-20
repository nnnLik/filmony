# Implementation Plan

## Feature
- Slug: `media-news-rss-feed`
- Source spec: `docs/superpowers/specs/2026-12-21-media-news-rss-feed-design.md`
- Feature request: `.cursor/features/media-news-rss-feed/feature.md`

## Goal
- Desired outcome: Global feed has tabs **Все | Не видел | Новости**. RSS clusters from Kinopoisk, Film.ru, and KG-Portal merge by `published_at` / `sort_at`. The **Со мной / Без меня** control is removed. News is global on **Не видел**. Worker polls every 5 minutes with conditional GET, 2s between sources, and 45m backoff on 403/429.

## Assumptions
- Global feed merge already lives in `apps/backend-go/internal/feed/global.go` (`fetchGlobalEntries` card ∪ post) with `gf1.` cursor.
- Worker is `filmony-worker` (Asynq). Host cron is optional for v1.
- `exclude_own` may stay on the API; the client stops sending it.
- not_seen filters apply to cards only; news clusters are always included.
- Canonical cluster fields prefer a member with `image_url`, then earliest `published_at`.
- Images stay hotlinked; tap uses the existing Telegram `openLink` pattern.

## Step-by-Step Plan

### 1. Design artifact and feature registry
1. Write approved design to `docs/superpowers/specs/2026-12-21-media-news-rss-feed-design.md`.
2. Write `.cursor/features/media-news-rss-feed/feature.md`, this `plan.md`, and `progress.md`. Add the slug to `.cursor/HOT.md` `in_progress`.
3. At closeout: `result.md`, `docs/features/media-news-rss-feed.md`, and an action-log fragment.

### 2. Database (goose)
4. Add migration `apps/backend-go/db/migrations/20261221100000_media_news_rss.sql` (timestamp may follow the latest goose file) creating:
   - `media_rss_source`: `slug`, `feed_url`, `enabled`, `etag`, `last_modified`, `last_polled_at`, `last_success_at`, `last_error`, `backoff_until`
   - `media_news_item`: `source_id`, `guid`, `title`, `summary`, `link`, `image_url`, `published_at`, `fetched_at`; **UNIQUE (`source_id`, `guid`)**
   - `media_news_cluster`: `sort_at`, `canonical_title`, `canonical_link`, `primary_image_url`, `primary_source_id`, `created_at`
   - `media_news_cluster_member`: `cluster_id`, `item_id` UNIQUE per item
5. Seed three sources in the migration (or a one-shot CLI seed after migrate):
   - Kinopoisk `https://www.kinopoisk.ru/news.rss`
   - Film.ru `https://www.film.ru/rss.xml`
   - KG-Portal `https://kg-portal.ru/rss/news_all.rss`
6. Update `apps/backend-go/db/schema.sql` to match.

### 3. Backend domain: `internal/medianews/`
7. Add `github.com/mmcdole/gofeed`. Implement:
   - `fetch.go`: HTTP client, browser UA, 30s timeout, `If-None-Match` / `If-Modified-Since`; 304/200/403/429; on 403/429 set `backoff_until` 45 minutes ahead
   - `parse.go`: parse RSS; strip HTML to plain `summary`; `image_url` from enclosure or first `<img>` in description
   - `cluster.go`: on **new** item, extract anchors from `«…»` / `"…"`; Jaccard on normalized title tokens (≥ 4 chars) ≥ 0.55; match a cluster with `sort_at` within ±48h; else new cluster; pick canonical link/title/image
   - `poll.go`: `PollAllSources(ctx, pool)` sequential sources, **2s sleep** between GETs; update source metadata
   - `hydrate.go`: `HydrateClusters(ctx, pool, ids []int)` for API JSON (`kind: "media_news"`)
8. Poll schedule (no host cron required for v1):
   - Task type `tasks.media_news.poll_rss` in `internal/jobs/types.go`
   - Register handler in `internal/worker/asynq.go` (or `medianews_tasks.go`)
   - On worker startup (`cmd/filmony-worker/main.go`): enqueue one task if none pending (or always schedule first run)
   - Handler end: `EnqueueContext` same task with `ProcessIn(5 * time.Minute)` + Unique TTL
   - Optional: `filmony-cli media-news poll` for manual runs

### 4. Global feed API
9. In `internal/feed/global.go`:
   - `const KindNews GlobalKind = "news"`
   - `newsBranch` SQL selecting clusters: `kind = news`, `kind_rank = 2`, `eid = cluster.id`, `sort_at = date_trunc('second', c.sort_at AT TIME ZONE 'UTC')`
   - Wire `switch kind` for `all`, `not_seen`, and `news`
   - `kind=all` and `kind=not_seen`: existing card/post unions **plus** `UNION ALL` news branch (not_seen filters do **not** apply to news)
   - `kind=news`: news branch only
   - `ListGlobal`: handle `e.kind == "news"` → hydrate cluster
   - Cursor `gf1.`: reuse `encodeGlobalCursor`; decode kind string `news`
10. `handlers_feed.go`: no contract change beyond new `kind=news` query value.
11. Extend `internal/feed/global_sql_test.go` (or add tests) asserting the news branch and `not_seen` union shape.

### 5. Tests (Docker)
12. Unit: `tests/unit/medianews/` — cluster anchors/Jaccard, HTML strip, date parse. Package-local `internal/medianews/*_test.go` is acceptable if preferred.
13. Integration: `tests/integration/get_feed_global_media_news_test.go` — insert source+item+cluster via SQL; assert order in `kind=all` vs `kind=news`; `kind=not_seen` still returns news; cursor page 2.
14. Run `make backend-test-one target=./tests/integration/get_feed_global_media_news_test.go` and full `make backend-test` before closeout.

### 6. Frontend
15. Add `'news'` to `GlobalFeedKind` in `apps/frontend/src/api/profileTypes.ts`.
16. Extend `FeedPageItem` union and `normalizeFeedPageItem` branch `media_news` in `feedListPageTypes.ts` and `cardApi.ts`.
17. On `FeedPage.tsx`: third segment **Все | Не видел | Новости**; remove hideMine / **Со мной / Без меня**; render `MediaNewsFeedCard` in `renderFeedEntry`; subtitle copy per tab.
18. Drop `hideMine` / `excludeOwn` from `useGlobalFeed.ts`, `feedQueryKeys.ts`, `globalFeedCacheHydration.ts`, `globalFeedCacheStorage.ts`, `prefetchNavTargets.ts`. Cache keys are `(kind)` only. Include `'news'` in prefetch/hydrate lists.
19. Add `apps/frontend/src/components/feed/MediaNewsFeedCard.tsx` (Telegram UI `Cell`/`Card` style, poster hotlink, source label). Tap opens `link` via the existing openLink pattern. No reactions, comments, or dismiss.
20. Verify: `cd apps/frontend && npm run lint && npm run build`.

### 7. Verification (manual)
21. Worker running → wait 5–10 min or CLI poll → rows in `media_news_*`.
22. App: tab **Новости** shows clusters; **Все** mixes with friends by time (news older than friends appears lower).
23. Same story from 2 sources → one cluster (check members table).
24. KP/Film/KG links open in browser.

### 8. Closeout
25. Write `.cursor/active/media-news-rss-feed/result.md` and `docs/features/media-news-rss-feed.md`.
26. Append action-log fragment; update HOT on closeout.

## Files Expected To Change
- `apps/backend-go/db/migrations/20261221100000_media_news_rss.sql`
- `apps/backend-go/db/schema.sql`
- `apps/backend-go/go.mod` / `go.sum` (gofeed)
- `apps/backend-go/internal/medianews/fetch.go`
- `apps/backend-go/internal/medianews/parse.go`
- `apps/backend-go/internal/medianews/cluster.go`
- `apps/backend-go/internal/medianews/poll.go`
- `apps/backend-go/internal/medianews/hydrate.go`
- `apps/backend-go/internal/jobs/types.go`
- `apps/backend-go/internal/worker/asynq.go`
- `apps/backend-go/cmd/filmony-worker/main.go`
- `apps/backend-go/internal/feed/global.go`
- `apps/backend-go/internal/feed/global_sql_test.go`
- `apps/backend-go/internal/transport/http/api/handlers_feed.go`
- `apps/backend-go/tests/unit/medianews/`
- `apps/backend-go/tests/integration/get_feed_global_media_news_test.go`
- `apps/frontend/src/api/profileTypes.ts`
- `apps/frontend/src/api/feedListPageTypes.ts`
- `apps/frontend/src/api/cardApi.ts`
- `apps/frontend/src/pages/FeedPage.tsx`
- `apps/frontend/src/hooks/useGlobalFeed.ts`
- `apps/frontend/src/feed/feedQueryKeys.ts`
- `apps/frontend/src/lib/globalFeedCacheHydration.ts`
- `apps/frontend/src/lib/globalFeedCacheStorage.ts`
- `apps/frontend/src/lib/prefetchNavTargets.ts`
- `apps/frontend/src/components/feed/MediaNewsFeedCard.tsx`

## Verification Plan
- Commands to run:
  - `make backend-test-one target=./tests/unit/medianews/`
  - `make backend-test-one target=./tests/integration/get_feed_global_media_news_test.go`
  - `make backend-test`
  - `cd apps/frontend && npm run lint && npm run build`
- Manual checks:
  - Worker poll writes `media_news_*` rows.
  - **Новости** lists clusters; **Все** interleaves by time.
  - Duplicate story from two sources is one cluster.
  - External links open; images hotlink.
  - **Со мной / Без меня** is gone.
- **Backend tests:** cover cluster unit cases, feed SQL news branch, and integration happy path / kind filters / cursor. Runs happen **in Docker** (`make backend-test` / `make backend-test-one target=…`).

## Risks And Mitigations
- Risk: HTTP 403/429 from RSS hosts.
  - Mitigation: 45-minute `backoff_until`, log `last_error`, stable User-Agent in dev and prod.
- Risk: **Не видел** dominated by news when social activity is quiet.
  - Mitigation: accepted product choice; news is global.
- Risk: hotlinked images fail to load.
  - Mitigation: card renders without a poster.
- Risk: cluster false merge or split.
  - Mitigation: 48h window + quoted anchors or Jaccard ≥ 0.55; inspect `media_news_cluster_member`.

## Out of scope (YAGNI)
- Mirroring images to RustFS; reactions/comments on news.
- `feed_head_version` / SSE bump for news.
- Per-user dismiss of clusters.
- `exclude_own` UI/API removal beyond stopping client usage.
