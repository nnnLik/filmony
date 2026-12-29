# 2026-12-29T22:26:23Z · profile-projector-fix · milestone

Own `/profile` rebuilt to the projector prototype and pushed on `master`. Deck stays at 4 cards. Public `/u/:id` unchanged.

## Files
- `apps/frontend/src/pages/ProfilePage.tsx`, `ProfilePage.css`
- `apps/frontend/src/components/profile/projector/*`
- `apps/frontend/src/lib/copy/ru.ts`
- `docs/features/profile-projector.md`
- `.cursor/features/profile-projector-fix/feature.md`
- `.cursor/active/profile-projector-fix/`

## Verification
- Frontend: `npm run test` 74 files / 264 tests, `npm run lint`, `npm run build`
