# Profile duel

Phase 6 of Profile 2.0: opt-in taste duel. A signed-in viewer can compare taste with another user from that user's public profile. The **target** must have taste duel enabled. Default is off. Share links with expiry are not implemented.

## User-facing behavior
- Taste duel is off until the user opts in. Missing `user_taste_duel` row reads as `enabled: false`.
- `ProfileEditPage` (`/profile/edit`) shows a switch «Разрешить сравнение вкусов» with caption «Другие пользователи смогут сравнить свой вкус с вашим. По умолчанию сравнение закрыто.» The switch reads `GET /api/me/taste-duel` and writes `PATCH /api/me/taste-duel`. Any signed-in user can toggle it. The switch is not developer-allowlist gated.
- `PublicProfilePage` (`/u/:userId`) shows «Сравнить» when `myUserId !== profile.id`. The button does not read the viewer's or the target's setting. Click opens `/profile/duel/:userId`. Own `ProfilePage` has no duel button.
- `/profile/duel/:userId` is lazy and wrapped in `RequireAuth`. Title is «Сравнение вкусов». The page loads `GET /api/profile/duel/{targetUserID}` and shows `{match_percent}%`, «совпадение вкусов», and «Общих фильмов: {N}». Two overlapping taste-print SVGs use `my_palette` and `their_palette`.
- When `controversial_film` is present, the page shows «Спорный фильм» with poster, title, «Моя оценка», and «Их оценка». Title links to `/films/:filmId` when `film_id` is set.
- 403 from the duel GET shows «Этот пользователь закрыл сравнение вкусов» and «К профилю». Other errors use `PageErrorState`.
- «Поделиться» exports a PNG of the viewer's taste print with caption `{myNick} × {theirNick} — {match_percent}%`. That is a local image share, not an expiring duel URL.
- There is no share-with-expiry link, invite token, or unauthenticated duel URL.

## Technical notes
- Table `user_taste_duel`: `user_id` PK, `enabled boolean DEFAULT false NOT NULL`, `updated_at`. Goose migration `20261229030535_user_taste_duel.sql`. sqlc reads/writes live in `apps/backend-go/db/queries/taste_duel.sql`.
- `GET /api/me/taste-duel` is registered in `register.go`. `PATCH /api/me/taste-duel` is registered in `register_writes.go`. Both return `{ "enabled": bool }`. Invalid PATCH body is 422.
- `GET /api/profile/duel/{targetUserID}` is registered in `register.go` with `RequireUser`. Viewer is the current user. Gating is **target opt-in**: if the target's setting is off or missing, the handler returns **403** `{ "detail": "taste duel is disabled for this user", "code": "taste_duel_disabled" }` with no match fields. The viewer's own setting is not checked. Self target is 400. Unknown or invalid target id is 404. Unauthenticated is 401.
- Success payload: `match_percent`, `shared_films_count`, `controversial_film` (object or `null`), `my_palette`, `their_palette`. No `items`, `cards`, or `films` lists.
- `match_percent` is `round(similarity_score * 100)` from title-key Jaccard (shared / union). Title key is `catalog_item_id` when present (`c:{id}`), else `film_id` (`f:{id}`). Cards come from non-planned `user_card` rows; Jaccard uses `rating >= 1`. Empty overlap yields `0`. `score_v2` is not used.
- `controversial_film` is the shared rated title with the largest absolute rating gap. Tie-break is the smaller title key. Fields: `title`, `poster_url`, `my_rating`, `their_rating`, `film_id`, `my_card_id`, `their_card_id`. `null` when there is no shared rated title.
- Palettes are unique `palette_dominant` / `palette_accent` / `palette_muted` colors from each user's favorite films (`is_favorite`). Empty arrays when none exist.
- Existing `GET /api/users/{user_id}/stats` `social.taste_peers` is unchanged. Duel is a pairwise endpoint, not a peers list.
- Frontend helpers: `getMyTasteDuelSetting`, `patchMyTasteDuelSetting`, `getProfileDuel` in `profileApi.ts`. Types live in `profileTypes.ts`.

## Tests
Frontend lint 0 errors, production build exit 0, Vitest 237/237. Backend unit 80, integration 118. Full `make backend-test` passed after an isolated retry. Unit tests cover Jaccard percent rounding and empty overlap. Integration tests cover default-off setting, PATCH enable, 401, 403 `taste_duel_disabled` when the target is off, self 400, missing target 404, seeded 33% match, controversial film, palettes, and absence of list fields. Dedicated frontend toggle / duel-page / Compare-button tests were not added. Manual two-account percent check was not done.

Feature remains `in_progress` until PR merge. Phase 6 is implemented on branch `profile-2`.
