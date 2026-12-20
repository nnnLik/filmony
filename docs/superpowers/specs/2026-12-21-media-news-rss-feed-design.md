# Media news RSS in global feed — design

**Date:** 2026-12-21
**Status:** approved — implementation pending
**Feature slug:** `media-news-rss-feed`

This document is the approved design for ingesting three public film-news RSS feeds, clustering duplicate stories, and showing those clusters in the global feed as a third tab **Новости**, interleaved by time on **Все** and **Не видел**.

---

## 1. Context

The Mini App global feed (`GET /api/feed/global`) currently merges rated cards and feed posts. Product wants film-industry news in the same stream so the feed stays useful when social activity is quiet.

Agreed product:

- Tabs on `FeedPage`: **Все | Не видел | Новости**.
- Remove the **Со мной / Без меня** control. The client stops sending `exclude_own`. The backend may leave the query parameter unused.
- **Все** and **Не видел** keep the existing card/post merge and also interleave news clusters by `published_at` / `sort_at`.
- **Не видел** filters do **not** apply to news. News is global: every viewer sees the same clusters.
- **Новости** returns clusters only, same sort field.
- Sources (seeded): Kinopoisk `https://www.kinopoisk.ru/news.rss`, Film.ru `https://www.film.ru/rss.xml`, KG-Portal `https://kg-portal.ru/rss/news_all.rss`.
- v1 images are external hotlinks (`image_url`). Tap opens the source `link` via the existing Telegram `openLink` pattern.
- No reactions, comments, SSE bump, per-user dismiss, or RustFS image mirror.

---

## 2. Goals

1. Persist RSS sources, items, clusters, and cluster members in Postgres.
2. Poll the three feeds every 5 minutes with conditional GET, 2 seconds between sources, and 45-minute backoff on HTTP 403/429.
3. Deduplicate the same story across sources inside a 48-hour window using quoted-title anchors or Jaccard ≥ 0.55 on normalized title tokens.
4. Expose clusters on `GET /api/feed/global` with `kind=news` and as `kind: "media_news"` items in `kind=all` and `kind=not_seen`.
5. Ship a third feed tab and a `MediaNewsFeedCard` that hotlinks the image and opens the external article.

Non-goals are listed in section 11.

---

## 3. Architecture

```mermaid
flowchart LR
  subgraph worker [filmony-worker]
    PollTask[media_news.poll_rss]
    PollTask --> Fetch[HTTP conditional GET]
    Fetch --> Parse[gofeed parse]
    Parse --> Upsert[Upsert items]
    Upsert --> Cluster[Cluster dedup]
    Cluster --> Reschedule[Enqueue next in 5m]
  end
  subgraph db [Postgres]
    Source[media_rss_source]
    Item[media_news_item]
    ClusterT[media_news_cluster]
    Member[media_news_cluster_member]
  end
  subgraph api [filmony-api]
    GlobalFeed["GET /api/feed/global"]
  end
  PollTask --> Source
  Upsert --> Item
  Cluster --> ClusterT
  GlobalFeed --> ClusterT
```

Layers:

| Layer | Responsibility |
|-------|----------------|
| `filmony-worker` | Asynq task `tasks.media_news.poll_rss`: fetch, parse, upsert, cluster, self-reschedule |
| `internal/medianews/` | Fetch, parse, cluster, poll, hydrate — no HTTP request types |
| Postgres | Four tables plus seeded sources |
| `internal/feed/global.go` | SQL union of cards, posts, and news clusters; hydrate `media_news` JSON |
| `filmony-api` | Existing `GET /api/feed/global`; new query value `kind=news` |
| Frontend `FeedPage` | Third segment, news card, remove hide-mine control |

Feed merge extends the existing `fetchGlobalEntries` card ∪ post pattern:

- News branch: `kind = news`, `kind_rank = 2`, `eid = cluster.id`, `sort_at = date_trunc('second', c.sort_at AT TIME ZONE 'UTC')`.
- `kind=news` → news branch only.
- `kind=all` and `kind=not_seen` → existing card/post unions **plus** `UNION ALL` news branch.
- Cursor `gf1.` reuses `encodeGlobalCursor`. Decoding treats kind string `news` in the merged scan.

Hydration in `ListGlobal`: after `fetchGlobalEntries`, load cluster rows by IDs and emit `FeedPageItem` maps with `kind: "media_news"` (same hydrate pattern as `cards.FeedPage`).

---

## 4. Data model

Goose migration, for example `apps/backend-go/db/migrations/20261221100000_media_news_rss.sql`. Mirror tables in `apps/backend-go/db/schema.sql` after the migration lands. Seed the three sources in the migration (or a one-shot CLI seed after migrate).

### `media_rss_source`

| Column | Role |
|--------|------|
| `id` | PK |
| `slug` | Stable id: `kinopoisk`, `filmru`, `kgportal` |
| `feed_url` | RSS URL |
| `enabled` | Poll only when true |
| `etag` | Last `ETag` for `If-None-Match` |
| `last_modified` | Last `Last-Modified` for `If-Modified-Since` |
| `last_polled_at` | Last attempt |
| `last_success_at` | Last 200 or 304 |
| `last_error` | Last failure text |
| `backoff_until` | Skip source until this instant after 403/429 |

### `media_news_item`

| Column | Role |
|--------|------|
| `id` | PK |
| `source_id` | FK → `media_rss_source` |
| `guid` | RSS guid or fallback link |
| `title` | Plain title |
| `summary` | HTML stripped to plain text |
| `link` | Canonical article URL |
| `image_url` | Enclosure URL or first `<img>` in description; nullable |
| `published_at` | Item pubDate (UTC) |
| `fetched_at` | Ingest time |

Constraint: **UNIQUE (`source_id`, `guid`)**. Re-poll upserts title/summary/link/image when the guid already exists; clustering runs only for newly inserted items.

### `media_news_cluster`

| Column | Role |
|--------|------|
| `id` | PK |
| `sort_at` | Cluster time used in the feed (canonical item `published_at`, truncated to the second in SQL) |
| `canonical_title` | Display title |
| `canonical_link` | Display / tap URL |
| `primary_image_url` | Hotlink; nullable |
| `primary_source_id` | Source of the canonical row |
| `created_at` | Cluster insert time |

### `media_news_cluster_member`

| Column | Role |
|--------|------|
| `cluster_id` | FK → `media_news_cluster` |
| `item_id` | FK → `media_news_item`, **UNIQUE** (one cluster per item) |

Seed rows:

| slug | feed_url |
|------|----------|
| `kinopoisk` | `https://www.kinopoisk.ru/news.rss` |
| `filmru` | `https://www.film.ru/rss.xml` |
| `kgportal` | `https://kg-portal.ru/rss/news_all.rss` |

---

## 5. Data flow

1. Worker starts and enqueues `tasks.media_news.poll_rss` if none is pending.
2. Handler loads enabled sources whose `backoff_until` is null or in the past.
3. For each source, in sequence: conditional GET → parse → upsert items → cluster new items → write source metadata (`etag`, `last_modified`, timestamps, error, backoff).
4. Sleep 2 seconds between source GETs.
5. Handler enqueues the same task with `ProcessIn(5 * time.Minute)` and a Unique TTL so jobs do not pile up.
6. Client calls `GET /api/feed/global?kind=all|not_seen|news`.
7. API unions cards, posts, and/or clusters by `sort_at`, hydrates news rows, returns JSON.
8. UI renders `media_news` with `MediaNewsFeedCard`. Tap opens `link` externally. Image loads from `image_url` as a hotlink.

Optional secondary path: `filmony-cli media-news poll` for a manual run. Host cron is not required for v1.

---

## 6. Poll

Constants:

| Setting | Value |
|---------|--------|
| Interval | 5 minutes |
| Gap between sources | 2 seconds |
| HTTP timeout | 30 seconds |
| User-Agent | Stable browser-like UA (same in dev and prod) |
| Conditional headers | `If-None-Match` from `etag`, `If-Modified-Since` from `last_modified` |
| Backoff on 403 or 429 | `backoff_until = now + 45 minutes` |
| 304 | Treat as success; keep existing items; update `last_success_at` |
| 200 | Parse body; store new `ETag` / `Last-Modified` when present |

Kinopoisk `max-age=14400` still allows frequent conditional GETs. A burst of five 200s from one IP was observed in research; the 5-minute cadence plus 2s gap is the v1 schedule.

On 403/429: set backoff, store `last_error`, continue to the next source after the 2s gap. Do not retry the failed source until `backoff_until`.

Package files:

| File | Responsibility |
|------|----------------|
| `internal/medianews/fetch.go` | HTTP client, conditional GET, 304/200/403/429 handling |
| `internal/medianews/parse.go` | `github.com/mmcdole/gofeed`; strip HTML to `summary`; `image_url` from enclosure or first `<img>` |
| `internal/medianews/cluster.go` | Dedup and canonical field selection |
| `internal/medianews/poll.go` | `PollAllSources(ctx, pool)`: sequential sources, 2s sleep, metadata updates |
| `internal/medianews/hydrate.go` | `HydrateClusters` for API JSON |

Worker wiring:

- Task type `tasks.media_news.poll_rss` in `internal/jobs/types.go`.
- Handler in `internal/worker/asynq.go` or `medianews_tasks.go`.
- On `cmd/filmony-worker` startup: enqueue one task if none pending (or always schedule the first run).
- Handler end: `EnqueueContext` same task with `ProcessIn(5 * time.Minute)` + Unique TTL.

---

## 7. Clustering

Clustering runs only when a **new** `media_news_item` is inserted.

1. Normalize the title: lowercase, strip punctuation, split on whitespace.
2. Extract quoted-title anchors from `«…»` and `"…"`.
3. Candidate clusters: those whose `sort_at` is within **±48 hours** of the new item’s `published_at`.
4. Match if either:
   - a quoted-title anchor equals an anchor already stored for a member of the candidate cluster, or
   - Jaccard similarity of normalized title tokens with length **≥ 4** is **≥ 0.55**.
5. If a match exists, insert `media_news_cluster_member` for the existing cluster. Otherwise create a new cluster and member.
6. Recompute canonical fields: prefer a member that has `image_url`, then the earliest `published_at`. Set `canonical_title`, `canonical_link`, `primary_image_url`, `primary_source_id`, and `sort_at` from that canonical member.

One item belongs to exactly one cluster. A cluster may have members from one, two, or three sources.

---

## 8. API JSON

Endpoint: `GET /api/feed/global`.

Query:

| Param | Values |
|-------|--------|
| `kind` | `all` (default), `not_seen`, `cards`, `posts`, **`news`** |
| `cursor` | Existing `gf1.` cursor |
| `limit` | Existing page size |

`handlers_feed.go` stays a thin parse/auth/call. The only contract addition is the `kind=news` query value. `exclude_own` may remain accepted and unused.

News item in the `items` array:

```json
{
  "kind": "media_news",
  "id": 42,
  "title": "«Дюна: Часть третья» получила дату премьеры",
  "summary": "Студия назвала дату выхода третьей части.",
  "link": "https://www.kinopoisk.ru/media/news/4000000/",
  "image_url": "https://avatars.mds.yandex.net/get-kinopoisk-image/example/orig",
  "published_at": "2026-12-21T10:15:00Z",
  "sort_at": "2026-12-21T10:15:00Z",
  "source": {
    "slug": "kinopoisk",
    "name": "Кинопоиск"
  }
}
```

Rules:

- `id` is `media_news_cluster.id`.
- `title` / `link` / `image_url` come from cluster canonical fields. `image_url` may be `null`.
- `published_at` and `sort_at` are the cluster `sort_at` in UTC RFC3339.
- `source` is the primary source slug and a short display name (`Кинопоиск`, `Film.ru`, `KG-Portal`).
- News items have no `user`, reactions, comments, or card fields.
- `kind=all` and `kind=not_seen` interleave `media_news` with existing card and post items by `sort_at` descending (same `kind_rank` / `eid` tie-break as the current merge).
- `kind=news` returns only `media_news` items.
- `kind=not_seen` still applies watched/planned filters to **cards**. News clusters are included regardless of the viewer’s watch state.
- Pagination uses the same `gf1.` cursor. The encoded entry kind for a news row is `news`.

Example page envelope (unchanged shape):

```json
{
  "items": [],
  "next_cursor": "gf1.example"
}
```

---

## 9. Frontend

| Change | Location |
|--------|----------|
| Add `'news'` to `GlobalFeedKind` | `apps/frontend/src/api/profileTypes.ts` |
| `FeedPageItem` union + `normalizeFeedPageItem` branch `media_news` | `apps/frontend/src/api/feedListPageTypes.ts`, `apps/frontend/src/api/cardApi.ts` |
| Third segment **Все \| Не видел \| Новости**; remove **Со мной / Без меня** | `apps/frontend/src/pages/FeedPage.tsx` |
| Drop `hideMine` / `excludeOwn` from hook and cache; keys are `(kind)` only | `useGlobalFeed.ts`, `feedQueryKeys.ts`, `globalFeedCacheHydration.ts`, `globalFeedCacheStorage.ts`, `prefetchNavTargets.ts` |
| New card | `apps/frontend/src/components/feed/MediaNewsFeedCard.tsx` — Telegram UI `Cell`/`Card` style, poster from `image_url` hotlink, source label, title, summary |
| Render in list | `FeedPage.tsx` `renderFeedEntry`; subtitle copy per tab |
| Prefetch / hydrate kinds | Include `'news'` |

UX:

- Tap the card → Telegram `openLink` (or the project’s existing external-link helper) with `link`.
- Missing `image_url` → card without poster, title and source still shown.
- No reaction strip, no comment thread, no dismiss control.
- Empty **Новости** tab: empty state until the first successful poll writes clusters.
- Loading and error states follow existing `FeedPage` patterns.

---

## 10. Tests

Docker-first (`make backend-test` / `make backend-test-one`).

| Layer | Files | Coverage |
|-------|--------|----------|
| Unit | `apps/backend-go/tests/unit/medianews/` | Quoted-title anchors, Jaccard ≥ 0.55 / below threshold, 48h window miss, HTML strip, date parse |
| Unit (optional) | `apps/backend-go/internal/medianews/*_test.go` | Same logic next to the package if preferred |
| Unit | `apps/backend-go/internal/feed/global_sql_test.go` (extend) | News branch present; `kind=not_seen` union includes news without applying not_seen filters to clusters |
| Integration | `apps/backend-go/tests/integration/get_feed_global_media_news_test.go` | Insert source + item + cluster via SQL; `kind=news` returns the cluster; `kind=all` interleaves by `sort_at`; cursor page 2; `kind=not_seen` still returns the news item |

Frontend: `cd apps/frontend && npm run lint && npm run build`. Add or extend frontend tests only where feed-kind coverage already exists.

Manual:

1. Worker running → wait 5–10 minutes or run CLI poll → rows in `media_news_*`.
2. Tab **Новости** shows clusters; **Все** mixes news with cards/posts by time.
3. Same story from two sources → one cluster (check `media_news_cluster_member`).
4. Kinopoisk / Film.ru / KG links open in the browser.

---

## 11. Out of scope

- Mirroring images to RustFS.
- Reactions or comments on news.
- `feed_head_version` / SSE bump when new clusters arrive.
- Per-user dismiss of clusters.
- Removing the `exclude_own` query parameter from the API (client simply stops sending it).
- Host crontab as the primary scheduler (worker self-reschedule is the v1 path).
- Additional RSS sources beyond the three seeded feeds.
- In-app article reader; tap always opens the external `link`.

---

## 12. Risks

- **403 / 429** on fetch: 45-minute backoff and log; worker must use a stable User-Agent.
- **not_seen + news**: news is global and may dominate the tab when social activity is quiet. Accepted for the current small user set.
- **Hotlinked images**: third-party CDNs may block or expire URLs; the card must render without a poster.
- **Cluster false merges / splits**: 0.55 Jaccard and quoted anchors are the v1 heuristic; operators inspect `media_news_cluster_member` if a story duplicates or over-merges.
