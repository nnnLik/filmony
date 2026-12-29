# Profile credits and library

Phase 4 of Profile 2.0: own-profile «Титры» opens `/profile/credits`, and the own-profile library uses chips for Все / Оценённые / Позже. Frontend only. Backend unchanged.

## User-facing behavior
- Own passport «Титры» navigates to `/profile/credits`. The Statistics tab stays on `ProfileMainTabs` («Карточки» / «Статистика»).
- `/profile/credits` is lazy and wrapped in `RequireAuth`, same pattern as `/profile/edit`. Title is «Титры»; a «Профиль» link returns to `/profile`.
- The credits page loads my profile and `useUserMovieCardStatsQuery`, then renders vertical `ProfileSurface` statements from existing stats fields. A statement is omitted when its source is missing or empty:
  - «За 6 месяцев: N завершённых просмотров» from `insights.activity_total_180d`
  - «Любимый режиссёр: {имя}, {N} фильмов»
  - «Любимый актёр: {имя}, {N} фильмов»
  - «Любимая серия: {название}, {N} фильмов»
  - «Средняя дельта с КП: {число}» with caption «Плюс — ваша оценка выше, минус — ниже.»
  - «Средняя дельта с IMDb: {число}» with the same caption
  - «Совпадение с агрегаторами: {процент}%»
  - «Контр-культура: {число}» with caption «оценок с разрывом ≥4»
- Delta captions follow `user_rating − external_rating`. Contrast statements render only when `rating_contrast.compared_count > 0`.
- «Ты против толпы» lists up to three loaded rated cards ranked by `|rating − community_avg_rating|`. Each row shows the film title, «Ваша оценка», and «Средняя Filmony». Planned cards and cards without a finite `community_avg_rating` are skipped. The block is hidden when no such cards are loaded. The block does not use `rating_contrast.biggest_gap`.
- If none of the statement blocks can render, the page shows «Пока недостаточно данных для титров.»
- After the statements, credits also shows existing overview analytics from the same stats payload: metric strip «Карточек» / «Средний балл», «Оценки vs КП и IMDb» (including `biggest_gap` when present), «Полярность оценок», «Топ по оценке», «Самые низкие оценки», «Сообщество» (`social.mutual_subscriptions_count`), «Похожие профили» (`social.taste_peers`), and `AchievementsPanel`.
- Statement blocks enter with `translateY(16px) → 0` when they intersect the viewport (`threshold: 0.2`). Numbers count up over 600ms. `prefers-reduced-motion: reduce` shows the target values immediately with no enter animation.
- Own `ProfilePage` library chrome is `ProfileLibraryToolbar` with chips «Все» / «Оценённые» / «Позже». Default segment is «Оценённые» and omits the `movies` query param. «Позже» keeps `movies=watchlist`. «Все» writes `movies=all` and shows rated cards, then a «Позже» heading and the watchlist.
- Rated library sort is a select of existing `PROFILE_RATED_CARDS_SORT_OPTIONS` (`recent` / `rating_desc` / `rating_asc`). The select is shown when the segment loads rated cards. `ProfileRatedCardsFilters` still exposes the same sort keys.
- Own watchlist still shows «+ Добавить» (and «Добавить в список» when empty). Favorites coverflow, rated filters, and drill handlers stay on `ProfileRatedPanel`.
- Own `ProfileMainTabs` sit in a sticky bar above the bottom nav (`bottom: var(--filmony-bottom-nav-offset)`).
- Own Statistics tab passes `tasteOnly`: the Обзор / Вкус / Сообщество sub-tab bar is hidden, and the panel shows taste blocks only. Overview, polarity, top/worst, and community analytics live on the credits page.
- `PublicProfilePage` is unchanged in this phase: `ProfileMoviesSegmentToggle` («Оценённые» / «Позже»), main tabs above the cards panel, full stats sub-tabs, and no watchlist add.

## Technical notes
- `useCountUp` lives in `apps/frontend/src/hooks/useCountUp.ts`. Duration is 600ms via `requestAnimationFrame`. Easing reads `--filmony-ease` when it is a `cubic-bezier(...)`; otherwise cubic ease-out. Reduced motion returns the target immediately. `enabled: false` keeps the value at 0 until the credits block is visible.
- `ProfileCreditsPage` lives in `apps/frontend/src/pages/ProfileCreditsPage.tsx`. Profile comes from `useMyProfileQuery` with `readMyProfileBundleCache` fallback. Stats come from `useUserMovieCardStatsQuery`. Rated cards for the crowd block come from `useUserCardsInfiniteQuery` with `DEFAULT_RATED_CARDS_QUERY`, because the profile rated-cards query runs only on the movies tab.
- `pickCrowdFilms` ranks loaded cards by absolute gap and keeps three. Titles use `display_title` or `film_title`. Links go to `/cards/:cardId`.
- Contrast overview on credits reuses `ProfileStatsMetricStrip`, `ProfileStatsSectionCard`, `TastePolarityChart`, and `SocialTastePeers`. Polarity buckets are `rating <= 4`, `5–7`, and `>= 8` from `rating_distribution`.
- Route `profile/credits` is registered in `apps/frontend/src/routes.tsx` with `LazyRoute` + `RequireAuth`. `ProfilePage` `onOpenCredits` calls `navigate('/profile/credits')`.
- `ProfileLibraryToolbar` lives in `apps/frontend/src/components/profile/ProfileLibraryToolbar.tsx` and uses `FilterChipRow`. Segment type is `ProfileMoviesSegment = 'all' | 'rated' | 'watchlist'` in `profileMoviesSegment.ts`. `profileMoviesSegmentLoadsRated` is true for `rated` and `all`; `profileMoviesSegmentLoadsWatchlist` is true for `watchlist` and `all`.
- `useProfileMoviesSegmentFromUrl` hydrates and writes `movies=all` and `movies=watchlist`.
- `ProfileStatsPanel` / `ProfileStatsTab` accept `tasteOnly`. Own `ProfilePage` sets `tasteOnly`. Public profile does not.
- No new stats fields, credits API, `community_avg_rating` on list payloads, or backend schema. If loaded cards omit `community_avg_rating`, the crowd block stays hidden.

## Tests
Frontend lint 0 errors, production build exit 0, Vitest 237/237. Backend tests N/A. `useCountUp` covers reduced motion, disabled state, and 600ms count-up. Segment helpers and `useProfileMoviesSegmentFromUrl` cover `movies=all` and `movies=watchlist`. Dedicated `ProfileCreditsPage` and `ProfileLibraryToolbar` component tests were not added. Visual layout and reduced-motion behavior were not manually checked.

Feature remains `in_progress` until PR merge. Phase 4 is implemented on branch `profile-2`.
