-- name: GetTasteQuizSessionByID :one
SELECT id, guesser_user_id, owner_user_id, status, round_points, started_at, finished_at
FROM taste_quiz_session
WHERE id = $1;

-- name: ListTasteQuizSessionCardsBySessionID :many
SELECT
    id,
    card_id,
    order_index,
    snapshot_title,
    snapshot_poster_url,
    snapshot_company,
    snapshot_mood_before,
    snapshot_owner_rating,
    snapshot_mood_after,
    snapshot_watch_note,
    guess_rating,
    points,
    verdict_key,
    answered_at
FROM taste_quiz_session_card
WHERE session_id = $1
ORDER BY order_index ASC;

-- name: ListTasteQuizKnowledgeToThem :many
SELECT p.points_sum, p.attempts, u.id, u.profile_slug, u.display_name, u.photo_url
FROM taste_quiz_pair_progress p
JOIN "user" u ON u.id = p.owner_user_id
WHERE p.attempts > 0 AND p.guesser_user_id = $1
ORDER BY (p.points_sum * 100.0 / p.attempts) DESC, p.points_sum DESC, u.id DESC
LIMIT $2;

-- name: ListTasteQuizKnowledgeToThemAfterCursor :many
SELECT p.points_sum, p.attempts, u.id, u.profile_slug, u.display_name, u.photo_url
FROM taste_quiz_pair_progress p
JOIN "user" u ON u.id = p.owner_user_id
WHERE p.attempts > 0
  AND p.guesser_user_id = $1
  AND (
    (p.points_sum * 100.0 / p.attempts) < $2 OR
    ((p.points_sum * 100.0 / p.attempts) = $2 AND p.points_sum < $3) OR
    ((p.points_sum * 100.0 / p.attempts) = $2 AND p.points_sum = $3 AND u.id < $4)
  )
ORDER BY (p.points_sum * 100.0 / p.attempts) DESC, p.points_sum DESC, u.id DESC
LIMIT $5;

-- name: ListTasteQuizKnowledgeToMe :many
SELECT p.points_sum, p.attempts, u.id, u.profile_slug, u.display_name, u.photo_url
FROM taste_quiz_pair_progress p
JOIN "user" u ON u.id = p.guesser_user_id
WHERE p.attempts > 0 AND p.owner_user_id = $1
ORDER BY (p.points_sum * 100.0 / p.attempts) DESC, p.points_sum DESC, u.id DESC
LIMIT $2;

-- name: ListTasteQuizKnowledgeToMeAfterCursor :many
SELECT p.points_sum, p.attempts, u.id, u.profile_slug, u.display_name, u.photo_url
FROM taste_quiz_pair_progress p
JOIN "user" u ON u.id = p.guesser_user_id
WHERE p.attempts > 0
  AND p.owner_user_id = $1
  AND (
    (p.points_sum * 100.0 / p.attempts) < $2 OR
    ((p.points_sum * 100.0 / p.attempts) = $2 AND p.points_sum < $3) OR
    ((p.points_sum * 100.0 / p.attempts) = $2 AND p.points_sum = $3 AND u.id < $4)
  )
ORDER BY (p.points_sum * 100.0 / p.attempts) DESC, p.points_sum DESC, u.id DESC
LIMIT $5;

-- name: GetTasteQuizInviteByToken :one
SELECT owner_user_id, expires_at
FROM taste_quiz_invite
WHERE token = $1;

-- name: GetUserProfileSnippetByID :one
SELECT profile_slug, display_name, photo_url
FROM "user"
WHERE id = $1;

-- name: CountMeaningfulRatedCardsByUser :one
SELECT COUNT(*)::integer AS count
FROM user_card
WHERE user_id = $1 AND is_planned = false AND rating >= 1;

-- name: TasteQuizInviteValid :one
SELECT 1::integer AS ok
FROM taste_quiz_invite
WHERE token = $1 AND owner_user_id = $2 AND expires_at > $3;

-- name: UserExistsByID :one
SELECT 1::integer AS ok
FROM "user"
WHERE id = $1;

-- name: GuesserFollowsOwnerExists :one
SELECT 1::integer AS ok
FROM user_subscription
WHERE follower_user_id = $1 AND following_user_id = $2;

-- name: GetActiveTasteQuizSessionID :one
SELECT id
FROM taste_quiz_session
WHERE guesser_user_id = $1 AND owner_user_id = $2 AND status = 'active';

-- name: ListTasteQuizPairProgressForOwnerGuessers :many
SELECT guesser_user_id, owner_user_id, attempts, points_sum
FROM taste_quiz_pair_progress
WHERE attempts > 0 AND owner_user_id = $1 AND guesser_user_id = ANY($2::uuid[]);

-- name: ListTasteQuizPairProgressForGuesserOwners :many
SELECT guesser_user_id, owner_user_id, attempts, points_sum
FROM taste_quiz_pair_progress
WHERE attempts > 0 AND guesser_user_id = $1 AND owner_user_id = ANY($2::uuid[]);
