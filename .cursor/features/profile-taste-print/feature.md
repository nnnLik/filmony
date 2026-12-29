# Profile Taste Print (Profile 2.0 Phase 2)

## Metadata

- Feature slug: `profile-taste-print`
- Status: **in_progress**
- Target area: frontend (Mini App) only; backend N/A
- Branch worktree: `profile-2`
- Depends on: `profile-passport` (own-profile `ProfilePassport`, `useProfilePalette` on favorite films)

## Scope

Phase 2 of **Profile 2.0**. Add a deterministic taste print under the own-profile passport: a seeded visual generated from the user's genre counts, watch count, and profile palette, plus a 1080×1920 PNG export.

Inventory (current tree, do not invent):

- Own `ProfilePage` renders `ProfilePassport` with `favoriteStripItems`. Recap banner still sits under the passport.
- `UserMovieCardStats.genre_distribution` is optional `GenreDistributionItem[]` with `{ genre: string, count: number }`. Stats come from existing `useUserMovieCardStatsQuery` / `GET /api/users/:id/stats`. `ProfileStatsPanel` already reads `stats?.genre_distribution ?? []`.
- Stored genre strings in tests include «драма» and «комедия». Do **not** invent a new genre catalog. The generator uses incoming `genre` keys as-is.
- `MyProfile` has `id` and `cards_count`. Use `profile.id` as seed and `profile.cards_count` as `watchCount`.
- Palette: `useProfilePalette(favoriteStripItems)` already used by `ProfilePassport` (`primary` / `accent` / `muted`).
- No `tasteprint` / FNV / mulberry32 code exists yet.
- Canvas PNG helpers exist (`monthlyRecapShare` 1080×1350, `collectionTicketImage` 1080). Taste-print export size is **1080×1920**. Reuse the canvas/`toBlob` approach; do not copy recap slide layout.

### In scope

- **`generate.ts`:** New `apps/frontend/src/lib/tasteprint/generate.ts` (or equivalent colocated module). Deterministic hash **FNV-1a** of the seed, then **mulberry32** PRNG. Input: seed (`profile.id`), `watchCount` (`MyProfile.cards_count`), genre rows from `UserMovieCardStats.genre_distribution` (`{ genre, count }`), and palette colors from `useProfilePalette`. Same inputs → same output. Genre keys stay the strings the API returned.
- **`TastePrint` block:** New profile component rendered on own `ProfilePage` **under** `ProfilePassport`. Colors follow the favorite-film palette. Empty / missing `genre_distribution` is a valid empty or sparse print, not a crash.
- **`exportPng`:** Export the print as PNG **1080×1920**.
- **Own profile only:** `PublicProfilePage` is unchanged in this phase.
- **Tests:** Generator determinism (same seed + same incoming genre keys → same print); keys «драма» / «комедия» stay as given; `TastePrint` render; export size 1080×1920 where jsdom/canvas allows. Frontend lint/build/test. Backend tests N/A.

## Out of scope (Phase 2)

- Favorites coverflow, filmstrip, credits screen, library merge, view transitions, recap tile, taste duel.
- Backend genre catalog, MovieCard schema, new stats fields, or a taste-print API.
- Redesigning `PublicProfilePage` or `ProfilePassport`.
- Inventing English/Russian genre maps or a closed genre list.
- Pepe, monthly/year recap decks, feed, collections.

## Acceptance criteria

- [ ] `generate.ts` hashes seed with FNV-1a and draws with mulberry32; same seed, `watchCount`, genre rows, and palette produce the same print.
- [ ] Generator uses incoming `genre_distribution` keys (`{ genre, count }`); tests may use «драма» and «комедия»; no new genre catalog.
- [ ] `watchCount` is `MyProfile.cards_count`; seed is `profile.id`.
- [ ] Palette comes from `useProfilePalette` on favorite movies (`favoriteStripItems`).
- [ ] Own `ProfilePage` shows the `TastePrint` block under `ProfilePassport`.
- [ ] `exportPng` produces a 1080×1920 PNG.
- [ ] `PublicProfilePage` is unchanged.
- [ ] `cd apps/frontend && npm run lint && npm run build && npm run test` passes. Backend tests N/A.
