-- name: ListFilmGenresForSlugResolve :many
SELECT genres FROM film WHERE genres IS NOT NULL;

-- name: GetGenreCommunityStats :one
SELECT COUNT(DISTINCT f.id)::bigint AS films_count, COALESCE(AVG(uc.rating), 0)::float8 AS avg_rating
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE f.genres::jsonb @> to_jsonb(ARRAY[$1::text])
  AND uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL;

-- name: ListRatedFilmGenresForCatalog :many
SELECT f.genres
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE uc.is_planned IS FALSE AND uc.rating >= 1 AND uc.film_id IS NOT NULL;

-- name: ListGenreRatedFilms :many
SELECT f.id, f.title, f.year, f.poster_url, f.genres, rc.ratings_count
FROM film f
INNER JOIN (
  SELECT film_id, COUNT(*)::int AS ratings_count
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL
  GROUP BY film_id
) rc ON rc.film_id = f.id
WHERE f.genres::jsonb @> to_jsonb(ARRAY[$1::text])
ORDER BY rc.ratings_count DESC, f.year DESC NULLS LAST, f.id DESC
LIMIT $2;
