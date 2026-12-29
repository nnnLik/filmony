# Result: Profile Taste Print (Profile 2.0 Phase 2)

## Status
Implemented on branch `profile-2`. Feature stays `in_progress` until PR merge.

## What shipped
- `generate.ts`: FNV-1a hash of the seed, then mulberry32. Same seed, `watchCount`, genre rows, and palette produce the same print.
- Seed is `profile.id`. `watchCount` is `MyProfile.cards_count`. Genre rows come from `UserMovieCardStats.genre_distribution` (`{ genre, count }`). Incoming keys are used as-is; tests may use «драма» and «комедия». No new genre catalog.
- Palette from `useProfilePalette(favoriteStripItems)`.
- Own `ProfilePage` shows `TastePrint` under `ProfilePassport`. Empty or missing `genre_distribution` is a sparse print. The print does not use film posters.
- `exportPng` produces a 1080×1920 PNG. Share and download use that export.
- `PublicProfilePage` unchanged. Backend N/A.

## Verification
- `cd apps/frontend && npm run lint && npm run build && npm run test`: lint 0 errors, build exit 0, tests 231/231.
- Backend tests N/A.
- Export timing was not measured. Own-profile screenshots were not taken (login required; Vite may be down).

## Out of scope (unchanged)
Favorites coverflow, filmstrip, credits screen, library merge, view transitions, recap tile, taste duel, public-profile redesign, backend genre catalog or taste-print API.
