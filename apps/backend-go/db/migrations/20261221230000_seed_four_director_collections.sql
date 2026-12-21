-- Director collection data migration. Regenerate via gen_director_collections_migration.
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

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (6548088, 'Собачьи звёзды', 2026, '["драма","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/6548088.jpg', 'Пилот отправляется на поиски источника загадочного сигнала. Джейкоб Элорди в постапокалиптике Ридли Скотта', '2035 год. Вирус истребил большую часть человечества, а выжившим приходится справляться не только с разрухой, но и с нападениями мародёров. Механик и пилот Хиг, потерявший жену и маленького ребёнка во время эпидемии, живёт вместе с псом Джаспером и суровым и циничным Бэнгли в самолётном ангаре на заброшенном аэродроме в Колорадо, периодически вылетая на разведку и пополнение припасов в Денвер. Однажды во время ночной атаки чужаков Джаспер погибает, и Хиг решает улететь на поиски города Гранд-Джанкшен, откуда он неоднократно ловил радиосигнал.', 'tt21285562', 100, 6.4, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '6548088', id FROM film WHERE kinopoisk_id = 6548088
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1207839, 'Гладиатор II', 2024, '["драма","боевик","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1207839.jpg', 'Его месть может разрушить империю. Грандиозный экшен Ридли Скотта — с Полом Мескалом и боевыми носорогами', '200 год нашей эры. Армия Римской империи под командованием генерала Марка Акация штурмует Нумидию — последнее свободное государство в Северной Африке. В битве с захватчиками у воина Ханно погибает супруга-лучница, а сам он попадает в плен. Вместе с другими пленниками его готовятся продать в рабство, но благодаря физической выносливости и боевым навыкам его замечает и покупает организатор гладиаторских боёв Макрин. Так воин становится гладиатором, одержимым жаждой мести римскому полководцу. Макрин обещает Ханно устроить встречу с его заклятым врагом, если парень будет эффектно, красочно и яростно сражаться на арене Колизея.', 'tt9218128', 148, 6.2, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '1207839', id FROM film WHERE kinopoisk_id = 1207839
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1437923, 'Наполеон', 2023, '["драма","биография","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1437923.jpg', 'Из простого артиллериста — в императоры Франции. Хоакин Феникс в грандиозном эпосе Ридли Скотта', 'История тяжёлого пути Бонапарта к власти через призму его изменчивых отношений с любовью всей жизни — Жозефиной.', 'tt13287846', 158, 6.3, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '1437923', id FROM film WHERE kinopoisk_id = 1437923
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1289738, 'Последняя дуэль', 2021, '["драма","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1289738.jpg', 'Конфликт двух рыцарей с трех точек зрения. Джоди Комер, Мэтт Дэймон и Адам Драйвер в драме Ридли Скотта', 'Франция, конец XIV века. Отношения между рыцарем Жаном де Карружем и его соратником и соседом Жаком Ле Гри постепенно портятся, и дело доходит до неразрешимого конфликта. Оскорблённый Карруж обращается за помощью к королю Франции Карлу VI, и тот постановляет — противники должны решить спор в смертельной дуэли.', 'tt4244994', 152, 7.4, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '1289738', id FROM film WHERE kinopoisk_id = 1289738
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1449368, 'Дом Gucci', 2021, '["триллер","драма","криминал","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1449368.jpg', 'Бесцеремонная простолюдинка переворачивает модную империю вверх дном. Скандальная драма Ридли Скотта', 'Милан, 1978 год. Девушка из небогатой семьи Патриция Реджани на вечеринке знакомится с Маурицио Гуччи, нерешительным наследником знаменитого модного дома. Несмотря на неодобрение его отца Родольфо и отлучение от финансирования, молодые люди женятся. Но дядя Маурицио, второй владелец империи Альдо Гуччи, хочет наладить семейные отношения, и Патриция, пользуясь советами и наущениями телевизионной гадалки, решает извлечь из этой ситуации максимальную выгоду.', 'tt11214590', 158, 7.2, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '1449368', id FROM film WHERE kinopoisk_id = 1449368
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (695548, 'Чужой: Завет', 2017, '["фантастика","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/695548.jpg', 'На неизвестной планете колонисты встречают ксеноморфа и мрачного андроида. Продолжение «Прометея» Ридли Скотта', 'Во время обследования удаленной планеты, расположенной на другой стороне галактики, экипаж колониального корабля «Завет» обнаруживает, что то, что они изначально приняли за неизведанный рай, на самом деле - тёмный и опасный мир. Его единственный житель - синтетический андроид Дэвид, оставшийся в живых после обреченной экспедиционной миссии «Прометей».', 'tt2316204', 122, 6.1, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '695548', id FROM film WHERE kinopoisk_id = 695548
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1041617, 'Все деньги мира', 2017, '["триллер","драма","криминал","детектив","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1041617.jpg', 'Похищен внук богатейшего человека в мире, но тот не хочет платить выкуп. Криминальная драма Ридли Скотта', 'История одного из самых громких скандалов XX века. В Риме преступники в масках похищают внука Жана Пола Гетти — богатейшего человека мира, известного своей маниакальной скупостью. Ко всеобщему шоку Гетти отказывается платить выкуп, несмотря на все мольбы Гэйл, матери ребенка, которой никакие богатства не заменят сына. Время истекает, требования похитителей становятся жёстче, и единственной надеждой на спасение подростка становится Флетчер Чейс — сотрудник службы безопасности самого Гетти.', 'tt5294550', 132, 7, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '1041617', id FROM film WHERE kinopoisk_id = 1041617
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (841700, 'Марсианин', 2015, '["триллер","драма","фантастика","приключения","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/841700.jpg', 'Инженер-биолог пытается выжить на Марсе, ожидая помощи с Земли. Научно-фантастический блокбастер Ридли Скотта', 'Марсианская миссия «Арес-3» в процессе работы вынуждена экстренно покинуть планету из-за быстро надвигающейся песчаной бури. В попытке добраться до корабля во время бури инженер и биолог Марк Уотни получает повреждение скафандра обломками антенны и команда теряет его из виду. Посчитав его погибшим, экипаж улетает с Марса. Очнувшись, Уотни обнаруживает, что связь с Землёй отсутствует, но при этом полностью функционирует жилой модуль. Он начинает искать способы продержаться на имеющихся запасах еды, витаминов, воды и воздуха ещё 4 года до прилёта следующей миссии «Арес-4».', 'tt3659388', 144, 7.8, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '841700', id FROM film WHERE kinopoisk_id = 841700
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (484611, 'Исход: Цари и боги', 2014, '["драма","приключения","боевик","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/484611.jpg', 'Моисей, выросший в семье фараона, узнает тайну своего происхождения. Зрелищный библейский пеплум Ридли Скотта', 'Ветхозаветная история о великом пророке Моисее и освобождении еврейского народа из египетского плена. Моисей появился на свет в те времена, когда фараон приказал убивать всех новорожденных мальчиков еврейского происхождения. Чтобы спасти его, мать положила малыша в корзину из тростника и отправила вниз по Нилу.

Ребенка нашла дочь фараона, которая усыновила его и растила рядом с Рамсесом - будущим фараоном. Много лет спустя, став мужчиной, Моисей бежит из Египта, а затем возвращается туда по велению Господа, чтобы избавить свой народ от оков рабства...', 'tt1528100', 150, 6.6, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '484611', id FROM film WHERE kinopoisk_id = 484611
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (662834, 'Советник', 2013, '["триллер","драма","криминал","детектив","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/662834.jpg', 'Адвокат помогает перевезти партию кокаина, не подозревая о последствиях. Триллер по сценарию Кормака Маккарти', 'Успешный адвокат, стоящий практически на вершине успеха и на пороге собственной свадьбы, из любопытства и, конечно, ради денег соглашается на предложение своего давнего знакомого, имеющего тесные связи с преступным миром, перевезти из Мексики в США партию кокаина стоимостью 20 млн. долл.', 'tt2193215', 117, 5.6, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '662834', id FROM film WHERE kinopoisk_id = 662834
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (727736, 'Ватикан', 2013, '["триллер","драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, 'Фильм противится происходящим в настоящее время политическим махинациям внутри католической церкви. События развиваются на фоне драмы из реальной жизни, случившейся недавно в стенах Ватикана, когда папа Бенедикт XVI неожиданно отрекся от престола и был выбран новый папа Франциск.', 'tt2608220', NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '727736', id FROM film WHERE kinopoisk_id = 727736
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (467099, 'Прометей', 2012, '["фантастика","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/467099.jpg', 'Ученые ищут колыбель человечества, а находят древнее зло. Возвращение Ридли Скотта во франшизу о Чужих', 'В поисках сакрального знания группа ученых отправляется в самые темные и неизведанные чертоги вселенной. Именно там, в отдаленных мирах, находясь на пределе своих умственных и физических возможностей, им предстоит вступить в безжалостную схватку за будущее всего человечества.', 'tt1446714', 124, 7, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '467099', id FROM film WHERE kinopoisk_id = 467099
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (278177, 'Робин Гуд', 2010, '["драма","боевик","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/278177.jpg', 'Лучник выдает себя за умершего рыцаря, чтобы защищать родину от захватчиков.  Экшен-драма Ридли Скотта', 'История лучника армии Ричарда Львиное Сердце, который борется против нормандских захватчиков и становится легендарным героем, известным под именем Робин Гуд.', 'tt0955308', 140, 7.2, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '278177', id FROM film WHERE kinopoisk_id = 278177
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (281449, 'Совокупность лжи', 2008, '["триллер","драма","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/281449.jpg', 'Агент ЦРУ ищет террориста номер один под руководством опытного наставника. Шпионские страсти от Ридли Скотта', 'ЦРУ охотится на руководителя серии террористических атак. Роджер Феррис является агентом национальной разведки, он перемещается по всему свету, пытаясь предотвратить любые нежелательные события. Око в небе, спутник, наблюдает за ним. На другом конце этой связи ветеран ЦРУ Эд Хоффман, который отслеживает события издалека.

Чем ближе подбирается Феррис к своей цели, тем  явственнее понимает, что доверие – это одновременно и опасная штука, и то единственное, что позволит ему остаться в живых.', 'tt0758774', 128, 7.2, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '281449', id FROM film WHERE kinopoisk_id = 281449
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (252156, 'Гангстер', 2007, '["драма","криминал","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/252156.jpg', 'Честный коп охотится за наркобароном в Нью-Йорке 1970-х. Рассел Кроу в криминальной саге по реальным событиям', 'После смерти хозяина, Фрэнк Лукас, тихий водитель гарлемского преступного авторитета, решает создать собственную криминальную империю. Его специальность — героин, который он ввозит напрямую из Юго-Восточной Азии. Лукас считает себя бизнесменом и конкурирует с другими группировками по всем правилам рыночной экономики, предлагая более качественный продукт по более низкой цене. Зарабатывая миллион долларов в день и придерживаясь однажды установленных для себя правил игры, он становится идолом для всего Гарлема, но по следам Фрэнка уже идёт Ричи Робертс — редкий для Нью-Йорка образец честного полицейского, ненавидимого коллегами.', 'tt0765429', 157, 8, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '252156', id FROM film WHERE kinopoisk_id = 252156
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (77596, 'Хороший год', 2006, '["драма","мелодрама","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/77596.jpg', 'Циник наследует винодельню в идиллическом Провансе. Рассел Кроу в сентиментальном ромкоме Ридли Скотта', 'Воротила Лондонской фондовой биржи, умный, удачливый менеджер и по совместительству большой зануда наследует винодельню в Провансе. По прибытии во Францию он обнаруживает, что, кроме него, есть ещё люди, претендующие на его законную собственность. Цепочка невероятных событий и открытий заставят его по-новому взглянуть на истинные ценности этого мира…', 'tt0401445', 117, 7.7, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '77596', id FROM film WHERE kinopoisk_id = 77596
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2602, 'Царство небесное', 2005, '["драма","боевик","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2602.jpg', 'Кузнец-бастард с отрядом рыцарей идет в Иерусалим. Драма Ридли Скотта о том, как становились крестоносцами', 'Франция, XII век. Молодой кузнец Бэлиан вынужден бежать со своей родины. Он присоединяется к отряду крестоносцев, во главе которого стоит его отец. В одной из битв тот получает тяжёлое ранение и перед смертью посвящает сына в рыцари.', 'tt0320661', 145, 7.7, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2602', id FROM film WHERE kinopoisk_id = 2602
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (81542, 'Невидимые дети', 2005, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/81542.jpg', NULL, 'Перед нами семь историй о семи детях, выживающих во взрослой жизни, снятые семью режиссерами. Вот африканский мальчик, мечтающий учиться в школе вместо того, чтобы воевать, а вот мальчик-цыган готовится выйти из детской тюрьмы, чтобы вскоре вернуться туда снова; теперь мы видим, как ВИЧ-позитивная девочка выживает с родителями, больными СПИДом, и терпит издевательства в школе.', 'tt0411098', 124, 7.8, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '81542', id FROM film WHERE kinopoisk_id = 81542
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1952, 'Великолепная афера', 2003, '["триллер","драма","криминал","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1952.jpg', NULL, 'Опытный мошенник Рой и его протеже Фрэнк занимаются мелким надувательством в сфере торговли. Но однажды Рой выясняет, что у него есть дочь Анжела. Узнав, чем зарабатывает отец, девушка настаивает, чтобы они с напарником и её обучили своим приемам торговли, и к удивлению обоих демонстрирует поразительный талант этому криминальному мастерству.', 'tt0325805', 116, 7.4, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '1952', id FROM film WHERE kinopoisk_id = 1952
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (612, 'Чёрный ястреб', 2001, '["драма","боевик","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/612.jpg', 'Спецназ должен захватить мятежного сомалийского главаря. Безжалостная драма Ридли Скотта по реальным событиям', 'Сомали, 1993 год. Страна вымирает от голода, число жертв превысило триста тысяч человек. Миротворческие силы ООН пытаются восстановить порядок и организовать поставки продовольствия. В помощь им Вашингтон выслал полтысячи человек из элитных подразделений американской армии.', 'tt0265086', 144, 7.8, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '612', id FROM film WHERE kinopoisk_id = 612
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (686, 'Ганнибал', 2001, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/686.jpg', 'Агент Кларисса Старлинг идет по следу доктора Лектера, но не одна. Сиквел триллера с Энтони Хопкинсом', 'После десяти лет молчания Ганнибал Лектер пишет письмо агенту ФБР Клариссе Старлинг, предлагая ей возобновить их прервавшуюся интеллектуальную дуэль. С помощью миллионера Мейсона Верджера, ставшего очередной жертвой безумного доктора и мечтающего теперь скормить Лектера стае прожорливых кабанов, Кларисса выходит на след неуловимого маньяка и вскоре узнаёт, что за ним уже охотится инспектор флорентийской полиции Ринальдо Пацци.', 'tt0212985', 131, 7.8, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '686', id FROM film WHERE kinopoisk_id = 686
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (474, 'Гладиатор', 2000, '["драма","боевик","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/474.jpg', 'Отважный генерал, ставший рабом, мстит империи. Культовая историческая драма Ридли Скотта с пятью «Оскарами»', 'Римская империя. Бесстрашного и благородного генерала Максимуса боготворят солдаты, а старый император Марк Аврелий безгранично доверяет ему и относится как к сыну. Однако опытный воин, готовый сразиться с любым противником в честном бою, оказывается бессильным перед коварными придворными интригами. Коммод, сын Марка Аврелия, убивает отца, который планировал сделать преемником не его, а Максимуса, и захватывает власть. Решив избавиться от опасного соперника, который к тому же отказывается присягнуть ему на верность, Коммод отдаёт приказ убить Максимуса и всю его семью. Чудом выжив, но не сумев спасти близких, Максимус попадает в плен к работорговцу, который продаёт его организатору гладиаторских боёв Проксимо. Так легендарный полководец становится гладиатором. Но вскоре ему представится шанс встретиться со своим смертельным врагом лицом к лицу.', 'tt0172495', 155, 8.6, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '474', id FROM film WHERE kinopoisk_id = 474
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2609, 'Солдат Джейн', 1997, '["драма","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2609.jpg', 'Джейн доказывает, что способна служить в армии наравне с мужчинами. Неузнаваемая Деми Мур в драме Ридли Скотта', 'С подачи сенатора Лиллиан ДеХейвен, которая обеспокоена малым количеством женщин в вооружённых силах, лейтенант Джордан О`Нилл становится первой женщиной, направленной для прохождения элитной программы подготовки бойцов спецподразделения ВМС. Сюда отбираются лучшие из лучших, а отсев составляет 60%. Однако О`Нилл решительно настроена дойти до конца, преодолевая боль и тяжелейшие физические нагрузки.', 'tt0119173', 125, 7.3, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2609', id FROM film WHERE kinopoisk_id = 2609
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2610, 'Белый шквал', 1995, '["драма","приключения"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2610.jpg', 'Капитан с группой студентов попадают в страшный шторм. Приключенческая драма Ридли Скотта по реальным событиям', 'На грани между Жизнью и Смертью рождается мужской характер. Осенью 1960 года парусная бригантина «Альбатрос» под руководством капитана Кристофера Шелдона ушла в кругосветное плавание. Оно могло бы стать чуть ли не круизом, если бы проходило при тихой погоде.

Но мальчишки, заканчивавшие на борту «Альбатроса» обучение в Океанской академии, знали, сколь обманчивым любит прикидываться океан. Они знали, что в шторм океан перестает быть безбрежным: многометровые волны окружают небольшой кораблик в жажде раздавить его, и куда ни бросишь взгляд - всюду только стена, громадная стена воды.

Они знали, что в шторм океан перестает быть прозрачным: мутная грязь так и норовит заткнуть твой рот навсегда, чтобы ты нашел свой покой где-нибудь на дне этого страшного зверя. Они знали, что в шторм океан перестает быть тихим: за его ревом не слышен даже собственный вопль, вырывающийся из груди с последним предсмертным хрипом...

Не всем членам экипажа «Альбатроса» суждено было остаться в живых...', NULL, 129, 7.4, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2610', id FROM film WHERE kinopoisk_id = 2610
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2613, '1492: Завоевание рая', 1992, '["драма","приключения","биография","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2613.jpg', NULL, 'Великая мечта, ставшая реальностью всемирной истории. Генуэзский мореплаватель Христофор Колумб всю жизнь мечтал открыть новые пути в Индию. Много лет все только смеялись над его «безумными» проектами проложить морской маршрут на Восток через Запад. И все же Колумб смог убедить испанскую королеву Изабеллу профинансировать его экспедицию в далекие страны, богатые золотом и пряностями. Снарядив три небольшие каравеллы, Колумб отправился навстречу неизведанному... В этих великих путешествиях проявилось все величие и страстность эпохи, когда творилась История. Отвага и ослепление, триумф и отчаяние, высокомерие Старого и невинность Нового света, «завоевание рая», начало новой эры...', 'tt0103594', 154, 7.2, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2613', id FROM film WHERE kinopoisk_id = 2613
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2614, 'Тельма и Луиза', 1991, '["драма","криминал","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2614.jpg', 'Сбежавшие от унылой жизни подруги становятся преступницами. Феминистский роуд-муви Ридли Скотта с «Оскаром»', 'Каждое утро Луизе приходится ходить в один и тот же ресторан быстрого обслуживания - она работает там официанткой. У неё есть «бойфрэнд» - музыкант, который, гастролируя по придорожным забегаловкам, частенько забывает о своей возлюбленной. Энергичная и в прошлом жизнерадостная Тельма, выйдя замуж за Дэррила, обнаружила, что место женщины - на кухне с кастрюлями, а мужчины – в кресле перед телевизором.

Само собой такая жизнь не устраивает женщин, и в один прекрасный день чаша их терпения переполняется. Они решают уехать подальше из «осточертевшего» городка и от своих ненавистных мужчин. К сожалению, по дороге им приходится совершить ряд преступлений, в том числе и убийство. Их объявляют в розыск по всей Америке, и подружкам остаётся только одно - любыми способами успеть добраться до Мексики.', 'tt0103074', 130, 7.7, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2614', id FROM film WHERE kinopoisk_id = 2614
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2616, 'Чёрный дождь', 1989, '["триллер","драма","криминал","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2616.jpg', NULL, 'В руки двух нью-йоркских полицейских попадает безжалостный убийца, член якудза. Партнеры эскортируют преступника в Осаку, где его ждет суд, но на японской земле злодею удаётся скрыться. Копы вместе с японским детективом бросаются на его поиски и оказываются в эпицентре кровавой войны бандитских кланов.', 'tt0096933', 125, 6.9, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2616', id FROM film WHERE kinopoisk_id = 2616
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2615, 'Тот, кто меня бережет', 1987, '["триллер","драма","криминал","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2615.jpg', NULL, 'Полицейский Майк Киган получает задание охранять богатую даму из высшего общества Клэр Грегори, после того как она оказалась свидетелем зверского убийства, и теперь убийца охотится за нею. Киган счастливо женат, его только что повысили до детектива, а тут на него свалилась соблазнительная и притягательная Клэр - он должен быть с ней днем и ночью...', 'tt0094008', 106, 6.6, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2615', id FROM film WHERE kinopoisk_id = 2615
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2617, 'Легенда', 1985, '["мелодрама","приключения","фэнтези"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2617.jpg', NULL, 'Злые чары окутали волшебный лес — Повелитель тьмы истребляет единорогов, чтобы повергнуть мир в хаос вечной ночи. Его гоблины всюду творят черные дела, вселяя ужас в невинных обитателей сказочной страны, и теперь только мужественный лесной странник Джек и его отважные друзья смогут избавить мир от жестокого властелина подземного царства мрака, где томится возлюбленная Джека, прекрасная принцесса Лили.', 'tt0089469', 94, 6.8, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2617', id FROM film WHERE kinopoisk_id = 2617
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (403, 'Бегущий по лезвию', 1982, '["драма","детектив","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/403.jpg', 'Детектив Декард преследует сбежавших андроидов. Культовый киберпанк Ридли Скотта о человеке и человечности', 'Ноябрь 2019 года. Бывший охотник на андроидов Рик Декард восстановлен в полиции Лос-Анджелеса для поиска возглавляемой Роем Батти группы репликантов, совершившей побег из космической колонии на Землю. В полиции считают, что андроиды пытаются встретиться с Эндолом Тайреллом — руководителем корпорации, которая разрабатывает кибернетический интеллект. Декард получает задание выяснить мотивы репликантов и уничтожить их.', 'tt0083658', 117, 7.8, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '403', id FROM film WHERE kinopoisk_id = 403
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (386, 'Чужой', 1979, '["триллер","фантастика","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/386.jpg', 'Группа космонавтов высаживается на неизвестной планете и знакомится с ксеноморфом. Шедевр Ридли Скотта', 'В далеком будущем возвращающийся на Землю грузовой космический корабль перехватывает исходящий с неизвестной планеты сигнал. Экипаж, в соответствии с основными инструкциями, обязан найти и исследовать источник сигнала. Оказавшись на планете, астронавты повсюду обнаруживают предметы, по виду напоминающие гигантские коконы.', 'tt0078748', 116, 8.1, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '386', id FROM film WHERE kinopoisk_id = 386
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2618, 'Дуэлянты', 1977, '["драма","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2618.jpg', NULL, 'История о противостоянии двух офицеров французской кавалерии, которое возникло по нелепой случайности и длилось многие годы.', 'tt0075968', 100, 7.6, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '2618', id FROM film WHERE kinopoisk_id = 2618
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (432729, 'Добряк', NULL, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '432729', id FROM film WHERE kinopoisk_id = 432729
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (471665, 'Queen & Country', NULL, '["триллер","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '471665', id FROM film WHERE kinopoisk_id = 471665
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (577224, 'Цвет освещения', NULL, '["драма","вестерн"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '577224', id FROM film WHERE kinopoisk_id = 577224
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (893109, 'Это то, что я делаю: Любовь и война в жизни фотографа', NULL, '["драма","биография","военный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, 'История военного фотографа Линси Аддарио, которая была одной из четверых журналистов, захваченных в плен ливийской армией в 2011 году.', NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '893109', id FROM film WHERE kinopoisk_id = 893109
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1043874, 'Battle of Britain', NULL, '["драма","боевик","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '1043874', id FROM film WHERE kinopoisk_id = 1043874
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4816564, 'Дороги к свободе', NULL, '["военный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '4816564', id FROM film WHERE kinopoisk_id = 4816564
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4858987, 'You Should Be Dancing', NULL, '["драма","биография","музыка"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
SELECT 'kinopoisk', '4858987', id FROM film WHERE kinopoisk_id = 4858987
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (5453107, 'Wraiths of the Broken Land', NULL, '["драма","вестерн"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10015, 'Ридли Скотт', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10015.jpg')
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
VALUES ('director-martin-scorsese', 'director', 'Мартин Скорсезе', 'Нью-Йорк у него как родственник: громкий, любимый и то и дело не по закону.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg', 10988, TRUE)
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
VALUES (1077781, 'Убийцы цветочной луны', 2023, '["драма","криминал","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1077781.jpg', 'В индейской резервации разворачивается борьба за нефть. Грандиозная сага Мартина Скорсезе с Леонардо ДиКаприо', 'Вскоре после Первой мировой Эрнест Беркхарт, отслуживший во Франции поваром, приезжает в Оклахому, где находится крупная резервация индейцев племени осейдж, внезапно разбогатевших из-за обнаруженной на их земле нефти. Там живёт его дядя Уильям Хейл по прозвищу Король — друг индейцев и большой человек. Король убеждает Эрнеста посвататься к Молли Кайл, молодой женщине из зажиточной индейской семьи. Идея состоит в том, чтобы земельные права этой семьи со временем перешли к Беркхарту (читай к Хейлу), а для этого всего лишь должны умереть мама Молли, её сёстры и она сама.', 'tt5537002', 206, 7.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '1077781', id FROM film WHERE kinopoisk_id = 1077781
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1381246, 'Theodore Roosevelt', 2022, '["биография","история","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1381246.jpg', NULL, 'Историческая драма о жизни о жизни 26-го президента США и лауреата Нобелевской премии мира за 1906 год.', 'tt12330446', NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '1381246', id FROM film WHERE kinopoisk_id = 1381246
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1395023, 'Кризис личности: Только одна ночь', 2022, '["биография","музыка","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1395023.jpg', NULL, 'Выступление фронтмена американской рок-группы New York Dolls Дэвида Йохансена в нью-йоркском кафе Carlyle в январе 2020 года.', 'tt12667838', 120, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '1395023', id FROM film WHERE kinopoisk_id = 1395023
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4294789, 'Представьте, что вы в городе', 2021, '["биография","комедия","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4294789.jpg', NULL, 'Хотите насладиться улицами Нью-Йорка и чудесными рассуждениями ироничной Фран Лебовиц? С писательницей, юмористкой и великолепной рассказчицей беседует Мартин Скорсезе.', 'tt13660958', NULL, 7.9, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '4294789', id FROM film WHERE kinopoisk_id = 4294789
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (462305, 'Ирландец', 2019, '["драма","криминал","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462305.jpg', NULL, 'В доме престарелых сильно пожилой мужчина по имени Фрэнк Ширан вспоминает свою жизнь. В 1950-е он работал простым водителем грузовика, совсем не хотел быть гангстером и думал, что маляры — это те, кто красят дома, когда случайно познакомился с криминальным авторитетом Расселом Буфалино. Тот взял парня под своё крыло, начал давать ему небольшие поручения, и вот уже Фрэнк по прозвищу Ирландец сам работает «маляром», мафиозным киллером. Вскоре Рассел сводит его с известным профсоюзным лидером Джимми Хоффой.', 'tt1302006', 209, 7.4, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '462305', id FROM film WHERE kinopoisk_id = 462305
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1269607, 'Rolling Thunder Revue: История Боба Дилана глазами Мартина Скорсезе', 2019, '["биография","история","музыка","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1269607.jpg', NULL, 'О событиях произошедших в 1975 году, когда знаменитый певец Боб Дилан был в туре.', 'tt9577852', 142, 7.3, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '1269607', id FROM film WHERE kinopoisk_id = 1269607
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (260898, 'Молчание', 2016, '["драма","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/260898.jpg', 'Португальские священники едут в Японию на поиски своего учителя. Глубокая гипнотическая драма о кризисе веры', 'В XVII веке два священника-иезуита подвергаются насилию и преследованиям во время странствия по Японии, куда они приехали с целью найти своего наставника и распространять Евангелие.', 'tt0490215', 161, 7.2, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '260898', id FROM film WHERE kinopoisk_id = 260898
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (842195, 'The New York Review of Books: Спор длиною в полвека', 2014, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/842195.jpg', NULL, NULL, 'tt3510820', 97, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '842195', id FROM film WHERE kinopoisk_id = 842195
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (462682, 'Волк с Уолл-стрит', 2013, '["драма","криминал","биография","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462682.jpg', 'Восхождение циника-гедониста на бизнес-олимп 1980-х. Блистательный тандем Леонардо ДиКаприо и Мартина Скорсезе', '1987 год. Джордан Белфорт становится брокером в успешном инвестиционном банке. Вскоре банк закрывается после внезапного обвала индекса Доу-Джонса. По совету жены Терезы Джордан устраивается в небольшое заведение, занимающееся мелкими акциями. Его настойчивый стиль общения с клиентами и врождённая харизма быстро даёт свои плоды. Он знакомится с соседом по дому Донни, торговцем, который сразу находит общий язык с Джорданом и решает открыть с ним собственную фирму. В качестве сотрудников они нанимают нескольких друзей Белфорта, его отца Макса и называют компанию «Стрэттон Оукмонт». В свободное от работы время Джордан прожигает жизнь: лавирует от одной вечеринки к другой, вступает в сексуальные отношения с проститутками, употребляет множество наркотических препаратов, в том числе кокаин и кваалюд. Однажды наступает момент, когда быстрым обогащением Белфорта начинает интересоваться агент ФБР...', 'tt0993846', 180, 8.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '462682', id FROM film WHERE kinopoisk_id = 462682
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (409389, 'Джордж Харрисон: Жизнь в материальном мире', 2011, '["биография","музыка","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/409389.jpg', NULL, 'Нарезка архивных материалов и интервью родных, близких, друзей и коллег Джорджа Харрисона. Фильм рассказывает историю его жизни и повествует о том, как духовные поиски стали важной ее частью.', 'tt1113829', 208, 7.9, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '409389', id FROM film WHERE kinopoisk_id = 409389
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (462247, 'Хранитель времени', 2011, '["драма","детектив","приключения","семейный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462247.jpg', 'Хьюго разгадывает тайну отца-изобретателя. Технологичная сказка Мартина Скорсезе с 11 номинациями на «Оскар»', 'После того, как ловкому и изобретательному Хьюго удается раскрыть секрет таинственного механизма, оставленного его погибшим отцом, он отправляется в путешествие, которое изменит тех, кто его окружает, и приведет в безопасное и прекрасное место, которое он назовет своим домом.', 'tt0970179', 126, 6.9, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '462247', id FROM film WHERE kinopoisk_id = 462247
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (462709, 'Письмо к Элиа', 2010, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/462709.jpg', NULL, 'Сотканный из отрывков, кадров, чтений из автобиографии Казана, поздних его интервью и комментариев Скорсезе, «Письма к Элиа» приближают нас к пониманию, как рождается искусство, - смятение, воодушевление, преодоление, и как творческий акт превращается в профессиональный режиссерский опыт.', 'tt0808245', 60, 7.2, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '462709', id FROM film WHERE kinopoisk_id = 462709
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (581029, 'Фран Лебовитц. Ораторское искусство', 2010, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/581029.jpg', 'Портрет ироничной писательницы и важной фигуры нью-йоркской тусовки. Док, снятый ее другом Мартином Скорсезе', 'Документальный фильм от Мартина Скорсезе о писательнице и публичной фигуре Фран Лебовитц, которая хорошо известна своими язвительными и колкими выступлениями на тему общественной жизни в современной Америке. Некоторые журналисты и критики даже называли ее Дороти Паркер нашего времени.', 'tt1734477', 84, 7.2, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '581029', id FROM film WHERE kinopoisk_id = 581029
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (397667, 'Остров проклятых', 2009, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/397667.jpg', 'Двое приставов расследуют побег пациентки из мрачной психбольницы. Параноидальный триллер с Леонардо ДиКаприо', 'Два американских судебных пристава отправляются на один из островов в штате Массачусетс, чтобы расследовать исчезновение пациентки клиники для умалишенных преступников. При проведении расследования им придется столкнуться с паутиной лжи, обрушившимся ураганом и смертельным бунтом обитателей клиники.', NULL, 138, 8.6, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '397667', id FROM film WHERE kinopoisk_id = 397667
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (272028, 'The Rolling Stones: Да будет свет', 2008, '["биография","музыка","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/272028.jpg', 'Фильм-концерт, снятый в легендарном туре A Bigger Bang. Драйвовый док Мартина Скорсезе о его любимой группе', 'Документальный фильм Мартина Скорсезе, посвященный творчеству рок-группы Rolling Stones.', 'tt0893382', 122, 7.6, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '272028', id FROM film WHERE kinopoisk_id = 272028
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (81314, 'Отступники', 2006, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/81314.jpg', NULL, 'Два лучших выпускника полицейской академии оказались по разные стороны баррикады: один из них — агент мафии в рядах правоохранительных органов, другой — «крот», внедрённый в мафию. Каждый считает своим долгом обнаружить и уничтожить противника.', 'tt0407887', 151, 8.5, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '81314', id FROM film WHERE kinopoisk_id = 81314
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (153033, 'Нет пути назад: Боб Дилан', 2005, '["биография","музыка","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/153033.jpg', NULL, 'В фильме показаны пять лет из жизни Дилана – от его прибытия в Нью-Йорк в январе 1961-го до легендарной мотоциклетной аварии в июле 1966-го.', NULL, 208, 8, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '153033', id FROM film WHERE kinopoisk_id = 153033
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (6374, 'Авиатор', 2004, '["драма","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/6374.jpg', 'История миллиардера Говарда Хьюза, который был одержим небом. Леонардо ДиКаприо в байопике с пятью «Оскарами»', 'Получив от отца небольшую фабрику, Говард Хьюз превратил ее в гигантское, фантастически прибыльное предприятие. Став владельцем огромной кинокомпании, он снял самый дорогой для своего времени фильм и покорил сердца прелестнейших голливудских актрис.

Ему принадлежали самые престижные казино Лас-Вегаса и он установил рекорд скоростных полетов, приобрел вторую по величине коммерческую авиакомпанию…

Деньги жгут сердце Хьюза, они не дают ему  покоя, а  душа его рвется ввысь. Только там, на высоте нескольких тысяч метров он счастлив по-настоящему. Только там, где все решает лишь мастерство пилота и Бог, ничто не ценится так дорого, как верность и честь.', 'tt0338751', 163, 7.6, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '6374', id FROM film WHERE kinopoisk_id = 6374
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (392923, 'Блюз', 2003, '["музыка","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/392923.jpg', NULL, 'Участники проекта не просто интересуются блюзом, этой музыке принадлежат их сердца. Вместе и по отдельности они размышляют о природе и сущности блюза, о его трансатлантической одиссее — из Западной Африки в Северную Америку и далее в Европу.', 'tt0287198', NULL, 7.9, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '392923', id FROM film WHERE kinopoisk_id = 392923
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (678, 'Банды Нью-Йорка', 2002, '["драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/678.jpg', 'Иммигранты-ирландцы бьются с американцами за место под солнцем. Леонардо ДиКаприо против Дэниела Дэй-Льюиса', 'Нью-Йорк, 1846 год. В диких трущобах города американской мечты действует только один закон — закон силы. Здесь идет в ход любое оружие, никто не считает потерь и не оплакивает погибших. В одной из жестоких стычек от рук вожака коренных американцев, Мясника Билла, погибает предводитель банды ирландцев Вэллон.
Его сын Амстердам надолго попадает в исправительную школу, затаив ненависть на Мясника, ставшего хозяином окрестных кварталов. Спустя годы не узнанный никем Амстердам возвратится на родные улицы с единственной целью — отомстить убийце отца.', 'tt0217505', 167, 7.7, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '678', id FROM film WHERE kinopoisk_id = 678
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4044, 'Воскрешая мертвецов', 1999, '["триллер","драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4044.jpg', NULL, 'Воет сирена. Вспышки слепят глаза. По ночному Нью-Йорку навстречу смерти мчится «Скорая помощь». Фрэнк Пирс - парамедик, работающий в ночную смену. Фрэнка постоянно преследуют видения - призраки людей, которых он так и не сумел спасти. Его жизнь превращается в ад, он - на грани срыва, и все же продолжает борьбу со смертью.', 'tt0163988', 121, 7.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '4044', id FROM film WHERE kinopoisk_id = 4044
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (11076, 'Мое путешествие по Италии', 1999, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/11076.jpg', NULL, 'Обзор творчества величайших итальянских режиссеров и рассказ о том, как фильмы выдающихся соотечественников повлияли на творчество самого Скорсезе. В этом масштабном документальном проекте подробно представлены основные вехи развития итальянского кино: от неореализма послевоенной Италии к новой драме периода экономического бума, а позднее – к сюрреалистской фантазии.', 'tt0173772', 246, 7.8, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '11076', id FROM film WHERE kinopoisk_id = 11076
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (11077, 'Кундун', 1997, '["драма","биография","военный","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/11077.jpg', NULL, 'Повествование о жизни и трагической судьбе четырнадцатого Далай-Ламы, одного из величайших религиозных деятелей нашей эпохи и духовного наставника буддистов всего мира. Хроника его детства и юности, наполненной тревогами за будущее древней нации, решительными попытками отстоять право Тибета на политическую и религиозную независимость.', 'tt0119485', 134, 7.3, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '11077', id FROM film WHERE kinopoisk_id = 11077
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (2494, 'Казино', 1995, '["драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/2494.jpg', 'Друзья детства с криминальным опытом становятся во главе казино. Блестящий дуэт Роберта Де Ниро и Джо Пеши', 'Никто не может сравниться с Сэмом Ротстином. Никто не умеет зарабатывать деньги, как он. Никто не умеет работать так самоотверженно и аккуратно, как трудяга Сэм. За свои неоспоримые достоинства Ротстин получил кличку Ас. И именно поэтому боссы мафии решили поручить Асу заправлять огромным шикарным казино в Лас-Вегасе. А чтобы Сэму никто не мешал работать, мафиози отправили вслед за Асом друга детства Ротстина - Никки Санторо, отпетого бандита и безжалостного головореза.', 'tt0112641', 171, 8.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '2494', id FROM film WHERE kinopoisk_id = 2494
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (251584, 'История американского кино от Мартина Скорсезе', 1995, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/251584.jpg', NULL, 'Этот фильм является настоящей энциклопедией, из которой можно узнать и, главное, своими глазами увидеть: как родилось американское кино; в чем специфика голливудской системы студий; каковы отличия между гигантами Paramount, Fox и другими; кто снимал лучшие вестерны, мюзиклы, гангстерские фильмы; чего можно добиться широким экраном; к каким ухищрениям прибегали кино-иллюзионисты прошлого; как звуком, цветом, монтажом передать страх, опасность, эйфорию, страсть…', NULL, 225, 8, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '251584', id FROM film WHERE kinopoisk_id = 251584
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (11078, 'Эпоха невинности', 1993, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/11078.jpg', NULL, 'Романтическая история показывает великолепие и лицемерие высшего света конца 70-х годов 19-го века. Ньюлэнд Арчер - преуспевающий адвокат, в глубине души желающий настоящей страсти в своем обыденном существовании. Помолвка с милой и благовоспитанной Мэй Уэлланд обещает ему благодушную и спокойную жизнь.

Но когда кузина Мэй возвращается в Нью-Йорк после публичного скандала, Ньюлэнд попадает в сети ее тайной власти и невыразимой красоты. Теперь он вынужден сделать выбор между миром, который он знает, и миром, о котором он мог только мечтать.', 'tt0106226', 139, 6.9, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '11078', id FROM film WHERE kinopoisk_id = 11078
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7101, 'Мыс страха', 1991, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/7101.jpg', 'Вышедший из тюрьмы Макс мстит своему адвокату. Триллер Мартина Скорсезе с завораживающей игрой Роберта Де Ниро', 'Матерый уголовник Макс Кейди выходит из тюрьмы, отсидев длительный срок за изнасилование. Его сердце переполнено злобой и ненавистью. Тогда, четырнадцать лет назад, его адвокатом на суде был Сэм Боуден. У него в руках была важная информация, которая, возможно, могла оправдать Макса.

Но Сэм скрыл ее, и его клиент получил суровый приговор. Макс ничего не забыл, все эти годы он вынашивал план мести. И теперь намерен отыскать Боудена и преподать хороший урок ему, его жене и 15-летней дочери.', 'tt0101540', 128, 7.2, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '7101', id FROM film WHERE kinopoisk_id = 7101
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (350, 'Славные парни', 1990, '["драма","криминал","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/350.jpg', 'Путь к власти легендарного мафиози Генри Хилла. Гангстерская классика Мартина Скорсезе с Робертом Де Ниро', 'История о Генри Хилле — начинающем гангстере, занимающемся грабежами вместе с подельниками Джими Конвеем и Томми Де Вито, которые с легкостью убивают любого, кто встаёт у них на пути.', 'tt0099685', 140, 8.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '350', id FROM film WHERE kinopoisk_id = 350
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7268, 'Нью-йоркские истории', 1989, '["драма","мелодрама","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/7268.jpg', 'Богатое детство, конфликты с матерью и поиск музы. Антология, снятая тремя знаковыми американскими режиссерами', 'Лайонел Доби - преуспевающий художник. А Полетт - его преданная ученица. Неудивительно, что между ними возникает роман. Впрочем, любовь зла: герой души не чает в своей протеже, однако это не касается ее дилетантских работ. Перед  художником возникает жестокая дилемма: должен ли он честно критиковать ее мазню, или врать, что это шедевры?', 'tt0097965', 124, 6.8, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '7268', id FROM film WHERE kinopoisk_id = 7268
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4396, 'Последнее искушение Христа', 1988, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4396.jpg', NULL, 'Иисус Христос — плотник из Иудеи. Он зарабатывает на жизнь тем, что рубит кресты, на которых представители римской власти распинают преступников. Иисуса посещают голоса и видения — он догадывается, что избран, но не может понять, в чём его предназначение и кем он избран: Богом или дьяволом. Иуда, друг Иисуса, страстно осуждает его за сотрудничество с властями и даже избивает Иисуса.

Пытаясь понять и постичь себя, Иисус уходит странствовать вместе с Иудой. Ему предстоит пройти трудный путь Мессии.', 'tt0095497', 164, 7.4, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '4396', id FROM film WHERE kinopoisk_id = 4396
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4331, 'Цвет денег', 1986, '["драма","спорт"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4331.jpg', 'Мэтр бильярда берет шефство над молодым и перспективным игроком. Драма Мартина Скорсезе про азарт и принципы', 'Известный мастер пула Эдди Фелсон по кличке «Быстрый» давно уже не играет, а занят спокойным и доходным бизнесом по перепродаже спиртного. Как-то раз в баре он встречает молодого талантливого игрока Винсента и берёт над ним шефство. Эдди решил вспомнить молодость и научить юнца искусству зарабатывать большие деньги за столом с зелёным сукном.', 'tt0090863', 119, 7.3, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '4331', id FROM film WHERE kinopoisk_id = 4331
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (9580, 'После работы', 1985, '["триллер","драма","криминал","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/9580.jpg', NULL, 'Заурядный редактор переживает худшую ночь в своей жизни после того, как знакомится с девушкой в кофейне и соглашается навестить её в Сохо.', 'tt0088680', 97, 7.5, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '9580', id FROM film WHERE kinopoisk_id = 9580
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (6412, 'Король комедии', 1982, '["триллер","драма","криминал","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/6412.jpg', NULL, 'Неутомимый неудачник Руперт Папкин уверен, что он призван быть гениальным юмористом. Вопреки полному отсутствию таланта он точно знает - его ждет немеркнущая слава блистательного шоумена. Нужно лишь один разок выступить перед зрителями - и он станет звездой. Решив начать карьеру с самого верха, Руперт осаждает популярнейшего ведущего «Вечернего шоу» Джерри Лэнгфорда, чтобы тот позволил ему выступить в своей передаче. Но легендарный комик не желает иметь ничего общего с этим самоуверенным бездарем.

Получая отказ за отказом, Руперт, в конце концов, решается на отчаянный шаг, не сомневаясь, что теперь-то весь мир о нём узнает.', 'tt0085794', 109, 7.6, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '6412', id FROM film WHERE kinopoisk_id = 6412
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (374, 'Бешеный бык', 1980, '["драма","биография","спорт"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/374.jpg', NULL, 'Джейк ЛаМотта, получивший прозвище Бронксский Бык, - боксер. И все его психологические и сексуальные комплексы яростно извергаются на боксерском ринге. Под горячую руку ему попадается родной брат, ставший жертвой навязчивой паранойи и ревности Джейка, а также пятнадцатилетняя девочка, которой суждено было стать самой главной наградой Джейка... и преследующим его наваждением.', 'tt0081398', 129, 7.8, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '374', id FROM film WHERE kinopoisk_id = 374
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (9296, 'Последний вальс', 1978, '["биография","музыка","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/9296.jpg', NULL, 'История группы The Band, а также сценические выступления Мадди Уотерса, Стэппл Сингерз, Доктора Джона, Пола Баттерфилда, Боба Дилана, Джони Митчел, Вана Моррисона, Эрика Клэптона, Нила Даймонда, Рона Вуда, Ринго Стара и других.', 'tt0077838', 117, 7.3, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '9296', id FROM film WHERE kinopoisk_id = 9296
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (11080, 'Американский парень', 1978, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/11080.jpg', NULL, 'Мартин Скорсезе ведёт беседу со своим другом Стивеном Принцем. Принц делится воспоминаниями о своём детстве, родственниках, наркотиках и насилии.', 'tt0077157', 55, 6.5, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '11080', id FROM film WHERE kinopoisk_id = 11080
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7473, 'Нью-Йорк, Нью-Йорк', 1977, '["драма","музыка","мюзикл"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/7473.jpg', NULL, 'Нью-Йорк, 1945 год. На концерте джаз-оркестра в ночном клубе вернувшийся с фронта Джимми настойчиво, но безуспешно пытается познакомиться с девушкой по имени Франсина. На следующее утро они снова сталкиваются в холле гостиницы, где она разыскивает подругу, а он добивается очередной отсрочки платежа за проживание. В отсрочке отказано, Джимми спасается бегством, увлекая за собой в такси Франсину. В разговоре выясняется, что он — неплохой саксофонист. Практически против своей воли она попадает на очередное прослушивание Джимми...', 'tt0076451', 155, 7.2, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '7473', id FROM film WHERE kinopoisk_id = 7473
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (358, 'Таксист', 1976, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/358.jpg', 'Ветеран войны вязнет в пучине одиночества. Абсолютный шедевр Мартина Скорсезе с незабываемым Робертом Де Ниро', 'Тусклый свет слепых фонарей, скелеты фабричных труб, задыхающихся в собственном дыму. Вавилонские башни небоскребов, все это — ад Нового времени, Нью-Йорк.

Ветеран вьетнамской войны Трэвис Бикл ведет свое одинокое такси по ночным улицам бесконечного города, и перед ним разворачивается мрачная панорама человеческих грехов. Как ветхозаветный пророк, он надеется, что однажды небеса пошлют на землю спасительный дождь, который очистит Нью-Йорк от вековой грязи.

А когда умирает надежда, остается только ненависть. Огненный ливень обрушится на головы грешников. Таксист позаботится об этом.', 'tt0075314', 114, 7.7, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '358', id FROM film WHERE kinopoisk_id = 358
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7742, 'Алиса здесь больше не живет', 1974, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/7742.jpg', NULL, 'Алиса пытается выжить, оставшись после смерти мужа с маленьким сыном без средств к существованию. Они отправляются в другой город, но и там не везет: парень, добившийся ее расположения, оказался обыкновенным подонком.

Алиса снова в пути. В новом городе, где ей удалось устроиться официанткой, она находит мужчину, похожего на идеал, но проблемы с сынишкой: мальчишка с характером, и с ним не просто найти общий язык. Непросто складываются у Алисы и отношения с одной из официанток...', 'tt0071115', 112, 7.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '7742', id FROM film WHERE kinopoisk_id = 7742
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (3880, 'Злые улицы', 1973, '["триллер","драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/3880.jpg', NULL, 'Чарли, племянник мафиозного босса из нью-йоркского квартала под названием Маленькая Италия, хочет стать владельцем собственного ресторана. Для этого ему необходимо добиться расположения богатого дядюшки, соблюдать приличия, проявлять респектабельность, но главное - держаться подальше от шизанутого дружка Джонни Боя, взламывающего почтовые ящики и занимающего деньги у ростовщиков без всякого намерения их вернуть.', 'tt0070379', 112, 7.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '3880', id FROM film WHERE kinopoisk_id = 3880
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (11082, 'Берта по прозвищу «Товарный вагон»', 1972, '["драма","криминал","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/11082.jpg', NULL, 'США, годы Великой депрессии. Тяжелые времена вынуждают профсоюзного активиста Билла Шелли стать во главе банды грабителей поездов. Так он получает прозвище Дылда и любовь Берты Томпсон, девушки из маленького городка в Арканзасе с воровским прозвищем Товарный Вагон.', 'tt0068309', 88, 6.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '11082', id FROM film WHERE kinopoisk_id = 11082
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (11083, 'Уличная сцена', 1970, '["история","документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/11083.jpg', NULL, 'Документальный фильм о митингах против войны во Вьетнаме, прошедших в Нью-Йорке и Вашингтоне весной 1970 года.', 'tt0066416', 75, 6.1, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '11083', id FROM film WHERE kinopoisk_id = 11083
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (31411, 'Убийцы медового месяца', 1970, '["триллер","драма","криминал","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/31411.jpg', NULL, 'Одинокая медсестра Марта Бек по переписке в «Клубе одиноких сердец» знакомится с испанцем из Нью-Йорка Рэймондом Фернандесом. Они влюбляются друг в друга и становятся любовниками. Но Рэймонд не так честен, как кажется. Он использует этот клуб, чтобы знакомиться с одинокими женщинами, обещать жениться, а потом сбегать с их деньгами. Но Марта не против такого способа заработка — она увольняется и вместе с Реем едет к следующей жертве под видом сестры, вот только сдерживать ревность оказывается не так просто.', 'tt0064437', 107, 6.7, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '31411', id FROM film WHERE kinopoisk_id = 31411
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (9734, 'Кто стучится в дверь ко мне?', 1967, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/9734.jpg', NULL, 'Главный герой - типичный италоамериканец, в его жизни есть всё, что свойственно обитателям «злых улиц» Нью-Йорка: посиделки в барах, стычки, веселье и друзья. Но вскоре в его жизнь войдет местная девушка, ради которой он будет готов остепениться.', 'tt0063803', 90, 6.7, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '9734', id FROM film WHERE kinopoisk_id = 9734
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (817919, 'Нью-Йорк... Точка плавления', 1966, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, 'tt3413658', NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '817919', id FROM film WHERE kinopoisk_id = 817919
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1057245, 'Рузвельт', NULL, '["драма","биография","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '1057245', id FROM film WHERE kinopoisk_id = 1057245
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (5070755, 'The Wager: A Tale of Shipwreck, Mutiny, and Murder', NULL, '[]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '5070755', id FROM film WHERE kinopoisk_id = 5070755
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (5454653, 'A Life of Jesus', NULL, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '5454653', id FROM film WHERE kinopoisk_id = 5454653
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (5515514, 'The Old Blue Eyes', NULL, '["драма","мелодрама","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '5515514', id FROM film WHERE kinopoisk_id = 5515514
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7054416, 'Home', NULL, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '7054416', id FROM film WHERE kinopoisk_id = 7054416
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7572808, 'Midnight Vendetta', NULL, '["триллер","криминал","мелодрама","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '7572808', id FROM film WHERE kinopoisk_id = 7572808
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (7728074, 'The Grateful Dead', NULL, '["драма","биография"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
SELECT 'kinopoisk', '7728074', id FROM film WHERE kinopoisk_id = 7728074
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (9147466, 'What Happens at Night', NULL, '["триллер","драма","детектив","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 10988, 'Мартин Скорсезе', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/10988.jpg')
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
VALUES ('director-bong-joon-ho', 'director', 'Пон Джун-хо', 'Сначала смешно, потом неловко, потом проверяешь замок на двери.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg', 493688, TRUE)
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
VALUES (4458854, 'Элли', 2027, '["мультфильм"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, 'Беспозвоночная глубоководная рыба считает, что страдает от межпозвоночной грыжи.', 'tt14641922', NULL, NULL, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '4458854', id FROM film WHERE kinopoisk_id = 4458854
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1320476, 'Микки 17', 2025, '["фантастика","приключения","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1320476.jpg', 'Ему придётся умирать снова и снова, выполняя опасные задания. Сатирический сай-фай режиссёра «Паразитов»', '2050-е. Спасаясь от кровожадного кредитора, который расчленяет своих должников, Микки Барнс вместе с приятелем записывается в колонисты планеты Нифльхейм. Вот только друг становится пилотом, а сам Микки вынужден стать расходным сотрудником — выполнять смертельные задания, умирать и снова оживать в свеженапечатанном теле, в которое загружается его сознание. Упавшего в пещеру Микки 17 спасают обитающие на Нифльхейме ползуны, а вернувшись на базу, парень встречает свою 18-ю версию.', 'tt12299608', 139, 6.8, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '1320476', id FROM film WHERE kinopoisk_id = 1320476
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (1043758, 'Паразиты', 2019, '["триллер","драма","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/1043758.jpg', 'Семья бедняков обманом получает работу в доме богачей. Южнокорейская драмеди, которая взяла четыре «Оскара»', 'Обычное корейское семейство Кимов жизнь не балует. Приходится жить в сыром грязном полуподвале, воровать интернет у соседей и перебиваться случайными подработками. Однажды друг сына семейства, уезжая на стажировку за границу, предлагает тому заменить его и поработать репетитором у старшеклассницы в богатой семье Пак. Подделав диплом о высшем образовании, парень отправляется в шикарный дизайнерский особняк и производит на хозяйку дома хорошее впечатление. Тут же ему в голову приходит необычный план по трудоустройству сестры.', 'tt6751668', 131, 8.1, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '1043758', id FROM film WHERE kinopoisk_id = 1043758
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (909848, 'Окча', 2017, '["драма","фантастика","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/909848.jpg', NULL, 'Корпорация «Мирандо» создала необычных поросят и раздала их фермерам по всему миру. На протяжении десяти лет гигантская экспериментальная свинья Окча была лучшим другом девочки Ми-джа, они мирно жили в южнокорейских горах и заботились друг о друге. Но в один ужасный день идиллическая жизнь друзей прервалась — корпорация забрала свою собственность. У стервозной генеральной директрисы Люси Мирандо свои, не самые гуманные, планы на необычного зверя. Конечно же, храбрая девочка не бросит друга в беде, и Ми-джа отправляется спасать Окчу, но мир оказывается намного безумней, чем она могла себе представить.', 'tt3967856', 120, 7, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '909848', id FROM film WHERE kinopoisk_id = 909848
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (566283, 'Сквозь снег', 2013, '["драма","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/566283.jpg', 'По планете безостановочно едет поезд: в начале — богачи, сзади — нищие. Едкая антиутопия режиссера «Паразитов»', 'Недалекое будущее. 17 лет назад на планете произошла техногенная катастрофа. Там, где раньше росли леса и цвели сады, теперь лежат снег и лёд, и жизнь сохранилась лишь в гигантском поезде, без остановки мчащемся по трансъевразийской магистрали. В первых вагонах состава живёт правящая элита, в последних — простые люди. Жизнь в хвосте поезда напоминает концлагерь — болезни, нищета и беспредел надсмотрщиков. Именно здесь из среды униженных и оскорблённых восстаёт человек, жаждущий восстановить справедливость.', 'tt1706620', 126, 6.8, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '566283', id FROM film WHERE kinopoisk_id = 566283
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (410597, 'Мать', 2009, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/410597.jpg', 'Она не верит в виновность сына и сама ищет убийцу. Корейский триллер о материнской любви, способной на все', 'Пожилая женщина живёт с 28-летним сыном То-джуном, занимается знахарством, помогает всем нуждающимся. Вдруг в округе происходит убийство школьницы, а главным подозреваемым становится То-джун. Теперь матери придётся доказать его невиновность, или её сыночек окажется в тюрьме на долгие годы.', 'tt1216496', 129, 7.4, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '410597', id FROM film WHERE kinopoisk_id = 410597
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (279707, 'Токио!', 2008, '["драма","фэнтези","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/279707.jpg', 'Три причудливые истории о жителях Токио. Любовное послание японской столице, снятое оскароносными режиссерами', 'Три истории, действие которых происходит в Токио.
«Дизайн интерьера». Пара молодых людей переезжает в столицу Японии. Акира мечтает стать выдающимся кинематографистом, а его девушка Хироко ищет свое жизненное предназначение и находит его неожиданно фантастическим образом.
«Мсье Дерьмо». Странное существо из канализации, пожирающее исключительно цветы и деньги, периодически вылезает на поверхность и терроризирует город.
«Сотрясающийся Токио». Мир хикикомори переворачивается, когда к нему в дверь стучится любовь в образе симпатичной разносчицы пиццы.', 'tt0976060', 112, 7.2, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '279707', id FROM film WHERE kinopoisk_id = 279707
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (250278, 'Вторжение динозавра', 2006, '["драма","фантастика","боевик","комедия","ужасы"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/250278.jpg', NULL, 'Во время утилизации формальдегида с американской военной базы в реку Хан выливается огромное количество токсичных веществ. Спустя некоторое время в реке заводится страшное чудище.

Есть много желающих посидеть в Сеуле летом на берегу реки, и торговля там идёт бойко. У владельца ларька с пивом и закусками Хи-бона двое балбесов-сыновей и умница-дочка — известная на всю страну медалистка по стрельбе из лука. И, конечно же, старик как и всё семейство души не чает в единственной внучке Хён-со. Надо же было такому случиться, что речное чудовище одним погожим деньком вылезло погонять туристов по бережку и прихватило Хён-со с собой, а потом на глазах у простофили-отца проглотило девочку.', 'tt0468492', 120, 6.6, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '250278', id FROM film WHERE kinopoisk_id = 250278
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (65770, 'Воспоминания об убийстве', 2003, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/65770.jpg', 'В корейском городке ищут серийного убийцу. Триллер режиссера «Паразитов», основанный на реальных событиях', 'В 1986 году в провинциальном городе Хвасон две местные женщины были убиты одним и тем же извращённым способом. Детектив Пак Ту-ман и его помощник Чо Ён-гу со всем возможным рвением пытаются найти убийцу. Точнее — заставить признаться в содеянном любого подозреваемого, и делают это самыми жестокими методами. К ним на помощь прибывает детектив Со Тхэ-юн из Сеула, чтобы провести расследование и вычислить маньяка на основе улик и доказательств. Тем временем убийства продолжаются.', 'tt0353969', 131, 7.7, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '65770', id FROM film WHERE kinopoisk_id = 65770
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4363472, 'Идентичность 20', 2003, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4363472.jpg', NULL, '20 коротких историй.', NULL, 162, NULL, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
SELECT 'kinopoisk', '4363472', id FROM film WHERE kinopoisk_id = 4363472
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (65859, 'Лающие собаки никогда не кусают', 2000, '["драма","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/65859.jpg', 'Жаждущий тишины профессор планирует убийство соседского пса.  Дебютная черная комедия режиссера «Паразитов»', 'Молодой университетский лектор с беременной подружкой живет в густонаселенном жилом комплексе. Когда постоянно лающая где-то по соседству собака переполняет чашу его терпения, скромный очкарик решает действовать.', 'tt0269743', 110, 6.8, 493688, 'Пон Джун-хо', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/493688.jpg')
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
VALUES ('director-denis-villeneuve', 'director', 'Дени Вильнёв', 'Шёпот в пустыне громче взрыва — и длится примерно столько же.', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg', 415350, TRUE)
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
VALUES (6789595, 'Бонд 26', 2028, '["триллер","криминал","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '6789595', id FROM film WHERE kinopoisk_id = 6789595
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (5458743, 'Дюна: Часть третья', 2026, '["триллер","драма","фантастика","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/5458743.jpg', 'Пол Атрейдес становится императором, но его власть под угрозой. Тимоти Шаламе в новой главе легендарной саги', 'Пол Атрейдес, ставший императором, сталкивается с последствиями своего восхождения к власти: политические заговоры и священная война, охватившая всю галактику, ставят под угрозу будущее, видения которого являются только ему.', 'tt31378509', 140, NULL, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '5458743', id FROM film WHERE kinopoisk_id = 5458743
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (4540126, 'Дюна: Часть вторая', 2024, '["драма","фантастика","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/4540126.jpg', 'Сможет ли герцог остановить грядущую войну? Тимоте Шаламе в эпическом сай-фай по роману Фрэнка Герберта', 'Герцог Пол Атрейдес присоединяется к фрименам, чтобы стать Муад Дибом, одновременно пытаясь остановить наступление войны.', 'tt15239678', 166, 8.2, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '4540126', id FROM film WHERE kinopoisk_id = 4540126
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (409424, 'Дюна', 2021, '["драма","фантастика","приключения","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/409424.jpg', 'Атрейдесы прибывают на планету, где им никто не рад. Фантастический эпос Дени Вильнёва с шестью «Оскарами»', 'Наследник знаменитого дома Атрейдесов Пол отправляется вместе с семьей на одну из самых опасных планет во Вселенной — Арракис. Здесь нет ничего, кроме песка, палящего солнца, гигантских чудовищ и основной причины межгалактических конфликтов — невероятно ценного ресурса, который называется меланж. В результате захвата власти Пол вынужден бежать и скрываться, и это становится началом его эпического путешествия. Враждебный мир Арракиса приготовил для него множество тяжелых испытаний, но только тот, кто готов взглянуть в глаза своему страху, достоин стать избранным.', 'tt1160419', 155, 7.7, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '409424', id FROM film WHERE kinopoisk_id = 409424
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (589290, 'Бегущий по лезвию 2049', 2017, '["триллер","драма","фантастика","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/589290.jpg', 'Полицейский ищет Рика Декарда, пропавшего 30 лет назад. Красивый сиквел культового сай-фая от Дени Вильнёва', 'В недалеком будущем мир населен людьми и репликантами, созданными выполнять самую тяжелую работу. Работа офицера полиции Кей — держать репликантов под контролем в условиях нарастающего напряжения. Он случайно становится обладателем секретной информации, которая ставит под угрозу существование всего человечества. Желая найти ключ к разгадке, Кей решает разыскать Рика Декарда — бывшего офицера специального подразделения полиции Лос-Анджелеса, который бесследно исчез много лет назад.', 'tt1856101', 164, 7.8, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '589290', id FROM film WHERE kinopoisk_id = 589290
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (718811, 'Прибытие', 2016, '["драма","фантастика"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/718811.jpg', 'Талантливая лингвистка изучает язык пришельцев, чтобы спасти Землю. Созерцательная фантастика Дени Вильнёва', 'Неожиданное появление неопознанных летающих объектов в разных точках планеты повергает мир в трепет. Намерения пришельцев не ясны — вооружённые силы всего мира приведены в полную боевую готовность, а лучшие умы человечества пытаются понять, как разговаривать с непрошеными гостями. Правительство США обращается за помощью к лингвисту Луизе Бэнкс и физику Иэну Доннели, чтобы те в кратчайшие сроки помогли найти общий язык с пришельцами.', 'tt2543164', 116, 7.6, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '718811', id FROM film WHERE kinopoisk_id = 718811
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (817324, 'Убийца', 2015, '["триллер","драма","криминал","детектив","боевик"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/817324.jpg', 'Агент ФБР участвует в спецоперации — весьма неоднозначной. Ловко сконструированный триллер Дени Вильнёва', 'Безлюдные пустоши, по которым проходит граница между Мексикой и США, — это территория без правил, поле битвы между мексиканскими наркокартелями и американскими спецслужбами. Агент ФБР Кейт Мэйсер, которая работает в приграничных районах, старается придерживаться собственных идеалов, хотя и начинает ощущать, что исход войны с наркотрафиком складывается не в пользу служителей закона.
Однажды ей предоставляется шанс принять участие в работе элитного подразделения по борьбе с наркотиками, возглавляемого агентом Мэттом Грейвером. Самый загадочный участник команды — местный консультант, человек без имени, привычек, и, кажется, без прошлого. Его истинное лицо откроется только в ходе рискованной операции, во время которой Кейт будет вынуждена поступиться собственными принципами, чтобы остаться в живых.', 'tt3397884', 121, 7.2, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '817324', id FROM film WHERE kinopoisk_id = 817324
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (455194, 'Пленницы', 2013, '["триллер","драма","криминал","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/455194.jpg', 'Отец пропавшей девочки берет расследование в свои руки. Мрак, плотный саспенс и блестящий актерский состав', 'Келлер Довер сталкивается с самым большим кошмаром каждого родителя: его шестилетняя дочь пропала вместе с подругой. Время бежит, девочки не возвращаются, и паника достигает своего предела. Единственная зацепка - обветшалый фургончик, который был припаркован на их улице, когда девочки играли во дворе. Детектив Локки, возглавляющий расследование, арестовывает его водителя, Алекса Джонса, но вскоре полиция вынуждена его отпустить из-за нехватки улик. Полиция медлит, а обезумевший от горя отец берет дело в свои руки. Но как далеко готов зайти Келлер в поисках девочек?', 'tt1392214', 153, 7.8, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '455194', id FROM film WHERE kinopoisk_id = 455194
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (673910, 'Враг', 2013, '["триллер","драма","детектив"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/673910.jpg', 'Преподаватель истории преследует своего двойника. Гипнотический триллер Дени Вильнёва по роману Жозе Сарамаго', 'Взяв по совету коллеги фильм в прокате, преподаватель истории по имени Адам Белл с удивлением замечает в эпизодической роли актёра, который похож на него как две капли воды. Желание найти своего двойника превращается для парня в навязчивую идею, что становится причиной странных событий, постепенно погружающих его в пучину безумия.', 'tt2316411', 88, 6.6, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '673910', id FROM film WHERE kinopoisk_id = 673910
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (425400, 'Пожары', 2010, '["драма","детектив","военный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/425400.jpg', 'Брат и сестра узнают о страшном прошлом умершей матери. Драма Дени Вильнёва о жертвах ближневосточных войн', 'Когда брат и сестра Марван ознакомились с завещанием матери, их удивлению не было предела. Её последней волей было разыскать отца, которого близнецы считали умершим, и брата, о существовании которого они даже не подозревали. Жанна и Симон узнают, что мать тщательно скрывала от них многие обстоятельства своей трагической судьбы.', 'tt1255953', 131, 8.1, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '425400', id FROM film WHERE kinopoisk_id = 425400
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (406687, 'Политех', 2008, '["драма","криминал","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/406687.jpg', NULL, '6 декабря 1989 года. Монреаль. Это был обычный учебный день, и ничего не предвещало беды. Но именно в этот день молодой женоненавистник берёт в руки винтовку и отправляется в местный политех, чтобы устроить бойню…', NULL, 77, 6.7, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '406687', id FROM film WHERE kinopoisk_id = 406687
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (941701, 'Un cri au bonheur', 2007, '["документальный"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/941701.jpg', NULL, NULL, 'tt5165110', 91, NULL, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '941701', id FROM film WHERE kinopoisk_id = 941701
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (56353, 'Водоворот', 2000, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/56353.jpg', NULL, 'Ведя машину дождливым летним вечером, 25-летняя Бибиан сбивает мужчину и в панике удирает с места происшествия. Вследствие этого несчастного случая жизнь Бибиан превращается в хаос, и она пытается покончить жизнь самоубийством, заехав на машине в реку. Однако, остается в живых.

С помощью встреченного ею широкоплечего рыбака-норвежца Эвиана, жизнь, в конце концов, налаживается. Рассказ ведется от лица: рыбы, родившейся из первоначальной магмы в момент сотворения мира…', 'tt0220627', 87, 6.7, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '56353', id FROM film WHERE kinopoisk_id = 56353
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (56230, '32 августа на Земле', 1998, '["драма","мелодрама"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/56230.jpg', NULL, 'Молодая женщина по имени Симон попадает в автокатастрофу. Чудом оставшись невредимой, она переосмысливает жизнь, оставляет работу и решает завести ребенка. На роль отца девушка выбирает своего лучшего друга Филиппа. Он соглашается, но при условии, что зачатие произойдет в пустыне Большого Солёного озера.', 'tt0156248', 88, 6.5, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '56230', id FROM film WHERE kinopoisk_id = 56230
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (54574, 'Космос', 1996, '["драма","комедия"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/54574.jpg', NULL, 'Глазами таксиста-иммигранта мы увидим нервного режиссёра, адвоката, чью новую грудь жаждет увидеть её бывший жених, таинственного человека с цветами, весёлого человека, у которого или есть СПИД, или его нет, прекрасную девушку, у которой день рождения. Смесь смеха и грусти, которая плавает в море философии.', 'tt0118889', 99, 6.6, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '54574', id FROM film WHERE kinopoisk_id = 54574
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (462565, 'Клеопатра', NULL, '["биография","история"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '462565', id FROM film WHERE kinopoisk_id = 462565
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (573924, 'Свидание с Рамой', NULL, '["детектив","фантастика","приключения"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, 'Экспедиция отправляется исследовать неопознанный космический корабль, который влетает в солнечную систему. По прибытии на космолет астронавты обнаруживают на нем массы чудных и поражающих воображение вещей.', NULL, NULL, NULL, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '573924', id FROM film WHERE kinopoisk_id = 573924
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (718229, 'The Son', NULL, '["драма","криминал"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
SELECT 'kinopoisk', '718229', id FROM film WHERE kinopoisk_id = 718229
ON CONFLICT (provider, external_id) DO UPDATE SET film_id = EXCLUDED.film_id;

INSERT INTO film (
  kinopoisk_id, title, year, genres, poster_url,
  short_description, description, imdb_id, film_length, rating_kinopoisk,
  primary_director_kinopoisk_id, primary_director_name, primary_director_poster_url
)
VALUES (5501631, 'Nuclear War: A Scenario', NULL, '["драма"]'::json, 'https://kinopoiskapiunofficial.tech/images/posters/kp/no-poster.png', NULL, NULL, NULL, NULL, NULL, 415350, 'Дени Вильнёв', 'https://kinopoiskapiunofficial.tech/images/actor_posters/kp/415350.jpg')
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
