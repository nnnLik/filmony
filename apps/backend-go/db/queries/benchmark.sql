-- name: GetBenchmarkRatedUserCardSample :one
SELECT uc.id, uc.film_id, uc.catalog_item_id
FROM user_card uc
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE AND uc.rating >= 1
LIMIT 1;

-- name: GetBenchmarkFilmFromUserRatedCard :one
SELECT f.id, f.kinopoisk_id, f.primary_director_kinopoisk_id, f.franchise_key
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE uc.user_id = $1 AND uc.rating >= 1
LIMIT 1;

-- name: GetBenchmarkFirstGenreFromUserRatedFilm :one
SELECT f.genres[1]
FROM film f
JOIN user_card uc ON uc.film_id = f.id
WHERE uc.user_id = $1 AND f.genres IS NOT NULL AND cardinality(f.genres) > 0
LIMIT 1;

-- name: GetLatestFeedPostIDByUser :one
SELECT id
FROM feed_post
WHERE user_id = $1
ORDER BY id DESC
LIMIT 1;

-- name: GetFirstActiveCollectionSlug :one
SELECT slug
FROM collection
WHERE is_active IS TRUE
ORDER BY id
LIMIT 1;

-- name: GetBenchmarkActorKinopoiskIDForUser :one
SELECT p.kinopoisk_id
FROM person p
JOIN film_actor fa ON fa.person_id = p.id
JOIN user_card uc ON uc.film_id = fa.film_id
WHERE uc.user_id = $1
LIMIT 1;

-- name: GetLatestPersonalDigestWeekPeriodKey :one
SELECT period_key
FROM personal_digest_delivery_state
WHERE user_id = $1 AND period = 'week'
ORDER BY period_key DESC
LIMIT 1;

-- name: GetLatestTasteQuizSessionIDForUser :one
SELECT id
FROM taste_quiz_session
WHERE owner_user_id = $1 OR guesser_user_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: GetLatestTasteQuizInviteTokenForOwner :one
SELECT token
FROM taste_quiz_invite
WHERE owner_user_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: GetLatestUserCardCommentIDForUser :one
SELECT c.id
FROM card_comment c
JOIN user_card uc ON uc.id = c.card_id
WHERE uc.user_id = $1
ORDER BY c.id DESC
LIMIT 1;

-- name: GetLatestFeedPostCommentID :one
SELECT id
FROM feed_post_comment
WHERE feed_post_id = $1
ORDER BY id DESC
LIMIT 1;

-- name: GetBenchmarkCatalogItemIDForUser :one
SELECT ci.id
FROM catalog_item ci
JOIN user_card uc ON uc.catalog_item_id = ci.id
WHERE uc.user_id = $1
LIMIT 1;
