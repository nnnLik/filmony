-- name: GetUserDeveloperModeEnabled :one
SELECT enabled
FROM user_developer_mode
WHERE user_id = $1;
