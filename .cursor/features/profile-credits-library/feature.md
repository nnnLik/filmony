# Profile Credits And Library (Profile 2.0 Phase 4)

## Metadata

- Feature slug: `profile-credits-library`
- Status: **in_progress**
- Target area: frontend (Mini App) only; backend N/A
- Branch worktree: `profile-2`
- Depends on: `profile-favorites-activity` (own-profile passport + taste print + coverflow + filmstrip). Passport «Титры» currently opens the Statistics tab.

## Scope

Phase 4 of **Profile 2.0**. Add an own-profile credits screen at `/profile/credits`, and merge the library chrome so rated cards and «Позже» sit under chips that reuse existing sort and watchlist add. Frontend only. Backend is unchanged.

Inventory (current tree, do not invent):

- Stats source is existing `useUserMovieCardStatsQuery` / `UserMovieCardStats` (`GET /api/users/:id/stats`). Own `ProfilePage` already calls this query for taste print.
- `insights` fields used here: `activity_total_180d`, `top_director_name` / `top_director_count`, `top_actor_name` / `top_actor_count`, `top_franchise_label` / `top_franchise_count`. Hide a credits block when its source field is missing or empty.
- `rating_contrast` fields: `avg_delta_kinopoisk`, `avg_delta_imdb`, `agreement_percent`, `contrarian_count`. `docs/features/profile-rating-contrast-stats.md` defines `avg_delta` as `user_rating − external_rating`. Plus = your rating is higher; minus = lower.
- Contrarian hint on the credits block: «оценок с разрывом ≥4» (same as the current Overview insight hint). The contrast card itself currently shows the count only.
- «Ты против толпы»: stats has only `biggest_gap` (one film, aggregator gap), **not** three Filmony-average films. `MovieCard` has optional `community_avg_rating`. Rank up to three loaded rated cards by `|rating − community_avg_rating|`. If loaded rated cards lack `community_avg_rating`, hide the block. Do **not** invent community averages or reuse `biggest_gap` as this block.
- Rated cards on the profile load via `useProfileMoviesContent` / `useUserCardsInfiniteQuery`, and only while `mainTab === 'movies'` and `moviesSegment === 'rated'`. The credits page must load rated cards itself if it needs `community_avg_rating`.
- Sort options already exist: `PROFILE_RATED_CARDS_SORT_OPTIONS` — `recent` / `rating_desc` / `rating_asc`. Do not add new sort keys.
- Watchlist add on own profile is «+ Добавить» in `ProfileWatchlistPanel` (`showAdd`, link `/watchlist/new`). Empty watchlist uses «Добавить в список». Keep both.
- Current movies chrome: `ProfileMainTabs` («Карточки» / «Статистика») plus `ProfileMoviesSegmentToggle` («Оценённые» / «Позже»). URL param `movies=watchlist` via `useProfileMoviesSegmentFromUrl`. `PublicProfilePage` uses the same segment toggle.
- Current stats sub-tabs: **Обзор** / **Вкус** / **Сообщество**. Keep these three. Do not invent new stats fields or a fourth tab.
- Passport «Титры» currently calls `setMainTab('stats')`. `PageHeader` has no back button.
- Credits route: `/profile/credits`, `RequireAuth`, lazy like `ProfileEditPage` (`profile/edit`).
- No new npm deps. Russian strings. No `eslint-disable`.

### In scope

- **`useCountUp`:** New `apps/frontend/src/hooks/useCountUp.ts` + unit test. `requestAnimationFrame`, easing from `--filmony-ease` if feasible, else cubic ease-out; duration 600ms. `prefers-reduced-motion: reduce` returns the target immediately. Avoid `set-state-in-effect` lint issues.
- **`ProfileCreditsPage`:** New `apps/frontend/src/pages/ProfileCreditsPage.tsx`. `RequireAuth`. Load my profile + `useUserMovieCardStatsQuery`. Vertical `ProfileSurface` blocks, one statement each:
  - «За 6 месяцев: N завершённых просмотров» from `insights.activity_total_180d`
  - «Любимый режиссёр: {имя}, {N} фильмов»
  - «Любимый актёр: {имя}, {N} фильмов»
  - «Любимая серия: {название}, {N} фильмов» from `top_franchise_label` / `top_franchise_count`
  - «Средняя дельта с КП: {число}» with caption that plus = ваша оценка выше, минус = ниже
  - «Средняя дельта с IMDb: {число}» same caption
  - «Совпадение с агрегаторами: {процент}%»
  - «Контр-культура: {число}» caption «оценок с разрывом ≥4»
  - «Ты против толпы»: up to three films with largest `|rating − community_avg_rating|` from loaded rated cards when `community_avg_rating` is present. Labels: your rating and Filmony average. If no such data, omit the block.
  Hide a block when its source field is missing. `IntersectionObserver`: when a block enters view, `translateY(16px) → 0`; numbers count up 600ms. Reduced motion: no animation, show the value immediately. `PageHeader` title «Титры»; back link «Профиль» to `/profile`.
- **Route and passport:** `routes.tsx` path `profile/credits`, lazy, `RequireAuth`, same pattern as `profile/edit`. Own `ProfilePage` `onOpenCredits` navigates to `/profile/credits` instead of opening the Statistics tab.
- **Library merge:** Replace the two-button `ProfileMoviesSegmentToggle` with library chips for «Оценённые» / «Позже» (same segments, same `movies=watchlist` URL param). Surface existing `PROFILE_RATED_CARDS_SORT_OPTIONS` as chips on the rated library (`recent` / `rating_desc` / `rating_asc`). Keep `ProfileRatedPanel`, `ProfileWatchlistPanel`, rated-query URL state, favorites coverflow, and drill handlers. Keep «+ Добавить» on own watchlist. Shared toggle rewrite affects `PublicProfilePage` the same way Phase 3 shared strips did; public profile has no watchlist add (`showAdd` stays own-only).
- **Stats tabs:** Keep **Обзор** / **Вкус** / **Сообщество** and every existing analytics block. Credits is a separate route, not a replacement of the Statistics tab. A later slice of this phase may restyle stats chrome only; do not drop blocks or add new metrics.
- **Tests:** `useCountUp` reduced-motion / target; credits page hides missing blocks and hides «Ты против толпы» without `community_avg_rating`; library chips keep rated/watchlist URL and existing sort keys. Frontend lint/build/test. Backend tests N/A.

## Out of scope (Phase 4)

- View transitions, recap tile, taste duel.
- Backend stats schema, new `community_avg_rating` on list payloads, or a credits API. If list cards omit `community_avg_rating`, hide «Ты против толпы».
- Public credits route (`/u/:userId/credits` or similar). Credits is own-profile `RequireAuth`.
- Replacing `rating_contrast.biggest_gap` with Filmony-average films on the Statistics tab.
- New sort keys, new stats sub-tabs, or deleting Overview / Taste / Community blocks.
- Redesigning `ProfilePassport`, `TastePrint`, coverflow, or filmstrip.
- Pepe, feed, collections, monthly/year recap decks.

## Acceptance criteria

- [ ] `/profile/credits` is lazy, wrapped in `RequireAuth`, same pattern as `/profile/edit`. Unauthenticated users do not see the page.
- [ ] Own passport «Титры» navigates to `/profile/credits`. Statistics tab remains reachable via `ProfileMainTabs`.
- [ ] Credits page loads my profile + `useUserMovieCardStatsQuery` and renders vertical `ProfileSurface` statements from the inventory fields. Missing source fields hide that block.
- [ ] Delta captions follow `user_rating − external_rating` (plus = выше, minus = ниже). Contrarian caption is «оценок с разрывом ≥4».
- [ ] «Ты против толпы» lists up to three loaded rated cards by `|rating − community_avg_rating|` with your rating and Filmony average. Hidden when loaded cards lack `community_avg_rating`. Does not use `biggest_gap`.
- [ ] Blocks animate in with `IntersectionObserver` (`translateY(16px) → 0`) and 600ms count-up. Reduced motion shows values immediately with no animation.
- [ ] Page title «Титры»; back link «Профиль» to `/profile`.
- [ ] Library chips switch «Оценённые» / «Позже» and keep `movies=watchlist`. Rated sort chips use existing `recent` / `rating_desc` / `rating_asc` only.
- [ ] Own watchlist still shows «+ Добавить». Favorites coverflow, rated filters, and drill handlers still work.
- [ ] Stats sub-tabs remain **Обзор** / **Вкус** / **Сообщество**. Existing analytics blocks stay.
- [ ] Backend is unchanged. No new stats or MovieCard fields.
- [ ] `cd apps/frontend && npm run lint && npm run build && npm run test` passes. Backend tests N/A.
