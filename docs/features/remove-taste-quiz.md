# Remove taste quiz

**Feature slug:** `remove-taste-quiz`
**Status:** shipped

Полное удаление мини-игры **«Угадай вкус»** (guess ratings, knowledge %, invites, сессии, Telegram complete DM, deep link `startapp=tq…`). Социальный слой **[profile taste match](profile-taste-match.md)** (взвешенный `score_v2`, breakdown, блок **«Похожие профили»** / `social.taste_peers` на stats) **сохранён**.

## Что снято

### Frontend

- Маршруты `/taste-quiz/*` и lazy-страницы (play, invite, stats).
- Каталог `src/components/tasteQuiz/**`, API `tasteQuizApi.ts` / `tasteQuizTypes.ts`, hooks и query keys.
- Knowledge badge в ленте, комментариях, каталоге, профилях; CTA «Угадать вкус» на чужом профиле; stats teaser и ссылки на quiz stats.
- Парсинг/сборка Telegram deep link `tq` в `miniAppCardDeepLink.ts`; `FeedAuthorBadgesProvider` больше не батчит quiz knowledge.

### Backend & worker

- Пакет `internal/tastequiz/` и все HTTP handlers `/api/taste-quiz/*` (регистрация в `register.go` / `register_writes.go`, parity stubs).
- sqlc: удалены `db/queries/taste_quiz.sql`, `taste_quiz.sql.go`; taste-quiz выборки убраны из `benchmark.sql`.
- Worker: `deliver_taste_quiz_complete_notification` и тип задачи сняты с mux.
- Профиль: поля knowledge quiz убраны из ответов `my_profile` / public profile types.

### База данных

- Goose `20261227020000_drop_taste_quiz.sql`: `DROP TABLE` для `taste_quiz_session_card`, `taste_quiz_session`, `taste_quiz_invite`, `taste_quiz_pair_progress`; `schema.sql` синхронизирован (41 таблица в integration bootstrap).

### Year recap & тесты

- Интеграционные сценарии, завязанные только на quiz API/seed, удалены или упрощены (`get_yearrecap_taste_feed_test.go`, `seed_feed_taste_year.go`).
- Поле `social.quiz_knowledge` в year recap JSON по-прежнему может быть `null` (контракт без quiz-данных).

## Что осталось

- `internal/profile/taste_peers.go`, `TastePeerItem`, `TasteMatchBreakdown`, `GET /api/users/:id/stats` → `social.taste_peers`.
- UI: `SocialTastePeers` в `ProfileStatsPanel` / `ProfileStatsCharts.tsx`.
- Документация: [profile-taste-match.md](profile-taste-match.md).

## Заменённые фичи

- [taste-quiz-guess-rating.md](taste-quiz-guess-rating.md) — **removed** (историческая спецификация игры).
- [taste-knowledge-badge-everywhere.md](taste-knowledge-badge-everywhere.md) — **removed** (accuracy % в UI).

## Проверка

```bash
make backend-build
make backend-lint
make backend-test-one target=./tests/integration/get_yearrecap_taste_feed_test.go
cd apps/frontend && npm run lint && npm run build && npm test
```

Grep `apps/` на `taste-quiz`, `TasteQuiz`, `tastequiz`, `taste_quiz` — единственное ожидаемое совпадение: `apps/backend-go/db/migrations/20261227020000_drop_taste_quiz.sql` (down-скрипт с именами таблиц).

## Связанные документы

- Design: `docs/superpowers/specs/2026-12-27-remove-taste-quiz-design.md`
- Trim (раньше оставлял quiz routes): [profile-feed-ui-trim.md](profile-feed-ui-trim.md)
