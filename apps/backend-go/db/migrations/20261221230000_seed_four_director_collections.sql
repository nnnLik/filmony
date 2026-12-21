-- Seed director collections from JSON. Regenerate: go run ./scripts/gen_director_collections_migration -json <manifest> -out db/migrations/...
-- +goose Up
-- +goose StatementBegin

-- director-ridley-scott
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-ridley-scott', 'director', 'Ридли Скотт', 'Кадр настолько красивый, что забываешь спросить, кто выживет — и это не случайность.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg', 10015, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1207839, 'Гладиатор II', 2024, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1207839.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1207839', id FROM film WHERE kinopoisk_id = 1207839
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (841700, 'Марсианин', 2015, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/841700.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '841700', id FROM film WHERE kinopoisk_id = 841700
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (484611, 'Исход: Цари и боги', 2014, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/484611.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '484611', id FROM film WHERE kinopoisk_id = 484611
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (467099, 'Прометей', 2012, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/467099.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '467099', id FROM film WHERE kinopoisk_id = 467099
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (281449, 'Совокупность лжи', 2008, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/281449.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '281449', id FROM film WHERE kinopoisk_id = 281449
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2602, 'Царство небесное', 2005, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2602.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2602', id FROM film WHERE kinopoisk_id = 2602
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1952, 'Великолепная афера', 2003, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1952.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1952', id FROM film WHERE kinopoisk_id = 1952
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (612, 'Чёрный ястреб', 2001, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/612.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '612', id FROM film WHERE kinopoisk_id = 612
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (474, 'Гладиатор', 2000, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/474.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '474', id FROM film WHERE kinopoisk_id = 474
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2613, '1492: Завоевание рая', 1992, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2613.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2613', id FROM film WHERE kinopoisk_id = 2613
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2614, 'Тельма и Луиза', 1991, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2614.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2614', id FROM film WHERE kinopoisk_id = 2614
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (403, 'Бегущий по лезвию', 1982, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/403.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '403', id FROM film WHERE kinopoisk_id = 403
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (386, 'Чужой', 1979, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/386.jpg', 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '386', id FROM film WHERE kinopoisk_id = 386
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 1207839
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 841700
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 484611
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 467099
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 281449
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 2602
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 1952
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 612
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 474
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 2613
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 2614
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 403
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 386
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-ridley-scott';

-- director-martin-scorsese
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-martin-scorsese', 'director', 'Мартин Скорсезе', 'Нью-Йорк у него как родственник: громкий, любимый и то и дело не по закону.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg', 10988, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1077781, 'Убийцы цветочной луны', 2023, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1077781.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1077781', id FROM film WHERE kinopoisk_id = 1077781
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462305, 'Ирландец', 2019, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462305.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462305', id FROM film WHERE kinopoisk_id = 462305
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (260898, 'Молчание', 2016, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/260898.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '260898', id FROM film WHERE kinopoisk_id = 260898
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462682, 'Волк с Уолл-стрит', 2013, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462682.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462682', id FROM film WHERE kinopoisk_id = 462682
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462247, 'Хранитель времени', 2011, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462247.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462247', id FROM film WHERE kinopoisk_id = 462247
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (397667, 'Остров проклятых', 2009, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/397667.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '397667', id FROM film WHERE kinopoisk_id = 397667
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (81314, 'Отступники', 2006, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/81314.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81314', id FROM film WHERE kinopoisk_id = 81314
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (6374, 'Авиатор', 2004, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/6374.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6374', id FROM film WHERE kinopoisk_id = 6374
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (678, 'Банды Нью-Йорка', 2002, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/678.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '678', id FROM film WHERE kinopoisk_id = 678
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2494, 'Казино', 1995, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2494.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2494', id FROM film WHERE kinopoisk_id = 2494
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (350, 'Славные парни', 1990, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/350.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '350', id FROM film WHERE kinopoisk_id = 350
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (6412, 'Король комедии', 1982, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/6412.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6412', id FROM film WHERE kinopoisk_id = 6412
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (374, 'Бешеный бык', 1980, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/374.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '374', id FROM film WHERE kinopoisk_id = 374
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (358, 'Таксист', 1976, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/358.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '358', id FROM film WHERE kinopoisk_id = 358
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7742, 'Алиса здесь больше не живет', 1974, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/7742.jpg', 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7742', id FROM film WHERE kinopoisk_id = 7742
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 1077781
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 462305
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 260898
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 462682
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 462247
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 397667
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 81314
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 6374
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 678
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 2494
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 350
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 6412
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 374
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 13
FROM collection c
JOIN film f ON f.kinopoisk_id = 358
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 14
FROM collection c
JOIN film f ON f.kinopoisk_id = 7742
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-martin-scorsese';

-- director-bong-joon-ho
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-bong-joon-ho', 'director', 'Пон Джун-хо', 'Сначала смешно, потом неловко, потом проверяешь замок на двери.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg', 493688, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1320476, 'Микки 17', 2025, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1320476.jpg', 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1320476', id FROM film WHERE kinopoisk_id = 1320476
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1043758, 'Паразиты', 2019, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1043758.jpg', 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1043758', id FROM film WHERE kinopoisk_id = 1043758
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (566283, 'Сквозь снег', 2013, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/566283.jpg', 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '566283', id FROM film WHERE kinopoisk_id = 566283
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (279707, 'Токио!', 2008, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/279707.jpg', 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '279707', id FROM film WHERE kinopoisk_id = 279707
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (250278, 'Вторжение динозавра', 2006, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/250278.jpg', 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '250278', id FROM film WHERE kinopoisk_id = 250278
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (65770, 'Воспоминания об убийстве', 2003, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/65770.jpg', 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '65770', id FROM film WHERE kinopoisk_id = 65770
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 1320476
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 1043758
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 566283
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 279707
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 250278
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 65770
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-bong-joon-ho';

-- director-denis-villeneuve
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-denis-villeneuve', 'director', 'Дени Вильнёв', 'Шёпот в пустыне громче взрыва — и длится примерно столько же.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg', 415350, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (5458743, 'Дюна: Часть третья', 2026, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/5458743.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '5458743', id FROM film WHERE kinopoisk_id = 5458743
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4540126, 'Дюна: Часть вторая', 2024, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4540126.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4540126', id FROM film WHERE kinopoisk_id = 4540126
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (409424, 'Дюна', 2021, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/409424.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '409424', id FROM film WHERE kinopoisk_id = 409424
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (589290, 'Бегущий по лезвию 2049', 2017, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/589290.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '589290', id FROM film WHERE kinopoisk_id = 589290
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (718811, 'Прибытие', 2016, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/718811.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '718811', id FROM film WHERE kinopoisk_id = 718811
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (817324, 'Убийца', 2015, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/817324.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '817324', id FROM film WHERE kinopoisk_id = 817324
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (455194, 'Пленницы', 2013, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/455194.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '455194', id FROM film WHERE kinopoisk_id = 455194
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (673910, 'Враг', 2013, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/673910.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '673910', id FROM film WHERE kinopoisk_id = 673910
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (425400, 'Пожары', 2010, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/425400.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '425400', id FROM film WHERE kinopoisk_id = 425400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, poster_url, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (54574, 'Космос', 1996, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/54574.jpg', 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '54574', id FROM film WHERE kinopoisk_id = 54574
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 5458743
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 4540126
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 409424
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 589290
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 718811
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 817324
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 455194
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 673910
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 425400
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 54574
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-denis-villeneuve';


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
  WHERE c.slug = ANY (ARRAY['director-ridley-scott', 'director-martin-scorsese', 'director-bong-joon-ho', 'director-denis-villeneuve'])
    AND uc.is_planned IS FALSE
    AND uc.rating >= 1
  GROUP BY cf.collection_id, uc.user_id
) rated
JOIN (
  SELECT cf.collection_id, COUNT(*)::int AS total_count
  FROM collection_film cf
  JOIN collection c ON c.id = cf.collection_id
  WHERE c.slug = ANY (ARRAY['director-ridley-scott', 'director-martin-scorsese', 'director-bong-joon-ho', 'director-denis-villeneuve'])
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
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN ('director-ridley-scott', 'director-martin-scorsese', 'director-bong-joon-ho', 'director-denis-villeneuve'));
DELETE FROM collection_film
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN ('director-ridley-scott', 'director-martin-scorsese', 'director-bong-joon-ho', 'director-denis-villeneuve'));
DELETE FROM collection WHERE slug IN ('director-ridley-scott', 'director-martin-scorsese', 'director-bong-joon-ho', 'director-denis-villeneuve');

-- +goose StatementEnd
