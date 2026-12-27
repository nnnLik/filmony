-- name: GetProfileCountsByUserID :one
SELECT
  (SELECT COUNT(*)::int FROM user_card uc WHERE uc.user_id = $1 AND uc.is_planned IS FALSE),
  (SELECT COUNT(*)::int FROM watchlist_entry we WHERE we.user_id = $1),
  (SELECT COUNT(*)::int FROM user_card uc WHERE uc.user_id = $1 AND uc.is_favorite IS TRUE),
  (SELECT COUNT(*)::int FROM "user" u);

-- name: GetUserProfileRowByID :one
SELECT id, profile_slug, username, first_name, last_name, photo_url, display_name
FROM "user"
WHERE id = $1;

-- name: UserExistsByID :one
SELECT 1::integer AS ok
FROM "user"
WHERE id = $1;

-- name: CountUsersExcept :one
SELECT COUNT(*)::int
FROM "user"
WHERE id <> $1;

-- name: ListUsersExceptForSubscriptions :many
SELECT id, profile_slug, username, first_name, last_name, photo_url, display_name
FROM "user"
WHERE id <> $1
ORDER BY profile_slug ASC;

-- name: ListUsersExceptForTastePeers :many
SELECT id, profile_slug, display_name, photo_url
FROM "user"
WHERE id <> $1;

-- name: ListMovieCardTagStatsByUser :many
SELECT t.tag, COUNT(*)::int
FROM card_tag t
JOIN user_card c ON c.id = t.card_id
WHERE c.user_id = $1
GROUP BY t.tag
ORDER BY COUNT(*) DESC, t.tag ASC
LIMIT $2;

-- name: ListUserCardCategoriesByUser :many
SELECT id, name, created_at
FROM user_card_category
WHERE user_id = $1
ORDER BY name ASC, id ASC;

-- name: UserCardCategoryOwnedByUser :one
SELECT 1::int
FROM user_card_category
WHERE id = $1 AND user_id = $2;

-- name: InsertUserCardCategory :one
INSERT INTO user_card_category (user_id, name)
VALUES ($1, $2)
RETURNING id, name, created_at;

-- name: ListActivityDistributionByUser :many
SELECT (COALESCE(uc.completed_at, uc.created_at) AT TIME ZONE 'UTC')::date AS day, COUNT(*)::int
FROM user_card uc
WHERE uc.user_id = $1
  AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3
GROUP BY day
ORDER BY day;

-- name: ListActivityDistributionByUserAndCategory :many
SELECT (COALESCE(uc.completed_at, uc.created_at) AT TIME ZONE 'UTC')::date AS day, COUNT(*)::int
FROM user_card uc
WHERE uc.user_id = $1
  AND uc.is_planned IS FALSE
  AND COALESCE(uc.completed_at, uc.created_at) >= $2
  AND COALESCE(uc.completed_at, uc.created_at) < $3
  AND uc.user_card_category_id = $4
GROUP BY day
ORDER BY day;

-- name: ListProfileFeedPostsByUser :many
SELECT fp.id, fp.user_id, fp.body, fp.image_url, fp.referenced_card_id, fp.source_comment_id, fp.created_at,
       fp.achievement_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
WHERE fp.user_id = $1
ORDER BY fp.created_at DESC, fp.id DESC
LIMIT $2;

-- name: ListProfileFeedPostsByUserBeforeCursor :many
SELECT fp.id, fp.user_id, fp.body, fp.image_url, fp.referenced_card_id, fp.source_comment_id, fp.created_at,
       fp.achievement_id, u.profile_slug, u.username, u.first_name, u.last_name, u.photo_url, u.display_name
FROM feed_post fp
JOIN "user" u ON u.id = fp.user_id
WHERE fp.user_id = $1
  AND (fp.created_at < $2 OR (fp.created_at = $2 AND fp.id < $3))
ORDER BY fp.created_at DESC, fp.id DESC
LIMIT $4;

-- name: ListExportUserCardsByUser :many
SELECT uc.id, uc.provider, uc.external_id, uc.film_id, f.kinopoisk_id, f.genres,
       f.primary_director_kinopoisk_id, f.primary_director_name, f.title, f.year, f.poster_url,
       uc.catalog_item_id, uc.display_title, uc.display_cover_url, uc.rating, uc.company,
       uc.mood_before, uc.mood_after, uc.watch_note, uc.is_favorite, uc.user_card_category_id,
       uc.audio_url, uc.completed_at, uc.favorite_marked_at, g.released, g.background_image, uc.updated_at
FROM user_card uc
LEFT JOIN catalog_item ci ON ci.id = uc.catalog_item_id
LEFT JOIN film f ON f.id = COALESCE(uc.film_id, ci.film_id)
LEFT JOIN game g ON g.id = ci.game_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
ORDER BY uc.id DESC;

-- name: ListYearRecapLibrarySnapshots :many
SELECT year, is_hidden, library_listed_at, computed_at
FROM year_recap_snapshot
WHERE user_id = $1
ORDER BY year DESC;

-- name: ListTastePeerCardSnapsByUser :many
SELECT film_id, catalog_item_id, rating, COALESCE(is_favorite, false)
FROM user_card
WHERE user_id = $1 AND is_planned IS FALSE AND rating >= 1;

-- name: ListWatchlistEntriesByUser :many
SELECT we.id, we.card_id, we.provider_meta, we.watch_tag, we.watch_with_user_id, we.watch_with_user_ids, we.created_at
FROM watchlist_entry we
WHERE we.user_id = $1
ORDER BY we.created_at DESC, we.id DESC
LIMIT $2;

-- name: ListWatchlistEntriesByUserBeforeCursor :many
SELECT we.id, we.card_id, we.provider_meta, we.watch_tag, we.watch_with_user_id, we.watch_with_user_ids, we.created_at
FROM watchlist_entry we
WHERE we.user_id = $1
  AND (we.created_at < $2 OR (we.created_at = $2 AND we.id < $3))
ORDER BY we.created_at DESC, we.id DESC
LIMIT $4;

-- name: GetWatchlistEntryByUserAndID :one
SELECT we.id, we.card_id, we.provider_meta, we.watch_tag, we.watch_with_user_id, we.watch_with_user_ids, we.created_at
FROM watchlist_entry we
WHERE we.user_id = $1 AND we.id = $2;

-- name: ListProfileShowcaseFilmIDs :many
SELECT film_id FROM user_profile_showcase
WHERE user_id = $1
ORDER BY sort_order ASC;

-- name: DeleteProfileShowcaseForUser :exec
DELETE FROM user_profile_showcase WHERE user_id = $1;

-- name: InsertProfileShowcaseFilm :exec
INSERT INTO user_profile_showcase (user_id, film_id, sort_order)
VALUES ($1, $2, $3);

-- name: CountViewerRatedFilmsAmongIDs :one
SELECT COUNT(DISTINCT film_id)::int
FROM user_card
WHERE user_id = $1
  AND film_id = ANY($2::int[])
  AND is_planned IS FALSE
  AND rating >= 1
  AND film_id IS NOT NULL;

-- name: ListShowcaseFilmsByUserID :many
SELECT s.sort_order, f.id, f.title, f.year, f.poster_url
FROM user_profile_showcase s
JOIN film f ON f.id = s.film_id
WHERE s.user_id = $1
ORDER BY s.sort_order ASC;
