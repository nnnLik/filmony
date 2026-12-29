-- name: ListFilmPalettesByIDs :many
SELECT id, palette_dominant, palette_accent, palette_muted, poster_url
FROM film
WHERE id = ANY($1::int[]);

-- name: UpdateFilmPalette :exec
UPDATE film
SET palette_dominant = $2, palette_accent = $3, palette_muted = $4
WHERE id = $1;

-- name: GetFilmPaletteByID :one
SELECT id, poster_url, palette_dominant, palette_accent, palette_muted
FROM film
WHERE id = $1;
