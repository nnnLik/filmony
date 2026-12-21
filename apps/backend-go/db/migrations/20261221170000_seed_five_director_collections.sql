-- Seed five director collections (embedded manifest). Regenerate: go run ./scripts/gen_director_collections_migration -out db/migrations/...
-- +goose Up
-- +goose StatementBegin

-- director-akira-kurosawa
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-akira-kurosawa', 'director', 'Акира Куросава', 'Фильмография режиссёра — оценивай и закрывай.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg', 85365, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (157070, 'Ещё нет', 1993, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '157070', id FROM film WHERE kinopoisk_id = 157070
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (22362, 'Августовская рапсодия', 1991, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '22362', id FROM film WHERE kinopoisk_id = 22362
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7104, 'Сны Акиры Куросавы', 1990, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7104', id FROM film WHERE kinopoisk_id = 7104
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (400, 'Ран', 1985, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '400', id FROM film WHERE kinopoisk_id = 400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7330, 'Кагемуся: Тень воина', 1980, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7330', id FROM film WHERE kinopoisk_id = 7330
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (8208, 'Дерсу Узала', 1975, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '8208', id FROM film WHERE kinopoisk_id = 8208
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (81400, 'Под стук трамвайных колес', 1970, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81400', id FROM film WHERE kinopoisk_id = 81400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (64017, 'Красная Борода', 1965, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '64017', id FROM film WHERE kinopoisk_id = 64017
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (8412, 'Рай и ад', 1963, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '8412', id FROM film WHERE kinopoisk_id = 8412
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (63734, 'Телохранитель 2: Отважный Сандзюро', 1962, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '63734', id FROM film WHERE kinopoisk_id = 63734
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (445, 'Телохранитель', 1961, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '445', id FROM film WHERE kinopoisk_id = 445
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (64018, 'Злые остаются живыми', 1960, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '64018', id FROM film WHERE kinopoisk_id = 64018
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (8191, 'Трое негодяев в скрытой крепости', 1958, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '8191', id FROM film WHERE kinopoisk_id = 8191
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (8386, 'Трон в крови', 1957, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '8386', id FROM film WHERE kinopoisk_id = 8386
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (95633, 'На дне', 1957, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '95633', id FROM film WHERE kinopoisk_id = 95633
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (70936, 'Я живу в страхе', 1955, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '70936', id FROM film WHERE kinopoisk_id = 70936
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (332, 'Семь самураев', 1954, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '332', id FROM film WHERE kinopoisk_id = 332
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (64131, 'Жить', 1952, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '64131', id FROM film WHERE kinopoisk_id = 64131
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (161214, 'Идиот', 1951, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '161214', id FROM film WHERE kinopoisk_id = 161214
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (388, 'Расёмон', 1950, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '388', id FROM film WHERE kinopoisk_id = 388
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (99886, 'Скандал', 1950, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '99886', id FROM film WHERE kinopoisk_id = 99886
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (76978, 'Бездомный пёс', 1949, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '76978', id FROM film WHERE kinopoisk_id = 76978
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (161213, 'Тихая дуэль', 1949, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '161213', id FROM film WHERE kinopoisk_id = 161213
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (64016, 'Пьяный ангел', 1948, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '64016', id FROM film WHERE kinopoisk_id = 64016
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (161212, 'Великолепное воскресенье', 1947, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '161212', id FROM film WHERE kinopoisk_id = 161212
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (161211, 'Не сожалею о своей юности', 1946, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '161211', id FROM film WHERE kinopoisk_id = 161211
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (60258, 'Идущие за хвостом тигра', 1945, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '60258', id FROM film WHERE kinopoisk_id = 60258
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (78064, 'Самые красивые', 1944, '[]'::json, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '78064', id FROM film WHERE kinopoisk_id = 78064
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 157070
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 22362
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 7104
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 400
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 7330
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 8208
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 81400
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 64017
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 8412
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 63734
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 445
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 64018
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 8191
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 13
FROM collection c
JOIN film f ON f.kinopoisk_id = 8386
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 14
FROM collection c
JOIN film f ON f.kinopoisk_id = 95633
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 15
FROM collection c
JOIN film f ON f.kinopoisk_id = 70936
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 16
FROM collection c
JOIN film f ON f.kinopoisk_id = 332
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 17
FROM collection c
JOIN film f ON f.kinopoisk_id = 64131
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 18
FROM collection c
JOIN film f ON f.kinopoisk_id = 161214
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 19
FROM collection c
JOIN film f ON f.kinopoisk_id = 388
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 20
FROM collection c
JOIN film f ON f.kinopoisk_id = 99886
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 21
FROM collection c
JOIN film f ON f.kinopoisk_id = 76978
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 22
FROM collection c
JOIN film f ON f.kinopoisk_id = 161213
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 23
FROM collection c
JOIN film f ON f.kinopoisk_id = 64016
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 24
FROM collection c
JOIN film f ON f.kinopoisk_id = 161212
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 25
FROM collection c
JOIN film f ON f.kinopoisk_id = 161211
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 26
FROM collection c
JOIN film f ON f.kinopoisk_id = 60258
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 27
FROM collection c
JOIN film f ON f.kinopoisk_id = 78064
WHERE c.slug = 'director-akira-kurosawa'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-akira-kurosawa';

-- director-quentin-tarantino
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-quentin-tarantino', 'director', 'Квентин Тарантино', 'Фильмография режиссёра — оценивай и закрывай.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg', 7640, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1047883, 'Однажды в… Голливуде', 2019, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1047883', id FROM film WHERE kinopoisk_id = 1047883
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (819101, 'Омерзительная восьмерка', 2015, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '819101', id FROM film WHERE kinopoisk_id = 819101
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (586397, 'Джанго освобожденный', 2012, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '586397', id FROM film WHERE kinopoisk_id = 586397
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (9691, 'Бесславные ублюдки', 2009, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '9691', id FROM film WHERE kinopoisk_id = 9691
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (273064, 'Доказательство смерти', 2007, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '273064', id FROM film WHERE kinopoisk_id = 273064
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (47015, 'Убить Билла 2', 2004, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '47015', id FROM film WHERE kinopoisk_id = 47015
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2717, 'Убить Билла', 2003, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2717', id FROM film WHERE kinopoisk_id = 2717
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4628, 'Джеки Браун', 1997, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4628', id FROM film WHERE kinopoisk_id = 4628
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (342, 'Криминальное чтиво', 1994, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '342', id FROM film WHERE kinopoisk_id = 342
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (394, 'Бешеные псы', 1991, '[]'::json, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '394', id FROM film WHERE kinopoisk_id = 394
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 1047883
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 819101
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 586397
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 9691
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 273064
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 47015
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 2717
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 4628
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 342
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 394
WHERE c.slug = 'director-quentin-tarantino'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-quentin-tarantino';

-- director-christopher-nolan
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-christopher-nolan', 'director', 'Кристофер Нолан', 'Фильмография режиссёра — оценивай и закрывай.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg', 41477, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (6385370, 'Одиссея', 2026, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6385370', id FROM film WHERE kinopoisk_id = 6385370
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4664634, 'Оппенгеймер', 2023, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4664634', id FROM film WHERE kinopoisk_id = 4664634
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1236063, 'Довод', 2020, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1236063', id FROM film WHERE kinopoisk_id = 1236063
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (931677, 'Дюнкерк', 2017, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '931677', id FROM film WHERE kinopoisk_id = 931677
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (258687, 'Интерстеллар', 2014, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '258687', id FROM film WHERE kinopoisk_id = 258687
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (437410, 'Темный рыцарь: Возрождение легенды', 2012, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '437410', id FROM film WHERE kinopoisk_id = 437410
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (447301, 'Начало', 2010, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '447301', id FROM film WHERE kinopoisk_id = 447301
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (111543, 'Темный рыцарь', 2008, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '111543', id FROM film WHERE kinopoisk_id = 111543
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (195334, 'Престиж', 2006, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '195334', id FROM film WHERE kinopoisk_id = 195334
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (47237, 'Бэтмен: Начало', 2005, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '47237', id FROM film WHERE kinopoisk_id = 47237
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (712, 'Бессонница', 2002, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '712', id FROM film WHERE kinopoisk_id = 712
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (335, 'Мементо', 2000, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '335', id FROM film WHERE kinopoisk_id = 335
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (8350, 'Преследование', 1999, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '8350', id FROM film WHERE kinopoisk_id = 8350
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (81803, 'Жук-скакун', 1997, '[]'::json, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81803', id FROM film WHERE kinopoisk_id = 81803
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 6385370
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 4664634
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 1236063
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 931677
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 258687
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 437410
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 447301
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 111543
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 195334
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 47237
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 712
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 335
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 8350
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 13
FROM collection c
JOIN film f ON f.kinopoisk_id = 81803
WHERE c.slug = 'director-christopher-nolan'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-christopher-nolan';

-- director-park-chan-wook
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-park-chan-wook', 'director', 'Пак Чхан-ук', 'Фильмография режиссёра — оценивай и закрывай.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg', 465133, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (484791, 'Метод исключения', 2025, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '484791', id FROM film WHERE kinopoisk_id = 484791
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4417005, 'Сочувствующий', 2024, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4417005', id FROM film WHERE kinopoisk_id = 4417005
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1435399, 'Решение уйти', 2022, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1435399', id FROM film WHERE kinopoisk_id = 1435399
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (851960, 'Служанка', 2016, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '851960', id FROM film WHERE kinopoisk_id = 851960
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (264350, 'Жажда', 2009, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '264350', id FROM film WHERE kinopoisk_id = 264350
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (264351, 'Я киборг, но это нормально', 2006, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '264351', id FROM film WHERE kinopoisk_id = 264351
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (102472, 'Сочувствие госпоже Месть', 2005, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '102472', id FROM film WHERE kinopoisk_id = 102472
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (81770, 'Три... экстрима', 2004, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81770', id FROM film WHERE kinopoisk_id = 81770
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (75871, 'Олдбой', 2003, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '75871', id FROM film WHERE kinopoisk_id = 75871
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (75872, 'Сочувствие господину Месть', 2002, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '75872', id FROM film WHERE kinopoisk_id = 75872
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (47386, 'Объединённая зона безопасности', 2000, '[]'::json, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '47386', id FROM film WHERE kinopoisk_id = 47386
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 484791
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 4417005
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 1435399
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 851960
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 264350
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 264351
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 102472
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 81770
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 75871
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 75872
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 47386
WHERE c.slug = 'director-park-chan-wook'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-park-chan-wook';

-- director-david-fincher
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-david-fincher', 'director', 'Дэвид Финчер', 'Фильмография режиссёра — оценивай и закрывай.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg', 2944, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462656, 'Убийца', 2023, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462656', id FROM film WHERE kinopoisk_id = 462656
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1283862, 'Манк', 2020, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1283862', id FROM film WHERE kinopoisk_id = 1283862
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (958500, 'Охотник за разумом', 2017, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '958500', id FROM film WHERE kinopoisk_id = 958500
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (692861, 'Исчезнувшая', 2014, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '692861', id FROM film WHERE kinopoisk_id = 692861
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (491724, 'Девушка с татуировкой дракона', 2011, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '491724', id FROM film WHERE kinopoisk_id = 491724
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (427198, 'Социальная сеть', 2010, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '427198', id FROM film WHERE kinopoisk_id = 427198
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (81555, 'Загадочная история Бенджамина Баттона', 2008, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81555', id FROM film WHERE kinopoisk_id = 81555
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (102838, 'Зодиак', 2007, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '102838', id FROM film WHERE kinopoisk_id = 102838
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (780, 'Комната страха', 2002, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '780', id FROM film WHERE kinopoisk_id = 780
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (361, 'Бойцовский клуб', 1999, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '361', id FROM film WHERE kinopoisk_id = 361
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (12198, 'Игра', 1997, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '12198', id FROM film WHERE kinopoisk_id = 12198
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (377, 'Семь', 1995, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '377', id FROM film WHERE kinopoisk_id = 377
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2286, 'Чужой 3', 1992, '[]'::json, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2286', id FROM film WHERE kinopoisk_id = 2286
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 462656
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 1283862
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 958500
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 692861
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 491724
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 427198
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 81555
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 102838
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 780
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 361
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 12198
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 377
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 2286
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-david-fincher';


-- Backfill user_collection_progress for users with rated cards in these collections.
INSERT INTO user_collection_progress (user_id, collection_id, rated_count, total_count, completed_at)
SELECT
  rated.user_id,
  rated.collection_id,
  rated.rated_count,
  totals.total_count,
  CASE
    WHEN ucp.completed_at IS NOT NULL THEN ucp.completed_at
    WHEN rated.rated_count >= totals.total_count AND totals.total_count > 0 THEN NOW()
    ELSE NULL
  END
FROM (
  SELECT cf.collection_id, uc.user_id,
    COUNT(DISTINCT cf.film_id)::int AS rated_count
  FROM collection_film cf
  JOIN collection c ON c.id = cf.collection_id
  JOIN user_card uc ON uc.film_id = cf.film_id
  WHERE c.slug = ANY (ARRAY['director-akira-kurosawa', 'director-quentin-tarantino', 'director-christopher-nolan', 'director-park-chan-wook', 'director-david-fincher'])
    AND uc.is_planned IS FALSE
    AND uc.rating >= 1
  GROUP BY cf.collection_id, uc.user_id
) rated
JOIN (
  SELECT cf.collection_id, COUNT(*)::int AS total_count
  FROM collection_film cf
  JOIN collection c ON c.id = cf.collection_id
  WHERE c.slug = ANY (ARRAY['director-akira-kurosawa', 'director-quentin-tarantino', 'director-christopher-nolan', 'director-park-chan-wook', 'director-david-fincher'])
  GROUP BY cf.collection_id
) totals ON totals.collection_id = rated.collection_id
LEFT JOIN user_collection_progress ucp
  ON ucp.user_id = rated.user_id AND ucp.collection_id = rated.collection_id
ON CONFLICT (user_id, collection_id) DO UPDATE SET
  rated_count = EXCLUDED.rated_count,
  total_count = EXCLUDED.total_count,
  completed_at = COALESCE(user_collection_progress.completed_at, EXCLUDED.completed_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM user_collection_progress
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN ('director-akira-kurosawa', 'director-quentin-tarantino', 'director-christopher-nolan', 'director-park-chan-wook', 'director-david-fincher'));
DELETE FROM collection_film
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN ('director-akira-kurosawa', 'director-quentin-tarantino', 'director-christopher-nolan', 'director-park-chan-wook', 'director-david-fincher'));
DELETE FROM collection WHERE slug IN ('director-akira-kurosawa', 'director-quentin-tarantino', 'director-christopher-nolan', 'director-park-chan-wook', 'director-david-fincher');

-- +goose StatementEnd
