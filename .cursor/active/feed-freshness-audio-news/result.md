# Result — feed-freshness-audio-news

Status: complete

## What shipped

- **Feed freshness:** debounced auto-refetch at scroll top when SSE `liveHeadVersion` advances; FAB/dot unchanged when scrolled; `keepPreviousData` no longer leaves a stale first page after head refresh; create card/post flows await global feed invalidation; navigation `feedRefresh` state; medianews poll bumps `FeedHead` once per batch when new clusters are inserted.
- **Card vibe audio:** upload prefix `user_media/movie_card_audio/{userId}/`; legacy `card-audio/` proxied; `movieCardAudioMedia` rewrites to `/api/cards/media/{key}`; shared `CardVibeAudioSection` on create and edit; 8 MB limit.
- **Exclude news:** `exclude_news` on `GET /api/feed/global` (sqlc paths without news UNION for all/not_seen); header toggle on **Все** / **Не видел**; query and IndexedDB cache keys include `excludeNews`; **Новости** tab unchanged.

## Changed files

- `apps/backend-go/db/queries/feed.sql`
- `apps/backend-go/internal/platform/db/feed.sql.go`
- `apps/backend-go/internal/feed/global.go`
- `apps/backend-go/internal/feed/global_fetch.go`
- `apps/backend-go/internal/transport/http/api/handlers_feed.go`
- `apps/backend-go/internal/transport/http/api/handlers_parity.go`
- `apps/backend-go/internal/medianews/poll.go`
- `apps/backend-go/internal/worker/medianews_tasks.go`
- `apps/backend-go/cmd/filmony-cli/cmd/media_news.go`
- `apps/backend-go/internal/cards/media_key.go`
- `apps/backend-go/internal/cards/planned_context.go`
- `apps/backend-go/tests/unit/cards/media_key_test.go`
- `apps/backend-go/tests/integration/get_feed_global_media_news_test.go`
- `apps/backend-go/tests/integration/get_card_media_audio_test.go`
- `apps/frontend/src/pages/FeedPage.tsx`
- `apps/frontend/src/hooks/useGlobalFeed.ts`
- `apps/frontend/src/feed/feedQueryKeys.ts`
- `apps/frontend/src/lib/globalFeedExcludeNews.ts`
- `apps/frontend/src/lib/globalFeedCacheHydration.ts`
- `apps/frontend/src/lib/globalFeedCacheStorage.ts`
- `apps/frontend/src/lib/globalFeedCacheStorage.test.ts`
- `apps/frontend/src/lib/feedScrollRestore.ts`
- `apps/frontend/src/lib/movieCardAudioMedia.ts`
- `apps/frontend/src/lib/prefetchNavTargets.ts`
- `apps/frontend/src/pages/CreateCardPage.tsx`
- `apps/frontend/src/pages/EditMovieCardPage.tsx`
- `apps/frontend/src/components/create/RatedCardScrollForm.tsx`
- `apps/frontend/src/components/cards/CardVibeAudioSection.tsx`
- `apps/frontend/src/components/feed/FeedComposeSheet.tsx`
- `apps/frontend/src/api/cardApi.ts`
- `apps/frontend/src/components/profile/AchievementsPanel.tsx`
- `docs/features/feed-freshness-audio-news.md`
- `docs/features/media-news-rss-feed.md`
- `docs/features/audio-vibe-cards.md`
- `docs/superpowers/specs/2026-12-26-feed-freshness-audio-news-design.md`

## Verification

- `make backend-lint` — pass
- `make backend-build` — pass
- `make backend-test-one target=./tests/unit/cards/... -run TestMediaKey` (media_key unit) — pass
- Integration (throwaway DB): `go test -tags=integration -run TestFeedGlobalMediaNews` — pass
- Integration (throwaway DB): card media audio test — pass
- `cd apps/frontend && npm run lint` — pass (pre-existing `FeedVirtualizedList` warning)
- `cd apps/frontend && npm run build` — pass
- `globalFeedCacheStorage` unit tests — 4/4 pass

## Known limitations

- Legacy audio keys are not migrated in S3; only proxy mapping.
- `exclude_news` is a client-driven query flag only (no server-side user preference).
- Feature stayed in BACKLOG / `active/` (HOT cap 2 `in_progress`).

## Docs

- `docs/features/feed-freshness-audio-news.md`
- Updates to `docs/features/media-news-rss-feed.md`, `docs/features/audio-vibe-cards.md`
