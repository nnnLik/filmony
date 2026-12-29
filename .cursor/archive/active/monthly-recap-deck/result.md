# Result — monthly-recap-deck

Status: **shipped** (closeout 2026-12-29T014100Z)

## What shipped

- **6-slide deck** (`MonthlyRecapDeck`, `MonthlyRecapSlideView`) replaces long-scroll `MonthlyRecapPage` on `/me/recap/...`.
- **Public deck** `PublicMonthlyRecapPage` at `/u/:userId/recap/...` with optional-auth API.
- **`activity_days`** on monthly recap build + JSON for owner and public responses; slides assembled on the client (`monthlyRecapSlides.ts`).
- **`monthly_recap_visibility`** migration + `PATCH /api/me/recap/{year}/{month}/visibility`; hidden months 404 for non-owners.
- **Palette** `.monthly-recap-deck` (void/surface, calendar-month accent, Unbounded numerals scoped to deck).
- **Share slide:** canvas PNG card, copy public URL, Web Share / Telegram fallback; poster **proxy** `GET /api/media/poster?src=…` for CORS-safe images.
- **Public profile** entry when latest rated month is visible.

## Key paths

- `apps/backend-go/db/migrations/20261229120000_monthly_recap_visibility.sql`
- `apps/backend-go/internal/monthlyrecap/` (activity days, public serializer)
- `apps/backend-go/internal/mediaproxy/` + `handlers_media_poster.go`
- `apps/backend-go/internal/transport/http/api/register.go`, `register_writes.go`
- `apps/frontend/src/components/monthlyRecap/`
- `apps/frontend/src/pages/PublicMonthlyRecapPage.tsx`, `MonthlyRecapPage.tsx`
- `apps/frontend/src/lib/monthlyRecapSlides.ts`, `monthlyRecapShare.ts`
- `docs/features/monthly-recap.md`, `docs/features/monthly-recap-deck.md`

## Verification

- `make backend-test` — 75 unit + 113 integration pass, including monthly recap visibility and `TestGetMediaPoster`.
- `cd apps/frontend && npm run lint && npm run build && npm run test` — 206 tests pass.
- Manual browser: public deck slides, hidden month unavailable, share PNG downloaded with posters.

## Not changed

- Monthly Telegram digest copy/schedule; `/me/digest/month/...` routes (still non-deck unless wired later).
