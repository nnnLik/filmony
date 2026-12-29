-- name: ListMonthlyRecapPeriodUserCards :many
SELECT uc.id, uc.film_id, uc.catalog_item_id, uc.rating, uc.display_title, uc.display_cover_url,
       uc.company, uc.mood_after,
       COALESCE(uc.completed_at, uc.created_at) AS completed_at,
       f.title, f.poster_url, f.genres, f.countries, f.year, f.film_length,
       f.primary_director_kinopoisk_id, f.primary_director_name, f.franchise_key,
       f.rating_kinopoisk, f.rating_imdb
FROM user_card uc
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3;

-- name: ListMonthlyRecapPriorFilmCountries :many
SELECT f.countries
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) < $2;

-- name: ListMonthlyRecapMarathonAchievements :many
SELECT a.slug, a.title, ua.unlock_context, ua.unlocked_at
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1 AND a.kind = 'marathon'
  AND ua.unlocked_at >= $2 AND ua.unlocked_at < $3
ORDER BY ua.unlocked_at ASC;

-- name: ListMonthlyRecapTopActors :many
SELECT p.kinopoisk_id, p.name, COUNT(uc.id)::int AS rated_count
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN film_actor fa ON fa.film_id = f.id
JOIN person p ON p.id = fa.person_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3
GROUP BY p.kinopoisk_id, p.name
ORDER BY COUNT(uc.id) DESC, p.name ASC, p.kinopoisk_id ASC
LIMIT $4;

-- name: ListMonthlyRecapCollectionDeltas :many
SELECT c.slug, c.title, COUNT(uc.id)::int AS rated_count
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN collection_film cf ON cf.film_id = f.id
JOIN collection c ON c.id = cf.collection_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3
GROUP BY c.id, c.slug, c.title
ORDER BY COUNT(uc.id) DESC, c.title ASC, c.slug ASC;

-- name: ListMonthlyRecapAchievementsUnlocked :many
SELECT a.slug, a.title, a.rarity_percent
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1
  AND ua.unlocked_at >= $2 AND ua.unlocked_at < $3
ORDER BY ua.unlocked_at ASC;

-- name: ListCollectionFilmCountsBySlugs :many
SELECT c.slug, COUNT(cf.id)::int
FROM collection c
JOIN collection_film cf ON cf.collection_id = c.id
WHERE c.slug = ANY($1::text[])
GROUP BY c.slug;

-- name: GetMonthlyRecapPreviousPeriodStats :one
SELECT COUNT(*)::int AS rated_count, COALESCE(AVG(uc.rating), 0)::float8 AS avg_rating
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3;

-- name: GetMonthlyRecapVisibility :one
SELECT is_hidden
FROM monthly_recap_visibility
WHERE user_id = $1 AND year = $2 AND month = $3;

-- name: UpsertMonthlyRecapVisibility :exec
INSERT INTO monthly_recap_visibility (user_id, year, month, is_hidden)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, year, month) DO UPDATE SET is_hidden = EXCLUDED.is_hidden;

-- name: GetMonthlyRecapPreviousRatedAt :one
SELECT COALESCE(uc.completed_at, uc.created_at) AS rated_at
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) < $2
ORDER BY COALESCE(uc.completed_at, uc.created_at) DESC
LIMIT 1;

-- name: ListMonthlyRecapHistoryMonthCounts :many
SELECT date_trunc('month', (COALESCE(uc.completed_at, uc.created_at) AT TIME ZONE 'UTC'))::timestamptz AS month_start,
       COUNT(*)::int AS rated_count
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
GROUP BY 1
ORDER BY 1;
