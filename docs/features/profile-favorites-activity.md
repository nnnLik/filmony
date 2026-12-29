# Profile favorites and activity

Phase 3 of Profile 2.0: rated panels show a favorites coverflow, and the activity section shows a 30-day filmstrip instead of the heatmap grid. Same favorites drill id, same activity query, same `onDaySelect`. Frontend only. Backend unchanged.

## User-facing behavior
- Own `ProfilePage` and `PublicProfilePage` both use `ProfileRatedPanel`, so both show `FavoritesCoverflow` under heading «Любимое». Empty favorite lists render nothing.
- Coverflow posters snap to center. The center poster is 120×180; side posters are 100×150. Horizontal scroll rotates posters with perspective.
- Tap or keyboard (Enter / Space) flips a poster. The back shows the large `rating` and, when present, a short `watch_note`. Missing or blank notes show rating only. Each poster button is labeled «Перевернуть, {название}».
- `prefers-reduced-motion: reduce` drops rotations and perspective; scroll-snap remains.
- Favorites drill still scrolls to `#profile-favorite-strip` (`PROFILE_FAVORITE_STRIP_ID`).
- Own and public activity sections keep the title «Активность просмотров» and the month summary, and render `ProfileFilmstrip`: one horizontal strip of day squares for the last 30 days, with perforation along the top and bottom.
- Days with views use mint (`var(--filmony-mint)`) with opacity from count. Hover, focus, and tap show a hint of date and count only. `ActivityDistributionItem` is `{ date, count }`; there is no day-to-film title.
- Tapping a day with views still calls `onDaySelect(isoDate)` and drills to rated cards for that date.

## Technical notes
- `FavoritesCoverflow` lives in `apps/frontend/src/components/profile/FavoritesCoverflow.tsx` with styles in `FavoritesCoverflow.css`. Scroller uses `scroll-snap-type: x mandatory` and `scroll-snap-align: center`. On scroll and resize, `requestAnimationFrame` applies `perspective(600px) rotateY(...)` from each item’s offset to the scroller center (max 42°). Titles and posters come from `movieCardPrimaryTitle` / `movieCardPrimaryPoster`. Flip uses `rotateY(180deg)` and `backface-visibility: hidden`. Reduced motion clears transforms in JS and CSS.
- `ProfileRatedPanel` renders `FavoritesCoverflow` inside the existing `id={PROFILE_FAVORITE_STRIP_ID}` wrapper. `FavoriteMoviesStrip.tsx` and `favoriteShelf3d.css` were removed after the swap.
- `ProfileFilmstrip` lives in `apps/frontend/src/components/profile/ProfileFilmstrip.tsx` with styles in `ProfileFilmstrip.css`. The window is clipped with `clipHeatmapWindow` (`HEATMAP_WINDOW_DAYS = 30`). Hint text uses `formatActivityDayLabel` plus a Russian count phrase. Perforation is CSS `radial-gradient`. Mint opacity is `0.3 + 0.7 * (count / maxCount)`.
- `ProfileActivityHeatmapSection` still calls `useUserActivityHeatmapQuery` and keeps loading / error / empty. It renders `ProfileFilmstrip` instead of `ProfileActivityHeatmap`. Expand/collapse was dropped. `onDaySelect` is passed through. `ProfileActivityHeatmap.tsx` remains on disk and is unused by the section.
- `ActivityDistributionItem` stays `{ date, count }`. No backend activity schema, day-to-film titles, or new heatmap API.

## Tests
Frontend lint 0 errors, production build exit 0, Vitest 231/231. Backend tests N/A. Dedicated coverflow/filmstrip unit tests were not added in this phase. 375px scroll and poster flip were not manually verified.

Feature remains `in_progress` until PR merge. Phase 3 is implemented on branch `profile-2`.
