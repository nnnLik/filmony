# Remove taste quiz (guess ratings)

## Metadata
- Feature slug: `remove-taste-quiz`
- Title: Full removal of taste quiz («Угадай вкус» / guess others' ratings)
- Status: `shipped`
- Author: r.makkhmudov
- Created at: 2026-12-27
- Priority: medium (removal / deprecation)
- Target area: frontend + backend-go + worker + DB

## Problem
- Продукт снимает мини-игру **taste quiz** (угадывание оценок владельца по 10 карточкам, knowledge %, invites, Telegram complete DM, `startapp=tq…`).
- После `profile-feed-ui-trim` на своём профиле уже нет invite CTA; игра, API, таблицы, бейджи в комментариях и stats teaser всё ещё в коде и БД.
- Дублирование социального слоя рядом с **taste match** (взвешенное сходство вкусов на `/stats`) — quiz больше не нужен.

## Goal
Полностью убрать taste quiz из Filmony: UI, маршруты, клиент, HTTP `/api/taste-quiz/*`, пакет `internal/tastequiz`, sqlc `taste_quiz.sql`, worker-задачу complete notification, четыре таблицы Postgres. **Сохранить** profile taste match, similar profiles / taste peers, social insights `score_v2` + `breakdown`.

## Scope

### In scope
- **DB:** goose `DROP TABLE` (порядок с FK): `taste_quiz_session_card`, `taste_quiz_session`, `taste_quiz_invite`, `taste_quiz_pair_progress`; обновить `db/schema.sql`; удалить `db/queries/taste_quiz.sql` и сгенерированный `taste_quiz.sql.go`; убрать taste-quiz выборки из `db/queries/benchmark.sql` + regenerate.
- **Backend domain:** удалить каталог `apps/backend-go/internal/tastequiz/`.
- **HTTP:** снять регистрацию всех `/api/taste-quiz/*` из `register.go`, `register_writes.go`; удалить handlers в `handlers_yearrecap_taste_feed.go` и inline parity в `handlers_parity.go`, связанные с quiz; обновить `routes_manifest_test.go` (удалить пути taste-quiz).
- **Worker:** удалить `jobs.TypeTelegramDeliverTasteQuizComplete`, mux в `internal/worker/telegram_tasks.go`, `RunDeliverTasteQuizCompleteNotification` в `internal/telegram/engagement/tasks.go` (и enqueue на session complete).
- **Benchmark/parity:** `internal/benchmark/getendpoints/context.go` — без taste-quiz endpoints.
- **Year recap:** payload `social.quiz_knowledge` остаётся в схеме JSON как `null` (уже так в `yearrecap/build.go`); убрать seed quiz rows из integration support, если тесты больше не нужны.
- **Frontend:** удалить страницы `/taste-quiz/*`, lazy imports в `routes.tsx`; удалить `src/components/tasteQuiz/**`, `tasteQuizApi.ts`, `tasteQuizTypes.ts`, hooks `useTasteQuiz*`, `tasteQuizQueryKeys.ts`, `tasteQuizAccuracyColor.ts`; убрать `FeedAuthorBadgesProvider` / knowledge batch wiring для quiz; убрать `TasteQuizKnowledgeBadge`, play CTA на `PublicProfilePage`, stats teaser и ссылки на `/taste-quiz/stats` в `ProfileStatsPanel` / `ProfileStatsTab`; очистить comments/feed/catalog компоненты от knowledge badge.
- **Deep links:** удалить `parseMiniAppTasteQuizStartParam`, `buildMiniAppTasteQuizDeepLink` и ветку `tq` в `resolveMiniAppStartParam`; обновить/удалить тесты в `miniAppCardDeepLink.test.ts`; legacy `startapp=tq…` ведёт в обычный fallback (home/feed), без отдельного экрана.
- **Docs:** пометить `docs/features/taste-quiz-guess-rating.md` как removed / supersede; обновить cross-refs (`profile-feed-ui-trim`, `watch-ux-social-provider-slices`, year-recap copy); design spec `docs/superpowers/specs/2026-12-27-remove-taste-quiz-design.md`.
- **Tests:** удалить или переписать integration, завязанные только на taste-quiz (`get_yearrecap_taste_feed_test.go` quiz часть, `seed_feed_taste_year.go` inserts); `make backend-test` + `npm run lint && npm run build` green.

### Out of scope
- **Profile taste match v2** (`docs/features/profile-taste-match.md`, `internal/profile/taste_peers.go`, `TastePeerItem`, `score_v2`, breakdown на stats API).
- **Similar profiles / social insights** без knowledge quiz.
- Watchlist overlaps, evening-for-two, feed mechanics unrelated to quiz.
- HOT.md update при постановке в BACKLOG (promote отдельно).

## Functional requirements (post-removal)
- [x] Нет маршрутов `/taste-quiz/*` в React router.
- [x] Нет запросов к `/api/taste-quiz/*`; manifest test не перечисляет эти paths.
- [x] Нет таблиц `taste_quiz_*` в схеме после миграции.
- [x] Нет import `internal/tastequiz` в backend-go.
- [x] Worker не регистрирует `deliver_taste_quiz_complete_notification`.
- [x] UI комментариев/ленты/профиля без knowledge % badge и без «Угадать вкус».
- [x] Stats «Сообщество» без taste-quiz teaser и без ссылки на stats quiz.
- [x] Taste match / похожие профили на stats работают как до удаления quiz.

## Acceptance criteria
- [x] Goose up на пустой/seed БД проходит; down восстанавливает таблицы (пустые) по spec.
- [x] `make backend-sqlc` после удаления `taste_quiz.sql`.
- [x] `make backend-test` green (integration harness via `backend-test-one` on year-recap package).
- [x] `cd apps/frontend && npm run lint && npm run build` green.
- [x] Closeout: `result.md`, `docs/features/remove-taste-quiz.md`, design spec status → `implemented`, BACKLOG → Shipped.

## Constraints
- Docker-first: `.cursor/tech.md`, `make backend-test`, `make migrate`.
- Design spec: `docs/superpowers/specs/2026-12-27-remove-taste-quiz-design.md` — полный, без TBD.
- Строится поверх незакоммиченного/закрытого `profile-feed-ui-trim` (invite CTA уже снят с своего профиля).

## References
- Prior ship: `docs/features/taste-quiz-guess-rating.md`, `docs/superpowers/specs/2026-07-23-taste-quiz-guess-rating-design.md`
- Keep: `docs/features/profile-taste-match.md`
- Plan: `.cursor/active/remove-taste-quiz/plan.md`
