# Bottom navigation auto-hide

The primary bottom tab bar hides while scrolling down and reappears when scrolling up, so feed and list pages gain vertical space without losing quick navigation.

## Behavior
- **Thresholds:** 6px minimum scroll delta to toggle; within 8px of the top the bar is always shown (prevents stuck-hidden).
- **Routes:** Resets to visible on every pathname change.
- **Scroll sources:** `window` on all AppShell pages; elements registered with `registerScrollContainer` (e.g. feed main) also drive visibility via `scrollTop`.
- **Motion:** ~200ms transform; users with reduced motion see instant changes.
- **FAB:** On routes with bottom nav, the scroll-to-top button moves down when the bar is hidden.

## Code
- Core: `apps/frontend/src/lib/bottomNavAutoHide.ts`
- Shell wiring: `AppShell` (`BottomNavScrollSync`), `BottomNav`, `scrollRestore/containers.ts`
