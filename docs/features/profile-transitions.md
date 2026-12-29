# Profile transitions

Phase 5 of Profile 2.0: shared-element poster names `film-poster-{film_id}`, a View Transitions navigation helper, and an own-profile monthly recap tile. Frontend only. Backend unchanged.

## User-facing behavior
- Opening a rated library poster that has a known `film_id` uses `document.startViewTransition` when the API exists and `prefers-reduced-motion` is not `reduce`. The poster morphs into the matching `MovieCardDetailPage` poster. The tile still opens `/cards/:id`. Favorite toggle, contrarian badge, and rating ring stay on the tile.
- `FilmDetailPage` (`/films/:filmId`) applies the same `film-poster-{film_id}` name on the catalog poster, so a navigation that already has a matching source poster can morph. Rated-library hrefs stay `/cards/:id`.
- Missing View Transitions API or `prefers-reduced-motion: reduce` navigates immediately with no shared-element animation. Modifier-key clicks (meta / ctrl / shift / alt) keep the default `Link` behavior.
- Own `ProfilePage` shows `ProfileRecapTile` under `TastePrint`. Title is «Итоги 2026» when the current calendar year is 2026; otherwise «Итоги {year}» from the latest recap, or the current year when recap year is missing. The tile shows «{N} оценок» and, when `average_rating > 0`, «средняя {X.X}». Counts use `useCountUp`.
- Recap tile click opens `/me/recap/{year}/{month}` when latest recap year and month are valid; otherwise `/me/recap/latest`. The existing monthly recap banner, «Посмотреть», «Скрыть», and `recap_dismissed_{year}_{month}` stay. Banner «Посмотреть» still navigates to `/me/recap/{year}/{month}` without the helper. Dismissing the banner does not hide the tile. The tile is shown even when latest recap is missing or `total_rated` is 0.
- `FavoritesCoverflow` still flips on tap («Перевернуть, {название}») and does not navigate. Coverflow posters also receive `film-poster-{film_id}` when `film_id` is known.
- Watchlist `PosterTile` cells and feed `RecentCardsStrip` do not set a transition name, so those navigations stay on the default `Link`.
- `PublicProfilePage` has no recap tile. Public rated grid uses the same `MoviePosterGrid` names as own profile.
- Year recap virtual cards stay `YearRecapProfileGridCard`. Own `yearRecapGridLead` is currently `null`.

## Technical notes
- `viewTransitionNavigate.ts` lives in `apps/frontend/src/lib/`. `filmPosterViewTransitionName(filmId)` returns `film-poster-{filmId}`. `filmPosterViewTransitionNameIfKnown` returns that name only for an integer `filmId >= 1`. `navigateWithViewTransition` runs `navigate(to)` immediately when `document` is missing, `startViewTransition` is missing, or reduced motion matches. Otherwise it calls `document.startViewTransition` and `flushSync` around `navigate(to)`.
- `PosterTile` accepts optional `viewTransitionName` and applies it as inline `viewTransitionName` on the poster `img`. When the name is set, a primary click `preventDefault`s and calls `navigateWithViewTransition`. Empty or missing name leaves the `Link` untouched.
- `MoviePosterGrid` passes `viewTransitionName={filmPosterViewTransitionNameIfKnown(card.film_id)}` and keeps `href={`/cards/${card.id}`}`.
- `MovieCardDetailPage` sets the same name on the primary poster `img` from `card.film_id`. `FilmDetailPage` passes `posterViewTransitionName={filmPosterViewTransitionNameIfKnown(film?.id ?? filmId)}` into `TitleCommunityDetailLayout`. `FilmHero` applies the name on the catalog poster `img`. `CatalogHero` does not take the name.
- `ProfileRecapTile` lives in `apps/frontend/src/components/profile/ProfileRecapTile.tsx`. Own `ProfilePage` renders it with `recapQuery.data` from `useMyLatestMonthlyRecapQuery`. The tile is a full-width button under `TastePrint`, not a rated `gridLead` cell. It does not set a `view-transition-name`. `MonthlyRecapPage` / `MonthlyRecapDeck` have no destination recap name. Recap tile navigation still goes through `navigateWithViewTransition`.
- `FavoritesCoverflow` assigns `film-poster-{film_id}` on the front poster `img`. Tap still toggles flip. Coverflow does not call `navigateWithViewTransition`.
- No new npm dependency. No CSS `view-transition-name` rules. No `::view-transition-*` stylesheet. Backend, recap APIs, and recap routes are unchanged. `useCountUp` is reused, not rewritten.

## Tests
Frontend lint 0 errors, production build exit 0, Vitest 237/237. Backend tests N/A. Dedicated helper, recap-tile, and library-href unit tests were not added. Browser View Transitions, reduced-motion skip, recap tile layout, and banner dismiss were not manually verified.

Feature remains `in_progress` until PR merge. Phase 5 is implemented on branch `profile-2`.
