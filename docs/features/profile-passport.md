# Profile passport

Phase 1 of Profile 2.0: own-profile header becomes a passport card. Palette gradient, tilt, public-URL share, and a collapsed mini-header after scroll. Frontend only.

## User-facing behavior
- Own `ProfilePage` shows `ProfilePassport` in place of `ProfileHeader` + `ProfileCompactMetrics`. The card is full width, with a 220px palette wash, 88px round avatar, Unbounded name, `@profile_slug`, streak badge, and three counts: Оценено, Позже, Любимые.
- «В Filmony с …» is omitted. `MyProfile` has no `created_at`.
- «Титры» switches to the existing Statistics tab. «Поделиться» shares `/u/:userId`.
- After the window scrolls more than 160px, `PageHeader` shows a 32px mini-avatar and the display name.
- `PublicProfilePage` still uses `ProfileHeader` + `ProfileCompactMetrics`.

## Technical notes
- `ProfilePassport` lives in `apps/frontend/src/components/profile/ProfilePassport.tsx` with styles in `ProfilePassport.css`. Wash: `linear-gradient(160deg, primary 0%, transparent 70%)` from `useProfilePalette(favoriteStripItems)`. Avatar keeps `OwnProfileAvatar` and `RatingStreakAuthorBadge`. Counts use the same fields and drill handlers as the previous compact metrics (`cards_count`, `watchlist_count`, `favorites_count`).
- Share builds `/u/:userId` on the current origin. Order: `navigator.share` when available; on native-share failure, `copyTextToClipboard`; otherwise `openTelegramShareUrl` then `copyTextToClipboard`. No profile-share API.
- Tilt is colocated in `ProfilePassport` (`usePassportTilt`): gyro `deviceorientation` beta/gamma and pointer fallback, max 8°, refs + `requestAnimationFrame`, `transform` written on the DOM node. iOS `DeviceOrientationEvent.requestPermission()` runs only on first passport tap. Disabled when `prefers-reduced-motion: reduce`. Recap/poster parallax hooks were not copied.
- `useCollapsedHeader` listens to window `scroll` and reads `window.scrollY || document.documentElement.scrollTop`. True when scroll is **more than** 160px. Mini-header lives in `PageHeader` subtitle; opacity/transform use `--filmony-duration-base`.
- `ProfileHeader.tsx` and `ProfileCompactMetrics.tsx` remain. `PublicProfilePage` is unchanged in this phase.

## Tests
Vitest: `ProfilePassport` (display name, `@slug`, three counts, no palette, no «В Filmony с»); `useCollapsedHeader` (`> 160` threshold, `documentElement.scrollTop` fallback). Tilt is manual, not jsdom. Full frontend suite 225/225. Lint exit 0 (1 pre-existing `FeedVirtualizedList` warning) and production build pass. Own-profile screenshots were blocked: login required, and Vite may be down. Tilt, iOS permission, collapsed-header layout, and `BottomNav` overlap were not checked in this environment.

Feature remains `in_progress` until PR merge. Phase 1 is implemented on branch `profile-2`.
