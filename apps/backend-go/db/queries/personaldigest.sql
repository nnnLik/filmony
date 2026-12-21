-- name: ListPersonalDigestWeeklyDueRecipientIDs :many
SELECT u.id
FROM "user" u
WHERE u.telegram_user_id IS NOT NULL
AND EXISTS (
  SELECT 1 FROM user_card uc
  WHERE uc.user_id = u.id AND uc.is_planned = false
    AND COALESCE(uc.completed_at, uc.updated_at) >= $1
    AND COALESCE(uc.completed_at, uc.updated_at) < $2
)
AND NOT EXISTS (
  SELECT 1 FROM personal_digest_delivery_state d
  WHERE d.user_id = u.id AND d.period = 'week' AND d.period_key = $3
)
ORDER BY u.id ASC;

-- name: ListPersonalDigestMonthlyDueRecipientIDs :many
SELECT u.id
FROM "user" u
WHERE u.telegram_user_id IS NOT NULL
AND EXISTS (
  SELECT 1 FROM user_card uc
  WHERE uc.user_id = u.id AND uc.is_planned = false
    AND COALESCE(uc.completed_at, uc.updated_at) >= $1
    AND COALESCE(uc.completed_at, uc.updated_at) < $2
)
AND NOT EXISTS (
  SELECT 1 FROM personal_digest_delivery_state d
  WHERE d.user_id = u.id AND d.period = 'month' AND d.period_key = $3
)
ORDER BY u.id ASC;

-- name: InsertPersonalDigestDeliveryState :exec
INSERT INTO personal_digest_delivery_state (user_id, period, period_key, sent_at, payload_hash)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, period, period_key) DO NOTHING;

-- name: ListPersonalDigestCardRows :many
SELECT uc.id, uc.user_id, u.username, u.display_name, u.first_name, u.last_name, u.profile_slug,
       uc.rating, uc.is_favorite, uc.mood_after, uc.created_at, uc.display_title,
       f.title, f.year, f.genres, f.countries, f.primary_director_name
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = ANY($1::uuid[])
  AND uc.created_at >= $2
  AND uc.created_at < $3
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
ORDER BY uc.created_at DESC, uc.id DESC;

-- name: ListPersonalDigestFeedPostRows :many
SELECT fp.id, fp.user_id, fp.body, fp.created_at,
       u.username, u.display_name, u.first_name, u.last_name, u.profile_slug
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
WHERE fp.user_id = ANY($1::uuid[])
  AND fp.created_at >= $2
  AND fp.created_at < $3
ORDER BY fp.created_at DESC, fp.id DESC;

-- name: ListPersonalDigestFriendAchievementRows :many
SELECT ua.id, ua.user_id, ua.unlocked_at, COALESCE(a.title, a.slug), u.username, u.display_name, u.first_name, u.last_name, u.profile_slug
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
JOIN "user" u ON u.id = ua.user_id
WHERE ua.user_id = ANY($1::uuid[])
  AND ua.unlocked_at >= $2
  AND ua.unlocked_at < $3;

-- name: ListPersonalDigestCollectionMilestoneRows :many
SELECT uc.user_id, c.slug, c.title, COUNT(uc.id)::int,
       u.username, u.display_name, u.first_name, u.last_name, u.profile_slug
FROM user_card uc
JOIN film f ON f.id = uc.film_id
JOIN collection_film cf ON cf.film_id = f.id
JOIN collection c ON c.id = cf.collection_id
JOIN "user" u ON u.id = uc.user_id
WHERE uc.user_id = ANY($1::uuid[])
  AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3
GROUP BY uc.user_id, c.id, c.slug, c.title, u.username, u.display_name, u.first_name, u.last_name, u.profile_slug
HAVING COUNT(uc.id) >= 5;

-- name: ListUserDigestAuthorFieldsByIDs :many
SELECT id, username, display_name, first_name, last_name, profile_slug
FROM "user"
WHERE id = ANY($1::uuid[]);
