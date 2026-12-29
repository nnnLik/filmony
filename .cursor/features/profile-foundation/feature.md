# Profile Foundation (Profile 2.0 Phase 0)

## Metadata

- Feature slug: `profile-foundation`
- Status: **in_progress**
- Target area: frontend (Mini App) only; backend N/A
- Branch worktree: `profile-foundation`

## Scope

Phase 0 foundation of **Profile 2.0**. Unify profile styles **without a visual redesign**. Introduce shared tokens, a reusable `ProfileSurface`, and an unused `useProfilePalette` hook so later phases can build on a consistent surface language.

- **Tokens:** Declare profile CSS tokens (surfaces, borders, radii, muted text). `--filmony-muted` is already `#a8bdd0`; reuse it rather than introducing a second muted value.
- **ProfileSurface:** Shared surface wrapper for profile cards/sections. Wire it into existing profile chrome that already renders on `ProfilePage`: `ProfileCompactMetrics`, `ProfileActivityHeatmapSection`, and `ProfileStatsTab` / `ProfileStatsPanel`.
- **Header:** `ProfilePage` continues to use `ProfileHeader` (existing gradient treatment; not a cropped-gradient redesign).
- **Palette hook:** Add `useProfilePalette` (reads MovieCard fields `palette_dominant`, `palette_accent`, `palette_muted`) plus a unit test. The hook stays **unused in UI** in this phase.
- **Shelf CSS (inventory only, no restyle):** `profileShelfPhysics.css` lives at `apps/frontend/src/components/profile/gamification/profileShelfPhysics.css`; the favorite strip uses `favoriteShelf3d.css`. Phase 0 does not restyle shelves.
- **Docs & tests:** Frontend lint/build/test; backend tests N/A.

## Out of scope (Phase 0)

- Passport, taste print, and any other Profile 2.0 surfaces beyond tokens / `ProfileSurface` / unused palette hook.
- Visual redesign of `ProfileHeader`, metrics, activity, stats, or shelves.
- Using `useProfilePalette` in UI, poster theming, or live palette application.
- Backend API, MovieCard schema, or persistence changes.
- Restyling `profileShelfPhysics.css` or `favoriteShelf3d.css`.

## Acceptance criteria

- [x] Profile tokens are declared and available to profile components; `--filmony-muted` remains `#a8bdd0`.
- [x] `ProfileSurface` is used in metrics (`ProfileCompactMetrics`), activity (`ProfileActivityHeatmapSection`), and stats (`ProfileStatsTab` / `ProfileStatsPanel`).
- [x] `useProfilePalette` exists with a unit test and is **not** consumed by profile UI.
- [x] `ProfilePage` still uses `ProfileHeader`; no passport / taste print / redesign work lands in this slug.
- [x] `cd apps/frontend && npm run lint && npm run build && npm run test` passes. Backend tests N/A.
