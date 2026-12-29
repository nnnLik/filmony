# Result — media-news-rss-feed

Status: complete

## What shipped

- Third global-feed tab **Новости**; header tabs are **Все | Не видел | Новости**.
- **Со мной / Без меня** is removed from the feed header; the client no longer sends `exclude_own`.
- Worker polls three RSS sources every 5 minutes via Asynq (`tasks.media_news.poll_rss`): Kinopoisk, Film.ru, KG-Portal.
- Items and clusters are stored in `media_rss_source`, `media_news_item`, `media_news_cluster`, `media_news_cluster_member`. Duplicate headlines cluster in a 48-hour window.
- `GET /api/feed/global` with `kind=all|not_seen|news` merges clusters by `sort_at`. `kind=news` returns clusters only. News stays global on **Не видел**.
- `MediaNewsFeedCard` hotlinks the source image and opens the article via `openExternalUrl`. No reactions, comments, or dismiss.

## Changed files

- `apps/backend-go/db/migrations/20261221100000_media_news_rss.sql`
- `apps/backend-go/db/schema.sql`
- `apps/backend-go/internal/medianews/parse.go`
- `apps/backend-go/internal/medianews/fetch.go`
- `apps/backend-go/internal/medianews/hydrate.go`
- `apps/backend-go/internal/medianews/poll.go`
- `apps/backend-go/internal/medianews/cluster.go`
- `apps/backend-go/internal/medianews/labels.go`
- `apps/backend-go/internal/feed/global.go`
- `apps/backend-go/internal/worker/medianews_tasks.go`
- `apps/backend-go/cmd/filmony-worker/main.go`
- `apps/backend-go/cmd/filmony-cli/cmd/media_news.go`
- `apps/frontend/src/pages/FeedPage.tsx`
- `apps/frontend/src/components/feed/MediaNewsFeedCard.tsx`
- `apps/frontend/src/hooks/useGlobalFeed.ts`
- `apps/backend-go/tests/unit/medianews/`
- `apps/backend-go/tests/integration/get_feed_global_media_news_test.go`
- `docs/features/media-news-rss-feed.md`

## Verification

- Docker backend-go-tool: `go test` unit packages including `./tests/unit/medianews/` passed.
- `go test -tags=integration -run TestFeedGlobalMediaNews` passed against throwaway `filmony-test-pg` (homelab-postgres was crash-looping: invalid checkpoint).
- golangci-lint on changed packages: 0 issues.
- `cd apps/frontend && npm run lint && npm run build` succeeded (pre-existing `FeedVirtualizedList` compiler warning).
- Full integration suite on a schema.sql-only throwaway DB failed on pre-existing missing migration objects (`year_recap_snapshot`, `reaction_type.shortcode`, etc.) unrelated to this feature.

## Known limitations

- Images are hotlinked from the source URL.
- No SSE bump for news.
- Worker and API must be migrated and restarted before the tab has live rows.
- Live RSS poll was not executed in this session.
- homelab-postgres is currently unhealthy.

## Next steps

- `make migrate` on the real DB.
- Restart `filmony-worker` so the poll starts.
- Open the feed tabs and confirm **Новости** and interleaved **Все** / **Не видел**.
