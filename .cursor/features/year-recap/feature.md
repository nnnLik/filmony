# Year Recap (Итоги года)

## Metadata

| Field | Value |
|-------|-------|
| Feature slug | `year-recap` |
| Status | `planned` |
| Stack | fullstack |
| Created | 2026-12-10 |
| Priority | high (seasonal) |
| Target area | backend + frontend + Celery + Telegram |

## Problem

У Filmony нет годового итога. Пользователь весь год создаёт карточки, но не получает эмоционального, sharable-среза «что это было». При этом приложение существует первый год, и типичный сценарий — **бэкфилл**: человек за один вечер добавляет 10–30 фильмов, которые смотрел раньше. В данных нет даты просмотра: есть только `UserCard.created_at` (когда карточка появилась) и `UserCard.completed_at` (когда её оценили). `Film.year` — год выпуска, а не год просмотра.

Из-за этого нельзя строить итоги как «что ты посмотрел в 2026» — получится враньё. Нужен продукт про **действие и архив**: «Твой первый год в Filmony», где бэкфилл — не баг, а часть истории.

## Goal

Сделать персональный, сохранённый и публично доступный year recap в формате TikTok/Stories-колоды:

- 14–17 слайдов с наративом «лейбл → большая цифра → утверждение с бейджем → твист»;
- персональный архетип из 2–3 слов с точными критериями;
- визуальный стиль в духе Discord (тёмный фон, пиксельные цифры, акцентные бейджи) с персонализацией в духе Яндекс Музыки (акцент и текстура под архетип);
- музыкальное сопровождение, подобранное под архетип;
- snapshot на каждого пользователя, доступный из его профиля любому зрителю;
- Telegram-пуш с deep link `yr{year}`;
- dev-preview через отдельную фичу `developer-mode`: до публичного rollout фича видна только Telegram ID `475835202`.

## Scope

### In scope (v1)

- Модель `year_recap_snapshot` (JSONB payload) + `year_recap_delivery_state`.
- `BuildYearRecapService`: агрегация за год + all-time архив, provider-aware (film / game / youtube / manual).
- Backfill-механики: burst days, `backfill_share`, `max_day_cards`, `longest_streak`.
- Каталог архетипов в `backend/src/const/year_recap_archetypes.py` с точными условиями и выбором по `strength`.
- API: свой recap, публичный recap, visibility toggle.
- Celery: `precompute_year_recaps` (декабрь ежедневно, январь финально) и `send_year_recap_nudges`.
- Frontend: `YearRecapPage`, `PublicYearRecapPage`, `YearRecapDeck`, слайды, баннер в профиле.
- Визуальные темы архетипов (акцент, градиент, текстура, иконка).
- Музыка: один curated loop на архетип, mute toggle, autoplay по первому жесту.
- Share-ссылка на публичную колоду + Telegram deep link.
- Публичный доступ по умолчанию, с тумблером «Скрыть итоги года».
- Интеграция с отдельной фичей `developer-mode`: флаги `YEAR_RECAP_*` и dev-preview на проде.
- Feature flags для year-recap: `YEAR_RECAP_ENABLED`, `YEAR_RECAP_PUBLIC_ENABLED`, `YEAR_RECAP_MUSIC_ENABLED`, `YEAR_RECAP_DETAILS_ENABLED`, `YEAR_RECAP_SHARE_ENABLED`, `YEAR_RECAP_TELEGRAM_ENABLED`.

### Out of scope (v1)

- Поле `watched_at` и слой «Кино-год 2026» — v1.1.
- Длинная страница `/me/year/:year/details` — v1.1.
- Динамическая OG-картинка — v1.1.
- Генеративная музыка через Web Audio API — v2-эксперимент.
- Пользовательский выбор трека — v2.
- Полноценная админка для пересборки snapshot — только management command.
- Полноценная RBAC-система и роли кроме developer — v2.
- Управление чужими recap через админку — только management command.
- Локализация копирайта на другие языки — v1 русский, структура готова к каталогу строк.

## Functional Requirements

### FR-1 Persistence & snapshot

Таблица `year_recap_snapshot`:

| Поле | Тип | Смысл |
|------|-----|-------|
| `id` | PK | — |
| `user_id` | UUID FK `user.id` | Чей recap |
| `year` | int | 2026 |
| `payload` | JSONB | Полный DTO со слайдами |
| `payload_version` | int | Версия алгоритма, старт с `1` |
| `computed_at` | timestamptz | Когда собрали |
| `is_final` | bool | `false` до 1 января следующего года |
| `is_hidden` | bool | Пользователь скрыл recap из публичного доступа |
| `unique` | `(user_id, year)` | Один recap на год |

Таблица `year_recap_delivery_state`:

| Поле | Тип | Смысл |
|------|-----|-------|
| `id` | PK | — |
| `user_id` | UUID FK | Получатель |
| `year` | int | 2026 |
| `phase` | varchar(16) | `preliminary` \| `final` |
| `sent_at` | timestamptz | Когда отправили |
| `unique` | `(user_id, year, phase)` | Идемпотентность |

Правила:

- Snapshot создаётся для **каждого** пользователя, у кого есть хотя бы одна карточка в году, даже если он не открывал приложение.
- Если snapshot нет — on-demand сборка при первом запросе и upsert.
- Если `payload_version` устарел — пересборка.
- После `is_final=true` snapshot заморожен: правки карточек задним числом не меняют прошлый год. Пересборка — только management command.
- Публичный serializer вырезает приватные поля (`watch_note`, имена друзей с закрытым профилем) из `payload`.

### FR-2 Year scope & backfill

Оси времени:

| Ось | Поле | Использование |
|-----|------|---------------|
| Дата добавления | `UserCard.created_at` | Активность в приложении за год |
| Дата оценки | `UserCard.completed_at` (fallback `created_at`) | Оценки за год |
| Год выпуска | `Film.year` | Хронология архива |
| Дата просмотра | **нет поля** | Не используем в v1 |

Границы года: `[year-01-01 00:00 UTC, year+1-01-01 00:00 UTC)`, как в monthly recap.

Backfill-признаки:

- `max_day_cards` — максимум карточек за один UTC-день.
- `burst_days` — дни с `>= 5` карточками.
- `backfill_share` — карточки в burst-дни / `cards_year`.
- `longest_burst_streak` — максимум дней подряд с `>= 5` карточками.
- `longest_streak` — максимум дней подряд с `>= 1` карточкой.

Копирайт-правила:

- Везде «добавил», «оценил», «в дневнике», а не «посмотрел».
- «Часы» — только «часы кино в библиотеке» (сумма `Film.film_length`), не «часы просмотра».
- «Самый активный месяц» — «активность в приложении», не «месяц просмотров».
- Слайд «Дни архива» объясняет бэкфилл: «Это не просмотры. Это реставрация архива — и это тоже часть твоего года».

`is_final`:

- В декабре recap предварительный (`is_final=false`), на обложке бейдж «Почти итоги».
- С 1 января следующего года — финальный (`is_final=true`), бейдж «Итоги 2026».

### FR-3 Aggregation & DTO

Два скоупа:

- `year_cards` — карточки с `created_at` в году, `is_planned=false`.
- `all_cards` — все карточки пользователя, `is_planned=false`.

Provider-aware агрегация:

| Тип | Признак | Что считаем |
|-----|---------|-------------|
| Film | `film_id IS NOT NULL` | Жанры, десятилетия, страны, режиссёры, актёры, франшизы, рейтинги КП/IMDb |
| Game | `catalog_item_id -> CatalogItem.game_id IS NOT NULL` | Игры, платформы, top games |
| YouTube | `provider='youtube'` | Видео, top videos |
| Manual | `provider='no_provider'` | Только totals и top manual |

Не смешивать игры с фильмами в жанрах/десятилетиях. Totals считаются по всем типам.

DTO `YearRecapPayload` (JSONB):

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

Слайды (ядро 17, часть условная):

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

Копирайт слайдов генерируется на бэкенде (`YearRecapNarrativeBuilder`), чтобы публичная колода и Telegram использовали один и тот же текст. Frontend может менять только визуал, не текст.

### FR-4 Archetype catalog & selection

Каталог: `backend/src/const/year_recap_archetypes.py`.

Dataclass `YearRecapArchetype`:

- `id`, `title` (2–3 слова), `description`, `priority`, `conditions`, `theme`, `soundtrack_id`.
- `conditions` — список `(feature, op, threshold)`.
- `theme` — `accent`, `accent_secondary`, `texture`, `icon`.

Вектор признаков:

| Признак | Формула |
|---------|---------|
| `cards_year` | count(UserCard, `created_at` в году, `is_planned=false`) |
| `ratings_year` | count(..., `rating >= 1`) |
| `comments_year`, `reactions_year`, `posts_year`, `coview_year`, `quiz_sessions_year` | по соответствующим таблицам за год |
| `max_day_cards` | max карточек за UTC-день |
| `burst_days` | дни с `>= 5` карточками |
| `backfill_share` | карточки в burst-дни / `cards_year` |
| `night_share` | карточки 22:00–05:00 UTC / `cards_year` |
| `weekend_share` | карточки сб–вс / `cards_year` |
| `longest_streak` | max дней подряд с `>= 1` карточкой |
| `film_cards`, `game_cards`, `youtube_cards` | по провайдерам |
| `film_share`, `game_share`, `youtube_share` | доля от всех карточек |
| `genre_top`, `genre_share` | самый частый жанр и его доля среди film-карточек |
| `decade_top`, `decade_share` | самое частое десятилетие `Film.year` |
| `country_top`, `country_count` | самая частая страна, число стран |
| `decade_count` | число десятилетий |
| `archive_min_year`, `archive_max_year` | min/max `Film.year` |
| `director_top_count` | max фильмов одного режиссёра |
| `franchise_top_count`, `franchise_share` | max фильмов одной франшизы |
| `avg_rating`, `rating_std` | среднее и std оценок |
| `high_share`, `low_share` | доля оценок `>= 8` и `<= 4` |
| `mood_top`, `company_top`, `company_share` | доминирующее настроение и компания |
| `social_score` | `comments_year + reactions_year + posts_year + coview_year` |
| `quiz_knowledge` | средний knowledge score (0..1) |
| `controversy_count` | фильмы с разбросом оценок `>= 3` среди друзей |
| `join_rank_percentile` | перцентиль `User.created_at` среди всех пользователей |

Каталог архетипов (все названия 2–3 слова):

| ID | Название | Условия | Тема |
|----|----------|---------|------|
| `first_explorer` | Первопроходец Filmony | `join_rank_percentile <= 0.10` ∧ `is_first_year_user` | mint / constellation |
| `archivist` | Архивариус | (`backfill_share >= 0.40` ∨ `max_day_cards >= 15`) ∧ `archive_min_year <= 1980` ∧ `decade_count >= 5` | sepia / paper |
| `archive_sprinter` | Архивный спринтер | `backfill_share >= 0.50` ∧ `max_day_cards >= 20` | sepia / grain |
| `multimedia_explorer` | Мультимедийный исследователь | `film_share >= 0.30` ∧ `game_share >= 0.20` ∧ `youtube_share >= 0.10` | mint+blue / pixel grid |
| `game_critic` | Игровой критик | `game_share >= 0.30` ∧ `game_cards >= 5` | electric blue / pixel grid |
| `video_surfer` | Видео-серфер | `youtube_share >= 0.30` ∧ `youtube_cards >= 5` | red+mint / dots |
| `social_cinephile` | Социальный киноман | `social_score >= 50` ∨ `comments_year >= 20` ∨ `coview_year >= 5` | amber / dots |
| `debater` | Спорщик | `controversy_count >= 3` ∨ (`rating_std >= 2.0` ∧ `social_score >= 20`) | crimson+amber / scanlines |
| `taste_mentor` | Вкусовой наставник | `quiz_knowledge >= 0.70` ∧ `quiz_sessions_year >= 3` | violet / constellation |
| `company_viewer` | Компанейский зритель | `company_top ∈ {friends, partner, family}` ∧ `company_share >= 0.50` | amber / soft grain |
| `lone_wolf` | Одиночный волк | `company_top == alone` ∧ `company_share >= 0.60` | deep blue / stars |
| `night_cinephile` | Ночной киноман | `cards_year >= 10` ∧ `night_share >= 0.40` | deep blue / stars |
| `weekend_viewer` | Уикенд-зритель | `cards_year >= 10` ∧ `weekend_share >= 0.50` | mint / dots |
| `marathoner` | Марафонец | `max_day_cards >= 10` ∨ `longest_streak >= 7` | amber / scanlines |
| `franchise_collector` | Коллекционер франшиз | `franchise_top_count >= 5` ∨ `franchise_share >= 0.25` | violet / film grain |
| `generous_critic` | Щедрый критик | `ratings_year >= 10` ∧ `avg_rating >= 8.0` ∧ `high_share >= 0.60` ∧ `low_share <= 0.10` | mint / soft grain |
| `strict_judge` | Строгий судья | `ratings_year >= 10` ∧ `avg_rating <= 6.0` ∧ `low_share >= 0.30` | crimson / scanlines |
| `polar_estimator` | Полярный оценщик | `ratings_year >= 10` ∧ `rating_std >= 2.0` ∧ `high_share >= 0.25` ∧ `low_share >= 0.25` | crimson+mint / scanlines |
| `horror_marathoner` | Хоррор-марафонец | `film_cards >= 5` ∧ `genre_top ∈ {ужасы, horror}` ∧ `genre_share >= 0.30` | crimson / scanlines |
| `romantic_90s` | Романтик 90-х | `film_cards >= 5` ∧ `decade_top == 1990` ∧ `decade_share >= 0.30` ∧ `genre_top ∈ {романтика, драма, комедия}` | pink / soft grain |
| `arthouse_gourmet` | Гурман артхауса | `film_cards >= 5` ∧ `avg_rating >= 8.0` ∧ `country_count >= 10` ∧ `high_share >= 0.60` ∧ `country_top ∉ {США, Россия}` | violet / film grain |
| `action_addict` | Экшн-наркоман | `film_cards >= 5` ∧ `genre_top ∈ {боевик, экшн, приключения}` ∧ `genre_share >= 0.30` | orange / scanlines |
| `comedy_therapist` | Комедийный терапевт | `film_cards >= 5` ∧ `genre_top == комедия` ∧ `genre_share >= 0.30` ∧ `mood_top ∈ {смеялся, laughed}` | amber / dots |
| `drama_aesthete` | Драматический эстет | `film_cards >= 5` ∧ `genre_top == драма` ∧ `genre_share >= 0.30` ∧ `avg_rating >= 7.5` | violet / film grain |
| `sci_fi_explorer` | Фантастический исследователь | `film_cards >= 5` ∧ `genre_top ∈ {фантастика, фэнтези}` ∧ `genre_share >= 0.30` | cyan / stars |
| `crime_chronicler` | Криминальный хроникёр | `film_cards >= 5` ∧ `genre_top ∈ {криминал, детектив, триллер}` ∧ `genre_share >= 0.30` | deep blue / scanlines |
| `animation_dreamer` | Анимационный мечтатель | `film_cards >= 5` ∧ `genre_top ∈ {анимация, мультфильм}` ∧ `genre_share >= 0.30` | pink+mint / soft grain |
| `documentary_observer` | Документальный наблюдатель | `film_cards >= 5` ∧ `genre_top == документальный` ∧ `genre_share >= 0.30` | mint / film grain |
| `retro_romantic` | Ретро-романтик | `film_cards >= 5` ∧ `decade_top <= 1980` ∧ `decade_share >= 0.35` | sepia / paper |
| `modern_snob` | Современный сноб | `film_cards >= 5` ∧ `decade_top >= 2020` ∧ `decade_share >= 0.50` ∧ `avg_rating >= 7.5` | mint / pixel grid |
| `chrono_traveler` | Хронопутешественник | `film_cards >= 5` ∧ `decade_count >= 7` ∧ `archive_min_year <= 1970` ∧ `archive_max_year >= 2020` | violet / constellation |
| `omnivore` | Всеядный зритель | `film_cards >= 10` ∧ `genre_share < 0.25` ∧ `decade_count >= 4` ∧ `country_count >= 5` | mint+amber / dots |
| `first_step` | Первый шаг | `total_cards < 5` | mint / dots |

Алгоритм выбора:

1. Считаем вектор признаков.
2. Если `total_cards < 5` → `first_step`.
3. Иначе собираем все архетипы, у которых выполнены **все** условия.
4. Если список пуст → `omnivore`.
5. Для каждого кандидата считаем `strength`:
   - для долей: `(value - threshold) / (1 - threshold)`;
   - для счётчиков: `(value - threshold) / threshold`;
   - `strength = min(...)` по всем условиям.
6. Побеждает максимальный `strength`. При равенстве — `priority` (специфичный выше общего), затем детерминированный hash от `user_id + year`.
7. В snapshot сохраняем `archetype_id`, `title`, `description`, `theme`, `soundtrack_id`, `matched_features`.

Тесты:

- у всех архетипов `len(title.split()) ∈ {2, 3}`;
- нет дублей `id`;
- на фикстурах каждый архетип достижим;
- fallback срабатывает на пустых данных;
- выбор детерминирован для одинаковых признаков.

### FR-5 Public access & privacy

- По умолчанию recap **публичен**: любой может открыть его из профиля пользователя.
- `is_hidden` — тумблер «Скрыть итоги года» в настройках профиля. При `true` публичный endpoint отдаёт `404`, баннер в профиле не показывается.
- Публичный payload вырезает:
  - `watch_note` и любые личные заметки;
  - имена друзей, у которых закрытый профиль (показываем «друг»);
  - точный join rank, если cohort меньше 50.
- Публичная колода показывает: архетип, топы, перцентили, ачивки, сообщество, тему, музыку.
- В профиле (своём и чужом) — баннер после bio / перед табами:

```
Итоги года 2026
Хоррор-марафонец
«Фильм года» · 10
[Смотреть итоги →]
```

- Баннер dismissible через `localStorage` ключ `year_recap_dismissed_{year}`.

### FR-6 API

| Метод | Путь | Доступ | Назначение |
|-------|------|--------|------------|
| `GET` | `/api/me/year-recap/{year}` | auth | Свой recap, полный payload |
| `GET` | `/api/me/year-recap/latest` | auth | Свой последний recap |
| `GET` | `/api/users/{user_id}/year-recap/{year}` | public | Публичный recap |
| `GET` | `/api/users/{user_id}/year-recap/latest` | public | Публичный последний |
| `PATCH` | `/api/me/year-recap/{year}/visibility` | auth | `{hidden: bool}` |

Ошибки:

- `404` — snapshot нет и собрать нельзя (нет карточек) или `is_hidden=true` для публичного.
- `422` — невалидный год.
- `403` — попытка изменить чужой visibility.

Схемы: `backend/src/api/year_recap/schemas.py`; тонкие роуты: `backend/src/api/year_recap/routes.py`; регистрация в `api/router.py`.

### FR-7 Precompute & delivery

Celery:

- `backend/src/tasks/year_recap/precompute_year_recaps.py`
  - проходит по пользователям с карточками в году;
  - upsert `year_recap_snapshot`;
  - `is_final=false` в декабре, `true` после 1 января;
  - docstring документирует crontab (ежедневно в декабре, разово в январе); Celery Beat в репозитории нет.
- `backend/src/tasks/year_recap/send_year_recap_nudges.py`
  - выбирает получателей без `year_recap_delivery_state` для `(year, phase)`;
  - отправляет Telegram-сообщение с deep link `yr{year}`;
  - пишет `year_recap_delivery_state`.
- Регистрация в `celery_app.py` через `_register_all_tasks`.

Telegram deep link: `telegram_mini_app_year_recap_url(year)` → `startapp=yr{year}`; обработка `start_param` на фронте.

### FR-8 Frontend deck & routes

Маршруты:

| Путь | Компонент |
|------|-----------|
| `/me/year/:year` | `YearRecapPage` |
| `/me/year/latest` | `YearRecapPage` |
| `/u/:userId/year/:year` | `PublicYearRecapPage` |
| `/u/:userId/year/latest` | `PublicYearRecapPage` |
| `/me/year/:year/details` | `YearRecapDetailsPage` (v1.1) |

Компоненты:

- `frontend/src/components/yearRecap/YearRecapDeck.tsx` — состояние слайдов, swipe/tap/keyboard, progress bars, pause, preload.
- `frontend/src/components/yearRecap/slides/*` — `CoverSlide`, `HeroNumberSlide`, `ActivitySlide`, `ArchiveDaysSlide`, `PercentilesSlide`, `TimelineSlide`, `DonutSlide`, `PeopleSlide`, `MoodSlide`, `ContrastSlide`, `TopListSlide`, `FirstsSlide`, `AchievementsSlide`, `SocialSlide`, `MediaMixSlide`, `ArchetypeSlide`, `ShareSlide`.
- `frontend/src/components/yearRecap/YearRecapBanner.tsx` — баннер в профиле.
- `frontend/src/components/yearRecap/YearRecapAudio.tsx` — музыка.
- `frontend/src/api/yearRecapApi.ts`, `frontend/src/api/yearRecapTypes.ts`.
- `frontend/src/lib/yearRecapTheme.ts` — CSS-переменные темы.
- `frontend/src/lib/yearRecapSlides.ts` — маппинг `kind` → компонент.

UX:

- Полноэкранная колода, вертикальный или горизонтальный swipe; tap-зоны влево/вправо; progress bars сверху.
- Клавиатура: `ArrowLeft` / `ArrowRight` / `Escape`.
- `prefers-reduced-motion` — без count-up/parallax, только fade.
- Preload постеров следующих 2 слайдов; skeleton на загрузке.
- Ошибка: `PageErrorState` с кнопкой «Назад».
- Пустое состояние: если карточек нет — «Твой год только начинается» + CTA «Создать карточку».
- Share: `navigator.share` / Telegram `shareURL`; fallback — copy link.
- Аналитика: `year_recap_opened`, `year_recap_slide_viewed`, `year_recap_completed`, `year_recap_shared`, `year_recap_sound_on/off`.

### FR-9 Narrative & visual style

Формула слайда:

```
[eyebrow: иконка + КАПС]        🎬 ТВОИ ФИЛЬМЫ
[big value: пиксельная цифра]   87
[headline: жирная фраза + badge] карточек в 2026. Ты вошла в ТОП-12% по активности.
[twist: вторая строка]           Но 43 из них — в один день. Похоже, ты вспоминала всё сразу.
[visual: постеры / график]       bars по месяцам
```

Визуальный язык:

- База: `--filmony-void` (#0a1018), точечная сетка как в Discord, лёгкий film grain.
- Акцент: персональный градиент от архетипа.
- Цифры: пиксельный/техно display-шрифт только для больших чисел; текст — текущий sans.
- Eyebrow: uppercase, letter-spacing, иконка.
- Постеры: 2:3, скругление 10px, акцентная рамка, бейдж `#1–#5`, лёгкий glow.
- Бейджи: `ТОП-9%` — залитая акцентная пилюля с тёмным текстом.
- Графики: минимальные bars/donut без сетки.
- Движение: count-up, stagger постеров, swipe, parallax; отключается при `prefers-reduced-motion`.
- Тон: «ты», без корпоративного языка, каждый слайд с твистом, конкретные названия и числа, самоирония разрешена.

Пример сценария (Аня, 120 карточек, хоррор + 90-е, бэкфилл):

1. `🎬 FILMONY · 2026` / `120` / `карточек в твоём дневнике` / `Первый год. Ты собрала не список — ты собрала историю.`
2. `📅 ТВОЙ 2026` / `87` / `карточек в 2026. Это ТОП-12% по активности.` / `Но 43 из них — в один день. Похоже, ты вспоминала всё сразу.`
3. `🗂 ДЕНЬ АРХИВА` / `43` / `карточки за один день.` / `Это не просмотры. Это реставрация архива — и это тоже часть твоего года.`
4. `🎭 ТВОЙ ЖАНР` / `34` / `ужаса. Ты вошла в ТОП-5% любителей хоррора.` / `И 62% твоих карточек появились после 22:00. Ночь — твой сеанс.`
5. `🏆 ФИЛЬМ ГОДА` / `«...»` / `Ты поставила 10.` / `Кинопоиск — 7.1. Ты знаешь что-то, чего не знает Кинопоиск.`
6. `🔮 ТВОЙ АРХЕТИП` / `Хоррор-марафонец` / `Ночь, ужасы, 34 фильма.` / `Ты не смотришь — ты живёшь там.`
7. `🎁 ИТОГИ 2026` / `120 / 14 / 7` / `карточек / стран / десятилетий.` / `Твой год в Filmony. Поделись им — или начни 2027 с новой карточки.`

### FR-10 Music & sound

Решение v1: **один curated loop на архетип**, а не уникальный трек на пользователя. Предпочтения по музыке нет — фиксируем curated CC0/royalty-free loops; генеративный ambient — v2-эксперимент.

Почему не «настоящая» персонализация в v1:

- Telegram Mini App ограничивает autoplay — звук всё равно стартует только по жесту.
- Уникальная генерация через Web Audio API даёт риск «дешёвого» звучания и сложна в тестировании.
- Лицензирование 30+ треков дороже, чем 8–10.
- Ощущение персональности даёт связка «архетип + визуальная тема + наратив», а не уникальная мелодия.

Как подбираем:

- У каждого архетипа есть `soundtrack_id`.
- 8–10 семейств: `horror`, `romance`, `arthouse`, `action`, `comedy`, `drama`, `sci_fi`, `archive`, `social`, `default`.
- Трек — 15–30 секунд, seamless loop, OGG/MP3, 100–300 КБ.
- Файлы: `frontend/public/audio/year-recap/{soundtrack_id}.mp3`.
- `theme.soundtrack_id` и `soundtrack.url` приходят в payload.
- v1.1: 2–3 варианта на семейство, выбор детерминированно `hash(user_id + year) % variants`.
- v2: эксперимент с генеративным ambient через Web Audio API, за фича-флагом.

Реализация `YearRecapAudio`:

- `<audio loop preload="none">`.
- Старт только после первого жеста (tap/swipe) — `play()`.
- Кнопка mute/unmute в шапке колоды; `aria-pressed`; preference в `localStorage` (`year_recap_sound`).
- Fade in/out 300 мс через `volume`.
- Пауза при `visibilitychange` hidden; resume при visible, если играло.
- Stop на unmount.
- Если `play()` отклонён — тихо остаёмся в mute, без ошибки.
- Haptics: `@telegram-apps/sdk` `hapticFeedback.impactOccurred('light')` на смене слайда (опционально).
- Лицензии: `frontend/public/audio/year-recap/README.md` с источником и лицензией каждого трека.
- Бюджет: суммарно `<= 2 МБ`; грузим только выбранный трек.
- Fallback: если трек не загрузился или лицензия не подтверждена — колода работает без музыки, только haptics.

### FR-11 Share & Telegram

- Share-ссылка: `/u/{user_id}/year/{year}`.
- `navigator.share` с title/text/url; fallback — copy.
- Telegram: `shareURL` через `@telegram-apps/sdk`.
- OG-мета: v1 — статическая generic-картинка; v1.1 — динамическая OG-картинка с архетипом и топ-фильмом.
- Telegram-пуш:
  - `preliminary` — в конце декабря: «Твои почти итоги 2026 готовы. N карточек, K стран. Открой — и узнай свой архетип.»
  - `final` — в начале января: «Итоги 2026 готовы. Твой архетип — <title>. Смотри и делись.»
  - deep link `yr{year}`.
- Идемпотентность: `year_recap_delivery_state`.

### FR-12 Details page (v1.1)

- `/me/year/:year/details` — длинная страница со всеми секциями, как `MonthlyRecapPage`.
- Нужна для accessibility, для тех, кто не хочет свайпать, и для шаринга «полных итогов».
- Использует те же секции DTO; без анимаций колоды.

### FR-13 Developer mode dependency

Year recap не реализует собственный admin-слой. Он использует отдельную фичу `developer-mode`:

- `IsDeveloperService` / `require_developer` — allowlist `{475835202}`.
- `ResolveFeatureFlagsService` / `require_feature` — флаги `YEAR_RECAP_*`.
- `GET/PATCH /api/me/developer-mode`, `GET /api/me/feature-flags`.
- `POST /api/me/year-recap/{year}/rebuild` — dev-only пересборка своего snapshot.
- Structured audit logs (без отдельной таблицы).

Пока `YEAR_RECAP_ENABLED=false` и `YEAR_RECAP_PUBLIC_ENABLED=false`, фича видна только developer с включённым режимом. Публичный rollout — после теста на проде.

См. `.cursor/features/developer-mode/feature.md` и `docs/superpowers/specs/2026-12-10-developer-mode-design.md`.

## Acceptance Criteria

- [ ] Alembic migration создаёт `year_recap_snapshot` и `year_recap_delivery_state` с constraints/indexes.
- [ ] Snapshot создаётся для каждого пользователя с карточками в году; on-demand fallback работает.
- [ ] `payload_version` позволяет пересобрать устаревший snapshot.
- [ ] После `is_final=true` snapshot не меняется от правок карточек.
- [ ] `BuildYearRecapService` считает `year_cards` и `all_cards`, provider-aware (film/game/youtube/manual).
- [ ] Backfill-признаки (`max_day_cards`, `burst_days`, `backfill_share`, `longest_streak`) считаются и попадают в DTO.
- [ ] Копирайт не использует «посмотрел»; только «добавил/оценил/в дневнике».
- [ ] Каталог архетипов: все `title` — 2–3 слова; нет дублей `id`; каждый архетип достижим на фикстурах.
- [ ] Выбор архетипа детерминирован и объясним (`matched_features` в snapshot).
- [ ] `GET /api/me/year-recap/{year}` и `/latest` возвращают полный payload.
- [ ] `GET /api/users/{user_id}/year-recap/{year}` и `/latest` возвращают публичный payload; `is_hidden=true` → 404.
- [ ] `PATCH /api/me/year-recap/{year}/visibility` работает и защищён от чужих изменений.
- [ ] Публичный payload не содержит `watch_note` и имён друзей с закрытым профилем.
- [ ] Баннер «Итоги года» показывается в своём и чужом профиле; dismissible.
- [ ] Колода рендерит 17 слайдов (условные скрываются при отсутствии данных).
- [ ] Swipe/tap/keyboard/progress bars работают; `prefers-reduced-motion` отключает анимации.
- [ ] Share-ссылка открывает публичную колоду; Telegram deep link `yr{year}` ведёт в свою колоду.
- [x] Музыка (v1.5): фоновый трек стартует после первого жеста и не выключается; пауза при hidden. Короткий UI-stinger на cover / графике месяца / жанре. Mute toggle убран.
- [x] Visual polish v1.5: коллаж cover из `mosaic_posters` (до 12, shuffle при rebuild), `PAYLOAD_VERSION=2`, слайд достижений убран, «десятки» вместо одного фильма года, портрет режиссёра, donut с барами, Unbounded для крупных цифр, параллакс (гироскоп TMA / orientation / pointer), haptic на смене слайда и на окончании анимации графика.
- [ ] Если трек недоступен — колода работает без музыки.
- [ ] Celery `precompute_year_recaps` и `send_year_recap_nudges` зарегистрированы; crontab в docstring.
- [ ] Telegram-пуш идемпотентен через `year_recap_delivery_state`.
- [ ] Backend tests: агрегация, границы года, backfill, провайдеры, архетипы, перцентили, публичный доступ, visibility, идемпотентность.
- [ ] Frontend lint/build/tests проходят.
- [ ] Feature doc published at closeout: `docs/features/year-recap.md`.
- [ ] Year recap использует `developer-mode` для флагов и dev-доступа; собственный admin-слой не дублируется.
- [ ] Пока `YEAR_RECAP_ENABLED=false`, фича доступна только developer с включённым режимом.

## Constraints

- **Границы года:** UTC, как в monthly recap.
- **Нет `watched_at` в v1:** не обещаем «просмотры 2026»; только «добавил/оценил».
- **Celery:** без Beat в репозитории; crontab в docstring задачи.
- **Тесты:** Docker-first (`make backend-test`, `make backend-test-one target=…`).
- **Frontend:** без новой animation-зависимости; CSS transitions + Tailwind. Крупные цифры колоды — Unbounded (Google Fonts, `display=swap`), только внутри `.year-recap-deck`.
- **Аудио:** лицензированные loops плюс собственный короткий stinger; автозапуск только после первого жеста; выключить музыку нельзя.
- **Приватность:** публично по умолчанию, но с `is_hidden`; публичный serializer вырезает личные поля.
- **Производительность:** precompute snapshot; публичная страница читает snapshot, не считает на лету.
- **Developer mode:** реализуется в отдельной фиче `developer-mode`; year-recap только использует `require_feature` и флаги `YEAR_RECAP_*`.

## References

### Sibling feature slugs

| Slug | Relationship |
|------|----------------|
| `monthly-recap` | Паттерн recap-агрегации, `BuildMonthlyRecapService`, Telegram deep link |
| `personal-digest-redesign` | Паттерн `BuildPersonalDigestService`, fun facts, delivery state |
| `profile-stats-redesign` | Источники статистики профиля, drill-down |
| `profile-gamification-stamps` | Штампы паспорта, марафоны |
| `achievements-rarity-profile-pins` | Ачивки и редкость |
| `collections-core` | Коллекции и прогресс |
| `taste-quiz-guess-rating` | Quiz knowledge |
| `youtube-card-source` | Провайдер `youtube` |
| `catalog-search-providers` | Провайдер `rawg` / игры |
| `developer-mode` | Allowlist, developer mode, feature flags, `require_feature` |

### Docs & tech

- [`docs/features/monthly-recap.md`](../../../docs/features/monthly-recap.md)
- [`docs/features/personal-digest-redesign.md`](../../../docs/features/personal-digest-redesign.md)
- [`docs/superpowers/specs/2026-08-08-personal-digest-redesign-design.md`](../../../docs/superpowers/specs/2026-08-08-personal-digest-redesign-design.md)
- [`docs/features/celery-redis-workers.md`](../../../docs/features/celery-redis-workers.md)
- [`backend/src/tasks/monthly_recap.py`](../../../backend/src/tasks/monthly_recap.py) — crontab docstring pattern

### Code touchpoints

- `backend/src/models/user_card.py` — `created_at`, `completed_at`, `rating`, `company`, `mood_*`, `provider`
- `backend/src/models/film.py` — `year`, `genres`, `countries`, `primary_director_*`, `franchise_key`, `film_length`, `rating_kinopoisk`, `rating_imdb`
- `backend/src/models/catalog_item.py`, `backend/src/models/game.py` — игры
- `backend/src/services/profile/build_monthly_recap.py` — паттерн агрегации
- `backend/src/services/personal_digest/build_personal_digest.py` — паттерн DTO
- `backend/src/services/gamification/compute_passport_stamps.py` — штампы
- `backend/src/services/gamification/compute_marathon_achievements.py` — марафоны
- `backend/src/services/streaks/batch_user_rating_streaks.py` — streak
- `backend/src/services/profile/get_user_card_stats.py` — распределения
- `backend/src/services/profile/compute_weighted_taste_match.py` — taste match
- `backend/src/services/taste_quiz/batch_knowledge.py` — quiz knowledge
- `backend/src/services/telegram/mini_app_link.py` — deep links
- `backend/src/api/profile/schemas.py` — recap/digest schemas
- `frontend/src/pages/MonthlyRecapPage.tsx` — паттерн recap-страницы
- `frontend/src/components/profile/ProfileStatsCharts.tsx` — donut/bars
- `backend/src/services/auth/verify_telegram_init_data.py` — HMAC-валидация initData
- `backend/src/services/auth/upsert_telegram_user.py` — запись `telegram_user_id`
- `backend/src/deps/auth.py` — `CurrentUser`, `OptionalUser`
- `backend/src/api/auth/routes.py` — auth flow
- `backend/src/conf/settings.py` — паттерн настроек
- `frontend/src/auth/authBootstrap.ts` — auth bootstrap
- `frontend/src/pages/ProfileEditPage.tsx` — настройки профиля
- `frontend/src/pages/ProfilePage.tsx`, `frontend/src/pages/PublicProfilePage.tsx` — баннер «Итоги года»
- `frontend/src/routes.tsx` — маршруты
- `frontend/src/index.css` — палитра `--filmony-*`
