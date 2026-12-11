# Year Recap — personal audio and slide UX

## Metadata

| Field | Value |
|-------|-------|
| Feature slug | `year-recap-personal-audio-ux` |
| Status | `done` |
| Stack | fullstack |
| Created | 2026-12-11 |
| Priority | high (seasonal) |
| Target area | backend + frontend + RustFS + docs |

## Problem

Year recap играет один глобальный трек архетипа на всю колоду. Слайды `cover`, `top_list`, `people` и `archetype` уже собраны из фильмов с оценкой 10, но звук не следует за конкретным фильмом. Пользователь слышит лейбл архетипа, а не свой рейтинг-10.

Параллельно колода на десктопе растягивается шире телефона, слайд «десяток» выделяет героя #1, у режиссёра в бровь попадает число карточек вместо имени, у архетипа нет бейджей осей, а в доках ещё живёт slide-reveal stinger, которого в продукте больше нет.

## Goal

Дать персональный loop на слайдах `cover`, `top_list`, `people` и `archetype`, если `kinopoisk_id` фильма с оценкой 10 есть в каталоге музыки. Глобальный soundtrack архетипа остаётся fallback.

Зафиксировать UX колоды: узкая телефонная колонка на десктопе, равная стена постеров на «десятке», бровь режиссёра «РЕЖИССЁР» и имя, бейджи осей архетипа, без slide-reveal stinger в документации.

## Scope

### In scope

- Каталог loop-ов: один файл на `kinopoisk_id`. Для «Иди и смотри» — один клип (Vakyries), не оба.
- Загрузка в RustFS: ключ `year_recap_music/v1/{kinopoisk_id}.mp3`, `Cache-Control: public, max-age=31536000, immutable`.
- Прокси `GET /api/year-recap/music/{kinopoisk_id}.mp3`.
- `PAYLOAD_VERSION` 3. Опционально `slide.data.soundtrack`: `{ url, title, kinopoisk_id }` на слайдах `cover`, `top_list`, `people`, `archetype`. Глобальный soundtrack архетипа не убирается.
- Источник трека: фильмы с оценкой 10, чей `kinopoisk_id` есть в каталоге.
- UX колоды:
  - десктоп: колонка `max-w-md` (телефон);
  - слайд «десяток»: равная стена постеров, без героя #1;
  - режиссёр: eyebrow «РЕЖИССЁР» и имя, не число карточек;
  - архетип: бейджи осей;
  - docs: убрать slide-reveal stinger.
- Каталог `personal/` остаётся в `.gitignore` и не коммитится.

### Out of scope

- Новые архетипы и смена критериев.
- Музыка на слайдах вне `cover`, `top_list`, `people`, `archetype`.
- Коммит исходников из `personal/`.
- Публичный rollout и Telegram-пуш (уже в `year-recap`).

## Acceptance criteria

- Слайды `cover`, `top_list`, `people`, `archetype` получают `slide.data.soundtrack`, когда фильм с оценкой 10 есть в каталоге по `kinopoisk_id`.
- Если каталожного фильма нет, играет глобальный soundtrack архетипа.
- `GET /api/year-recap/music/{kinopoisk_id}.mp3` отдаёт loop из RustFS с `Cache-Control: public, max-age=31536000, immutable`.
- Ключ объекта: `year_recap_music/v1/{kinopoisk_id}.mp3`.
- Payload snapshot имеет `PAYLOAD_VERSION` 3.
- На один `kinopoisk_id` приходится один loop; для «Иди и смотри» это клип Valkyries.
- На десктопе колода — колонка `max-w-md`.
- Слайд «десяток» — равная стена постеров без героя #1.
- Слайд режиссёра показывает eyebrow «РЕЖИССЁР» и имя, не число карточек.
- Слайд архетипа показывает бейджи осей.
- Документация year recap не описывает slide-reveal stinger.
- Файлы в `personal/` не попадают в git.
