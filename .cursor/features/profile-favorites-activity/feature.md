# Profile Favorites And Activity (Profile 2.0 Phase 3)

## Metadata

- Feature slug: `profile-favorites-activity`
- Status: **in_progress**
- Target area: frontend (Mini App) only; backend N/A
- Branch worktree: `profile-2`
- Depends on: `profile-taste-print` (own-profile passport + taste print). Shared rated panel and activity section already exist.

## Scope

Phase 3 of **Profile 2.0**. Replace the favorites shelf with a coverflow, and replace the activity heatmap grid with a 30-day filmstrip. Frontend only. Backend is unchanged.

Inventory (current tree, do not invent):

- `FavoriteMoviesStrip` is rendered from `ProfileRatedPanel`, wrapped with `id={PROFILE_FAVORITE_STRIP_ID}` (`profile-favorite-strip` in `profileStatLinks.ts`). Own `ProfilePage` and `PublicProfilePage` both use `ProfileRatedPanel`, so both get the coverflow. Keep the `PROFILE_FAVORITE_STRIP_ID` wrapper so favorites drill (`scrollIntoView`) still works.
- Current strip: `FavoriteMoviesStrip.tsx` + `favoriteShelf3d.css`. Heading is «Любимое». Empty `items` returns `null`. Titles/posters via `movieCardPrimaryTitle` / `movieCardPrimaryPoster`. Cards link to `/cards/:id` and show `FeedRatingRing`.
- `MovieCard` has `rating` and optional `watch_note`. Flip back uses those fields only. If `watch_note` is missing or blank, show rating only.
- `ActivityDistributionItem` is only `{ date, count }`. There is **no** day-to-film title. Tooltip / hint can show date and count only. Do **not** invent film titles for a day.
- `ProfileActivityHeatmapSection` is used on `ProfilePage` and `PublicProfilePage`. Replacing the section visual affects both. Keep the same query (`useUserActivityHeatmapQuery`) and the same `onDaySelect` drill (`completedOn` + rated-cards scroll).
- Heatmap window is last 30 days via `clipHeatmapWindow` (`HEATMAP_WINDOW_DAYS = 30`) in `activityHeatmapGrid.ts`. Reuse clipping so the filmstrip shows the same window. `formatActivityDayLabel` already exists.
- Activity color is `var(--filmony-mint)` because activity data has no film palette. Opacity from 0.3 to 1 based on `count`.
- No carousel libraries. No new npm deps. Russian strings.

### In scope

- **`FavoritesCoverflow`:** New `apps/frontend/src/components/profile/FavoritesCoverflow.tsx` and colocated CSS. Horizontal `scroll-snap-type: x mandatory`; each item `scroll-snap-align: center`. Center poster 120×180, sides 100×150. `transform: perspective(600px) rotateY(...)` from position relative to container center; compute on scroll with `requestAnimationFrame`. Tap flips the poster (`rotateY(180deg)`, `backface-visibility: hidden`); back shows large rating and short note. Keyboard: button on each poster with `aria-label` «Перевернуть, {название}»; Enter and Space. `prefers-reduced-motion: reduce`: no rotations, no perspective, scroll-snap only. Keep heading «Любимое».
- **Wire coverflow:** `ProfileRatedPanel` renders `FavoritesCoverflow` inside the existing `PROFILE_FAVORITE_STRIP_ID` wrapper. Delete `FavoriteMoviesStrip.tsx` / `favoriteShelf3d.css` only if unused after the swap.
- **`ProfileFilmstrip`:** New `apps/frontend/src/components/profile/ProfileFilmstrip.tsx` and CSS. Visual: 30 or 31 squares in one horizontal strip; perforation top and bottom via CSS `radial-gradient`; horizontal scroll if needed. Day with views: mint with opacity from count. Hover and tap show a small hint: date and count (`formatActivityDayLabel`). Tapping a day with views still calls `onDaySelect(isoDate)`.
- **Wire filmstrip:** `ProfileActivityHeatmapSection` renders `ProfileFilmstrip` instead of `ProfileActivityHeatmap`. Keep loading / error / empty. Expand/collapse may be dropped if the strip is the new activity visual. Keep title «Активность просмотров» and the month summary. Keep `useUserActivityHeatmapQuery` and `onDaySelect`.
- **Tests:** Coverflow render (heading, empty items); flip shows rating and note when present; reduced-motion does not require 3D. Filmstrip uses the clipped 30-day window; hint is date and count only. Frontend lint/build/test. Backend tests N/A.

## Out of scope (Phase 3)

- Credits screen, library merge, view transitions, recap tile, taste duel.
- Backend activity schema, day-to-film titles, MovieCard schema, or a new heatmap API.
- Changing `onDaySelect` drill targets or `PROFILE_FAVORITE_STRIP_ID`.
- Redesigning `ProfilePassport`, `TastePrint`, or public-profile chrome beyond the shared strip/section swap.
- Carousel libraries, new npm deps, Pepe, feed, collections.

## Acceptance criteria

- [ ] `ProfileRatedPanel` renders `FavoritesCoverflow` inside `#profile-favorite-strip` (`PROFILE_FAVORITE_STRIP_ID`). Heading «Любимое» remains.
- [ ] Coverflow: scroll-snap center; center 120×180, sides 100×150; perspective rotateY on scroll via rAF. Reduced motion: no rotations/perspective, snap only.
- [ ] Tap/keyboard flip shows large `rating` and short `watch_note` when present; rating only when note is missing. `aria-label` «Перевернуть, {название}».
- [ ] `FavoriteMoviesStrip` is removed only if unused after the swap.
- [ ] `ProfileActivityHeatmapSection` renders `ProfileFilmstrip` for the same `useUserActivityHeatmapQuery` data. Window is last 30 days via `clipHeatmapWindow`.
- [ ] Filmstrip hint/tooltip shows date and count only. No film title. Days with views use mint opacity from count.
- [ ] Tapping a day with views still calls `onDaySelect(isoDate)` on own and public profile.
- [ ] Backend is unchanged. `ActivityDistributionItem` stays `{ date, count }`.
- [ ] `cd apps/frontend && npm run lint && npm run build && npm run test` passes. Backend tests N/A.
