# HOT — Cursor session memory
Updated: 2026-12-29T222623Z

Read this file first. Do **not** glob `.cursor/active/` or `.cursor/memory/logs/`. Do **not** read `.cursor/archive/**` unless the user asks for history.

Deep-read `.cursor/active/{slug}/` only for slugs below or when the user names a slug (restore from `.cursor/archive/active/{slug}/` if promoted from [BACKLOG.md](BACKLOG.md)).

## in_progress (max 2)
1. `remove-watch-parties-playback` — drop watch parties / in-app playback (Go Phase B)
   - `.cursor/features/remove-watch-parties-playback/feature.md`
   - `.cursor/active/remove-watch-parties-playback/`
   - `docs/features/remove-watch-parties-playback.md`
2. `profile-projector-fix` — own `/profile` projector layout matches the prototype
   - `.cursor/features/profile-projector-fix/feature.md`
   - `.cursor/active/profile-projector-fix/`
   - `docs/features/profile-projector.md`

## recent_completed (exactly 3)
1. `profile-duel` — closed 2026-12-29T222623Z
   - `docs/features/profile-duel.md`
   - Artifacts: `.cursor/archive/active/profile-duel/`
2. `profile-projector` — closed 2026-12-29T110000Z
   - `docs/features/profile-projector.md`
   - Artifacts: `.cursor/active/profile-projector/`
3. `monthly-recap-upgrade` — closed 2026-12-29T085500Z
   - `docs/features/monthly-recap-upgrade.md`
   - Artifacts: `.cursor/active/monthly-recap-upgrade/`

## On closeout
- Move slug from `in_progress` → top of `recent_completed` (by UTC closeout time, keep 3).
- Evicted `recent_completed` slug: move `.cursor/active/{slug}/` → `.cursor/archive/active/{slug}/` (or run `.cursor/scripts/archive-active-slug.sh {slug}`).
- One closeout fragment in `.cursor/memory/logs/`; trim `action-log.md` index to ≤25 links.
