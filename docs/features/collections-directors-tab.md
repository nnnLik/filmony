# Коллекции: вкладка «Режиссёры»

Девять курируемых подборок режиссёров на `/collections` (вкладка **Режиссёры**): аватар, краткая биография в карточке коллекции и прогресс по оценкам (закрепление коллекций на профиле снято — см. [remove-collection-pins.md](remove-collection-pins.md)).

## Пользователь видит

- Вкладка **Режиссёры** рядом с существующими источниками коллекций.
- Строка коллекции: обложка/аватар режиссёра, название, прогресс по оценённым фильмам.
- Внутри коллекции: оценка зрителя (если ставил), средняя Filmony, пустое состояние без оценок.
- Переход в карточку фильма и обратно ведёт в ту же коллекцию; в контексте коллекции нет «Добавить с деталями».

## Данные и прод

**Основной путь — data-миграция goose** (вместе с `filmony-cli migrate up` / `make migrate` / `make prod-up`):

- Первая пятёрка: `20261221170000_seed_five_director_collections.sql` ← `directors_five_kinopoisk.json`
- Ещё четверо (Скотт, Скорсезе, Пон Джун-хо, Вильнёв): `20261221230000_seed_four_director_collections.sql` ← `directors_phase2_kinopoisk.json`
- Биографии первой пятёрки в проде: `20261221220000_director_collection_bios.sql`
- Миграция идемпотентна: `ON CONFLICT` по `collection.slug`, `film.kinopoisk_id`, `collection_film`; в конце SQL backfill `user_collection_progress`.

Перегенерация SQL после правки JSON:

```bash
cd apps/backend-go
go run ./scripts/gen_director_collections_migration \
  -json scripts/gen_director_collections_migration/directors_phase2_kinopoisk.json \
  -out db/migrations/20261221230000_seed_four_director_collections.sql
```

Фильмы, которых ещё нет в БД, создаются с title/year из JSON; уже существующие `film` по `kinopoisk_id` не перезаписываются (`ON CONFLICT DO NOTHING`). Kinopoisk API при migrate не вызывается.

## Проверка

- Frontend: `npm run lint`, `npm run build`, тесты каталога/`filmRateCardPath`.
- Backend unit: `make backend-test-unit`.
- Backend integration: `make backend-test-integration` (см. `make dev-infra-up`).
