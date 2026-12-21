# collections-directors-tab — result

**Status:** `complete` (код и доки); прод-сид после деплоя — вручную.

## Implemented

- Миграция `cover_url`, `director_kinopoisk_id` на `collection`.
- API: поля в list/get/films/pinned; `viewer_rating`, `community_avg_rating`, `ratings_count` в фильмах коллекции.
- CLI `collections seed-directors`, `make seed-directors`, curated JSON (5 режиссёров, 76 фильмов).
- FE: вкладка directors, `DirectorCollectionListItem`, рейтинги в строках, `returnTo` и back из коллекции.

## Verification

- `make backend-test-unit` — ok.
- `cd apps/frontend && npm run lint && npm run build` — ok.
- Integration: `TestCollectionDirectorListAndFilmRatingFields` в `get_collections_gate_watchlist_test.go`; полный прогон — `make backend-test-integration`.

## Prod (not run here)

- `make migrate`, `make seed-directors` на проде после Deploy.
