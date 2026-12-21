-- name: GetUserIDByTelegramUserID :one
SELECT id FROM "user" WHERE telegram_user_id = $1;

-- name: GetGateAccessRequestIDByTelegramUserID :one
SELECT id FROM gate_access_request WHERE telegram_user_id = $1;

-- name: UpdateGateAccessRequestProfile :exec
UPDATE gate_access_request
SET username = $2, first_name = $3, last_name = $4, photo_url = $5, language_code = $6, updated_at = now()
WHERE id = $1;

-- name: InsertGateAccessRequest :exec
INSERT INTO gate_access_request (id, telegram_user_id, username, first_name, last_name, photo_url, language_code)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetGateAccessRequestTelegramProfile :one
SELECT telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM gate_access_request WHERE id = $1;

-- name: DeleteGateAccessRequestByID :execrows
DELETE FROM gate_access_request WHERE id = $1;

-- name: GetUserAuthProfileByTelegramUserID :one
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM "user" WHERE telegram_user_id = $1;

-- name: UpdateUserFromTelegramProfile :exec
UPDATE "user"
SET username = $2, first_name = $3, last_name = $4,
    photo_url = CASE WHEN photo_url LIKE 'user_media/avatars/%' THEN photo_url ELSE $5 END,
    language_code = $6, updated_at = now()
WHERE id = $1;

-- name: InsertUserFromTelegramProfile :one
INSERT INTO "user" (id, telegram_user_id, profile_slug, username, first_name, last_name, photo_url, language_code)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, telegram_user_id, username, first_name, last_name, photo_url, language_code;

-- name: GetUserAuthProfileByID :one
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code
FROM "user" WHERE id = $1;
