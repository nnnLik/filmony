# 2026-12-29T014100Z — monthly-recap-deck closeout

- Timestamp: 2026-12-29T01:41:00Z
- Feature slug: `monthly-recap-deck`
- Action type: closeout
- Summary: Shipped 6-slide monthly recap deck for owner and public routes; month visibility hide; `activity_days` on recap API; client canvas share with poster proxy. Legacy long-scroll owner recap removed. HOT `recent_completed` updated; `media-news-rss-feed` active archived.
- Files:
  - `apps/backend-go/db/migrations/20261229120000_monthly_recap_visibility.sql`
  - `apps/backend-go/internal/monthlyrecap/`, `internal/mediaproxy/`
  - `apps/backend-go/internal/transport/http/api/register.go`, `register_writes.go`, `handlers_media_poster.go`
  - `apps/frontend/src/components/monthlyRecap/`, `pages/PublicMonthlyRecapPage.tsx`, `pages/MonthlyRecapPage.tsx`
  - `apps/frontend/src/lib/monthlyRecapSlides.ts`, `monthlyRecapShare.ts`, `routes.tsx`
  - `docs/features/monthly-recap.md`, `docs/features/monthly-recap-deck.md`
  - `.cursor/active/monthly-recap-deck/{plan,progress,result}.md`
  - `.cursor/features/monthly-recap-deck/feature.md`
  - `.cursor/HOT.md`
- Verification:
  - `make backend-test` — 69 unit + 110 integration; poster proxy: unit mediaproxy 6, integration `TestGetMediaPoster`
  - Frontend `npm run lint && npm run build && npm run test` — 206 tests
  - Browser: public deck, hidden month 404, share PNG download
