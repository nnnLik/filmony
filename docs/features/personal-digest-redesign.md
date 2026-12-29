# Personal digest redesign

Monthly personal digest product: in-app recap pages, Telegram delivery on the 1st of each month, and a shared `BuildPersonalDigestService` composer for calendar months.

**Design spec (historical):** `docs/superpowers/specs/2026-08-08-personal-digest-redesign-design.md` — superseded by monthly-only (2026-12). Ship log: [monthly-digest-only-phase1](monthly-digest-only-phase1.md), [monthly-digest-only-phase2](monthly-digest-only-phase2.md).

## Product

| Period | In-app | Telegram cron (prod) | `period_key` |
|--------|--------|----------------------|--------------|
| Month | `/me/recap/:year/:month`, `/me/digest/month/:year/:month` | 1st 10:00 UTC — sole scheduled digest | `2026-05` |

**Production Telegram:** `filmony-cli personal-digest monthly` only (Go CLI on `filmony-backend`). Weekly digest and weekly-controversy were removed in 2026-12 (phase 2).

## Backend services

| Service | Role |
|---------|------|
| `BuildPersonalDigestService` | Orchestrates monthly digest DTO |
| `BuildPersonalDigestFunFactsService` | Rule-based fun facts + microFun fallback |
| `RenderPersonalDigestTelegramService` | HTML Telegram body |
| `SendPersonalDigestTelegramService` | Idempotent send + `personal_digest_delivery_state` |
| `ListDuePersonalDigestRecipientIdsService` | Eligible recipients per month |

Worker/CLI entrypoint: `filmony-cli personal-digest monthly` (enqueues Asynq sends; no weekly command).

## Fun facts (Phase 3)

Rule plugins (`genre_dominance`, `rating_all_high`, `rating_wide_spread`, `era_skew`, `collection_sprint`, `marathon_complete`, `new_country_burst`, `streak_record`, `microfun_fallback`) score insights; top **5** lines per month with deterministic tie-break on `user_id + period_key`.

MicroFun pool: `digest_monthly` only (backend + `frontend/src/lib/microFun/microFunCopy.ts`).

## API

- `GET /api/me/digest/month/{year}/{month}` / `.../month/latest`
- Legacy recap routes (same aggregation): `GET /api/me/recap/{year}/{month}`, `GET /api/me/recap/latest`

Weekly digest routes and `GET /api/me/weekly-controversy` were removed 2026-12-29.

## Frontend

- `MonthlyRecapPage.tsx` — monthly recap/digest with fun facts section
- Routes: `/me/recap/:year/:month`, `/me/recap/latest`, `/me/digest/month/:year/:month`, `/me/digest/month/latest`
- Telegram deep link: `startapp=md{year}-{month}` (see [monthly-recap.md](monthly-recap.md))
- Legacy Telegram `startapp=wd*` params redirect to `/me/recap/latest` (no weekly UI)

## Legacy pipelines removed

The following standalone pipelines were removed after this redesign:

- `tasks.monthly_recap.send_monthly_recap_nudges` → monthly personal digest (`filmony-cli personal-digest monthly`)
- `tasks.telegram_engagement.send_subscribed_activity_digests` (6h subscribed-activity digest) and weekly friends block — see [engaging-digest-notifications.md](engaging-digest-notifications.md)
- `tasks.weekly_controversy.send_weekly_controversy_digests` and weekly personal digest (cron, API, UI, `weekly_controversy_state` table) — [monthly-digest-only-phase2.md](monthly-digest-only-phase2.md)
