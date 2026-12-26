# Implementation Plan

## Feature
- Slug: `feed-freshness-audio-news`
- Source spec: `docs/superpowers/specs/2026-12-26-feed-freshness-audio-news-design.md`
- Feature request: `.cursor/features/feed-freshness-audio-news/feature.md`

## Goal
- Desired outcome: Feed at scroll top auto-refreshes when SSE head advances; own creates await feed invalidation; medianews bumps head once per batch with new clusters; card vibe audio uploads and plays via unified prefix and proxy; users can hide news on **Все** and **Не видел** via `exclude_news` and a persisted toggle.

## Assumptions
- `liveHeadVersion`, `ackHeadVersion`, SSE, and FAB already exist on `FeedPage`.
- `globalFeedQueryRootKey` and infinite query per `kind` exist in `useGlobalFeed` / `feedQueryKeys`.
- Medianews merge and `media_news` branch ship under `media-news-rss-feed`.
- Backend 8 MB audio limit already enforced on upload endpoint.
- HOT has two `in_progress` slugs; this feature stays in BACKLOG + `active/` until promotion.

## Step-by-Step Plan

### 1. Design artifact and feature registry
1. Approved design in `docs/superpowers/specs/2026-12-26-feed-freshness-audio-news-design.md`.
2. `.cursor/features/feed-freshness-audio-news/feature.md`, this `plan.md`, `progress.md`.
3. BACKLOG entry under **In flight (not HOT, cap reached)** — not HOT until slot frees.
4. Closeout: `result.md`, `docs/features/feed-freshness-audio-news.md`, action-log fragment.

### 2. Feed head refresh (frontend)
5. Add scroll listener on feed scroll container; track `scrollY <= 12`.
6. When at top and `liveHeadVersion > ackHeadVersion`, debounce (300–500 ms) a single `refetchQueries` for the active infinite query key `(kind, excludeNews, …)` — not global `resetQueries`.
7. On successful refetch, set `ackHeadVersion` to current `liveHeadVersion` (same as manual refresh success path).
8. When `scrollY > 12`, leave FAB/dot logic unchanged; no auto refetch.
9. Adjust `useGlobalFeed` so head-forced refetch does not leave stale rows from `keepPreviousData` (disable placeholder for that fetch or equivalent).
10. `CreateCardPage` / post create: `await invalidateQueries({ queryKey: globalFeedQueryRootKey, refetchType: 'active' })`; navigate with `state: { feedRefresh: true }`.
11. `FeedPage`: on mount with `feedRefresh`, ensure active query refetches; update IndexedDB first-page snapshot after successful refetch for current key.

### 3. Medianews FeedHead bump (backend)
12. In poll handler after batch, detect count of **newly inserted** clusters (not guid-only updates, not empty/304-only batch).
13. If count > 0, call existing `FeedHead.Bump` once per handler completion.
14. Integration test: insert path bumps; 304-only poll does not.

### 4. Exclude news (backend + frontend)
15. Parse `exclude_news` boolean on `GET /api/feed/global` in `handlers_feed.go`.
16. Add sqlc queries / branches for `kind=all` and `kind=not_seen` without `media_news` UNION when `exclude_news=true`.
17. Ignore `exclude_news` when `kind=news`.
18. Frontend: localStorage default `false`; header toggle on **Все** / **Не видел** only.
19. Extend `feedQueryKeys`, `useGlobalFeed`, `globalFeedCacheHydration`, `globalFeedCacheStorage` with `excludeNews`.
20. API client passes `exclude_news` when true.
21. Integration test `get_feed_global_exclude_news_test.go`.

### 5. Card vibe audio (backend + frontend)
22. Change upload path generation to `user_media/movie_card_audio/{userId}/…`.
23. Extend media proxy to resolve legacy `card-audio/` keys and new prefix.
24. Extend `movieCardAudioSrc` to rewrite stored keys to `/api/cards/media/…`.
25. Implement `CardVibeAudioSection`: create flow pending file + post-create upload; edit flow player + replace; 8 MB client check.
26. Wire into create and edit card pages; remove duplicate upload UI if any.
27. Integration test upload + GET proxy for new and legacy key fixture.

### 6. Verification
28. `make backend-test` and targeted integration tests.
29. `cd apps/frontend && npm run lint && npm run build`.
30. Manual: SSE at scroll top; create card with audio; exclude news toggle; **Новости** unaffected.

## Dependencies
- `media-news-rss-feed` shipped (news branch in global feed).
- Existing FeedHead / SSE contract unchanged except medianews caller added.

## Risks
- Debounced refetch racing with user scroll — FAB fallback.
- Cache key proliferation for `excludeNews` — intentional isolation.
