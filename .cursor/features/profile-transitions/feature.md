# Profile Transitions (Profile 2.0 Phase 5)

## Metadata

- Feature slug: `profile-transitions`
- Status: **closed**
- Target area: frontend (Mini App) only; backend N/A
- Branch worktree: `profile-2`
- Depends on: `profile-credits-library` (own-profile passport + taste print + coverflow + filmstrip + credits + library chips). Monthly recap banner and recap routes already exist.

## Scope

Phase 5 of **Profile 2.0**. Add shared-element View Transitions for profile posters, and a monthly recap tile in the own-profile library. Frontend only. Backend is unchanged.

Inventory (current tree, do not invent):

- There is **no** existing View Transitions usage: no `document.startViewTransition`, no CSS `view-transition-name`, no React Router `viewTransition` on `Link`. App routing uses `BrowserRouter` in `main.tsx` and `Link` from `react-router`.
- Own monthly recap routes: `/me/recap/:year/:month` and `/me/recap/latest` (`MonthlyRecapPage`, `RequireAuth`). Public routes: `/u/:userId/recap/:year/:month` and `/u/:userId/recap/latest`. Do not add new recap routes.
- Own `ProfilePage` already shows a monthly recap **banner** from `useMyLatestMonthlyRecapQuery`. «Посмотреть» navigates to `/me/recap/${year}/${month}`. «Скрыть» writes `localStorage` key `recap_dismissed_${year}_${month}`. Banner is omitted when `total_rated <= 0` or dismissed. Keep the banner, dismiss key, and latest-recap query.
- Rated library grid is `MoviePosterGrid` → `PosterTile`. Rated `PosterTile` `href` is `/cards/${card.id}` (`MovieCardDetailPage`), **not** `/films/:filmId`. Year recap virtual cards already render as `YearRecapProfileGridCard` via `isYearRecapLibraryCard`. Own `ProfileRatedPanel` already passes `gridLead={yearRecapGridLead}`.
- Film catalog poster is on `FilmDetailPage` (`/films/:filmId`) via `TitleCommunityDetailLayout` `posterUrl={film?.poster_url}` and `posterRef`. Card detail poster is on `MovieCardDetailPage` (`posterRef`, `movieCardPrimaryPoster`).
- Coverflow is `FavoritesCoverflow` inside `PROFILE_FAVORITE_STRIP_ID`. Cards flip on tap (`Перевернуть, {название}`); they do **not** navigate. Do not add coverflow navigation in this phase.
- `useCountUp` already exists (`apps/frontend/src/hooks/useCountUp.ts`). Reuse it; do not rewrite count-up.
- `PosterTile` is shared (feed `RecentCardsStrip`, watchlist `WatchlistPosterGrid`, profile grid). Do not attach view-transition names to every `PosterTile` globally.
- No new npm deps. Russian strings. No `eslint-disable`. Feature-detect View Transitions; unsupported browsers navigate immediately.

### In scope

- **View Transitions helper:** Small frontend helper that runs `document.startViewTransition` when the API exists and `prefers-reduced-motion` is not `reduce`. Otherwise run the navigation callback immediately. Unique `view-transition-name` values per source id so two posters never share a name.
- **Library poster → card poster:** Own (and shared `MoviePosterGrid`) rated `PosterTile` posters get a transition name keyed by card id. Destination is the `MovieCardDetailPage` poster for `/cards/:id`. Keep existing `href`, favorite toggle, contrarian badge, and rating ring.
- **Film detail poster:** When a film poster on `FilmDetailPage` is the destination of a profile/catalog navigation that already has a matching source poster, apply the same shared-element name on `FilmDetailPage` / `TitleCommunityDetailLayout`. Do **not** change rated-library `href` from `/cards/:id` to `/films/:id`.
- **Monthly recap tile:** Own-profile library tile (poster-grid cell, same family as `YearRecapProfileGridCard`) when latest monthly recap exists with `total_rated > 0`. Opens `/me/recap/${year}/${month}`. Place it in the rated grid lead next to the existing year-recap lead. Shared-element transition from the tile (and from the existing banner poster when present) into the monthly recap deck. Keep banner «Посмотреть» / «Скрыть». Recap tile is **not** gated on the banner dismiss key: dismissing the banner does not hide the library tile.
- **Coverflow:** Leave flip behavior. Do not turn coverflow items into links. Optional: assign a poster transition name only if a later explicit navigation from coverflow is added; this phase does not add that navigation.
- **Reduced motion:** Skip `startViewTransition` and CSS view-transition animation. Navigation still works.
- **Tests:** Helper skips transition when API missing or reduced motion; recap tile href and visibility (`total_rated > 0`); library tile `href` stays `/cards/:id`; banner dismiss still works. Frontend lint/build/test. Backend tests N/A.

## Out of scope (Phase 5)

- Taste duel.
- New recap APIs, recap schema, or recap routes. Do not restyle `MonthlyRecapDeck` slides.
- Changing rated-library navigation from `/cards/:id` to `/films/:id`.
- Coverflow tap-to-open card/film.
- Global View Transitions on feed, search, collections, or every `PosterTile`.
- Redesigning `ProfilePassport`, `TastePrint`, coverflow, filmstrip, credits, or library chips.
- Public monthly recap tile (`PublicProfilePage` already has a recap entry link). Public rated-grid poster transitions may follow shared `MoviePosterGrid` if the same names land there; do not add a public recap tile.
- Backend changes.

## Acceptance criteria

- [ ] No new npm dependency. View Transitions are feature-detected. Missing API or `prefers-reduced-motion: reduce` navigates immediately with no shared-element animation.
- [ ] Rated library `PosterTile` still opens `/cards/:id`. Favorite toggle, contrarian badge, and rating ring still work. Year recap virtual cards still use `YearRecapProfileGridCard`.
- [ ] Opening a rated library tile morphs the poster into the `MovieCardDetailPage` poster when View Transitions are available.
- [ ] `FilmDetailPage` poster can receive the same shared-element name when navigation starts from a matching source poster. Rated-library hrefs are unchanged.
- [ ] Own library shows a monthly recap tile when latest recap `total_rated > 0`. Tile opens `/me/recap/${year}/${month}`. Existing banner, «Посмотреть», «Скрыть», and `recap_dismissed_*` stay. Dismissing the banner does not hide the tile.
- [ ] Recap tile and banner poster morph into the monthly recap deck when View Transitions are available. `/me/recap/latest` still works.
- [ ] `FavoritesCoverflow` still flips on tap and does not navigate.
- [ ] `useCountUp` is unchanged except if a recap/credits surface already uses it.
- [ ] Backend is unchanged.
- [ ] `cd apps/frontend && npm run lint && npm run build && npm run test` passes. Backend tests N/A.
