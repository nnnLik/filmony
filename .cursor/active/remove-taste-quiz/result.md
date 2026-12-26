# Result — remove-taste-quiz

**Status:** shipped (closeout 2026-12-27)
**Product doc:** `docs/features/remove-taste-quiz.md`

## Implemented

- Dropped four `taste_quiz_*` tables via `apps/backend-go/db/migrations/20261227020000_drop_taste_quiz.sql`; updated `apps/backend-go/db/schema.sql`.
- Removed backend domain `apps/backend-go/internal/tastequiz/`, sqlc taste quiz queries/code, `/api/taste-quiz/*` registration and handlers, worker complete notification job.
- Removed frontend routes, pages, components, hooks, API client, knowledge badges, and `startapp=tq` deep link handling.
- Preserved taste match / taste peers (`apps/backend-go/internal/profile/taste_peers.go`, `SocialTastePeers` on stats UI).

## Changed files (summary)

**DB / sqlc**

- `apps/backend-go/db/migrations/20261227020000_drop_taste_quiz.sql` (new)
- `apps/backend-go/db/schema.sql`, `db/queries/taste_quiz.sql` (deleted), `db/queries/benchmark.sql`, `db/queries/profile.sql`
- `apps/backend-go/internal/platform/db/models.go`, `taste_quiz.sql.go` (deleted), `benchmark.sql.go`, `profile.sql.go`, …

**Backend**

- `apps/backend-go/internal/tastequiz/*` (deleted)
- `apps/backend-go/internal/transport/http/api/register.go`, `register_writes.go`, `handlers_yearrecap_taste_feed.go`, `handlers_parity.go`, `routes_manifest_test.go`
- `apps/backend-go/internal/jobs/types.go`, `internal/worker/telegram_tasks.go`, `internal/telegram/engagement/tasks.go`
- `apps/backend-go/internal/profile/my_profile.go`, `public.go`, `types.go`
- `apps/backend-go/tests/integration/get_yearrecap_taste_feed_test.go`, `support/seed_feed_taste_year.go`

**Frontend**

- `apps/frontend/src/routes.tsx`, pages `TasteQuiz*.tsx` (deleted), `src/components/tasteQuiz/**` (deleted)
- `apps/frontend/src/api/tasteQuizApi.ts`, `tasteQuizTypes.ts` (deleted)
- Feed/comments/catalog/profile components (knowledge badge wiring removed)
- `apps/frontend/src/lib/miniAppCardDeepLink.ts`, tests; `FeedAuthorBadgesProvider.tsx`, related hooks

**Docs / fixtures**

- `docs/features/remove-taste-quiz.md` (new)
- `docs/features/taste-quiz-guess-rating.md`, `taste-knowledge-badge-everywhere.md`, `profile-feed-ui-trim.md`
- `fixtures/user.sql`

## Verification

| Command | Result |
|---------|--------|
| `make backend-build` | pass |
| `make backend-lint` | pass (0 issues) |
| `make backend-test-one target=./tests/integration/get_yearrecap_taste_feed_test.go` | pass (integration package 106 tests; file target runs full package per harness) |
| `cd apps/frontend && npm run lint` | pass (1 pre-existing warning: `FeedVirtualizedList` / react compiler) |
| `cd apps/frontend && npm run build` | pass |
| `cd apps/frontend && npm test` | pass (43 files, 176 tests) |
| Grep `apps/` taste-quiz patterns | only `db/migrations/20261227020000_drop_taste_quiz.sql` |
| Taste peers / match | `taste_peers.go`, `SocialTastePeers`, `TasteMatchBreakdown` present |

## Limitations / follow-up

- Старые клиенты или закладки на `/taste-quiz/*` и `/api/taste-quiz/*` получат 404 / пустой router — ожидаемо.
- Исторические quiz-данные в prod удаляются миграцией без экспорта.

## Lifecycle

- `feature.md` acceptance criteria checked; `progress.md` complete.
- Design spec status → `implemented`.
- `.cursor/BACKLOG.md` → Shipped (HOT not edited per task).
