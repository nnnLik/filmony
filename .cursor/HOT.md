# HOT — Cursor session memory
Updated: 2026-12-11T120500Z

Agents: read this file first. Do not glob/read `.cursor/archive/**`. Deep-read `active/`, `memory/logs/`, or `plans/` only for slugs listed below (or named by the user).

## in_progress
1. `colon-shortcode-markup` — readable `:shortcode:` emoji syntax and `||spoiler||` in comments, feed posts, and watch notes
   - Feature: `.cursor/features/colon-shortcode-markup/feature.md`
   - Active: `.cursor/active/colon-shortcode-markup/`
2. `profile-heatmap-stats-regroup` — move heatmap to profile; regroup stats sub-tabs (Обзор / Вкус / Сообщество) without losing analytics blocks
   - Feature: `.cursor/features/profile-heatmap-stats-regroup/feature.md`
   - Active: `.cursor/active/profile-heatmap-stats-regroup/`
3. `film-radarr-playback` — rework playback via Prowlarr + Radarr + qBittorrent + Jellyfin (RU 4K prod stack)
   - Feature: `.cursor/features/film-radarr-playback/feature.md`
   - Active: `.cursor/active/film-radarr-playback/`
   - Spec: `docs/superpowers/specs/2026-08-10-film-radarr-torrent-stack-design.md`
4. `collections-core` — curated film collections with rated-only progress tracking
   - Feature: `.cursor/features/collections-core/feature.md`
   - Active: `.cursor/active/collections-core/`
5. `film-award-badges` — Oscar nominee/winner badges on films (independent of collections)
   - Feature: `.cursor/features/film-award-badges/feature.md`
   - Active: `.cursor/active/film-award-badges/`
6. `achievements-rarity-profile-pins` — sticky collection achievements, rarity stats, profile pins
   - Feature: `.cursor/features/achievements-rarity-profile-pins/feature.md`
   - Active: `.cursor/active/achievements-rarity-profile-pins/`
7. `feed-created-sort` — sort feed and profile by completed_at (rated-card creation), not updated_at
   - Feature: `.cursor/features/feed-created-sort/feature.md`
   - Active: `.cursor/active/feed-created-sort/`
8. `watch-leave-rate-create-flow` — after watch, Rate goes to create unless a rated card already exists; planned later cards use fromCard+intent=rate
   - Feature: `.cursor/features/watch-leave-rate-create-flow/feature.md`
   - Active: `.cursor/active/watch-leave-rate-create-flow/`
9. `achievements-v2-unified` — one achievement system: ~12–15 tiered families (milestones/marathons/collections), persisted unlocks, unlock toast + Telegram DM, progress on locked, rarity for all, pins for any kind, rarest achievement, share to feed, compare with friend; absorbs passport stamps + marathons
   - Feature: `.cursor/features/achievements-v2-unified/feature.md`
   - Supersedes/extends: `achievements-rarity-profile-pins`; absorbs `profile-gamification-stamps`

## recent_completed
1. `year-recap-personal-audio-ux` — closed 2026-12-11T120500Z
   - Feature: `.cursor/features/year-recap-personal-audio-ux/feature.md`
   - Active: `.cursor/active/year-recap-personal-audio-ux/`
   - Docs: `docs/features/year-recap.md`
2. `year-recap-visual-polish` — closed 2026-12-10T131500Z
   - Feature: `.cursor/features/year-recap/feature.md`
   - Active: `.cursor/active/year-recap-visual-polish/`
   - Docs: `docs/features/year-recap.md`
3. `profile-custom-avatar` — closed 2026-11-27T214500Z
   - Feature: `.cursor/features/profile-custom-avatar/feature.md`
   - Active: `.cursor/active/profile-custom-avatar/`
   - Docs: `docs/features/profile-custom-avatar.md`

## evicted (queue for archive)
- `profile-rating-contrast-stats` — evicted from recent_completed top-3 on 2026-12-11T120500Z (was #3)
- `film-catalog-metadata-ui` — evicted from recent_completed top-3 on 2026-12-10T131500Z (was #3)
- `tma-watch-open-browser` — evicted from recent_completed top-3 on 2026-11-27T214500Z (was #3)
- `backend-healthcheck` — evicted from recent_completed top-3 on 2026-08-15T010600Z (was #2)
- `film-watch-party` — evicted from recent_completed top-3 on 2026-08-15T010600Z (was #3)
- `film-pleer-playback` — evicted from recent_completed top-3 on 2026-08-14T221500Z (was #3)
- `profile-header-text-metrics` — evicted from recent_completed top-3 on 2026-08-11T023500Z (was #3)
- `profile-stats-people-restructure` — evicted from recent_completed top-3 on 2026-08-11T014500Z (was #3)
- `search-catalog-redesign` — evicted from recent_completed top-3 on 2026-08-10T235000Z (was #3)
- `profile-directors-top20` — evicted from recent_completed top-3 on 2026-08-10T233500Z (was #3)
- `profile-actors-top20` — evicted from recent_completed top-3 on 2026-08-10T224800Z (was #3)
- `standalone-web-telegram-login` — evicted from recent_completed top-3 on 2026-08-10T173000Z (was #3)
- `film-cast-store-all` — evicted from recent_completed top-3 on 2026-08-10T180000Z (was #3)
- `personal-digest-redesign` — evicted from recent_completed top-3 on 2026-08-10T134500Z (was #3)
- `actor-cast-profile-stats` — evicted from recent_completed top-3 on 2026-08-10T120000Z (was #3)
- `profile-streak-stats-legend-ux` — evicted from recent_completed top-3 on 2026-08-10T120000Z (was #3)
- `backend-test-unit-integration-split` — evicted from recent_completed top-3 on 2026-08-08T001000Z (was #3)
- `frontend-refactor-ux-polish` — evicted from recent_completed top-3 on 2026-08-07T232200Z (was #3)
- `feed-post-delete-menu` — evicted from recent_completed top-3 on 2026-08-07T212500Z (was #3)
- `profile-stats-director-franchise` — evicted from recent_completed top-3 on 2026-08-04T123000Z (was #3)
- `cursor-memory-hot-archive` — evicted from recent_completed top-3 on 2026-08-04T170000Z (was #3)
- `tmdb-film-integration` — evicted from recent_completed top-3 on 2026-08-04T111000Z (was #3)
