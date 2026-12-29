# HOT — Cursor session memory
Updated: 2026-12-29T030305Z

Read this file first. Do **not** glob `.cursor/active/` or `.cursor/memory/logs/`. Do **not** read `.cursor/archive/**` unless the user asks for history.

Deep-read `.cursor/active/{slug}/` only for slugs below or when the user names a slug (restore from `.cursor/archive/active/{slug}/` if promoted from [BACKLOG.md](BACKLOG.md)).

## in_progress (max 2)
1. `profile-duel` — Profile 2.0 Phase 6: opt-in taste duel, Jaccard match on public profile
   - `.cursor/features/profile-duel/feature.md`
   - `.cursor/active/profile-duel/`
2. `remove-watch-parties-playback` — drop watch parties / in-app playback (Go Phase B)
   - `.cursor/features/remove-watch-parties-playback/feature.md`
   - `.cursor/active/remove-watch-parties-playback/`
   - `docs/features/remove-watch-parties-playback.md`

## recent_completed (exactly 3)
1. `profile-transitions` — closed 2026-12-29T030305Z
   - `docs/features/profile-transitions.md`
   - Artifacts: `.cursor/active/profile-transitions/`
2. `profile-credits-library` — closed 2026-12-29T025614Z
   - `docs/features/profile-credits-library.md`
   - Artifacts: `.cursor/active/profile-credits-library/`
3. `profile-favorites-activity` — closed 2026-12-29T024829Z
   - `docs/features/profile-favorites-activity.md`
   - Artifacts: `.cursor/active/profile-favorites-activity/`

## On closeout
- Move slug from `in_progress` → top of `recent_completed` (by UTC closeout time, keep 3).
- Evicted `recent_completed` slug: move `.cursor/active/{slug}/` → `.cursor/archive/active/{slug}/` (or run `.cursor/scripts/archive-active-slug.sh {slug}`).
- One closeout fragment in `.cursor/memory/logs/`; trim `action-log.md` index to ≤25 links.
