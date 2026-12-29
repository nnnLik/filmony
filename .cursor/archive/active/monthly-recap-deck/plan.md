# monthly-recap-deck — plan

## Worktree

- Develop in git worktree: `/Users/r.makkhmudov/Projects/github/filmony/.worktrees/monthly-recap-deck` (branch `monthly-recap-deck`).
- Do not rely on host `go test`; use `make backend-test` per `.cursor/tech.md`.
- Feature request: `.cursor/features/monthly-recap-deck/feature.md`.

## Goal

Short public **6-slide** monthly recap deck replaces the long scroll page; share via link + client card; no audio in v1.

## 1. Backend (`apps/backend-go/`)

### 1.1 Aggregation & payload

- Extend `internal/monthlyrecap` build path to emit:
  - `activity_days`: `[{ "date": "YYYY-MM-DD", "count": int }, ...]` for each UTC day in the month with `count > 0` (plus empty array when none).
  - `peak_activity_date` / `peak_activity_count` kept consistent with `activity_days`.
  - `deck_slides` or equivalent ordered slide DTOs (6 items) for the frontend renderer, built from existing `Response` fields.
- Public serializer strips private fields (e.g. `watch_note`, blocked-profile friend names if any appear in future slides).

### 1.2 Persistence & visibility

- Add month-level visibility storage (migration + sqlc), mirroring year-recap `is_hidden`:
  - Table e.g. `monthly_recap_visibility (user_id, year, month, is_hidden, updated_at)` with unique `(user_id, year, month)`.
- Default: **public** when user has ratings in that month unless explicitly hidden.

### 1.3 API routes

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| `GET` | `/api/me/recap/{year}/{month}` | required | Owner deck payload (+ `activity_days`, `is_hidden`) |
| `GET` | `/api/me/recap/latest` | required | Previous complete month deck |
| `GET` | `/api/users/{user_id}/recap/{year}/{month}` | optional | **Public** deck when `is_hidden=false` |
| `GET` | `/api/users/{user_id}/recap/latest` | optional | Public latest available month |
| `PATCH` | `/api/me/recap/{year}/{month}/visibility` | required | Body `{ "hidden": bool }` — **hide** from public |

- Register paths in `register.go` / `register_writes.go`; update `routes_manifest_test.go`.

### 1.4 Tests

- Integration: `apps/backend-go/tests/integration/` — owner recap includes `activity_days`; public 200 vs 404 when hidden; visibility patch idempotency; latest month boundaries (UTC).
- Unit: slide ordering / activity day bucketing in `tests/unit/monthlyrecap/` if logic is non-trivial.

## 2. Deck slides (6)

| # | Slide kind | Content |
|---|------------|---------|
| 1 | `cover` | `{month_label}`, `{year}`, `{total_rated}`, `{average_rating}` |
| 2 | `activity` | Month mini-heatmap from `activity_days`, `{peak_activity_date}`, `{peak_activity_count}` |
| 3 | `top_films` | Up to 3 from `top_films` (posters + ratings) |
| 4 | `taste` | `{genre_of_month}`, `{top_director_name}` / counts; optional one-line `dominant_mood_after` |
| 5 | `wins` | `{streak_best_in_period}`, `{new_stamps}` / `{marathons_unlocked}` / `{achievements_unlocked}` (cap visible items); one `fun_facts[0]` if present |
| 6 | `share` | Headline stats for share card; CTA «Поделиться» / «Скопировать ссылку» |

- Navigation: tap edges / swipe horizontal / progress indicator (reuse year-recap deck interaction patterns).

## 3. Palette & typography

- Container class: `.monthly-recap-deck` on root (parallel to `.year-recap-deck`).
- Background: `bg-(--filmony-void)`, surfaces `border-(--filmony-surface)`.
- Accent: derive from `genre_of_month` hash or `dominant_mood_after` → CSS variables `--mr-accent`, `--mr-accent-muted` on deck root.
- Display numerals: **Unbounded** (Google Fonts, `display=swap`) only inside `.monthly-recap-deck`.
- Motion: CSS transitions only; honor `prefers-reduced-motion`.

## 4. Share (v1)

- Public URL pattern: `https://{app_host}/u/{userId}/recap/{year}/{month}` (and `latest` alias if used).
- `navigator.clipboard` + Telegram WebApp `shareMessage` / existing share helpers (same family as year-recap).
- **No** `GET /og/...` or backend image generation.

## 5. Frontend (`apps/frontend/`)

### 5.1 Components & pages

- Add `components/monthlyRecap/MonthlyRecapDeck.tsx`, `MonthlyRecapSlideView.tsx`, share hero (client-only).
- Replace body of `pages/MonthlyRecapPage.tsx` with deck; delete scroll-only sections and donut-heavy layout.
- Add `pages/PublicMonthlyRecapPage.tsx` for strangers.

### 5.2 Profile routes

| Route | Page |
|-------|------|
| `/me/recap/:year/:month` | Owner deck |
| `/me/recap/latest` | Owner latest month deck |
| `/u/:userId/recap/:year/:month` | **Public** deck |
| `/u/:userId/recap/latest` | Public latest (optional) |

- `routes.tsx`: register public routes next to `/u/:userId/year/:year`.
- `ProfilePage` / `PublicProfilePage`: banner or taste card opens recap deck when month has activity and not hidden.
- `miniAppCardDeepLink.ts`: `md` / `mr` targets deck paths.

### 5.3 API client

- `profileApi.ts`: public recap getters, visibility patch, types for `activity_days` and slides.

### 5.4 Frontend tests

- `lib/__tests__/miniAppCardDeepLink.test.ts` — deck paths.
- Component or hook tests for slide index boundaries and public share URL builder.

## 6. Verification & closeout

- `make backend-test`
- `cd apps/frontend && npm run lint && npm run build && npm run test`
- Closeout (later): `result.md`, `docs/features/monthly-recap-deck.md`, HOT slot, action-log — **not in this worktree bootstrap**.
