# Result: Profile Credits And Library (Profile 2.0 Phase 4)

## Status
Implemented on branch `profile-2`. Feature stays `in_progress` until PR merge.

## What shipped
- Own passport «Титры» navigates to `/profile/credits`. Route is lazy and wrapped in `RequireAuth`, same pattern as `/profile/edit`. Title «Титры»; back link «Профиль» to `/profile`.
- `ProfileCreditsPage` loads my profile, `useUserMovieCardStatsQuery`, and rated cards via `useUserCardsInfiniteQuery`. Vertical `ProfileSurface` statements cover 6-month activity, favorite director / actor / franchise, KP and IMDb deltas, aggregator agreement, and contrarian count. Missing source fields hide that statement. Delta captions follow `user_rating − external_rating`. Contrarian caption is «оценок с разрывом ≥4».
- «Ты против толпы» ranks up to three loaded rated cards by `|rating − community_avg_rating|` and shows your rating plus Filmony average. Hidden when loaded cards lack `community_avg_rating`. Does not use `biggest_gap`.
- Credits also shows metric strip, «Оценки vs КП и IMDb», polarity, top/worst movies, community count, similar profiles, and `AchievementsPanel` from existing stats and gamification data.
- Statement blocks animate in with `IntersectionObserver` (`translateY(16px) → 0`) and 600ms count-up via `useCountUp`. Reduced motion shows values immediately.
- Own library chrome is `ProfileLibraryToolbar` with chips «Все» / «Оценённые» / «Позже». `movies=watchlist` and `movies=all` stay in the URL. Rated sort uses existing `recent` / `rating_desc` / `rating_asc`. Own watchlist still shows «+ Добавить». Favorites coverflow, rated filters, and drill handlers remain.
- Own `ProfileMainTabs` sit in a sticky bar above the bottom nav. Own Statistics tab is `tasteOnly` (taste blocks only). Public profile keeps `ProfileMoviesSegmentToggle`, top main tabs, and full stats sub-tabs.
- Backend unchanged. No new stats or MovieCard fields.

## Verification
- `cd apps/frontend && npm run lint && npm run build && npm run test`: lint 0 errors, build exit 0, tests 237/237.
- Backend tests N/A.
- Visual layout and reduced-motion behavior were not manually checked.

## Out of scope (unchanged)
View transitions, recap tile, taste duel, public credits route, backend stats schema, new `community_avg_rating` on list payloads, credits API, new sort keys, `ProfilePassport` / `TastePrint` / coverflow / filmstrip redesign.
