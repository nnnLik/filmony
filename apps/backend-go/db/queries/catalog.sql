-- name: GetCatalogItemLinks :one
SELECT provider, external_id, film_id, game_id
FROM catalog_item
WHERE id = $1;

-- name: GetFilmCatalogDetailByID :one
SELECT title, year, poster_url, short_description, description, genres
FROM film
WHERE id = $1;

-- name: GetGameCatalogDetailByID :one
SELECT name, released, background_image, description
FROM game
WHERE id = $1;

-- name: GetCatalogCommunityRatingStatsForFilm :one
SELECT
  (CASE WHEN COUNT(*) > 0 THEN AVG(rating) ELSE 0 END)::float8 AS avg_rating,
  COUNT(*) AS ratings_count
FROM user_card
WHERE film_id = $1 AND is_planned IS FALSE AND rating >= 1;

-- name: ListCardTagsByCardIDs :many
SELECT card_id, tag
FROM card_tag
WHERE card_id = ANY($1::int[])
ORDER BY card_id, tag;

-- name: GetGameRawgIDAndDescription :one
SELECT rawg_id, description
FROM game
WHERE id = $1;

-- name: UpdateGameDescription :exec
UPDATE game SET description = $2 WHERE id = $1;

-- name: GetCatalogItemGameID :one
SELECT game_id
FROM catalog_item
WHERE id = $1;

-- name: GetGameIDByUserCardID :one
SELECT ci.game_id
FROM user_card uc
JOIN catalog_item ci ON ci.id = uc.catalog_item_id
WHERE uc.id = $1;

-- name: GetGameBackgroundImageForCatalogItem :one
SELECT g.background_image
FROM catalog_item ci
LEFT JOIN game g ON g.id = ci.game_id
WHERE ci.id = $1;

-- name: ListLocalFilmsByTitlePattern :many
SELECT f.id, f.kinopoisk_id, f.title, f.year, f.poster_url, f.short_description,
       ci.id AS catalog_item_id
FROM film f
LEFT JOIN catalog_item ci ON ci.provider = 'kinopoisk' AND ci.external_id = f.kinopoisk_id::text
WHERE f.title ILIKE $1 ESCAPE '\'
ORDER BY f.title ASC
LIMIT $2;

-- name: UpsertFilmFromKinopoiskSearch :one
INSERT INTO film (kinopoisk_id, title, year, poster_url, genres, countries, short_description, description)
VALUES ($1, $2, $3, $4, '{}', '{}', $5, NULL)
ON CONFLICT (kinopoisk_id) DO UPDATE SET
  title = EXCLUDED.title,
  year = COALESCE(EXCLUDED.year, film.year),
  poster_url = COALESCE(EXCLUDED.poster_url, film.poster_url),
  short_description = COALESCE(EXCLUDED.short_description, film.short_description)
RETURNING id, kinopoisk_id, title, poster_url;

-- name: UpsertKinopoiskCatalogItem :one
INSERT INTO catalog_item (provider, external_id, film_id, game_id)
VALUES ('kinopoisk', $1, $2, NULL)
ON CONFLICT ON CONSTRAINT uq_catalog_item_provider_external DO UPDATE SET film_id = EXCLUDED.film_id
RETURNING id;

-- name: ListLocalGamesByNamePattern :many
SELECT id, rawg_id, name, released, background_image
FROM game
WHERE name ILIKE $1 ESCAPE '\'
   OR (name_original IS NOT NULL AND name_original ILIKE $1 ESCAPE '\')
   OR (slug IS NOT NULL AND slug ILIKE $1 ESCAPE '\')
ORDER BY name ASC NULLS LAST, rawg_id ASC
LIMIT $2;

-- name: UpsertGameFromRAWGListItem :one
INSERT INTO game (rawg_id, slug, name, released, background_image)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (rawg_id) DO UPDATE SET
  slug = COALESCE(EXCLUDED.slug, game.slug),
  name = COALESCE(EXCLUDED.name, game.name),
  released = COALESCE(EXCLUDED.released, game.released),
  background_image = COALESCE(EXCLUDED.background_image, game.background_image)
RETURNING id;

-- name: UpsertRAWGCatalogItem :one
INSERT INTO catalog_item (provider, external_id, film_id, game_id)
VALUES ('rawg', $1, NULL, $2)
ON CONFLICT ON CONSTRAINT uq_catalog_item_provider_external DO UPDATE SET game_id = EXCLUDED.game_id
RETURNING id;

-- name: ListFollowingRatersPreviewByFilmIDs :many
SELECT uc.film_id, u.id AS user_id, u.photo_url, uc.rating
FROM user_card uc
JOIN "user" u ON u.id = uc.user_id
JOIN user_subscription us ON us.following_user_id = u.id AND us.follower_user_id = $1
WHERE uc.film_id = ANY($2::int[])
  AND uc.user_id != $1
  AND uc.is_planned IS FALSE
  AND uc.rating >= 1
ORDER BY uc.film_id ASC, uc.rating DESC, uc.id DESC;
