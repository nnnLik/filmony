-- name: ListRecentRatingsForShelfPhysics :many
SELECT uc.rating
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
ORDER BY COALESCE(uc.completed_at, uc.created_at) DESC, uc.id DESC
LIMIT 5;

-- name: ListUserRatedFranchiseCounts :many
SELECT f.franchise_key, COUNT(uc.id)::int AS count
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
  AND f.franchise_key IS NOT NULL
GROUP BY f.franchise_key
ORDER BY COUNT(uc.id) DESC, f.franchise_key ASC;

-- name: ListUserRatedDirectorCounts :many
SELECT f.primary_director_kinopoisk_id, f.primary_director_name, COUNT(uc.id)::int AS count
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
  AND f.primary_director_kinopoisk_id IS NOT NULL
GROUP BY f.primary_director_kinopoisk_id, f.primary_director_name
ORDER BY COUNT(uc.id) DESC, f.primary_director_name ASC;

-- name: ListUserRatedCardsForPassport :many
SELECT uc.id, COALESCE(uc.completed_at, uc.created_at) AS completed_at,
       f.title, f.year, f.poster_url, f.countries, f.genres
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1
ORDER BY COALESCE(uc.completed_at, uc.created_at) ASC, uc.id ASC;
