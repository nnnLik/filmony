# Frontend render and load performance

Maximize perceived speed: no full-page route spinners, no feed skeletons when cache exists, virtualized feed, eager tab routes.

## Changes

- **Boot:** `warmAppCachesOnBoot()` hydrates IndexedDB feed snapshots into memory and idle-preloads tab page chunks.
- **Feed:** `useGlobalFeed` uses hydrated cache as `initialData`, `keepPreviousData`, skeleton only on cold fetch without cache; query may run while auth finishes if token + cache exist.
- **Feed list:** `FeedVirtualizedList` (`@tanstack/react-virtual`) — only visible cards mount.
- **Cards:** `FeedCard` / `FeedPostCard` wrapped in `React.memo`.
- **Routes:** Feed, Search, Profile, film/card/catalog/collections indexes are **eager** imports; rare routes use `LazyRoute` with `fallback={null}`.
- **Prefetch:** `AuthWarmQueries` + `BottomNav` pointer/touch → `prefetchPrimaryNavTargets`.
- **React Query defaults:** longer `staleTime`, `keepPreviousData`, no refetch on window focus.
- **Profile / Search:** no blocking `PageLoadingState` / catalog skeletons when cached or refetching.

## Phase 2 (detail screens)

- API `preconnect` on boot (`injectApiPreconnect`).
- In-memory **prefetch** for film/card detail (`detailResourcePrefetch`) + hover on feed cards.
- Film/catalog layout: no `DetailPageSkeleton`; shell until data.
- `FilmDetailPage`, `MovieCardDetailPage`, `PublicProfilePage`: no blocking loaders; cached/prefetched payloads.
- Achievements + inline feed comments: no spinner chrome while loading.
- Feed kind tabs switch inside `startTransition`; first feed poster `fetchPriority="high"`.

## Verification

```bash
cd frontend && npm run lint && npm run build && npm run test
```

## Related

- [`docs/features/frontend-perf-pass.md`](frontend-perf-pass.md) — earlier batch badges / lazy stats.