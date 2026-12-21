-- name: GetUserMeProfileByID :one
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM "user"
WHERE id = $1;

-- name: ListUserRatedCardsByFilmIDs :many
SELECT film_id, id
FROM user_card
WHERE user_id = $1
  AND film_id = ANY($2::int[])
  AND is_planned IS FALSE
  AND rating >= 1;

-- name: GetUserTelegramUserIDByID :one
SELECT telegram_user_id
FROM "user"
WHERE id = $1;

-- name: GetUserEngagementRowByID :one
SELECT display_name, first_name, last_name, profile_slug, telegram_user_id
FROM "user"
WHERE id = $1;

-- name: GetUserDigestAuthorRowByID :one
SELECT username, display_name, first_name, last_name, profile_slug
FROM "user"
WHERE id = $1;

-- name: GetUserIDAndUsernameByProfileSlug :one
SELECT id, username
FROM "user"
WHERE profile_slug = $1;
