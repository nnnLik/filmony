# Implementation Plan

## Feature
- Slug: `profile-credits-library`
- Source spec: `.cursor/features/profile-credits-library/feature.md`

## Goal
- Desired outcome: Phase 4 of Profile 2.0 — own profile «Титры» opens `/profile/credits` with stats statements from existing `UserMovieCardStats`, and the movies library uses chips for rated / «Позже» plus existing sort options. Backend unchanged. Stats sub-tabs stay Обзор / Вкус / Сообщество.

## Assumptions
- Frontend only; backend N/A. Reuse `useUserMovieCardStatsQuery` / `UserMovieCardStats`. Do not add a credits API or new stats fields.
- `insights`: `activity_total_180d`, `top_director_name`/`count`, `top_actor_name`/`count`, `top_franchise_label`/`count`. Hide a block when the source is missing.
- `rating_contrast`: `avg_delta_kinopoisk`, `avg_delta_imdb`, `agreement_percent`, `contrarian_count`. Docs: `avg_delta = user_rating − external_rating`. Contrarian caption «оценок с разрывом ≥4».
- «Ты против толпы» cannot come from stats: only `biggest_gap` exists (one film, aggregator gap). Use loaded rated cards’ optional `community_avg_rating`. If missing, hide the block. Do not invent averages.
- Profile rated-cards query currently runs only on movies/rated. Credits page loads rated cards itself when needed.
- Sort keys already exist: `PROFILE_RATED_CARDS_SORT_OPTIONS` `recent` / `rating_desc` / `rating_asc`.
- Watchlist add is «+ Добавить» in `ProfileWatchlistPanel`. Keep it on own profile.
- Movies chrome today: `ProfileMoviesSegmentToggle` Оценённые / Позже; URL `movies=watchlist`. Shared with `PublicProfilePage`.
- Stats sub-tabs today: Обзор / Вкус / Сообщество. Keep them and existing blocks.
- Passport «Титры» currently `setMainTab('stats')`. `PageHeader` has no back button; use a «Профиль» link.
- Route `/profile/credits`: `RequireAuth`, lazy like `ProfileEditPage`.
- No new deps, no `eslint-disable`. Russian strings. Status remains `in_progress` until closeout.

## Step-by-Step Plan
1. Add `useCountUp` (rAF, 600ms, `--filmony-ease` or cubic ease-out, reduced motion returns target) and a unit test.
2. Add `ProfileCreditsPage`: load profile + stats (+ rated cards for crowd block), vertical `ProfileSurface` statements, hide missing blocks, IntersectionObserver + count-up, reduced motion, title «Титры», back «Профиль».
3. Register lazy `RequireAuth` route `profile/credits` like `profile/edit`. Point passport `onOpenCredits` to `navigate('/profile/credits')`.
4. Library merge: chips for Оценённые / Позже keeping `movies=watchlist`; rated sort chips from existing `PROFILE_RATED_CARDS_SORT_OPTIONS`; keep watchlist «+ Добавить», coverflow, filters, drills. Shared toggle change applies on public profile without adding watchlist create.
5. Leave stats sub-tabs Обзор / Вкус / Сообщество and existing analytics blocks. Credits does not replace the Statistics tab.
6. Tests: count-up, credits hide rules, library chips/sort. Run frontend lint, build, and test.

## Files Expected To Change
- `apps/frontend/src/hooks/useCountUp.ts` (new) and `apps/frontend/src/hooks/__tests__/useCountUp.test.ts`
- `apps/frontend/src/pages/ProfileCreditsPage.tsx` (new)
- `apps/frontend/src/routes.tsx` (`profile/credits`, lazy, `RequireAuth`)
- `apps/frontend/src/pages/ProfilePage.tsx` («Титры» → `/profile/credits`; library chips)
- `apps/frontend/src/components/profile/ProfileMoviesSegmentToggle.tsx` (chips) and/or a new library chip control
- `apps/frontend/src/pages/PublicProfilePage.tsx` (shared segment/chips only)
- Rated sort chip wiring on the rated library (`ProfileRatedCardsFilters` / related)
- Credits / library tests as needed
- `.cursor/features/profile-credits-library/feature.md`, `.cursor/features/profile-credits-library/plan.md`, `.cursor/active/profile-credits-library/plan.md`, `.cursor/active/profile-credits-library/progress.md`

## Verification Plan
- Commands to run: `cd apps/frontend && npm run lint && npm run build && npm run test`
- Manual checks: «Титры» opens `/profile/credits`; missing stats hide blocks; crowd block hidden without `community_avg_rating`; reduced motion skips animation; library chips switch rated/watchlist and keep URL; sort chips match existing options; «+ Добавить» remains; stats tabs still Обзор / Вкус / Сообщество.
- **Backend tests:** N/A — frontend-only phase. No `make backend-test` required. Do not change backend.

## Risks And Mitigations
- Risk: Building «Ты против толпы» from `biggest_gap` or inventing Filmony averages.
  - Mitigation: Stats has only aggregator `biggest_gap`. Use loaded cards’ `community_avg_rating`; hide the block if absent.
- Risk: Credits page has no rated cards because profile query is gated on movies/rated.
  - Mitigation: Load rated cards on the credits page when computing the crowd block.
- Risk: Inventing new sort keys or stats tabs.
  - Mitigation: Reuse `PROFILE_RATED_CARDS_SORT_OPTIONS`. Keep Обзор / Вкус / Сообщество.
- Risk: Dropping watchlist add or the `movies=watchlist` URL param.
  - Mitigation: Keep `ProfileWatchlistPanel` `showAdd` and `useProfileMoviesSegmentFromUrl`.
- Risk: Treating library chip rewrite as own-profile only.
  - Mitigation: `ProfileMoviesSegmentToggle` is shared with `PublicProfilePage`; public gets chips, not «+ Добавить».
- Risk: Replacing the Statistics tab with credits.
  - Mitigation: Credits is `/profile/credits`. Stats tab stays.
