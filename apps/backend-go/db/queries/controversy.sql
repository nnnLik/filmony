-- name: GetWeeklyControversyState :one
SELECT anchor_film_id, anchor_catalog_item_id, title, spread, rater_count, min_rating, max_rating
FROM weekly_controversy_state
WHERE user_id = $1 AND week_start = $2 AND title IS NOT NULL AND spread IS NOT NULL;

-- name: ListCircleRatedUserCardsByUserIDs :many
SELECT id, user_id, film_id, catalog_item_id, display_title, rating, completed_at
FROM user_card
WHERE user_id = ANY($1::uuid[])
  AND is_planned IS FALSE
  AND rating >= 1
  AND (film_id IS NOT NULL OR catalog_item_id IS NOT NULL);

-- name: ListControversyUserDisplayFieldsByIDs :many
SELECT id, display_name, first_name, last_name, profile_slug
FROM "user"
WHERE id = ANY($1::uuid[]);
