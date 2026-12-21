-- Director collection data migration. Regenerate via gen_director_collections_migration.
-- +goose Up
-- +goose StatementBegin

-- director-ingmar-bergman
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-ingmar-bergman', 'director', 'Ингмар Бергман', 'Швед, который снимал душу крупным планом — страх, веру и тишину между репликами.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg', 16550, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (721735, 'Соната призраков', 2007, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/721735.jpg', NULL, 'Это пьеса о мудрости, которая приходит с годами, когда накоплен жизненный опыт и искусство созерцания целого наконец проявляет себя. Большинство людей, по мнению Стриндберга, довольствуются воображаемым счастьем и скрывают свои беды...', 'tt2526036', 86, 6.7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '721735', id FROM film WHERE kinopoisk_id = 721735
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (84215, 'Сарабанда', 2003, '["драма","музыка"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/84215.jpg', NULL, 'Бывшие супруги вновь встречаются после долгой разлуки, но их отношения всё так же волнующи и непредсказуемы, ведь в их семье зреет новый конфликт.

Юная Карин стремится вырваться из-под опеки своего строгого отца. И только Марианна, не забывшая свою молодость, способна понять вольный романтический нрав своей любимой внучки.', 'tt0299478', 110, 7.2, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '84215', id FROM film WHERE kinopoisk_id = 84215
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (365858, 'Люди кино', 2000, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/365858.jpg', NULL, 'Шведский актёр и режиссёр Виктор Шёстрём хочет снять фильм «Возница» по одноимённому рассказу Сельмы Лагерлёф — первой женщины-лауреата Нобелевской премии. Жизнь каждого из них сложилась очень тяжело, и поэтому оба они хотят создать нечто очень далёкое от реальности, но при этом похожее на неё. И писательница, и режиссёр по-своему видят решение этой задачи. У присутствующих на просмотре фильма оператора Юлиуса Яэнзона и актрисы Торы Тейе также имеется своё мнение по этому поводу. Сможет ли Виктор перенести на экран именно тот образ, который мечтала создать Сельма, и поймут ли Юлиус и Тора, что искусство выше жизни?', 'tt0303764', 100, 6.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '365858', id FROM film WHERE kinopoisk_id = 365858
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (326012, 'Фигляр, шумящий на помосте', 1997, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/326012.jpg', NULL, 'Действие происходит в середине 1920-х годов. Карл Окерблум, непризнанный изобретатель, забрасывающий патентные ведомства своими предложениями, после очередной неконтролируемой вспышки гнева находится в лечебнице. Там он знакомится с безумным профессором Фоглером. У Карла рождается гениальная идея первого в мире звукового фильма. Выйдя из больницы, он со своей невестой снимает фильм, однако крупные фирмы не проявляют к нему интереса. Поэтому ему приходится самостоятельно разъезжать по городам и весям, демонстрируя свой шедевр…', 'tt0119496', 119, 7.3, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '326012', id FROM film WHERE kinopoisk_id = 326012
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (338126, 'Последний вздох', 1994, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/338126.jpg', NULL, 'Фильм рассказывает о золотом веке шведского кино, а также вымышленную историю о том, как позабытый режиссёр Георг Клеркер посещает своего давнего знакомого с попыткой вернуть свою карьеру.', NULL, 60, 6.2, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '338126', id FROM film WHERE kinopoisk_id = 338126
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (343167, 'Маркиза де Сад', 1992, '["история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/343167.jpg', NULL, 'Кем же он был, Донасьен Альфонс Франсуа маркиз де Сад? Психически больным извращенцем или бунтарем против лицемерного общества? Действие происходит в интереснейшую эпоху, точнее — на сломе эпох. «Галантный» 18-й век обрывает Великая Французская революция.', 'tt0104819', 105, 6.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '343167', id FROM film WHERE kinopoisk_id = 343167
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (368073, 'Двое благословенных', 1985, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/368073.jpg', NULL, 'Они были благословенны, как Адам и Ева, но супружеская жизнь довела каждого из них до депрессии.', NULL, 81, 6.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '368073', id FROM film WHERE kinopoisk_id = 368073
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (104825, 'Фанни и Александр. Хроника создания фильма', 1984, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/104825.jpg', NULL, 'Документальный фильм о работе над картиной «Фанни и Александер» режиссера Ингмара Бергмана.', 'tt0090955', 110, 7.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '104825', id FROM film WHERE kinopoisk_id = 104825
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (254970, 'После репетиции', 1984, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/254970.jpg', NULL, 'Театральный режиссер Хенрик Воглер часто остается после репетиций один, чтобы в одиночестве поразмыслить над постановками. В этот день в театр неожиданно возвращается Анна, ведущая актриса, якобы в поисках утерянного браслета, которого у нее никогда не было.

Анна рассказывает Воглеру о том, как ненавидит свою умершую мать, которая была любовницей режиссера и алкоголичкой. Ее слова погружают Воглера в воспоминания о взбалмошной Ракель, к которой он испытывал странное чувство симпатии и отторжения. Однако вечер ещё не окончен, и Воглеру еще предстоит узнать многое другое…', 'tt0087193', 75, 7.5, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '254970', id FROM film WHERE kinopoisk_id = 254970
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1224674, 'Фанни и Александр', 1983, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1224674.jpg', NULL, 'История семьи Экдаль, увиденная глазами двух детей — сестры и брата Фанни и Александра. Пока семья едина и неразлучна, дети счастливы и без страха могут предаваться чудесным мечтам. С потерей близких людей в них растет чувство горечи и неприязни к миру. Но там, где Фанни пытается сохранить чистую душу, Александр замыкается в тёмном и жестоком внутреннем мирке.', 'tt6725158', NULL, 8.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1224674', id FROM film WHERE kinopoisk_id = 1224674
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (8400, 'Фанни и Александр', 1982, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/8400.jpg', 'Беспечная жизнь детей семьи Экдаль заканчивается после смерти отца. Драма Ингмара Бергмана — четыре «Оскара»', 'История семьи Экдаль, увиденная глазами двух детей — сестры и брата Фанни и Александра. Пока семья едина и неразлучна, дети счастливы и без страха могут предаваться чудесным мечтам. С потерей близких людей в них растет чувство горечи и неприязни к миру. Но там, где Фанни пытается сохранить чистую душу, Александр замыкается в тёмном и жестоком внутреннем мирке.', 'tt0083922', 188, 7.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '8400', id FROM film WHERE kinopoisk_id = 8400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (104824, 'Из жизни марионеток', 1980, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/104824.jpg', 'Семейный кризис в жизни внешне успешной пары приводит к трагедии. Психологическая драма Ингмара Бергмана', 'В глазах окружающих брак Петера и Марианны – предмет зависти и восхищения. Он – крупный бизнесмен. Она – модный дизайнер. Но в этом благополучном мире привязанность супругов уживается с презрением, бессилием, злобой и депрессией. Загнанный в угол супруг оказывается на грани нервного срыва. Не дождавшись помощи, он решается на крайние меры…', 'tt0080397', 104, 7.7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '104824', id FROM film WHERE kinopoisk_id = 104824
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (343278, 'Форё, документальный фильм 1979 года', 1979, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/343278.jpg', NULL, 'Обеспокоенный массовым отъездом молодежи из провинции в Стокгольм, Ингмар Бергман снял документальный фильм о любимом острове...', 'tt0079187', 103, 6.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '343278', id FROM film WHERE kinopoisk_id = 343278
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (924, 'Осенняя соната', 1978, '["драма","музыка"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/924.jpg', 'Приезд знаменитой матери в дом взрослой дочери обнажает старый конфликт. Камерная драма Ингмара Бергмана', 'Эва, жена деревенского пастора, приглашает к себе в гости свою мать, Шарлотту, с которой не встречалась уже семь лет. Её мать — всемирно известная пианистка, женщина талантливая, эгоистичная, стареющая, похоронившая нескольких мужей. Эва не столь талантлива, как мать, хотя тоже неплохо играет на фортепиано, написала две книги; но главное её призвание — быть хозяйкой дома, женой, матерью и любящей сестрой. При этом всё в её жизни складывается несчастливо: мужа она очень уважает, но не любит по-настоящему, их сын утонул в четырёхлетнем возрасте, да и мать никогда не любила её. Эва забирает из больницы свою больную сестру Хелену, страдающую параличом, речь которой понимает лишь она одна.', 'tt0077711', 99, 7.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '924', id FROM film WHERE kinopoisk_id = 924
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (31603, 'Змеиное яйцо', 1977, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/31603.jpg', NULL, 'Американец Абель Розенберг, вместе с братом и его женой приезжает в Германию. По загадочным причинам брат кончает жизнь самоубийством.

Мануэлла становится проституткой. Поиски работы приводят Абеля в клинику Святой Анны, где он раскрывает жуткую тайну психологических и химических экспериментов над людьми...', 'tt0076686', 120, 7.1, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '31603', id FROM film WHERE kinopoisk_id = 31603
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (22418, 'Лицом к лицу', 1976, '["драма","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/22418.jpg', NULL, 'Фильм повествует о психиатре Йенни Исакссон, страдающей от умственной болезни. Вместе с мужем, который также является психиатром, они успешны в работе, но медленно и неумолимо ее психическое состояние продолжает ухудшаться. Йенни неотступно преследуют призраки прошлого, в результате чего она в конечном счете оказывается не в состоянии функционировать как жена, доктор или личность.', 'tt0074147', 135, 7.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '22418', id FROM film WHERE kinopoisk_id = 22418
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (60166, 'Волшебная флейта', 1975, '["мелодрама","фэнтези","комедия","музыка"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/60166.jpg', NULL, 'Принц Тамино убегает от преследующей его огромной змеи. На сцене появляются три дамы в чёрных платьях — служанки Царицы Ночи. Желая спасти принца, они разрубают змею на три части. Они рассказывают своей госпоже о Тамино.

Очнувшись, Тамино слышит звук флейты птицелова Папагено. Он появляется на сцене в птичьих перьях, с птичьими клетками в руках, и рассказывает Тамино, как ему удалось убить страшную змею. Явившиеся три дамы наказывают лжеца, запирая его рот на замок. Принцу Тамино они вручают портрет прекрасной девушки, дочери Царицы Ночи Памины. Почувствав в сердце любовь, Тамино решается на поиски красавицы. Появляется Царица Ночи и обещает принцу свою дочь в жёны, если он освободит ее из плена в замке её отца — волшебника Зорастро. По её приказу три дамы вручают Тамино волшебную флейту, которая поможет ему миновать опасности и счастливо пройти через все препятствия. С губ Папагено они снимают замок и дарят ему волшебные колокольчики. Именно он должен сопровождать принца. Тамино и Папагено в сопровождении троих юношей отправляются в путь.', 'tt0073822', 135, 7.7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '60166', id FROM film WHERE kinopoisk_id = 60166
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1083065, 'Сцены из супружеской жизни', 1974, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1083065.jpg', 'Что остаётся от любви спустя годы брака? Шедевр Ингмара Бергмана — один из самых честных фильмов об отношениях', 'Фильм состоит из шести «сцен», каждая из которых представляет собой фрагмент двадцатилетней совместной жизни Марианны и Йохана. Вначале подробно, шаг за шагом показано, как аборт, неверность и лицемерие постепенно приводят семью к разводу. Но развод неожиданно оказывается отличным поводом проявить друг к другу понимание, сострадание, искренность — и вот уже чувства бывших супругов друг к другу вспыхивают с новой силой.', 'tt6725014', 169, 8.1, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '1083065', id FROM film WHERE kinopoisk_id = 1083065
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (82496, 'Сцены из супружеской жизни', 1973, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/82496.jpg', NULL, 'Юхан и Марианна – образцовая пара. Вот уже много лет они состоят в браке, который ничто не может омрачить - ни легкие размолвки, ни однообразие повседневной жизни. Но однажды Юхан объявляет Марианне, что уходит от нее к новой возлюбленной. Признание мужа потрясает Марианну. Она еще пытается найти компромисс, и все же ничто не в силах предотвратить катастрофу – ни позднее раскаяние, ни жажда примирения. Развод неизбежен, как неизбежна новая история сближения истерзанных сердец.', 'tt0070644', NULL, 8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '82496', id FROM film WHERE kinopoisk_id = 82496
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (66517, 'Шепоты и крики', 1972, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/66517.jpg', 'Кто тяжелее переживает скорую смерть Агнес — горничная или родные сёстры? «Оскар» за лучшую работу оператора', 'Три сестры с детства были неразлучны, но с возрастом отношения их испортились, из любви превратившись в скрытую неприязнь. Однако теперь, когда одна из них на пороге смерти, им снова приходится объединиться и найти что-то общее. Но самым понимающим и внимательным человеком оказывается простая служанка.', 'tt0069467', 92, 7.8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '66517', id FROM film WHERE kinopoisk_id = 66517
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (13943, 'Прикосновение', 1971, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/13943.jpg', NULL, 'Любовь к археологу Дэвиду позволяет Карин раскрыть глаза на то, что вся ее добропорядочная жизнь с мужем сплошной обман и самообольщение. Соприкосновение с незнакомцем заставляет её осознать, что вокруг ледяной холод иллюзии счастья, а внезапно вспыхнувшая страсть — последняя надежда вырваться из этого холода, погрузившись в свет настоящей жизни...', 'tt0066826', 115, 6.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '13943', id FROM film WHERE kinopoisk_id = 13943
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15174, 'Страсть', 1969, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15174.jpg', 'Отшельник в разводе сближается с потерявшей семью женщиной. Драма Ингмара Бергмана о темной стороне страсти', 'Расставшись с женой, Андреас Винкельман уезжает на остров. Он ведет замкнутый образ жизни, пока случай не сводит его с соседями: архитектором Элисом, его супругой Эвой и их подругой Анной. Между ними складываются доверительные отношения, которые в скором времени перестают быть просто приятельскими. Эва становится любовницей Андреаса, а Анна – его новой подругой. Чем глубже связь Андреаса с женщинами, тем сложнее ему контролировать свои чувства и поступки...', 'tt0064793', 101, 7.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15174', id FROM film WHERE kinopoisk_id = 15174
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (254765, 'Ритуал', 1969, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/254765.jpg', NULL, 'Гастролирующая труппа варьете вызвана к судье, так как один из их номеров показался зрителям непристойным. Безжалостный допрос заставляет актёров усомниться в смысле их ремесла, но «ритуал» всепобеждающего искусства настигает самого судью.', 'tt0064897', 72, 7.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '254765', id FROM film WHERE kinopoisk_id = 254765
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (466913, 'Форё, документальный фильм', 1969, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/466913.jpg', NULL, 'Остров Форё знаком киноманам всего мира прежде всего, как место съемок легендарных бергмановских шедевров «Персона», «Страсть» и «Сквозь тусклое стекло». С этим островом связана и биография самого режиссера, обитавшего на Форё без малого полвека.

В 1969 году, обеспокоенный массовым отъездом молодежи из провинции в Стокгольм, Ингмар Бергман снял документальный фильм о любимом острове, который шведские критики сразу же признали одним из лучших полотен режиссера.', NULL, 57, 6.5, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '466913', id FROM film WHERE kinopoisk_id = 466913
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15176, 'Стыд', 1968, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15176.jpg', 'Пара прячется от войны на острове, но туда приходят солдаты. Одна из самых беспощадных драм Ингмара Бергмана', 'Ян Розенберг — композитор и руководитель симфонического оркестра, а его жена Ева — скрипачка. У Яна болезнь сердца, и врач рекомендовал супругам поселиться на острове в Балтийском море. Тем временем, начинается война, которая затрагивает супругов, и их спокойной жизни настаёт конец.', 'tt0063611', 103, 7.8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15176', id FROM film WHERE kinopoisk_id = 15176
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15178, 'Час волка', 1968, '["драма","детектив","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15178.jpg', 'Муж и жена тонут в галлюцинациях. Сюрреализм, страх и безумие в экзистенциальном хорроре Ингмара Бергмана', 'Художник Йохан Борг с женой Альмой приезжает в маленький домик на краю земли. Йохан рисует, жена занимается домом, их жизнь тиха и однообразна, в ней много молчания, но они довольны. Но на острове, кроме них, живут загадочные аристократы, которые восхищаются творчеством Йохана и однажды приглашают чету Борг на вечеринку.', 'tt0063759', 88, 7.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15178', id FROM film WHERE kinopoisk_id = 15178
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (931, 'Стимуляция', 1967, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/931.jpg', NULL, '«Стимуляция» представляет собой серию короткометражных фильмов. В ней фигурируют Ferrari, поездка в место, где проживают бывшие соседи Чаплина и многое другое.', 'tt0062306', 105, 5.7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '931', id FROM film WHERE kinopoisk_id = 931
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (79506, 'Персона', 1966, '["триллер","драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/79506.jpg', 'Онемевшая актриса уезжает к морю, чтобы снова заговорить. Выдающаяся экзистенциальная драма Ингмара Бергмана', 'Знаменитая актриса внезапно перестает разговаривать. Никто не понимает, что с ней происходит, и психиатр отправляет ее с сиделкой на море. Актриса молчит и слушает, сиделка постоянно разговаривает, а границы между личностями двух женщин постепенно размываются.', 'tt0060827', 85, 7.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '79506', id FROM film WHERE kinopoisk_id = 79506
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (160469, 'Не говоря о всех этих женщинах', 1964, '["комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/160469.jpg', 'Критик беседует с любовницами музыканта, чтобы написать его биографию. Ингмар Бергман в амплуа автора комедии', 'Музыкальный критик Корнелиус – самовлюбленный франт – намеревается написать книгу о выдающемся виолончелисте. С этой целью он прибывает на виллу, где музыкант живет в окружении влюбленных в него женщин. Под видом биографа Корнелиус выискивает компромат на маэстро. Однако не так то просто добиться желаемого результата, когда в дело вмешиваются женщины, и смерть ходит по пятам…', 'tt0058124', 80, 5.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '160469', id FROM film WHERE kinopoisk_id = 160469
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (94231, 'Молчание', 1963, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/94231.jpg', 'Мальчик Юхан, его мать и тётя попадают в призрачный город. Один из самых скандальных фильмов Ингмара Бергмана', 'Молчание и одиночество - вот ключ к истории двух сестер в вымышленной стране, в несуществующем отеле, в загадочном поезде. Три близких человека - сестры и сын одной из них - скучают, ждут перемен и пытаются услышать хоть что-то сквозь молчание.', 'tt0057611', 95, 7.8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '94231', id FROM film WHERE kinopoisk_id = 94231
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (363330, 'Игра снов', 1963, '["драма","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/363330.jpg', NULL, 'Дочь бога Индры спускается на Землю, чтобы на собственной шкуре проверить и испытать человеческую жизнь.', 'tt0129891', 113, 6.7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '363330', id FROM film WHERE kinopoisk_id = 363330
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15183, 'Причастие', 1962, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15183.jpg', 'Один день из жизни сомневающегося в своей вере священника. Глубокая притча Ингмара Бергмана', 'В одно из промозглых воскресений сельский священник из небольшого прихода выступает с утренней проповедью перед редкими прихожанами. Он болен, терзаем сомнениями и внутренним беспокойством. С потерей любимой жены жизнь пастора потеряла прежний смысл. Ему кажется, что он утратил связь с Богом и это угнетает его. Погруженный в собственные переживания, он не в силах помочь ближним, нуждающимся в его поддержке. Он страдает от отсутствия любви, не замечая рядом женщины, которая его страстно любит.', NULL, 81, 7.8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15183', id FROM film WHERE kinopoisk_id = 15183
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15186, 'Сквозь тёмное стекло', 1961, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15186.jpg', 'Душевнобольная Карин ожидает пришествия Бога. Оскароносная драма, открывающая «трилогию веры» Ингмара Бергмана', 'Только что вышедшая из психиатрической лечебницы Карин отдыхает на острове вместе со своим мужем Мартином, отцом Дэвидом и младшим братом Фредериком. Карин страдает галлюцинациями и истерическими припадками — ей кажется, что ее посещает Бог.', 'tt0055499', 91, 7.8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15186', id FROM film WHERE kinopoisk_id = 15186
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15188, 'Девичий источник', 1960, '["драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15188.jpg', 'Невинная Карин встречает в лесу трёх бродяг. Оскароносный шедевр Ингмара Бергмана, снятый по шведской балладе', 'Юная Карин, избалованная родительской заботой и любовью, протанцевала всю ночь и проспала заутреню. Но канон требует, чтобы непорочная девушка совершила паломничество в далекую церковь. Карин покидает хутор вместе со сводной сестрой-язычницей. Она держит путь через глухой лес, где судьба готовит ей страшную встречу с тремя бродягами.', 'tt0053976', 89, 7.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15188', id FROM film WHERE kinopoisk_id = 15188
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (94243, 'Дьявольское око', 1960, '["драма","фэнтези","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/94243.jpg', 'Всего за сутки Дон Жуан должен сбить с пути истинного пасторскую дочку. Остроумная комедия Ингмара Бергмана', 'Целомудренная девушка для дьявола, в буквальном смысле, что бельмо на глазу. Чтобы избавить себя от этой напасти, властитель ада призывает Дон Жуана. Великий грешник должен соблазнить 20-летнюю дочь пастора, очаровательную Бритт-Мари прежде, чем она выйдет замуж и потеряет девственность. В распоряжении распутника всего лишь день и ночь…', 'tt0053772', 87, 7.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '94243', id FROM film WHERE kinopoisk_id = 94243
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (368080, 'Буря', 1959, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/368080.jpg', NULL, 'Разведённый стареющий джентльмен пытается найти мир и покой в доме, где он когда-то жил с женой и дочерью. Он проводит время в общении с местным кондитером и игрой в шахматы со своим братом. Спокойствие дома нарушается, когда этажом выше заселяются новые соседи.', NULL, 91, 6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '368080', id FROM film WHERE kinopoisk_id = 368080
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15189, 'Лицо', 1958, '["драма","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15189.jpg', 'Театральная труппа мстит за насмешки надменной публике.  Трагикомедия Ингмара Бергмана, отмеченная в Венеции', 'Преследуемая кредиторами экстравагантная труппа «Магнетического Целебного Театра доктора Фоглера» останавливается на ночлег в доме консула Эгермана. Его именитые обитатели не прочь развлечься, а заодно и разоблачить искусство «фигляров». Альберт Фоглер молча сносит насмешки и издевательства. Но стоит только начаться представлению, реванш неизбежен…', 'tt0051365', 102, 7.7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15189', id FROM film WHERE kinopoisk_id = 15189
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (15191, 'У истоков жизни', 1958, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/15191.jpg', NULL, 'Сесилия, находящаяся на третьем месяце беременности, попадает в больницу с сильными болями. У неё случается выкидыш. Она считает, что в этом виноваты её муж Андерс, в душе не желавший иметь ребёнка, и она сама, недостаточно сильно его любившая. Она решает, что не будет больше иметь детей. В палате она знакомится с двумя другими беременными. Стина, которой скоро рожать, счастлива в браке и очень хочет ребёнка, однако роды всё откладываются: она явно перенашивает его. Юная Ёрдис находится на распутье — её парень хочет заставить её сделать аборт, однако однажды это с ней уже случилось, и она не хочет повторения этого кошмара. С другой стороны, она страшится возвращаться домой, где её ждёт строгая мать.', 'tt0052017', 84, 7.5, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '15191', id FROM film WHERE kinopoisk_id = 15191
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (425, 'Седьмая печать', 1957, '["драма","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/425.jpg', 'Рыцарь играет в шахматы со Смертью в разгар чумы. Один из главных фильмов Бергмана — и мирового кинематографа', 'В середине XIV века рыцарь Антониус Блок и его оруженосец возвращаются после десяти лет крестовых походов в родную Швецию. Блок устал от жизни и не видит ничего, ради чего стоило бы продолжать влачить существование. Но прежде он хочет убедиться, что бог существует.', 'tt0050976', 96, 8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '425', id FROM film WHERE kinopoisk_id = 425
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (508, 'Земляничная поляна', 1957, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/508.jpg', 'Пожилой профессор путешествует по своим воспоминаниям. Один из любимейших фильмов Тарковского', '78-летний профессор из Стокгольма вспоминает и пересматривает разочарования своей долгой жизни. Вместе с женой сына он едет на машине на вручение почётной премии, посещая по пути места, где прошла его молодость, встречая разных людей и старых знакомых, вспоминая сны и былое.', 'tt0050986', 92, 8, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '508', id FROM film WHERE kinopoisk_id = 508
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (368081, 'Венецианка', 1957, '["драма","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/368081.jpg', NULL, 'Главный герой — юный красавчик, провинциал Юлио — приехал в Венецию и приглянулся двум богатым венецианкам: вдове Андзеле и замужней даме Вальери. А дальше удача не заставляет себя ждать, все как на карнавале, а какой же карнавал без чувственности, интриг и страстей.', NULL, 56, 5.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '368081', id FROM film WHERE kinopoisk_id = 368081
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (70769, 'Женские грезы', 1955, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/70769.jpg', NULL, 'Один день из жизни двух совершенно непохожих женщин. Одна из них, еще совсем ребенок, слишком легкомысленна и падка до материальных ценностей, что сводит ее со стариком, страдающим от нереализованной отеческой любви. Другая – наоборот – столь поглощена своим чувством к женатому мужчине, что готова бросить ради него все. Однако обе в конце концов понимают кое-что важное для себя: первая начинает ценить любовь своего молодого человека, вторая же осознает, что есть много других вещей, которые могут дать импульс к жизни.', 'tt0048272', 87, 7.3, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '70769', id FROM film WHERE kinopoisk_id = 70769
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (94793, 'Улыбки летней ночи', 1955, '["мелодрама","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/94793.jpg', 'Они влюбляются, ссорятся, изменяют и мирятся. Неожиданно лёгкая и светлая комедия-водевиль Ингмара Бергмана', 'Стареющий адвокат Фредрик Эгерман мечется между добродетелью и вожделением. Он боготворит свою юную жену Анну, но втайне ищет встреч со своей бывшей возлюбленной – актрисой Дезире Армфельт. Его сын от первого брака учится на богослова и скрывает свой интерес к неискушенной мачехе. Еще один соперник Фредрика, воинственный любовник Дезире – единственный, кто не испытывает угрызений совести. Однако и его положение победителя уязвимо. Пока мужчины состязаются друг с другом, женщины решают восстановить разрушенное счастье…', 'tt0048641', 109, 7.5, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '94793', id FROM film WHERE kinopoisk_id = 94793
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (112721, 'Урок любви', 1954, '["драма","мелодрама","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/112721.jpg', 'Давид оказывается в одном поезде с женой, которая едет к любовнику. Ироничная мелодрама Ингмара Бергмана', 'Марианна, устав от измен супруга, решает закрутить роман с их общим другом. Давид – покоритель женских сердец – бросает юную любовницу и устремляется в погоню за женой. Им движет не просто ревность, а жажда любви и стремление вернуть былые отношения.', 'tt0047167', 96, 7.3, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '112721', id FROM film WHERE kinopoisk_id = 112721
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (94735, 'Лето с Моникой', 1953, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/94735.jpg', 'Влюбленные сбегают из дома в поисках свободы и приключений. Ранняя драма Ингмара Бергмана в духе неореализма', 'Юные Моника и Харри бегут из унылого Стокгольма на остров Орнё. В этом райском уголке они проводят самое счастливое лето, занимаются любовью и мечтают о семейном счастье. Но приходит осень, и героям приходится вернуться в город — к той самой реальности, от которой они столь страстно мечтали сбежать.', 'tt0046345', 92, 7.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '94735', id FROM film WHERE kinopoisk_id = 94735
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (95294, 'Вечер шутов', 1953, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/95294.jpg', 'Циркач накануне представления узнаёт об измене жены. Гротескная драма Ингмара Бергмана, расколовшая критиков', 'Бродячие циркачи, шапито,  акробаты, жонглеры, фокусники и шуты - театр! А разве вся наша жизнь - не театр, и мы в ней - не актеры?', 'tt0045848', 95, 7.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '95294', id FROM film WHERE kinopoisk_id = 95294
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (73868, 'Женщины ждут', 1952, '["драма","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/73868.jpg', 'Жены делятся сокровенными историями в ожидании мужей. Ироничная драма Ингмара Бергмана о компромиссах в браке', 'Пока братья поглощены преумножением семейного достатка, их жены проводят время в большом загородном доме. Ожидая возвращения супругов, женщины собираются в уютной гостиной, где за шитьем, хозяйственными заботами и чтением модных журналов откровенничают об интимных сторонах семейных отношений.', 'tt0044811', 107, 7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '73868', id FROM film WHERE kinopoisk_id = 73868
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (74147, 'Летняя игра', 1951, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/74147.jpg', 'Балерина Мари получает дневник своего первого трагически погибшего возлюбленного. Драма Ингмара Бергмана', 'Мари, своенравная «звезда» балета, находит дневник своего погибшего друга. Поддавшись воспоминаниям, она отправляется на остров в пригороде Стокгольма, где много лет назад повстречала своего первого возлюбленного и провела с ним самые счастливые дни. Но идиллия скандинавского лета, как и первая любовь, коротка и иллюзорна. Годы спустя, вспомнив и пережив всё заново, она пробуждается к новой жизни.', 'tt0044060', 96, 7.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '74147', id FROM film WHERE kinopoisk_id = 74147
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (201659, 'Такого здесь не бывает', 1950, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/201659.jpg', NULL, 'В маленькой мирной стране живут беженцы из соседнего тоталитарного государства, название которого созвучно со словом «ликвидация». Но и в их нелегкой и полной опасностей жизни есть место для любви и преданности.', 'tt0043019', 84, 5.4, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '201659', id FROM film WHERE kinopoisk_id = 201659
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (220954, 'К радости', 1950, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/220954.jpg', 'Пронзительная история любви музыкантов Стига и Марты. Полубиографическая камерная драма Ингмара Бергмана', 'Стиг и Марта – молодые музыканты, приглашенные на работу в симфонический оркестр. Марта, настроенная романтически, ищет сближения с честолюбивым коллегой. В скором времени они заключают брак и становятся родителями двух малышей. Идиллия рушится, когда Стиг пытается построить сольную карьеру – на этом пути его ждет крах. Ему невыносимо сознавать, что он посредственность. Стиг во всем винит жену, которую все еще сильно любит…', 'tt0043048', 98, 7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '220954', id FROM film WHERE kinopoisk_id = 220954
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (74312, 'Тюрьма', 1949, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/74312.jpg', 'Режиссер обдумывает идею снять фильм об аде, но реальность — страшнее. Философская драма Ингмара Бергмана', 'Странный визит старого учителя математики на съемочную площадку вдохновляет успешного и амбициозного режиссера Мартина Грунде на создание необычного фильма. Выживший из ума старик вещает от лица дьявола и предлагает Мартину снять картину об аде на земле, созданном самими людьми. Режиссер делится этой идеей со своими близкими друзьями – журналистом Томасом и его женой. Томас находит замысел вполне актуальным и в качестве примера рассказывает другу о своей встрече с юной «проституткой по призванию» Бригиттой, ставшей марионеткой в руках собственного жениха и родной сестры.', 'tt0041399', 79, 7.1, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '74312', id FROM film WHERE kinopoisk_id = 74312
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (183853, 'Жажда', 1949, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/183853.jpg', 'Их жизнь полна тяжелых воспоминаний и токсичных отношений с мужчинами. Истории трех женщин от Ингмара Бергмана', 'Балерина Рут познала горечь разочарования, когда страстный роман с женатым мужчиной навсегда лишил ее радостей материнства. Выйдя замуж за конторского служащего, она проводит с ним медовый месяц в непрестанных ссорах. Её независимая подруга по балетной школе безуспешно пытается найти любовь. Тем временем вдова Виола, бывшая любовница мужа Рут, оказывается в любовном треугольнике и становится целью двух соблазнителей.', 'tt0041998', 83, 6.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '183853', id FROM film WHERE kinopoisk_id = 183853
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (66464, 'Портовый город', 1948, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/66464.jpg', 'Девушка в депрессии открывает душу портовому грузчику. Тонкая драма Ингмара Бергмана по роману Олле Лансберга', 'Моряк Йоста сходит на берег в родном Гетеборг, чтобы начать новую жизнь. Здесь он знакомится с Берит, своенравной девушкой, едва покинувшей стены исправительного дома. Берит живет с деспотичной матерью, которая изводит дочь своей ханжеской заботой. Отчаявшаяся героиня ищет спасение в своем избраннике. С этой целью она поверяет Йосте тайны своего прошлого.', 'tt0040418', 100, 6.6, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '66464', id FROM film WHERE kinopoisk_id = 66464
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (74158, 'Музыка в темноте', 1947, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/74158.jpg', NULL, 'В результате нелепого случая на военных маневрах пианист Бенгт теряет зрение. Боясь стать обузой для близких, он уезжает из дома. Ему удается найти работу в городе, но жизнь упорно толкает Бенгта на дно, пока он не встречает на своем пути юную Ингрид, которую когда-то незаслуженно обидел.', NULL, 87, 6.9, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '74158', id FROM film WHERE kinopoisk_id = 74158
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (74161, 'Корабль идет в Индию', 1947, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/74161.jpg', NULL, 'Моряк Йоханес возвращается из плавания и спешит к своей возлюбленной — Салли. Эта встреча возвращает его на 7 лет назад, и перед его взором проходят все события тех лет, непростые отношения с отцом. И вот сейчас он вернулся, чтобы выполнить давнее обещание — забрать Салли и уплыть с ней... да хоть в Индию.', 'tt0039834', 98, 6.7, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '74161', id FROM film WHERE kinopoisk_id = 74161
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (66465, 'Дождь над нашей любовью', 1946, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/66465.jpg', NULL, 'Любви юных героев Магги и Давида противостоят скучные и лишённые романтических порывов людишки: пастор не желает заключать их брак, а самодовольный клерк предъявляет счёт молодой паре.', 'tt0038468', 95, 7.1, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '66465', id FROM film WHERE kinopoisk_id = 66465
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (220955, 'Кризис', 1946, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/220955.jpg', 'Спустя годы Енни возвращается в шведскую провинцию за брошенной дочерью. Режиссерский дебют Ингмара Бергмана', '18-летняя Нелли живет в тихом провинциальном городке вместе со своей приемной матерью Ингеборг. Окруженная любовью, она тем не менее мечтает вырваться за пределы слишком размеренной действительности. Когда настоящая мать Нелли, владелица модного салона, предлагает девушке начать новую яркую жизнь в Стокгольме, та соглашается не раздумывая. Нелли уезжает в столицу и открывает для себя темные стороны человеческой натуры…', 'tt0038675', 93, 6.3, 16550, 'Ингмар Бергман', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/16550.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '220955', id FROM film WHERE kinopoisk_id = 220955
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 721735
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 84215
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 365858
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 326012
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 338126
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 343167
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 368073
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 104825
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 254970
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 1224674
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 8400
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 104824
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 343278
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 13
FROM collection c
JOIN film f ON f.kinopoisk_id = 924
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 14
FROM collection c
JOIN film f ON f.kinopoisk_id = 31603
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 15
FROM collection c
JOIN film f ON f.kinopoisk_id = 22418
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 16
FROM collection c
JOIN film f ON f.kinopoisk_id = 60166
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 17
FROM collection c
JOIN film f ON f.kinopoisk_id = 1083065
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 18
FROM collection c
JOIN film f ON f.kinopoisk_id = 82496
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 19
FROM collection c
JOIN film f ON f.kinopoisk_id = 66517
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 20
FROM collection c
JOIN film f ON f.kinopoisk_id = 13943
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 21
FROM collection c
JOIN film f ON f.kinopoisk_id = 15174
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 22
FROM collection c
JOIN film f ON f.kinopoisk_id = 254765
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 23
FROM collection c
JOIN film f ON f.kinopoisk_id = 466913
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 24
FROM collection c
JOIN film f ON f.kinopoisk_id = 15176
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 25
FROM collection c
JOIN film f ON f.kinopoisk_id = 15178
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 26
FROM collection c
JOIN film f ON f.kinopoisk_id = 931
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 27
FROM collection c
JOIN film f ON f.kinopoisk_id = 79506
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 28
FROM collection c
JOIN film f ON f.kinopoisk_id = 160469
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 29
FROM collection c
JOIN film f ON f.kinopoisk_id = 94231
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 30
FROM collection c
JOIN film f ON f.kinopoisk_id = 363330
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 31
FROM collection c
JOIN film f ON f.kinopoisk_id = 15183
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 32
FROM collection c
JOIN film f ON f.kinopoisk_id = 15186
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 33
FROM collection c
JOIN film f ON f.kinopoisk_id = 15188
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 34
FROM collection c
JOIN film f ON f.kinopoisk_id = 94243
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 35
FROM collection c
JOIN film f ON f.kinopoisk_id = 368080
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 36
FROM collection c
JOIN film f ON f.kinopoisk_id = 15189
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 37
FROM collection c
JOIN film f ON f.kinopoisk_id = 15191
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 38
FROM collection c
JOIN film f ON f.kinopoisk_id = 425
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 39
FROM collection c
JOIN film f ON f.kinopoisk_id = 508
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 40
FROM collection c
JOIN film f ON f.kinopoisk_id = 368081
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 41
FROM collection c
JOIN film f ON f.kinopoisk_id = 70769
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 42
FROM collection c
JOIN film f ON f.kinopoisk_id = 94793
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 43
FROM collection c
JOIN film f ON f.kinopoisk_id = 112721
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 44
FROM collection c
JOIN film f ON f.kinopoisk_id = 94735
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 45
FROM collection c
JOIN film f ON f.kinopoisk_id = 95294
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 46
FROM collection c
JOIN film f ON f.kinopoisk_id = 73868
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 47
FROM collection c
JOIN film f ON f.kinopoisk_id = 74147
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 48
FROM collection c
JOIN film f ON f.kinopoisk_id = 201659
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 49
FROM collection c
JOIN film f ON f.kinopoisk_id = 220954
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 50
FROM collection c
JOIN film f ON f.kinopoisk_id = 74312
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 51
FROM collection c
JOIN film f ON f.kinopoisk_id = 183853
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 52
FROM collection c
JOIN film f ON f.kinopoisk_id = 66464
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 53
FROM collection c
JOIN film f ON f.kinopoisk_id = 74158
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 54
FROM collection c
JOIN film f ON f.kinopoisk_id = 74161
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 55
FROM collection c
JOIN film f ON f.kinopoisk_id = 66465
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 56
FROM collection c
JOIN film f ON f.kinopoisk_id = 220955
WHERE c.slug = 'director-ingmar-bergman'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-ingmar-bergman';

-- director-james-cameron
INSERT INTO collection (slug, kind, title, description, cover_url, director_kinopoisk_id, is_active)
VALUES ('director-james-cameron', 'director', 'Джеймс Кэмерон', 'Каждый фильм — рекорд бюджета и шанс, что герой не успеет выдохнуть под водой.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg', 27977, TRUE)
ON CONFLICT (slug) DO UPDATE SET
  kind = EXCLUDED.kind,
  title = EXCLUDED.title,
  description = EXCLUDED.description,
  cover_url = EXCLUDED.cover_url,
  director_kinopoisk_id = EXCLUDED.director_kinopoisk_id,
  is_active = TRUE;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (570402, 'Аватар: Пламя и пепел', 2025, '["фантастика","приключения","боевик","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/570402.jpg', 'Вражда племён нарушает хрупкое равновесие на Пандоре. Третья часть грандиозной фантастики Джеймса Кэмерона', 'Джейк Салли, Нейтири и их дети переживают смерть Нетейама. Противостояние с корпорацией RDA обостряется, и теперь семье предстоит столкнуться с враждебным На`ви племенем во главе с Варанг.', 'tt1757678', 192, 7.5, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '570402', id FROM film WHERE kinopoisk_id = 570402
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (505898, 'Аватар: Путь воды', 2022, '["фантастика","приключения","боевик","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/505898.jpg', NULL, 'После принятия образа аватара солдат Джейк Салли становится предводителем народа на''ви и берет на себя миссию по защите новых друзей от корыстных бизнесменов с Земли. Теперь ему есть за кого бороться — с Джейком его прекрасная возлюбленная Нейтири. Когда на Пандору возвращаются до зубов вооруженные земляне, Джейк готов дать им отпор.', 'tt1630029', 192, 7.7, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '505898', id FROM film WHERE kinopoisk_id = 505898
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (251733, 'Аватар', 2009, '["драма","фантастика","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/251733.jpg', 'Парализованный морпех становится мессией для жителей Пандоры. Самый кассовый фильм в истории кино', 'Бывший морпех Джейк Салли прикован к инвалидному креслу. Несмотря на немощное тело, Джейк в душе по-прежнему остается воином. Он получает задание совершить путешествие в несколько световых лет к базе землян на планете Пандора, где корпорации добывают редкий минерал, имеющий огромное значение для выхода Земли из энергетического кризиса.', 'tt0499549', 162, 8, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '251733', id FROM film WHERE kinopoisk_id = 251733
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (81083, 'Чужие из бездны', 2004, '["семейный","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/81083.jpg', 'Исследование уникальных форм жизни и горных хребтов на дне океана. Завораживающе красивый док Джеймса Кэмерона', 'Джеймс Кэмерон, лауреат премии «Оскар» и автор знаменитого «Титаника», предлагает отправиться в удивительное путешествие к самому дну мирового океана. Зрители получают редкую возможность погрузиться вместе с экспедицией Кэмерона к подводным действующим вулканам и встретиться с необычными существами, которые живут в экстремальных условиях океанического дна. Создатели фильма предполагают, что формы жизни, которые существуют на дне океана — это то, что могут встретить космические экспедиции на других планетах вселенной.', NULL, 95, 7.2, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '81083', id FROM film WHERE kinopoisk_id = 81083
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (6354, 'Призраки бездны: Титаник', 2003, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/6354.jpg', NULL, 'Джеймс Кэмерон расcказывает подлинную историю легендарного «Титаника». Подготовка к уникальным подводным съемкам велась долгих три года, за которые были собраны новейшие технологические ресурсы и составлена команда высококлассных профессионалов, куда помимо съемочной группы вошли известные историки и океанологи.', 'tt0297144', 91, 7.6, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '6354', id FROM film WHERE kinopoisk_id = 6354
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (325906, 'Экспедиция «Бисмарк»', 2002, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/325906.jpg', NULL, 'Известный американский продюсер, режиссёр и сценарист Джеймс Кэмерон после целого года подготовки, собрав команду из 32 высококлассных специалистов, на крупнейшем в мире российском научно-исследовательском океанографическом судне «Академик Мстислав Келдыш» организовал экспедицию двух батискафов на глубину 4700 метров к месту братской могилы более двух тысяч моряков — к затонувшему самому большому линейному кораблю фашистской Германии «Бисмарк».', 'tt0330267', 92, 7.3, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '325906', id FROM film WHERE kinopoisk_id = 325906
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2213, 'Титаник', 1997, '["триллер","драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2213.jpg', 'Запретная любовь на фоне гибели легендарного лайнера. Великий фильм-катастрофа — в отреставрированной версии', 'Апрель 1912 года. В первом и последнем плавании шикарного «Титаника» встречаются двое. Пассажир нижней палубы Джек выиграл билет в карты, а богатая наследница Роза отправляется в Америку, чтобы выйти замуж по расчёту. Чувства молодых людей только успевают расцвести, и даже не классовые различия создадут испытания влюблённым, а айсберг, вставший на пути считавшегося непотопляемым лайнера.', 'tt0120338', 194, 8.4, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2213', id FROM film WHERE kinopoisk_id = 2213
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2219, 'Правдивая ложь', 1994, '["триллер","боевик","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2219.jpg', NULL, 'Для семьи Гарри Таскер — любящий муж и отец, человек скромный и рассеянный, обыкновенный продавец компьютеров, трудоголик. А на самом деле Гарри — агент тайной правительственной службы, специализирующийся на особо опасных заданиях, владеющий кучей языков, всеми видами оружия и всеми возможными способами отправки злодеев на тот свет. Агент Таскер и дальше продолжал бы вести двойную жизнь, если бы арабские террористы не похитили Гарри, а вместе с ним и его ничего не подозревающую жену Хэлен.', 'tt0111503', 141, 7.8, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2219', id FROM film WHERE kinopoisk_id = 2219
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (444, 'Терминатор 2: Судный день', 1991, '["триллер","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/444.jpg', 'Жидкий киборг, ядерный апокалипсис и культовое «Hasta la vista, baby». Бессмертный шедевр Джеймса Кэмерона', 'Прошло более десяти лет с тех пор, как киборг из 2029 года пытался уничтожить Сару Коннор — женщину, чей будущий сын выиграет войну человечества против машин.

Теперь у Сары родился сын Джон и время, когда он поведёт за собой выживших людей на борьбу с машинами, неумолимо приближается. Именно в этот момент из постапокалиптического будущего прибывает новый терминатор — практически неуязвимая модель T-1000, способная принимать любое обличье. Цель нового терминатора уже не Сара, а уничтожение молодого Джона Коннора.

Однако шансы Джона на спасение существенно повышаются, когда на помощь приходит перепрограммированный сопротивлением терминатор предыдущего поколения. Оба киборга вступают в смертельный бой, от исхода которого зависит судьба человечества.', 'tt0103064', 137, 8.4, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '444', id FROM film WHERE kinopoisk_id = 444
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2342, 'Бездна', 1989, '["триллер","драма","фантастика"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2342.jpg', NULL, 'Атомная подводная лодка «Монтана» ВМФ США терпит крушение на большой глубине. Министерство просит помощи у специалистов подводной исследовательской станции, работающей неподалеку от места аварии. При поддержке четырех военных разведчиков исследователи должны выяснить возможную причину трагедии и нейтрализовать ядерные боеголовки. Но в океанской бездне им предстоит столкнуться с неведомым.', 'tt0096754', 140, 7.8, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2342', id FROM film WHERE kinopoisk_id = 2342
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (406, 'Чужие', 1986, '["триллер","фантастика","боевик","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/406.jpg', 'Эллен Рипли снова в логове ксеноморфов. Вторая часть фантастической экшен-франшизы с «Оскаром» за спецэффекты', 'Чужой – совершенный организм. Идеальная машина для убийства, чье физическое превосходство сочетается с его феноменальной жаждой уничтожения. Офицер Элен Рипли и команда космического корабля Ностромо один раз уже встретилась с такой тварью. В живых осталась только Элен.

Капсула с Элен найдена спасателями после многих лет блуждания в космосе. Ей сообщают, что планета L.V. 426 колонизирована, и ей придется вернуться туда, где начался ее кошмар, ибо связь с колонистами прервалась. И вот в составе группы космического десанта Рипли отправляется на проклятую планету. Но теперь их там поджидает не один Чужой, а тысячи. Кто сможет выжить в этой войне: чудовища, способные только убивать, или люди, способные мыслить?', 'tt0090605', 137, 8.1, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '406', id FROM film WHERE kinopoisk_id = 406
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (507, 'Терминатор', 1984, '["триллер","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/507.jpg', 'Киборг-убийца преследует мать будущего спасителя человечества. Эпический боевик с Арнольдом Шварценеггером', 'История противостояния солдата Кайла Риза и киборга-терминатора, прибывших в 1984 год из пост-апокалиптического будущего, где миром правят машины-убийцы, а человечество находится на грани вымирания.', 'tt0088247', 108, 8, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '507', id FROM film WHERE kinopoisk_id = 507
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2299, 'Пираньи 2: Нерест', 1982, '["триллер","фантастика","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2299.jpg', NULL, 'На одном из островов Карибского моря внутри затонувшего судна найдена пара мертвецов. Инструктор по подводному плаванью местного курорта Энн Кимбруг вместе с одним из отдыхающих Тайлером Шерманом проникают в морг с целью выяснить причину смерти одного из аквалангистов, который был другом её сына. Там они обнаруживают, что тела объедены в нескольких местах.

Тогда Тайлер рассказывает, что он — биохимик, принимавший участие в создании генетически изменённых пираний, которых предполагалась использовать в качестве оружия. Однако во время испытаний цилиндр с икрой случайно попал в местный водоём, в итоге здесь появились опасные рыбы-мутанты, вдобавок ко всему обладающие способностью летать. Теперь они представляют существенную опасность для отдыхающих. Энн и Тайлер решают взорвать корабль с целью уничтожения гнезда хищников.', 'tt0082910', 94, 4.2, 27977, 'Джеймс Кэмерон', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/27977.jpg')
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  poster_url = COALESCE(NULLIF(EXCLUDED.poster_url, ''), film.poster_url),
  title = COALESCE(NULLIF(EXCLUDED.title, ''), film.title),
  year = COALESCE(EXCLUDED.year, film.year),
  genres = CASE WHEN EXCLUDED.genres::text != '[]' THEN EXCLUDED.genres ELSE film.genres END,
  short_description = COALESCE(EXCLUDED.short_description, film.short_description),
  description = COALESCE(EXCLUDED.description, film.description),
  imdb_id = COALESCE(EXCLUDED.imdb_id, film.imdb_id),
  film_length = COALESCE(EXCLUDED.film_length, film.film_length),
  rating_kinopoisk = COALESCE(EXCLUDED.rating_kinopoisk, film.rating_kinopoisk);
INSERT INTO catalog_item (provider, external_id, film_id)
SELECT 'kinopoisk', '2299', id FROM film WHERE kinopoisk_id = 2299
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 0
FROM collection c
JOIN film f ON f.kinopoisk_id = 570402
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 1
FROM collection c
JOIN film f ON f.kinopoisk_id = 505898
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 2
FROM collection c
JOIN film f ON f.kinopoisk_id = 251733
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 81083
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 6354
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 325906
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 2213
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 2219
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 444
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 2342
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 406
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
FROM collection c
JOIN film f ON f.kinopoisk_id = 507
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 12
FROM collection c
JOIN film f ON f.kinopoisk_id = 2299
WHERE c.slug = 'director-james-cameron'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

UPDATE collection SET
  film_count = (SELECT COUNT(*)::int FROM collection_film cf WHERE cf.collection_id = collection.id),
  content_updated_at = NOW()
WHERE slug = 'director-james-cameron';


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
  WHERE c.slug = ANY (ARRAY['director-ingmar-bergman', 'director-james-cameron'])
    AND uc.is_planned IS FALSE
    AND uc.rating >= 1
  GROUP BY cf.collection_id, uc.user_id
) rated
JOIN (
  SELECT cf.collection_id, COUNT(*)::int AS total_count
  FROM collection_film cf
  JOIN collection c ON c.id = cf.collection_id
  WHERE c.slug = ANY (ARRAY['director-ingmar-bergman', 'director-james-cameron'])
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
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN ('director-ingmar-bergman', 'director-james-cameron'));
DELETE FROM collection_film
WHERE collection_id IN (SELECT id FROM collection WHERE slug IN ('director-ingmar-bergman', 'director-james-cameron'));
DELETE FROM collection WHERE slug IN ('director-ingmar-bergman', 'director-james-cameron');
-- +goose StatementEnd
