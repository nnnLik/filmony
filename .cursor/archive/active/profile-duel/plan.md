# Implementation Plan

## Feature
- Slug: `profile-duel`
- Source spec: `.cursor/features/profile-duel/feature.md`

## Goal
- Desired outcome: Profile 2.0 Phase 6 — opt-in taste duel. Viewer setting defaults off. Public profile of another user shows a duel button when the viewer has opted in. `GET /api/profile/duel/{targetUserID}` returns Jaccard match percent from the existing taste-match scorer. No share-with-expiry links. No film lists in the response.

## Assumptions
- Setting persistence copies `user_developer_mode`: per-user row, `enabled` default false, missing row = off. Unlike developer-mode, any signed-in user may toggle taste duel.
- GET `/api/me/taste-duel` in `register.go`; PATCH in `register_writes.go`. Duel GET `/api/profile/duel/{targetUserID}` in `register.go` with `RequireUser`.
- Match percent reuses `scorePeer` title-key Jaccard (`similarity_score`) from `internal/profile/taste_peers.go`. Cards: `ListTastePeerCardSnapsByUser` (`is_planned IS FALSE`, `rating >= 1`). Title key: `catalog_item_id` else `film_id`. Do not use `score_v2` as the duel percent. Do not add film arrays.
- Viewer must have the setting on. Button lives on `PublicProfilePage` (`/u/:userId`) only. Own `ProfilePage` unchanged. Share links with expiry skipped.
- Settings toggle lives on `ProfileEditPage`.
- Existing `social.taste_peers` on stats stays as-is.
- Status remains `in_progress` until closeout.

## Step-by-Step Plan
1. Add goose migration for the per-user taste-duel table (`user_id`, `enabled DEFAULT false`, `updated_at`). Refresh schema if required. sqlc for static reads/writes.
2. Implement GET/PATCH `/api/me/taste-duel` (default off). Register GET in `register.go`, PATCH in `register_writes.go`. Add the GET path to `routes_manifest_test.go`.
3. Implement `GET /api/profile/duel/{targetUserID}`: auth, viewer setting on, reject self, 404 unknown target, Jaccard match percent via existing `scorePeer` / title-key sets. Response: match percent and optional `shared_films_count`. No film lists. Register in `register.go` and the routes manifest.
4. Add `ProfileEditPage` toggle (Russian, default off) wired to GET/PATCH `/api/me/taste-duel`.
5. Add public-profile duel button on `PublicProfilePage` when viewing another user and the viewer setting is on. Show match percent from the duel GET. No own-profile button. No share-with-expiry.
6. Tests: backend unit + integration (`make backend-test`); frontend lint, build, test.

## Files Expected To Change
- `apps/backend-go/db/migrations/` (new taste-duel table)
- `apps/backend-go/db/schema.sql` if the team process requires it
- `apps/backend-go/db/queries/` + sqlc output
- `apps/backend-go/internal/transport/http/api/register.go`
- `apps/backend-go/internal/transport/http/api/register_writes.go`
- `apps/backend-go/internal/transport/http/api/routes_manifest_test.go`
- Domain handler/service for setting + duel (reuse `internal/profile/taste_peers.go` scoring)
- `apps/backend-go/tests/unit/` and `apps/backend-go/tests/integration/`
- `apps/frontend/src/pages/ProfileEditPage.tsx` (setting toggle)
- `apps/frontend/src/pages/PublicProfilePage.tsx` (duel button)
- Frontend API helpers / hooks for `/api/me/taste-duel` and `/api/profile/duel/{targetUserID}`
- `.cursor/features/profile-duel/feature.md`, `.cursor/features/profile-duel/plan.md`, `.cursor/active/profile-duel/plan.md`, `.cursor/active/profile-duel/progress.md`

## Verification Plan
- Commands to run: `make backend-test` (Docker). `cd apps/frontend && npm run lint && npm run build && npm run test`
- Manual checks: setting default off; toggle persists; public profile hides button when off; button appears when on and shows Jaccard match percent; own profile has no button; no share-with-expiry UI; stats taste peers unchanged.
- **Backend tests:** required. Unit under `tests/unit/`, integration under `tests/integration/`. Run via `make backend-test` / `make backend-test-one`. No host `go test` as default.

## Risks And Mitigations
- Risk: Inventing a new match formula or using `score_v2` as the displayed percent.
  - Mitigation: Reuse existing Jaccard `similarity_score` from `scorePeer`. Document title-key Jaccard (catalog_item_id else film_id).
- Risk: Returning shared film lists in the duel payload.
  - Mitigation: Response is match percent plus optional `shared_films_count` only.
- Risk: Copying developer-mode allowlist so only admins can opt in.
  - Mitigation: Taste duel GET/PATCH is for every signed-in user. Table shape is the only copied pattern.
- Risk: Showing the duel button on own profile or adding expiring share links.
  - Mitigation: Button on `PublicProfilePage` only. Share links with expiry are out of scope.
- Risk: Leaving the GET off `register.go` or the routes manifest.
  - Mitigation: Register `/api/profile/duel/{targetUserID}` in `register.go` and add it to `routes_manifest_test.go`.
