# Profile foundation

Phase 0 of Profile 2.0: unify profile styles without a redesign. Shared tokens, a `ProfileSurface` card wrapper, and an unused palette hook. Frontend only.

## User-facing behavior
- Compact metrics, activity heatmap, stats summary card, and the stats metric strip share the same surface: spacing, radius, and card shadow from profile tokens.
- Profile layout, header, shelves, and palette-driven coloring stay as they are. `ProfilePage` still uses `ProfileHeader`.
- `--filmony-muted` (`#a8bdd0`) on `#0a1018` is 9.87:1.

## Technical notes
- Tokens in `apps/frontend/src/index.css`: `--profile-space-1/2/3/4/6/8`, `--profile-radius-sm/md/lg`, `--profile-shadow-card`. Existing `--filmony-duration-*` and `--filmony-ease` were already present and were left unchanged.
- `ProfileSurface` wraps `ProfileCompactMetrics`, `ProfileActivityHeatmapSection`, `ProfileStatsSummaryCard`, and the `ProfileStatsPanel` metric strip.
- `useProfilePalette` + `resolveProfilePalette` read `palette_dominant`, `palette_accent`, `palette_muted` on `MovieCard`. The hook is covered by a unit test and is not used in UI yet.
- Shelf CSS paths: `apps/frontend/src/components/profile/gamification/profileShelfPhysics.css`; favorite strip uses `favoriteShelf3d.css`.

## Tests
Vitest: `useProfilePalette`. Full frontend suite 215/215. Lint and production build pass. Own-profile screenshots were blocked: local browser redirected to `/login` because `VITE_TELEGRAM_BOT_USERNAME` is not set.

Feature remains `in_progress` until PR merge. Phase 0 is implemented on branch `profile-foundation`.
