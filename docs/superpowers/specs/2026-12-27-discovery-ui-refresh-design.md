# Discovery UI refresh — design spec

**Date:** 2026-12-27
**Status:** proposed
**Feature slug:** `discovery-ui-refresh`
**Visual reference:** `personal-hub/demos/filmony-ui-concept/` (HTML «Сейчас → После», assets = пользовательские скрины)

Единый UX-проход по пяти основным потокам: лента (новости), карточка фильма, поиск, коллекции, профиль. Цель — меньше визуального шума, явные primary CTA, социальные сигналы в каталоге, «продолжить коллекцию» без лишних кликов. Изменения **не** возвращают снятые продукты (bio, taste-quiz CTA, collection pins — см. `profile-feed-ui-trim`, `remove-taste-quiz`, `remove-collection-pins`).

---

## 1. Context

| Область | Сейчас (боль) | Направление (концепт) |
|--------|----------------|------------------------|
| Лента / новости | Много мелких тегов + «Источник» в одной строке; «Ещё» для лида; нет объяснения «почему здесь» | Один тип контента (трейлер/новость), блок «почему», лид раскрыт in-place, быстрые действия чипами |
| Карточка фильма | Постер сильный, под ним плотная мета, 4 равных иконки, длинный столбец секций | Sticky-мини-шапка, один primary CTA, мета в disclosure, «следующий в коллекции», друзья со средним и дельтой |
| Поиск | Два SegmentedControl + select + поиск; много воздуха; нет друзей на строке | Поиск сверху, фильтры-чипы, превью друзей на строке, long-press → «в позже» |
| Коллекции | % дублируется; мало мотивации «продолжить» | Превью постеров, «осталось N», CTA «Следующий в списке» |
| Профиль | Длинная шапка, статы не кликабельны, много вложенных табов | Компактная шапка, статы → списки, витрина «3 фильма», меньше уровней табов |

**Non-goals (этот slug):** desktop side rails / реклама; полноценные weekly-челленджи с лентой; «где посмотреть» стриминги; замена overlap-баннеров на странице фильма.

---

## 2. Goals & acceptance (epic)

1. Каждый из пяти потоков соответствует **acceptance** в §4–§8 (визуально сверяем с HTML-демо, поведение — по таблицам).
2. **Один merge-ready коммит** (или одна MR) после полной реализации: `make backend-test`, `cd apps/frontend && npm run lint && npm run build && npm test`.
3. **Новое и изменённое поведение** покрыто автотестами (§10); ручной чеклист в `result.md`.
4. Нет регрессий: существующие маршруты, API без пометки *breaking* сохраняют обратную совместимость JSON (новые поля optional).

---

## 3. Architecture

```mermaid
flowchart TB
  subgraph fe [Frontend]
    Feed[FeedPage / MediaNewsFeedCard]
    Film[MovieCardDetailPage / FilmDetailPage]
    Search[SearchPage / CatalogFilmsSection]
    Coll[CollectionsIndexPage / CollectionListItem]
    Prof[ProfilePage / ProfileHeader]
  end
  subgraph be [Backend Go]
    FeedAPI[GET feed + media_news payload]
    CollAPI[GET collections + next unrated]
    CatAPI[GET catalog films + following ratings batch]
    PrefsAPI[PATCH feed_preferences / trailer_reminders]
  end
  Feed --> FeedAPI
  Film --> CollAPI
  Search --> CatAPI
  Coll --> CollAPI
  Prof --> CatAPI
```

| Слой | Принцип |
|------|---------|
| Presentation | Тонкие страницы; вынести чистую логику в `lib/*` с unit-тестами |
| API | Расширение JSON optional-полями; новые write-endpoint’ы идемпотентны |
| Персистентность | Скрытие источников ленты и «напомнить о трейлере» — server-side per user |

---

## 4. Лента (вкладка «Новости» + карточка RSS)

**Файлы:** `FeedPage.tsx`, `MediaNewsFeedCard.tsx`, `MediaNewsTagRow.tsx`, `feedListPageTypes.ts`, при необходимости `handlers_*` feed.

### 4.1 Детальные изменения

| # | Было | Стало | Детали реализации |
|---|------|--------|-------------------|
| L1 | Несколько pill-тегов (`новость`, источник, тип) + кнопка «Источник» | Одна строка: **тип** (Трейлер / Новость / Подкаст) + источник текстом; «Источник» — в чипах/actions | Маппинг `MediaNewsTagRow`: приоритет типа из `item.tags` / `kind` |
| L2 | Нет контекста | Строка **«Почему в ленте»** под сегментами (только authenticated) | Текст из API `feed_reason_lines: string[]` (1–2 строки) или client fallback: «Источник не скрыт» |
| L3 | `line-clamp` + «Ещё» уходит на detail | По умолчанию **3–4 строки** лида; «свернуть» in-place если `linkToDetail=false` | Переиспользовать логику `MediaNewsFeedCardBody`, default expanded на ленте для news tab |
| L4 | Нет быстрых действий | Чипы: **Не интересно**, **В позже** (если есть film binding), **Источник** (external) | Меню «⋯» дублирует те же действия для a11y |
| L5 | — | **Скрыть источник** (swipe или chip) | `POST /api/me/feed-preferences/sources/{source_id}/hide`; исключать из выдачи |
| L6 | — | Опционально: **Не интересно** для item | `POST /api/me/feed-dismissals` `{ target_type, target_id }` |

### 4.2 API (лента)

**GET** (расширение элементов `media_news` в feed):

```json
"feed_reason_lines": ["Трейлер из kg-portal", "Вы не скрывали этот источник"]
```

**POST** `/api/me/feed-preferences/sources/{sourceKey}/hide` → `204`
**POST** `/api/me/feed-dismissals` body: `{ "target_type": "media_news", "target_id": 123 }` → `204`

Таблицы (миграция):

- `user_hidden_feed_source (user_id, source_key, created_at)` PK (user_id, source_key)
- `user_feed_dismissal (user_id, target_type, target_id, created_at)` PK triple

### 4.3 Acceptance — лента

- [x] На вкладке «Новости» карточка показывает тип + источник без дублирующих pills.
- [x] При наличии `feed_reason_lines` отображается блок «Почему» (mint фон, 10–11px).
- [x] Лид новости на ленте читается без перехода на detail (если summary &lt; порога — без «свернуть»).
- [x] «Скрыть источник» убирает карточки этого source_key после refetch.
- [x] Lint/test/build green.

---

## 5. Карточка фильма / movie card detail

**Файлы:** `MovieCardDetailPage.tsx`, `FilmDetailPage.tsx` (общие куски — новый `FilmDetailActionBar.tsx`, `FilmDetailStickyBar.tsx`), `FilmCollectionsStrip.tsx`, comments panels.

### 5.1 Верх карточки (скрин `film-top`)

| # | Было | Стало |
|---|------|--------|
| F1 | Кольцо оценки на постере + длинный блок мета | Постер без дублирования; **sticky bar** при scroll: название + оценка + ♡/share |
| F2 | 4 иконки одного веса | **Primary:** «Оценка и теги» / «Изменить оценку»; secondary: «В позже», «Поделиться» |
| F3 | Мета всегда видима | `<details>` или TGUI disclosure: КП/IMDb/режиссёр/жанры/длительность |
| F4 | «Трейлер недоступен» plain text | Текст + ссылка **«Напомнить»** → `PUT /api/me/trailer-reminders` `{ film_id }` |
| F5 | «Друзья оценили» список | Добавить **среднюю по друзьям** и **дельту** к viewer rating (`followingRatingsDisplay` уже есть — расширить) |

### 5.2 Низ карточки (скрин `film-bottom`)

| # | Было | Стало |
|---|------|--------|
| F6 | Секции Теги / Свои теги / Заметка / Коллекции / Комментарии одного веса | После оценки — **bottom sheet** «Теги настроения» (можно пропустить); на странице — компактные карточки |
| F7 | Коллекция — только pill % | Карточка коллекции + **CTA «Следующий в списке»** |
| F8 | Комментарии | Toggle **«Без спойлеров»** фильтрует список (client filter по `||spoiler||` tokens) |
| F9 | Иконки справа от textarea | Панель действий **под** полем ввода (как в мессенджерах) на узкой ширине |

### 5.3 API — коллекция «следующий фильм»

**GET** `/api/collections/{slug}/next-film` (auth optional; без auth → `404` или `viewer: null`)

```json
{
  "film_id": 123,
  "title": "…",
  "year": 2014,
  "poster_url": "…",
  "collection_slug": "letterboxd-top-500",
  "position": 59
}
```

Правило: первый `sort_order` в коллекции, где у viewer нет rated card на этот `film_id`. Реализация в `internal/collections/` + sqlc в `db/queries/collections.sql`.

**PUT** `/api/me/trailer-reminders` `{ "film_id": int }` → `204`; таблица `user_trailer_reminder (user_id, film_id, created_at)`.

### 5.4 Acceptance — фильм

- [x] Sticky bar появляется после scroll &gt; высоты постера.
- [x] Primary CTA открывает существующий flow оценки/редактирования карточки.
- [x] «Следующий в списке» ведёт на `/films/:id` или rate flow для `next-film`.
- [x] Фильтр спойлеров в комментариях скрывает тела с spoiler tokens.
- [x] Integration: `get_collections_next_film_test.go`, trailer reminder test.

---

## 6. Поиск

**Файлы:** `SearchPage.tsx`, `SearchPage.css`, `CatalogFilmsSection.tsx`, `CatalogRatedFilmRow.tsx`, `catalogApi.ts`.

| # | Было | Стало |
|---|------|--------|
| S1 | Segmented «Карточки/Люди» + «Период» + label «Сортировка» + select | **Строка поиска** первая; фильтры — **FilterChip** ряд (режим, сорт, период, «8+ у друзей», «В моих списках») |
| S2 | Пустой запрос — список популярных | Пустой запрос — **«Популярно у друзей»** (`sort=friends_activity` или client reorder если API уже отдаёт following) |
| S3 | Только community avg | **До 3 avatar** друзей, оценивших фильм (`GET` batch или расширение catalog item) |
| S4 | — | **Long-press** (500ms) на строке → sheet: «В позже» (`watchlist` API) |

### 6.1 API — каталог

Расширение `CatalogFilmItem`:

```json
"following_raters_preview": [
  { "user_id": "…", "photo_url": "…", "rating": 9 }
]
```

Query flag: `?include_following_preview=1` (default on for authenticated search).

Новые query filters (optional):

- `min_following_rating=8`
- `in_viewer_collections=1` (фильм входит хотя бы в одну коллекцию viewer с `viewer_has_rated=false`)

### 6.2 Acceptance — поиск

- [x] На мобиле один визуальный блок фильтров (без двух рядов Segmented + отдельного select).
- [x] Чип «8+ у друзей» сужает выдачу.
- [x] Long-press добавляет в watchlist без входа в карточку.
- [x] Unit: `catalogSearchFilters.ts` (парс URL ↔ chip state).

---

## 7. Коллекции

**Файлы:** `CollectionListItem.tsx`, `DirectorCollectionListItem.tsx`, `CollectionsIndexPage.tsx`, `CollectionProgressBar.tsx`.

| # | Было | Стало |
|---|------|--------|
| C1 | % в badge и у прогресс-бара | **Один** акцент %; рядом текст «Осталось {total-rated}» |
| C2 | Нет превью | **3 постера**: next-film + 2 следующих unrated (из `GET /api/collections/{slug}/next-films?limit=3` или переиспользовать next-film + list films page 1) |
| C3 | Карточка кликабельна только в целом | Явный **CTA «Следующий в списке»** на карточке списка (не только на detail) |
| C4 | — | Подсказка **ETA**: `ceil(remaining / max(1, viewer_monthly_rate))` — monthly rate из stats endpoint или локально 7/мес константа v1 с TODO |

### 7.1 API

**GET** `/api/collections/{slug}/next-films?limit=3` → `{ "items": [ FilmRef, … ] }`

List item payload (optional embed): `next_films_preview: FilmRef[]` при `?include_previews=1` на `GET /api/collections`.

### 7.2 Acceptance — коллекции

- [x] У Letterboxd Top 500 видны 3 мини-постера и CTA.
- [x] CTA открывает тот же film, что `next-film` endpoint.
- [x] Нет дублирования процента в двух визуальных акцентах.

---

## 8. Профиль (свой)

**Файлы:** `ProfilePage.tsx`, `ProfileHeader.tsx`, `ProfileMainTabs.tsx`, `ProfileStatsPanel.tsx`.

Согласовано с уже запланированным/выполняемым trim:

| # | Было | Стало |
|---|------|--------|
| P1 | bio, taste-quiz CTA | **Удалено** (не входить в этот slug, если уже в ветке — не откатывать) |
| P2 | Счётчики plain text | **Кликабельные плитки** → таб/фильтр (оценено → rated grid, позже → watchlist) |
| P3 | — | Блок **«Три фильма про меня»** (`profile_tagline_films`: 3 `film_id`, PATCH profile settings) |
| P4 | Два ряда табов + heatmap + поиск | **Один** ряд: Оценённые | Позже | Статистика; heatmap — одна строка-карточка → drill-down |
| P5 | Chip «Сначала новые» в collapse | Активная сортировка **всегда видна** как chip над сеткой |

### 8.1 API

**PATCH** `/api/me/profile` (или `/api/me/profile/showcase`):

```json
{ "showcase_film_ids": [1, 2, 3] }
```

Валидация: ровно 0 или 3 id; фильмы существуют; viewer имеет rated card (или relax: любые 3 id с постером).

### 8.2 Acceptance — профиль

- [x] Тап по «420 оценено» скроллит/переключает на rated с сохранением фильтра.
- [x] Витрина 3 постеров редактируется из контекстного меню «Выбрать».
- [x] Нет второго ряда «Карточки | Статистика | Коллекции» на главном профиле (коллекции — отдельная вкладка bottom nav).

---

## 9. Cross-cutting UX

| Тема | Правило |
|------|---------|
| Таб-бар | Единый active state (mint + fill), без уникальной «рамки» только на профиле |
| Haptics | `safeHapticSuccess` на оценку, добавление в позже, dismiss ленты |
| a11y | Все chip — `button`; sticky bar — `role="banner"` не дублировать h1 |
| i18n | Копирайт на русском как в демо |

---

## 10. Test matrix (обязательно до коммита)

### 10.1 Backend (`make backend-test`)

| Тест | Файл |
|------|------|
| Hide feed source excludes items | `tests/integration/post_feed_preferences_hide_source_test.go` |
| Feed dismissal | `tests/integration/post_feed_dismissal_test.go` |
| Next film / next films in collection | `tests/integration/get_collection_next_film_test.go` |
| Catalog following preview + filters | `tests/integration/get_catalog_films_following_preview_test.go` |
| Trailer reminder PUT | `tests/integration/put_trailer_reminder_test.go` |
| Profile showcase PATCH validation | `tests/integration/patch_me_profile_showcase_test.go` |

Unit (при сложной логике):

- `internal/collections/next_film_test.go` — sort_order, rated skip
- `internal/feed/dismissal_test.go` — target_type enum

### 10.2 Frontend (`npm test`)

| Область | Файл |
|---------|------|
| Feed reason / chip actions reducer | `lib/__tests__/feedNewsActions.test.ts` |
| Sticky bar threshold | `lib/__tests__/filmDetailSticky.test.ts` |
| Spoiler comment filter | `lib/__tests__/commentSpoilerFilter.test.ts` |
| Catalog chip ↔ query string | `lib/__tests__/catalogSearchFilters.test.ts` |
| Collection remaining + ETA copy | `lib/__tests__/collectionProgressCopy.test.ts` |
| Profile stat navigation | `lib/__tests__/profileStatLinks.test.ts` |
| Following delta copy | расширить `followingRatingsDisplay.test.ts` |

Component (RTL, точечно):

- `MediaNewsFeedCard.test.tsx` — рендер «Почему», чипы
- `CollectionListItem.test.tsx` — CTA + previews

### 10.3 Quality gate (один коммит)

```bash
# из корня filmony
make backend-test
cd apps/frontend && npm run lint && npm run build && npm test
```

Pre-commit hooks репозитория — без `--no-verify`.

---

## 11. Rollout & risk

| Риск | Митигация |
|------|-----------|
| Раздувание diff | Общие компоненты: `FilterChipRow`, `FilmDetailStickyBar`, `FeedReasonBanner` |
| Перф каталога (following preview) | Batch N+1: один SQL с `film_id = ANY($1)` |
| HOT capacity | Slug в BACKLOG до старта; one in_progress при выделении слота |

---

## 12. Docs on closeout

- `docs/features/discovery-ui-refresh.md` — пользовательское описание
- `.cursor/active/discovery-ui-refresh/result.md` — evidence команд
- Фрагмент в `.cursor/memory/logs/`

---

## 13. Commit message (single subject)

```
feat: discovery ui refresh across feed, film, search, collections, profile
```

(Сообщение репозитория — одна строка `feat:` по `.cursor/rules/git-commit-messages.mdc`.)
