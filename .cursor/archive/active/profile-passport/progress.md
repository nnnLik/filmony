# Progress Log

## Feature
- Slug: `profile-passport`
- Status: in_progress

## Action Entries
### 2026-12-29 05:24
- Action type: plan
- Summary: Kickoff for Profile 2.0 Phase 1 (`profile-passport`). Spec and plans written: own-profile passport card with palette gradient, tilt, public-URL share, and collapsed mini-header. Frontend only; backend N/A. Phase 0 (`profile-foundation`) closed in HOT `recent_completed`.
- Files:
  - `.cursor/features/profile-passport/feature.md`
  - `.cursor/features/profile-passport/plan.md`
  - `.cursor/active/profile-passport/plan.md`
  - `.cursor/active/profile-passport/progress.md`
  - `.cursor/HOT.md`
- Verification:
  - Lifecycle docs created; application source not edited.
- Notes:
  - Scope limited to steps 1.1–1.6. No taste print, coverflow, filmstrip, credits screen, or public-profile redesign.
  - Inventory: own `ProfilePage` uses `ProfileHeader` + `ProfileCompactMetrics` (no cropped gradient). `MyProfile` has no `created_at` — omit «В Filmony с …». Public URL `/u/:userId`; share via `openTelegramShareUrl`, `copyTextToClipboard`, `navigator.share`; no profile-share API. Keep `ProfileCompactMetrics.tsx` (`PublicProfilePage`). Scroll is window/document. Tilt: refs + rAF, do not copy recap/poster parallax. `useCollapsedHeader` may already exist from parallel work.
  - HOT: `profile-foundation` moved to top of `recent_completed`; `collections-directors-tab` evicted and archived via `.cursor/scripts/archive-active-slug.sh`.

### 2026-12-29
- Action type: verification
- Summary: Phase 1 implemented on branch `profile-2`. Own `ProfilePage` uses `ProfilePassport` (palette wash, tilt, share, stats-tab «Титры») and `useCollapsedHeader` mini-header. Join date omitted. `PublicProfilePage` still uses `ProfileHeader` + `ProfileCompactMetrics`. Status remains `in_progress` until PR merge.
- Files:
  - `apps/frontend/src/components/profile/ProfilePassport.tsx`
  - `apps/frontend/src/components/profile/ProfilePassport.css`
  - `apps/frontend/src/components/profile/ProfilePassport.test.tsx`
  - `apps/frontend/src/hooks/useCollapsedHeader.ts`
  - `apps/frontend/src/hooks/__tests__/useCollapsedHeader.test.ts`
  - `apps/frontend/src/pages/ProfilePage.tsx`
  - `docs/features/profile-passport.md`
  - `.cursor/active/profile-passport/progress.md`
  - `.cursor/active/profile-passport/result.md`
  - `.cursor/features/profile-passport/feature.md`
- Verification:
  - `cd apps/frontend && npm run lint && npm run build && npm run test`
  - lint exit 0; 1 pre-existing warning in `FeedVirtualizedList.tsx` (untouched)
  - build exit 0
  - test 225/225
- Notes:
  - `MyProfile` has no `created_at`; passport omits «В Filmony с …».
  - Share uses `/u/:id` via `navigator.share` / `openTelegramShareUrl` / `copyTextToClipboard`.
  - «Титры» calls `setMainTab('stats')`.
  - Tilt: refs + rAF, max 8°, reduced motion off, iOS permission on first passport tap. Manual tilt check not done in this environment.
  - Collapsed header: `> 160px`, 32px mini-avatar + name in `PageHeader` subtitle. Visual layout / `BottomNav` overlap not checked here.
  - Own-profile screenshots blocked: login required; Vite may be down.
  - Application source was not edited in this docs step.
