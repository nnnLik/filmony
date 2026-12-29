# monthly-recap-deck — progress

**Status:** `shipped` (closeout 2026-12-29T014100Z)

## Lifecycle

- [x] Feature request: `.cursor/features/monthly-recap-deck/feature.md`
- [x] Plan: `.cursor/active/monthly-recap-deck/plan.md`
- [x] Implementation (backend + frontend)
- [x] Quality gate (`make backend-test`, frontend lint/build/test)
- [x] Closeout: `result.md`, `docs/features/monthly-recap.md`, `docs/features/monthly-recap-deck.md`, HOT, action-log

## Backend

- [x] Migration + sqlc: monthly recap visibility (`is_hidden` per user/year/month)
- [x] `activity_days` in monthly recap build + JSON on owner/public responses
- [x] Six-slide deck DTO assembled on frontend from recap `Response` (no separate `deck_slides` API field)
- [x] Routes: public `GET /api/users/{user_id}/recap/...`, `PATCH .../visibility`
- [x] Poster proxy `GET /api/media/poster` for share canvas
- [x] Integration + unit tests (visibility, activity_days, mediaproxy)

## Frontend

- [x] `MonthlyRecapDeck` + slide components and palette (`.monthly-recap-deck`)
- [x] Replace scroll `MonthlyRecapPage` with deck; remove legacy scroll sections
- [x] `PublicMonthlyRecapPage` + `/u/:userId/recap/...` routes
- [x] Profile banner / public profile entry; deep links `md` / `mr` (banner unchanged; public entry added)
- [x] Share slide: copy link + canvas PNG + Web Share / Telegram (no server image)
- [x] API types/clients + tests

## Docs

- [x] Update `docs/features/monthly-recap.md` (deck + public URL + visibility + poster proxy)
- [x] `docs/features/monthly-recap-deck.md`
