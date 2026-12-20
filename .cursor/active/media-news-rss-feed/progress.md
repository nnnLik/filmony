# Progress Log

## Feature
- Slug: media-news-rss-feed
- Status: complete

## Action Entries
### 2026-12-21
- Action type: docs
- Summary: Lifecycle docs created 2026-12-21. Design spec, feature.md, active plan.md, and HOT in_progress entry are in place. Application code is not started.
- Files:
  - `docs/superpowers/specs/2026-12-21-media-news-rss-feed-design.md`
  - `.cursor/features/media-news-rss-feed/feature.md`
  - `.cursor/active/media-news-rss-feed/plan.md`
  - `.cursor/active/media-news-rss-feed/progress.md`
  - `.cursor/HOT.md`
- Verification:
  - n/a (docs only)
- Notes:
  - Status remains `in_progress` until implementation, tests, result.md, and `docs/features/media-news-rss-feed.md` land.

### 2026-12-21T012200Z
- Action type: closeout
- Summary: Third feed tab **Новости**; **Со мной** removed; RSS poll every 5 min; clusters merge into `GET /api/feed/global` by `sort_at`; `MediaNewsFeedCard` hotlink + `openExternalUrl`.
- Files:
  - `apps/backend-go/db/migrations/20261221100000_media_news_rss.sql`
  - `apps/backend-go/db/schema.sql`
  - `apps/backend-go/internal/medianews/`
  - `apps/backend-go/internal/feed/global.go`
  - `apps/backend-go/internal/worker/medianews_tasks.go`
  - `apps/backend-go/cmd/filmony-worker/main.go`
  - `apps/backend-go/cmd/filmony-cli/cmd/media_news.go`
  - `apps/frontend/src/pages/FeedPage.tsx`
  - `apps/frontend/src/components/feed/MediaNewsFeedCard.tsx`
  - `apps/frontend/src/hooks/useGlobalFeed.ts`
  - `apps/backend-go/tests/unit/medianews/`
  - `apps/backend-go/tests/integration/get_feed_global_media_news_test.go`
  - `.cursor/active/media-news-rss-feed/result.md`
  - `docs/features/media-news-rss-feed.md`
- Verification:
  - Docker backend-go-tool: `go test` unit packages including `./tests/unit/medianews/` passed
  - `go test -tags=integration -run TestFeedGlobalMediaNews` passed against throwaway `filmony-test-pg`
  - golangci-lint on changed packages: 0 issues
  - `cd apps/frontend && npm run lint && npm run build` succeeded
- Notes:
  - Status is `complete`. Live RSS poll and real-DB migrate were not run in this session. homelab-postgres is unhealthy.
