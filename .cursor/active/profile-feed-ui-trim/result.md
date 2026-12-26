# Result — profile-feed-ui-trim

Status: complete

## What shipped

- **Profile:** removed «Пригласить угадать» CTA on own `ProfilePage`; removed bio UI on profile/edit/public profile; «Позже» tab shows only add CTA + poster grid (no evening-for-two or overlap list blocks).
- **Feed:** removed tab subtitles under **Все / Не видел / Новости** on `FeedPage`.
- **Frontend cleanup:** deleted `EveningForTwoSection.tsx`, `eveningForTwoApi.ts`; removed `bio` from profile types/API and test stubs.
- **Backend:** profile domain/HTTP without `bio`; goose migration drops `"user".bio`; sqlc/schema updated.
- **Tests:** `get_me_profile_no_bio_test.go` — no `bio` key on GET; legacy `bio` on PATCH ignored.
- **Preserved:** taste-quiz invite routes; watchlist overlaps/evening-for-two APIs; `WatchlistOverlapAnchorBanner` on film/catalog/card detail.

## Changed files

- `apps/frontend/src/pages/ProfilePage.tsx`
- `apps/frontend/src/pages/ProfileEditPage.tsx`
- `apps/frontend/src/pages/PublicProfilePage.tsx`
- `apps/frontend/src/pages/FeedPage.tsx`
- `apps/frontend/src/pages/TasteQuizStatsPage.tsx`
- `apps/frontend/src/components/profile/ProfileWatchlistPanel.tsx`
- `apps/frontend/src/api/profileTypes.ts`
- `apps/frontend/src/api/profileApi.ts`
- `apps/frontend/src/components/share/ShareFollowersPicker.tsx`
- `apps/frontend/src/components/tasteQuiz/TasteQuizKnowledgeList.tsx`
- `apps/frontend/src/components/watchlist/MutualWatchFriendPicker.tsx`
- `apps/frontend/src/components/watchlist/MutualWatchFriendsMultiPicker.tsx`
- `apps/frontend/src/components/watchlist/EveningForTwoSection.tsx` (deleted)
- `apps/frontend/src/api/eveningForTwoApi.ts` (deleted)
- `apps/backend-go/db/queries/profile.sql`
- `apps/backend-go/internal/platform/db/profile.sql.go`
- `apps/backend-go/internal/platform/db/models.go`
- `apps/backend-go/db/schema.sql`
- `apps/backend-go/db/migrations/20261227010000_drop_user_bio.sql`
- `apps/backend-go/internal/profile/my_profile.go`
- `apps/backend-go/internal/profile/public.go`
- `apps/backend-go/internal/profile/types.go`
- `apps/backend-go/internal/transport/http/api/handlers_writes.go`
- `apps/backend-go/tests/integration/get_me_profile_no_bio_test.go`
- `apps/backend-go/db/integration-bootstrap.stamp`
- `fixtures/user.sql`
- `docs/features/profile-feed-ui-trim.md`
- `docs/features/taste-quiz-guess-rating.md`
- `docs/features/watch-ux-social-provider-slices.md`
- `docs/superpowers/specs/2026-12-27-profile-feed-ui-trim-design.md`

## Verification

- `make backend-build` — pass
- `make backend-lint` — pass
- `make backend-test-one target=./apps/backend-go/tests/integration/get_me_profile_no_bio_test.go` — `TestMeProfileResponseHasNoBioKey`, `TestPatchMeProfileIgnoresLegacyBioField` pass
- `cd apps/frontend && npm run lint && npm run build` — pass

## Known limitations

- `WatchlistOverlapSection` list component may remain in repo for `WatchlistOverlapAnchorBanner` only (no profile call site).
- `docs/features/social-depth-pack.md` still describes legacy profile «Позже» section textually; overlap UI is film/card banners + API only after this trim.
