# Result: monthly-digest-only-phase2

**Status:** complete

## Implemented

- Removed weekly personal digest end-to-end: HTTP routes/handlers, weekly digest services and friends assembly, Asynq weekly batch task and worker wiring, and `filmony-cli personal-digest weekly`.
- Removed weekly controversy end-to-end: API handlers, `internal/controversy` package, sqlc queries, and integration tests; dropped `weekly_controversy_state` via migration.
- Frontend: removed weekly digest page/routes and weekly-controversy API/UI usage; legacy Mini App `wd*` start params resolve to `/me/recap/latest`.
- Docs and engineering artifacts updated for monthly-only digests; benchmark JSON no longer lists removed weekly endpoints.

## Changed files

**Database / sqlc**

- `apps/backend-go/db/migrations/20261229003820_drop_weekly_controversy_state.sql` (new)
- `apps/backend-go/db/schema.sql`, `schema-baseline.manifest`, `integration-bootstrap.stamp`
- `apps/backend-go/db/queries/{personaldigest,benchmark,README}.md` — removed `controversy.sql`
- `apps/backend-go/internal/platform/db/{personaldigest,benchmark,models}.sql.go` — removed `controversy.sql.go`

**Backend Go**

- `apps/backend-go/cmd/filmony-cli/cmd/personal_digest.go`
- `apps/backend-go/internal/personaldigest/` — weekly service/friends/week bounds removed; `batch_cron.go` monthly-only
- `apps/backend-go/internal/controversy/` — deleted
- `apps/backend-go/internal/transport/http/api/{register,handlers_digest_recap,routes_manifest_test}.go` — removed `handlers_controversy.go`
- `apps/backend-go/internal/jobs/types.go`, `worker/asynq.go`, `telegram/miniapp_links.go`, `monthlyrecap/{build,fun_facts}.go`, `benchmark/getendpoints/context.go`
- `apps/backend-go/tests/integration/get_controversy_test.go` — deleted

**Frontend**

- Deleted: `apps/frontend/src/pages/WeeklyDigestPage.tsx`, `api/controversyApi.ts`, `api/controversyTypes.ts`
- Modified: `routes.tsx`, `profileApi.ts`, `profileTypes.ts`, `miniAppCardDeepLink.ts`, `FilmDetailPage.tsx`, `microFun/microFunCopy.ts`, `lib/__tests__/miniAppCardDeepLink.test.ts`

**Docs**

- `docs/features/monthly-digest-only-phase2.md` (new), `monthly-recap.md`, `personal-digest-redesign.md`, `engaging-digest-notifications.md`, `social-depth-pack.md`
- `docs/engineering/{prod-cron-filmony.md,prod-get-benchmark-makhm_ra-2026-12-11.json}`
- `docs/security/2026-12-07-security-audit.md`
- `docs/superpowers/specs/2026-08-08-personal-digest-redesign-design.md`, `2026-12-11-backend-go-rewrite-design.md` — historical banner only

**Delivery artifacts**

- `.cursor/features/monthly-digest-only-phase2/feature.md`
- `.cursor/active/monthly-digest-only-phase2/{plan,progress,result}.md`

## Verification

| Command | Outcome | Evidence |
|---------|---------|----------|
| `make backend-test` | PASS — unit 67, integration 109, exit 0 | `/tmp/filmony-phase2-backend-test.txt` |
| `npm run lint && npm run build && npm run test` (frontend) | PASS — 51 files, 196 tests | `/tmp/filmony-phase2-frontend-check.txt` |
| `make backend-schema-refresh` | succeeded; `schema.sql` has no `weekly_controversy_state` | — |
| Grep `apps/` | No digest/week routes, no `RunWeeklyBatch`, no weekly-controversy handlers | documented exceptions below |

**Grep exceptions (expected):**

- Legacy `wd*` parser in `miniAppCardDeepLink` redirects to `/me/recap/latest`.
- Migration `20261229003820_drop_weekly_controversy_state.sql` **Down** recreates `weekly_controversy_state` for rollback.

## Limitations and next steps

- **Production deploy** still required: new backend image (no weekly CLI/API/worker), frontend bundle, and DB migration on prod before weekly code paths are gone in production.
- **HOT:** not updated (two `in_progress` slots full; same approach as phase 1).
- **Archive:** `.cursor/archive/` untouched this phase.
- **Historical specs:** `docs/superpowers/specs/*` retain weekly-era text with top-of-file banners; not rewritten.
