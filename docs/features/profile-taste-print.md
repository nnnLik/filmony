# Profile taste print

Phase 2 of Profile 2.0: own-profile page shows a deterministic taste print under the passport. FNV-1a + mulberry32 from seed, watch count, genre counts, and favorite-film palette; 1080×1920 PNG export with share and download. Frontend only.

## User-facing behavior
- Own `ProfilePage` shows a `TastePrint` block under `ProfilePassport`. Colors follow the favorite-film palette.
- The print is generated from `profile.id`, `cards_count`, and `stats.genre_distribution`. Same inputs produce the same print. Missing or empty `genre_distribution` is a sparse print, not an error.
- Genre labels stay the strings the API returned. Known names in tests include «драма» and «комедия».
- The print does not use film posters.
- Share and download export a 1080×1920 PNG.
- `PublicProfilePage` is unchanged in this phase.

## Technical notes
- `generate.ts` hashes the seed with FNV-1a, then draws with mulberry32. Input: seed (`profile.id`), `watchCount` (`MyProfile.cards_count`), genre rows from `UserMovieCardStats.genre_distribution` (`{ genre, count }`), and palette colors from `useProfilePalette(favoriteStripItems)`. Incoming `genre` keys are used as-is; no new genre catalog.
- Stats come from existing `useUserMovieCardStatsQuery` / `GET /api/users/:id/stats`.
- `TastePrint` is rendered on own `ProfilePage` under `ProfilePassport`. Palette is the same `useProfilePalette` used by the passport (`primary` / `accent` / `muted`).
- `exportPng` draws the print to canvas and produces a 1080×1920 PNG. Share and download use that blob. Recap slide layout was not copied.
- `PublicProfilePage` and `ProfilePassport` are unchanged in this phase. No backend taste-print API.

## Tests
Frontend lint exit 0, production build exit 0, Vitest 231/231. Generator determinism, incoming genre keys «драма» / «комедия», `TastePrint` render, and export size 1080×1920 are covered where the suite allows. Backend tests N/A. Export timing was not measured. Own-profile screenshots were not taken: login required, and Vite may be down.

Feature remains `in_progress` until PR merge. Phase 2 is implemented on branch `profile-2`.
