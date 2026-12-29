# 2026-12-29T004309Z — monthly-digest-only-phase2 closeout

- Timestamp: 2026-12-29T00:43:09Z
- Feature slug: `monthly-digest-only-phase2`
- Action type: closeout
- Summary: Phase 2 — weekly personal digest and weekly-controversy removed from backend, worker, CLI, frontend, and DB (`weekly_controversy_state` dropped). Monthly recap/digest unchanged. Legacy `wd*` Mini App links redirect to `/me/recap/latest`. HOT not updated (in_progress cap). Prod deploy + migration still pending.
- Files:
  - `apps/backend-go/db/migrations/20261229003820_drop_weekly_controversy_state.sql`
  - `apps/backend-go/db/schema.sql`, `apps/backend-go/db/queries/personaldigest.sql`, `apps/backend-go/db/queries/benchmark.sql`
  - `apps/backend-go/cmd/filmony-cli/cmd/personal_digest.go`
  - `apps/backend-go/internal/personaldigest/`, `apps/backend-go/internal/controversy/` (removed), `apps/backend-go/internal/transport/http/api/`, `apps/backend-go/internal/worker/asynq.go`
  - `apps/frontend/src/pages/WeeklyDigestPage.tsx` (removed), `apps/frontend/src/routes.tsx`, `apps/frontend/src/lib/miniAppCardDeepLink.ts`
  - `docs/features/monthly-digest-only-phase2.md`, `docs/features/personal-digest-redesign.md`, `docs/engineering/prod-cron-filmony.md`
  - `.cursor/active/monthly-digest-only-phase2/{plan,progress,result}.md`
  - `.cursor/features/monthly-digest-only-phase2/feature.md`
- Verification:
  - `make backend-test` — unit 67, integration 109, exit 0 (`/tmp/filmony-phase2-backend-test.txt`)
  - Frontend `npm run lint && npm run build && npm run test` — 51 files, 196 tests (`/tmp/filmony-phase2-frontend-check.txt`)
  - `make backend-schema-refresh` — OK; no `weekly_controversy_state` in `schema.sql`
  - Grep `apps/`: no weekly digest routes, `RunWeeklyBatch`, or weekly-controversy handlers (exceptions: `wd*` redirect, migration Down)
