-- name: ListUserIDsByLowerUsernames :many
SELECT id
FROM "user"
WHERE LOWER(username) = ANY($1::text[]);

-- name: ListPersonalDigestMonthlyDueRecipientIDs :many
SELECT u.id
FROM "user" u
WHERE u.telegram_user_id IS NOT NULL
AND EXISTS (
  SELECT 1 FROM user_card uc
  WHERE uc.user_id = u.id AND uc.is_planned = false
    AND COALESCE(uc.completed_at, uc.updated_at) >= $1
    AND COALESCE(uc.completed_at, uc.updated_at) < $2
)
AND NOT EXISTS (
  SELECT 1 FROM personal_digest_delivery_state d
  WHERE d.user_id = u.id AND d.period = 'month' AND d.period_key = $3
)
ORDER BY u.id ASC;

-- name: InsertPersonalDigestDeliveryState :exec
INSERT INTO personal_digest_delivery_state (user_id, period, period_key, sent_at, payload_hash)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, period, period_key) DO NOTHING;
