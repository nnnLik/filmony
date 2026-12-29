# HOT — Cursor session memory
Updated: 2026-12-29T020100Z

Read this file first. Do **not** glob `.cursor/active/` or `.cursor/memory/logs/`. Do **not** read `.cursor/archive/**` unless the user asks for history.

Deep-read `.cursor/active/{slug}/` only for slugs below or when the user names a slug (restore from `.cursor/archive/active/{slug}/` if promoted from [BACKLOG.md](BACKLOG.md)).

## in_progress (max 2)
1. `profile-heatmap-stats-regroup` — heatmap on profile; stats sub-tabs Обзор / Вкус / Сообщество
   - `.cursor/features/profile-heatmap-stats-regroup/feature.md`
   - `.cursor/active/profile-heatmap-stats-regroup/`
2. `remove-watch-parties-playback` — drop watch parties / in-app playback (Go Phase B)
   - `.cursor/features/remove-watch-parties-playback/feature.md`
   - `.cursor/active/remove-watch-parties-playback/`
   - `docs/features/remove-watch-parties-playback.md`

## recent_completed (exactly 3)
1. `collection-developing-room` — closed 2026-12-29T020100Z
   - `docs/features/collection-developing-room.md`
   - Artifacts: `.cursor/active/collection-developing-room/`
2. `monthly-recap-deck` — closed 2026-12-29T014100Z
   - `docs/features/monthly-recap-deck.md`
   - `docs/features/monthly-recap.md`
   - Artifacts: `.cursor/active/monthly-recap-deck/`
3. `collections-directors-tab` — closed 2026-12-21T010000Z
   - `docs/features/collections-directors-tab.md` (if present)
   - Artifacts: `.cursor/active/collections-directors-tab/`

## On closeout
- Move slug from `in_progress` → top of `recent_completed` (by UTC closeout time, keep 3).
- Evicted `recent_completed` slug: move `.cursor/active/{slug}/` → `.cursor/archive/active/{slug}/` (or run `.cursor/scripts/archive-active-slug.sh {slug}`).
- One closeout fragment in `.cursor/memory/logs/`; trim `action-log.md` index to ≤25 links.
