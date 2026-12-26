# Implementation Plan

## Feature
- Slug: `profile-feed-ui-trim`
- Source spec: `.cursor/features/profile-feed-ui-trim/feature.md`
- Design: `docs/superpowers/specs/2026-12-27-profile-feed-ui-trim-design.md`

## Goal
- Desired outcome: Профиль и лента визуально проще; `bio` полностью выведено из продукта и схемы; taste-quiz invite и watchlist overlap/evening **API** сохранены; overlap UI только на страницах фильмов/карточек.

## Assumptions
- Часть UI/backend-правок может уже лежать в рабочем дереве без коммита — план сверяется с `git diff` перед merge-ready.
- Клиенты mini app не зависят от поля `bio` (нет внешних контрактов).
- `WatchlistOverlapAnchorBanner` остаётся в `WatchlistOverlapSection.tsx`; list-компонент `WatchlistOverlapSection` после снятия с профиля можно удалить как dead code в отдельном коммите внутри той же фичи.

## Step-by-Step Plan

### Phase 0 — Baseline
1. Прочитать design spec и `feature.md`; убедиться, что slug не в HOT (только BACKLOG / `active/`).
2. `git status` / `git diff` — зафиксировать в `progress.md`, что уже сделано во frontend/backend.

### Phase 1 — Frontend profile & feed (UI only)
| # | Action | Files |
|---|--------|-------|
| 1.1 | Убрать CTA «Пригласить угадать» с `ProfilePage` | `apps/frontend/src/pages/ProfilePage.tsx` |
| 1.2 | Убрать bio block + поля из `toPublicShape` | `ProfilePage.tsx`, `ProfileEditPage.tsx`, `PublicProfilePage.tsx` |
| 1.3 | Убрать textarea «О себе», state `bio`, PATCH field | `ProfileEditPage.tsx` |
| 1.4 | Удалить `bio` из `MyProfile` / `PublicProfile` / `patchMyProfile` types | `apps/frontend/src/api/profileTypes.ts`, `apps/frontend/src/api/profileApi.ts` |
| 1.5 | Почистить заглушки `bio: null` в тестовых/вспомогательных объектах | `ShareFollowersPicker.tsx`, `TasteQuizKnowledgeList.tsx`, `MutualWatch*Picker.tsx` (по grep) |
| 1.6 | Убрать `PageHeader` subtitle под feed tabs | `apps/frontend/src/pages/FeedPage.tsx` |
| 1.7 | Убрать `EveningForTwoSection` + `WatchlistOverlapSection` из панели «Позже»; prop `showOverlapSection` | `ProfileWatchlistPanel.tsx`, `ProfilePage.tsx` (call site) |
| 1.8 | Удалить `EveningForTwoSection.tsx`, `eveningForTwoApi.ts`; убрать `EveningForTwoPick` type если не нужен | `apps/frontend/src/components/watchlist/`, `apps/frontend/src/api/` |
| 1.9 | Обновить empty copy taste-quiz stats (без отсылки к кнопке профиля) | `TasteQuizStatsPage.tsx` |

### Phase 2 — Backend profile без bio
| # | Action | Files |
|---|--------|-------|
| 2.1 | Убрать `Bio` из domain structs и mappers | `internal/profile/my_profile.go`, `public.go`, `types.go` |
| 2.2 | `PATCH` profile: body и SQL без `bio` | `internal/transport/http/api/handlers_writes.go` |
| 2.3 | sqlc: `GetUserProfileRowByID` SELECT без `bio` | `db/queries/profile.sql` → `make backend-sqlc` |
| 2.4 | Goose: `DROP COLUMN IF EXISTS bio` | `db/migrations/20261227010000_drop_user_bio.sql` |
| 2.5 | Обновить `db/schema.sql` (колонка `bio` удалена) | `db/schema.sql` |
| 2.6 | Grep `apps/backend-go` на `bio` — ноль в продукта; только migration Down | repo grep |

### Phase 3 — Tests
| # | Action | Files |
|---|--------|-------|
| 3.1 | Integration: `GET /api/me/profile` без ключа `bio` | `tests/integration/get_me_profile_no_bio_test.go` |
| 3.2 | Integration: `PATCH` с legacy `bio` игнорируется | same file |
| 3.3 | Добавить public profile JSON без `bio` (slug/id route) | new or extend integration test |
| 3.4 | Регрессия: overlaps + evening-for-two routes | existing tests in `get_collections_gate_watchlist_test.go` or dedicated files |
| 3.5 | Frontend: lint + build (no new unit tests required unless eslint surfaces dead imports) | `npm run lint`, `npm run build` |

### Phase 4 — Dead code hygiene (optional same PR)
1. Если `WatchlistOverlapSection` (list) без импортов — удалить export и оставить `WatchlistOverlapAnchorBanner` + helpers в том же файле (или split file).
2. Обновить product docs: снять упоминание profile blocks в P2 sections.

### Phase 5 — Closeout (после implement)
1. `result.md`, `docs/features/profile-feed-ui-trim.md`.
2. Design spec status → `implemented`.
3. BACKLOG → Shipped row; promote/evict по workflow при необходимости.
4. Action-log fragment в `.cursor/memory/logs/`.

## Files Expected To Change
- `apps/frontend/src/pages/ProfilePage.tsx`
- `apps/frontend/src/pages/ProfileEditPage.tsx`
- `apps/frontend/src/pages/PublicProfilePage.tsx`
- `apps/frontend/src/pages/FeedPage.tsx`
- `apps/frontend/src/pages/TasteQuizStatsPage.tsx`
- `apps/frontend/src/components/profile/ProfileWatchlistPanel.tsx`
- `apps/frontend/src/api/profileTypes.ts`
- `apps/frontend/src/api/profileApi.ts`
- `apps/backend-go/db/queries/profile.sql`
- `apps/backend-go/internal/platform/db/profile.sql.go` (generated)
- `apps/backend-go/db/migrations/20261227010000_drop_user_bio.sql`
- `apps/backend-go/db/schema.sql`
- `apps/backend-go/internal/profile/*.go`
- `apps/backend-go/internal/transport/http/api/handlers_writes.go`
- `apps/backend-go/tests/integration/get_me_profile_no_bio_test.go`
- `docs/features/watch-ux-social-provider-slices.md`
- `docs/features/social-depth-pack.md`

## Verification Plan
- Commands:
  - `make backend-sqlc`
  - `make migrate` (local/dev compose)
  - `make backend-test-one target=./apps/backend-go/tests/integration/get_me_profile_no_bio_test.go`
  - `make backend-test` (full before merge-ready)
  - `cd apps/frontend && npm run lint && npm run build`
- Manual checks:
  - `/profile` — нет invite CTA и bio; «Позже» без evening/overlap blocks.
  - `/profile/edit` — только display name.
  - Чужой профиль — без bio.
  - `/` feed — три таба, нет серого подзаголовка под табами; exclude-news toggle работает.
  - Film detail — overlap banner при наличии данных.
  - `/taste-quiz/invite` — открывается.

## Risks And Mitigations
- Risk: Старые клиенты шлют `bio` в PATCH.
  - Mitigation: Игнорировать поле; тест `TestPatchMeProfileIgnoresLegacyBioField`.
- Risk: Пропущенный `bio` в sqlc после ручной правки query.
  - Mitigation: Обязательный `make backend-sqlc` + compile + integration tests.
- Risk: Удаление `EveningForTwoSection` ломает импорт.
  - Mitigation: `npm run build` и grep импортов перед closeout.
