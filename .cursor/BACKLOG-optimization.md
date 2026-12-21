# BACKLOG — performance & optimization

Не HOT-фичи: техдолг по скорости и запросам к БД. Берётся в работу, когда пользователь явно просит оптимизацию или перед нагрузкой на каталог/профиль.

Связанный аудит: разговор 2026-12-21 (лента, каталог, профиль, React Query).

---

## P0 — жёсткий N+1 на HTTP (сделать первым)

### `opt-community-stats-entity-film-lists`

**Проблема:** на одной странице API (лимит ~20–50 фильмов) уходит **N отдельных** aggregate-запросов `AVG/COUNT` по `user_card` — по одному на каждый `film_id`.

**Где:**
- `apps/backend-go/internal/directors/films.go` — цикл `catalog.StatsForFilmID(ctx, pool, r.id)`
- `apps/backend-go/internal/genres/films.go` — то же
- `apps/backend-go/internal/franchises/films.go` — то же

**Сейчас один запрос** (`catalog/community_stats.go`):

```sql
SELECT AVG(rating), COUNT(*) FROM user_card
WHERE film_id = $1 AND is_planned IS FALSE AND rating >= 1
```

**Что сделать:**
1. Добавить sqlc-query (домен `catalog` или `films`, не дублировать логику третий раз):
   - имя в духе `ListCommunityFilmRatingStatsByFilmIDs` (уже есть аналог в `db/queries/collections.sql` — **переиспользовать тот же SQL**, вынести в общий файл, напр. `db/queries/catalog.sql`).
2. В `internal/catalog/community_stats.go` добавить `StatsForFilmIDs(ctx, pool, ids []int) map[int]CommunityStats` (округление avg как в `StatsForFilmID`).
3. В трёх `*/films.go`: собрать `film_id` со страницы → один батч → заполнить `CommunityAvgRating` / `RatingsCount` из map.
4. **Тесты:** integration на один из endpoints (director или genre films list): smoke + при желании assert количества round-trip (опционально через test harness).

**DoD:** один SQL `GROUP BY film_id` на страницу каталога; поведение JSON API без изменения полей.

**Эталон в репо:** `collections/list_films.go` + `ListCommunityFilmRatingStats`.

---

## P1 — профиль: много aggregate-запросов на страницу карточек

### `opt-community-stats-profile-cards`

**Проблема:** `attachCommunityFields` дедуплицирует `film_id`, но для **каждого уникального** id всё равно вызывает `StatsForFilmID` (+ для `catalog_item` отдельный `SELECT film_id FROM catalog_item`).

**Где:** `apps/backend-go/internal/profile/community.go` — `attachCommunityFields`, `statsForCatalogItem`.

**Что сделать:**
1. Пройти `items []UserCardItem`, собрать:
   - все `film_id` напрямую;
   - все `catalog_item_id` → один батч `SELECT id, film_id FROM catalog_item WHERE id = ANY($1)` (sqlc или узкий query в catalog).
2. Объединить film ids → `catalog.StatsForFilmIDs` (из P0).
3. Заполнить `filmStats` / `catalogStats` maps, второй проход — как сейчас `IsContrarian`.

**DoD:** страница профиля (20 карточек, 20 разных фильмов) — **1** community aggregate query (+ 1 catalog_item lookup при необходимости), не 20+.

**Затронутые callers:** `profile/list_cards.go` (и любой другой вызов `attachCommunityFields`).

---

## P2 — общий helper и консолидация sqlc

### `opt-catalog-stats-batch-api`

**Проблема:** батч community stats живёт только в collections sqlc; single-film — в Go string; entity lists — N single.

**Что сделать:**
1. Единый пакетный API: `StatsForFilmID` оставить thin wrapper над `StatsForFilmIDs([]int{id})`.
2. Перенести/продублировать query из `collections.sql` в нейтральный `catalog.sql` (или один source of truth, collections импортирует тот же generated method).
3. Запустить `make backend-sqlc`, обновить `collections/list_films.go` если меняется импорт.

**DoD:** все call sites community avg/count идут через один батч-хелпер; нет копипасты SQL в трёх местах.

---

## P2 — защита от будущего N+1

### `opt-hydrate-details-community-batch`

**Проблема:** `hydrateDetails` в цикле вызывает `communityForRow` → до N запросов на батч карточек.

**Где:** `apps/backend-go/internal/cards/hydrate.go`.

**Сейчас:** по факту в основном **одна** карточка (`cards/detail.go`). Риск, если появится bulk hydrate.

**Что сделать:** после P0/P2 — в `hydrateDetails` собрать film ids из rows (как `communityForRow`), один `StatsForFilmIDs`, убрать per-row `QueryRow`.

**DoD:** `hydrateDetails` с `len(ids)>1` — constant O(1) community queries по числу страниц, не по числу карточек.

---

## P3 — тяжёлая агрегация профиля (не N+1, масштаб)

### `opt-profile-card-stats-full-scan`

**Проблема:** `profile.CardStats` одним запросом тянет **все** rated `user_card` пользователя и считает в Go (heatmap, контрасты, топы). Для power users (тысячи оценок) — память и latency.

**Где:** `apps/backend-go/internal/profile/stats.go`.

**Варианты (выбрать при promote):**
- A) SQL-агрегаты / materialized view / periodic snapshot для тяжёлых блоков;
- B) лимиты и пагинация только для второстепенных блоков, оставив один проход для heatmap с окном дат;
- C) кеш Redis с TTL на `GET profile stats`.

**DoD:** задокументированный SLO (p95 при N=500/2000 карточек) + тест или benchmark script.

---

## P4 — фронт (низкий приоритет)

### `opt-frontend-image-lazy-coverage`

**Проблема:** не критично; на ленте `FeedCard` уже `lazy` + `memo` + виртуализация. Не везде постеры с `loading="lazy"` (`FeedPostCard`, часть каталога).

**Что сделать:** пройти постеры вне первого экрана → `loading="lazy"`; проверить `fetchPriority` только для above-the-fold.

**DoD:** lint/визуальный чек; без изменения API.

---

## Без действий (зафиксировано «ок»)

| Область | Почему ок |
|---------|-----------|
| Глобальная / personal лента | merge ids → batch hydrate + `feedposts/enrich.go` с `ANY($1)` |
| Коллекции films list | батч ratings + community + badges |
| Feed author badges (FE) | batch streak / taste quiz |
| Лента FE | `useInfiniteQuery`, `FeedVirtualizedList`, `staleTime` |
| Cron / digest / monthly recap | фоновая нагрузка, не user-facing hot path |

---

## Как взять в HOT

1. Добавить slug в `HOT.md` `in_progress` (вытеснить другой slug при cap 2).
2. Создать `.cursor/features/<slug>/feature.md` (краткий scope из секции выше).
3. `plan.md` → реализация → `make backend-test` / integration на затронутые routes → closeout.
