# Feature Request Template

## Metadata
- Feature slug: `profile-feed-ui-trim`
- Title: Profile & feed UI trim (bio, invite CTA, feed subtitles, watchlist social blocks)
- Status: `implemented` (shipped; BACKLOG → Shipped; HOT unchanged)
- Author: r.makkhmudov
- Created at: 2026-12-27
- Priority: medium
- Target area: frontend + backend (profile column drop only)

## Problem
- What user/problem are we solving?
  1. На своём профиле лишняя кнопка **«Пригласить угадать»** дублирует вход с экранов taste-quiz; продукт хочет оставить маршруты `/taste-quiz/invite` и play/landing, но убрать CTA с основного профиля.
  2. Поле **bio / «О себе»** больше не используется: показывается в UI, уходит в JSON и PATCH, хранится в `"user".bio` без ценности для продукта.
  3. Под вкладками ленты **Все / Не видел / Новости** длинные подзаголовки занимают место в sticky chrome и дублируют документацию вкладок.
  4. На вкладке **Позже** своего профиля блоки **«Вечер на двоих»** и **«Оба хотите посмотреть»** перегружают экран; overlap и evening-for-two остаются на карточках фильмов и в API.
- Why is this important now?
  Упрощение профиля и шапки ленты перед дальнейшей работой над heatmap/stats; снижение поверхности API и схемы БД (bio).

## Scope
- In scope:
  - **Свой профиль (`ProfilePage`):** убрать кнопку «Пригласить угадать»; убрать отображение bio.
  - **Редактирование (`ProfileEditPage`):** убрать textarea «О себе» и поле из PATCH payload.
  - **Чужой профиль (`PublicProfilePage`):** убрать отображение bio (кнопка invite на чужом профиле не в scope — её нет).
  - **Типы/клиент:** `MyProfile`, `PublicProfile`, `patchMyProfile` — без `bio`.
  - **Backend:** `GET /api/me/profile`, `GET /api/users/{id}/profile` (и эквиваленты public profile) — без ключа `bio` в JSON; `PATCH /api/me/profile` — без приёма/обновления `bio`; goose-миграция `DROP COLUMN bio` на `"user"`; sqlc `GetUserProfileRowByID` без `bio`; `schema.sql` синхронизировать.
  - **Лента (`FeedPage`):** убрать `PageHeader` `subtitle` с пояснениями под сегментами **Все / Не видел / Новости** (переключатель «без новостей» и сами вкладки без изменений).
  - **Позже на своём профиле:** убрать `EveningForTwoSection` и `WatchlistOverlapSection` из `ProfileWatchlistPanel`; удалить неиспользуемый фронтовый модуль `EveningForTwoSection.tsx` и клиент `eveningForTwoApi.ts`, если после удаления нет call sites.
  - **Оставить без изменений:** маршруты taste-quiz (`/taste-quiz/invite`, invite token landing, play); `GET /api/me/watchlist/overlaps`, `GET /api/me/watchlist/evening-for-two`; `WatchlistOverlapAnchorBanner` на `FilmDetailPage`, `CatalogDetailPage`, `MovieCardDetailPage`; integration-тесты evening/overlaps на бэкенде.
  - **Копирайт:** `TasteQuizStatsPage` empty state не ссылаться на кнопку профиля (приглашение — через `/taste-quiz/invite` или stats CTA).
  - **Документация:** обновить `docs/features/watch-ux-social-provider-slices.md` и `docs/features/social-depth-pack.md` (профильные блоки сняты, API/banners остаются); design spec в `docs/superpowers/specs/`.
- Out of scope:
  - Удаление backend endpoints evening-for-two или watchlist overlaps.
  - Удаление `WatchlistOverlapSection.tsx` целиком, если в файле остаётся `WatchlistOverlapAnchorBanner` (допустима отдельная чистка мёртвого `WatchlistOverlapSection` list-компонента без call sites).
  - Изменения taste-quiz game logic, `/taste-quiz/stats` primary CTA «Пригласить угадать».
  - HOT.md (очередь через BACKLOG до promote).

## Functional Requirements
- [x] На `/profile` нет кнопки «Пригласить угадать»; `/taste-quiz/invite` открывается с stats/invite страниц.
- [x] Нигде в UI профиля нет bio; в edit нет поля «О себе».
- [x] Ответы profile API не содержат ключ `bio`; PATCH с `bio` не ломает сохранение `display_name` (legacy body игнорируется).
- [x] Колонка `"user".bio` удалена миграцией goose; `make backend-sqlc` после правки `profile.sql`.
- [x] `FeedPage` sticky header без subtitle под табами.
- [x] Вкладка «Позже» своего профиля — только add CTA и постер-грид; без «Вечер на двоих» и «Оба хотите посмотреть».
- [x] Film/catalog/card detail overlap banners по-прежнему рендерятся.

## Acceptance Criteria
- [x] Ручная проверка: профиль, edit, public profile, лента (три вкладки + toggle exclude news), film detail overlap banner.
- [x] `make backend-test-one target=./apps/backend-go/tests/integration/get_me_profile_no_bio_test.go` (и при необходимости public profile no-bio case) — green.
- [x] Существующие integration-тесты `watchlist/overlaps` и `evening-for-two` — green (регрессия API).
- [x] `cd apps/frontend && npm run lint && npm run build` — green.
- [x] `docs/features/profile-feed-ui-trim.md` и `result.md` на closeout; design spec status → implemented.

## Constraints
- Technical constraints:
  - Docker-first: `make backend-test`, `make backend-sqlc`, `make migrate` per `.cursor/tech.md`.
  - Design spec: `docs/superpowers/specs/2026-12-27-profile-feed-ui-trim-design.md`.
  - Не редактировать HOT при постановке в очередь (BACKLOG only).
- Product/design constraints:
  - Социальные watchlist-срезы остаются точечными (баннер на фильме), не на профильной вкладке «Позже».

## References
- Related issue/ticket: none
- Related files/modules:
  - `docs/superpowers/specs/2026-12-27-profile-feed-ui-trim-design.md`
  - `apps/frontend/src/pages/ProfilePage.tsx`
  - `apps/frontend/src/pages/ProfileEditPage.tsx`
  - `apps/frontend/src/pages/PublicProfilePage.tsx`
  - `apps/frontend/src/pages/FeedPage.tsx`
  - `apps/frontend/src/components/profile/ProfileWatchlistPanel.tsx`
  - `apps/frontend/src/components/watchlist/WatchlistOverlapSection.tsx`
  - `apps/backend-go/db/queries/profile.sql`
  - `apps/backend-go/db/migrations/20261227010000_drop_user_bio.sql`
  - `apps/backend-go/internal/profile/`
  - `apps/backend-go/internal/transport/http/api/handlers_writes.go`
  - `docs/features/watch-ux-social-provider-slices.md`
  - `docs/features/social-depth-pack.md`
