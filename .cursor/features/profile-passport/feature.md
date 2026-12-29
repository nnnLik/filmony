# Profile Passport (Profile 2.0 Phase 1)

## Metadata

- Feature slug: `profile-passport`
- Status: **in_progress**
- Target area: frontend (Mini App) only; backend N/A
- Branch worktree: `profile-2`
- Depends on: `profile-foundation` (tokens, `ProfileSurface`, unused `useProfilePalette`)

## Scope

Phase 1 of **Profile 2.0**. Replace the own-profile header chrome with a passport card: palette gradient, tilt, share of the public profile URL, and a collapsed mini-header after scroll.

Inventory (current tree, do not invent):

- Own `ProfilePage` currently renders `ProfileHeader` + `ProfileCompactMetrics`. There is **no** cropped-gradient header block to delete.
- `MyProfile` (frontend `profileTypes.ts` and backend `internal/profile/my_profile.go`) has **no** `created_at` / join date.
- Public profile route exists: `/u/:userId`. Share helpers exist: `openTelegramShareUrl`, `copyTextToClipboard`, and `navigator.share` in `monthlyRecapShare`. There is **no** dedicated profile-share API.
- `ProfileCompactMetrics` is also imported by `PublicProfilePage`. Keep the file in this phase.
- Profile / AppShell scroll is **window/document**. `AppShell` `main` (`.app-shell__main`) is not a dedicated overflow container.
- Tilt exists elsewhere as `useYearRecapParallax` / `usePosterParallax` (refs + rAF, reduced motion off). Reuse that **approach**; do not copy that code.
- Phase 0 already shipped `useProfilePalette`, profile tokens, `--filmony-font-display` (`Unbounded`), and `--filmony-duration-base`.
- `useCollapsedHeader` may already exist from parallel work; wire it if present, otherwise add it.

### In scope

- **`ProfilePassport`:** New `apps/frontend/src/components/profile/ProfilePassport.tsx` on own `ProfilePage` in place of `ProfileHeader` + `ProfileCompactMetrics`.
  1. Palette gradient background (`useProfilePalette` on favorite films): `linear-gradient(160deg, primary 0%, transparent 70%)`, block height 220px.
  2. Round avatar 88px, 2px border `rgb(255 255 255 / 0.15)`. Keep own-profile avatar edit (`OwnProfileAvatar`) and the rating streak badge that `ProfileHeader` already shows.
  3. Display name in Unbounded 22px; `@profile_slug` in monospace as today.
  4. **Omit** «В Filmony с {месяц год}» — join date is not in `MyProfile`.
  5. Three counts in a row: Оценено, Позже, Любимые — same data and drill targets as `ProfileCompactMetrics`.
- **Actions under the passport:** «Титры» switches to the existing Statistics tab (`setMainTab('stats')`; no credits screen in this phase). «Поделиться» shares the public profile URL `/u/:userId` via existing helpers (`navigator.share` when available, else `openTelegramShareUrl` / `copyTextToClipboard`).
- **Tilt:** Wrapper inside `ProfilePassport`. Gyro (`deviceorientation` beta/gamma) max 8°, pointer fallback max 8°. iOS `DeviceOrientationEvent.requestPermission()` only on first tap of the passport. Disabled when `prefers-reduced-motion: reduce`. Smooth with `requestAnimationFrame`; write `transform` via ref, not React state per event.
- **Collapsed header:** `useCollapsedHeader` listens to window `scrollY` / `document.documentElement.scrollTop`; true when scrolled **more than 160px**. When true, `PageHeader` (or a strip) shows a 32px mini-avatar and name. Opacity/transform use `--filmony-duration-base`. Do not put `position: sticky` on large blocks without checking `BottomNav` overlap.
- **Own profile only:** `PublicProfilePage` keeps `ProfileHeader` + `ProfileCompactMetrics`.
- **Tests:** `ProfilePassport` render (name, three counts, no palette, no date); `useCollapsedHeader` 160px threshold. Tilt is manual, not jsdom. Frontend lint/build/test. Backend tests N/A.

## Out of scope (Phase 1)

- Taste print, favorites coverflow, filmstrip, credits screen, library merge, view transitions, recap tile, taste duel.
- Backend `created_at` / join date, new profile-share API, MovieCard schema changes.
- Redesigning `PublicProfilePage`.
- Deleting `ProfileCompactMetrics.tsx` or `ProfileHeader.tsx`.
- Copying `useYearRecapParallax` / `usePosterParallax` implementations.
- Pepe, monthly/year recap decks, feed, collections.

## Acceptance criteria

- [x] Own `ProfilePage` shows `ProfilePassport` instead of `ProfileHeader` + `ProfileCompactMetrics`; passport is full width with token spacing; no cropped-gradient header.
- [x] Passport omits «В Filmony с …».
- [x] Оценено / Позже / Любимые match previous values and keep the same drill navigation.
- [x] «Титры» opens the Statistics tab; «Поделиться» shares `/u/:userId` with existing helpers.
- [ ] Tilt uses refs + rAF, max 8°, off under reduced motion; iOS permission only after passport tap.
- [ ] After scrolling more than 160px, mini-avatar + name appear without layout jumps; `BottomNav` is not covered.
- [x] `PublicProfilePage` still uses `ProfileHeader` + `ProfileCompactMetrics`; `ProfileCompactMetrics.tsx` remains.
- [x] `cd apps/frontend && npm run lint && npm run build && npm run test` passes. Backend tests N/A.
