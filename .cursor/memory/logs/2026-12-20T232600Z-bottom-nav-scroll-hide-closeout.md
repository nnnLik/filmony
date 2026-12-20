# 2026-12-20T232600Z bottom-nav-scroll-hide closeout

- **Feature:** `bottom-nav-scroll-hide`
- **Action:** closeout
- **Summary:** Auto-hide bottom nav on scroll down; show on scroll up. Window + feed scroll containers; route reset with scroll baseline.
- **Files:** `apps/frontend/src/lib/bottomNavAutoHide.ts`, `apps/frontend/src/components/navigation/BottomNavScrollSync.tsx`, `BottomNav.tsx`, `ScrollToTopFab.tsx`, `AppShell.tsx`, `scrollContainerRegistry.ts`, `containers.ts`, `docs/features/bottom-nav-scroll-hide.md`
- **Verification:** `cd apps/frontend && npm test -- --run src/lib/__tests__/bottomNavAutoHide.test.ts`; eslint on touched files.
