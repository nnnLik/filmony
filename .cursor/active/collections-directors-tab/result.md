# collections-directors-tab — result

**Status:** `complete`

## Implemented

- Миграция `cover_url`, `director_kinopoisk_id` на `collection`.
- Data-миграция `20261221170000_seed_five_director_collections.sql` (5 режиссёров, 52 фильма) + trim `20261221200000`; генератор из JSON.
- API: поля в list/get/films/pinned; `viewer_rating`, `community_avg_rating`, `ratings_count` в фильмах коллекции.
- FE: вкладка directors, `DirectorCollectionListItem`, рейтинги в строках, `returnTo` и back из коллекции.

## Verification

- `make backend-test-unit` — ok.
- `cd apps/frontend && npm run lint && npm run build` — ok.
- Integration: `TestCollectionDirectorListAndFilmRatingFields` в `get_collections_gate_watchlist_test.go`; полный прогон — `make backend-test-integration`.

## Prod

- После деплоя: `make migrate` (data-миграция накатывается автоматически).
