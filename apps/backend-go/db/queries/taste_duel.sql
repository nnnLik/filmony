-- name: GetUserTasteDuelEnabled :one
SELECT enabled
FROM user_taste_duel
WHERE user_id = $1;

-- name: UpsertUserTasteDuel :exec
INSERT INTO user_taste_duel (user_id, enabled, updated_at)
VALUES ($1, $2, now())
ON CONFLICT (user_id) DO UPDATE SET
    enabled = EXCLUDED.enabled,
    updated_at = now();

-- name: ListTasteDuelCardsByUser :many
SELECT
    uc.id,
    uc.film_id,
    uc.catalog_item_id,
    uc.rating,
    COALESCE(uc.is_favorite, false) AS is_favorite,
    COALESCE(NULLIF(f.title, ''), NULLIF(uc.display_title, ''), '')::text AS title,
    COALESCE(f.poster_url, uc.display_cover_url, '')::text AS poster_url,
    f.palette_dominant,
    f.palette_accent,
    f.palette_muted
FROM user_card uc
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE
ORDER BY uc.id;
