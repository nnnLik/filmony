-- name: GetMediaNewsClusterID :one
SELECT id
FROM media_news_cluster
WHERE id = $1;

-- name: GetMediaNewsCommentClusterID :one
SELECT media_news_id
FROM media_news_comment
WHERE id = $1;

-- name: ListMediaNewsCommentRoots :many
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.media_news_id = $1 AND c.parent_comment_id IS NULL
ORDER BY c.id ASC
LIMIT $2;

-- name: ListMediaNewsCommentRootsAfterID :many
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.media_news_id = $1 AND c.parent_comment_id IS NULL AND c.id > $2
ORDER BY c.id ASC
LIMIT $3;

-- name: ListMediaNewsCommentReplies :many
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.media_news_id = $1 AND c.parent_comment_id = $2
ORDER BY c.id ASC
LIMIT $3;

-- name: ListMediaNewsCommentRepliesAfterID :many
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.media_news_id = $1 AND c.parent_comment_id = $2 AND c.id > $3
ORDER BY c.id ASC
LIMIT $4;

-- name: ListMediaNewsCommentsFlat :many
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.media_news_id = $1
ORDER BY c.id ASC
LIMIT $2;

-- name: ListMediaNewsCommentsFlatAfterID :many
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.media_news_id = $1 AND c.id > $2
ORDER BY c.id ASC
LIMIT $3;

-- name: CountMediaNewsCommentRepliesByParentIDs :many
SELECT parent_comment_id, COUNT(*)
FROM media_news_comment
WHERE parent_comment_id = ANY($1::int[])
GROUP BY parent_comment_id;

-- name: GetMediaNewsCommentByID :one
SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
       u.id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM media_news_comment c
JOIN "user" u ON u.id = c.user_id
WHERE c.id = $1;

-- name: CountMediaNewsCommentReplies :one
SELECT COUNT(*)::int
FROM media_news_comment
WHERE parent_comment_id = $1;

-- name: ListHydratedMediaNewsClustersByIDs :many
SELECT c.id, c.sort_at, c.canonical_title, c.canonical_link, c.primary_image_url, s.slug, c.primary_source_id
FROM media_news_cluster c
JOIN media_rss_source s ON s.id = c.primary_source_id
WHERE c.id = ANY($1::int[]);

-- name: GetMediaNewsClusterPrimarySourceSummary :one
SELECT i.summary
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1 AND i.source_id = $2
LIMIT 1;

-- name: GetMediaNewsClusterAnySummary :one
SELECT i.summary
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1
LIMIT 1;

-- name: CountMediaNewsCommentsByClusterIDs :many
SELECT media_news_id, COUNT(*)::int
FROM media_news_comment
WHERE media_news_id = ANY($1::int[])
GROUP BY media_news_id;

-- name: ListMediaNewsCommentsPreview :many
SELECT id, media_news_id, parent_comment_id, text, created_at,
       user_id, profile_slug, username, first_name, last_name, photo_url, display_name
FROM (
  SELECT c.id, c.media_news_id, c.parent_comment_id, c.text, c.created_at,
         u.id AS user_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name,
         ROW_NUMBER() OVER (PARTITION BY c.media_news_id ORDER BY c.id DESC) AS rn
  FROM media_news_comment c
  JOIN "user" u ON u.id = c.user_id
  WHERE c.media_news_id = ANY($1::int[]) AND c.parent_comment_id IS NULL
) t
WHERE rn <= 3
ORDER BY media_news_id, id DESC;

-- name: ListEnabledMediaRSSSources :many
SELECT id, slug, feed_url, enabled, etag, last_modified, backoff_until
FROM media_rss_source
WHERE enabled = true
ORDER BY id;

-- name: TouchMediaRSSSourceLastPolled :exec
UPDATE media_rss_source SET last_polled_at = now() WHERE id = $1;

-- name: UpdateMediaRSSSourceAfterSuccessfulPoll :exec
UPDATE media_rss_source
SET etag = $2,
    last_modified = $3,
    last_polled_at = now(),
    last_success_at = now(),
    last_error = NULL,
    backoff_until = NULL
WHERE id = $1;

-- name: UpdateMediaRSSSourceErrorWithBackoff :exec
UPDATE media_rss_source
SET last_error = $2,
    last_polled_at = now(),
    backoff_until = now() + interval '45 minutes'
WHERE id = $1;

-- name: UpdateMediaRSSSourceError :exec
UPDATE media_rss_source
SET last_error = $2,
    last_polled_at = now()
WHERE id = $1;

-- name: InsertMediaNewsItem :one
INSERT INTO media_news_item (source_id, guid, title, summary, link, image_url, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (source_id, guid) DO NOTHING
RETURNING id;

-- name: InsertMediaNewsClusterMember :exec
INSERT INTO media_news_cluster_member (cluster_id, item_id)
VALUES ($1, $2)
ON CONFLICT (item_id) DO NOTHING;

-- name: ListMediaNewsClusterIDsInSortAtWindow :many
SELECT id
FROM media_news_cluster
WHERE sort_at >= $1 AND sort_at <= $2
ORDER BY id;

-- name: ListMediaNewsClusterMemberTitles :many
SELECT i.title
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1;

-- name: InsertMediaNewsCluster :one
INSERT INTO media_news_cluster (sort_at, canonical_title, canonical_link, primary_image_url, primary_source_id)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: GetMediaNewsCanonicalClusterMember :one
SELECT i.title, i.link, i.image_url, i.source_id, i.published_at
FROM media_news_cluster_member m
JOIN media_news_item i ON i.id = m.item_id
WHERE m.cluster_id = $1
ORDER BY CASE WHEN i.image_url IS NOT NULL AND btrim(i.image_url) <> '' THEN 0 ELSE 1 END,
         i.published_at ASC,
         i.id ASC
LIMIT 1;

-- name: UpdateMediaNewsClusterCanonical :exec
UPDATE media_news_cluster
SET sort_at = $2,
    canonical_title = $3,
    canonical_link = $4,
    primary_image_url = $5,
    primary_source_id = $6
WHERE id = $1;
