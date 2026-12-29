# Progress Log

## Feature
- Slug: `profile-duel`
- Status: in_progress

## Action Entries
### 2026-12-29 06:03
- Action type: plan
- Summary: Kickoff for Profile 2.0 Phase 6 (`profile-duel`). Spec and plans written: opt-in taste duel (default off), `GET`/`PATCH /api/me/taste-duel` patterned on `user_developer_mode`, `GET /api/profile/duel/{targetUserID}` in `register.go`, public-profile button only, Jaccard match percent from existing `scorePeer`. Share links with expiry skipped. Phase 5 (`profile-transitions`) closed in HOT `recent_completed`.
- Files:
  - `.cursor/features/profile-duel/feature.md`
  - `.cursor/features/profile-duel/plan.md`
  - `.cursor/active/profile-duel/plan.md`
  - `.cursor/active/profile-duel/progress.md`
  - `.cursor/HOT.md`
- Verification:
  - Lifecycle docs created; application source not edited.
- Notes:
  - Scope: per-user setting default off; duel GET gated on viewer setting; button on `PublicProfilePage` only; match percent = existing Jaccard `similarity_score` (title keys from rated non-planned cards). No film lists in the response. Existing `taste_peers` stats unchanged.
  - Inventory: `PublicProfilePage` at `/u/:userId`. Settings on `ProfileEditPage`. `user_developer_mode` + `GET`/`PATCH /api/me/developer-mode`. Taste match in `internal/profile/taste_peers.go` (`ListTastePeerCardSnapsByUser`, `scorePeer` Jaccard). No `/api/profile/duel/` route yet.
  - HOT: `profile-transitions` moved to top of `recent_completed`; `profile-taste-print` evicted and archived via `.cursor/scripts/archive-active-slug.sh`. `in_progress`: `profile-duel` + `remove-watch-parties-playback`.

### 2026-12-29 06:08
- Action type: implement
- Summary: Backend taste duel landed from the original plan: `user_taste_duel` default off, `GET`/`PATCH /api/me/taste-duel`, `GET /api/profile/duel/{targetUserID}`. Gating is **target** opt-in. Target off returns 403 `taste_duel_disabled` with no match fields. Payload is `match_percent`, `shared_films_count`, `controversial_film`, `my_palette`, `their_palette`. No film lists.
- Files:
  - `apps/backend-go/db/migrations/20261229030535_user_taste_duel.sql`
  - `apps/backend-go/db/queries/taste_duel.sql`
  - `apps/backend-go/internal/profile/taste_duel.go`
  - `apps/backend-go/internal/transport/http/api/handlers_taste_duel.go`
  - `apps/backend-go/internal/transport/http/api/register.go`
  - `apps/backend-go/internal/transport/http/api/register_writes.go`
  - `apps/backend-go/internal/transport/http/api/routes_manifest_test.go`
  - `apps/backend-go/tests/unit/profile/taste_duel_test.go`
  - `apps/backend-go/tests/integration/get_taste_duel_test.go`
- Verification:
  - `make backend-test-unit`: 80 passed.
  - `make backend-test-one target=./tests/integration/get_taste_duel_test.go`: 118 passed (default off, PATCH enable, 403 when target off, seeded 33% match, no list fields).
- Notes:
  - Self duel is 400. Unknown target is 404. Unauthenticated is 401. Viewer setting is not required.

### 2026-12-29 06:12
- Action type: implement
- Summary: Frontend taste duel: settings toggle «Разрешить сравнение вкусов», `PublicProfilePage` «Сравнить», route `/profile/duel/:userId`. Duel page shows match percent, shared films, palettes, controversial film, and a local PNG share. 403 shows that the target closed comparison. Share links with expiry not implemented.
- Files:
  - `apps/frontend/src/api/profileApi.ts`
  - `apps/frontend/src/api/profileTypes.ts`
  - `apps/frontend/src/pages/ProfileEditPage.tsx`
  - `apps/frontend/src/pages/PublicProfilePage.tsx`
  - `apps/frontend/src/pages/ProfileDuelPage.tsx`
  - `apps/frontend/src/routes.tsx`
- Verification:
  - Frontend lint / build / tests recorded at docs write.
- Notes:
  - Compare button shows when `myUserId !== profile.id` and does not read either user's setting. Target opt-in is enforced by the duel GET.

### 2026-12-29 06:14
- Action type: docs
- Summary: Phase 6 docs, progress, and result written. `feature.md` corrected to original gating (target opt-in, 403 `taste_duel_disabled`) and actual payload (`match_percent`, `shared_films_count`, `controversial_film`, `my_palette`, `their_palette`). Application source not edited in this step.
- Files:
  - `docs/features/profile-duel.md`
  - `.cursor/features/profile-duel/feature.md`
  - `.cursor/active/profile-duel/progress.md`
  - `.cursor/active/profile-duel/result.md`
- Verification:
  - `cd apps/frontend && npm run lint && npm run build && npm run test`: lint 0, build 0, tests 237.
  - Backend unit 80; integration 118; full `make backend-test` passed after isolated retry.
  - Manual two-account percent check not done.
- Notes:
  - Feature stays `in_progress` until PR merge. HOT not updated in this docs pass.
