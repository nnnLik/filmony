-- name: ListFolloweeUserIDs :many
SELECT following_user_id
FROM user_subscription
WHERE follower_user_id = $1;

-- name: ListMutualCircleCandidateUserIDs :many
SELECT cand.follower_user_id
FROM user_subscription cand
WHERE cand.following_user_id IN (
  SELECT us2.following_user_id FROM user_subscription us2 WHERE us2.follower_user_id = $1
)
AND cand.follower_user_id <> $1
AND NOT EXISTS (
  SELECT 1 FROM user_subscription us
  WHERE us.follower_user_id = $1 AND us.following_user_id = cand.follower_user_id
)
GROUP BY cand.follower_user_id
ORDER BY COUNT(*) DESC, cand.follower_user_id ASC
LIMIT $2;

-- name: ListPopularAuthorUserIDsSince :many
SELECT uc.user_id, COUNT(*) AS cnt
FROM user_card uc
WHERE uc.created_at >= $1
  AND uc.user_id <> $2
GROUP BY uc.user_id
ORDER BY cnt DESC, uc.user_id ASC
LIMIT $3;

-- name: ListRandomUserIDsWithCards :many
SELECT u.id
FROM "user" u
WHERE u.id <> $1
  AND EXISTS (SELECT 1 FROM user_card uc WHERE uc.user_id = u.id)
ORDER BY RANDOM()
LIMIT $2;

-- name: ListUserCardStatsByUserIDs :many
SELECT user_id, COUNT(*), AVG(rating)
FROM user_card
WHERE user_id = ANY($1::uuid[]) AND is_planned IS FALSE
GROUP BY user_id;

-- name: ListSuggestedUsersByIDs :many
SELECT id, profile_slug, username, display_name, photo_url
FROM "user"
WHERE id = ANY($1::uuid[]);

-- name: ListCommunityMemberUserIDs :many
SELECT id
FROM "user"
WHERE id != $1
ORDER BY display_name ASC NULLS LAST, profile_slug ASC
LIMIT $2;

-- name: SearchUsersByILIKEPattern :many
SELECT id, profile_slug, username, display_name, photo_url
FROM "user"
WHERE display_name ILIKE $1 ESCAPE '\'
   OR username ILIKE $1 ESCAPE '\'
   OR profile_slug ILIKE $1 ESCAPE '\'
ORDER BY display_name ASC NULLS LAST, profile_slug ASC
LIMIT $2;

-- name: SearchCatalogCardsByILIKEPattern :many
SELECT
  uc.id,
  uc.display_title,
  uc.display_cover_url,
  uc.display_summary,
  uc.rating,
  u.profile_slug,
  u.display_name,
  u.username,
  u.id AS author_id,
  f.title AS film_title,
  f.year AS film_year,
  f.poster_url AS film_poster,
  f.short_description,
  f.description,
  g.released AS game_released
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE (
  f.title ILIKE $1 ESCAPE '\'
  OR uc.display_title ILIKE $1 ESCAPE '\'
)
ORDER BY uc.created_at DESC, uc.id DESC
LIMIT $2;
