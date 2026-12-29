# Monthly Recap

Monthly in-app summary of rated-card activity. Telegram delivery runs through the **personal digest** pipeline (monthly only).

See also: [Personal digest redesign](personal-digest-redesign.md), [Monthly recap deck](monthly-recap-deck.md), and the design spec at `docs/superpowers/specs/2026-08-08-personal-digest-redesign-design.md` (historical; product is monthly-only as of 2026-12).

**Scheduled Telegram recap:** `filmony-cli personal-digest monthly`, 1st day 10:00 UTC on homelab prod.

## API

Legacy recap routes (still supported; same recap payload, now includes deck fields):

- `GET /api/me/recap/{year}/{month}` — auth required, own recap only (UTC month boundaries).
- `GET /api/me/recap/latest` — previous complete calendar month.

Preferred monthly digest routes (same payload shape, richer fields):

- `GET /api/me/digest/month/{year}/{month}`
- `GET /api/me/digest/month/latest` — alias of recap latest

Response includes overview stats, people, taste breakdowns, gamification unlocks, collection deltas, achievements, streak, `fun_facts`, **`activity_days`** (UTC days with rated-card counts), and **`is_hidden`** for the owner.

### Public viewing

- `GET /api/users/{user_id}/recap/{year}/{month}` — optional auth; public-safe payload when the month is not hidden.
- `GET /api/users/{user_id}/recap/latest` — latest month available for that user when visible.
- Hidden months return **404** for non-owners.

### Visibility

- `PATCH /api/me/recap/{year}/{month}/visibility` — body `{ "hidden": bool }`; hides the month from public profile links and `/u/.../recap/...`.

### Poster proxy (share cards)

- `GET /api/media/poster?src=<https-poster-url>` — allowlisted host proxy for CORS-safe client canvas share (TMDB/Kinopoisk poster URLs used on recap slides).

## Telegram

Monthly recap teasers are delivered via the **personal digest** pipeline: `docker exec filmony-backend filmony-cli personal-digest monthly` (prod cron: 1st day 10:00 UTC). Short HTML teaser + deep link `startapp=md{year}-{month}` (also `mr{year}-{month}`).

Idempotency: `personal_digest_delivery_state (user_id, period, period_key)`.

## Frontend

### Owner (deck)

- `/me/recap/:year/:month` and `/me/recap/latest` — **6-slide stories-style deck** (`MonthlyRecapDeck`), not the legacy long scroll.
- Digest routes unchanged: `/me/digest/month/:year/:month` and `/me/digest/month/latest` (still scroll/detail UX unless wired later).
- Profile banner when latest month has ratings; dismiss via `localStorage` key `recap_dismissed_{y}_{m}`.

### Public

- `/u/:userId/recap/:year/:month` and `/u/:userId/recap/latest` — public deck when visibility allows.
- Public profile month entry opens the deck when the month has ratings and is not hidden.

### Share (v1)

- Last slide: copy public HTTPS link, **client-rendered PNG** (canvas) with proxied posters, Web Share / Telegram share — no server-side OG image.

### Deck slides (6)

1. Cover — month label, totals, average rating
2. Activity — month mini-heatmap from `activity_days`, peak day
3. Top films — up to three posters
4. Taste — genre/director highlights
5. Wins — streak, stamps/marathons/achievements, optional fun fact
6. Share — CTA to copy link / share card

Palette: `.monthly-recap-deck` scoped void/surface styling, genre/mood accent CSS variables, Unbounded numerals inside the deck only.
