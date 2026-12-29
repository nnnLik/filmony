# Implementation Plan

## Feature
- Slug: `profile-passport`
- Source spec: `.cursor/features/profile-passport/feature.md`

## Goal
- Desired outcome: Phase 1 of Profile 2.0 — own profile header becomes a palette passport card with tilt, public-URL share, and a collapsed mini-header after 160px of window scroll. Public profile chrome stays on `ProfileHeader` + `ProfileCompactMetrics`.

## Assumptions
- Frontend only; backend N/A. `MyProfile` has no `created_at`; passport omits «В Filmony с …».
- Own `ProfilePage` currently uses `ProfileHeader` + `ProfileCompactMetrics`, not a cropped-gradient header. Replace those two blocks; do not hunt for a missing gradient crop.
- `useProfilePalette` exists from phase 0 and is unused in UI until this phase. Favorites for palette: `favoriteStripItems` on `ProfilePage`.
- `ProfileCompactMetrics` is imported by `PublicProfilePage`; do not delete the file.
- Public URL is `/u/:userId`. Share via existing `navigator.share`, `openTelegramShareUrl`, `copyTextToClipboard`. No dedicated profile-share API.
- Scroll is window/document; `.app-shell__main` is not an overflow container. `useCollapsedHeader` may already exist; reuse it.
- Tilt: new code with refs + rAF; do not copy `useYearRecapParallax` / `usePosterParallax`.
- Unbounded is already loaded (`index.html`, `--filmony-font-display`).
- Status remains `in_progress` until closeout.

## Step-by-Step Plan
1.1. Add `ProfilePassport`: palette gradient 220px, 88px avatar (keep `OwnProfileAvatar` + streak badge), Unbounded name, `@slug`, three counts. Omit join-date line. Wire `useProfilePalette(favoriteStripItems)`.
1.2. Add tilt wrapper: gyro max 8°, pointer fallback max 8°, iOS permission on first passport tap, reduced motion off, rAF + ref transform.
1.3. Add passport actions: «Титры» → stats tab; «Поделиться» → `/u/:userId` with existing share helpers.
1.4. Collapse: `useCollapsedHeader` (create if missing) on window scroll, threshold `> 160`. Mini-avatar 32px + name in `PageHeader` / strip; duration `--filmony-duration-base`. Check `BottomNav`.
1.5. Replace `ProfileHeader` + `ProfileCompactMetrics` on `ProfilePage` only. Leave both components and `PublicProfilePage` unchanged. Do not delete `ProfileCompactMetrics.tsx`.
1.6. Tests: `ProfilePassport.test.tsx` (name, three counts, no palette, no date); `useCollapsedHeader.test.ts` if not already present. Run frontend lint, build, and test.

## Files Expected To Change
- `apps/frontend/src/components/profile/ProfilePassport.tsx` (new) and CSS as needed
- `apps/frontend/src/components/profile/ProfilePassport.test.tsx` (new)
- `apps/frontend/src/hooks/useCollapsedHeader.ts` and test (reuse if already present)
- Tilt helper under `apps/frontend/src/hooks/` or colocated with the passport (new; not a copy of recap/poster parallax)
- Share helper for `/u/:userId` under `apps/frontend/src/lib/` if a thin wrapper is needed
- `apps/frontend/src/pages/ProfilePage.tsx` (swap header chrome; collapsed header)
- `apps/frontend/src/components/layout/PageHeader.tsx` only if the mini-header lives there
- `.cursor/features/profile-passport/feature.md`, `.cursor/features/profile-passport/plan.md`, `.cursor/active/profile-passport/plan.md`, `.cursor/active/profile-passport/progress.md`

## Verification Plan
- Commands to run: `cd apps/frontend && npm run lint && npm run build && npm run test`
- Manual checks: own profile passport at top; after scroll > 160px mini-header; tilt on pointer/gyro; reduced motion disables tilt; iOS permission only on tap; counts match; share opens/copies `/u/:userId`; public profile still uses `ProfileHeader` + `ProfileCompactMetrics`; `BottomNav` not overlapped.
- **Backend tests:** N/A — frontend-only phase. No `make backend-test` required.

## Risks And Mitigations
- Risk: Deleting `ProfileCompactMetrics` because the original phase text said to remove it after the move.
  - Mitigation: `PublicProfilePage` still imports it; keep the file in phase 1.
- Risk: Inventing «В Filmony с …» from a missing join date.
  - Mitigation: Omit the line; `MyProfile` has no `created_at`.
- Risk: Collapsed header listens to the wrong scroll container.
  - Mitigation: Listen to window/document; AppShell main is not overflow.
- Risk: Copying recap/poster parallax hooks that write CSS variables, not card tilt.
  - Mitigation: New tilt code; refs + rAF only as the approach.
