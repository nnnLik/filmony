-- name: GetUserCardIDByUserAndFilmID :one
SELECT id
FROM user_card
WHERE user_id = $1 AND film_id = $2
LIMIT 1;

-- name: GetUserCardIDByUserAndCatalogItemNonPlanned :one
SELECT id
FROM user_card
WHERE user_id = $1 AND catalog_item_id = $2 AND is_planned IS FALSE
LIMIT 1;

-- name: GetUserCardTitleAnchorByID :one
SELECT film_id, catalog_item_id
FROM user_card
WHERE id = $1;

-- name: UserCardExistsByID :one
SELECT 1::int
FROM user_card
WHERE id = $1;

-- name: GetCardCommentCardIDByCommentID :one
SELECT card_id
FROM card_comment
WHERE id = $1;

-- name: GetCardCommentByID :one
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.id = $1;

-- name: CountCardCommentReplies :one
SELECT COUNT(*)::int
FROM card_comment
WHERE parent_comment_id = $1;

-- name: ListCardCommentsRoots :many
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.card_id = $1 AND cc.parent_comment_id IS NULL
ORDER BY cc.id ASC
LIMIT $2;

-- name: ListCardCommentsRootsAfterID :many
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.card_id = $1 AND cc.parent_comment_id IS NULL AND cc.id > $2
ORDER BY cc.id ASC
LIMIT $3;

-- name: ListCardCommentsReplies :many
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.card_id = $1 AND cc.parent_comment_id = $2
ORDER BY cc.id ASC
LIMIT $3;

-- name: ListCardCommentsRepliesAfterID :many
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.card_id = $1 AND cc.parent_comment_id = $2 AND cc.id > $3
ORDER BY cc.id ASC
LIMIT $4;

-- name: ListCardCommentsFlat :many
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.card_id = $1
ORDER BY cc.id ASC
LIMIT $2;

-- name: ListCardCommentsFlatAfterID :many
SELECT cc.id, cc.card_id, cc.parent_comment_id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.card_id = $1 AND cc.id > $2
ORDER BY cc.id ASC
LIMIT $3;

-- name: ListUserCardsForHydrateByIDs :many
SELECT uc.id, uc.user_id, uc.provider, uc.company, uc.mood_before, uc.mood_after, uc.watch_note,
       uc.external_id, uc.display_title, uc.display_cover_url, uc.display_summary, uc.source_url, uc.audio_url,
       uc.film_id, f.kinopoisk_id, f.genres, f.primary_director_kinopoisk_id, f.primary_director_name,
       f.title, f.year, f.poster_url, f.short_description, f.description,
       uc.catalog_item_id, g.released, g.background_image, g.description, uc.rating, uc.is_favorite, uc.is_planned, uc.user_card_category_id,
       u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE uc.id = ANY($1::int[]);

-- name: ListUserCardCategoryNamesByIDs :many
SELECT id, name
FROM user_card_category
WHERE id = ANY($1::int[]);

-- name: ListWatchedPickerByUser :many
SELECT uc.id, COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), 'Untitled') AS film_title, f.year
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
ORDER BY uc.completed_at DESC NULLS LAST, uc.id DESC
LIMIT $2;

-- name: ListWatchedPickerByUserWithQuery :many
SELECT uc.id, COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), 'Untitled') AS film_title, f.year
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
  AND (f.title ILIKE $2 ESCAPE '\' OR uc.display_title ILIKE $2 ESCAPE '\')
ORDER BY uc.completed_at DESC NULLS LAST, uc.id DESC
LIMIT $3;

-- name: ListFollowingRatingsByFilmID :many
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
JOIN user_subscription us ON us.following_user_id = u.id AND us.follower_user_id = $1
WHERE uc.film_id = $2
  AND uc.user_id != $1
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
ORDER BY uc.rating DESC, uc.id DESC
LIMIT 5;

-- name: ListFollowingRatingsByCatalogItemID :many
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
JOIN user_subscription us ON us.following_user_id = u.id AND us.follower_user_id = $1
WHERE uc.catalog_item_id = $2
  AND uc.user_id != $1
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
ORDER BY uc.rating DESC, uc.id DESC
LIMIT 5;

-- name: ListFollowingRatingsByFilmOrCatalog :many
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
JOIN user_subscription us ON us.following_user_id = u.id AND us.follower_user_id = $1
WHERE (uc.film_id = $2 OR uc.catalog_item_id = $3)
  AND uc.user_id != $1
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
ORDER BY uc.rating DESC, uc.id DESC
LIMIT 5;

-- name: ListViewerUserCardsForFollowingByFilmID :many
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
WHERE uc.film_id = $2 AND uc.user_id = $1
ORDER BY uc.id DESC;

-- name: ListViewerUserCardsForFollowingByCatalogItemID :many
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
WHERE uc.catalog_item_id = $2 AND uc.user_id = $1
ORDER BY uc.id DESC;

-- name: ListViewerUserCardsForFollowingByFilmOrCatalog :many
SELECT u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       uc.id, uc.rating, uc.is_planned
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
WHERE (uc.film_id = $2 OR uc.catalog_item_id = $3) AND uc.user_id = $1
ORDER BY uc.id DESC;

-- name: CountCardCommentsByCardIDs :many
SELECT card_id, COUNT(*)::int
FROM card_comment
WHERE card_id = ANY($1::int[])
GROUP BY card_id;

-- name: ListCardTagsByCardIDsOrdered :many
SELECT card_id, tag
FROM card_tag
WHERE card_id = ANY($1::int[])
ORDER BY card_id, tag;

-- name: DeleteCardTagsByCardID :exec
DELETE FROM card_tag
WHERE card_id = $1;

-- name: InsertCardTag :exec
INSERT INTO card_tag (card_id, tag)
VALUES ($1, $2);
