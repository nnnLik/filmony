-- name: ListGateAccessRequestsOrdered :many
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code,
       cool_requested_at, created_at
FROM gate_access_request
ORDER BY created_at ASC;

-- name: GetGateAccessRequestByID :one
SELECT id, telegram_user_id, username, first_name, last_name, photo_url, language_code, cool_requested_at
FROM gate_access_request
WHERE id = $1;
