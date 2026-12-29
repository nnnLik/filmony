# Progress Log

## Feature
- Slug: `profile-credits-library`
- Status: in_progress

## Action Entries
### 2026-12-29 05:48
- Action type: plan
- Summary: Kickoff for Profile 2.0 Phase 4 (`profile-credits-library`). Spec and plans written: own-profile credits screen at `/profile/credits` from existing `UserMovieCardStats`, library chips for rated / «Позже» with existing sort options. Frontend only; backend N/A. Phase 3 (`profile-favorites-activity`) closed in HOT `recent_completed`.
- Files:
  - `.cursor/features/profile-credits-library/feature.md`
  - `.cursor/features/profile-credits-library/plan.md`
  - `.cursor/active/profile-credits-library/plan.md`
  - `.cursor/active/profile-credits-library/progress.md`
  - `.cursor/HOT.md`
- Verification:
  - Lifecycle docs created; application source not edited.
- Notes:
  - Scope: `useCountUp`, `ProfileCreditsPage`, route `/profile/credits` (`RequireAuth`, lazy like `ProfileEditPage`), passport «Титры» → `/profile/credits`, library chips. Stats tabs stay Обзор / Вкус / Сообщество. No view transitions, recap tile, or taste duel.
  - Inventory: stats via `useUserMovieCardStatsQuery` / `UserMovieCardStats`. Insights: `activity_total_180d`, `top_director_name`/`count`, `top_actor_name`/`count`, `top_franchise_label`/`count`. `rating_contrast`: `avg_delta_*` = `user_rating − external_rating`; contrarian caption «оценок с разрывом ≥4». «Ты против толпы» uses loaded rated cards’ optional `community_avg_rating`; stats only has aggregator `biggest_gap`. Hide crowd block if `community_avg_rating` is missing. Sort: `PROFILE_RATED_CARDS_SORT_OPTIONS` `recent` / `rating_desc` / `rating_asc`. Watchlist add: «+ Добавить» in `ProfileWatchlistPanel`.
  - HOT: `profile-favorites-activity` moved to top of `recent_completed`; `profile-foundation` evicted and archived via `.cursor/scripts/archive-active-slug.sh`. `in_progress`: `profile-credits-library` + `remove-watch-parties-playback`.

### 2026-12-29 05:54
- Action type: docs
- Summary: Phase 4 implementation documented. Own «Титры» opens `/profile/credits` with stats statements, metric strip, polarity, top/worst, community, similar profiles, and achievements. Crowd block ranks loaded rated cards by `|rating − community_avg_rating|` and is hidden when none have that field. Own library uses chips «Все» / «Оценённые» / «Позже»; main tabs sit at the bottom; own Statistics tab is `tasteOnly`. Backend unchanged. Application source not edited in this step.
- Files:
  - `docs/features/profile-credits-library.md`
  - `.cursor/active/profile-credits-library/progress.md`
  - `.cursor/active/profile-credits-library/result.md`
- Verification:
  - Lint 0 errors, build exit 0, tests 237/237. Backend tests N/A.
  - Visual layout and reduced-motion behavior not manually checked.
- Notes:
  - Feature remains `in_progress` until PR merge. Public profile still uses `ProfileMoviesSegmentToggle` and full stats sub-tabs. Credits crowd block does not use `biggest_gap`. Sort keys stay `recent` / `rating_desc` / `rating_asc`. Own watchlist still shows «+ Добавить».
