# Implementation Plan

## Feature
- Slug: `remove-taste-quiz`
- Source: `.cursor/features/remove-taste-quiz/feature.md`
- Design: `docs/superpowers/specs/2026-12-27-remove-taste-quiz-design.md`

## Goal
- Desired outcome: Taste quiz полностью удалён (UI, API, worker, sqlc, 4 таблицы, Telegram `tq` deep link). Taste match / taste peers / similar profiles без регрессии.

## Assumptions
- Данные taste quiz в prod допускается безвозвратно удалить (DROP TABLE).
- `profile-feed-ui-trim` уже в дереве или merged — нет CTA invite на `ProfilePage`.
- Year recap `quiz_knowledge` в JSON остаётся nullable полем со значением `null` (контракт не ломаем удалением ключа).

## Step-by-step plan

### Phase 0 — Baseline
1. Прочитать design spec; grep `taste-quiz`, `tastequiz`, `taste_quiz`, `useTasteQuiz`, `TasteQuiz` по `apps/` — зафиксировать список в `progress.md`.
2. `git status` — учесть overlap с `profile-feed-ui-trim` только в docs/copy, не откатывать trim.

### Phase 1 — Database & sqlc
| # | Action | Files |
|---|--------|-------|
| 1.1 | Goose Up: drop child → parent | `db/migrations/20261227120000_drop_taste_quiz_tables.sql` |
| 1.2 | Down: recreate 4 tables per `schema.sql` snapshot (structure only) | same migration |
| 1.3 | Удалить `db/queries/taste_quiz.sql` | queries |
| 1.4 | Убрать benchmark queries, ссылающиеся на taste_quiz | `db/queries/benchmark.sql` |
| 1.5 | `make backend-sqlc`; удалить мёртвые типы из `models.go` если sqlc не подчистит | `internal/platform/db/` |
| 1.6 | Синхронизировать `db/schema.sql` | `db/schema.sql` |

### Phase 2 — Backend domain & transport
| # | Action | Files |
|---|--------|-------|
| 2.1 | Удалить пакет | `internal/tastequiz/` (whole dir) |
| 2.2 | Снять GET routes | `internal/transport/http/api/register.go` |
| 2.3 | Снять POST routes | `internal/transport/http/api/register_writes.go` |
| 2.4 | Удалить handlers (can-play, session, knowledge, invites) | `handlers_yearrecap_taste_feed.go` |
| 2.5 | Удалить create session / answer / abandon / batch / invite handlers + inline SQL | `handlers_parity.go` |
| 2.6 | Обновить manifest allowlist | `routes_manifest_test.go` |
| 2.7 | Benchmark context без taste-quiz paths | `internal/benchmark/getendpoints/context.go` |
| 2.8 | Grep `apps/backend-go` — ноль ссылок на taste quiz | repo |

### Phase 3 — Worker & jobs
| # | Action | Files |
|---|--------|-------|
| 3.1 | Удалить const task type | `internal/jobs/types.go` |
| 3.2 | Убрать mux registration | `internal/worker/telegram_tasks.go` |
| 3.3 | Удалить `RunDeliverTasteQuizCompleteNotification` и helpers | `internal/telegram/engagement/tasks.go` |

### Phase 4 — Frontend removal
| # | Action | Files |
|---|--------|-------|
| 4.1 | Удалить routes + lazy pages | `routes.tsx`, `pages/TasteQuiz*.tsx` |
| 4.2 | Удалить feature folder | `components/tasteQuiz/**` |
| 4.3 | Удалить API, types, hooks, query keys, accuracy color | `api/`, `hooks/`, `lib/` |
| 4.4 | Убрать play CTA / knowledge props | `PublicProfilePage.tsx`, `ProfilePage.tsx` |
| 4.5 | Stats: убрать teaser, `showTasteQuizTeaser`, imports | `ProfileStatsPanel.tsx`, `ProfileStatsTab.tsx`, call sites |
| 4.6 | Comments & feed: badges provider, batch hooks | `Comment*`, `Feed*`, `EngagementCommentsRow`, `FeedAuthorBadgesProvider`, `useFeedCardAuthorBadges` |
| 4.7 | Film/card/catalog/news detail: taste quiz imports | respective pages |
| 4.8 | Deep link: drop `tq` parsers/builders + tests | `miniAppCardDeepLink.ts`, `__tests__/` |
| 4.9 | `feedVisibleAuthorIds` / tests if quiz-only | `lib/feedVisibleAuthorIds.ts` |
| 4.10 | `ProfileHeader`: remove knowledge badge props | `ProfileHeader.tsx` |

### Phase 5 — Tests & seeds
| # | Action | Files |
|---|--------|-------|
| 5.1 | Убрать quiz seed SQL | `tests/integration/support/seed_feed_taste_year.go` |
| 5.2 | Переписать/удалить quiz-dependent assertions | `get_yearrecap_taste_feed_test.go` |
| 5.3 | `make backend-test` | Docker |
| 5.4 | `npm run lint && npm run build` | `apps/frontend` |

### Phase 6 — Docs & closeout
1. `docs/features/remove-taste-quiz.md` (removed product summary + migration note).
2. Archive/update `docs/features/taste-quiz-guess-rating.md` → status removed, link to remove slug.
3. Patch cross-refs in `profile-feed-ui-trim.md`, `watch-ux-social-provider-slices.md` where they say «taste-quiz routes kept».
4. Design spec status → `implemented`.
5. `result.md`, BACKLOG shipped row, action-log fragment; HOT только при promote workflow.

## Verification checklist
- [ ] `rg 'taste-quiz|tastequiz|taste_quiz' apps/` — только docs/migration Down или ноль в product code
- [ ] `make backend-test`
- [ ] `cd apps/frontend && npm run lint && npm run build`
- [ ] Manual: public profile без «Угадать вкус»; stats community без quiz block; comment author без `(72%)`; `startapp=tqfoo` не крашит app

## Risk notes
- Старые Telegram ссылки `startapp=tq…` станут no-op (fallback route) — принято продуктом.
- Pending Asynq jobs с типом `deliver_taste_quiz_complete_notification` после deploy нужно drain или игнорировать (handler удалён) — задокументировать в `result.md`.
