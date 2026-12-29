# Result: Profile Duel (Profile 2.0 Phase 6)

## Status
Implemented on branch `profile-2`. Feature stays `in_progress` until PR merge.

## What shipped
- Per-user table `user_taste_duel` (default off; missing row is off). `GET`/`PATCH /api/me/taste-duel` return `{ enabled }` for any signed-in user. Not developer-allowlist gated.
- `ProfileEditPage` toggle «Разрешить сравнение вкусов» reads and writes that setting.
- `GET /api/profile/duel/{targetUserID}` (`RequireUser`) compares the viewer with the target. **Target** must have opted in. Target off returns **403** `{ code: "taste_duel_disabled" }` with no match fields. Self is 400. Unknown target is 404. Unauthenticated is 401.
- Success payload: `match_percent` (rounded title-key Jaccard), `shared_films_count`, `controversial_film` (or `null`), `my_palette`, `their_palette`. No `items` / `cards` / `films` lists. Existing `social.taste_peers` is unchanged.
- `PublicProfilePage` shows «Сравнить» for another user and opens `/profile/duel/:userId`. Own profile has no duel button. Duel page shows percent, shared films, overlapping palettes, controversial film, and a local PNG share. 403 shows that the target closed comparison.
- Share links with expiry, invite tokens, and unauthenticated duel URLs were not implemented.

## Verification
- `cd apps/frontend && npm run lint && npm run build && npm run test`: lint 0 errors, build exit 0, tests 237/237.
- Backend unit 80; integration 118. Full `make backend-test` passed after an isolated retry.
- Unit: Jaccard percent rounding and empty overlap. Integration: default off, PATCH enable, 401, 403 when target off, self 400, missing 404, seeded 33% match, controversial film, palettes, no list fields.
- Dedicated frontend toggle / duel-page / Compare-button tests were not added.
- Manual two-account percent check was not done.

## Out of scope (unchanged)
Share links with expiry, viewer-setting gating, duel button on own `ProfilePage` / feed / comments / stats peers, `TastePeers` ranking and `score_v2` weights, film lists in the duel payload, developer-allowlist gating, taste-print / View Transitions / recap / credits / library-chip redesign.
