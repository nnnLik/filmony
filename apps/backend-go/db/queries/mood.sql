-- name: ListMoodWatchlistFilms :many
WITH stats AS (
  SELECT film_id,
         COUNT(*)::int AS ratings_count,
         COALESCE(AVG(rating), 0)::float8 AS avg_rating
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL
  GROUP BY film_id
)
SELECT f.id, f.title, f.year, f.poster_url,
       f.palette_dominant, f.palette_accent, f.palette_muted,
       COALESCE(s.avg_rating, 0)::float8 AS filmony_avg
FROM user_card uc
JOIN film f ON f.id = uc.film_id
LEFT JOIN stats s ON s.film_id = f.id
WHERE uc.user_id = $1
  AND uc.is_planned IS TRUE
  AND uc.film_id IS NOT NULL
  AND f.genres::jsonb ?| $2::text[]
  AND NOT EXISTS (
    SELECT 1 FROM user_card rated
    WHERE rated.user_id = $1
      AND rated.film_id = f.id
      AND rated.is_planned IS FALSE
      AND rated.rating >= 1
  )
ORDER BY COALESCE(s.avg_rating, 0) DESC, f.year DESC NULLS LAST, f.id DESC
LIMIT $3;

-- name: ListMoodCatalogFilms :many
WITH stats AS (
  SELECT film_id,
         COUNT(*)::int AS ratings_count,
         COALESCE(AVG(rating), 0)::float8 AS avg_rating
  FROM user_card
  WHERE is_planned IS FALSE AND rating >= 1 AND film_id IS NOT NULL
  GROUP BY film_id
)
SELECT f.id, f.title, f.year, f.poster_url,
       f.palette_dominant, f.palette_accent, f.palette_muted,
       s.avg_rating::float8 AS filmony_avg
FROM film f
JOIN stats s ON s.film_id = f.id
WHERE s.ratings_count >= 5
  AND f.genres::jsonb ?| $1::text[]
  AND NOT (f.id = ANY($2::int[]))
  AND NOT EXISTS (
    SELECT 1 FROM user_card rated
    WHERE rated.user_id = $3
      AND rated.film_id = f.id
      AND rated.is_planned IS FALSE
      AND rated.rating >= 1
  )
ORDER BY s.avg_rating DESC, f.year DESC NULLS LAST, f.id DESC
LIMIT $4;
