# Year recap soundtrack loops

Файлы `{soundtrack_id}.mp3` подхватываются из `payload.soundtrack.url` (`/audio/year-recap/{id}.mp3`).

## Текущая подборка (для оценки)

| Файл | Источник (превью) | Заметка |
|------|-------------------|---------|
| `default.mp3` | SoundHelix Song 1 | |
| `drama.mp3` | SoundHelix Song 2 | |
| `horror.mp3` | SoundHelix Song 3 | |
| `action.mp3` | SoundHelix Song 4 | |
| `comedy.mp3` | SoundHelix Song 5 | |
| `romance.mp3` | SoundHelix Song 6 | |
| `sci_fi.mp3` | SoundHelix Song 7 | |
| `arthouse.mp3` | SoundHelix Song 8 | |
| `archive.mp3` | SoundHelix Song 9 | |
| `social.mp3` | SoundHelix Song 10 | |

Каждый файл — **~50 с** фрагмент с fade in/out (удобно слушать в колоде на repeat).

**Лицензия SoundHelix:** [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) — для продакшена нужна атрибуция или замена на CC0/купленные лупы с тем же именем файла.

Полные исходники скачивания лежат в `preview-source/` (можно удалить после финального выбора).

## Замена трека

1. Положить новый `.mp3` поверх `{id}.mp3` (тот же `soundtrack_id` из `backend/src/const/year_recap_archetypes.py`).
2. Обновить таблицу в этом README.
3. Переслушать в итогах года после первого тапа по колоде.

## Персональные превью (локально, не в git)

Папка `personal/` в `.gitignore`: пользовательские OST для колоды.

| Путь | Содержимое |
|------|------------|
| `personal/raw/` | Исходники как скачаны (aac/mp3, полная длина) |
| `personal/loops/` | **~50 с**, stereo 44.1 kHz, 128 kbps, fade 2 s / 3 s — как `default.mp3` |
| `scripts/year_recap_build_music_loops.py` (в корне репо) | Пересборка лупов после замены raw |

### Лупы (`personal/loops/`)

| Файл | Откуз взяли (raw) | Старт лупа |
|------|-------------------|------------|
| `amazing-digital-circus_theme.mp3` | Theme from TADC | 0:00 |
| `chamgyoyuk_burning-petals.mp3` | 4BOUT — Burning Petals | 0:45 |
| `come-and-see_valkyries.mp3` | Wagner — Ride of the Valkyries | 0:55 |
| `come-and-see_yanchenko-organ-theme.mp3` | полная партитура Янченко ~42 мин | **20:45** (хоровая тема) |
| `gravity-falls_theme.mp3` | Gravity Falls Main Title | 0:00 |
| `how-to-train-your-dragon_test-drive.mp3` | Test Drive | 1:12 |
| `how-to-train-your-dragon_this-is-berk.mp3` | This Is Berk | 0:00 |
| `seven-samurai_theme.mp3` | Seven Samurai | 1:58 |
| `smeshariki_marafonec.mp3` | Марафонец (Васильев/Ланда) | 0:52 |
| `star-wars_main-title.mp3` | Main Title and Escape | 0:08 |
| `taxi-driver_main-title.mp3` | Taxi Driver Main Title | 0:00 |
| `the-conjuring-2_theme.mp3` | Conjuring 2 OST клип | 0:04 |
| `the-grinch_mean-one.mp3` | You're A Mean One, Mr. Grinch | 0:12 |
| `the-hobbit_misty-mountains.mp3` | Misty Mountains | 1:08 |

Пересборка: `python3 scripts/year_recap_build_music_loops.py`