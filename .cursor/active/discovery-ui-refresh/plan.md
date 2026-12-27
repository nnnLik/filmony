# discovery-ui-refresh — implementation plan

**Spec:** `docs/superpowers/specs/2026-12-27-discovery-ui-refresh-design.md`
**Demo:** `personal-hub/demos/filmony-ui-concept/`
**Delivery:** один коммит в `master` (или одна MR), все проверки зелёные.

---

## Phase 0 — Prep (no product code)

1. Прочитать `.cursor/tech.md` (Docker, sqlc, migrate).
2. Убедиться, что в рабочей ветке уже смержены или учтены: `profile-feed-ui-trim`, `remove-taste-quiz`, `remove-collection-pins` (нет конфликтующих UI).
3. Создать `progress.md` в этой папке; логировать шаги.

---

## Phase 1 — Backend: schema + sqlc

| Step | Work |
|------|------|
| 1.1 | Миграция `user_hidden_feed_source`, `user_feed_dismissal`, `user_trailer_reminder`, `user_profile_showcase` (3 film_id) или JSON column on user settings |
| 1.2 | `db/queries/collections.sql`: `GetNextUnratedFilmInCollection`, `GetNextUnratedFilmsInCollection(limit)` |
| 1.3 | `db/queries/catalog.sql` (или films): following raters preview batch |
| 1.4 | `sqlc generate`; handlers в `internal/transport/http/api/` |
| 1.5 | Integration tests §10.1 — **сначала красные**, затем реализация |

**DoD:** `make backend-test` зелёный для новых тестов.

---

## Phase 2 — Backend: feed preferences & dismiss

| Step | Work |
|------|------|
| 2.1 | Service `HideFeedSourceService`, `DismissFeedItemService` |
| 2.2 | Feed list query исключает hidden sources + dismissals |
| 2.3 | Optional `feed_reason_lines` builder в feed assembler (media_news) |

---

## Phase 3 — Frontend: shared primitives

| Step | Work |
|------|------|
| 3.1 | `components/ui/FilterChipRow.tsx` + tests |
| 3.2 | `components/film/FilmDetailStickyBar.tsx` + `lib/filmDetailSticky.ts` |
| 3.3 | `lib/commentSpoilerFilter.ts` + tests |
| 3.4 | `lib/collectionProgressCopy.ts` (remaining, ETA string) + tests |
| 3.5 | API clients: `feedPreferencesApi.ts`, extend `collectionsApi.ts`, `catalogApi.ts` |

**DoD:** `npm test` для новых lib-файлов.

---

## Phase 4 — Frontend: screen by screen

Порядок (минимизация конфликтов):

1. **Collections** — `CollectionListItem`, previews, CTA → проверка next-film API.
2. **Film** — `MovieCardDetailPage` sticky + CTA + collection card + comment spoiler toggle + trailer remind.
3. **Feed** — `MediaNewsFeedCard`, preferences mutations, refetch feed cache.
4. **Search** — `SearchPage` layout + chips + `CatalogFilmsSection` avatars + long-press.
5. **Profile** — stats tiles, showcase editor, tab simplification.

После каждого экрана: `npm run lint -- --fix` на touched files.

---

## Phase 5 — Regression & polish

| Step | Work |
|------|------|
| 5.1 | Единый active state bottom nav (если затронут layout) |
| 5.2 | `routes_manifest_test.go` — новые routes |
| 5.3 | Обновить `docs/features/discovery-ui-refresh.md` |
| 5.4 | `result.md` + closeout log |

---

## Single-commit checklist (перед `git commit`)

```bash
make backend-test
cd apps/frontend && npm run lint && npm run build && npm test
```

- [ ] Нет `eslint-disable` без обоснования в PR-описании
- [ ] Все новые handler’ы в integration tests
- [ ] Все новые `lib/*` с unit tests
- [ ] Компонентные тесты для MediaNewsFeedCard и CollectionListItem (минимум happy path)
- [ ] Одна строка коммита: `feat: discovery ui refresh across feed, film, search, collections, profile`

---

## File touch list (expected)

**Backend:** `db/migrations/*`, `db/queries/*.sql`, `internal/collections/*.go`, `internal/feed/*` или `internal/medianews/*`, `handlers_*.go`, `register.go`, `tests/integration/*_test.go`

**Frontend:** `FeedPage.tsx`, `MediaNewsFeedCard.tsx`, `MovieCardDetailPage.tsx`, `SearchPage.tsx`, `CollectionListItem.tsx`, `ProfilePage.tsx`, `ProfileHeader.tsx`, `api/*.ts`, `lib/__tests__/*`

---

## Risk notes

- Если `min_following_rating` / `in_viewer_collections` слишком тяжёлые для одного коммита — ship с флагом `?advanced_filters=0` и чипы UI disabled с tooltip (но тесты на парсер URL всё равно).
- ETA коллекций v1: константа 7 фильмов/мес + TODO в `result.md` для stats-based rate.
