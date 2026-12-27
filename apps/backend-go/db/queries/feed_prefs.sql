-- name: MediaRSSSourceExistsBySlug :one
SELECT EXISTS(SELECT 1 FROM media_rss_source WHERE slug = $1) AS exists;

-- name: InsertHiddenFeedSource :exec
INSERT INTO user_hidden_feed_source (user_id, source_slug)
VALUES ($1, $2)
ON CONFLICT (user_id, source_slug) DO NOTHING;

-- name: MediaNewsClusterExists :one
SELECT EXISTS(SELECT 1 FROM media_news_cluster WHERE id = $1) AS exists;

-- name: InsertFeedDismissal :exec
INSERT INTO user_feed_dismissal (user_id, target_type, target_id)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, target_type, target_id) DO NOTHING;

-- name: UpsertTrailerReminder :exec
INSERT INTO user_trailer_reminder (user_id, film_id)
VALUES ($1, $2)
ON CONFLICT (user_id, film_id) DO UPDATE SET created_at = now();

-- name: FilmExistsByID :one
SELECT EXISTS(SELECT 1 FROM film WHERE id = $1) AS exists;
