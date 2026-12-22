-- name: ListAchievementsCatalogForUser :many
SELECT id, slug, kind, family_slug, tier, target_value, progress_metric, sort_order,
       collection_slug, title, description, icon_key, holders_count, eligible_users_count,
       rarity_percent, rarity_calculated_at
FROM achievement
ORDER BY sort_order, slug;

-- name: ListUserAchievementsForAchievementIDs :many
SELECT achievement_id, unlocked_at, unlock_context
FROM user_achievement
WHERE user_id = $1 AND achievement_id = ANY($2::int[]);

-- name: ListUserAchievementPinsForAchievementIDs :many
SELECT achievement_id, slot_index
FROM user_achievement_pin
WHERE user_id = $1 AND achievement_id = ANY($2::int[]);

-- name: ListCollectionProgressSlugsForUser :many
SELECT c.slug, ucp.rated_count, ucp.total_count
FROM user_collection_progress ucp
JOIN collection c ON c.id = ucp.collection_id
WHERE ucp.user_id = $1;

-- name: ListAchievementsForEvaluate :many
SELECT id, slug, kind, progress_metric, target_value, collection_slug
FROM achievement;

-- name: ListAchievementsBySlugs :many
SELECT slug, kind, family_slug, tier, target_value, title, description, icon_key
FROM achievement
WHERE slug = ANY($1::text[]);

-- name: ListUnlockedAchievementIDsForUser :many
SELECT achievement_id FROM user_achievement WHERE user_id = $1;

-- name: InsertUserAchievementIfAbsent :execrows
INSERT INTO user_achievement (user_id, achievement_id, unlocked_at, unlock_context)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, achievement_id) DO NOTHING;

-- name: ListComparedAchievementsForUser :many
SELECT a.slug, a.kind, a.title, a.description, a.icon_key, ua.unlocked_at, ua.unlock_context,
       a.holders_count, a.eligible_users_count, a.rarity_percent
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1;

-- name: CountEligibleAchievementRaters :one
SELECT COUNT(DISTINCT user_id)::int FROM user_card
WHERE is_planned = false AND rating >= 1 AND film_id IS NOT NULL;

-- name: ListAchievementIDs :many
SELECT id FROM achievement;

-- name: GetAchievementID :one
SELECT id FROM achievement WHERE id = $1;

-- name: CountAchievementHolders :one
SELECT COUNT(DISTINCT user_id)::int FROM user_achievement WHERE achievement_id = $1;

-- name: UpdateAchievementRarityStats :exec
UPDATE achievement SET holders_count = $2, eligible_users_count = $3, rarity_percent = $4, rarity_calculated_at = $5
WHERE id = $1;

-- name: GetUserAchievementNotifyRowBySlug :one
SELECT ua.id, ua.notified_at, ua.unlock_context, a.kind, a.title, a.description, a.rarity_percent, a.holders_count
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1 AND a.slug = $2;

-- name: MarkUserAchievementNotified :exec
UPDATE user_achievement SET notified_at = $2 WHERE id = $1;

-- name: ListRatedUserCardsWithFilmForMetrics :many
SELECT uc.id, uc.rating, uc.completed_at, uc.created_at,
       f.year, f.genres, f.countries, f.primary_director_kinopoisk_id, f.primary_director_name, f.franchise_key
FROM user_card uc
JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned = false AND uc.rating >= 1 AND uc.film_id IS NOT NULL;

-- name: ListUserFilmRatingsForContrarian :many
SELECT film_id, rating FROM user_card
WHERE user_id = $1 AND is_planned = false AND rating >= 1 AND film_id IS NOT NULL;

-- name: ListCommunityRatingStatsByFilmIDs :many
SELECT film_id, AVG(rating), COUNT(id)
FROM user_card
WHERE film_id = ANY($1::int[]) AND is_planned = false AND rating >= 1
GROUP BY film_id;

-- name: ListPinnedAchievementsForProfile :many
SELECT a.slug, a.kind, a.family_slug, a.tier, a.title, a.description, a.icon_key, a.collection_slug,
       ua.unlocked_at, ua.unlock_context, a.holders_count, a.eligible_users_count,
       a.rarity_percent, a.rarity_calculated_at, p.slot_index
FROM user_achievement_pin p
JOIN achievement a ON a.id = p.achievement_id
JOIN user_achievement ua ON ua.user_id = p.user_id AND ua.achievement_id = p.achievement_id
WHERE p.user_id = $1
ORDER BY p.slot_index;

-- name: GetRarestAchievementForProfile :one
SELECT a.slug, a.kind, a.family_slug, a.tier, a.title, a.description, a.icon_key, a.collection_slug,
       ua.unlocked_at, ua.unlock_context, a.holders_count, a.eligible_users_count,
       a.rarity_percent, a.rarity_calculated_at
FROM user_achievement ua
JOIN achievement a ON a.id = ua.achievement_id
WHERE ua.user_id = $1 AND a.rarity_percent IS NOT NULL
ORDER BY a.rarity_percent ASC, ua.unlocked_at DESC
LIMIT 1;
