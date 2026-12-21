# 2026-12-20T232100Z bottom-nav-scroll-hide closeout

- **Feature:** bottom-nav-scroll-hide
- **Type:** closeout
- **Summary:** Auto-hide bottom nav on scroll down/up with top/route reset; window + registered container scroll.

## Files
- `apps/frontend/src/lib/bottomNavAutoHide.ts`
- `apps/frontend/src/lib/__tests__/bottomNavAutoHide.test.ts`
- `apps/frontend/src/features/scrollRestore/containers.ts`
- `apps/frontend/src/components/navigation/BottomNav.tsx`
- `apps/frontend/src/layout/AppShell.tsx`
- `apps/frontend/src/components/navigation/ScrollToTopFab.tsx`
- `docs/features/bottom-nav-scroll-hide.md`

## Verification
- `cd apps/frontend && npm run test -- src/lib/__tests__/bottomNavAutoHide.test.ts`
- `cd apps/frontend && npm run lint`
