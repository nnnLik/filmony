-- name: GetYearRecapSnapshotByUserAndYear :one
SELECT user_id, year, payload, payload_version, is_final, is_hidden
FROM year_recap_snapshot
WHERE user_id = $1 AND year = $2;

-- name: GetLatestYearRecapSnapshotByUser :one
SELECT user_id, year, payload, payload_version, is_final, is_hidden
FROM year_recap_snapshot
WHERE user_id = $1
ORDER BY year DESC
LIMIT 1;

-- name: GetLatestVisibleYearRecapSnapshotByUser :one
SELECT user_id, year, payload, payload_version, is_final, is_hidden
FROM year_recap_snapshot
WHERE user_id = $1 AND is_hidden = false
ORDER BY year DESC
LIMIT 1;

-- name: UpsertYearRecapSnapshotSeed :exec
INSERT INTO year_recap_snapshot (user_id, year, payload, payload_version, computed_at, is_final, is_hidden, library_listed_at)
VALUES ($1, $2, $3, $4, $5, false, $6, $5)
ON CONFLICT (user_id, year) DO UPDATE SET payload = EXCLUDED.payload, is_hidden = EXCLUDED.is_hidden;

-- name: CountYearRecapEligibleFilms :one
SELECT COUNT(*)::int
FROM user_card uc
WHERE uc.user_id = $1
  AND uc.is_planned = false
  AND uc.rating >= 1
  AND uc.created_at >= $2
  AND uc.created_at < $3
  AND uc.film_id IS NOT NULL;

-- name: CountYearRecapRatedCardsByCalendarYear :one
SELECT COUNT(*)::int
FROM user_card
WHERE user_id = $1 AND is_planned IS FALSE AND rating >= 1
  AND EXTRACT(YEAR FROM COALESCE(completed_at, created_at)) = @recap_year::int;

-- name: ListYearRecapTopRatedCardsByCalendarYear :many
SELECT uc.id, uc.film_id, COALESCE(f.title, uc.display_title, ''), f.poster_url, uc.rating, f.year
FROM user_card uc
LEFT JOIN film f ON f.id = uc.film_id
WHERE uc.user_id = $1 AND uc.is_planned IS FALSE AND uc.rating >= 1
  AND EXTRACT(YEAR FROM COALESCE(uc.completed_at, uc.created_at)) = @recap_year::int
ORDER BY uc.rating DESC, uc.id DESC
LIMIT $2;

-- name: DeleteYearRecapSnapshotByUserAndYear :exec
DELETE FROM year_recap_snapshot WHERE user_id = $1 AND year = $2;

-- name: YearRecapSnapshotExists :one
SELECT 1::int
FROM year_recap_snapshot
WHERE user_id = $1 AND year = $2
LIMIT 1;

-- name: ListYearRecapPrecomputeUserIDs :many
SELECT DISTINCT u.id
FROM "user" u
JOIN user_card uc ON uc.user_id = u.id
WHERE uc.is_planned IS FALSE
  AND uc.rating >= 1
  AND COALESCE(uc.completed_at, uc.created_at) >= $1
  AND COALESCE(uc.completed_at, uc.created_at) < $2
ORDER BY u.id ASC;

-- name: ListYearRecapPrecomputeUserIDsWithLimit :many
SELECT DISTINCT u.id
FROM "user" u
JOIN user_card uc ON uc.user_id = u.id
WHERE uc.is_planned IS FALSE
  AND uc.rating >= 1
  AND COALESCE(uc.completed_at, uc.created_at) >= $1
  AND COALESCE(uc.completed_at, uc.created_at) < $2
ORDER BY u.id ASC
LIMIT $3;

-- name: ListYearRecapPrecomputeUserIDsByTelegram :many
SELECT DISTINCT u.id
FROM "user" u
JOIN user_card uc ON uc.user_id = u.id
WHERE uc.is_planned IS FALSE
  AND uc.rating >= 1
  AND COALESCE(uc.completed_at, uc.created_at) >= $1
  AND COALESCE(uc.completed_at, uc.created_at) < $2
  AND u.telegram_user_id = $3
ORDER BY u.id ASC;

-- name: ListYearRecapPrecomputeUserIDsByTelegramWithLimit :many
SELECT DISTINCT u.id
FROM "user" u
JOIN user_card uc ON uc.user_id = u.id
WHERE uc.is_planned IS FALSE
  AND uc.rating >= 1
  AND COALESCE(uc.completed_at, uc.created_at) >= $1
  AND COALESCE(uc.completed_at, uc.created_at) < $2
  AND u.telegram_user_id = $3
ORDER BY u.id ASC
LIMIT $4;
