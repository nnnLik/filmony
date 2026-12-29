# Monthly Recap Deck

## Metadata

- Feature slug: `monthly-recap-deck`
- Status: **shipped** (2026-12-29T014100Z)
- Target area: backend-go + frontend (Mini App)
- Branch worktree: `monthly-recap-deck`

## Scope

Replace the long scrolling **Monthly Recap** page with a short, stories-style **6-slide deck** (tap/swipe), aligned with the year-recap deck UX patterns but scoped to one calendar month.

- **Deck UI:** `MonthlyRecapDeck` + slide views; progress dots; keyboard / swipe navigation; `prefers-reduced-motion` respected.
- **Data:** Extend monthly recap aggregation with `activity_days` (UTC day → rated-card count for the month) and a compact **deck payload** derived from existing recap stats (`top_films`, genre/director peaks, streak, stamps/marathons/achievements, `fun_facts`).
- **Owner routes:** `/me/recap/:year/:month` and `/me/recap/latest` render the deck (not the legacy scroll).
- **Public viewing:** Any viewer can open another user’s month deck when visibility allows (`GET /api/users/{user_id}/recap/...`).
- **Visibility:** Owner can hide a month from public profile and public URL (`PATCH` hide/visibility); hidden months return 404 for non-owner public routes.
- **Share (v1):** In-deck share slide — copy public HTTPS link (`/u/{userId}/recap/{year}/{month}`) and Telegram **share** using client-rendered card preview (posters + headline stats). Deep links `md{year}-{month}` / `mr{year}-{month}` continue to resolve to the deck.
- **Profile:** Profile banner and public profile entry point open the deck when the month has ratings and is not hidden.
- **Palette:** Dark Filmony void/surface base; accent gradient keyed off dominant genre or mood; large numerals in Unbounded inside `.monthly-recap-deck` only (no new animation dependency).
- **Docs & tests:** Integration tests for new API fields and public/hide rules; frontend tests for deck reducer/share URL; update `docs/features/monthly-recap.md` on closeout.

## Out of scope (v1)

- **Sound / music** — no soundtrack, mute toggle, or audio assets (year-recap music stays separate).
- **Server-generated share image** — no OG image endpoint, no backend PNG/WebP render; share is link + client UI only.
- **Legacy long scroll** — remove `MonthlyRecapPage` scroll sections (donuts, long breakdown lists); do not maintain a parallel “details” scroll route in v1.
- Monthly recap Telegram digest copy redesign, Celery schedule changes, and new feature-flag rollout mechanics (unless required for public access).
- Snapshot precompute table / backfill job for all users (on-demand build at request is acceptable for v1).

## Acceptance criteria

- [x] Owner with ratings in month sees exactly **6 slides** on `/me/recap/{year}/{month}`; empty month shows existing empty/error handling.
- [x] API responses for owner recap include `activity_days` with correct UTC boundaries and counts; deck consumer does not need extra round-trips for heatmap data.
- [x] `GET /api/users/{user_id}/recap/{year}/{month}` and `.../latest` return public-safe deck payload when not hidden; `is_hidden` (or equivalent) blocks strangers with 404.
- [x] `PATCH /api/me/recap/{year}/{month}/visibility` toggles hide; public profile and `/u/.../recap/...` respect it.
- [x] Share slide copies a working public URL and triggers Telegram share without server image generation.
- [x] Legacy scroll UI removed from shipped routes; digest routes (`/me/digest/month/...`) unchanged unless explicitly wired to deck later.
- [x] `make backend-test` passes in Docker; `cd apps/frontend && npm run lint && npm run build && npm run test` passes.
