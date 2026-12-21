# Коллекции: вкладка «Режиссёры»

Пять курируемых подборок режиссёров на `/collections` (вкладка **Режиссёры**): аватар и полное имя в списке, тот же UX прогресса и пина, что у других коллекций.

## Пользователь видит

- Вкладка **Режиссёры** рядом с существующими источниками коллекций.
- Строка коллекции: обложка/аватар режиссёра, название, прогресс по оценённым фильмам.
- Внутри коллекции: оценка зрителя (если ставил), средняя Filmony, пустое состояние без оценок.
- Переход в карточку фильма и обратно ведёт в ту же коллекцию; в контексте коллекции нет «Добавить с деталями».

## Данные и прод

**Основной путь — data-миграция goose** (вместе с `filmony-cli migrate up` / `make migrate` / `make prod-up`):

- Файл: `apps/backend-go/db/migrations/20261221170000_seed_five_director_collections.sql`
- Источник списка фильмов: `scripts/gen_director_collections_migration/directors_five_kinopoisk.json`
- Миграция идемпотентна: `ON CONFLICT` по `collection.slug`, `film.kinopoisk_id`, `collection_film`; в конце SQL backfill `user_collection_progress`.

Перегенерация SQL после правки JSON:

```bash
cd apps/backend-go
go run ./scripts/gen_director_collections_migration \
  -out db/migrations/20261221170000_seed_five_director_collections.sql
```

Фильмы, которых ещё нет в БД, создаются с title/year из JSON; уже существующие `film` по `kinopoisk_id` не перезаписываются (`ON CONFLICT DO NOTHING`). Kinopoisk API при migrate не вызывается.

## Проверка

- Frontend: `npm run lint`, `npm run build`, тесты каталога/`filmRateCardPath`.
- Backend unit: `make backend-test-unit`.
- Backend integration: `make backend-test-integration` (см. `make dev-infra-up`).
