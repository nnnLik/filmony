# Feature Request: Desktop torrent playback

## Metadata
- Feature slug: `desktop-torrent-playback`
- Title: Play a film in the Windows client after the client migration
- Status: planned
- Author: cursor-agent
- Created at: 2026-11-27T224500Z
- Priority: medium
- Target area: frontend

## Problem
- After `windows-client`, «Смотреть» only shows an alert. The old in-app player is gone on purpose.
- Playback has to run on the viewer's PC, not on the Filmony server.

## Scope
- In scope (later, not in `windows-client`):
  - Replace the desktop `watch` alert with a local torrent engine and an mpv player inside the Tauri process.
  - The site keeps the alert until a web playback path exists. This feature does not add one.
- Out of scope:
  - Any work inside `windows-client` beyond the alert and this note.
  - Server-side Radarr, qBittorrent, Jellyfin, or proxying video bytes.
  - WebTorrent in the browser.

## Functional Requirements
- [ ] Desktop «Смотреть» starts playback on that machine.
- [ ] Web «Смотреть» still shows the not-implemented alert.
- [ ] Filmony servers do not download or relay the film.

## Acceptance Criteria
- [ ] A Windows build plays a chosen film without sending the video through the API host.
- [ ] The website build does not gain a player in this feature.

## Constraints
- Technical constraints: depends on `windows-client` landing first. Engine and player live in `src-tauri`, behind `infra/desktop`.
- Product/design constraints: one UI; only the desktop watch implementation changes.

## References
- Related files/modules: `docs/superpowers/specs/2026-11-28-windows-client-design.md`
