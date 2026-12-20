# Result: bottom-nav-scroll-hide

## Implemented
- Scroll-direction reducer (8px top band, 6px delta) with global subscribe API.
- Window listener via `BottomNavScrollSync` in AppShell; container scroll via `registerScrollContainer`.
- Bottom nav `translate-y` hide (~200ms, reduced-motion off).
- Scroll-to-top FAB drops to low offset when nav hidden.

## Changed files
- `apps/frontend/src/lib/bottomNavAutoHide.ts`
- `apps/frontend/src/lib/__tests__/bottomNavAutoHide.test.ts`
- `apps/frontend/src/features/scrollRestore/containers.ts`
- `apps/frontend/src/components/navigation/BottomNav.tsx`
- `apps/frontend/src/layout/AppShell.tsx`
- `apps/frontend/src/components/navigation/ScrollToTopFab.tsx`

## Verification
- `cd apps/frontend && npm run test -- src/lib/__tests__/bottomNavAutoHide.test.ts` — 5 passed
- `cd apps/frontend && npm run lint` — clean (no new issues)
- Manual: scroll down on feed/search — nav hides; scroll up — shows; at top always visible; navigate — nav visible.

## Limitations
- Feed FAB (`FeedTopFab`) still uses fixed bottom offset (not synced with hide).
