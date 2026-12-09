# Year Recap (Итоги года) — Design Spec

**Date:** 2026-12-10  
**Status:** approved — implementation pending  
**Feature slug:** `year-recap`

---

## 1. Context

Filmony существует первый год. Пользователь весь год создаёт карточки фильмов, сериалов, мультфильмов, игр и видео, но не получает годового итога. Нужен эмоциональный, sharable-срез «что это было» в формате TikTok/Stories-колоды.

Ключевая особенность первого года — **бэкфилл**. Человек может за один вечер добавить 10–30 фильмов, которые смотрел раньше. В данных нет даты просмотра:

| Ось | Поле | Что означает |
|-----|------|--------------|
| Дата добавления | `UserCard.created_at` | Когда карточка появилась в Filmony |
| Дата оценки | `UserCard.completed_at` (fallback `created_at`) | Когда поставлена оценка |
| Год выпуска | `Film.year` | Когда вышел фильм |
| Дата просмотра | **нет поля** | Не восстанавливается |

Поэтому нельзя строить итоги как «что ты посмотрел в 2026». Продукт — про **действие и архив**: «Твой первый год в Filmony», где бэкфилл — часть истории.

В проекте уже есть паттерны, на которые опираемся:

- `BuildMonthlyRecapService` — агрегация за UTC-месяц.
- `BuildPersonalDigestService` — DTO, секции, delivery state.
- `ComputePassportStampsService`, `ComputeMarathonAchievementsService` — геймификация.
- `GetUserCardStatsService` — распределения профиля.
- `ComputeWeeklyControversyService`, `compute_weighted_taste_match` — социальные инсайты.
- `telegram_mini_app_*_url` — deep links.

---

## 2. Goals

1. **Persisted recap** на каждого пользователя: snapshot в БД, доступен из профиля.
2. **Публичный доступ по умолчанию**: любой может открыть итоги другого пользователя; `is_hidden` — тумблер «Скрыть».
3. **14–17 слайдов** с наративом «лейбл → большая цифра → утверждение с бейджем → твист».
4. **Архетип из 2–3 слов** с точными критериями и детерминированным выбором.
5. **Визуальный стиль** Discord + персонализация Яндекс Музыки: тёмная база, пиксельные цифры, акцент/текстура под архетип.
6. **Музыка**: curated CC0 loop на архетип, mute toggle, autoplay по первому жесту.
7. **Dev-preview на проде** через отдельную фичу `developer-mode`: до rollout фича видна только Telegram ID `475835202`.

---

## 3. Non-goals (v1)

| Исключено | Примечание |
|-----------|------------|
| `watched_at` и слой «Кино-год» | v1.1 |
| Длинная страница `/me/year/:year/details` | v1.1 |
| Динамическая OG-картинка | v1.1 |
| Генеративная музыка | v2-эксперимент |
| Пользовательский выбор трека | v2 |
| Полноценная админка | management command |
| Локализация копирайта | v1 русский |
| RBAC/роли | отдельная фича `developer-mode` |

---

## 4. Product narrative & backfill

### 4.1 Два слоя

| Слой | Что считаем | Источник | Точность |
|------|-------------|----------|----------|
| Активность 2026 | карточки, оценки, комментарии, реакции, посты, watchlist, quiz, co-view | `created_at` / `completed_at` / `unlocked_at` | высокая |
| Архив и вкус | все карточки: жанры, страны, десятилетия, режиссёры, актёры, франшизы, теги, настроения | все `UserCard` | высокая, но это не «за год» |
| Кино-год 2026 | что реально посмотрено в 2026 | `watched_at` (v1.1) | только при заполнении |

### 4.2 Backfill-механики

- `max_day_cards` — максимум карточек за UTC-день.
- `burst_days` — дни с `>= 5` карточками.
- `backfill_share` — карточки в burst-дни / `cards_year`.
- `longest_burst_streak` — максимум дней подряд с `>= 5` карточками.
- `longest_streak` — максимум дней подряд с `>= 1` карточкой.

Слайд «Дни архива» объясняет бэкфилл:

> «Ты добавил 30 карточек за один день. Это не просмотры. Это реставрация архива — и это тоже часть твоего года.»

### 4.3 Копирайт-правила

- Везде «добавил», «оценил», «в дневнике», а не «посмотрел».
- «Часы» — только «часы кино в библиотеке» (сумма `Film.film_length`), не «часы просмотра».
- «Самый активный месяц» — «активность в приложении», не «месяц просмотров».
- Конкретика: названия, числа, даты, имена режиссёров.
- Каждый слайд заканчивается твистом.

### 4.4 `is_final`

- В декабре recap предварительный (`is_final=false`), бейдж «Почти итоги».
- С 1 января следующего года — финальный (`is_final=true`), бейдж «Итоги 2026».
- После финализации snapshot заморожен.

---

## 5. Data model & persistence

### 5.1 `year_recap_snapshot`

| Column | Type | Constraints |
|--------|------|-------------|
| `id` | PK | — |
| `user_id` | UUID | FK `user.id` ON DELETE CASCADE, index |
| `year` | int | NOT NULL |
| `payload` | JSONB | NOT NULL |
| `payload_version` | int | NOT NULL, default 1 |
| `computed_at` | timestamptz | NOT NULL |
| `is_final` | bool | NOT NULL, default false |
| `is_hidden` | bool | NOT NULL, default false |
| unique | `(user_id, year)` | — |

Модель: `backend/src/models/year_recap_snapshot.py`.

### 5.2 `year_recap_delivery_state`

| Column | Type | Constraints |
|--------|------|-------------|
| `id` | PK | — |
| `user_id` | UUID | FK `user.id` ON DELETE CASCADE |
| `year` | int | NOT NULL |
| `phase` | varchar(16) | `preliminary` \| `final` |
| `sent_at` | timestamptz | NOT NULL |
| unique | `(user_id, year, phase)` | — |

### 5.3 Lifecycle

1. Celery `precompute_year_recaps` проходит по пользователям с карточками в году.
2. Upsert snapshot: `is_final=false` в декабре, `true` после 1 января.
3. Если snapshot нет — on-demand сборка при первом запросе и upsert.
4. Если `payload_version` устарел — пересборка.
5. После `is_final=true` snapshot не меняется от правок карточек.
6. Публичный serializer вырезает приватные поля.

---

## 6. Aggregation & DTO

### 6.1 Scopes

- `year_cards` — `created_at` в `[year-01-01, year+1-01-01)` UTC, `is_planned=false`.
- `all_cards` — все карточки пользователя, `is_planned=false`.

### 6.2 Provider-aware

| Тип | Признак | Что считаем |
|-----|---------|-------------|
| Film | `film_id IS NOT NULL` | Жанры, десятилетия, страны, режиссёры, актёры, франшизы, рейтинги КП/IMDb |
| Game | `catalog_item_id -> CatalogItem.game_id IS NOT NULL` | Игры, платформы, top games |
| YouTube | `provider='youtube'` | Видео, top videos |
| Manual | `provider='no_provider'` | Только totals и top manual |

Не смешивать игры с фильмами в жанрах/десятилетиях. Totals — по всем типам.

### 6.3 DTO

`YearRecapPayload`:

| Секция | Содержимое |
|--------|------------|
| `meta` | `year`, `is_final`, `generated_at`, `payload_version`, `data_quality` |
| `activity` | `cards_year`, `ratings_year`, `comments_year`, `reactions_year`, `posts_year`, `coview_year`, `quiz_sessions_year`, `active_months`, `monthly_bars`, `peak_month`, `max_day_cards`, `burst_days`, `backfill_share`, `night_share`, `weekend_share`, `longest_streak` |
| `archive` | `total_cards`, `film_cards`, `game_cards`, `youtube_cards`, `manual_cards`, `archive_min_year`, `archive_max_year`, `decade_count`, `country_count`, `oldest_film`, `newest_film` |
| `taste` | `genre_breakdown`, `decade_breakdown`, `country_breakdown`, `tag_breakdown`, `mood_breakdown`, `company_breakdown` |
| `people` | `director_breakdown`, `actor_breakdown`, `franchise_breakdown` |
| `contrast` | `avg_user_rating`, `avg_kinopoisk`, `avg_imdb`, `delta_kinopoisk`, `delta_imdb`, `most_underrated`, `most_overrated` |
| `top` | `top_films_year`, `top_films_all_time`, `top_games`, `top_youtube` |
| `firsts` | `first_card_ever`, `first_card_year`, `first_rating_10`, `first_rating_1`, `first_country`, `first_director`, `first_game`, `first_youtube` |
| `achievements` | `marathons`, `collections`, `achievements`, `stamps`, `rarest_achievement` |
| `social` | `taste_match_top`, `quiz_knowledge`, `controversy`, `top_companion` |
| `community` | `most_added_film_year`, `highest_rated_film_year`, `community_avg_rating`, `percentiles` |
| `archetype` | `id`, `title`, `description`, `matched_features` |
| `theme` | `accent`, `accent_secondary`, `texture`, `icon` |
| `soundtrack` | `id`, `url`, `title`, `mood` |
| `slides` | Готовый массив слайдов с копирайтом |

### 6.4 Slide map

| # | `kind` | Слайд | Скоуп | Условие |
|---|--------|-------|-------|---------|
| 1 | `cover` | Обложка «Твой первый год в Filmony» | all-time | всегда |
| 2 | `hero_number` | Главная цифра: N карточек, M в 2026, часы в библиотеке | all-time + year | всегда |
| 3 | `activity` | Активность 2026 + bars по месяцам | year | всегда |
| 4 | `archive_days` | Дни архива / бэкфилл | year | `max_day_cards >= 5` |
| 5 | `percentiles` | Ты vs все | year + all-time | cohort `>= 50` |
| 6 | `timeline` | Хронология архива | all-time | всегда |
| 7 | `donut` | Портрет вкуса: жанры, десятилетия, страны | all-time | всегда |
| 8 | `people` | Люди и франшизы | all-time | есть film-backed карточки |
| 9 | `mood` | Настроение и компания | all-time | есть mood/company |
| 10 | `contrast` | Ты не как все: КП/IMDb | all-time | есть рейтинги КП/IMDb |
| 11 | `top_list` | Фильм года + топ-5 | year | есть карточки 2026 |
| 12 | `firsts` | Первый раз | all-time | всегда |
| 13 | `achievements` | Марафоны, коллекции, ачивки, штампы | year | есть данные |
| 14 | `social` | Друзья и сообщество | year + all-time | есть соц. данные |
| 15 | `media_mix` | Не только кино: игры, YouTube, manual | year + all-time | есть non-film карточки |
| 16 | `archetype` | Кино-архетип | all-time | всегда |
| 17 | `share` | Финал / шер | year | всегда |

Копирайт генерируется на бэкенде (`YearRecapNarrativeBuilder`), чтобы публичная колода и Telegram использовали один текст. Frontend меняет только визуал.

---

## 7. Archetype catalog & selection

Полный каталог — в `.cursor/features/year-recap/feature.md` (FR-4). Здесь фиксируем механику.

### 7.1 Feature vector

Ключевые признаки:

- активность: `cards_year`, `ratings_year`, `comments_year`, `reactions_year`, `posts_year`, `coview_year`, `quiz_sessions_year`, `max_day_cards`, `burst_days`, `backfill_share`, `night_share`, `weekend_share`, `longest_streak`;
- вкус: `film_cards`, `game_cards`, `youtube_cards`, `film_share`, `game_share`, `youtube_share`, `genre_top`, `genre_share`, `decade_top`, `decade_share`, `country_top`, `country_count`, `decade_count`, `archive_min_year`, `archive_max_year`, `director_top_count`, `franchise_top_count`, `franchise_share`, `avg_rating`, `rating_std`, `high_share`, `low_share`, `mood_top`, `company_top`, `company_share`;
- социальное: `social_score`, `quiz_knowledge`, `controversy_count`;
- первое: `join_rank_percentile`, `is_first_year_user`.

### 7.2 Selection

1. Если `total_cards < 5` → `first_step`.
2. Собираем архетипы, у которых выполнены все условия.
3. Если пусто → `omnivore`.
4. Для каждого кандидата `strength = min(normalized_margin)`:
   - доли: `(value - threshold) / (1 - threshold)`;
   - счётчики: `(value - threshold) / threshold`.
5. Побеждает max `strength`; tie-break — `priority`, затем hash `user_id + year`.
6. В snapshot — `archetype_id`, `title`, `description`, `theme`, `soundtrack_id`, `matched_features`.

### 7.3 Constraints

- Все `title` — 2–3 слова; проверяется тестом.
- Нет дублей `id`.
- Каждый архетип достижим на фикстурах.
- Fallback работает на пустых данных.
- Выбор детерминирован.

### 7.4 Theme

Каждый архетип задаёт:

```json
{
  "accent": "#ff4d6d",
  "accent_secondary": "#5eead4",
  "texture": "scanlines",
  "icon": "knife",
  "soundtrack_id": "horror"
}
```

---

## 8. Slides & narrative

### 8.1 Formula

```text
[eyebrow: иконка + КАПС]        🎬 ТВОИ ФИЛЬМЫ
[big value: пиксельная цифра]   87
[headline: жирная фраза + badge] карточек в 2026. Ты вошла в ТОП-12% по активности.
[twist: вторая строка]           Но 43 из них — в один день. Похоже, ты вспоминала всё сразу.
[visual: постеры / график]       bars по месяцам
```

### 8.2 Sample script

Для пользователя «Аня», 120 карточек, хоррор + 90-е, бэкфилл:

1. `🎬 FILMONY · 2026` / `120` / `карточек в твоём дневнике` / `Первый год. Ты собрала не список — ты собрала историю.`
2. `📅 ТВОЙ 2026` / `87` / `карточек в 2026. Это ТОП-12% по активности.` / `Но 43 из них — в один день. Похоже, ты вспоминала всё сразу.`
3. `🗂 ДЕНЬ АРХИВА` / `43` / `карточки за один день.` / `Это не просмотры. Это реставрация архива — и это тоже часть твоего года.`
4. `🎭 ТВОЙ ЖАНР` / `34` / `ужаса. Ты вошла в ТОП-5% любителей хоррора.` / `И 62% твоих карточек появились после 22:00. Ночь — твой сеанс.`
5. `🏆 ФИЛЬМ ГОДА` / `«...»` / `Ты поставила 10.` / `Кинопоиск — 7.1. Ты знаешь что-то, чего не знает Кинопоиск.`
6. `🔮 ТВОЙ АРХЕТИП` / `Хоррор-марафонец` / `Ночь, ужасы, 34 фильма.` / `Ты не смотришь — ты живёшь там.`
7. `🎁 ИТОГИ 2026` / `120 / 14 / 7` / `карточек / стран / десятилетий.` / `Твой год в Filmony. Поделись им — или начни 2027 с новой карточки.`

---

## 9. Visual style & personalization

- База: `--filmony-void` (#0a1018), точечная сетка как в Discord, лёгкий film grain.
- Акцент: персональный градиент от архетипа.
- Цифры: пиксельный/техно display-шрифт только для больших чисел; текст — текущий sans.
- Eyebrow: uppercase, letter-spacing, иконка.
- Постеры: 2:3, скругление 10px, акцентная рамка, бейдж `#1–#5`, лёгкий glow.
- Бейджи: `ТОП-9%` — залитая акцентная пилюля с тёмным текстом.
- Графики: минимальные bars/donut без сетки.
- Движение: count-up, stagger постеров, swipe, parallax; отключается при `prefers-reduced-motion`.
- Тон: «ты», без корпоративного языка, каждый слайд с твистом, конкретные названия и числа, самоирония разрешена.

---

## 10. Music

Решение v1: **один curated loop на архетип**, не уникальный трек на пользователя.

| Слой | Решение |
|------|---------|
| v1 | 8–10 семейств: `horror`, `romance`, `arthouse`, `action`, `comedy`, `drama`, `sci_fi`, `archive`, `social`, `default` |
| Формат | 15–30 сек, seamless loop, OGG/MP3, 100–300 КБ |
| Файлы | `frontend/public/audio/year-recap/{soundtrack_id}.mp3` |
| Выбор | `soundtrack_id` в конфиге архетипа; приходит в `payload.soundtrack` |
| Плеер | `YearRecapAudio`: старт по первому жесту, mute toggle, fade 300 мс, пауза при `visibilitychange`, preference в `localStorage` |
| v1.1 | 2–3 варианта на семейство, `hash(user_id + year) % variants` |
| v2 | Генеративный ambient через Web Audio API за флагом |
| Fallback | Если трек недоступен — колода без музыки, только haptics |

Лицензии: `frontend/public/audio/year-recap/README.md` с источником и лицензией каждого трека. Суммарный бюджет `<= 2 МБ`.

---

## 11. Public access & privacy

- По умолчанию recap **публичен**: любой может открыть его из профиля пользователя.
- `is_hidden` — тумблер «Скрыть итоги года» в настройках профиля.
- Публичный payload вырезает:
  - `watch_note` и личные заметки;
  - имена друзей с закрытым профилем (показываем «друг»);
  - точный join rank, если cohort меньше 50.
- Публичная колода показывает: архетип, топы, перцентили, ачивки, сообщество, тему, музыку.
- В профиле (своём и чужом) — баннер после bio / перед табами:

```text
Итоги года 2026
Хоррор-марафонец
«Фильм года» · 10
[Смотреть итоги →]
```

- Баннер dismissible через `localStorage` ключ `year_recap_dismissed_{year}`.

---

## 12. API

| Метод | Путь | Доступ | Назначение |
|-------|------|--------|------------|
| `GET` | `/api/me/year-recap/{year}` | auth | Свой recap, полный payload |
| `GET` | `/api/me/year-recap/latest` | auth | Свой последний recap |
| `GET` | `/api/users/{user_id}/year-recap/{year}` | public | Публичный recap |
| `GET` | `/api/users/{user_id}/year-recap/latest` | public | Публичный последний |
| `PATCH` | `/api/me/year-recap/{year}/visibility` | auth | `{hidden: bool}` |
| `POST` | `/api/me/year-recap/{year}/rebuild` | developer + mode | Пересобрать свой snapshot |

Ошибки:

- `404` — snapshot нет и собрать нельзя (нет карточек) или `is_hidden=true` для публичного.
- `422` — невалидный год.
- `403` — попытка изменить чужой visibility.

Схемы: `backend/src/api/year_recap/schemas.py`; роуты: `backend/src/api/year_recap/routes.py`; регистрация в `api/router.py`.

---

## 13. Celery & Telegram

### 13.1 Tasks

- `backend/src/tasks/year_recap/precompute_year_recaps.py`
  - проходит по пользователям с карточками в году;
  - upsert `year_recap_snapshot`;
  - `is_final=false` в декабре, `true` после 1 января;
  - docstring документирует crontab; Celery Beat в репозитории нет.
- `backend/src/tasks/year_recap/send_year_recap_nudges.py`
  - выбирает получателей без `year_recap_delivery_state` для `(year, phase)`;
  - отправляет Telegram-сообщение с deep link `yr{year}`;
  - пишет `year_recap_delivery_state`.

Регистрация в `celery_app.py` через `_register_all_tasks`.

### 13.2 Cron

```cron
# December: preliminary recap, daily
0 6 * * * docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.year_recap.precompute_year_recaps --year current

# January 1: final recap
0 6 1 1 * docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.year_recap.precompute_year_recaps --year previous

# January 2: final Telegram nudge
0 10 2 1 * docker exec -w /opt/app filmony-celery-worker celery -A celery_app call tasks.year_recap.send_year_recap_nudges --year previous --phase final
```

### 13.3 Deep link

`telegram_mini_app_year_recap_url(year)` → `startapp=yr{year}`; обработка `start_param` на фронте.

---

## 14. Frontend

### 14.1 Routes

| Путь | Компонент |
|------|-----------|
| `/me/year/:year` | `YearRecapPage` |
| `/me/year/latest` | `YearRecapPage` |
| `/u/:userId/year/:year` | `PublicYearRecapPage` |
| `/u/:userId/year/latest` | `PublicYearRecapPage` |
| `/me/year/:year/details` | `YearRecapDetailsPage` (v1.1) |

### 14.2 Components

- `frontend/src/components/yearRecap/YearRecapDeck.tsx` — состояние слайдов, swipe/tap/keyboard, progress bars, pause, preload.
- `frontend/src/components/yearRecap/slides/*` — 17 slide-компонентов.
- `frontend/src/components/yearRecap/YearRecapBanner.tsx` — баннер в профиле.
- `frontend/src/components/yearRecap/YearRecapAudio.tsx` — музыка.
- `frontend/src/api/yearRecapApi.ts`, `frontend/src/api/yearRecapTypes.ts`.
- `frontend/src/lib/yearRecapTheme.ts` — CSS-переменные темы.
- `frontend/src/lib/yearRecapSlides.ts` — маппинг `kind` → компонент.

### 14.3 UX

- Полноэкранная колода, вертикальный или горизонтальный swipe; tap-зоны; progress bars.
- Клавиатура: `ArrowLeft` / `ArrowRight` / `Escape`.
- `prefers-reduced-motion` — без count-up/parallax, только fade.
- Preload постеров следующих 2 слайдов; skeleton.
- Ошибка: `PageErrorState`.
- Пусто: «Твой год только начинается» + CTA «Создать карточку».
- Share: `navigator.share` / Telegram `shareURL`; fallback — copy link.
- Аналитика: `year_recap_opened`, `year_recap_slide_viewed`, `year_recap_completed`, `year_recap_shared`, `year_recap_sound_on/off`.

---

## 15. Developer mode dependency

Year recap не реализует собственный admin-слой. Используется отдельная фича `developer-mode`:

- `IsDeveloperService` / `require_developer` — allowlist `{475835202}`.
- `ResolveFeatureFlagsService` / `require_feature` — флаги `YEAR_RECAP_*`.
- `GET/PATCH /api/me/developer-mode`, `GET /api/me/feature-flags`.
- Structured audit logs.

Флаги:

| Флаг | Default | Что гейтит |
|------|---------|------------|
| `YEAR_RECAP_ENABLED` | `false` | `/api/me/year-recap/*`, баннер |
| `YEAR_RECAP_PUBLIC_ENABLED` | `false` | `/api/users/{id}/year-recap/*`, публичная колода |
| `YEAR_RECAP_MUSIC_ENABLED` | `true` | `YearRecapAudio` |
| `YEAR_RECAP_DETAILS_ENABLED` | `false` | details page |
| `YEAR_RECAP_SHARE_ENABLED` | `true` | share-кнопка |
| `YEAR_RECAP_TELEGRAM_ENABLED` | `false` | Telegram push |

Пока `YEAR_RECAP_ENABLED=false` и `YEAR_RECAP_PUBLIC_ENABLED=false`, фича видна только developer с включённым режимом. Публичный rollout — после теста на проде.

См. `docs/superpowers/specs/2026-12-10-developer-mode-design.md`.

---

## 16. Rollout

| Phase | Deliverable |
|-------|-------------|
| 0 | Snapshot tables + `BuildYearRecapService` + DTO |
| 1 | Archetype catalog + tests |
| 2 | API + public access + visibility |
| 3 | Frontend deck + banner + share |
| 4 | Music + themes |
| 5 | Celery precompute + Telegram |
| 6 | Dev-preview on prod via `developer-mode` |
| 7 | Public rollout: flip `YEAR_RECAP_ENABLED` / `YEAR_RECAP_PUBLIC_ENABLED` |

**Prod check (dev-preview):**

1. Войти под `475835202`.
2. Включить «Режим разработчика» в настройках.
3. Открыть `/me/year/latest` — колода доступна.
4. Проверить публичную колоду self-preview.
5. Войти под другим аккаунтом — endpoints `404`, баннера нет.

---

## 17. Acceptance Criteria

- [ ] Alembic migration создаёт `year_recap_snapshot` и `year_recap_delivery_state`.
- [ ] Snapshot создаётся для каждого пользователя с карточками в году; on-demand fallback работает.
- [ ] `payload_version` позволяет пересобрать устаревший snapshot.
- [ ] После `is_final=true` snapshot не меняется от правок карточек.
- [ ] `BuildYearRecapService` считает `year_cards` и `all_cards`, provider-aware.
- [ ] Backfill-признаки считаются и попадают в DTO.
- [ ] Копирайт не использует «посмотрел»; только «добавил/оценил/в дневнике».
- [ ] Каталог архетипов: все `title` — 2–3 слова; нет дублей `id`; каждый достижим на фикстурах.
- [ ] Выбор архетипа детерминирован и объясним (`matched_features`).
- [ ] `GET /api/me/year-recap/{year}` и `/latest` возвращают полный payload.
- [ ] `GET /api/users/{user_id}/year-recap/{year}` и `/latest` возвращают публичный payload; `is_hidden=true` → 404.
- [ ] `PATCH /api/me/year-recap/{year}/visibility` работает и защищён от чужих изменений.
- [ ] Публичный payload не содержит `watch_note` и имён друзей с закрытым профилем.
- [ ] Баннер «Итоги года» показывается в своём и чужом профиле; dismissible.
- [ ] Колода рендерит 17 слайдов (условные скрываются при отсутствии данных).
- [ ] Swipe/tap/keyboard/progress bars работают; `prefers-reduced-motion` отключает анимации.
- [ ] Share-ссылка открывает публичную колоду; Telegram deep link `yr{year}` ведёт в свою колоду.
- [ ] Музыка: трек стартует по первому жесту, mute toggle работает, preference сохраняется, пауза при hidden.
- [ ] Если трек недоступен — колода работает без музыки.
- [ ] Celery `precompute_year_recaps` и `send_year_recap_nudges` зарегистрированы; crontab в docstring.
- [ ] Telegram-пуш идемпотентен через `year_recap_delivery_state`.
- [ ] Backend tests: агрегация, границы года, backfill, провайдеры, архетипы, перцентили, публичный доступ, visibility, идемпотентность.
- [ ] Frontend lint/build/tests проходят.
- [ ] Year recap использует `developer-mode` для флагов и dev-доступа; собственный admin-слой не дублируется.
- [ ] Пока `YEAR_RECAP_ENABLED=false`, фича доступна только developer с включённым режимом.
- [ ] Feature doc published at closeout: `docs/features/year-recap.md`.

---

## 18. References

- Feature docs:
  - `.cursor/features/year-recap/feature.md`
  - `.cursor/features/developer-mode/feature.md`
- Specs:
  - `docs/superpowers/specs/2026-12-10-developer-mode-design.md`
  - `docs/superpowers/specs/2026-08-08-personal-digest-redesign-design.md`
- Existing recap/digest:
  - `docs/features/monthly-recap.md`
  - `docs/features/personal-digest-redesign.md`
- Code:
  - `backend/src/services/profile/build_monthly_recap.py`
  - `backend/src/services/personal_digest/build_personal_digest.py`
  - `backend/src/services/gamification/compute_passport_stamps.py`
  - `backend/src/services/gamification/compute_marathon_achievements.py`
  - `backend/src/services/streaks/batch_user_rating_streaks.py`
  - `backend/src/services/profile/get_user_card_stats.py`
  - `backend/src/services/profile/compute_weighted_taste_match.py`
  - `backend/src/services/taste_quiz/batch_knowledge.py`
  - `backend/src/services/telegram/mini_app_link.py`
  - `frontend/src/pages/MonthlyRecapPage.tsx`
  - `frontend/src/components/profile/ProfileStatsCharts.tsx`
  - `frontend/src/pages/ProfilePage.tsx`
  - `frontend/src/pages/PublicProfilePage.tsx`
  - `frontend/src/routes.tsx`
  - `frontend/src/index.css`
