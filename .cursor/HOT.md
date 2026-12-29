# HOT — Cursor session memory
Updated: 2026-12-29T110000Z

Read this file first. Do **not** glob `.cursor/active/` or `.cursor/memory/logs/`. Do **not** read `.cursor/archive/**` unless the user asks for history.

Deep-read `.cursor/active/{slug}/` only for slugs below or when the user names a slug (restore from `.cursor/archive/active/{slug}/` if promoted from [BACKLOG.md](BACKLOG.md)).

## in_progress (max 2)
1. `profile-duel` — Profile 2.0 Phase 6: opt-in taste duel, Jaccard match on public profile
   - `.cursor/features/profile-duel/feature.md`
   - `.cursor/active/profile-duel/`

## recent_completed (exactly 3)
1. `profile-projector` — closed 2026-12-29T110000Z
   - `docs/features/profile-projector.md`
   - Artifacts: `.cursor/active/profile-projector/`
2. `monthly-recap-upgrade` — closed 2026-12-29T085500Z
   - `docs/features/monthly-recap-upgrade.md`
   - Artifacts: `.cursor/active/monthly-recap-upgrade/`
3. `profile-transitions` — closed 2026-12-29T030305Z
   - `docs/features/profile-transitions.md`
   - Artifacts: `.cursor/active/profile-transitions/`

## On closeout
- Move slug from `in_progress` → top of `recent_completed` (by UTC closeout time, keep 3).
- Evicted `recent_completed` slug: move `.cursor/active/{slug}/` → `.cursor/archive/active/{slug}/` (or run `.cursor/scripts/archive-active-slug.sh {slug}`).
- One closeout fragment in `.cursor/memory/logs/`; trim `action-log.md` index to ≤25 links.
