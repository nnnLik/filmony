# Feature Request: Windows client

## Metadata
- Feature slug: `windows-client`
- Title: One client codebase for the website and a Windows Tauri app
- Status: planned
- Author: cursor-agent
- Created at: 2026-11-27T224500Z
- Priority: high
- Target area: fullstack

## Problem
- The product UI lives in `frontend/`. A separate empty `desktop/` app cannot show the same screens.
- Host details (HTTP, session, Telegram login, storage, «Смотреть») are mixed into screens, so a Windows build cannot swap them without forking the UI.
- In-app playback (pleer / HLS / Radarr) and watch party ship a player the product is dropping.

## Scope
- In scope:
  - Collapse `frontend/` and `desktop/` into `client/` with one UI tree and two full infrastructure trees (`infra/web`, `infra/desktop`).
  - Windows shell via Tauri 2, NSIS bundle only. Same screens as the site.
  - Desktop login uses the existing browser Telegram Login Widget. Session storage is the desktop implementation.
  - «Смотреть» on web and Windows shows an alert that playback is not implemented. No player route.
  - Delete in-app playback and watch party from the client, the backend, tests, and their feature/spec docs.
  - Add a short planned feature file for later desktop torrent playback.
- Out of scope:
  - Torrent engine, mpv, Torrentio, and any real playback.
  - macOS, Linux, and phone builds.
  - A new login protocol.
  - Rewriting product behavior of catalog, feed, cards, or watchlist.

## Functional Requirements
- [ ] `client/` is the only UI package. `frontend/` and `desktop/` are gone.
- [ ] Screens do not import `fetch`, `localStorage`, Telegram SDK, or `@tauri-apps/api`.
- [ ] `infra/web` and `infra/desktop` each contain their own API modules, auth, and storage.
- [ ] Web build uses `infra/web`. Windows build uses `infra/desktop` plus `src-tauri`.
- [ ] «Смотреть» calls `alert` on both platforms and does not navigate to a player.
- [ ] Playback and watch-party HTTP routes are removed. Tables for watch party are dropped by a new migration.

## Acceptance Criteria
- [ ] `npm run dev:web` serves the existing product UI from `client/`.
- [ ] `npm run dev:windows` opens that same UI in a Tauri window.
- [ ] Browser login still accepts Telegram Mini App initData and the login widget. Windows login accepts the login widget and keeps the token outside `localStorage`.
- [ ] No `FilmWatchPage`, watch-party UI, pleer client, or playback route remains.
- [ ] Backend tests pass without playback and watch-party suites.
- [ ] `docs` and `.cursor/features` no longer describe HLS, pleer, Radarr, or watch party as current behavior.
- [ ] `.cursor/features/desktop-torrent-playback/feature.md` exists and stays planned.

## Constraints
- Technical constraints: Vite alias `@infra` selects the tree from `TAURI_ENV_PLATFORM`. Desktop API modules use `fetch` in the webview; they do not import web modules. Rust stores the session and does not proxy product HTTP.
- Product/design constraints: watchlist and card rating stay. Watch party does not.

## References
- Related files/modules: `docs/superpowers/specs/2026-11-28-windows-client-design.md`
