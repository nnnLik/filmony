# Remove taste quiz — design

**Date:** 2026-12-27
**Status:** implemented
**Feature slug:** `remove-taste-quiz`

Полностью выводим из Filmony мини-игру **taste quiz** (угадывание оценок друга по карточкам, knowledge edge, invites, сессии, Telegram DM при завершении, deep link `startapp=tq…`). **Сохраняем** взвешенный **taste match**, список **похожих профилей / taste peers** и social insights на stats (`score_v2`, `breakdown`) — отдельный продуктовый слой, не зависящий от таблиц quiz.

Контекст: `profile-feed-ui-trim` уже убрал invite CTA с своего профиля; эта фича снимает оставшиеся surfaces и backend целиком.

---

## 1. Context

| Area | Today (taste quiz) | After removal |
|------|-------------------|---------------|
| Product | «Угадай вкус», `/taste-quiz/*`, knowledge % в UI | Нет игры и knowledge UI |
| API | `/api/taste-quiz/*` (9 операций) | Endpoints отсутствуют → 404 на старых клиентах |
| DB | 4 таблицы `taste_quiz_*` | Dropped |
| Worker | `tasks.telegram_engagement.deliver_taste_quiz_complete_notification` | Unregistered |
| Taste match | `GET /api/me/stats` social peers | **Unchanged** |

Историческая документация: `docs/features/taste-quiz-guess-rating.md`, `docs/superpowers/specs/2026-07-23-taste-quiz-guess-rating-design.md`.

---

## 2. Goals & non-goals

### Goals
1. Удалить все пользовательские entrypoints quiz (профиль, stats teaser, comment badges, feed author badges, router).
2. Удалить HTTP API prefix `/api/taste-quiz` и пакет `internal/tastequiz`.
3. Удалить sqlc domain `taste_quiz.sql`, generated code, модели в `models.go`.
4. Goose migration: drop `taste_quiz_session_card`, `taste_quiz_session`, `taste_quiz_invite`, `taste_quiz_pair_progress`.
5. Удалить Telegram complete job и enqueue при завершении сессии.
6. Убрать парсинг/сборку deep link `tq` в mini-app bootstrap.

### Non-goals
- Удаление или изменение логики **ComputeWeightedTasteMatch** / `internal/profile/taste_peers.go`.
- Удаление `taste_match_top` из year recap JSON (остаётся массив; может быть пустым).
- Миграция пользовательских данных quiz (таблицы drop с потерей истории).
- Правки HOT при постановке в BACKLOG.

---

## 3. Architecture (before → after)

```mermaid
flowchart TB
  subgraph remove [Removed]
    TQ_UI[Taste quiz pages + components]
    TQ_API["/api/taste-quiz/*"]
    TQ_DOM[internal/tastequiz]
    TQ_DB[(taste_quiz_* tables)]
    TQ_W[Telegram complete job]
    TQ_DL[startapp=tq deep link]
  end
  subgraph keep [Kept]
    TM[Taste match / taste peers on stats]
    STATS[Profile stats API]
    YR[Year recap social.taste_match_top]
  end
  remove -.->|no dependency| keep
```

---

## 4. Database

### 4.1 Tables to drop (production names)

| Table | Role |
|-------|------|
| `taste_quiz_session_card` | Per-card guesses in a session (FK → session, user_card) |
| `taste_quiz_session` | Active/completed session guesser→owner |
| `taste_quiz_invite` | Invite tokens for push deep links |
| `taste_quiz_pair_progress` | Cumulative knowledge (points_sum, attempts) per pair |

**Drop order (Up):** `taste_quiz_session_card` → `taste_quiz_session` → `taste_quiz_invite` → `taste_quiz_pair_progress` (children before parents; pair_progress independent of session).

### 4.2 Migration file

- Path: `apps/backend-go/db/migrations/20261227120000_drop_taste_quiz_tables.sql`
- **Up:**
  - `DROP TABLE IF EXISTS taste_quiz_session_card;`
  - `DROP TABLE IF EXISTS taste_quiz_session;`
  - `DROP TABLE IF EXISTS taste_quiz_invite;`
  - `DROP TABLE IF EXISTS taste_quiz_pair_progress;`
- **Down:** recreate four tables, indexes, checks, and FKs matching pre-drop `schema.sql` (empty tables; no data restore).

### 4.3 sqlc

- Delete `apps/backend-go/db/queries/taste_quiz.sql`.
- Remove taste-quiz-related queries from `apps/backend-go/db/queries/benchmark.sql` (currently sample rows from `taste_quiz_session` / `taste_quiz_invite`).
- Run `make backend-sqlc`; delete `taste_quiz.sql.go`; remove unused structs (`TasteQuizSession`, etc.) from generated `models.go` if still present after regen.
- Update `db/queries/README.md` row for `taste_quiz.sql`.
- Refresh `apps/backend-go/db/schema.sql` after migrate policy used in repo.

---

## 5. Backend HTTP API (removed surface)

All routes below **must be unregistered**; handlers and tests deleted.

### 5.1 GET (`register.go`)

| Path | Handler (current) |
|------|-------------------|
| `/api/taste-quiz/can-play` | `handleTasteQuizCanPlay` |
| `/api/taste-quiz/sessions/{session_id}` | `handleTasteQuizSession` |
| `/api/taste-quiz/knowledge` | `handleTasteQuizKnowledge` |
| `/api/taste-quiz/invites/{token}` | `handleTasteQuizInvite` |

### 5.2 POST (`register_writes.go`)

| Path | Handler (current) |
|------|-------------------|
| `/api/taste-quiz/sessions` | `handleCreateTasteQuizSession` |
| `/api/taste-quiz/sessions/{session_id}/answers` | `handleSubmitTasteQuizAnswer` |
| `/api/taste-quiz/sessions/{session_id}/abandon` | `handleAbandonTasteQuiz` |
| `/api/taste-quiz/knowledge/batch` | `handleTasteQuizKnowledgeBatch` |
| `/api/taste-quiz/knowledge/batch-as-guesser` | `handleTasteQuizKnowledgeBatchGuesser` |
| `/api/taste-quiz/invites` | `handleCreateTasteQuizInvite` |

### 5.3 Handler file map

| File | Action |
|------|--------|
| `handlers_yearrecap_taste_feed.go` | Remove taste-quiz-only handlers; keep year recap / feed handlers that remain |
| `handlers_parity.go` | Remove taste-quiz POST block (inline SQL + `tastequiz` import + enqueue on complete) |
| `routes_manifest_test.go` | Remove four GET manifest probe paths |

### 5.4 Domain package

Delete entire directory: `apps/backend-go/internal/tastequiz/` (`can_play.go`, `session.go`, `knowledge.go`, `invite.go`, `batch.go`, `pgconv.go`, errors).

### 5.5 Benchmark parity

`internal/benchmark/getendpoints/context.go` — remove taste-quiz endpoint entries from benchmark context lists.

---

## 6. Worker & Telegram

| Artifact | Action |
|----------|--------|
| `jobs.TypeTelegramDeliverTasteQuizComplete` (`tasks.telegram_engagement.deliver_taste_quiz_complete_notification`) | Delete constant |
| `internal/worker/telegram_tasks.go` | Remove `mux.HandleFunc` for above type |
| `internal/telegram/engagement/tasks.go` | Delete `RunDeliverTasteQuizCompleteNotification` |
| `handlers_parity.go` submit-answer path | Remove `enqueue(..., TypeTelegramDeliverTasteQuizComplete, ...)` |

**Operational note:** in-flight Asynq tasks with the old type name will fail after worker deploy (no handler). Acceptable; optional one-time Redis queue purge documented in `result.md`.

---

## 7. Frontend

### 7.1 Router (`routes.tsx`)

Remove lazy imports and routes:

| Path | Page |
|------|------|
| `/taste-quiz/play/:ownerId` | `TasteQuizPlayPage` |
| `/taste-quiz/invite` | `TasteQuizInvitePage` |
| `/taste-quiz/invite/:inviteToken` | `TasteQuizInviteLandingPage` |
| `/taste-quiz/stats` | `TasteQuizStatsPage` |

Delete page files under `apps/frontend/src/pages/TasteQuiz*.tsx`.

### 7.2 Components & modules (delete)

- `apps/frontend/src/components/tasteQuiz/**` (screens, badge, gate, follow banner, knowledge list, etc.)
- `apps/frontend/src/api/tasteQuizApi.ts`, `tasteQuizTypes.ts`
- `apps/frontend/src/hooks/useTasteQuizCanPlay.ts`, `useTasteQuizKnowledgeOfUsers.ts`, `useTasteQuizKnowledgeBatch.ts`, `useTasteQuizSession.ts`
- `apps/frontend/src/lib/tasteQuizQueryKeys.ts`, `tasteQuizAccuracyColor.ts`

### 7.3 Surfaces to clean (keep file, remove quiz wiring)

| Surface | Removal |
|---------|---------|
| `PublicProfilePage` | «Угадать вкус» / navigate to play; `useTasteQuizCanPlay` |
| `ProfileStatsPanel` / `ProfileStatsTab` | `showTasteQuizTeaser`, knowledge list, link `/taste-quiz/stats` |
| `ProfileHeader` | `TasteQuizCommentAuthorBadge`, `knowledgeByOwnerId`, `showTasteQuizBadge` |
| `CommentThreadSection`, `CommentAuthorRow`, `CommentListItem`, `CommentThreadList` | Knowledge batch props and `%` suffix |
| `FeedCard`, `FeedPostCard`, `EngagementCommentsRow`, inline comment panels | Author knowledge badges |
| `FeedAuthorBadgesProvider`, `feedAuthorBadgesContext`, `useFeedCardAuthorBadges` | Remove if only used for quiz knowledge |
| `CommunityRatingsList`, film/card/catalog/news detail pages | Quiz badge hooks |
| `TasteQuizKnowledgeList` mock bio stubs in pickers | Already trimmed in profile-feed-ui-trim — delete with module |

### 7.4 Deep links (`miniAppCardDeepLink.ts`)

Remove:

- `parseMiniAppTasteQuizStartParam` (`/^tq([A-Za-z0-9_-]+)$/i`)
- `buildMiniAppTasteQuizDeepLink` / invite URL builder
- Branch in `resolveMiniAppStartParam` that returns `/taste-quiz/invite/{token}`

Update `apps/frontend/src/lib/__tests__/miniAppCardDeepLink.test.ts` — delete `tq` cases; ensure unknown `startapp=tqtoken` falls through to existing default (no throw).

**Product behavior:** legacy Telegram links with `startapp=tq…` open mini app without quiz landing (same as unrecognized param handling).

---

## 8. Taste match (explicitly kept)

| Item | Location | Action |
|------|----------|--------|
| Weighted taste match | `internal/profile/taste_peers.go`, social insights services | **No change** |
| API fields `score_v2`, `breakdown` | Profile stats JSON | **No change** |
| Frontend taste peers UI | Stats / similar profiles components | **No change** except removing quiz-only props if shared |
| Docs | `docs/features/profile-taste-match.md` | **No removal**; optional sentence that quiz knowledge badge is gone |

**Verification:** existing taste match integration/unit coverage (if any under Go) remains green; manual check that stats «Сообщество» still lists peers with scores without quiz teaser block.

---

## 9. Year recap & feed tests

| Item | Action |
|------|--------|
| `yearrecap/build.go` `social.quiz_knowledge` | Keep key; value stays `nil` |
| `apps/frontend/src/api/yearRecapTypes.ts` `quiz_knowledge` | Keep optional field for typing |
| `tests/integration/support/seed_feed_taste_year.go` | Remove `INSERT INTO taste_quiz_*` helpers |
| `tests/integration/get_yearrecap_taste_feed_test.go` | Remove assertions that depend on quiz tables or API |

---

## 10. Documentation

| Doc | Action |
|-----|--------|
| `docs/features/taste-quiz-guess-rating.md` | Header status → **removed**; link `docs/features/remove-taste-quiz.md` |
| `docs/features/remove-taste-quiz.md` | Create on closeout: rationale, dropped API list, migration id |
| `docs/features/profile-feed-ui-trim.md` | Update lines that say taste-quiz routes/API **kept** |
| `docs/features/watch-ux-social-provider-slices.md` | Remove quiz entrypoints if listed |
| Old superpowers taste-quiz spec | Leave archived; add one-line superseded-by note in remove doc |

---

## 11. Acceptance & verification

1. `make migrate` (Docker) applies drop migration.
2. `make backend-sqlc` — no `taste_quiz.sql.go`.
3. `make backend-test` — green.
4. `cd apps/frontend && npm run lint && npm run build` — green.
5. Grep product tree: no `internal/tastequiz`, no `/taste-quiz` routes, no `taste_quiz` in `db/queries/` (except migration Down).
6. Manual: чужой профиль без play CTA; комментарий без `(NN%)` knowledge; stats community without quiz list; taste peers visible.

---

## 12. Rollout

- Single deploy: API + worker + frontend + migration together (API without tables → 500 if migration lag; migrate first in runbook).
- No feature flag.
- Communicate: quiz removed; taste match remains; old `tq` links noop.

**Status after implementation:** set this document **Status** to `implemented` in closeout PR.
