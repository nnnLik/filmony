-- name: GetFilmDetailByID :one
SELECT id, kinopoisk_id, genres, primary_director_kinopoisk_id, primary_director_name,
       primary_director_poster_url, primary_director_tmdb_id, imdb_id, tmdb_id, franchise_key,
       title, year, poster_url, short_description, description, film_length, slogan,
       rating_kinopoisk, rating_imdb, rating_age_limits, tmdb_detail_snapshot_json
FROM film
WHERE id = $1;

-- name: ListFilmAwardBadgesByFilmID :many
SELECT kind, ceremony_year
FROM film_award_badge
WHERE film_id = $1
ORDER BY ceremony_year, kind;

-- name: ListFilmIDsByTmdbIDs :many
SELECT id, tmdb_id
FROM film
WHERE tmdb_id = ANY($1::int[]);

-- name: ListFilmIDsByLowerTitles :many
SELECT id, title
FROM film
WHERE lower(title) = ANY($1::text[]);

-- name: GetCatalogItemIDByFilmID :one
SELECT id
FROM catalog_item
WHERE film_id = $1
LIMIT 1;

-- name: GetFilmLookupByKinopoiskID :one
SELECT id, title, year, poster_url, genres
FROM film
WHERE kinopoisk_id = $1;

-- name: GetFilmTitleByID :one
SELECT title
FROM film
WHERE id = $1;

-- name: GetFilmYearGenresByID :one
SELECT year, genres
FROM film
WHERE id = $1;
