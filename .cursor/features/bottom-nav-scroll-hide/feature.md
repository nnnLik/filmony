# Bottom nav auto-hide on scroll

## Scope
- Hide bottom navigation smoothly when user scrolls down; show when scrolling up.
- ~6px delta threshold; always visible within 8px of scroll top.
- Reset visible on route pathname change.
- Window scroll (AppShell) + registered scroll containers (`registerScrollContainer`).

## Acceptance
- [x] Transform transition ~200ms; `motion-reduce` disables animation.
- [x] Works on feed (window) and any page with registered container scroll.
- [x] FAB offset follows hidden nav on non-feed routes with bottom nav.
- [x] Unit test for direction logic; frontend lint clean.
