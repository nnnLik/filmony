# Implementation Plan

## Feature
- Slug: `profile-taste-print`
- Source spec: `.cursor/features/profile-taste-print/feature.md`

## Goal
- Desired outcome: Phase 2 of Profile 2.0 — own profile shows a deterministic taste print under the passport, generated from genre counts, watch count, and the favorite-film palette, with a 1080×1920 PNG export. Public profile chrome stays unchanged.

## Assumptions
- Frontend only; backend N/A. Reuse `GET /api/users/:id/stats` via `useUserMovieCardStatsQuery`. Do not add a taste-print API or a genre catalog.
- `UserMovieCardStats.genre_distribution` items are `{ genre, count }`. Missing/empty array is valid. Generator keys are the incoming `genre` strings (tests may use «драма» and «комедия»).
- Seed is `MyProfile.id`. `watchCount` is `MyProfile.cards_count`.
- Palette is `useProfilePalette(favoriteStripItems)` (`primary` / `accent` / `muted`), same source as `ProfilePassport`.
- Own `ProfilePage` already renders `ProfilePassport`. Place `TastePrint` under it. Recap banner may remain below the print.
- No FNV-1a / mulberry32 / tasteprint module exists; add new code. Do not copy recap/poster parallax or recap share layout.
- `exportPng` is 1080×1920. Existing share helpers use canvas + `toBlob`; recap cards are 1080×1350 — do not reuse that height.
- Status remains `in_progress` until closeout.

## Step-by-Step Plan
1. Add `apps/frontend/src/lib/tasteprint/generate.ts`: FNV-1a seed hash, mulberry32 PRNG, print params from seed, `watchCount`, incoming genre `{ genre, count }` rows, and palette. No invented genre list.
2. Add `TastePrint` UI (component + CSS as needed) that renders the generated print with palette colors. Empty genre data must not throw.
3. Add `exportPng` for 1080×1920 PNG (canvas + `toBlob`, same family as existing share helpers).
4. Wire own `ProfilePage`: fetch stats with `useUserMovieCardStatsQuery(profile.id)`, pass `genre_distribution`, `cards_count`, `id`, and `favoriteStripItems`. Render `TastePrint` under `ProfilePassport`. Leave `PublicProfilePage` unchanged.
5. Tests: generator determinism and incoming keys; `TastePrint` render; export dimensions 1080×1920 where the test environment allows. Run frontend lint, build, and test.

## Files Expected To Change
- `apps/frontend/src/lib/tasteprint/generate.ts` (new)
- `apps/frontend/src/lib/tasteprint/` export helper (new, `exportPng`)
- `apps/frontend/src/components/profile/TastePrint.tsx` (new) and CSS as needed
- `apps/frontend/src/components/profile/TastePrint.test.tsx` (new)
- `apps/frontend/src/lib/tasteprint/generate.test.ts` (new) or colocated tests
- `apps/frontend/src/pages/ProfilePage.tsx` (TastePrint under passport; stats query)
- `.cursor/features/profile-taste-print/feature.md`, `.cursor/features/profile-taste-print/plan.md`, `.cursor/active/profile-taste-print/plan.md`, `.cursor/active/profile-taste-print/progress.md`

## Verification Plan
- Commands to run: `cd apps/frontend && npm run lint && npm run build && npm run test`
- Manual checks: own profile shows taste print under passport; colors follow favorite palette; same profile regenerates the same print; export is 1080×1920; public profile unchanged.
- **Backend tests:** N/A — frontend-only phase. No `make backend-test` required.

## Risks And Mitigations
- Risk: Mapping incoming genres onto a new catalog or English slugs.
  - Mitigation: Use `genre` strings from `genre_distribution` as keys; tests may pass «драма» and «комедия».
- Risk: Using a new watch-count field or a random seed.
  - Mitigation: `watchCount` = `MyProfile.cards_count`; seed = `profile.id`.
- Risk: Exporting at recap size 1080×1350.
  - Mitigation: Taste-print PNG is 1080×1920.
- Risk: Fetching stats only on the Statistics tab, so the print has no genre rows on the default movies tab.
  - Mitigation: Call `useUserMovieCardStatsQuery` on own `ProfilePage` (or pass stats down) so the print under the passport has data without opening stats.
