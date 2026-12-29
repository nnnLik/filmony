# Monthly digest only — Phase 2

Phase 2 retires **weekly** personal digest and **weekly-controversy** from the Go backend, worker, frontend, and database. The only scheduled personal digest is **monthly** (unchanged from phase 1 prod cron).

Builds on [monthly-digest-only-phase1.md](monthly-digest-only-phase1.md).

## Removed

| Surface | What went away |
|---------|----------------|
| CLI | `filmony-cli personal-digest weekly` — only `personal-digest monthly` remains |
| HTTP | `GET /api/me/digest/week/*`, `GET /api/me/weekly-controversy` |
| Backend | Weekly digest composer paths, friends block assembly, `ComputeWeeklyControversyService` and controversy delivery |
| Frontend | Weekly digest pages/routes and weekly-controversy community chip/API usage |
| DB | `weekly_controversy_state` dropped — migration `apps/backend-go/db/migrations/20261229003820_drop_weekly_controversy_state.sql` |

## Redirects

Legacy Telegram Mini App `startapp=wd*` (and related weekly digest start params) open **`/me/recap/latest`** instead of a weekly digest page.

## Still in production

- Monthly Telegram: `filmony-cli personal-digest monthly` (cron `0 10 1 * *` UTC) — see [prod-cron-filmony.md](../engineering/prod-cron-filmony.md)
- Monthly in-app/API: [monthly-recap.md](monthly-recap.md), [personal-digest-redesign.md](personal-digest-redesign.md)

## Verification (2026-12-29)

| Check | Result |
|-------|--------|
| `make backend-test` | PASS — unit 67, integration 109 (log: `/tmp/filmony-phase2-backend-test.txt`) |
| Frontend `npm run lint && npm run build && npm run test` | PASS — 51 files, 196 tests (log: `/tmp/filmony-phase2-frontend-check.txt`) |
| `make backend-schema-refresh` | OK — `schema.sql` has no `weekly_controversy_state` |
| Routes manifest / integration tests | Weekly digest and weekly-controversy paths not registered |
| Benchmark JSON | Weekly endpoints removed from `docs/engineering/prod-get-benchmark-makhm_ra-2026-12-11.json` |
| Grep `apps/` | No weekly digest API, `RunWeeklyBatch`, or controversy handlers; expected: `wd*` → `/me/recap/latest`; migration Down recreates table |
