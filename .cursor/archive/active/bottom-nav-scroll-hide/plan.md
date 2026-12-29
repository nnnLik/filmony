# Plan: bottom-nav-scroll-hide

1. Add `lib/bottomNavAutoHide.ts` — pure reducer, subscribe API, window/container notify, `BottomNavScrollSync`.
2. Wire `containers.ts` scroll listeners → `notifyContainerScroll`.
3. `BottomNav` — `useBottomNavVisible`, translate-y transition.
4. `AppShell` — mount `BottomNavScrollSync`.
5. `ScrollToTopFab` — lower when nav hidden.
6. Vitest for `applyBottomNavScrollDelta`.
7. Docs + closeout artifacts.
