-- Director collection data migration. Regenerate via gen_director_collections_migration.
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

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (157070, 'Ещё нет', 1993, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/157070.jpg', NULL, 'Конец Второй мировой войны. Преподаватель военной академии Утидо уходит в отставку и теперь живет с женой в скромном домишке, где его постоянно навещают преданные ученики — помогают ему, справляют каждый год день его рождения и даже организуют поиски пропавшей кошки.', 'tt0107474', 134, 7.7, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '157070', id FROM film WHERE kinopoisk_id = 157070
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (22362, 'Августовская рапсодия', 1991, '["драма","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/22362.jpg', 'Бабушка делится с внуками воспоминаниями о трагедии Хиросимы и Нагасаки. Драма Акиры Куросавы с Ричардом Гиром', 'История семьи, пережившей атомную бомбардировку Нагасаки.', 'tt0101991', 98, 7.2, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '22362', id FROM film WHERE kinopoisk_id = 22362
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7104, 'Сны Акиры Куросавы', 1990, '["драма","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/7104.jpg', NULL, 'Восемь новелл, связанных лишь тем, что они являются «снами» режиссёра. Среди них рассказ о том, как молодой Куросава попадает в картину Винсента Ван Гога и встречается там с самим автором. Также рассказы о жертвах Второй мировой и об апокалиптических картинах ядерной войны.

В одной из новелл, повествующей о лисьей свадьбе, домик, на фоне которого стоит герой - маленький мальчик, является воспоминанием Куросавы о доме, в котором он жил в детстве. Весь фильм во многом автобиографичен.', 'tt0100998', 119, 7.9, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '7104', id FROM film WHERE kinopoisk_id = 7104
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (400, 'Ран', 1985, '["драма","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/400.jpg', 'Даймё делит между сыновьями наследство, но приводит их к войне. Трагедия Шекспира в переложении Акиры Куросавы', 'Япония, XVI век. Стареющий правитель Хидэтора объявляет о разделе своих владений между тремя сыновьями. Обманутый фальшивыми уверениями в верности двух старших сыновей Хидэтора прогоняет младшего, осмелившегося утверждать, что решение отца навлечет гибель на весь их род. Став жертвой коварного предательства, правитель лишается рассудка, а между его наследниками начинается беспощадная братоубийственная война.', 'tt0089881', 162, 7.9, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '400', id FROM film WHERE kinopoisk_id = 400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7330, 'Кагемуся: Тень воина', 1980, '["драма","боевик","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/7330.jpg', NULL, 'Япония, вторая половина XVI века. Младший брат Такэды Сингэна спасает от смерти осуждённого на казнь мелкого воришку, похожего на даймё как две капли воды. Полководец противостоит Оде Нобунаге и Токугаве Иэясу — все пытаются захватить Киото, поэтому когда Сингэн получает смертельное ранение, он завещает своим подчинённым три года скрывать факт его смерти, чтобы не деморализовывать собственные войска и не воодушевлять врагов. На сцену выходит его двойник, так называемый кагэмуся.', 'tt0080979', 180, 7.8, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '7330', id FROM film WHERE kinopoisk_id = 7330
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (8208, 'Дерсу Узала', 1975, '["драма","приключения","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/8208.jpg', 'История дружбы таежного охотника и ученого-топографа. Оскароносная драма Акиры Куросавы с Юрием Соломиным', 'Русский учёный и писатель Владимир Арсеньев путешествует по тайге, где встречает местного охотника Дерсу Узала – мудрого, доброго и отважного человека.', 'tt0071411', 136, 8.3, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '8208', id FROM film WHERE kinopoisk_id = 8208
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (81400, 'Под стук трамвайных колес', 1970, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/81400.jpg', NULL, 'Это рассказ и о больном мальчике, мечтающем стать водителем трамваев, который каждый день заходит в невидимый трамвай, поворачивает сотни невидимых рычажков, поправляет несуществующую фуражку и бежит с криком, имитирующим стук трамвайных колёс. О двух пьяницах, которые в подпитии обменялись собственными жёнами. О человеке, который из-за измены любимой жены отрешается от мира, уходит на дно и даже чуткая забота раскаявшейся супруги не может вернуть его к миру.

Хромой клерк устраивает вечеринку для сослуживцев, но веселье оканчивается дракой. Толстяк воспитывает шестерых детей неверной жены. Безумный архитектор рассказывает сыну о своих прекрасных градостроительных замыслах, а по вечерам собирает вместе с ним объедки.', 'tt0065649', 140, 7.7, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '81400', id FROM film WHERE kinopoisk_id = 81400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (64017, 'Красная Борода', 1965, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/64017.jpg', NULL, 'Красная Борода — это прозвище врача больницы для бедных, в которую после университета попадает молодой честолюбивый доктор Ясумото. Он не принимает порядки, царящие в больнице, строгость и грубость доктора.', 'tt0058888', 185, 8.3, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '64017', id FROM film WHERE kinopoisk_id = 64017
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (8412, 'Рай и ад', 1963, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/8412.jpg', NULL, 'Накануне крупной сделки, на которую он поставил всё, у преуспевающего бизнесмена Гондо неизвестный похищает сына и требует огромный выкуп в 30 миллионов иен. Вскоре выясняется, что преступник ошибся и похитил сына шофёра Гондо, но он всё равно продолжает требовать с него выкуп, угрожая убить мальчика в случае отказа. Чтобы не спугнуть преступника, к делу тайно подключается полиция, а мужчина встаёт перед тяжёлым моральным выбором, ведь в случае уплаты требуемой суммы за чужого ребёнка он будет разорён.', 'tt0057565', 143, 8.1, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '8412', id FROM film WHERE kinopoisk_id = 8412
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (63734, 'Телохранитель 2: Отважный Сандзюро', 1962, '["триллер","драма","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/63734.jpg', NULL, 'В странствиях по городам и весям самурай Сандзюро набредает на серьезный конфликт в одном из кланов — глава клана по ложному обвинению арестован вместе с семьей, а его место вот-вот займет злобный интриган Кикуи. Только горстка молодых воинов готова биться за справедливость. Им на подмогу приходит Сандзюро. Его оружие — хитрость, внезапность, бесстрашие и, конечно, меч, на котором кровь негодяев не успевает высохнуть.', 'tt0056443', 96, 7.7, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '63734', id FROM film WHERE kinopoisk_id = 63734
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (445, 'Телохранитель', 1961, '["триллер","драма","криминал","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/445.jpg', NULL, 'В некий японский городок приходит самурай. Самурай выглядит совершенно не по-самурайски: плохо пострижен, не причёсан. А в городе две организованные преступные группировки, созданные местечковыми олигархами из лиц, находящихся под следствием и в розыске, терроризируют жителей городка, жестоко страдающих от бандитского беспредела. Проявляя недюжинную оперативную смекалку и мастерски работая мечом, попеременно нанимаясь телохранителем то в одну, то в другую банду, самурай искусно сокращает поголовье уродов, попутно решая собственные задачи.', 'tt0055630', 110, 8, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '445', id FROM film WHERE kinopoisk_id = 445
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (64018, 'Злые остаются живыми', 1960, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/64018.jpg', NULL, 'Послевоенная Япония. Сын мстит за смерть отца, высокопоставленного чиновника, который был вынужден совершить самоубийство, взяв на себя чужую вину в соответствии с заключенным ранее джентльменским соглашением.', 'tt0054460', 151, 7.5, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '64018', id FROM film WHERE kinopoisk_id = 64018
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (8191, 'Трое негодяев в скрытой крепости', 1958, '["драма","приключения","боевик","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/8191.jpg', NULL, 'Во время войны кланов Ямана и Акидзуки двое неудачливых друзей-крестьян Тахэи и Матасити попадают из одной переделки в другую. Чудом пережив плен и восстание, парочка случайно находит куски золота. Решив отыскать остальное богатство, они встречают незнакомца, который представляется Рокуротой Макабэ, легендарным полководцем побеждённого клана Акидзуки, и предлагает горемычным приятелям за вознаграждение помочь ему переправить большое количество золота, часть которого они нашли ранее. Так троица попадает в скрытую в горах крепость Акидзуки.', 'tt0051808', 139, 7.8, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '8191', id FROM film WHERE kinopoisk_id = 8191
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (8386, 'Трон в крови', 1957, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/8386.jpg', NULL, 'После грандиозной победы на поле брани, заблудившись в дремучем лесу, лорды Васидзу и Мики встречают вещую старуху, которая предсказывает великое будущее Васидзу и еще более великое потомкам Мики. Выбравшись из леса, они действительно получают почетные назначения. Но подстрекаемый амбициозной женой Васидзу задумывает пойти дальше предсказаний старой колдуньи.', 'tt0050613', 110, 7.8, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '8386', id FROM film WHERE kinopoisk_id = 8386
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (95633, 'На дне', 1957, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/95633.jpg', NULL, 'В лачуге, которая со стороны больше похожа на кучу мусора, живут вор, жулик, проститутка, жестянщик с больной женой, спившийся актёр и бывший самурай.  Все они мечтают, как можно быстрее вырваться из этого ада, но почему-то никак не могут этого сделать. Однажды в лачуге появляется странник Кёхэй, который исподволь или напрямую подталкивает каждого из обитателей как-то изменить свою жизнь.', 'tt0050330', 137, 7.3, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '95633', id FROM film WHERE kinopoisk_id = 95633
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (70936, 'Я живу в страхе', 1955, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/70936.jpg', NULL, 'Богатый и уважаемый предприниматель, глава семейства, решает покинуть свою страну и уехать на постоянное жительство в Бразилию. Таким образом он хочет избежать атомной бомбардировки и спасти своих детей. Но его дети не разделяют его опасений и объявляют его умственно неполноценным.', 'tt0048198', 103, 7.2, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '70936', id FROM film WHERE kinopoisk_id = 70936
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (332, 'Семь самураев', 1954, '["драма","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/332.jpg', 'Обедневшие воины защищают крестьян от бандитов в обмен на еду. Шедевр Акиры Куросавы, изменивший кинематограф', 'Япония, XVI век. В стране полыхает гражданская война, повсюду орудуют банды разбойников и мародеров. Бедные крестьяне нанимают для защиты деревни семерых самураев, которые немного сплачивают раздробленных и малодушных селян в процессе подготовки и укрепления деревни.', 'tt0047478', 207, 8.2, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '332', id FROM film WHERE kinopoisk_id = 332
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (64131, 'Жить', 1952, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/64131.jpg', NULL, 'Старик узнаёт, что жить ему осталось недолго и решает, что детская площадка на месте зловонного пустыря — это то, что он оставит этому миру после себя. То настаивая и требуя, то умоляя и унижаясь, он проходит все круги бюрократического ада, чтобы собрать необходимые подписи, резолюции и печати.', 'tt0044741', 143, 8.1, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '64131', id FROM film WHERE kinopoisk_id = 64131
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (161214, 'Идиот', 1951, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/161214.jpg', NULL, 'Экранизация одноименного шедевра мировой литературы, великого русского философа и писателя Ф.М.Достоевского. Действие перенесено на Хоккайдо, самый северный из японских островов.

Камэда возвращается на Хоккайдо. В трюме парохода он встречается с новоиспечённым миллионером Акамой, в высшей степени темпераментным человеком. Акама рассказывает о своей роковой страсти к красавице Тэко Насу…', 'tt0043614', 166, 7.6, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '161214', id FROM film WHERE kinopoisk_id = 161214
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (388, 'Расёмон', 1950, '["драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/388.jpg', 'Одно преступление — четыре точки зрения. Абсолютный шедевр Акиры Куросавы', 'Древняя Япония. В лесу изнасилована женщина, а её муж убит. Есть четыре точки зрения на это происшествие, у каждого из четырех свидетелей — своя. Каждая сторона проливает свет на случившееся, добавляя дополнительные детали.', 'tt0042876', 88, 7.9, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '388', id FROM film WHERE kinopoisk_id = 388
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (99886, 'Скандал', 1950, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/99886.jpg', NULL, 'Действие происходит в Японии в 1949 году. Молодой независимый художник Итиро Аоэ отдыхает в горах и случайно знакомится с популярной певицей Мияко Сайдзе, которая остановилась в том же отеле. Молодые люди обмениваются парой слов, но пронырливые папарацци успевают сделать несколько снимков. Спустя короткое время «желтый» таблоид «Амур» на основании этих снимков публикует сенсационную статью о якобы романе двух звезд токийского бомонда. Аоэ не желает спускать газетчикам клевету и вмешательство в частную жизнь. Он принимает решение подать в суд на «Амур», когда к нему приходит бедный адвокат Отокити Хирута и предлагает свои юридические услуги. Итиро жалеет адвоката, чья дочь Масако умирает от туберкулеза, и нанимает его на работу. Однако Хируту подкупает главный редактор «Амура», и адвокат обещает проиграть процесс...', 'tt0042958', 104, 7.3, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '99886', id FROM film WHERE kinopoisk_id = 99886
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (76978, 'Бездомный пёс', 1949, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/76978.jpg', NULL, 'Послевоенные годы. У полицейского Горо Мураками в автобусе крадут пистолет. В поисках пропавшего оружия он вынужден посетить многие районы Токио, побывать в тайных притонах, трущобах, на пустырях. А в это время похищенным пистолетом совершается несколько убийств.', 'tt0041699', 122, 7.5, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '76978', id FROM film WHERE kinopoisk_id = 76978
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (161213, 'Тихая дуэль', 1949, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/161213.jpg', NULL, 'Военный врач Кёдзи во время операции заражается сифилисом от своего пациента Наката. Оба не начинают лечение вовремя, и болезнь круто меняет жизни не только самих Кёдзи и Накаты, но и их близких...', 'tt0041870', 95, 7.9, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '161213', id FROM film WHERE kinopoisk_id = 161213
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (64016, 'Пьяный ангел', 1948, '["триллер","драма","криминал","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/64016.jpg', NULL, 'В нищем и грязном районе, в унылом бараке, превращенном в больничку, ведет прием пациентов врач. Однажды к нему обращается за помощью молодой хулиган, раненный в драке с местными гангстерами.
Врач обнаруживает у своего непокорного пациента туберкулез. И постепенно, стараясь завоевать доверие, задобрить злобного парня, привязывается к нему, старается не только вылечить, но и спасти его от одиночества, отчаяния, пьянства.
Снисходительность, доброта и терпение врача пробуждают в угловатом хулигане отзывчивость, благодарность, человечность, солидарность.
Когда вновь появляются гангстеры, «Пьяный ангел», не желая подчиниться законам преступного мира, законам злобы, бросается на защиту наивной и доверчивой медсестры.', 'tt0040979', 98, 7.6, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '64016', id FROM film WHERE kinopoisk_id = 64016
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (161212, 'Великолепное воскресенье', 1947, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/161212.jpg', NULL, 'В центре сюжета — влюблённые, не имеющие ни денег, ни пищи, но пытающиеся весело провести свой выходной день. Улицы, дышащие смятением и неустроенностью, безработные и хулиганы, по сути такие же жертвы времени. Любовь и надежда юных влюблённых оберегают их от враждебности окружающего мира.', 'tt0039871', 108, 7.2, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '161212', id FROM film WHERE kinopoisk_id = 161212
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (161211, 'Не сожалею о своей юности', 1946, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/161211.jpg', NULL, 'В 1933 году фашисты вынудили профессора Ягихара уйти из университета города Киото. Один из его любимых учеников, Итогава, остался в университете, другой, Ногэ, бросил учебу, посвятив себя левому движению. Дочь Ягихара, Юкиэ, всей душой тянется к страстному борцу Ногэ, но, когда тот на время отступает от движения, ее охватывает отчаяние. В 1941 году Юкиэ, стремясь к самостоятельной жизни, приезжает в Токио. Здесь она встречается с Итогава, который стал прокурором, и через него узнает, что Ногэ тоже находится в Токио. Юкиэ вновь встречается с Ногэ, который участвует в подпольном антивоенном движениии. Она поселяется вместе с ним, но счастье их длится недолго.', 'tt0039090', 110, 7.2, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '161211', id FROM film WHERE kinopoisk_id = 161211
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (60258, 'Идущие за хвостом тигра', 1945, '["триллер","драма","приключения"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/60258.jpg', NULL, 'Япония. 1185 год. Надменные Хэки разбиты на море. Их победитель Миномото Есицунэ должен возвратиться в столицу после своих доблестных подвигов. Но Миномото Еримото, известный своей подозрительностью, поверил злословью вассала Киновара и решил убить Есицунэ - своего младшего брата.

Объявленный вне закона по всей Японии Есицунэ и шесть его верных вассалов, переодевшись в монахов, пробираются на север по провинции Фудживара Кидихиро. Приблизившись к враждебной заставе Атака, они решают пересечь перевал...', 'tt0038182', 59, 7, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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
SELECT 'kinopoisk', '60258', id FROM film WHERE kinopoisk_id = 60258
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (78064, 'Самые красивые', 1944, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/78064.jpg', NULL, 'Фильм рассказывает о нелёгком труде женщин на военном заводе. Героини выведены не патриотично-иступлёнными автоматами, а живыми людьми, тонко чувствующими и способными на глубокие переживания.', 'tt0036947', 85, 5.7, 85365, 'Акира Куросава', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/85365.jpg')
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

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1047883, 'Однажды в… Голливуде', 2019, '["драма","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1047883.jpg', 'Можно ли переписать историю? Самый ностальгический фильм Тарантино — с Шэрон Тейт, Брюсом Ли и Чарли Мэнсоном', '1969 год, золотой век Голливуда уже закончился. Известный актёр Рик Далтон и его дублер Клифф Бут пытаются найти свое место в стремительно меняющемся мире киноиндустрии.', 'tt7131622', 161, 7.7, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '1047883', id FROM film WHERE kinopoisk_id = 1047883
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (819101, 'Омерзительная восьмерка', 2015, '["триллер","драма","криминал","детектив","вестерн"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/819101.jpg', 'Снег и несколько ублюдков на Диком Западе. Эффектная сатира на американские ценности от Квентина Тарантино', 'США после Гражданской войны. Легендарный охотник за головами Джон Рут по кличке Вешатель конвоирует заключенную. По пути к ним прибиваются еще несколько путешественников. Снежная буря вынуждает компанию искать укрытие в лавке на отшибе, где уже расположилось весьма пёстрое общество: генерал конфедератов, мексиканец, ковбой… И один из них — не тот, за кого себя выдает.', 'tt3460252', 168, 8, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '819101', id FROM film WHERE kinopoisk_id = 819101
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (586397, 'Джанго освобожденный', 2012, '["драма","вестерн","боевик","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/586397.jpg', 'Метко шутя и стреляя, охотники за головами уничтожают негодяев. Квентин Тарантино пробует силы в вестерне', 'Шульц — эксцентричный охотник за головами, который выслеживает и отстреливает самых опасных преступников. Он освобождает раба по имени Джанго, поскольку тот может помочь ему в поисках трёх бандитов. Джанго знает этих парней в лицо, ведь у него с ними свои счёты.', 'tt1853728', 165, 8.3, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '586397', id FROM film WHERE kinopoisk_id = 586397
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (9691, 'Бесславные ублюдки', 2009, '["драма","боевик","комедия","военный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/9691.jpg', 'Американский спецотряд жестоко расправляется с нацистами. Пародия на военные фильмы от Квентина Тарантино', 'Вторая мировая война. В оккупированной немцами Франции группа американских солдат-евреев наводит страх на нацистов, жестоко убивая и скальпируя солдат.', 'tt0361748', 153, 8.1, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '9691', id FROM film WHERE kinopoisk_id = 9691
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (273064, 'Доказательство смерти', 2007, '["триллер","криминал","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/273064.jpg', 'Маньяк на непробиваемой машине преследует девушек. Кровавая гонка Квентина Тарантино из дилогии «Грайндхаус»', 'Три чирлидерши решают развлечься и отправляются в местную забегаловку. Они даже не подозревают, что на этот раз их ждет особый интерес со стороны мужчин. Каскадер Майк украдкой наблюдает за ними из своего автомобиля. Он любит быструю езду и не прочь подбросить до дома симпатичную девушку. А ещё он считает, что выйдет сухим из воды даже в случае самой ужасной аварии.', 'tt1028528', 114, 7.1, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '273064', id FROM film WHERE kinopoisk_id = 273064
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (47015, 'Убить Билла 2', 2004, '["триллер","криминал","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/47015.jpg', 'Черная Мамба все ближе к главарю банды. Продолжение синефильского экшена Квентина Тарантино', 'Убив двух человек из банды, Невеста лишь наполовину приблизилась к цели. Теперь на очереди Бад и Элли Драйвер. Еще два опасных шага перед последней схваткой, в которой она должна убить Билла.', 'tt0378194', 137, 7.6, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '47015', id FROM film WHERE kinopoisk_id = 47015
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2717, 'Убить Билла', 2003, '["триллер","криминал","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2717.jpg', 'Наемная убийца жестоко мстит бывшим подельникам. Жестокий боевик Квентина Тарантино — с анимацией и отсылками', 'В беременную наёмную убийцу по кличке Чёрная Мамба во время бракосочетания стреляет человек по имени Билл. Но голова у женщины оказалась крепкой — пролежав четыре года в коме, бывшая невеста приходит в себя. Она горит желанием найти предателей. Теперь только безжалостная месть успокоит сердце Чёрной Мамбы, и она начинает по очереди убивать членов банды Билла, решив оставить главаря напоследок.', 'tt0266697', 111, 7.7, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '2717', id FROM film WHERE kinopoisk_id = 2717
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4628, 'Джеки Браун', 1997, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4628.jpg', 'Стюардесса ведет двойную игру ради полмиллиона долларов. Квентин Тарантино экранизирует Элмора Леонарда', 'Джеки Браун работает стюардессой и подрабатывает контрабандой наличных денег в страну для торговца оружием. Все складывается отлично до того момента, пока ее не арестовывают федеральные агенты. На свободе она может остаться, только «заложив» торговца. Рисковая девушка принимает решение и полмиллиона присвоить, и от торговца оружием избавиться.', 'tt0119396', 154, 7.1, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '4628', id FROM film WHERE kinopoisk_id = 4628
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (342, 'Криминальное чтиво', 1994, '["драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/342.jpg', 'Несколько связанных историй из жизни бандитов. Шедевр Квентина Тарантино, который изменил мировое кино', 'Двое бандитов Винсент Вега и Джулс Винфилд ведут философские беседы в перерывах между разборками и решением проблем с должниками криминального босса Марселласа Уоллеса.
В первой истории Винсент проводит незабываемый вечер с женой Марселласа Мией. Во второй Марселлас покупает боксёра Бутча Кулиджа, чтобы тот сдал бой. В третьей истории Винсент и Джулс по нелепой случайности попадают в неприятности.', 'tt0110912', 154, 8.7, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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
SELECT 'kinopoisk', '342', id FROM film WHERE kinopoisk_id = 342
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (394, 'Бешеные псы', 1991, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/394.jpg', 'Гангстеры артистично спорят о том, кто их кинул. Кровожадный и веселый дебют Квентина Тарантино', 'Это должно было стать идеальным преступлением. Задумав ограбить ювелирный магазин, криминальный босс Джо Кэбот собрал вместе шестерых опытных и совершенно незнакомых друг с другом преступников. Но с самого начала все пошло не так, и обычный грабеж превратился в кровавую бойню.', 'tt6493238', 100, 8.1, 7640, 'Квентин Тарантино', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/7640.jpg')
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

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (6385370, 'Одиссея', 2026, '["приключения","боевик","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/6385370.jpg', 'Его путь домой — величайшая история на свете. Мэтт Дэймон и Том Холланд в новом шедевре Кристофера Нолана', 'Прошло уже восемь лет после падения Трои, а царица Итаки Пенелопа всё ещё ждёт возвращения Одиссея из военного похода. Пока во дворце непрестанно пируют претенденты на её руку, а также на пустующий трон, и требуют выбрать одного из них, подросший принц Телемах отправляется к царю Спарты Менелаю, чтобы разузнать что-нибудь об отце. Тем временем почти потерявший память Одиссей проводит безмятежные дни на далёком острове нимфы Калипсо и мучительно вспоминает трагический путь с остатками войска из Трои — путешествие, в котором выжил он один.', 'tt33764258', 172, 8, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '6385370', id FROM film WHERE kinopoisk_id = 6385370
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4664634, 'Оппенгеймер', 2023, '["драма","биография","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4664634.jpg', 'Одно изобретение изменит ход истории. Шедевр Кристофера Нолана, получивший 7 «Оскаров»', 'История жизни американского физика-теоретика Роберта Оппенгеймера, который во времена Второй мировой войны руководил Манхэттенским проектом — секретными разработками ядерного оружия.', 'tt15398776', 180, 8.1, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '4664634', id FROM film WHERE kinopoisk_id = 4664634
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1236063, 'Довод', 2020, '["фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1236063.jpg', '«Не пытайся понять — почувствуй» Виртуозный фантастический боевик Кристофера Нолана', 'После теракта в киевском оперном театре агент ЦРУ объединяется с британской разведкой, чтобы противостоять русскому олигарху, который сколотил состояние на торговле оружием. Для этого агенты используют инверсию времени — технологию будущего, позволяющую времени идти вспять.', 'tt6723592', 150, 7.5, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '1236063', id FROM film WHERE kinopoisk_id = 1236063
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (931677, 'Дюнкерк', 2017, '["триллер","драма","боевик","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/931677.jpg', 'Сотни тысяч солдат попадают в ловушку на побережье. Военная драма Кристофера Нолана, которая работает как часы', 'Франция, Вторая мировая война. 400 тысяч британских солдат оказываются в окружении в Дюнкерке. Командование союзников пытается провести эвакуацию с моря, но корабли подвергаются постоянным авианалётам немцев, а французская армия вскоре не сможет сдерживать наступающие немецкие войска.', 'tt5013056', 106, 7.3, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '931677', id FROM film WHERE kinopoisk_id = 931677
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (258687, 'Интерстеллар', 2014, '["драма","фантастика","приключения"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/258687.jpg', 'Отец летит к звёздам ради будущего детей — и всего человечества. Космическая одиссея Кристофера Нолана', 'Когда засуха, пыльные бури и вымирание растений приводят человечество к продовольственному кризису, коллектив исследователей и учёных отправляется сквозь червоточину (которая предположительно соединяет области пространства-времени через большое расстояние) в путешествие, чтобы превзойти прежние ограничения для космических путешествий человека и найти планету с подходящими для человечества условиями.', 'tt0816692', 169, 8.7, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '258687', id FROM film WHERE kinopoisk_id = 258687
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (437410, 'Темный рыцарь: Возрождение легенды', 2012, '["триллер","драма","криминал","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/437410.jpg', 'Анархист в маске грозит взорвать Готэм и уничтожить Бэтмена. Грандиозный финал трилогии Кристофера Нолана', 'Восемь лет назад Бэтмен растворился в ночи, превратившись из героя в беглеца. Приняв на себя вину за смерть прокурора Харви Дента, он пожертвовал всем. Вместе с комиссаром Гордоном они решили, что так будет лучше для всех. Пока преступность была раздавлена антикриминальным актом Дента, ложь действовала.

Тем не менее, еще опаснее становится появление нового врага Бэйна, чье лицо закрыто маской.  Он разворачивает в Готэме чудовищную деятельность, и это вынуждает Брюса Уэйна выйти из импровизированного изгнания. Однако даже надев свой костюм, Бэтмен может проиграть Бэйну. Но с появлением хитрой воровки по прозвищу Женщина — Кошка с загадочным прошлым всё меняется.', 'tt1345836', 165, 8.2, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '437410', id FROM film WHERE kinopoisk_id = 437410
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (447301, 'Начало', 2010, '["триллер","драма","детектив","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/447301.jpg', 'Профессиональные воры внедряются в сон наследника огромной империи. Фантастический боевик Кристофера Нолана', 'Кобб – талантливый вор, лучший из лучших в опасном искусстве извлечения: он крадет ценные секреты из глубин подсознания во время сна, когда человеческий разум наиболее уязвим. Редкие способности Кобба сделали его ценным игроком в привычном к предательству мире промышленного шпионажа, но они же превратили его в извечного беглеца и лишили всего, что он когда-либо любил.

И вот у Кобба появляется шанс исправить ошибки. Его последнее дело может вернуть все назад, но для этого ему нужно совершить невозможное – инициацию. Вместо идеальной кражи Кобб и его команда спецов должны будут провернуть обратное. Теперь их задача – не украсть идею, а внедрить ее. Если у них получится, это и станет идеальным преступлением.

Но никакое планирование или мастерство не могут подготовить команду к встрече с опасным противником, который, кажется, предугадывает каждый их ход. Врагом, увидеть которого мог бы лишь Кобб.', 'tt1375666', 148, 8.7, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '447301', id FROM film WHERE kinopoisk_id = 447301
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (111543, 'Темный рыцарь', 2008, '["триллер","драма","криминал","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/111543.jpg', '«Чё ты такой серьёзный?» Супергеройский блокбастер Кристофера Нолана, который изменил законы жанра', 'Бэтмен поднимает ставки в войне с криминалом. С помощью лейтенанта Джима Гордона и прокурора Харви Дента он намерен очистить улицы Готэма от преступности. Сотрудничество оказывается эффективным, но скоро они обнаружат себя посреди хаоса, развязанного восходящим криминальным гением, известным напуганным горожанам под именем Джокер.', NULL, 152, 8.5, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '111543', id FROM film WHERE kinopoisk_id = 111543
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (195334, 'Престиж', 2006, '["триллер","драма","детектив","фантастика"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/195334.jpg', 'На что пойдут иллюзионисты ради идеального трюка? Виртуозный триллер с Хью Джекманом и Кристианом Бэйлом', 'Роберт и Альфред - фокусники-иллюзионисты, которые на рубеже XIX и XX веков соперничали друг с другом в Лондоне. С годами их дружеская конкуренция на профессиональной почве перерастает в настоящую войну.

Они готовы на все, чтобы выведать друг у друга секреты фантастических трюков и сорвать их исполнение. Непримиримая вражда, вспыхнувшая между ними, начинает угрожать жизни окружающих их людей…', 'tt0482571', 130, 8.5, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '195334', id FROM film WHERE kinopoisk_id = 195334
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (47237, 'Бэтмен: Начало', 2005, '["драма","фантастика","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/47237.jpg', '«Бояться нечего, кроме самого страха». Экшен Кристофера Нолана, который перезапустил супергероику', 'В детстве юный наследник огромного состояния Брюс Уэйн оказался свидетелем убийства своих родителей, и тогда он решил бороться с преступностью. Спустя годы он отправляется в путешествие по миру, чтобы найти способ восстановить справедливость. Обучение у мудрого наставника боевым искусствам дает ему силу и смелость. Вернувшись в родной город, Уэйн становится Бэтменом и ведет борьбу со злом.', 'tt0372784', 140, 7.9, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '47237', id FROM film WHERE kinopoisk_id = 47237
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (712, 'Бессонница', 2002, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/712.jpg', 'Детектив расследует убийство в городе, где не наступает ночь. Аль Пачино в триллере Кристофера Нолана', 'Опытный детектив полиции Лос-Анджелеса Уилл Дормер вместе со своим напарником направлен в маленький городок на Аляске, чтобы расследовать убийство семнадцатилетней девушки.

Напарник Дормера погибает во время одного из полицейских дежурств на пустынном скалистом берегу. Тем временем расследование продвигается, и у полицейских появляется подозреваемый. Это Уолтер Финч — человек романтического склада характера, ведущий уединенный образ жизни.

Смерть напарника лишает детектива сна. Все больше запутываясь в сетях махинаций Финча, Дормер рискует потерять не только сон этими белыми летними ночами.', 'tt0278504', 118, 7.4, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '712', id FROM film WHERE kinopoisk_id = 712
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (335, 'Мементо', 2000, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/335.jpg', 'Потеряв жену, Леонард пускается в одиссею по собственной памяти. Первый шедевр Кристофера Нолана', 'Леонард Шелби изысканно и дорого одет, ездит на новеньком «Ягуаре», но останавливается в дешевых мотелях. Он всеми силами пытается найти убийцу жены. Его проблема — редкая форма амнезии, потеря короткой памяти — помня все до убийства, он не помнит, что было 15 минут назад.', 'tt0209144', 113, 7.9, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '335', id FROM film WHERE kinopoisk_id = 335
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (8350, 'Преследование', 1999, '["триллер","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/8350.jpg', 'Писатель и вор вторгаются в чужие жизни. Малобюджетный неонуар с фирменным почерком Кристофера Нолана', 'Молодой писатель в поисках материала встречает вора, который берёт его под своё крыло.', NULL, 70, 7.5, 41477, 'Кристофер Нолан', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/41477.jpg')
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
SELECT 'kinopoisk', '8350', id FROM film WHERE kinopoisk_id = 8350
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

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (484791, 'Метод исключения', 2025, '["триллер","драма","криминал","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/484791.jpg', 'Он убьёт всех, чтобы получить эту работу. Изящный триллер со звездой «Игры в кальмара»', 'Четверть века проработав в бумажной промышленности, Ю Ман-су стал высококлассным специалистом. Он выкупил и отремонтировал принадлежавший отцу загородный дом и считает себя счастливым семьянином и состоявшимся человеком, поэтому сильным шоком для мужчины становится внезапное увольнение. Из-за кризиса в отрасли так и не найдя работу по специальности, через несколько месяцев Ман-су сталкивается с перспективой потери дома и от отчаяния решает физически устранить конкурентов на должность в компании мечты — таких же безработных бедолаг с блестящими резюме.', 'tt1527793', 139, 7, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '484791', id FROM film WHERE kinopoisk_id = 484791
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4417005, 'Сочувствующий', 2024, '["драма","комедия","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4417005.jpg', 'Вьетнамский двойной агент должен следить за соотечественниками в США. Роберт Дауни мл. сразу в пяти ролях', 'Заключённый исправительного лагеря во Вьетнаме пишет признание. Некоторое время назад, когда война уже близилась к завершению, он служил капитаном при генерале Южного Вьетнама и шпионил в пользу Севера. Он сотрудничал с ЦРУ, тяжело переживал пытки пойманных коммунистических товарищей и после победы мечтал начать строить прекрасный Вьетнам будущего, но получил приказ бежать вместе с генералом в США. В новой стране капитан пытался найти своё место и продолжал исправно докладывать Вьетконгу.', 'tt14404618', NULL, 6.8, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '4417005', id FROM film WHERE kinopoisk_id = 4417005
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1435399, 'Решение уйти', 2022, '["триллер","криминал","мелодрама","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1435399.jpg', 'Депрессивный детектив увлекается вдовой, которую подозревают в убийстве мужа. Приз за режиссуру в Каннах', 'Детектив расследует смерть мужчины, упавшего со скалы. Вдова покойного сотрудничает со следствием, но чем дальше продвигается дело, тем больше детектив её подозревает и тем сильнее влюбляется.', 'tt12477480', 138, 7.1, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '1435399', id FROM film WHERE kinopoisk_id = 1435399
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (851960, 'Служанка', 2016, '["триллер","драма","мелодрама","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/851960.jpg', 'Мошенница поступает на службу в богатый дом. Корейский эротический триллер о жажде мести от режиссера «Олдбоя»', '1930-е годы, Корея под властью Японии. Мошенник по прозвищу Граф предлагает бедной девушке Сук-хи поучаствовать в деле, обещая солидный заработок. Он рассчитывает очаровать богатую японку Хидэко, сбежать с ней в Японию, жениться, затем объявить её сумасшедшей, упечь в дурдом и завладеть богатством. А Сук-хи должна ему помочь, нанявшись в услужение к Хидэко. Что она и сделала. Но внезапно идеальный план Графа оказывается под угрозой.', 'tt4016934', 144, 7.7, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '851960', id FROM film WHERE kinopoisk_id = 851960
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (264350, 'Жажда', 2009, '["драма","мелодрама","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/264350.jpg', NULL, 'Уважаемый и любимый прихожанами священник добровольно участвует в испытании экспериментальной вакцины от смертельной болезни. В результате он заболевает, умирает, а потом оживает. Вскоре у священника улучшается зрение, и появляются другие интересные навыки — умение летать, быстро заживать и восстанавливаться, а также непреодолимое и быстро растущее желание пить человеческую кровь.', 'tt0762073', 133, 6.8, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '264350', id FROM film WHERE kinopoisk_id = 264350
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (264351, 'Я киборг, но это нормально', 2006, '["драма","мелодрама","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/264351.jpg', NULL, 'Ён-гун внезапно решила, что она не человек, а киборг. Она общается с машинами, и есть ей теперь не нужно, энергию можно получать из батареек. Естественно, девушку положили в психбольницу, где доктора пытаются заставить её принимать пищу традиционным для людей способом. Не менее странный молодой человек обитает в соседней палате — он считает, что может воровать души и черты характера. Вот и встретились два одиночества.', 'tt0497137', 105, 7, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '264351', id FROM film WHERE kinopoisk_id = 264351
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (102472, 'Сочувствие госпоже Месть', 2005, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/102472.jpg', NULL, '19-летняя Ли Гым-джа попадает в тюрьму по ложному обвинению в похищении и убийстве ребёнка. В тюрьме женщина вынашивает план мести и завоевывает сердца заключенных собственной добротой, получив имя Добросердечная госпожа Гым-джа. Отсидев 13 лет, мстительница с помощью тюремных подруг отправляется разыскивать того, кто поломал ей жизнь.', 'tt0451094', 115, 7.6, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '102472', id FROM film WHERE kinopoisk_id = 102472
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (81770, 'Три... экстрима', 2004, '["драма","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/81770.jpg', NULL, 'Три страшные истории. Кёко — знаменитая писательница и красивая женщина, но ведет одинокий образ жизни. Когда она была ребёнком, с ней случилось что-то страшное.
Ни одна женщина не сможет устоять, если ей представится возможность омолодиться. А Чин может себе это позволить, ведь бывшая звезда телевидения замужем за богачом. Чин знакомится с женщиной Мэй, которая готовит ей пельмени по особому рецепту.
Знаменитый режиссёр, вернувшись однажды домой, обнаруживает там совершенно незнакомого человека. Этот незнакомец — актер массовки, на которого Рю никогда не обращал внимания, и у мужчины есть план мести.', 'tt0420251', 126, 6.6, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '81770', id FROM film WHERE kinopoisk_id = 81770
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (75871, 'Олдбой', 2003, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/75871.jpg', 'Мститель ищет обидчиков, отнявших у него свободу и семью. Один из лучших триллеров XXI века', '1988 год. Обыкновенный и ничем непримечательный бизнесмен О Дэ-cу в день трёхлетия дочери по пути домой напивается, начинает хулиганить и закономерно попадает в полицейский участок. Из участка его под своё поручительство забирает друг детства. Пока тот звонит жене незадачливого пьяницы, О Дэ-су пропадает. Неизвестные похищают его и помещают в комнату без окон на 15 лет.', 'tt0364569', 120, 8.1, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '75871', id FROM film WHERE kinopoisk_id = 75871
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (75872, 'Сочувствие господину Месть', 2002, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/75872.jpg', NULL, 'Глухонемой Рю живет вместе с больной сестрой, которая нуждается в пересадке почки. Рю только что уволили, и он со своей подружкой решает похитить дочь начальника, чтобы на полученный выкуп сделать трансплантацию. Но всё идет катастрофически не так.', 'tt0310775', 129, 7.4, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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
SELECT 'kinopoisk', '75872', id FROM film WHERE kinopoisk_id = 75872
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (47386, 'Объединённая зона безопасности', 2000, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/47386.jpg', 'Перемирие между двумя странами оказывается под угрозой из-за перестрелки на границе. Драма режиссера «Олдбоя»', 'В деревне перемирия Пханмунджом, находящейся на границе Северной и Южной Корей в так называемой Объединенной зоне безопасности, происходит инцидент с погибшими с северной стороны и пострадавшими с южной. Разобраться в произошедшем приглашают представителя нейтральной стороны.', 'tt0260991', 110, 8, 465133, 'Пак Чхан-ук', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/465133.jpg')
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

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (462656, 'Убийца', 2023, '["триллер","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462656.jpg', 'Киллер, проваливший задание, сам становится мишенью. Майкл Фассбендер в стильном триллере Дэвида Финчера', 'Высококлассный наемный убийца, склонный к мизантропическому философствованию, поджидает жертву в Париже. Когда всё идёт не по плану, он сам рискует превратиться в мишень и отправляется разбираться с собственными заказчиками.', 'tt1136617', 118, 6.6, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '462656', id FROM film WHERE kinopoisk_id = 462656
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1283862, 'Манк', 2020, '["драма","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1283862.jpg', NULL, '1940 год. Нью-йоркский острослов Герман Манкевич, когда-то приехавший покорять Голливуд и в целом преуспевший, с переломами после автоаварии уединяется в домике посреди пустыни Мохаве. Он помещен в заточение продюсером Джоном Хаусменом и молодым режиссером Орсоном Уэллсом: Манк — так называют его друзья — должен всего за три месяца написать для Уэллса сценарий. А лучше бы за два. Манк вспоминает последние годы, проведённые в Голливуде, и переносит опыт личного общения с воротилами бизнеса в сценарий.', 'tt10618286', 131, 7, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '1283862', id FROM film WHERE kinopoisk_id = 1283862
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (692861, 'Исчезнувшая', 2014, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/692861.jpg', 'Жена Ника бесследно исчезает в день пятилетия свадьбы. Один из главных шедевров Дэвида Финчера', 'Всё было готово для празднования пятилетия супружеской жизни, когда вдруг необъяснимо пропала виновница торжества. Остались следы борьбы в доме, кровь, которую явно пытались стереть, и цепочка подсказок в игре «охота за сокровищами» - жена ежегодно устраивала её для своего обожаемого мужа. И похоже, что эти подсказки дают шанс пролить свет на судьбу исчезнувшей.', 'tt2267998', 149, 8, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '692861', id FROM film WHERE kinopoisk_id = 692861
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (491724, 'Девушка с татуировкой дракона', 2011, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/491724.jpg', 'Репортер и хакерша расследуют убийство. Мощная голливудская адаптация детективного бестселлера Стига Ларссона', '40 лет назад Харриет Вангер бесследно пропала на острове, принадлежащем могущественному клану Вангер. Тело так и не нашли, но её дядя убежден, что девушку убили, и что убийца является членом его собственной неблагополучной семьи. Он нанимает опального журналиста Микаэля Блумквиста и татуированную хакершу Лисбет Саландер для проведения расследования.', 'tt1568346', 158, 7.8, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '491724', id FROM film WHERE kinopoisk_id = 491724
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (427198, 'Социальная сеть', 2010, '["драма","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/427198.jpg', 'У студента Гарварда появляется идея, сулящая миллионы долларов. Самый совершенный фильм Дэвида Финчера', 'Октябрьский вечер 2003 года. Студента Гарварда Марка Цукерберга бросает его девушка. Раздосадованный Марк, подогретый алкоголем, решает отомстить и публикует злобный и оскорбительный пост в адрес бывшей подруги. Но этого парню показалось мало. Он решает создать сайт, позволяющий сформировать рейтинг студенток по степени привлекательности. Марк взламывает базы данных различных общежитий, скачивает фотографии и всю необходимую информацию, используя алгоритм, предложенный его другом Эдуардо. После сбора данных Марк создаёт страницу facemash.com, где студенты могут проголосовать за одну из двух девушек, которая по их мнению является более привлекательной. Так начинается история создания одной из крупнейшей социальных сетей мира, которая впоследствии получит название Facebook.', 'tt1285016', 120, 7.7, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '427198', id FROM film WHERE kinopoisk_id = 427198
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (81555, 'Загадочная история Бенджамина Баттона', 2008, '["драма","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/81555.jpg', 'Мужчина родился стариком и начал молодеть. Брэд Питт в эпической драме Дэвида Финчера, получившей три «Оскара»', 'Фильм о мужчине, который родился в возрасте 80 лет, а затем… начал молодеть. Этот человек, как и каждый из нас, не мог остановить время. Его путь в ХХI век, берущий свое начало в Новом Орлеане в 1918 году в самом конце Первой Мировой войны, будет столь необычен, что вряд ли мог иметь место в жизни кого-либо другого. Фильм повествует о судьбе уникального человека, о людях и событиях, что ждут его впереди, о любви, которую он обретет и потеряет, о радостях жизни и грусти потерь и о том, что остается с нами вне времени.', 'tt0421715', 166, 8.1, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '81555', id FROM film WHERE kinopoisk_id = 81555
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (102838, 'Зодиак', 2007, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/102838.jpg', 'Неуловимый убийца терроризирует Сан-Франциско. Виртуозный детектив Дэвида Финчера, снятый по реальному делу', '4 июля 1969 года неизвестный расстреливает влюблённую парочку на окраине города Вальехо в штате Калифорния. Месяц спустя в издательства крупных газет начинают приходить зашифрованные письма, в которых убийца, называющий себя Зодиаком, угрожает убить ещё 12 человек, если текст письма, содержащий тайну его личности, не будет опубликован на передовице. Помимо полицейских из разных штатов к расследованию подключаются матёрый репортёр San Francisco Chronicle Пол Эйвери и молодой карикатурист Роберт Грейсмит, работающий в той же газете. Вскоре убийца наносит новый удар.', 'tt0443706', 158, 7.3, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '102838', id FROM film WHERE kinopoisk_id = 102838
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (780, 'Комната страха', 2002, '["триллер","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/780.jpg', 'Запертые в одной комнате мать с дочкой обороняются от бандитов. Леденящий герметичный триллер Дэвида Финчера', 'Нью-Йорк. После болезненного развода Мег с дочерью-подростком Сарой въезжает в только что купленный дом на Манхэттене, ранее принадлежавший миллионеру. Помимо всего прочего дом оборудован современной системой сигнализации и специальной комнатой с видеонаблюдением, в которой можно спрятаться в случае проникновения воров. После того как стальная дверь толщиной в несколько сантиметров закрывается, попасть в комнату извне становится невозможно. В первую же ночь на новом месте Мег и Саре приходится воспользоваться этой комнатой, когда в дом проникают грабители.', 'tt0258000', 107, 7.3, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '780', id FROM film WHERE kinopoisk_id = 780
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (361, 'Бойцовский клуб', 1999, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/361.jpg', 'Бессонница, драки и мыло. Контркультурный шедевр Дэвида Финчера, который можно пересматривать бесконечно', 'Сотрудник страховой компании страдает хронической бессонницей и отчаянно пытается вырваться из мучительно скучной жизни. Однажды в очередной командировке он встречает некоего Тайлера Дёрдена — харизматического торговца мылом с извращенной философией. Тайлер уверен, что самосовершенствование — удел слабых, а единственное, ради чего стоит жить, — саморазрушение.

Проходит немного времени, и вот уже новые друзья лупят друг друга почем зря на стоянке перед баром, и очищающий мордобой доставляет им высшее блаженство. Приобщая других мужчин к простым радостям физической жестокости, они основывают тайный Бойцовский клуб, который начинает пользоваться невероятной популярностью.', 'tt0137523', 139, 8.7, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '361', id FROM film WHERE kinopoisk_id = 361
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (12198, 'Игра', 1997, '["триллер","драма","детектив","приключения"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/12198.jpg', 'Жизнь банкира превращается в ад, но, возможно, это кем-то спланировано. Хищный и едкий триллер Дэвида Финчера', 'Николас Ван Ортон - само воплощение успеха. Он преуспевает, он невозмутим и спокоен, привык держать любую ситуацию под контролем. На день рождения Николас получает необычный подарок - билет для участия в «Игре».

Ему обещают, что игра вернет яркие чувства, позволит ощутить вкус и остроту жизни. Вступив в игру, Николас начинает осознавать, что это игра всерьез, игра не на жизнь, а на смерть.', 'tt0119174', 129, 8.3, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '12198', id FROM film WHERE kinopoisk_id = 12198
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (377, 'Семь', 1995, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/377.jpg', 'Детективы ищут маньяка, убивающего грешников. Выдающийся триллер Дэвида Финчера, ставший классикой жанра', 'Детектив Уильям Сомерсет — ветеран уголовного розыска, мечтающий уйти на пенсию и уехать подальше от города и его грешных обитателей. За семь дней до пенсии на Сомерсета сваливаются две неприятности: молодой напарник Миллс и особо изощренное убийство. Острый ум опытного следователя сразу определяет, что за этим преступлением, скорее всего, последуют другие.', 'tt0114369', 127, 8.3, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
SELECT 'kinopoisk', '377', id FROM film WHERE kinopoisk_id = 377
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2286, 'Чужой 3', 1992, '["триллер","фантастика","боевик","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2286.jpg', 'Схватка с инопланетными чудищами перемещается на зловещую планету-тюрьму. Первый полный метр Дэвида Финчера', 'После бегства с планеты Чужих космический корабль Рипли терпит катастрофу вблизи так называемой планеты-тюрьмы — места, где отсиживают свой срок убийцы, насильники и прочие отбросы общества. Вместе с Рипли на эту планету попадает зародыш чужого, который и был причиной гибели корабля. Довольно быстро он превращается в гигантскую, зубастую тварь.', 'tt0103644', 115, 6.9, 2944, 'Дэвид Финчер', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/2944.jpg')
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
JOIN film f ON f.kinopoisk_id = 692861
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 3
FROM collection c
JOIN film f ON f.kinopoisk_id = 491724
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 4
FROM collection c
JOIN film f ON f.kinopoisk_id = 427198
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 5
FROM collection c
JOIN film f ON f.kinopoisk_id = 81555
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 6
FROM collection c
JOIN film f ON f.kinopoisk_id = 102838
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 7
FROM collection c
JOIN film f ON f.kinopoisk_id = 780
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 8
FROM collection c
JOIN film f ON f.kinopoisk_id = 361
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 9
FROM collection c
JOIN film f ON f.kinopoisk_id = 12198
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 10
FROM collection c
JOIN film f ON f.kinopoisk_id = 377
WHERE c.slug = 'director-david-fincher'
ON CONFLICT (collection_id, film_id) DO UPDATE SET sort_order = EXCLUDED.sort_order;

INSERT INTO collection_film (collection_id, film_id, sort_order)
SELECT c.id, f.id, 11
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
