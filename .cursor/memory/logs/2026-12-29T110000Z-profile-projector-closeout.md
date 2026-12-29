# 2026-12-29T11:00:00Z · profile-projector · closeout

Own profile redesigned as projector screen: 3D favorites deck, sticky rating spectrum with API filter, stats/credits/diary sheets, shared `FilmonyBottomSheet`.

## Files
- `apps/frontend/src/pages/ProfilePage.tsx`, `components/profile/projector/*`, `FilmonyBottomSheet.tsx`
- `apps/backend-go/internal/profile/list_cards.go`, `handlers_users.go`, rating filter integration test
- `docs/features/profile-projector.md`

## Verification
- Frontend: `npm ci`, lint, test (259), build, audit
- Backend: format, lint, test, govulncheck, build
- `pre-commit` on commit
