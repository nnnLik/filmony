-- name: GetFeedPostItemByID :one
SELECT fp.id, fp.user_id, fp.body, fp.image_url, fp.referenced_card_id, fp.source_comment_id, fp.created_at,
       fp.achievement_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
       a.slug, a.title, a.rarity_percent
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
LEFT JOIN achievement a ON a.id = fp.achievement_id
WHERE fp.id = $1;

-- name: GetFeedPostID :one
SELECT id
FROM feed_post
WHERE id = $1;

-- name: GetFeedPostCommentPostID :one
SELECT feed_post_id
FROM feed_post_comment
WHERE id = $1;

-- name: ListFeedPostCommentRoots :many
SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.feed_post_id = $1 AND c.parent_comment_id IS NULL
ORDER BY c.id ASC
LIMIT $2;

-- name: ListFeedPostCommentRootsAfterID :many
SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.feed_post_id = $1 AND c.parent_comment_id IS NULL AND c.id > $2
ORDER BY c.id ASC
LIMIT $3;

-- name: ListFeedPostCommentReplies :many
SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.feed_post_id = $1 AND c.parent_comment_id = $2
ORDER BY c.id ASC
LIMIT $3;

-- name: ListFeedPostCommentRepliesAfterID :many
SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.feed_post_id = $1 AND c.parent_comment_id = $2 AND c.id > $3
ORDER BY c.id ASC
LIMIT $4;

-- name: ListFeedPostCommentsFlat :many
SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.feed_post_id = $1
ORDER BY c.id ASC
LIMIT $2;

-- name: ListFeedPostCommentsFlatAfterID :many
SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.feed_post_id = $1 AND c.id > $2
ORDER BY c.id ASC
LIMIT $3;

-- name: CountFeedPostCommentRepliesByParentIDs :many
SELECT parent_comment_id, COUNT(*)
FROM feed_post_comment
WHERE parent_comment_id = ANY($1::int[])
GROUP BY parent_comment_id;

-- name: GetFeedPostCommentByID :one
SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.id = $1;

-- name: CountFeedPostCommentReplies :one
SELECT COUNT(*)::int
FROM feed_post_comment
WHERE parent_comment_id = $1;

-- name: ListFeedPostCommentsPreview :many
SELECT id, feed_post_id, parent_comment_id, text, created_at,
       user_id, profile_slug, username, first_name, last_name, photo_url, display_name
FROM (
  SELECT c.id, c.feed_post_id, c.parent_comment_id, c.text, c.created_at,
         u.id AS user_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
         ROW_NUMBER() OVER (PARTITION BY c.feed_post_id ORDER BY c.id DESC) AS rn
  FROM feed_post_comment c
  JOIN "user" u ON u.id = c.user_id
  WHERE c.feed_post_id = ANY($1::int[]) AND c.parent_comment_id IS NULL
) t
WHERE rn <= 3
ORDER BY feed_post_id, id DESC;

-- name: CountFeedPostCommentsByPostIDs :many
SELECT feed_post_id, COUNT(*)::int
FROM feed_post_comment
WHERE feed_post_id = ANY($1::int[])
GROUP BY feed_post_id;

-- name: ListInlineMovieCardSnippetsByIDs :many
SELECT uc.id,
       COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), 'Untitled') AS film_title,
       f.year
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
WHERE uc.id = ANY($1::int[]);

-- name: ListReferencedMovieCardSnippetsByIDs :many
SELECT uc.id,
       COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), 'Untitled') AS film_title,
       f.year, f.poster_url,
       uc.display_title, uc.display_cover_url, uc.rating, uc.is_planned,
       g.released, g.background_image
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE uc.id = ANY($1::int[]);

-- name: ListUsersForFeedMentionsByProfileSlugsLower :many
SELECT id, profile_slug, username, first_name, last_name, display_name
FROM "user"
WHERE lower(profile_slug) = ANY($1::text[]);

-- name: ListSourceCardCommentsByIDs :many
SELECT cc.id, COALESCE(cc.text, ''), cc.image_url, cc.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM card_comment cc
JOIN "user" u ON u.id = cc.user_id
WHERE cc.id = ANY($1::int[]);

-- name: ListFeedPostsForCardFeedByIDs :many
SELECT fp.id, fp.user_id, fp.body, fp.image_url, fp.referenced_card_id, fp.source_comment_id, fp.created_at,
       u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
WHERE fp.id = ANY($1::int[]);
