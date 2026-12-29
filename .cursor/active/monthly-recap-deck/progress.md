# monthly-recap-deck — progress

**Status:** `in_progress`

## Lifecycle

- [x] Feature request: `.cursor/features/monthly-recap-deck/feature.md`
- [x] Plan: `.cursor/active/monthly-recap-deck/plan.md`
- [ ] Implementation (backend + frontend)
- [ ] Quality gate (`make backend-test`, frontend lint/build/test)
- [ ] Closeout: `result.md`, `docs/features/monthly-recap-deck.md`, HOT, action-log (deferred)

## Backend

- [x] Migration + sqlc: monthly recap visibility (`is_hidden` per user/year/month)
- [x] `activity_days` in monthly recap build + JSON on owner/public responses
- [ ] Six-slide deck DTO assembled in `internal/monthlyrecap`
- [x] Routes: public `GET /api/users/{user_id}/recap/...`, `PATCH .../visibility`
- [x] Integration + unit tests (visibility + activity_days)

## Frontend

- [x] `MonthlyRecapDeck` + slide components and palette (`.monthly-recap-deck`)
- [x] Replace scroll `MonthlyRecapPage` with deck; remove legacy scroll sections
- [x] `PublicMonthlyRecapPage` + `/u/:userId/recap/...` routes
- [x] Profile banner / public profile entry; deep links `md` / `mr` (banner unchanged; public entry added)
- [x] Share slide: copy link + Telegram share (no server image)
- [x] API types/clients + tests

## Docs

- [ ] Update `docs/features/monthly-recap.md` (deck + public URL) on closeout
