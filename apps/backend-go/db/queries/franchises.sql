-- name: GetFilmTitleByKinopoiskID :one
SELECT title FROM film WHERE kinopoisk_id = $1 LIMIT 1;

-- name: ListFilmTmdbSnapshotsByFranchiseKey :many
SELECT tmdb_detail_snapshot_json FROM film
WHERE franchise_key = $1 AND tmdb_detail_snapshot_json IS NOT NULL
ORDER BY kinopoisk_id ASC NULLS LAST, id ASC;

-- name: GetFirstFilmTitleByFranchiseKey :one
SELECT title FROM film
WHERE franchise_key = $1
ORDER BY kinopoisk_id ASC NULLS LAST, id ASC
LIMIT 1;

-- name: GetFranchiseCommunityStats :one
SELECT COUNT(DISTINCT f.id)::int AS films_count, COALESCE(AVG(uc.rating), 0)::float8 AS avg_rating
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE f.franchise_key = $1
  AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL;

-- name: ListFranchiseRatedFilms :many
SELECT f.id, f.title, f.year, f.poster_url, f.genres, rc.ratings_count
FROM film f
INNER JOIN (
  SELECT film_id, COUNT(*)::int AS ratings_count
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL
  GROUP BY film_id
) rc ON rc.film_id = f.id
WHERE f.franchise_key = $1
ORDER BY rc.ratings_count DESC, f.year DESC NULLS LAST, f.id DESC
LIMIT $2;
