-- name: ListRatingStreakDaysByUser :many
SELECT DISTINCT (timezone('UTC', completed_at))::date AS streak_day
FROM user_card
WHERE user_id = $1
  AND is_planned IS FALSE
  AND rating >= 1
  AND completed_at IS NOT NULL;

-- name: ListRatingStreakDaysByUserTZ :many
SELECT DISTINCT (timezone($2::text, completed_at))::date AS streak_day
FROM user_card
WHERE user_id = $1
  AND is_planned IS FALSE
  AND rating >= 1
  AND completed_at IS NOT NULL;
