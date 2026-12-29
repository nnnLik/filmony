# Result: Profile Favorites And Activity (Profile 2.0 Phase 3)

## Status
Implemented on branch `profile-2`. Feature stays `in_progress` until PR merge.

## What shipped
- `FavoritesCoverflow` replaced `FavoriteMoviesStrip` in `ProfileRatedPanel`, still inside `#profile-favorite-strip` (`PROFILE_FAVORITE_STRIP_ID`). Heading «Любимое» remains. Empty items return `null`.
- Coverflow: horizontal scroll-snap, center 120×180 / sides 100×150, `perspective(600px) rotateY(...)` on scroll via rAF. Tap/keyboard flip shows large `rating` and short `watch_note` when present; rating only when the note is missing or blank. `aria-label` «Перевернуть, {название}». Reduced motion: no rotations/perspective, snap only.
- `FavoriteMoviesStrip.tsx` and `favoriteShelf3d.css` removed after the swap.
- `ProfileActivityHeatmapSection` renders `ProfileFilmstrip` instead of `ProfileActivityHeatmap`. Same `useUserActivityHeatmapQuery`, title «Активность просмотров», month summary, and `onDaySelect`. Window is last 30 days via `clipHeatmapWindow`. Days with views use mint opacity from count.
- Filmstrip hint/tooltip is date and count only. `ActivityDistributionItem` stays `{ date, count }`. No film titles invented for a day.
- Own and public profiles both pick up the shared `ProfileRatedPanel` and `ProfileActivityHeatmapSection` swap. Backend unchanged.

## Verification
- `cd apps/frontend && npm run lint && npm run build && npm run test`: lint 0 errors, build exit 0, tests 231/231.
- Backend tests N/A.
- 375px scroll and poster flip were not manually verified.

## Out of scope (unchanged)
Credits screen, library merge, view transitions, recap tile, taste duel, backend activity schema, day-to-film titles, MovieCard schema, new heatmap API, `ProfilePassport` / `TastePrint` redesign.
