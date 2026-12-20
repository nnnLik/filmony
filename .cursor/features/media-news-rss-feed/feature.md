# Feature Request Template

## Metadata
- Feature slug: `media-news-rss-feed`
- Title: RSS media news in the global feed (tab Новости)
- Status: complete
- Author: r.makkhmudov
- Created at: 2026-12-21
- Priority: high
- Target area: backend + frontend

## Problem
- What user/problem are we solving?
  The global feed only shows rated cards and posts. When friends are quiet, the stream looks empty. Product wants film-industry news from Kinopoisk, Film.ru, and KG-Portal in the same feed, with a dedicated **Новости** tab.
- Why is this important now?
  The Go worker (Asynq) and global feed merge already exist. Seeding three public RSS URLs, clustering duplicate headlines, and adding one feed kind ships the tab without a new client surface.

## Scope
- In scope:
  - Third feed tab **Все | Не видел | Новости** on `FeedPage`.
  - Remove the **Со мной / Без меня** button; client stops sending `exclude_own`.
  - Merge RSS clusters into `GET /api/feed/global` by `published_at` / cluster `sort_at` for `kind=all` and `kind=not_seen`.
  - `kind=not_seen` still includes news. News is global; not_seen filters do not apply to news.
  - `kind=news` returns clusters only.
  - Sources: `https://www.kinopoisk.ru/news.rss`, `https://www.film.ru/rss.xml`, `https://kg-portal.ru/rss/news_all.rss`.
  - Poll every 5 minutes with conditional GET, 2 seconds between sources, 45-minute backoff on HTTP 403/429.
  - Tables `media_rss_source`, `media_news_item`, `media_news_cluster`, `media_news_cluster_member`.
  - Cluster dedup in a 48-hour window: quoted-title anchors (`«…»` / `"…"`) or Jaccard ≥ 0.55 on normalized title tokens (≥ 4 chars).
  - API item `kind: "media_news"`. Image is an external hotlink. Tap opens the source `link`.
- Out of scope:
  - Reactions and comments on news.
  - SSE / `feed_head_version` bump for news.
  - Per-user dismiss of clusters.
  - RustFS image mirror.
  - Removing the unused `exclude_own` query parameter from the API.
  - Extra RSS sources and an in-app article reader.

## Functional Requirements
- [x] Goose migration creates the four `media_*` tables, unique `(source_id, guid)` on items, unique `item_id` on cluster members, and seeds the three RSS sources. `schema.sql` matches.
- [x] Worker polls enabled sources every 5 minutes: conditional GET (`ETag` / `Last-Modified`), 2s gap, 30s timeout, stable User-Agent. HTTP 304 is success. HTTP 403/429 sets `backoff_until` 45 minutes ahead.
- [x] New items upsert by guid; clustering attaches a new item to an existing cluster in the ±48h window when a quoted-title anchor matches or Jaccard ≥ 0.55; otherwise a new cluster is created. Canonical title/link/image prefer a row with `image_url`, then earliest `published_at`.
- [x] `GET /api/feed/global?kind=news` returns hydrated clusters as `kind: "media_news"`. `kind=all` and `kind=not_seen` interleave those items by `sort_at` with cards and posts. `gf1.` cursor continues across pages.
- [x] Frontend shows **Все | Не видел | Новости**, hides **Со мной / Без меня**, renders `MediaNewsFeedCard` (hotlinked image, source label), and opens `link` externally on tap. Cache/query keys drop `hideMine` / `excludeOwn`.
- [x] News cards have no reactions, comments, or dismiss control.

## Acceptance Criteria
- [x] After a successful poll (or SQL fixture), **Новости** lists clusters newest `sort_at` first.
- [x] On **Все**, a news cluster older than a friend’s card appears below that card; a newer cluster appears above.
- [x] On **Не видел**, news clusters still appear even when the viewer has already rated the related films (news is not filtered).
- [x] The same headline from two sources within 48 hours produces one cluster with two members.
- [x] Tap opens the Kinopoisk / Film.ru / KG article in the browser. Image loads from the source URL.
- [x] The **Со мной / Без меня** control is gone from the feed header.
- [x] `make backend-test` and `cd apps/frontend && npm run lint && npm run build` pass.

## Constraints
- Technical constraints:
  - Go backend only: `apps/backend-go/`, goose migrations, sqlc or narrow domain SQL, Asynq on `filmony-worker`.
  - Domain package `internal/medianews/`; HTTP handlers stay thin.
  - Tests under `apps/backend-go/tests/unit/` and `tests/integration/`. Run inside Docker.
  - Design spec: `docs/superpowers/specs/2026-12-21-media-news-rss-feed-design.md`.
- Product/design constraints:
  - News is global, not per-user.
  - v1 images are hotlinks; no object-storage copy.
  - No social actions on news items.

## References
- Related issue/ticket: none
- Related files/modules:
  - `docs/superpowers/specs/2026-12-21-media-news-rss-feed-design.md`
  - `docs/features/media-news-rss-feed.md`
  - `apps/backend-go/internal/feed/global.go`
  - `apps/backend-go/internal/transport/http/api/handlers_feed.go`
  - `apps/backend-go/internal/jobs/types.go`
  - `apps/backend-go/internal/worker/asynq.go`
  - `apps/backend-go/cmd/filmony-worker/main.go`
  - `apps/backend-go/db/schema.sql`
  - `apps/frontend/src/pages/FeedPage.tsx`
  - `apps/frontend/src/hooks/useGlobalFeed.ts`
  - `apps/frontend/src/api/profileTypes.ts`
  - `apps/frontend/src/api/feedListPageTypes.ts`
  - `apps/frontend/src/api/cardApi.ts`
