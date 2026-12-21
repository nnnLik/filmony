-- Seed director collections from JSON. Regenerate: go run ./scripts/gen_director_collections_migration -json <manifest> -out db/migrations/...
-- +goose Up
-- +goose StatementBegin

-- director-ridley-scott
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-ridley-scott', 'director', 'Ридли Скотт', 'Британский режиссёр. «Чужой», «Бегущий по лезвию», «Гладиатор» — научная фантастика, историческая драма и визуальный масштаб.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg', 10015, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (6548088, 'Собачьи звёзды', 2026, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6548088', id FROM film WHERE kinopoisk_id = 6548088
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1207839, 'Гладиатор II', 2024, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1207839', id FROM film WHERE kinopoisk_id = 1207839
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1437923, 'Наполеон', 2023, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1437923', id FROM film WHERE kinopoisk_id = 1437923
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1289738, 'Последняя дуэль', 2021, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1289738', id FROM film WHERE kinopoisk_id = 1289738
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1449368, 'Дом Gucci', 2021, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1449368', id FROM film WHERE kinopoisk_id = 1449368
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (695548, 'Чужой: Завет', 2017, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '695548', id FROM film WHERE kinopoisk_id = 695548
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1041617, 'Все деньги мира', 2017, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1041617', id FROM film WHERE kinopoisk_id = 1041617
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (841700, 'Марсианин', 2015, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '841700', id FROM film WHERE kinopoisk_id = 841700
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (484611, 'Исход: Цари и боги', 2014, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '484611', id FROM film WHERE kinopoisk_id = 484611
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (662834, 'Советник', 2013, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '662834', id FROM film WHERE kinopoisk_id = 662834
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (727736, 'Ватикан', 2013, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '727736', id FROM film WHERE kinopoisk_id = 727736
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (467099, 'Прометей', 2012, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '467099', id FROM film WHERE kinopoisk_id = 467099
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (278177, 'Робин Гуд', 2010, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '278177', id FROM film WHERE kinopoisk_id = 278177
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (281449, 'Совокупность лжи', 2008, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '281449', id FROM film WHERE kinopoisk_id = 281449
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (252156, 'Гангстер', 2007, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '252156', id FROM film WHERE kinopoisk_id = 252156
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (77596, 'Хороший год', 2006, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '77596', id FROM film WHERE kinopoisk_id = 77596
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2602, 'Царство небесное', 2005, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2602', id FROM film WHERE kinopoisk_id = 2602
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (81542, 'Невидимые дети', 2005, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81542', id FROM film WHERE kinopoisk_id = 81542
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1952, 'Великолепная афера', 2003, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1952', id FROM film WHERE kinopoisk_id = 1952
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (612, 'Чёрный ястреб', 2001, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '612', id FROM film WHERE kinopoisk_id = 612
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (686, 'Ганнибал', 2001, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '686', id FROM film WHERE kinopoisk_id = 686
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (474, 'Гладиатор', 2000, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '474', id FROM film WHERE kinopoisk_id = 474
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2609, 'Солдат Джейн', 1997, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2609', id FROM film WHERE kinopoisk_id = 2609
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2610, 'Белый шквал', 1995, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2610', id FROM film WHERE kinopoisk_id = 2610
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2613, '1492: Завоевание рая', 1992, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2613', id FROM film WHERE kinopoisk_id = 2613
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2614, 'Тельма и Луиза', 1991, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2614', id FROM film WHERE kinopoisk_id = 2614
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2616, 'Чёрный дождь', 1989, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2616', id FROM film WHERE kinopoisk_id = 2616
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2615, 'Тот, кто меня бережет', 1987, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2615', id FROM film WHERE kinopoisk_id = 2615
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2617, 'Легенда', 1985, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2617', id FROM film WHERE kinopoisk_id = 2617
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (403, 'Бегущий по лезвию', 1982, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '403', id FROM film WHERE kinopoisk_id = 403
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (386, 'Чужой', 1979, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '386', id FROM film WHERE kinopoisk_id = 386
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2618, 'Дуэлянты', 1977, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2618', id FROM film WHERE kinopoisk_id = 2618
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (432729, 'Добряк', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '432729', id FROM film WHERE kinopoisk_id = 432729
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (471665, 'Queen & Country', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '471665', id FROM film WHERE kinopoisk_id = 471665
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (577224, 'Цвет освещения', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '577224', id FROM film WHERE kinopoisk_id = 577224
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (893109, 'Это то, что я делаю: Любовь и война в жизни фотографа', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '893109', id FROM film WHERE kinopoisk_id = 893109
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1043874, 'Battle of Britain', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1043874', id FROM film WHERE kinopoisk_id = 1043874
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4816564, 'Дороги к свободе', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4816564', id FROM film WHERE kinopoisk_id = 4816564
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4858987, 'You Should Be Dancing', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4858987', id FROM film WHERE kinopoisk_id = 4858987
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (5453107, 'Wraiths of the Broken Land', NULL, '[]'::json, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '5453107', id FROM film WHERE kinopoisk_id = 5453107
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 6548088
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 1207839
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 1437923
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 1289738
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 1449368
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 695548
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 1041617
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 841700
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 484611
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 662834
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 727736
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 467099
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 278177
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 13
FROM collection c
JOIN film f ON f.kinopoisk_id = 281449
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 14
FROM collection c
JOIN film f ON f.kinopoisk_id = 252156
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 15
FROM collection c
JOIN film f ON f.kinopoisk_id = 77596
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 16
FROM collection c
JOIN film f ON f.kinopoisk_id = 2602
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 17
FROM collection c
JOIN film f ON f.kinopoisk_id = 81542
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 18
FROM collection c
JOIN film f ON f.kinopoisk_id = 1952
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 19
FROM collection c
JOIN film f ON f.kinopoisk_id = 612
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 20
FROM collection c
JOIN film f ON f.kinopoisk_id = 686
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 21
FROM collection c
JOIN film f ON f.kinopoisk_id = 474
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 22
FROM collection c
JOIN film f ON f.kinopoisk_id = 2609
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 23
FROM collection c
JOIN film f ON f.kinopoisk_id = 2610
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 24
FROM collection c
JOIN film f ON f.kinopoisk_id = 2613
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 25
FROM collection c
JOIN film f ON f.kinopoisk_id = 2614
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 26
FROM collection c
JOIN film f ON f.kinopoisk_id = 2616
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 27
FROM collection c
JOIN film f ON f.kinopoisk_id = 2615
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 28
FROM collection c
JOIN film f ON f.kinopoisk_id = 2617
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 29
FROM collection c
JOIN film f ON f.kinopoisk_id = 403
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 30
FROM collection c
JOIN film f ON f.kinopoisk_id = 386
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 31
FROM collection c
JOIN film f ON f.kinopoisk_id = 2618
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 32
FROM collection c
JOIN film f ON f.kinopoisk_id = 432729
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 33
FROM collection c
JOIN film f ON f.kinopoisk_id = 471665
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 34
FROM collection c
JOIN film f ON f.kinopoisk_id = 577224
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 35
FROM collection c
JOIN film f ON f.kinopoisk_id = 893109
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 36
FROM collection c
JOIN film f ON f.kinopoisk_id = 1043874
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 37
FROM collection c
JOIN film f ON f.kinopoisk_id = 4816564
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 38
FROM collection c
JOIN film f ON f.kinopoisk_id = 4858987
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 39
FROM collection c
JOIN film f ON f.kinopoisk_id = 5453107
WHERE c.slug = 'director-ridley-scott'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-ridley-scott';

-- director-martin-scorsese
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-martin-scorsese', 'director', 'Мартин Скорсезе', 'Американский режиссёр. «Таксист», «Славные парни», «Ирландец» — Нью-Йорк, гангстеры и кино о кино.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg', 10988, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1077781, 'Убийцы цветочной луны', 2023, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1077781', id FROM film WHERE kinopoisk_id = 1077781
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1381246, 'Theodore Roosevelt', 2022, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1381246', id FROM film WHERE kinopoisk_id = 1381246
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1395023, 'Кризис личности: Только одна ночь', 2022, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1395023', id FROM film WHERE kinopoisk_id = 1395023
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4294789, 'Представьте, что вы в городе', 2021, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4294789', id FROM film WHERE kinopoisk_id = 4294789
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462305, 'Ирландец', 2019, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462305', id FROM film WHERE kinopoisk_id = 462305
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1269607, 'Rolling Thunder Revue: История Боба Дилана глазами Мартина Скорсезе', 2019, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1269607', id FROM film WHERE kinopoisk_id = 1269607
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (260898, 'Молчание', 2016, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '260898', id FROM film WHERE kinopoisk_id = 260898
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (842195, 'The New York Review of Books: Спор длиною в полвека', 2014, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '842195', id FROM film WHERE kinopoisk_id = 842195
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462682, 'Волк с Уолл-стрит', 2013, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462682', id FROM film WHERE kinopoisk_id = 462682
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (409389, 'Джордж Харрисон: Жизнь в материальном мире', 2011, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '409389', id FROM film WHERE kinopoisk_id = 409389
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462247, 'Хранитель времени', 2011, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462247', id FROM film WHERE kinopoisk_id = 462247
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462709, 'Письмо к Элиа', 2010, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462709', id FROM film WHERE kinopoisk_id = 462709
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (581029, 'Фран Лебовитц. Ораторское искусство', 2010, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '581029', id FROM film WHERE kinopoisk_id = 581029
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (397667, 'Остров проклятых', 2009, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '397667', id FROM film WHERE kinopoisk_id = 397667
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (272028, 'The Rolling Stones: Да будет свет', 2008, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '272028', id FROM film WHERE kinopoisk_id = 272028
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (81314, 'Отступники', 2006, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81314', id FROM film WHERE kinopoisk_id = 81314
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (153033, 'Нет пути назад: Боб Дилан', 2005, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '153033', id FROM film WHERE kinopoisk_id = 153033
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (6374, 'Авиатор', 2004, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6374', id FROM film WHERE kinopoisk_id = 6374
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (392923, 'Блюз', 2003, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '392923', id FROM film WHERE kinopoisk_id = 392923
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (678, 'Банды Нью-Йорка', 2002, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '678', id FROM film WHERE kinopoisk_id = 678
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4044, 'Воскрешая мертвецов', 1999, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4044', id FROM film WHERE kinopoisk_id = 4044
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (11076, 'Мое путешествие по Италии', 1999, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '11076', id FROM film WHERE kinopoisk_id = 11076
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (11077, 'Кундун', 1997, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '11077', id FROM film WHERE kinopoisk_id = 11077
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (2494, 'Казино', 1995, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2494', id FROM film WHERE kinopoisk_id = 2494
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (251584, 'История американского кино от Мартина Скорсезе', 1995, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '251584', id FROM film WHERE kinopoisk_id = 251584
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (11078, 'Эпоха невинности', 1993, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '11078', id FROM film WHERE kinopoisk_id = 11078
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7101, 'Мыс страха', 1991, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7101', id FROM film WHERE kinopoisk_id = 7101
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (350, 'Славные парни', 1990, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '350', id FROM film WHERE kinopoisk_id = 350
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7268, 'Нью-йоркские истории', 1989, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7268', id FROM film WHERE kinopoisk_id = 7268
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4396, 'Последнее искушение Христа', 1988, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4396', id FROM film WHERE kinopoisk_id = 4396
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4331, 'Цвет денег', 1986, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4331', id FROM film WHERE kinopoisk_id = 4331
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (9580, 'После работы', 1985, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '9580', id FROM film WHERE kinopoisk_id = 9580
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (6412, 'Король комедии', 1982, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6412', id FROM film WHERE kinopoisk_id = 6412
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (374, 'Бешеный бык', 1980, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '374', id FROM film WHERE kinopoisk_id = 374
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (9296, 'Последний вальс', 1978, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '9296', id FROM film WHERE kinopoisk_id = 9296
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (11080, 'Американский парень', 1978, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '11080', id FROM film WHERE kinopoisk_id = 11080
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7473, 'Нью-Йорк, Нью-Йорк', 1977, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7473', id FROM film WHERE kinopoisk_id = 7473
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (358, 'Таксист', 1976, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '358', id FROM film WHERE kinopoisk_id = 358
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7742, 'Алиса здесь больше не живет', 1974, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7742', id FROM film WHERE kinopoisk_id = 7742
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (3880, 'Злые улицы', 1973, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '3880', id FROM film WHERE kinopoisk_id = 3880
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (11082, 'Берта по прозвищу «Товарный вагон»', 1972, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '11082', id FROM film WHERE kinopoisk_id = 11082
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (11083, 'Уличная сцена', 1970, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '11083', id FROM film WHERE kinopoisk_id = 11083
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (31411, 'Убийцы медового месяца', 1970, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '31411', id FROM film WHERE kinopoisk_id = 31411
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (9734, 'Кто стучится в дверь ко мне?', 1967, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '9734', id FROM film WHERE kinopoisk_id = 9734
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (817919, 'Нью-Йорк... Точка плавления', 1966, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '817919', id FROM film WHERE kinopoisk_id = 817919
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1057245, 'Рузвельт', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1057245', id FROM film WHERE kinopoisk_id = 1057245
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (5070755, 'The Wager: A Tale of Shipwreck, Mutiny, and Murder', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '5070755', id FROM film WHERE kinopoisk_id = 5070755
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (5454653, 'A Life of Jesus', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '5454653', id FROM film WHERE kinopoisk_id = 5454653
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (5515514, 'The Old Blue Eyes', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '5515514', id FROM film WHERE kinopoisk_id = 5515514
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7054416, 'Home', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7054416', id FROM film WHERE kinopoisk_id = 7054416
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7572808, 'Midnight Vendetta', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7572808', id FROM film WHERE kinopoisk_id = 7572808
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (7728074, 'The Grateful Dead', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '7728074', id FROM film WHERE kinopoisk_id = 7728074
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (9147466, 'What Happens at Night', NULL, '[]'::json, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '9147466', id FROM film WHERE kinopoisk_id = 9147466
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
JOIN film f ON f.kinopoisk_id = 1381246
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 1395023
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 4294789
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 462305
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 1269607
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 260898
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 842195
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 462682
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 409389
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 462247
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 462709
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 581029
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 13
FROM collection c
JOIN film f ON f.kinopoisk_id = 397667
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 14
FROM collection c
JOIN film f ON f.kinopoisk_id = 272028
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 15
FROM collection c
JOIN film f ON f.kinopoisk_id = 81314
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 16
FROM collection c
JOIN film f ON f.kinopoisk_id = 153033
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 17
FROM collection c
JOIN film f ON f.kinopoisk_id = 6374
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 18
FROM collection c
JOIN film f ON f.kinopoisk_id = 392923
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 19
FROM collection c
JOIN film f ON f.kinopoisk_id = 678
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 20
FROM collection c
JOIN film f ON f.kinopoisk_id = 4044
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 21
FROM collection c
JOIN film f ON f.kinopoisk_id = 11076
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 22
FROM collection c
JOIN film f ON f.kinopoisk_id = 11077
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 23
FROM collection c
JOIN film f ON f.kinopoisk_id = 2494
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 24
FROM collection c
JOIN film f ON f.kinopoisk_id = 251584
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 25
FROM collection c
JOIN film f ON f.kinopoisk_id = 11078
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 26
FROM collection c
JOIN film f ON f.kinopoisk_id = 7101
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 27
FROM collection c
JOIN film f ON f.kinopoisk_id = 350
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 28
FROM collection c
JOIN film f ON f.kinopoisk_id = 7268
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 29
FROM collection c
JOIN film f ON f.kinopoisk_id = 4396
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 30
FROM collection c
JOIN film f ON f.kinopoisk_id = 4331
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 31
FROM collection c
JOIN film f ON f.kinopoisk_id = 9580
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 32
FROM collection c
JOIN film f ON f.kinopoisk_id = 6412
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 33
FROM collection c
JOIN film f ON f.kinopoisk_id = 374
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 34
FROM collection c
JOIN film f ON f.kinopoisk_id = 9296
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 35
FROM collection c
JOIN film f ON f.kinopoisk_id = 11080
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 36
FROM collection c
JOIN film f ON f.kinopoisk_id = 7473
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 37
FROM collection c
JOIN film f ON f.kinopoisk_id = 358
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 38
FROM collection c
JOIN film f ON f.kinopoisk_id = 7742
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 39
FROM collection c
JOIN film f ON f.kinopoisk_id = 3880
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 40
FROM collection c
JOIN film f ON f.kinopoisk_id = 11082
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 41
FROM collection c
JOIN film f ON f.kinopoisk_id = 11083
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 42
FROM collection c
JOIN film f ON f.kinopoisk_id = 31411
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 43
FROM collection c
JOIN film f ON f.kinopoisk_id = 9734
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 44
FROM collection c
JOIN film f ON f.kinopoisk_id = 817919
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 45
FROM collection c
JOIN film f ON f.kinopoisk_id = 1057245
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 46
FROM collection c
JOIN film f ON f.kinopoisk_id = 5070755
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 47
FROM collection c
JOIN film f ON f.kinopoisk_id = 5454653
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 48
FROM collection c
JOIN film f ON f.kinopoisk_id = 5515514
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 49
FROM collection c
JOIN film f ON f.kinopoisk_id = 7054416
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 50
FROM collection c
JOIN film f ON f.kinopoisk_id = 7572808
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 51
FROM collection c
JOIN film f ON f.kinopoisk_id = 7728074
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 52
FROM collection c
JOIN film f ON f.kinopoisk_id = 9147466
WHERE c.slug = 'director-martin-scorsese'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-martin-scorsese';

-- director-bong-joon-ho
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-bong-joon-ho', 'director', 'Пон Джун-хо', 'Южнокорейский режиссёр. «Паразиты», «Воспоминания об убийстве» — сатира, триллер и резкая социальная оптика.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg', 493688, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4458854, 'Элли', 2027, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4458854', id FROM film WHERE kinopoisk_id = 4458854
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1320476, 'Микки 17', 2025, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1320476', id FROM film WHERE kinopoisk_id = 1320476
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (1043758, 'Паразиты', 2019, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1043758', id FROM film WHERE kinopoisk_id = 1043758
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (909848, 'Окча', 2017, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '909848', id FROM film WHERE kinopoisk_id = 909848
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (566283, 'Сквозь снег', 2013, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '566283', id FROM film WHERE kinopoisk_id = 566283
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (410597, 'Мать', 2009, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '410597', id FROM film WHERE kinopoisk_id = 410597
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (279707, 'Токио!', 2008, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '279707', id FROM film WHERE kinopoisk_id = 279707
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (250278, 'Вторжение динозавра', 2006, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '250278', id FROM film WHERE kinopoisk_id = 250278
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (65770, 'Воспоминания об убийстве', 2003, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '65770', id FROM film WHERE kinopoisk_id = 65770
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4363472, 'Идентичность 20', 2003, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4363472', id FROM film WHERE kinopoisk_id = 4363472
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (65859, 'Лающие собаки никогда не кусают', 2000, '[]'::json, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '65859', id FROM film WHERE kinopoisk_id = 65859
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 4458854
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 1320476
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 1043758
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 909848
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 566283
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 410597
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 279707
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 250278
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 65770
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 4363472
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 65859
WHERE c.slug = 'director-bong-joon-ho'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-bong-joon-ho';

-- director-denis-villeneuve
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-denis-villeneuve', 'director', 'Дени Вильнёв', 'Канадский режиссёр. «Дюна», «Прибытие», «Пленницы» — медитативная фантастика и напряжённый триллер.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg', 415350, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (6789595, 'Бонд 26', 2028, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6789595', id FROM film WHERE kinopoisk_id = 6789595
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (5458743, 'Дюна: Часть третья', 2026, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '5458743', id FROM film WHERE kinopoisk_id = 5458743
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (4540126, 'Дюна: Часть вторая', 2024, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '4540126', id FROM film WHERE kinopoisk_id = 4540126
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (409424, 'Дюна', 2021, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '409424', id FROM film WHERE kinopoisk_id = 409424
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (589290, 'Бегущий по лезвию 2049', 2017, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '589290', id FROM film WHERE kinopoisk_id = 589290
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (718811, 'Прибытие', 2016, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '718811', id FROM film WHERE kinopoisk_id = 718811
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (817324, 'Убийца', 2015, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '817324', id FROM film WHERE kinopoisk_id = 817324
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (455194, 'Пленницы', 2013, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '455194', id FROM film WHERE kinopoisk_id = 455194
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (673910, 'Враг', 2013, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '673910', id FROM film WHERE kinopoisk_id = 673910
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (425400, 'Пожары', 2010, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '425400', id FROM film WHERE kinopoisk_id = 425400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (406687, 'Политех', 2008, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '406687', id FROM film WHERE kinopoisk_id = 406687
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (941701, 'Un cri au bonheur', 2007, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '941701', id FROM film WHERE kinopoisk_id = 941701
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (56353, 'Водоворот', 2000, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '56353', id FROM film WHERE kinopoisk_id = 56353
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (56230, '32 августа на Земле', 1998, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '56230', id FROM film WHERE kinopoisk_id = 56230
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (54574, 'Космос', 1996, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '54574', id FROM film WHERE kinopoisk_id = 54574
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (462565, 'Клеопатра', NULL, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '462565', id FROM film WHERE kinopoisk_id = 462565
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (573924, 'Свидание с Рамой', NULL, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '573924', id FROM film WHERE kinopoisk_id = 573924
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (718229, 'The Son', NULL, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '718229', id FROM film WHERE kinopoisk_id = 718229
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (kinopoisk_id, title, year, genres, primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url)
VALUES (5501631, 'Nuclear War: A Scenario', NULL, '[]'::json, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
ON CONFLICT (kinopoisk_id) DO NOTHING;
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '5501631', id FROM film WHERE kinopoisk_id = 5501631
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 6789595
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 5458743
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 4540126
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 409424
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 589290
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 718811
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 817324
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 455194
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 673910
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 425400
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 406687
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 941701
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 56353
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 13
FROM collection c
JOIN film f ON f.kinopoisk_id = 56230
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 14
FROM collection c
JOIN film f ON f.kinopoisk_id = 54574
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 15
FROM collection c
JOIN film f ON f.kinopoisk_id = 462565
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 16
FROM collection c
JOIN film f ON f.kinopoisk_id = 573924
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 17
FROM collection c
JOIN film f ON f.kinopoisk_id = 718229
WHERE c.slug = 'director-denis-villeneuve'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 18
FROM collection c
JOIN film f ON f.kinopoisk_id = 5501631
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
