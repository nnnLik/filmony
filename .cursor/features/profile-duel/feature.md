# Profile Duel (Profile 2.0 Phase 6)

## Metadata

- Feature slug: `profile-duel`
- Status: **in_progress**
- Target area: backend (Go) + frontend (Mini App)
- Branch worktree: `profile-2`
- Depends on: `profile-transitions` (Profile 2.0 Phase 5 closed). Public profile page `/u/:userId` (`PublicProfilePage`) already exists. Existing pairwise taste match lives in `apps/backend-go/internal/profile/taste_peers.go`.

## Scope

Phase 6 of **Profile 2.0**. Add an opt-in taste duel: a signed-in viewer can compare taste with another user from that user's public profile and see a match percent. Default is off. The **target** must opt in. Share links with expiry are out of scope.

Inventory (implemented tree):

- Public profile route is `/u/:userId` (`PublicProfilePage`). Own profile is `ProfilePage`. Settings live on `ProfileEditPage` (`/profile/edit`), including `DeveloperSettingsSection`.
- Per-user boolean setting: table `user_taste_duel` (`user_id` PK, `enabled boolean DEFAULT false NOT NULL`, `updated_at`) plus `GET`/`PATCH /api/me/taste-duel`. Missing row reads as `enabled: false`. Any signed-in user may toggle. Default off. Not developer-allowlist gated.
- GET routes are registered in `apps/backend-go/internal/transport/http/api/register.go`. Writes are registered in `register_writes.go`. Native GET paths `/api/me/taste-duel` and `/api/profile/duel/{id}` are listed in `routes_manifest_test.go`.
- Existing taste match: `TastePeers` / `scorePeer` in `internal/profile/taste_peers.go`. Title key is `catalog_item_id` when present (`c:{id}`), else `film_id` (`f:{id}`). v1 `similarity_score` is Jaccard `shared / union` of those title keys. Duel match percent is `round(similarity_score * 100)` from that Jaccard, not `score_v2`.
- `GET /api/users/{user_id}/stats` still returns `social.taste_peers`. Duel is a pairwise endpoint, not a peers list.
- Duel route: `GET /api/profile/duel/{targetUserID}`. Frontend route: `/profile/duel/:userId`.
- Russian strings. No new npm deps. No `eslint-disable`.

### In scope

- **Setting table:** `user_taste_duel` patterned on `user_developer_mode`. Goose migration under `apps/backend-go/db/migrations/`. Missing row means off.
- **Setting API:** `GET`/`PATCH /api/me/taste-duel` for the current user (`{ "enabled": bool }`). GET in `register.go`; PATCH in `register_writes.go`. Any signed-in user may read and toggle. Default off.
- **Settings UI:** Toggle on `ProfileEditPage` (`/profile/edit`). Label «Разрешить сравнение вкусов». Off by default. Persist through GET/PATCH `/api/me/taste-duel`.
- **Duel API:** `GET /api/profile/duel/{targetUserID}` in `register.go`, `RequireUser`. Viewer is the current user; `{targetUserID}` is the other profile.
- **Gating:** Duel is available only when the **target** has taste duel enabled. When the target's setting is off or missing, refuse the GET with **403** `{ "code": "taste_duel_disabled" }` and no match fields. Viewer opt-in is not required to request a duel. Self-duel is 400. Unknown target is 404. Unauthenticated is 401.
- **Payload:** `match_percent`, `shared_films_count`, `controversial_film` (`title`, `poster_url`, `my_rating`, `their_rating`, `film_id`, `my_card_id`, `their_card_id`, or `null`), `my_palette`, `their_palette`. Do **not** add `items` / `cards` / `films` lists.
- **Public profile button:** «Сравнить» on `PublicProfilePage` when viewing another user (`myUserId !== profile.id`). Opens `/profile/duel/:userId`. Own `ProfilePage` has no duel button. The button does not hide based on the target's setting; the duel page shows the 403 closed state.
- **Duel page:** `/profile/duel/:userId` (`RequireAuth`) shows match percent, shared films count, palettes, and the controversial film. 403 shows that the target closed taste comparison.
- **Match percent:** Title-key Jaccard from rated non-planned cards. Display as a 0..100 percent. Empty overlap or no rated titles yields 0, not an error, unless the target user does not exist.
- **Tests:** Backend unit for Jaccard percent; integration for GET/PATCH `/api/me/taste-duel`, GET `/api/profile/duel/{targetUserID}` (auth, default off / target off 403, enabled, self, missing target, no film lists), and `routes_manifest_test.go`. `make backend-test` in Docker. `cd apps/frontend && npm run lint && npm run build && npm run test`.

## Out of scope (Phase 6)

- Share links with expiry, invite tokens, or public unauthenticated duel URLs.
- Duel button on own `ProfilePage`, feed, comments, or stats «Похожие профили».
- Changing `TastePeers` ranking, `score_v2` weights, or `GET /api/users/:id/stats` peer payload.
- Returning shared/only-mine/only-theirs film lists in the duel response.
- Developer-mode allowlist gating for the taste-duel setting.
- Gating the duel GET on the **viewer** setting.
- Taste print redesign, View Transitions, recap tile, credits, or library-chip changes.
- Global discovery of duel opponents.

## Acceptance criteria

- [x] Taste duel setting defaults off. Missing table row reads as off. `GET`/`PATCH /api/me/taste-duel` follow the `user_developer_mode` + `/api/me/developer-mode` pattern and are not developer-allowlist gated.
- [x] `ProfileEditPage` shows a Russian toggle that reads and writes the setting.
- [x] `GET /api/profile/duel/{targetUserID}` is registered in `register.go` and listed in `routes_manifest_test.go`. Unauthenticated requests fail. **Target** setting off refuses the call with 403 `taste_duel_disabled` and no match fields. Self target is 400. Unknown target is 404.
- [x] Match percent is existing Jaccard `similarity_score` (shared/union of rated title keys). Response is `match_percent`, `shared_films_count`, `controversial_film`, `my_palette`, `their_palette`. No film lists.
- [x] `PublicProfilePage` shows «Сравнить» when viewing another user and opens `/profile/duel/:userId`. Own profile has no duel button. No share-with-expiry links.
- [x] Existing `taste_peers` stats payload is unchanged.
- [x] `make backend-test` passes in Docker. `cd apps/frontend && npm run lint && npm run build && npm run test` passes.
