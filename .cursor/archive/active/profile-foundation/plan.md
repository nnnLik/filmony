# Implementation Plan

## Feature
- Slug: `profile-foundation`
- Source spec: `.cursor/features/profile-foundation/feature.md`

## Goal
- Desired outcome: Phase 0 of Profile 2.0 — unify profile styles without a redesign by declaring tokens, introducing `ProfileSurface` on metrics/activity/stats, and adding an unused `useProfilePalette` hook with a test.

## Assumptions
- Frontend only; backend N/A. No API or MovieCard schema changes.
- `ProfilePage` already composes `ProfileHeader` (not a cropped-gradient header), `ProfileCompactMetrics`, `ProfileActivityHeatmapSection`, and `ProfileStatsTab` / `ProfileStatsPanel`.
- MovieCard already exposes `palette_dominant`, `palette_accent`, `palette_muted`.
- `--filmony-muted` is already `#a8bdd0`.
- `profileShelfPhysics.css` lives at `apps/frontend/src/components/profile/gamification/profileShelfPhysics.css`; favorite strip uses `favoriteShelf3d.css`. Shelves are inventory only in this phase.
- Status remains `in_progress` until closeout.

## Step-by-Step Plan
0.1. Declare profile CSS tokens (surfaces, borders, radii, muted). Reuse `--filmony-muted: #a8bdd0`.
0.2. Add `ProfileSurface` as the shared profile card/section wrapper; do not change `ProfileHeader` layout or gradient treatment.
0.3. Use `ProfileSurface` in `ProfileCompactMetrics`, `ProfileActivityHeatmapSection`, and `ProfileStatsTab` / `ProfileStatsPanel` without a visual redesign.
0.4. Add `useProfilePalette` (reads `palette_dominant` / `palette_accent` / `palette_muted`) and a unit test. Keep the hook unused in UI. Run frontend lint, build, and test.

## Files Expected To Change
- Profile token / stylesheet files under `apps/frontend/src/` (declare profile tokens; keep `--filmony-muted`).
- New `ProfileSurface` component under `apps/frontend/src/components/profile/`.
- `ProfileCompactMetrics`, `ProfileActivityHeatmapSection`, `ProfileStatsTab` / `ProfileStatsPanel` (wrap with `ProfileSurface`).
- New `useProfilePalette` hook and unit test under `apps/frontend/`.
- `.cursor/features/profile-foundation/feature.md`, `.cursor/features/profile-foundation/plan.md`, `.cursor/active/profile-foundation/plan.md`, `.cursor/active/profile-foundation/progress.md`.

## Verification Plan
- Commands to run: `cd apps/frontend && npm run lint && npm run build && npm run test`
- Manual checks: `ProfilePage` still uses `ProfileHeader`; metrics, activity, and stats sit on `ProfileSurface`; no passport / taste print; `useProfilePalette` is not imported by profile UI; shelves (`profileShelfPhysics.css`, `favoriteShelf3d.css`) unchanged.
- **Backend tests:** N/A — frontend-only phase. No `make backend-test` required.

## Risks And Mitigations
- Risk: Token/surface work drifts into a visual redesign.
  - Mitigation: Keep Phase 0 to tokens + `ProfileSurface` wiring; leave `ProfileHeader` and shelf CSS as-is.
- Risk: Palette hook gets wired into UI early.
  - Mitigation: Acceptance requires the hook unused in UI; cover the hook with a unit test only.
