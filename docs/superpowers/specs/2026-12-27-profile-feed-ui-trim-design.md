# Profile & feed UI trim — design

**Date:** 2026-12-27
**Status:** implemented
**Feature slug:** `profile-feed-ui-trim`

Упрощаем профиль и шапку глобальной ленты: убираем bio из продукта и БД, снимаем дублирующий taste-quiz CTA с основного профиля, убираем поясняющие подзаголовки под вкладками ленты и социальные watchlist-блоки с вкладки «Позже» своего профиля. Backend endpoints `watchlist/overlaps`, `evening-for-two` и баннеры overlap на страницах фильмов/карточек **сохраняются**.

---

## 1. Context

- **Профиль:** `ProfilePage` показывал bio и кнопку «Пригласить угадать»; taste-quiz уже имеет `/taste-quiz/invite`, `/taste-quiz/stats` и deep links.
- **Bio:** `PATCH /api/me/profile` принимал `bio`; колонка `"user".bio varchar(500)`; поле в `MyProfile` / `PublicProfile` JSON.
- **Лента:** `FeedPage` рендерил `PageHeader` `subtitle` с разным текстом для **Все**, **Не видел** (с учётом `excludeNews`) и **Новости** — дублирует `docs/features/media-news-rss-feed.md`.
- **Позже:** `ProfileWatchlistPanel` при `showOverlapSection` монтировал `EveningForTwoSection` и `WatchlistOverlapSection` с заголовком «Оба хотите посмотреть»; overlap на деталях фильма — `WatchlistOverlapAnchorBanner`.

Продуктовое решение: меньше шума на профиле и в sticky chrome ленты; социальные подсказки watchlist — контекстно на title pages, не списком на профиле.

---

## 2. Goals

1. Удалить **bio** end-to-end: UI, TS types, API JSON, PATCH handler, sqlc row, goose `DROP COLUMN bio`.
2. Убрать **«Пригласить угадать»** с `ProfilePage` only; маршруты taste-quiz без изменений.
3. Убрать **subtitle** под сегментами ленты на `FeedPage`; вкладки и exclude-news toggle без изменений.
4. Убрать **«Вечер на двоих»** и **«Оба хотите посмотреть»** с вкладки «Позже» своего профиля; сохранить overlap/evening HTTP API и anchor banners.
5. Обновить устаревшие product docs, не ломая описание film-level overlap.

**Non-goals:** удаление overlap/evening backend; изменение логики taste-quiz; правки HOT при постановке в BACKLOG.

---

## 3. Architecture

```mermaid
flowchart LR
  subgraph removed [Removed from UX]
    BioUI[Profile bio + edit textarea]
    InviteCTA[Profile invite button]
    FeedSub[Feed tab subtitles]
    ProfBlocks[Evening + overlap list on profile watchlist]
  end
  subgraph kept [Unchanged]
    TQ[taste-quiz routes + invite API]
    APIo[GET overlaps / evening-for-two]
    Banner[WatchlistOverlapAnchorBanner on film/card pages]
  end
  removed -.->|no API delete| kept
```

| Surface | Before | After |
|---------|--------|--------|
| `ProfilePage` | bio, invite CTA, watchlist social blocks | header + tabs only; watchlist grid |
| `ProfileEditPage` | display name + bio | display name only |
| Public profile JSON | `bio` optional | ключ отсутствует |
| `FeedPage` header | tabs + subtitle paragraph | tabs only |
| Film detail | overlap banner | unchanged |

---

## 4. Bio removal

### 4.1 API contract

| Endpoint | Change |
|----------|--------|
| `GET /api/me/profile` | Response object **must not** include `"bio"`. |
| `GET /api/users/...` (public profile) | Same. |
| `PATCH /api/me/profile` | Body: `display_name` only; unknown `bio` in JSON **ignored** (no error). |

### 4.2 Database

- Migration `20261227010000_drop_user_bio.sql`:
  - `-- +goose Up`: `ALTER TABLE "user" DROP COLUMN IF EXISTS bio;`
  - `-- +goose Down`: re-add `varchar(500)` nullable (data not restored).
- Refresh `db/schema.sql` after migrate policy used in repo.

### 4.3 sqlc

- `GetUserProfileRowByID` in `db/queries/profile.sql`: drop `bio` from SELECT list.
- Regenerate: `make backend-sqlc`.

### 4.4 Domain

- Remove `Bio` field from `internal/profile` structs and mapping from `db.GetUserProfileRowByID`.

---

## 5. Profile UI

### 5.1 Taste-quiz invite CTA

- **Remove:** `Button` navigate `/taste-quiz/invite` on `ProfilePage`.
- **Keep:** `TasteQuizStatsPage` link to `/taste-quiz/invite`; `TasteQuizInvitePage`; router paths in `routes.tsx`; `tasteQuizApi` invite create/resolve.
- **Copy:** `TasteQuizStatsPage` tab empty string — без упоминания кнопки на профиле.

### 5.2 Watchlist «Позже» (own profile)

- **Remove:** imports and render of `EveningForTwoSection`, `WatchlistOverlapSection`; prop `showOverlapSection`.
- **Delete** frontend-only modules tied exclusively to profile evening UI: `EveningForTwoSection.tsx`, `eveningForTwoApi.ts` (API remains on server for future/other surfaces).
- **Keep:** `ProfileWatchlistPanel` add button, poster grid, empty states.

### 5.3 Public profile

- Remove conditional bio paragraph only.

---

## 6. Feed UI

Remove `PageHeader` prop:

```tsx
subtitle={<p className="mt-2 ...">...</p>}
```

Tab labels remain `Все`, `Не видел`, `Новости`. Empty states inside `main` (e.g. «Пока нет новостей») **unchanged**.

---

## 7. Frontend touchpoints

| Area | File(s) |
|------|---------|
| Own profile | `pages/ProfilePage.tsx` |
| Edit | `pages/ProfileEditPage.tsx` |
| Public | `pages/PublicProfilePage.tsx` |
| Feed chrome | `pages/FeedPage.tsx` |
| Watchlist panel | `components/profile/ProfileWatchlistPanel.tsx` |
| Types/client | `api/profileTypes.ts`, `api/profileApi.ts` |
| Taste quiz copy | `pages/TasteQuizStatsPage.tsx` |
| Dead code | delete `EveningForTwoSection.tsx`, `eveningForTwoApi.ts` |

**Preserve:** `WatchlistOverlapSection.tsx` exports used by `FilmDetailPage`, `CatalogDetailPage`, `MovieCardDetailPage` (`WatchlistOverlapAnchorBanner`).

---

## 8. Backend touchpoints

| Area | File(s) |
|------|---------|
| Profile queries | `db/queries/profile.sql`, generated `profile.sql.go` |
| Handlers | `handlers_writes.go` (`handlePatchProfile`) |
| Domain | `internal/profile/*.go` |
| Migration | `db/migrations/20261227010000_drop_user_bio.sql` |
| Schema | `db/schema.sql` |

**No changes** to watchlist overlap/evening route handlers or sqlc for those endpoints.

---

## 9. Tests

| Case | Layer | File / command |
|------|--------|----------------|
| `GET /api/me/profile` has no `bio` key | integration | `get_me_profile_no_bio_test.go` |
| `PATCH` with legacy `bio` still updates display_name | integration | same |
| Public profile JSON has no `bio` | integration | add/extend in profile integration package |
| Overlaps / evening-for-two still 200 | integration | existing watchlist tests |
| Frontend compile | CI local | `npm run lint && npm run build` |

Run integration via Docker: `make backend-test-one target=./apps/backend-go/tests/integration/get_me_profile_no_bio_test.go`.

---

## 10. Documentation updates (closeout)

- `docs/features/watch-ux-social-provider-slices.md` — P2 profile UI bullets: note removal from profile «Позже»; APIs + film detail remain.
- `docs/features/social-depth-pack.md` — profile «Ещё хотят посмотреть» section retired on profile tab.
- Ship doc: `docs/features/profile-feed-ui-trim.md`.

---

## 11. Out of scope

- Dropping `GET /api/me/watchlist/evening-for-two` or overlaps endpoints.
- Removing overlap banners from title pages.
- Changing achievement/gamification or heatmap placement.
- HOT promotion (workflow-driven).

---

## 12. Risks

| Risk | Mitigation |
|------|------------|
| Stale sqlc still selects `bio` | Mandatory `make backend-sqlc` in DoD |
| Orphan `EveningForTwoSection` import | `npm run build` |
| Docs claim profile blocks still exist | Update watch-ux / social-depth-pack on closeout |
| Legacy PATCH clients send `bio` | Ignore field; integration test |

---

## References

- `.cursor/features/profile-feed-ui-trim/feature.md`
- `.cursor/active/profile-feed-ui-trim/plan.md`
- `docs/features/media-news-rss-feed.md` (tab semantics)
- `docs/features/watch-ux-social-provider-slices.md`
