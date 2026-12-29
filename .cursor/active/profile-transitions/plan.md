# Implementation Plan

## Feature
- Slug: `profile-transitions`
- Source spec: `.cursor/features/profile-transitions/feature.md`

## Goal
- Desired outcome: Phase 5 of Profile 2.0 — profile library posters and the monthly recap entry use View Transitions shared-element morphs, and own profile library shows a monthly recap tile that opens `/me/recap/${year}/${month}`. Existing recap banner, card hrefs, coverflow flip, and backend stay as they are.

## Assumptions
- Frontend only; backend N/A. No existing View Transitions usage in the tree. Feature-detect `document.startViewTransition`. No new deps.
- Routing is `BrowserRouter` + `react-router` `Link`. Rated `MoviePosterGrid` `PosterTile` href is `/cards/${card.id}`. Do not retarget library tiles to `/films/:id`.
- Card detail poster lives on `MovieCardDetailPage`. Film catalog poster lives on `FilmDetailPage` (`TitleCommunityDetailLayout`, `film?.poster_url`).
- Own recap routes already exist: `/me/recap/:year/:month`, `/me/recap/latest`. Banner uses `useMyLatestMonthlyRecapQuery`, navigates to `/me/recap/${year}/${month}`, dismisses via `recap_dismissed_${year}_${month}`.
- Year recap already occupies rated `gridLead` (`yearRecapGridLead` / `YearRecapProfileGridCard`). Monthly recap tile joins that lead; it does not replace year recap cards.
- `FavoritesCoverflow` flips; it does not navigate. Do not add coverflow links.
- `PosterTile` is shared with feed and watchlist. Scope transition names to profile library (and matching detail posters), not every `PosterTile`.
- `useCountUp` already exists. Do not rewrite it.
- Recap tile visibility is `total_rated > 0`. Banner dismiss does not hide the tile.
- Status remains `in_progress` until closeout.

## Step-by-Step Plan
1. Add a View Transitions helper: `startViewTransition` when available and motion is allowed; otherwise run the update immediately. Unique `view-transition-name` per card/film/recap id. Unit-test missing API and reduced motion.
2. Wire rated library `PosterTile` posters (profile `MoviePosterGrid` only) and `MovieCardDetailPage` poster with matching names. Keep `/cards/:id`, favorite, badge, and ring. Year recap cells stay `YearRecapProfileGridCard`.
3. Apply the film-detail poster name on `FilmDetailPage` / layout so catalog navigations that already have a source poster can morph. Do not change library hrefs.
4. Add own-profile monthly recap tile in rated `gridLead` beside year recap. Show when latest recap `total_rated > 0`. Link `/me/recap/${year}/${month}`. Keep banner, «Посмотреть», «Скрыть». Morph tile/banner poster into the recap deck when transitions are available.
5. Leave `FavoritesCoverflow` flip-only. Leave `useCountUp` as-is.
6. Tests: helper fallback, recap tile visibility/href, library href `/cards/:id`, banner dismiss. Run frontend lint, build, and test.

## Files Expected To Change
- New View Transitions helper + unit test under `apps/frontend/src/lib/` or `apps/frontend/src/hooks/`
- `apps/frontend/src/components/profile/MoviePosterGrid.tsx` and/or profile-only `PosterTile` wiring (transition names; keep href)
- `apps/frontend/src/pages/MovieCardDetailPage.tsx` (destination poster name)
- `apps/frontend/src/pages/FilmDetailPage.tsx` and/or `TitleCommunityDetailLayout` (film poster name)
- `apps/frontend/src/pages/ProfilePage.tsx` (recap tile lead; banner transition; keep dismiss)
- New monthly recap library tile component (family of `YearRecapProfileGridCard`)
- `apps/frontend/src/pages/MonthlyRecapPage.tsx` / recap shell (destination name)
- Optional CSS for `::view-transition-*`; reduced-motion skip
- Tests for helper, recap tile, library href
- `.cursor/features/profile-transitions/feature.md`, `.cursor/features/profile-transitions/plan.md`, `.cursor/active/profile-transitions/plan.md`, `.cursor/active/profile-transitions/progress.md`

## Verification Plan
- Commands to run: `cd apps/frontend && npm run lint && npm run build && npm run test`
- Manual checks: library tile opens `/cards/:id` with poster morph when supported; reduced motion skips morph; film detail poster can morph from a matching source; recap tile appears for latest recap and opens `/me/recap/${year}/${month}`; banner dismiss still hides banner only; `/me/recap/latest` works; coverflow still flips; year recap grid card unchanged.
- **Backend tests:** N/A — frontend-only phase. No `make backend-test` required. Do not change backend.

## Risks And Mitigations
- Risk: Pointing library tiles at `/films/:id` because `FilmDetailPage` has the catalog poster.
  - Mitigation: Rated `PosterTile` href stays `/cards/:id`. Film-detail names apply to film-detail navigations only.
- Risk: Putting `view-transition-name` on shared `PosterTile` and animating feed/watchlist.
  - Mitigation: Scope names to profile library posters and matching detail destinations.
- Risk: Duplicate `view-transition-name` when banner, tile, and grid posters are on screen together.
  - Mitigation: Unique names per source; recap uses a recap-specific name; only the activating source keeps the name during the transition.
- Risk: Hiding the recap tile when the banner is dismissed, or dropping the banner.
  - Mitigation: Keep banner + `recap_dismissed_*`. Tile visibility is latest recap `total_rated > 0`.
- Risk: Coverflow tap starts opening cards.
  - Mitigation: Coverflow stays flip-only this phase.
- Risk: View Transitions unsupported in Telegram WebView.
  - Mitigation: Feature-detect; immediate navigation fallback.
