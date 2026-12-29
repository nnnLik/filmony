# Implementation Plan

## Feature
- Slug: `profile-favorites-activity`
- Source spec: `.cursor/features/profile-favorites-activity/feature.md`

## Goal
- Desired outcome: Phase 3 of Profile 2.0 — rated panels show a favorites coverflow, and the activity section shows a 30-day filmstrip instead of the heatmap grid. Same favorites drill id, same activity query, same `onDaySelect`. Backend unchanged. Own and public profiles both pick up the shared components.

## Assumptions
- Frontend only; backend N/A. `ActivityDistributionItem` is `{ date, count }` only. Do not invent day-to-film titles. Tooltip/hint is date and count.
- `FavoriteMoviesStrip` is rendered from `ProfileRatedPanel` inside `id={PROFILE_FAVORITE_STRIP_ID}`. Keep that wrapper. `ProfileRatedPanel` is used on `ProfilePage` and `PublicProfilePage`.
- `MovieCard` has `rating` and optional `watch_note`. Flip back uses those fields; missing note → rating only.
- `ProfileActivityHeatmapSection` already calls `useUserActivityHeatmapQuery(userId, null)` and receives `onDaySelect`. Keep both. Replacing the section visual affects own and public profile.
- Heatmap window is last 30 days via `clipHeatmapWindow`. Reuse clipping, `buildActivityHeatmapGrid` if useful for day list, and `formatActivityDayLabel`.
- Activity squares use `var(--filmony-mint)` because activity data has no film palette. Opacity 0.3–1 from `count`.
- No carousel libraries, no new deps, no `eslint-disable`. Russian strings.
- Status remains `in_progress` until closeout.

## Step-by-Step Plan
1. Add `FavoritesCoverflow.tsx` + colocated CSS: heading «Любимое», scroll-snap, center 120×180 / sides 100×150, perspective `rotateY` on scroll via rAF, flip to rating + optional `watch_note`, keyboard «Перевернуть, {название}», reduced-motion snap-only. Titles/posters via `movieCardPrimaryTitle` / `movieCardPrimaryPoster`.
2. Wire `ProfileRatedPanel` to render `FavoritesCoverflow` inside the existing `PROFILE_FAVORITE_STRIP_ID` wrapper. Grep `FavoriteMoviesStrip`; delete tsx/css only if unused.
3. Add `ProfileFilmstrip.tsx` + CSS: 30/31 mint squares, perforation via `radial-gradient`, clip to 30 days, hint date+count, `onDaySelect(isoDate)` on days with views.
4. Update `ProfileActivityHeatmapSection` to render `ProfileFilmstrip` instead of `ProfileActivityHeatmap`. Keep loading/error/empty, title «Активность просмотров», month summary, same query and `onDaySelect`. Expand/collapse may be dropped.
5. Tests: coverflow render/flip; filmstrip window and date+count hint. Run frontend lint, build, and test.

## Files Expected To Change
- `apps/frontend/src/components/profile/FavoritesCoverflow.tsx` (new) and colocated CSS
- `apps/frontend/src/components/profile/ProfileRatedPanel.tsx` (coverflow swap; keep strip id)
- `apps/frontend/src/components/profile/FavoriteMoviesStrip.tsx` and `favoriteShelf3d.css` (delete only if unused)
- `apps/frontend/src/components/profile/ProfileFilmstrip.tsx` (new) and CSS
- `apps/frontend/src/components/profile/ProfileActivityHeatmapSection.tsx` (filmstrip instead of heatmap grid)
- Coverflow / filmstrip tests as needed
- `.cursor/features/profile-favorites-activity/feature.md`, `.cursor/features/profile-favorites-activity/plan.md`, `.cursor/active/profile-favorites-activity/plan.md`, `.cursor/active/profile-favorites-activity/progress.md`

## Verification Plan
- Commands to run: `cd apps/frontend && npm run lint && npm run build && npm run test`
- Manual checks: own and public rated tabs show coverflow under «Любимое»; flip shows rating and note; favorites drill still scrolls to `#profile-favorite-strip`; activity section shows 30-day filmstrip; hint is date and count; day tap still drills to rated cards for that date.
- **Backend tests:** N/A — frontend-only phase. No `make backend-test` required. Do not change backend.

## Risks And Mitigations
- Risk: Inventing a film title for a heatmap day.
  - Mitigation: `ActivityDistributionItem` is `{ date, count }` only. Hint shows date and count.
- Risk: Changing the activity query or dropping `onDaySelect`.
  - Mitigation: Keep `useUserActivityHeatmapQuery` and pass `onDaySelect` through to the filmstrip.
- Risk: Breaking favorites drill by removing `PROFILE_FAVORITE_STRIP_ID`.
  - Mitigation: Keep the wrapper `id` on `ProfileRatedPanel`.
- Risk: Assuming the visual swap is own-profile only.
  - Mitigation: `ProfileRatedPanel` and `ProfileActivityHeatmapSection` are shared; public profile gets the same coverflow and filmstrip.
- Risk: Showing a year-long heatmap window.
  - Mitigation: Clip with `clipHeatmapWindow` (last 30 days).
