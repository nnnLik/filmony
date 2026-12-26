# Feed freshness, card vibe audio, exclude-news toggle — design

**Date:** 2026-12-26
**Status:** implemented
**Feature slug:** `feed-freshness-audio-news`

This document is the approved design for three related feed and card improvements: automatic head refresh when the user is at the top of the feed, fixing card vibe audio upload/playback with a shared create/edit UI, and a user toggle to hide media news on **Все** and **Не видел** while keeping the **Новости** tab unchanged.

---

## 1. Context

The Mini App global feed (`GET /api/feed/global`) uses React Query with a 2-minute `staleTime`, `keepPreviousData` on infinite queries, and an IndexedDB first-page snapshot so the list feels instant on return. Live updates arrive over SSE as `liveHeadVersion` bumps, but the client only shows a FAB/dot and requires a manual pull-to-refresh or FAB tap. Creating a card or post calls `invalidateQueries` without awaiting refetch, so the author's own item may not appear until stale data expires. The medianews worker ingest path does not bump `FeedHead`, so RSS clusters never raise `liveHeadVersion`.

Card vibe audio on create has no upload UI; on edit, upload works but playback fails because Go stores object keys under `card-audio/` while the media proxy and Telegram delivery expect `user_media/movie_card_audio/`. Edit has no inline player. CDN URLs with `crossOrigin=anonymous` can fail CORS.

Media news (`kind: media_news`) is merged into `kind=all` and `kind=not_seen` per `media-news-rss-feed`. Some users want a control to hide news on those tabs without losing the dedicated **Новости** tab.

---

## 2. Goals

1. When the user is scrolled to the top of the active feed tab (`scrollY <= 12`), if `liveHeadVersion > ackHeadVersion`, perform one debounced refetch of the active infinite global-feed query (not `resetQueries` of the whole React Query stack).
2. When scrolled down, preserve the existing FAB/dot behavior; do no automatic refetch.
3. After the user creates their own card or post, await `invalidateQueries` on `globalFeedQueryRootKey` with `refetchType: 'active'`; `FeedPage` honors `location.state.feedRefresh` when navigating back from create flows.
4. Ensure `keepPreviousData` does not keep showing a stale first page after a forced head refresh at scroll top.
5. Bump `FeedHead` once per medianews poll batch only when new clusters were inserted (not on 304-only polls or duplicate guid upserts).
6. Align new card vibe audio uploads to `user_media/movie_card_audio/{userId}/`; keep legacy `card-audio/` keys playable via proxy mapping; share `CardVibeAudioSection` on create (pending file, upload after create) and edit (player preview); 8 MB limit matching backend.
7. Add `exclude_news` query parameter on `GET /api/feed/global`; ignored when `kind=news`. New sqlc-backed queries without the `media_news` UNION for `all` and `not_seen`. Frontend localStorage toggle; query keys and offline cache include `excludeNews`; toggle hidden or disabled on **Новости**.

Non-goals are listed in section 11.

---

## 3. Architecture

```mermaid
flowchart TB
  subgraph sse [SSE / live head]
    SSE[SSE feed_head_version]
    SSE --> LHV[liveHeadVersion in client]
  end
  subgraph feedUI [FeedPage + useGlobalFeed]
    Scroll[scrollY <= 12 gate]
    Debounce[debounced refetch once]
    FAB[FAB / dot when scrolled]
    LHV --> Scroll
    LHV --> FAB
    Scroll --> Debounce
    Debounce --> RQ[active infinite query refetch]
  end
  subgraph create [CreateCard / CreatePost]
    Inv[await invalidateQueries root + active]
    Nav[location.state.feedRefresh]
    Inv --> Nav
    Nav --> RQ
  end
  subgraph worker [filmony-worker medianews]
    Poll[poll_rss batch]
    NewCl[new clusters inserted]
    Poll --> NewCl
    NewCl --> Bump[FeedHead.Bump once]
    Bump --> SSE
  end
  subgraph api [filmony-api]
    Global["GET /api/feed/global?exclude_news="]
    AudioProxy["/api/cards/media/{key}"]
    Upload[upload key prefix fix]
  end
  RQ --> Global
  Upload --> AudioProxy
```

Layers:

| Layer | Responsibility |
|-------|----------------|
| Frontend `FeedPage` / `useGlobalFeed` | Scroll-top head ack, debounced refetch, FAB when not at top; `excludeNews` in keys and UI toggle |
| Frontend `CreateCardPage` / post create | Await invalidation; navigation state for feed refresh |
| Frontend `CardVibeAudioSection` | Shared pick/preview/upload; `movieCardAudioSrc` key rewrite |
| `internal/feed/` | `exclude_news` parsing; sqlc queries without news UNION for filtered `all`/`not_seen` |
| `internal/medianews/poll` | After batch, single `FeedHead.Bump` if any new cluster rows |
| `internal/feedhead` or existing bump API | Same mechanism cards/posts already use |
| Card media upload + proxy | Write `user_media/movie_card_audio/{userId}/`; map legacy `card-audio/` in proxy |

---

## 4. Feed freshness — behavior

### 4.1 Head version and ack

- Reuse existing SSE subscription and `liveHeadVersion` / `ackHeadVersion` client state.
- `ackHeadVersion` updates after a successful refetch that was triggered by the head-refresh path (scroll-top debounced refetch or post-create invalidation), not merely on FAB tap unless that refetch completes (FAB flow unchanged except it must also advance ack when refetch succeeds).

### 4.2 Scroll-top auto refetch

| Condition | Action |
|-----------|--------|
| `scrollY <= 12` and `liveHeadVersion > ackHeadVersion` | Schedule one debounced refetch (recommended debounce 300–500 ms; coalesce rapid SSE bumps) |
| `scrollY > 12` and `liveHeadVersion > ackHeadVersion` | Show existing FAB/dot only; no auto refetch |
| User on **Новости** tab | Same rules on the active infinite query for that tab's `kind` |

Implementation notes:

- Call `queryClient.refetchQueries` (or equivalent) scoped to the **active** infinite query key for the current `kind` and `excludeNews` flag — not `resetQueries` across all feed queries.
- Do **not** lower global `staleTime` (remains 2 minutes for ordinary navigation).
- Do **not** optimistically prepend a new `MovieCard` row on create; rely on invalidation + refetch.

### 4.3 `keepPreviousData` interaction

When a head-forced refetch runs at scroll top, the infinite query must replace the visible list with fresh page-1 data when the fetch completes. Options (pick one in implementation):

- Temporarily disable `placeholderData: keepPreviousData` for that refetch generation, or
- On successful head refetch, set `ackHeadVersion` and ensure query data updates so stale placeholders are not retained.

Acceptance: after SSE bump at scroll top, user sees new items without manual FAB and without stale first page ghosting.

### 4.4 Own create / post

- `CreateCardPage` (and post create equivalent): replace `void invalidateQueries(...)` with `await queryClient.invalidateQueries({ queryKey: globalFeedQueryRootKey, refetchType: 'active' })` before navigate away.
- On navigate to `FeedPage`, read `location.state?.feedRefresh`; when true, ensure the active feed query refetches (may combine with invalidation above).
- IndexedDB first-page snapshot: after successful post-create refetch, update or invalidate cache entry for matching `(kind, excludeNews)` so offline hydrate does not restore pre-create snapshot over fresh data.

### 4.5 Medianews `FeedHead` bump

- At end of `PollAllSources` (or per poll handler), count clusters **newly inserted** in that batch (not updated guids, not 304-only source runs).
- If count > 0, call `FeedHead.Bump` **once** for the whole batch.
- If poll returns no new clusters, do not bump (including full 304 poll).

---

## 5. Card vibe audio

### 5.1 Storage prefix

| Era | Object key prefix | Upload behavior |
|-----|-------------------|-----------------|
| Legacy | `card-audio/...` | Remain in DB; proxy maps to playable URL |
| New | `user_media/movie_card_audio/{userId}/...` | All new uploads from API |

Backend upload handler writes only the new prefix. No migration of existing keys required.

### 5.2 Proxy and playback

- Extend card media proxy (`GET /api/cards/media/{key}` or existing route) to accept both legacy `card-audio/` keys and `user_media/movie_card_audio/` keys.
- Frontend `movieCardAudioSrc(key)` rewrites known storage keys to same-origin `/api/cards/media/{encodedKey}` instead of raw CDN URLs when needed, avoiding `crossOrigin=anonymous` CORS failures on third-party CDN.
- Telegram / existing delivery paths continue to resolve via the same key conventions.

### 5.3 UI: `CardVibeAudioSection`

Shared component used on:

| Surface | Behavior |
|---------|----------|
| Create card | File picker; hold pending `File` in form state; after successful card create + id known, upload audio; show size/error states |
| Edit card | Show player preview for existing key; allow replace upload; 8 MB max |

Limit: 8 MB, matching backend validation. Errors surface as inline copy consistent with other upload fields.

---

## 6. Exclude news toggle

### 6.1 API

`GET /api/feed/global`:

| Param | Values | Semantics |
|-------|--------|-----------|
| `exclude_news` | `true` / `false` (default `false`) | When `true` and `kind` is `all` or `not_seen`, SQL unions **exclude** the `media_news` branch |
| `kind=news` | — | `exclude_news` is **ignored**; always news-only branch |

Add or extend sqlc queries in `internal/feed/` so `all` and `not_seen` have variants without `UNION ALL` to news clusters. Handler parses boolean query param; thin layer only.

Pagination and `gf1.` cursor unchanged; cursors remain valid per `(kind, exclude_news)` pair.

### 6.2 Frontend

- localStorage key (e.g. `feed.excludeNews`) persists user preference defaulting to `false`.
- `feedQueryKeys` and `useGlobalFeed` include `excludeNews` in infinite query key.
- `globalFeedCacheHydration` / `globalFeedCacheStorage` key first page by `(kind, excludeNews)`.
- Toggle in feed header on **Все** and **Не видел** only: hidden or disabled on **Новости** tab.
- When user enables exclude news, switch query to `exclude_news=true` without affecting **Новости** tab data.

---

## 7. Data flow

1. SSE delivers `feed_head_version` > client `ackHeadVersion`.
2. If feed container `scrollY <= 12`, debounced refetch runs for current tab's infinite query; on success, list updates and `ackHeadVersion` catches up.
3. If `scrollY > 12`, FAB/dot prompts manual refresh (existing behavior).
4. User creates card → await invalidate active global feed → navigate with `feedRefresh` → feed shows new item when query settles.
5. Worker medianews poll inserts new clusters → single `FeedHead.Bump` → SSE → step 2–3.
6. User toggles exclude news → persisted flag → API calls with `exclude_news=true` on **Все**/**Не видел** → cache keys isolate snapshots.
7. User picks vibe audio on create → pending file → create card → upload to `user_media/movie_card_audio/{userId}/` → playback via rewritten proxy URL.

---

## 8. Error handling

| Area | Failure | Expected behavior |
|------|---------|-------------------|
| Head refetch | Network error | Keep prior list; FAB/dot remains; do not advance `ackHeadVersion`; retry on next SSE bump or manual refresh |
| Head refetch | 401/403 | Existing auth/session handling; no silent ack |
| Debounced refetch storm | Multiple SSE events | Single debounced execution; no parallel duplicate refetches for same key |
| Create + upload audio | Upload fails after card created | Card exists; show error on audio section; user can retry edit upload |
| Audio file > 8 MB | Client + server reject | Inline validation before upload |
| `exclude_news` + stale cache | Wrong snapshot | Separate cache keys prevent cross-contamination |
| Proxy legacy key | Missing object | 404; player shows error state consistent with other media |
| Medianews bump | DB error on bump | Log; clusters still persisted; client may lag until next successful bump or manual refresh |

---

## 9. Frontend touchpoints

| Change | Location |
|--------|----------|
| Scroll listener + debounced head refetch | `FeedPage.tsx`, hook colocated or `useFeedHeadRefresh.ts` |
| `ackHeadVersion` update on successful refetch | Same + existing SSE hook |
| Await invalidation + `feedRefresh` state | `CreateCardPage.tsx`, post create page |
| `keepPreviousData` guard on forced refresh | `useGlobalFeed.ts` |
| `CardVibeAudioSection` | New component; wire create + edit card pages |
| `movieCardAudioSrc` | `apps/frontend/src/...` (existing helper extended) |
| `excludeNews` toggle + localStorage | `FeedPage.tsx` header |
| Query keys / offline cache | `feedQueryKeys.ts`, `globalFeedCacheHydration.ts`, `globalFeedCacheStorage.ts` |
| API client `exclude_news` param | `cardApi.ts` or feed API module |

---

## 10. Backend touchpoints

| Change | Location |
|--------|----------|
| `exclude_news` query parsing | `handlers_feed.go` |
| sqlc queries without news UNION | `internal/feed/`, `db/queries/` |
| Upload key prefix | Card audio upload service / handler |
| Proxy legacy + new keys | Cards media handler |
| `FeedHead.Bump` after medianews batch | `internal/medianews/poll.go` or worker task |

---

## 11. Tests

Docker-first (`make backend-test` / `make backend-test-one`).

| Layer | Files | Coverage |
|-------|--------|----------|
| Integration | `tests/integration/get_feed_global_exclude_news_test.go` | `exclude_news=true` on `kind=all` and `not_seen` omits `media_news`; `kind=news` unchanged with `exclude_news=true` |
| Unit / SQL | `internal/feed/global_sql_test.go` (extend) | Union shape with and without news branch |
| Integration | medianews poll test (extend or new) | New cluster insert bumps head once per batch; 304-only does not bump |
| Integration | card audio upload + proxy | New prefix stored; legacy key still served |
| Frontend | Vitest where hooks exist | Debounce gate `scrollY`; query key includes `excludeNews` |
| Manual | — | SSE at scroll top shows new card without FAB; create card audio plays on edit; toggle hides news on **Все**; **Новости** still full |

Frontend: `cd apps/frontend && npm run lint && npm run build` before closeout.

---

## 12. Out of scope

- Lowering global React Query `staleTime` below 2 minutes.
- Optimistic prepend of new feed items on create.
- `resetQueries` for entire feed stack on every SSE event.
- Migrating legacy `card-audio/` objects to new prefix in object storage.
- Per-user exclude news synced to server (localStorage only for v1).
- Hiding news on **Новости** tab.
- SSE or head bump for every medianews item upsert (only new clusters).
- Reactions/comments changes on news or cards.

---

## 13. Risks

- **Debounced refetch vs rapid scroll**: User may scroll away before debounce fires; FAB remains the fallback — acceptable.
- **Multiple tabs/kinds**: Refetch must target only the **active** infinite query to avoid wasted bandwidth.
- **IndexedDB snapshot race**: Post-create refresh must update cache keys or users briefly see old first page offline — mitigated by explicit cache update on successful refetch.
- **Audio proxy load**: Same-origin proxy adds API traffic vs CDN; tradeoff for reliable CORS in Telegram WebView.
- **exclude_news cursor**: Clients must not reuse cursors across `exclude_news` values; separate query keys enforce this.
