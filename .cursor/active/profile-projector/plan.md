# Plan: profile-projector

## Inventory (ProfilePage before)

- Auth/error/loading states, pull-to-refresh, my profile bundle cache
- PageHeader with export CSV + settings; export success/telegram/generic errors
- ProfilePassport (avatar, metrics, credits, share, favorites drill)
- TastePrint, ProfileRecapTile, monthly recap dismiss banner — **remove**
- ProfileActivityHeatmapSection — **remove** (diary sheet replaces)
- ProfileMainTabs movies/stats — **remove** (stats in sheet)
- ProfileLibraryToolbar + rated/watchlist/all segments, filters, sort, pagination, favorites toggle
- ProfileStatsTab on stats tab — **move to sheet**
- Gamification shelf physics, year recap scroll hook

## Implementation order

1. Backend `rating_min` / `rating_max` on user cards list + integration test
2. Frontend query URL + API params + spectrum bucket helpers + tests
3. Shared `FilmonyBottomSheet`, tilt hook, deal-in animation
4. Projector components + `ProfilePage` rewire
5. Dead code: TastePrint (own only), ProfileRecapTile own usage; keep FavoritesCoverflow for public via prop
6. Copy, feature docs, HOT, checks, one commit
