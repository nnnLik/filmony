-- name: GetWatchlistEntryIDByUserAndCardID :one
SELECT id
FROM watchlist_entry
WHERE user_id = $1 AND card_id = $2
LIMIT 1;

-- name: GetWatchlistEntryByUserAndCardID :one
SELECT id, watch_with_user_ids
FROM watchlist_entry
WHERE user_id = $1 AND card_id = $2
LIMIT 1;

-- name: GetCatalogItemProviderExternalFilmByID :one
SELECT provider, external_id, film_id
FROM catalog_item
WHERE id = $1;

-- name: GetFilmTitlePosterByID :one
SELECT title, poster_url
FROM film
WHERE id = $1;

-- name: GetFilmByKinopoiskID :one
SELECT id, title, poster_url
FROM film
WHERE kinopoisk_id = $1;

-- name: ListDistinctMeaningfulRatedFilmIDsForUsers :many
SELECT DISTINCT film_id
FROM user_card
WHERE user_id = ANY($1::uuid[])
  AND film_id = ANY($2::int[])
  AND is_planned IS FALSE
  AND rating >= 1.0;

-- name: DeleteWatchlistEntriesForUserAndCardIDs :exec
DELETE FROM watchlist_entry
WHERE user_id = $1
  AND card_id = ANY($2::text[]);

-- name: ListCatalogItemIDStringsByFilmID :many
SELECT id::text
FROM catalog_item
WHERE film_id = $1;

-- name: InsertWatchlistEntry :one
INSERT INTO watchlist_entry (user_id, card_id, provider_meta, watch_tag, watch_with_user_ids)
VALUES ($1, $2, $3::json, $4, $5::json)
RETURNING id;

-- name: GetFilmKinopoiskIDTitlePosterByID :one
SELECT kinopoisk_id, title, poster_url
FROM film
WHERE id = $1;

-- name: GetCatalogItemByRawgExternalID :one
SELECT id, film_id
FROM catalog_item
WHERE provider = 'rawg' AND external_id = $1;

-- name: GetFirstUserCardCategoryID :one
SELECT id
FROM user_card_category
WHERE user_id = $1
ORDER BY id
LIMIT 1;

-- name: InsertDefaultUserCardCategory :one
INSERT INTO user_card_category (user_id, name) VALUES ($1, 'Основная')
RETURNING id;

-- name: GetRatedUserCardMarkerByFilmID :one
SELECT 1::int AS marker
FROM user_card
WHERE user_id = $1 AND film_id = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1;

-- name: GetRatedUserCardMarkerByCatalogItemID :one
SELECT 1::int AS marker
FROM user_card
WHERE user_id = $1 AND catalog_item_id = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1;

-- name: GetRatedUserCardMarkerBySourceURL :one
SELECT 1::int AS marker
FROM user_card
WHERE user_id = $1 AND source_url = $2 AND is_planned IS FALSE AND rating >= 1
LIMIT 1;

-- name: GetRatedUserCardMarkerByProviderExternalID :one
SELECT 1::int AS marker
FROM user_card
WHERE user_id = $1 AND provider = $2 AND external_id = $3 AND is_planned IS FALSE AND rating >= 1
LIMIT 1;

-- name: UpdatePlannedUserCardMeta :exec
UPDATE user_card SET
  company = $2,
  user_card_category_id = $3,
  watch_note = $4,
  updated_at = now()
WHERE id = $1;

-- name: UpdateWatchlistEntrySocial :exec
UPDATE watchlist_entry SET
  watch_tag = COALESCE(NULLIF($3, ''), watch_tag),
  watch_with_user_ids = $4::json,
  updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: InsertPlannedUserCard :one
INSERT INTO user_card (
  user_id, film_id, catalog_item_id, provider, user_card_category_id,
  rating, company, mood_before, mood_after, watch_note, external_id,
  display_title, display_cover_url, source_url, is_planned
) VALUES (
  $1, $2, $3, $4, $5,
  0, $6, 'relax', 'relax', $7, $8,
  $9, $10, $11, TRUE
)
RETURNING id;

-- name: GetPlannedUserCardIDByFilmID :one
SELECT id
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND film_id = $2
LIMIT 1;

-- name: GetPlannedUserCardIDByCatalogItemID :one
SELECT id
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND catalog_item_id = $2
LIMIT 1;

-- name: GetPlannedUserCardIDBySourceURL :one
SELECT id
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND source_url = $2
LIMIT 1;

-- name: GetPlannedUserCardIDByProviderExternalID :one
SELECT id
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = $2 AND external_id = $3
LIMIT 1;

-- name: GetPlannedUserCardFieldsByFilmOrCatalog :one
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND (film_id = $2 OR catalog_item_id = $3)
ORDER BY CASE WHEN film_id = $2 THEN 0 ELSE 1 END
LIMIT 1;

-- name: GetPlannedUserCardFieldsByFilmID :one
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND film_id = $2;

-- name: GetPlannedUserCardFieldsByCatalogItemID :one
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND catalog_item_id = $2;

-- name: GetPlannedUserCardFieldsByKinopoiskExternal :one
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = 'kinopoisk' AND external_id = $2;

-- name: GetPlannedUserCardFieldsByRawgExternal :one
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = 'rawg' AND external_id = $2;

-- name: GetPlannedUserCardFieldsBySourceURL :one
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND source_url = $2;

-- name: GetPlannedUserCardFieldsByYoutubeExternal :one
SELECT id, company, user_card_category_id, watch_note
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE AND provider = 'youtube' AND external_id = $2;

-- name: ListOtherUserIDsExcept :many
SELECT id
FROM "user"
WHERE id <> $1;

-- name: ListOverlappingWatchlistEntries :many
SELECT we.id, we.card_id, we.watch_tag, we.watch_with_user_id, we.watch_with_user_ids
FROM watchlist_entry we
WHERE we.user_id = $1
  AND we.card_id IN (
    SELECT DISTINCT card_id FROM watchlist_entry WHERE user_id = ANY($2::uuid[])
  )
ORDER BY we.created_at DESC, we.id DESC
LIMIT $3;

-- name: ListWatchlistPartnersByCardIDs :many
SELECT we.card_id, u.id, u.profile_slug, u.display_name, u.photo_url
FROM watchlist_entry we
JOIN "user" u ON u.id = we.user_id
WHERE we.user_id = ANY($1::uuid[]) AND we.card_id = ANY($2::text[])
ORDER BY u.display_name NULLS LAST, u.profile_slug;

-- name: ListPlannedUserCardLookupKeys :many
SELECT id, provider, external_id, source_url
FROM user_card
WHERE user_id = $1 AND is_planned IS TRUE;

-- name: ListPlannedUserCardMetaByCardIDs :many
SELECT id, company, watch_note
FROM user_card
WHERE user_id = $1 AND id = ANY($2::int[]) AND is_planned IS TRUE;

-- name: ListFilmsByKinopoiskIDs :many
SELECT kinopoisk_id, id, title, poster_url
FROM film
WHERE kinopoisk_id = ANY($1::int[]);
