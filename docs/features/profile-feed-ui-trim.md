# Profile & feed UI trim

**Feature slug:** `profile-feed-ui-trim`
**Status:** shipped

Упрощение своего/чужого профиля, редактирования профиля и шапки глобальной ленты. Поле **bio** полностью выведено из UI, JSON API и БД. Социальные watchlist-срезы на вкладке **Позже** сняты с профиля; backend overlap / evening-for-two и баннеры на карточках фильмов сохранены.

## Что изменилось

### Профиль

- На **своём** `/profile` убрана кнопка **«Пригласить угадать»**. Последующее [удаление taste quiz](remove-taste-quiz.md) сняло все маршруты `/taste-quiz/*` и связанные CTA.
- Убрано отображение **«О себе»** на своём и чужом профиле; на `/profile/edit` — только display name.
- Вкладка **Позже** (`ProfileWatchlistPanel`): только add CTA и постер-грид; секции **«Вечер на двоих»** и **«Оба хотите посмотреть»** удалены.
- Удалены неиспользуемые `EveningForTwoSection.tsx` и `eveningForTwoApi.ts`.

### Лента

- У `FeedPage` убраны подзаголовки (`PageHeader` `subtitle`) под вкладками **Все / Не видел / Новости**. Переключатель «без новостей» и сами вкладки без изменений.

### API и схема

- `GET /api/me/profile` и публичный profile JSON — **без ключа `bio`**.
- `PATCH /api/me/profile` — без приёма/обновления `bio`; legacy `bio` в теле **игнорируется** (display name сохраняется).
- Goose-миграция `20261227010000_drop_user_bio.sql`: `DROP COLUMN bio` на `"user"`; `schema.sql` и sqlc `GetUserProfileRowByID` синхронизированы.

## Что осталось без изменений

- `GET /api/me/watchlist/overlaps`, `GET /api/me/watchlist/evening-for-two` и integration-тесты на бэкенде.
- `WatchlistOverlapAnchorBanner` на `FilmDetailPage`, `CatalogDetailPage`, `MovieCardDetailPage`.

## Проверка

```bash
make backend-build
make backend-lint
make backend-test-one target=./apps/backend-go/tests/integration/get_me_profile_no_bio_test.go
cd apps/frontend && npm run lint && npm run build
```

Ручная: `/profile`, `/profile/edit`, чужой профиль, лента (три вкладки + exclude news), film detail overlap banner.

## Связанные документы

- Design: `docs/superpowers/specs/2026-12-27-profile-feed-ui-trim-design.md`
- [Remove taste quiz](remove-taste-quiz.md) — полное снятие игры после trim
- [Watch UX & social slices](watch-ux-social-provider-slices.md) — overlap/evening API и film banners
