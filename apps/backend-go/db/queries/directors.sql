-- name: GetDirectorNameByKinopoiskID :one
SELECT primary_director_name FROM film
WHERE primary_director_kinopoisk_id = $1 AND primary_director_name IS NOT NULL
LIMIT 1;

-- name: GetDirectorPosterByKinopoiskID :one
SELECT primary_director_poster_url FROM film
WHERE primary_director_kinopoisk_id = $1 AND primary_director_poster_url IS NOT NULL
LIMIT 1;

-- name: CountFilmsByDirectorKinopoiskID :one
SELECT COUNT(*)::int FROM film WHERE primary_director_kinopoisk_id = $1;

-- name: GetDirectorCommunityStats :one
SELECT COUNT(DISTINCT f.id)::int AS films_count, COALESCE(AVG(uc.rating), 0)::float8 AS avg_rating
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE f.primary_director_kinopoisk_id = $1
  AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL;

-- name: ListDirectorsCatalog :many
WITH grouped AS (
  SELECT f.primary_director_kinopoisk_id AS kinopoisk_id,
         MAX(f.primary_director_name) AS name,
         COUNT(DISTINCT f.id)::int AS films_count
  FROM film f
  JOIN user_card uc ON uc.film_id = f.id
  WHERE f.primary_director_kinopoisk_id IS NOT NULL
    AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL
  GROUP BY f.primary_director_kinopoisk_id
)
SELECT kinopoisk_id, name, films_count
FROM grouped
WHERE kinopoisk_id IS NOT NULL
ORDER BY films_count DESC, kinopoisk_id DESC
LIMIT $1;

-- name: ListDirectorRatedFilms :many
SELECT f.id, f.title, f.year, f.poster_url, f.genres, rc.ratings_count
FROM film f
INNER JOIN (
  SELECT film_id, COUNT(*)::int AS ratings_count
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL
  GROUP BY film_id
) rc ON rc.film_id = f.id
WHERE f.primary_director_kinopoisk_id = $1
ORDER BY rc.ratings_count DESC, f.year DESC NULLS LAST, f.id DESC
LIMIT $2;
