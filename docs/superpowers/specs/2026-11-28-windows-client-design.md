# Windows client — Design Spec

**Date:** 2026-11-28  
**Status:** approved for implementation  
**Feature slug:** `windows-client`

---

## 1. Context

Filmony UI is a Vite + React app in `frontend/`. An empty Tauri app in `desktop/` does not share those screens. Session, HTTP, Telegram login, and «Смотреть» are called directly from screens, so a second host cannot swap them.

In-app playback (pleer iframe, HLS, the Radarr plan) and watch party are leaving the product. «Смотреть» becomes an alert until a later desktop-only torrent player.

Catalog, feed, cards, ratings, and watchlist stay. Their behavior moves with the screens; it is not redesigned.

## 2. Decisions

| Topic | Decision |
|---|---|
| Layout | One package, `client/`. Delete `frontend/` and `desktop/`. |
| UI | One tree, `client/src/app/`. Screens do not touch host APIs. |
| Infrastructure | Two full trees, `client/src/infra/web/` and `client/src/infra/desktop/`. |
| Selection | Vite alias `@infra`. `TAURI_ENV_PLATFORM` set → desktop tree. Unset → web tree. |
| Windows shell | Tauri 2. Bundle target `nsis` only. |
| Login | Web keeps Mini App initData and the Telegram Login Widget. Windows uses only the same widget as the standalone site. |
| Session | Web stores the bearer token in the current browser storage (`filmonySession`). Desktop stores it through Rust `invoke`. |
| HTTP | Each infra tree has its own `api/` modules and its own `client.ts`. Both use `fetch` from the webview to the existing API origin. Desktop modules do not import web modules. Rust does not proxy product HTTP. |
| «Смотреть» | Both `infra/*/watch.ts` call `alert("Просмотр пока не реализован")` and do not navigate. |
| Playback and watch party | Delete client, backend, tests, and current docs. Drop watch-party tables in a new migration. |
| Later playback | `.cursor/features/desktop-torrent-playback/feature.md` only. No engine in this feature. |

## 3. Tree and builds

```text
client/
  index.html
  package.json
  vite.config.ts
  src/
    main.tsx
    app/
    infra/
      web/
        api/
        auth/
        storage/
        watch.ts
      desktop/
        api/
        auth/
        storage/
        watch.ts
  src-tauri/
    tauri.conf.json
    src/main.rs
    src/lib.rs
```

`main.tsx` mounts `app/` and does not branch on platform.

Screens import `@infra/api/...`, `@infra/auth/...`, `@infra/storage/...`, and `@infra/watch`. The alias root is `src/infra/web` or `src/infra/desktop`, so the rest of the path matches.

Scripts:

| Script | What it does |
|---|---|
| `dev:web` | Vite only. Dev server stays on port `5176`. |
| `build:web` | Typecheck and Vite production build. This is the site artifact CI deploys. |
| `dev:windows` | `tauri dev`. `beforeDevCommand` runs `dev:web`. `devUrl` is `http://localhost:5176`. |
| `build:windows` | `tauri build`. `beforeBuildCommand` runs `build:web`. `frontendDist` is `../dist`. NSIS installer. |
| `lint:rust` | `cargo fmt --check` and `cargo clippy -D warnings` in `src-tauri`. |

`src-tauri` keeps dev incremental compilation on and release incremental compilation off.

CI (`ci-frontend.yml`) and deploy upload `client/dist` instead of `frontend/dist`. Workflow file names stay, so the existing badge URL keeps working. Root `.gitignore` ignores `client/node_modules` the same way it ignored `frontend/node_modules`.

The current `desktop/src` React stub is discarded. `src-tauri` is rewritten inside `client/` to this config. Default Tauri icons needed for NSIS stay.

## 4. App versus infra

`src/app/` receives today's pages, components, hooks that only orchestrate UI, and routes. Forbidden imports from `app/`: `fetch`, `localStorage`, `sessionStorage`, `@telegram-apps/*`, `@tauri-apps/api`, `window.open`.

`src/infra/web/` and `src/infra/desktop/` mirror files:

- `api/` — one file per current `frontend/src/api/*` module, including `client.ts`. Playback and watch-party modules are not copied; they are deleted.
- `auth/` — bootstrap, provider, login actions. Web bootstrap keeps the `tma` and `browser` paths. Desktop bootstrap has no initData wait; a missing token means logged out and the existing login screen with `TelegramLoginWidget`.
- `storage/` — token, auth flag, and the session caches today under `frontend/src/lib/*Storage.ts` and `filmonySession.ts`.
- `watch.ts` — `watch(filmId: number): void`, body is `alert("Просмотр пока не реализован")`.

A screen that currently calls `onWatchCtaClick` or links to `/films/:id/watch` calls `watch(filmId)` instead. The route and `FilmWatchPage` are removed.

Watchlist, card create/edit, and the film-detail rating CTA stay. The rate sheet that exists only because the player is closing is removed with the player. `filmRateCardPath` used by film detail stays in `app/`.

## 5. Flows

**Web start.** `infra/web/auth` reads the bearer token from web storage, probes `/api/me`, and otherwise follows today's bootstrap: cookie probe, then Mini App initData and `authTelegram` when the host is Telegram. The login page still posts `authTelegramWidget`.

**Windows start.** The same login page posts `authTelegramWidget`. `infra/desktop/auth` reads and writes the token only via `invoke`. There is no Mini App initData and no browser cookie resume. If the Rust store cannot return a token, the user is unauthenticated.

**API call.** A screen calls `@infra/api/...`. That tree's `client.ts` attaches `Authorization` from its storage and `fetch`es the API. HTTP errors are parsed in that `client.ts` and returned in the same shape screens already handle. Screens do not branch on web versus Windows.

**Watch.** The screen calls `@infra/watch`. Both implementations call `alert("Просмотр пока не реализован")` and return. They do not call a playback endpoint.

**Storage failure on desktop.** Auth treats it as logged out and shows the login screen.

## 6. Deletions

Remove the code. Do not keep it behind a flag. Do not move it into a live product path.

Client:

- `FilmWatchPage` and the `/films/:id/watch` route
- `components/watchparty/**`
- watch-party hooks and their tests
- `filmPlaybackApi`, `watchPartyApi`, `watchPartyWatchingApi`, `watchPartyTypes`
- `openFilmWatchInBrowser` and its test
- player-only pieces such as `PlaybackUnavailableState` and the leave-rate sheet on the watch page

Backend:

- pleer playback client, `resolve_film_playback`, playback routes, and their tests
- watch-party services, DAO, broker, tasks, routes, models, and tests
- a new Alembic migration that drops watch-party tables. Do not edit old migration files.

Docs and feature records deleted because they describe removed behavior:

- `docs/features/film-hls-playback.md`
- `docs/features/film-pleer-playback.md`
- `docs/features/film-watch-party.md`
- `docs/features/watch-party-stale-ttl-404.md`
- `docs/features/tma-watch-open-browser.md`
- `docs/superpowers/specs/2026-08-10-film-hls-playback-design.md`
- `docs/superpowers/specs/2026-08-10-film-radarr-torrent-stack-design.md`
- `docs/superpowers/specs/2026-08-11-film-watch-party-design.md`
- `docs/superpowers/plans/2026-08-10-film-hls-playback.md`
- `.cursor/features/film-hls-playback/`
- `.cursor/features/film-pleer-playback/`
- `.cursor/features/film-radarr-playback/`
- `.cursor/features/film-watch-party/`
- `.cursor/features/watch-party-stale-ttl-404/`
- `.cursor/features/tma-watch-open-browser/`
- `.cursor/features/watch-leave-rate-create-flow/` because that flow lived on the deleted watch page. The film-detail rating CTA stays in code without this feature file.

`.cursor/HOT.md` drops those slugs and lists `windows-client` as in progress when implementation starts. `desktop-torrent-playback` is planned, not in progress.

Watchlist APIs, models, and UI stay.

## 7. Follow-up note

`.cursor/features/desktop-torrent-playback/feature.md` is the only description of future playback: a torrent engine and mpv inside the Windows process, still behind `infra/desktop/watch.ts`. The website alert remains. This feature does not implement that.

## 8. Tests

- Existing vitest tests move with `app/` and `infra/`. Imports point at `@infra`. UI tests stub `@infra` and do not boot Tauri.
- Web storage tests read and write the bearer token and send it on a request.
- Desktop storage tests do the same through a mocked `invoke`.
- Both `watch()` tests expect `alert` and no route change.
- Delete playback, watch-party, and `openFilmWatchInBrowser` tests on the client and the backend.
- `npm run lint`, `npm test`, and `npm run build:web` pass in `client/`.
- `npm run lint:rust` passes. Full NSIS packaging is not required on macOS; `cargo check` is.
- `make backend-test` passes after the deletions.

## 9. Done

One `client/` runs as the site and as a Windows window. Telegram login works on both. «Смотреть» is only an alert. Playback and watch party are gone from the client, the API, and the docs listed above. The torrent-playback feature file exists and stays planned.

## 10. Non-goals

- Torrentio, magnet links, mpv, WebTorrent, Radarr, qBittorrent, Jellyfin
- macOS, Linux, Android, iOS
- A second copy of screens
- Proxying API calls through Rust
- Changing watchlist behavior
