-- name: ListActiveCollections :many
SELECT id, slug, kind, title, description, season_year, film_count, content_updated_at,
       cover_url, director_kinopoisk_id
FROM collection
WHERE is_active IS TRUE
ORDER BY title ASC, id ASC;

-- name: ListActiveCollectionsByKind :many
SELECT id, slug, kind, title, description, season_year, film_count, content_updated_at,
       cover_url, director_kinopoisk_id
FROM collection
WHERE is_active IS TRUE AND kind = $1
ORDER BY title ASC, id ASC;

-- name: ListCollectionsForFilm :many
SELECT c.id, c.slug, c.kind, c.title, c.description, c.season_year, c.film_count, c.content_updated_at,
       c.cover_url, c.director_kinopoisk_id
FROM collection c
JOIN collection_film cf ON cf.collection_id = c.id
WHERE cf.film_id = $1 AND c.is_active IS TRUE
ORDER BY c.title ASC, c.id ASC;

-- name: GetActiveCollectionBySlug :one
SELECT id, slug, kind, title, description, season_year, film_count, content_updated_at,
       cover_url, director_kinopoisk_id
FROM collection
WHERE slug = $1 AND is_active IS TRUE;

-- name: GetActiveCollectionIDBySlug :one
SELECT id FROM collection WHERE slug = $1 AND is_active IS TRUE;

-- name: GetUserCollectionProgressByUserAndCollection :one
SELECT rated_count, total_count, completed_at
FROM user_collection_progress
WHERE user_id = $1 AND collection_id = $2;

-- name: ListUserCollectionProgressForCollections :many
SELECT collection_id, rated_count, total_count, completed_at
FROM user_collection_progress
WHERE user_id = $1 AND collection_id = ANY($2::int[]);

-- name: CountCollectionFilmsByCollectionID :one
SELECT COUNT(*)::int FROM collection_film WHERE collection_id = $1;

-- name: ListCollectionIDsByFilmID :many
SELECT collection_id FROM collection_film WHERE film_id = $1;

-- name: CountCollectionFilmsForProgress :one
SELECT COUNT(*)::int FROM collection_film WHERE collection_id = $1;

-- name: CountRatedFilmsInCollectionForUser :one
SELECT COUNT(DISTINCT cf.film_id)::int
FROM collection_film cf
JOIN user_card uc ON uc.film_id = cf.film_id
WHERE cf.collection_id = $1
  AND uc.user_id = $2
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1;

-- name: GetUserCollectionProgressCompletedAt :one
SELECT completed_at FROM user_collection_progress
WHERE user_id = $1 AND collection_id = $2;

-- name: UpsertUserCollectionProgress :exec
INSERT INTO user_collection_progress (user_id, collection_id, rated_count, total_count, completed_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, collection_id) DO UPDATE SET
  rated_count = EXCLUDED.rated_count,
  total_count = EXCLUDED.total_count,
  completed_at = EXCLUDED.completed_at;

-- name: ListViewerRatedCardsForFilms :many
SELECT film_id, id, rating FROM user_card
WHERE user_id = $1 AND film_id = ANY($2::int[])
  AND is_planned IS FALSE AND rating >= 1.0 AND film_id IS NOT NULL;

-- name: ListCommunityFilmRatingStats :many
SELECT film_id, AVG(rating), COUNT(*)
FROM user_card
WHERE film_id = ANY($1::int[])
  AND is_planned IS FALSE AND rating >= 1
GROUP BY film_id;

-- name: ListFilmAwardBadgesByFilmIDs :many
SELECT film_id, kind, ceremony_year FROM film_award_badge
WHERE film_id = ANY($1::int[])
ORDER BY ceremony_year, kind;

-- name: ListNextUnratedFilmsInCollection :many
SELECT cf.film_id, cf.sort_order, f.title, f.year, f.poster_url
FROM collection_film cf
JOIN film f ON f.id = cf.film_id
WHERE cf.collection_id = $1
  AND NOT EXISTS (
    SELECT 1 FROM user_card uc
    WHERE uc.user_id = $2 AND uc.film_id = cf.film_id
      AND uc.is_planned IS FALSE AND uc.rating >= 1
  )
ORDER BY cf.sort_order ASC, cf.film_id ASC
LIMIT $3;
